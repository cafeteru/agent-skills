"""Tests for local log redaction before assistant exposure."""

import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().with_name("sanitize_logs.py")
sys.path.insert(0, str(SCRIPT.parent))
from sanitize_logs import Sanitizer  # noqa: E402


class SanitizerTests(unittest.TestCase):
    def test_redacts_labeled_fields_and_repeated_values(self):
        source = (
            '{"passengerName":"Ada Lovelace","email":"ada@example.test",'
            '"passengerName":"Ada Lovelace","phone":"+34 600 123 456"}'
        )

        result = Sanitizer().sanitize(source)

        self.assertNotIn("Ada Lovelace", result)
        self.assertNotIn("ada@example.test", result)
        self.assertNotIn("+34 600 123 456", result)
        self.assertEqual(result.count("[PERSON_1]"), 2)
        self.assertIn("[CONTACT_1]", result)

    def test_redacts_common_camel_case_log_fields(self):
        source = (
            '{"emailAddress":"ada@example.test","phoneNumber":"+34 600 123 456",'
            '"documentId":"12345678Z","accessToken":"opaque-secret"}'
        )

        result = Sanitizer().sanitize(source)

        for value in ("ada@example.test", "+34 600 123 456", "12345678Z", "opaque-secret"):
            self.assertNotIn(value, result)

    def test_redacts_dotted_debezium_properties(self):
        source = (
            "debezium.source.database.password=sample-password "
            "debezium.source.database.user=sample-user "
            "debezium.source.database.hostname=db.example.internal"
        )

        result = Sanitizer().sanitize(source)

        for value in ("sample-password", "sample-user", "db.example.internal"):
            self.assertNotIn(value, result)
        self.assertIn("[SECRET_1]", result)
        self.assertIn("[PRIVATE_HOST_1]", result)

    def test_redacts_unquoted_value_at_end_of_each_line(self):
        for newline in ("\n", "\r\n"):
            with self.subTest(newline=newline):
                source = newline.join(
                    ("login password=hunter2", "2026-01-01 token: opaque", "2026-01-01 done", "")
                )

                result = Sanitizer().sanitize(source)

                self.assertEqual(
                    result,
                    newline.join(
                        ("login password=[SECRET_1]", "2026-01-01 token: [SECRET_2]", "2026-01-01 done", "")
                    ),
                )

    def test_redacts_free_text_identifiers_and_secrets(self):
        source = (
            "contact=ana@example.test DNI=12345678Z IBAN=ES9121000418450200051332 "
            "ip=192.0.2.10 Authorization: Bearer abc.def.ghi "
            "key=sk-proj-0123456789abcdefghijklmnop"
        )

        result = Sanitizer().sanitize(source)

        for value in (
            "ana@example.test",
            "12345678Z",
            "ES9121000418450200051332",
            "192.0.2.10",
            "abc.def.ghi",
            "sk-proj-0123456789abcdefghijklmnop",
        ):
            self.assertNotIn(value, result)

    def test_does_not_redact_invalid_ip_or_non_card_number(self):
        source = "invalid=999.0.0.1 reference=1234567890123456"

        self.assertEqual(Sanitizer().sanitize(source), source)

    def test_redacts_ipv6_and_valid_card_numbers(self):
        source = "client=2001:db8::1 card=4111 1111 1111 1111"

        result = Sanitizer().sanitize(source)

        self.assertNotIn("2001:db8::1", result)
        self.assertNotIn("4111 1111 1111 1111", result)

    def test_stdin_outputs_only_sanitized_content(self):
        result = subprocess.run(
            [sys.executable, str(SCRIPT)],
            input='{"customerName":"Ada Lovelace"}',
            capture_output=True,
            text=True,
            encoding="utf-8",
            check=False,
        )

        self.assertEqual(result.returncode, 0)
        self.assertNotIn("Ada Lovelace", result.stdout)
        self.assertIn("[PERSON_1]", result.stdout)

    def test_file_mode_preserves_input_and_refuses_overwrite(self):
        with tempfile.TemporaryDirectory() as directory:
            source = Path(directory) / "raw.log"
            target = Path(directory) / "sanitized.log"
            original = "customerName=Ada Lovelace"
            source.write_text(original, encoding="utf-8")

            result = subprocess.run(
                [sys.executable, str(SCRIPT), str(source), "--output", str(target)],
                capture_output=True,
                text=True,
                encoding="utf-8",
                check=False,
            )

            self.assertEqual(result.returncode, 0)
            self.assertEqual(source.read_text(encoding="utf-8"), original)
            self.assertNotIn("Ada Lovelace", target.read_text(encoding="utf-8"))
            overwrite = subprocess.run(
                [sys.executable, str(SCRIPT), str(source), "--output", str(target)],
                capture_output=True,
                text=True,
                encoding="utf-8",
                check=False,
            )
            self.assertNotEqual(overwrite.returncode, 0)
            self.assertIn("File exists", overwrite.stderr)


if __name__ == "__main__":
    unittest.main()

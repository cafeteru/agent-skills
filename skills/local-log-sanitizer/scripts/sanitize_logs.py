#!/usr/bin/env python3
"""Replace common personal data and secrets in local log text."""

import argparse
import ipaddress
import re
import sys
from pathlib import Path


FIELD_KINDS = {
    "SECRET": (
        "authorization", "auth", "password", "passwd", "secret", "token",
        "api_key", "access_key", "credential", "connection_string", "cookie",
        "set_cookie", "access_token", "refresh_token", "id_token",
        "client_secret", "private_key", "user", "username",
    ),
    "PERSON": (
        "name", "full_name", "first_name", "last_name", "given_name",
        "family_name", "surname", "customer_name", "passenger_name",
        "guest_name", "contact_name", "user_name", "nombre", "apellido",
        "apellidos", "pasajero", "titular",
    ),
    "CONTACT": (
        "email", "e_mail", "correo", "phone", "mobile", "telephone",
        "telefono", "teléfono", "address", "direccion", "dirección",
        "postal_code", "zip_code", "email_address", "phone_number",
        "mobile_number",
    ),
    "IDENTIFIER": (
        "dni", "nie", "passport", "document_number", "iban", "account_number",
        "card_number", "ip", "ip_address", "customer_id", "passenger_id",
        "booking_reference", "passport_number", "document_id", "id_number",
        "identity_number", "social_security_number", "ssn",
    ),
    "PRIVATE_HOST": ("host", "hostname", "database_hostname", "server_hostname"),
}


def _field_pattern() -> re.Pattern[str]:
    names = sorted(
        (
            r"[_-]?".join(re.escape(part) for part in name.split("_"))
            for values in FIELD_KINDS.values()
            for name in values
        ),
        key=len,
        reverse=True,
    )
    dotted_prefix = r"(?:[A-Za-z_][A-Za-z0-9_-]*\.)*"
    return re.compile(
        r"(?P<prefix>(?<![\w.-])(?:\"" + dotted_prefix + r"(?:" + "|".join(names) + r")\"|'"
        + dotted_prefix + r"(?:" + "|".join(names) + r")'|" + dotted_prefix + r"(?:"
        + "|".join(names) + r"))\s*[:=]\s*)"
        r"(?P<value>\"(?:\\.|[^\"\\])*\"|'(?:\\.|[^'\\])*'|(?i:Bearer\s+)?[^\r\n,;}\]]+?)"
        r"(?=\s+[A-Za-z_][\w.-]*\s*[:=]|[,;}\]\r\n]|$)",
        re.IGNORECASE,
    )


FIELD_RE = _field_pattern()
EMAIL_RE = re.compile(r"(?<![\w.+-])[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}(?![\w.-])", re.I)
IBAN_RE = re.compile(r"(?<![A-Z0-9])[A-Z]{2}\d{2}(?:[ -]?[A-Z0-9]){11,30}(?![A-Z0-9])", re.I)
DNI_RE = re.compile(r"(?<![A-Z0-9])(?:\d{8}[A-Z]|[XYZ]\d{7}[A-Z])(?![A-Z0-9])", re.I)
PHONE_RE = re.compile(
    r"(?<!\w)(?:\+\d{1,3}[ .-]?)?(?:(?:\(\d{2,3}\)|\d{2,3})[ .-]){2,3}\d{2,4}(?!\w)"
    r"|(?<!\w)\+\d{8,15}(?!\w)"
)
IPV4_RE = re.compile(r"(?<![\w.])(?:\d{1,3}\.){3}\d{1,3}(?![\w.])")
IPV6_RE = re.compile(r"(?<![\w:])(?:[A-F0-9]{0,4}:){2,7}[A-F0-9]{0,4}(?![\w:])", re.I)
CARD_RE = re.compile(r"(?<!\d)(?:\d[ -]?){13,19}(?!\d)")
BEARER_RE = re.compile(r"(?i)(\bBearer\s+)[A-Za-z0-9._~+/-]+=*")
JWT_RE = re.compile(r"(?<![\w-])[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}(?![\w-])")
API_KEY_RE = re.compile(r"\b(?:sk-[A-Za-z0-9_-]{16,}|gh[pousr]_[A-Za-z0-9]{20,}|AKIA[A-Z0-9]{16})\b")


class Sanitizer:
    def __init__(self) -> None:
        self._tokens: dict[tuple[str, str], str] = {}
        self._counts: dict[str, int] = {}

    def _token(self, kind: str, value: str) -> str:
        key = (kind, value.casefold())
        if key not in self._tokens:
            self._counts[kind] = self._counts.get(kind, 0) + 1
            self._tokens[key] = f"[{kind}_{self._counts[kind]}]"
        return self._tokens[key]

    @staticmethod
    def _kind_for_field(field: str) -> str:
        normalized = re.sub(r"[_-]", "", field.casefold())
        for kind, names in FIELD_KINDS.items():
            if any(normalized == re.sub(r"[_-]", "", name.casefold()) for name in names):
                return kind
        return "IDENTIFIER"

    def _redact_field(self, match: re.Match[str]) -> str:
        value = match.group("value")
        quote = value[0] if len(value) >= 2 and value[0] in "\"'" and value[-1] == value[0] else ""
        content = value[1:-1] if quote else value
        field = match.group("prefix").split(":", 1)[0].split("=", 1)[0].strip(" \"'").rsplit(".", 1)[-1]
        return match.group("prefix") + quote + self._token(self._kind_for_field(field), content.strip()) + quote

    @staticmethod
    def _valid_ip(value: str) -> bool:
        try:
            ipaddress.ip_address(value)
            return True
        except ValueError:
            return False

    @staticmethod
    def _valid_card(value: str) -> bool:
        digits = re.sub(r"\D", "", value)
        if not 13 <= len(digits) <= 19:
            return False
        total = 0
        for index, digit in enumerate(reversed(digits)):
            number = int(digit)
            if index % 2:
                number *= 2
                if number > 9:
                    number -= 9
            total += number
        return total % 10 == 0

    def sanitize(self, text: str) -> str:
        text = FIELD_RE.sub(self._redact_field, text)
        replacements = (
            (EMAIL_RE, "CONTACT"),
            (IBAN_RE, "IDENTIFIER"),
            (DNI_RE, "IDENTIFIER"),
            (IPV4_RE, "IDENTIFIER"),
            (IPV6_RE, "IDENTIFIER"),
            (PHONE_RE, "CONTACT"),
            (CARD_RE, "IDENTIFIER"),
            (BEARER_RE, "SECRET"),
            (JWT_RE, "SECRET"),
            (API_KEY_RE, "SECRET"),
        )
        for pattern, kind in replacements:
            if pattern in (IPV4_RE, IPV6_RE):
                text = pattern.sub(
                    lambda match: self._token(kind, match.group(0)) if self._valid_ip(match.group(0)) else match.group(0),
                    text,
                )
            elif pattern is CARD_RE:
                text = pattern.sub(
                    lambda match: self._token(kind, match.group(0))
                    if self._valid_card(match.group(0))
                    else match.group(0),
                    text,
                )
            elif pattern is BEARER_RE:
                text = pattern.sub(lambda match: match.group(1) + self._token(kind, match.group(0)), text)
            else:
                text = pattern.sub(lambda match: self._token(kind, match.group(0)), text)
        return text


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("input", nargs="?", help="local log file; omit or use - to read stdin")
    parser.add_argument("--output", help="new sanitized file; refuses to overwrite an existing file")
    args = parser.parse_args(argv)

    source = Path(args.input) if args.input and args.input != "-" else None
    output = Path(args.output) if args.output else None
    if source and output and source.resolve() == output.resolve():
        parser.error("input and output must be different files")

    try:
        text = source.read_text(encoding="utf-8", errors="replace") if source else sys.stdin.read()
        sanitizer = Sanitizer()
        sanitized = sanitizer.sanitize(text)
        if output:
            with output.open("x", encoding="utf-8", newline="") as file:
                file.write(sanitized)
        else:
            sys.stdout.write(sanitized)
    except OSError as error:
        parser.error(str(error))

    print(f"Redacted unique values: {sum(sanitizer._counts.values())}. Pattern coverage is incomplete.", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

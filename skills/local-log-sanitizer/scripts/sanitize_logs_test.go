package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitize(t *testing.T) {
	tests := []struct{ name, source, want string }{
		{"labeled fields and repeated values",
			`{"passengerName":"Ada Lovelace","email":"ada@example.test","passengerName":"Ada Lovelace","phone":"+34 600 123 456"}`,
			`{"passengerName":"[PERSON_1]","email":"[CONTACT_1]","passengerName":"[PERSON_1]","phone":"[CONTACT_2]"}`},
		{"camel case fields",
			`{"emailAddress":"ada@example.test","phoneNumber":"+34 600 123 456","documentId":"12345678Z","accessToken":"opaque-secret"}`,
			`{"emailAddress":"[CONTACT_1]","phoneNumber":"[CONTACT_2]","documentId":"[IDENTIFIER_1]","accessToken":"[SECRET_1]"}`},
		{"dotted properties",
			"debezium.source.database.password=sample-password debezium.source.database.user=sample-user debezium.source.database.hostname=db.example.internal",
			"debezium.source.database.password=[SECRET_1] debezium.source.database.user=[SECRET_2] debezium.source.database.hostname=[PRIVATE_HOST_1]"},
		{"unquoted value at the end of each line",
			"login password=hunter2\n2026-01-01 token: opaque\n2026-01-01 done\n",
			"login password=[SECRET_1]\n2026-01-01 token: [SECRET_2]\n2026-01-01 done\n"},
		{"unquoted value before a Windows line ending",
			"login password=hunter2\r\n2026-01-01 done\r\n",
			"login password=[SECRET_1]\r\n2026-01-01 done\r\n"},
		{"quoted value with escapes", `password="a\"b, c" done=1`, `password="[SECRET_1]" done=1`},
		{"command-line option with an equals sign", "run --password=hunter2 -token=abc now", "run --password=[SECRET_1]"},
		{"command-line option before a terminator", "run --password=hunter2, --name=Ada", "run --password=[SECRET_1], --name=[PERSON_1]"},
		{"command-line option with a space",
			"run --password hunter2 --api-key 'a b' --verbose --token --name web",
			"run --password [SECRET_1] --api-key '[SECRET_2]' --verbose --token --name web"},
		{"command-line option inside quotes", `cmd="run --password hunter2" ok`, `cmd="run --password [SECRET_1]" ok`},
		{"escaped JSON",
			`msg="{\"password\":\"hunter2\",\"id\":1,\"user\" : \"ana\"}" done`,
			`msg="{\"password\":\"[SECRET_1]\",\"id\":1,\"user\" : \"[SECRET_2]\"}" done`},
		{"escaped JSON with separators, quotes and backslashes in the value",
			`"{\"password\":\"a,b}\\\"c\\\\\",\"id\":1}"`, `"{\"password\":\"[SECRET_1]\",\"id\":1}"`},
		{"escaped JSON with escaped line breaks",
			`"{\n\"password\": \"a,b\"\n}"`, `"{\n\"password\": \"[SECRET_1]\"\n}"`},
		{"JSON escaped twice",
			`"{\\\"password\\\":\\\"a,b\\\"}"`, `"{\\\"password\\\":\\\"[SECRET_1]\\\"}"`},
		{"malformed escaped JSON", `user:\"a\"hunter2]`, `user:[SECRET_1]]`},
		{"escaped JSON with an unquoted value", `"{\"token\":123,\"id\":1}"`, `"{\"token\":\"[SECRET_1]\",\"id\":1}"`},
		{"prefixed secret names",
			"DB_PASSWORD=hunter2 x\nPGPASSWORD=hunter2\nAWS_SECRET_ACCESS_KEY: abc\n\"githubToken\":\"xyz\" db-pwd=hunter2",
			"DB_PASSWORD=[SECRET_1]\nPGPASSWORD=[SECRET_2]\nAWS_SECRET_ACCESS_KEY: [SECRET_3]\n\"githubToken\":\"[SECRET_4]\" db-pwd=[SECRET_2]"},
		{"names that only resemble secrets", "PWD=/srv/app max_tokens=100 secretary=ana tokenizer=fast", "PWD=/srv/app max_tokens=100 secretary=ana tokenizer=fast"},
		{"prefixed option", "run --db-password hunter2 now", "run --db-password [SECRET_1] now"},
		{"arguments in a list",
			`args ["--password", "hunter2", "--name", "web", '--token','abc']`,
			`args ["--password", "[SECRET_1]", "--name", "web", '--token','[SECRET_2]']`},
		{"password in a URL",
			"url postgres://app:hunter2@db:5432/x and redis://:p@ss@cache/0",
			"url postgres://app:[SECRET_1]@db:5432/x and redis://:[SECRET_2]@cache/0"},
		{"URL without a password", "see http://web:8080/a@b and ssh://git@web/repo", "see http://web:8080/a@b and ssh://git@web/repo"},
		{"name and value pair",
			`{"env":[{"name":"DB_PASSWORD","value":"hunter2"},{"value":"abc","key":"api-token"},{"name":"LOG_LEVEL","value":"debug"}]}`,
			`{"env":[{"name":"DB_PASSWORD","value":"[SECRET_1]"},{"value":"[SECRET_2]","key":"api-token"},{"name":"[PERSON_1]","value":"debug"}]}`},
		{"pair on several lines inside a log",
			"got {\n  \"key\": \"DB_PASSWORD\",\n  \"value\": \"hunter2\"\n} done",
			"got {\n  \"key\": \"DB_PASSWORD\",\n  \"value\": \"[SECRET_1]\"\n} done"},
		{"nested values under a secret key",
			`{"token":["aaa","bbb"],"secret":{"inner":"ccc","n":123,"ok":true}}`,
			`{"token":["[SECRET_1]","[SECRET_2]"],"secret":{"inner":"[SECRET_3]","n":"[SECRET_4]","ok":true}}`},
		{"escaped key", `{"pass\u0077ord":"hunter2"}`, `{"pass\u0077ord":"[SECRET_1]"}`},
		{"Kubernetes Secret",
			`{"apiVersion":"v1","data":{"tls.crt":"aHVudGVyMg=="},"kind":"Secret","stringData":{"a":"hunter2"}}`,
			`{"apiVersion":"v1","data":{"tls.crt":"[SECRET_1]"},"kind":"Secret","stringData":{"a":"[SECRET_2]"}}`},
		{"other kinds keep their data", `{"kind":"ConfigMap","data":{"color":"blue"}}`, `{"kind":"ConfigMap","data":{"color":"blue"}}`},
		{"cut-off JSON",
			`{"items":[{"name":"DB_PASSWORD","value":"hunt,er2`, `{"items":[{"name":"DB_PASSWORD","value":"[SECRET_1]"`},
		{"cut-off JSON list", `{"token":["aaa","bb`, `{"token":["[SECRET_1]","[SECRET_2]"`},
		{"cut-off JSON after a comma", `{"token":["aaa",`, `{"token":["[SECRET_1]",`},
		{"cut-off JSON after a key", `{"password":"aaa","id"`, `{"password":"[SECRET_1]","id"`},
		{"pair in JSON inside a JSON string",
			`{"msg":"{\"name\":\"DB_PASSWORD\",\"value\":\"a,b\"}"}`,
			`{"msg":"{\"name\":\"DB_PASSWORD\",\"value\":\"[SECRET_1]\"}"}`},
		{"pair in JSON inside a quoted field",
			`msg="{\"name\":\"DB_PASSWORD\",\"value\":\"a,b\"}" ok`,
			`msg="{\"name\":\"DB_PASSWORD\",\"value\":\"[SECRET_1]\"}" ok`},
		{"YAML pair",
			"env:\n- name: DB_PASSWORD\n  value: a,b\n- name: LEVEL\n  value: debug\n",
			"env:\n- name: DB_PASSWORD\n  value: [SECRET_1]\n- name: [PERSON_1]\n  value: debug\n"},
		{"YAML block value",
			"password: |\n  aaa\n  bbb\ncolor: blue\n", "password: [SECRET_3]\n  [SECRET_1]\n  [SECRET_2]\ncolor: blue\n"},
		{"YAML Kubernetes Secret",
			"apiVersion: v1\ndata:\n  tls.crt: aHVu\n  password: aGVu\nkind: Secret\n---\nkind: ConfigMap\ndata:\n  color: blue\n",
			"apiVersion: v1\ndata:\n  tls.crt: [SECRET_1]\n  password: [SECRET_2]\nkind: Secret\n---\nkind: ConfigMap\ndata:\n  color: blue\n"},
		{"lines are kept when a value has several", "password=\"a\nb\" x\nend", "password=\"[SECRET_1]\"\n x\nend"},
		{"quoted value with separators before more text",
			`password="a,b;c" logged in, token='x,y'z`, `password="[SECRET_1]" logged in, token=[SECRET_2]`},
		{"dotted code names are not tokens",
			"import kotlin.coroutines.cancellation.CancellationException; MaterialTheme.colorScheme.onSurfaceVariant",
			"import kotlin.coroutines.cancellation.CancellationException; MaterialTheme.colorScheme.onSurfaceVariant"},
		{"XML resource names",
			`<string name="app_title">Sleep log</string> <activity android:name=".MainActivity" />`,
			`<string name="app_title">Sleep log</string> <activity android:name=".MainActivity" />`},
		{"XML resource that holds a secret",
			`<string name="google_maps_key">abc123</string>`, `<string name=[PERSON_1]`},
		{"XML name of a person", `<user name="Ada Lovelace">`, `<user name=[PERSON_1]`},
		{"accented field name", "teléfono=600123456, ok", "teléfono=[CONTACT_1], ok"},
		{"free text email", "sent to ana@example.test today", "sent to [CONTACT_1] today"},
		{"free text identifiers",
			"DNI 12345678Z, NIE X1234567L, IBAN ES9121000418450200051332, from 192.0.2.10.",
			"DNI [IDENTIFIER_2], NIE [IDENTIFIER_3], IBAN [IDENTIFIER_1], from 192.0.2.10."},
		{"IP addresses", "from 192.0.2.10 and 2001:db8::1 today", "from [IDENTIFIER_1] and [IDENTIFIER_2] today"},
		{"card number", "paid with 4111-1111-1111-1111, today", "paid with [IDENTIFIER_1], today"},
		{"adjacent matches", "a@example.test b@example.test", "[CONTACT_1] [CONTACT_2]"},
		{"authorization header", "Authorization: Bearer abc.def.ghi", "Authorization: [SECRET_1]"},
		{"bearer token", "sent Bearer abc.def.ghi today", "sent Bearer [SECRET_1] today"},
		{"JWT", "jwt eyJhbGciOiJI.eyJzdWIiOiIx.c2lnbmF0dXJl end", "jwt [SECRET_1] end"},
		{"API keys",
			"keys sk-proj-0123456789abcdefghijklmnop ghp_0123456789abcdefghijklmn AKIA0123456789ABCDEF end",
			"keys [SECRET_1] [SECRET_2] [SECRET_3] end"},
		{"invalid IP and non-card number",
			"invalid=999.0.0.1 reference=1234567890123456", "invalid=999.0.0.1 reference=1234567890123456"},
		{"empty text", "", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := newSanitizer().Sanitize(test.source); got != test.want {
				t.Errorf("got  %q\nwant %q", got, test.want)
			}
		})
	}
}

func TestReport(t *testing.T) {
	source := strings.Join([]string{
		"start",
		"DB_PASSWORD=hunter2",
		`{"name":"API_TOKEN","value":"abc"}`,
		"url postgres://app:zzz@db/x",
		"user=ana",
		"DB_PASSWORD=hunter2",
		"password=\"a\nb\"",
		"sent Bearer abc.def today",
		"password=****",
		`{"secret":{"ana@example.test":"qqq"}}`,
	}, "\n")
	var stdout, stderr bytes.Buffer
	if err := run([]string{"--report"}, strings.NewReader(source), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	report := stderr.String()
	for _, want := range []string{
		"DB_PASSWORD: lines 2, 6 [SECRET_",
		"API_TOKEN: line 3 [SECRET_",
		"password in a URL: line 4 [SECRET_",
		"password: line 7 [SECRET_",
		"bearer token: line 9 [SECRET_",
		"secret/[CONTACT_1]: line 11 [SECRET_",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in:\n%s", want, report)
		}
	}
	for _, unwanted := range []string{"hunter2", "abc", "zzz", "ana", "qqq", "user", "line 10"} {
		if strings.Contains(report, unwanted) {
			t.Errorf("unexpected %q in:\n%s", unwanted, report)
		}
	}
	if got, want := strings.Count(stdout.String(), "\n"), strings.Count(source, "\n"); got != want {
		t.Errorf("got %d line breaks, want %d", got, want)
	}
}

func TestRunReadsStandardInput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run(nil, strings.NewReader(`{"customerName":"Ada Lovelace"}`), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if got, want := stdout.String(), `{"customerName":"[PERSON_1]"}`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if strings.Contains(stderr.String(), "Ada") {
		t.Errorf("standard error leaks the value: %q", stderr.String())
	}
}

func TestRunPreservesInputAndRefusesOverwrite(t *testing.T) {
	directory := t.TempDir()
	source := filepath.Join(directory, "raw.log")
	target := filepath.Join(directory, "sanitized.log")
	const original = "customerName=Ada Lovelace"
	if err := os.WriteFile(source, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{source, "--output", target}
	var stdout, stderr bytes.Buffer
	if err := run(args, strings.NewReader(""), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{source: original, target: "customerName=[PERSON_1]"} {
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Errorf("%s: got %q, %v, want %q", path, got, err, want)
		}
	}
	if stdout.Len() != 0 {
		t.Errorf("unexpected standard output: %q", stdout.String())
	}
	if err := run(args, strings.NewReader(""), &stdout, &stderr); !os.IsExist(err) {
		t.Errorf("overwrite: got %v, want a file exists error", err)
	}
}

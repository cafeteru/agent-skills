---
name: local-log-sanitizer
description: Sanitize local log files or piped log-query output before an assistant reads them. Use when logs may contain personal data, credentials, or identifiers, or when asked which leaked passwords or tokens to change. Runs locally with Go and never stores a reversible mapping.
---

# Local Log Sanitizer

Use this before any log contents reach the assistant. It replaces detected values with stable tokens for one run and cannot restore them.

## Sanitize

Requires Go 1.21 or later, with no extra packages. In the commands, replace `<skill-dir>` with the folder that contains this file.

## Compile

Compile the script once per session and run the binary: it starts faster than `go run`, which builds again or checks the build on every call. Compiling again after an update is what keeps the binary current, and takes little when nothing changed.

```bash
go build -o ~/.cache/local-log-sanitizer/sanitize_logs "<skill-dir>/scripts/sanitize_logs.go"
```

On Windows, end the name with `.exe` in this command and the ones below. If the build fails, stop: an older binary may miss secrets.

## Run

Pipe query output through the script so only sanitized text reaches the assistant. Bound the query by time and number of lines:

```bash
<log command> | ~/.cache/local-log-sanitizer/sanitize_logs
```

For example, `kubectl logs <pod> --since=1h --tail=200` or `docker logs --since 1h --tail 200 <container> 2>&1`. The pipe carries only standard output: add `2>&1` when the command writes log lines to standard error.

For an existing file, write a separate sanitized copy. The script refuses to overwrite an existing file:

```bash
~/.cache/local-log-sanitizer/sanitize_logs local.log --output local.sanitized.log
```

Read only the sanitized output. Never read or print the raw input in the assistant session.

## Find which secrets to change

Add `--report` to list the secrets by name and line, never with their values. The list goes to standard error, and its line numbers match the original:

```bash
~/.cache/local-log-sanitizer/sanitize_logs local.log --output local.sanitized.log --report
```

```text
Possible secrets to review and change:
  DB_PASSWORD: lines 12, 48 [SECRET_1]
  password in a URL: line 30 [SECRET_2]
```

Tell the user the names and lines, and let them look up the values in the original. The report cannot tell whether a secret is still valid or only a test value. When the user changes one, also find what writes it to the log, or the new one will end up there too. User names are redacted but not listed.

## Coverage and limits

- Redacts labeled person, contact, identifier, private-host, and secret fields, including dotted properties such as `database.password`, options such as `--password=value`, arguments in a list, passwords in URLs, JSON escaped inside another string and prefixed secret names such as `DB_PASSWORD` or `githubToken`, plus common email, phone, Spanish DNI/NIE, IBAN, IP, card, bearer-token, JWT, and API-key patterns. Field names are recognized in English and, partly, in Spanish.
- For options written with a space or as list items, such as `--password value`, redacts only secrets.
- Prefixes are recognized only for secrets. A name such as `billing_email` is not, though the value may still match by its format.
- In JSON and in YAML with one member per line, also redacts `name` and `value` pairs, such as those of environment variables, and the data of a Kubernetes `Secret`. In JSON it covers everything under a sensitive key, JSON inside a string, and output cut off at the end.
- Output cut off at the start, a YAML `value` placed before its `name`, and lists or maps under a sensitive YAML key can still leak. Prefer complete JSON, such as `kubectl get <resource> -o json`.
- Only text that goes through the script is protected. Reading the raw file in any other way exposes it.
- Repeated identical values get the same token within one run. The script keeps no mapping on disk.
- Pattern matching is not complete anonymization. Names in free text, unrecognized formats, and novel secrets may remain. No matches do not prove a log is safe.
- Do not use this on text already pasted into chat; it has already reached the assistant.
- An MCP tool that returns raw log lines delivers them straight to the assistant, so sanitizing its response is too late. Get a local export and sanitize that instead.

## Maintenance

When new field names or formats appear, extend the patterns and the tests with synthetic values, then run `go test .` in `<skill-dir>/scripts`. Never add raw logs or real personal data to tests. After changing a pattern, also run the previous and new versions on random synthetic text, and check that nothing hidden before is visible now.

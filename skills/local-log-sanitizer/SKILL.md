---
name: local-log-sanitizer
description: Sanitize local log files or piped log-query output before an assistant reads them. Use when logs may contain personal data, credentials, or identifiers. Runs locally with Go and never stores a reversible mapping.
---

# Local Log Sanitizer

Use this before any log contents reach the assistant. It replaces detected values with stable tokens for one run and cannot restore them.

## Sanitize

Requires Go 1.21 or later, with no extra packages. In the commands, replace `<skill-dir>` with the folder that contains this file. The first run compiles the script, so it takes longer.

Pipe query output through the script so only sanitized text reaches the assistant. Bound the query by time and number of lines:

```bash
<log command> | go run "<skill-dir>/scripts/sanitize_logs.go"
```

For example, `kubectl logs <pod> --since=1h --tail=200` or `docker logs --since 1h --tail 200 <container> 2>&1`. The pipe carries only standard output: add `2>&1` when the command writes log lines to standard error.

For an existing file, write a separate sanitized copy. The script refuses to overwrite an existing file:

```bash
go run "<skill-dir>/scripts/sanitize_logs.go" local.log --output local.sanitized.log
```

Read only the sanitized output. Never read or print the raw input in the assistant session.

## Coverage and limits

- Redacts labeled person, contact, identifier, private-host, and secret fields, including dotted properties such as `database.password`, options such as `--password=value`, arguments in a list, passwords in URLs, JSON escaped inside another string and prefixed secret names such as `DB_PASSWORD` or `githubToken`, plus common email, phone, Spanish DNI/NIE, IBAN, IP, card, bearer-token, JWT, and API-key patterns. Field names are recognized in English and, partly, in Spanish.
- For options written with a space or as list items, such as `--password value`, redacts only secrets.
- Prefixes are recognized only for secrets. A name such as `billing_email` is not, though the value may still match by its format. In complete JSON, the script also redacts `{"name":"DB_PASSWORD","value":"..."}` pairs, everything under a sensitive key and the data of a Kubernetes `Secret`. It does not do this for cut-off JSON, JSON inside a string, or YAML, so request logs and manifests as JSON.
- Only text that goes through the script is protected. Reading the raw file in any other way exposes it.
- Repeated identical values get the same token within one run. The script keeps no mapping on disk.
- Pattern matching is not complete anonymization. Names in free text, unrecognized formats, and novel secrets may remain. No matches do not prove a log is safe.
- Do not use this on text already pasted into chat; it has already reached the assistant.
- An MCP tool that returns raw log lines delivers them straight to the assistant, so sanitizing its response is too late. Get a local export and sanitize that instead.

## Maintenance

When new field names or formats appear, extend the patterns and the tests with synthetic values, then run `go test .` in `<skill-dir>/scripts`. Never add raw logs or real personal data to tests. After changing a pattern, also run the previous and new versions on random synthetic text, and check that nothing hidden before is visible now.

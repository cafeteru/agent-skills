---
name: local-log-sanitizer
description: Sanitize local log files or piped log-query output before an assistant reads them. Use when logs may contain personal data, credentials, or identifiers. Runs locally with Python and never stores a reversible mapping.
---

# Local Log Sanitizer

Use this before any log contents reach the assistant. It replaces detected values with stable tokens for one run and cannot restore them.

## Sanitize

Requires Python 3.10 or later, with no extra packages. In the commands, replace `<skill-dir>` with the folder that contains this file, and `python3` with `python` where that is the name.

Pipe query output through the script so only sanitized text reaches the assistant. Bound the query by time and number of lines:

```bash
<log command> | python3 "<skill-dir>/scripts/sanitize_logs.py"
```

For example, `kubectl logs <pod> --since=1h --tail=200` or `docker logs --since 1h --tail 200 <container> 2>&1`. The pipe carries only standard output: add `2>&1` when the command writes log lines to standard error.

For an existing file, write a separate sanitized copy. The script refuses to overwrite an existing file:

```bash
python3 "<skill-dir>/scripts/sanitize_logs.py" local.log --output local.sanitized.log
```

Read only the sanitized output. Never read or print the raw input in the assistant session.

## Coverage and limits

- Redacts labeled person, contact, identifier, private-host, and secret fields, including dotted properties such as `database.password`, plus common email, phone, Spanish DNI/NIE, IBAN, IP, card, bearer-token, JWT, and API-key patterns. Field names are recognized in English and, partly, in Spanish.
- Repeated identical values get the same token within one run. The script keeps no mapping on disk.
- Pattern matching is not complete anonymization. Names in free text, unrecognized formats, and novel secrets may remain. No matches do not prove a log is safe.
- Do not use this on text already pasted into chat; it has already reached the assistant.
- An MCP tool that returns raw log lines delivers them straight to the assistant, so sanitizing its response is too late. Get a local export and sanitize that instead.

## Maintenance

When new field names or formats appear, extend the patterns and the tests with synthetic values, then run `python3 "<skill-dir>/scripts/test_sanitize_logs.py"`. Never add raw logs or real personal data to tests.

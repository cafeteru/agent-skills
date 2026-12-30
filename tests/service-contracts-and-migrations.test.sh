#!/bin/sh
# The skill is only text: check that the rules that protect the user stay in it.
set -eu
file=$(dirname "$0")/../skills/service-contracts-and-migrations/SKILL.md
failed=0

while IFS= read -r rule; do
    grep -qF "$rule" "$file" || { echo "FAIL service-contracts-and-migrations: missing rule: $rule"; failed=1; }
done <<'RULES'
Do not invent a contract.
consumers must handle duplicates
after verifying that no deployed version or consumer uses them
Get explicit approval immediately before any live migration, deployment or test event.
State whether recovery means a rollback, a restore or a forward fix
Do not present an unresolved risk as solved.
An accepted request is not a delivered one
Never send code, logs or data to an external service or model without the user's approval.
RULES

[ $failed = 0 ] && echo "ok service-contracts-and-migrations"
exit $failed

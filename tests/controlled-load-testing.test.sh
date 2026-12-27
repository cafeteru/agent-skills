#!/bin/sh
# The skill is only text: check that the rules that protect the user stay in it.
set -eu
file=$(dirname "$0")/../skills/controlled-load-testing/SKILL.md
failed=0

while IFS= read -r rule; do
    grep -qF "$rule" "$file" || { echo "FAIL controlled-load-testing: missing rule: $rule"; failed=1; }
done <<'RULES'
permission to deploy or investigate is not permission to send traffic
never target production unless the user explicitly requests it
If routing or scope cannot be proven, stop.
Never replay production requests or real personal data without explicit authorization
never pass secrets in arguments or log bodies
Get **explicit approval of the exact profile**.
Use an enforceable rate cap, bounded duration and concurrency.
Do not retry or escalate load without a new approved profile.
RULES

[ $failed = 0 ] && echo "ok controlled-load-testing"
exit $failed

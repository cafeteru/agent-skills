#!/bin/sh
# The skill is only text: check that the rules that protect the user stay in it.
set -eu
file=$(dirname "$0")/../skills/session-review/SKILL.md
failed=0

while IFS= read -r rule; do
    grep -qF "$rule" "$file" || { echo "FAIL session-review: missing rule: $rule"; failed=1; }
done <<'RULES'
Every proposal needs one concrete moment of the session behind it.
Edit nothing before the answer.
Push or open a pull request only when the user asks.
Never include credentials or personal data
Push and open it only after the user agrees.
Never merge it.
If this session was already reviewed, cover only what happened since then.
use a short list instead of a table or a wide code block.
RULES

[ $failed = 0 ] && echo "ok session-review"
exit $failed

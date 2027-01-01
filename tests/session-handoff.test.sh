#!/bin/sh
set -eu
file=$(dirname "$0")/../skills/session-handoff/SKILL.md
failed=0

while IFS= read -r rule; do
    grep -qF "$rule" "$file" || { echo "FAIL session-handoff: missing rule: $rule"; failed=1; }
done <<'RULES'
**Goal:**
**Current state:**
**Files:**
**What changed:**
**What failed:**
**Next:**
Do not finish pending work, commit or discard changes
If that file exists, read it first
keep it out of commits
Never include credentials or personal data.
Do not open the new chat or close this one unless the user asks.
the real state wins
A handoff grants no permissions
RULES

[ $failed = 0 ] && echo "ok session-handoff"
exit $failed

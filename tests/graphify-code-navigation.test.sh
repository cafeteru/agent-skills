#!/bin/sh
# The skill is only text: check that the rules that protect the user stay in it.
set -eu
file=$(dirname "$0")/../skills/graphify-code-navigation/SKILL.md
failed=0

while IFS= read -r rule; do
    grep -qF "$rule" "$file" || { echo "FAIL graphify-code-navigation: missing rule: $rule"; failed=1; }
done <<'RULES'
do not install it without asking
before the first query of a task and again after editing code
Graphify's git hooks skip linked worktrees
check that the code was really removed
confirm with a text search
Keep private data out of the graph
Check that Git ignores it before a commit.
can send content to an LLM provider. Ask first
write skills, instruction files or hooks. Ask first
Query the interface method or use `affected`
set `GRAPHIFY_OUT` to a folder outside it, for every command
which is usually tracked
after asking: `winget install -e --id BurntSushi.ripgrep.MSVC`
once for each clone and machine
RULES

[ $failed = 0 ] && echo "ok graphify-code-navigation"
exit $failed

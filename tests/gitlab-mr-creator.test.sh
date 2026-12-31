#!/bin/sh
# The skill is only text: check that the rules that protect the user stay in it.
set -eu
file=$(dirname "$0")/../skills/gitlab-mr-creator/SKILL.md
failed=0

while IFS= read -r rule; do
    grep -qF "$rule" "$file" || { echo "FAIL gitlab-mr-creator: missing rule: $rule"; failed=1; }
done <<'RULES'
Never ask for a token in the chat.
Never open a merge request from the target branch itself.
writes a tree object to `.git/objects`
git merge-tree --write-tree --name-only HEAD origin/<target>
Leave out credentials, personal data and internal details
Get explicit approval for the push and for the merge request.
Never force a push, use `--auto-merge` or merge, unless the user asks
Before renaming or deleting a branch, check that it has no pending or running pipelines.
RULES

[ $failed = 0 ] && echo "ok gitlab-mr-creator"
exit $failed

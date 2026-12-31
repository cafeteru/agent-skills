#!/bin/sh
# Tests of sync.sh, in a temporary clone and a temporary home.
set -eu
case $(uname -s) in MINGW*|MSYS*|CYGWIN*) echo "skip skills-sync.sh: use the .ps1 test on Windows"; exit 0 ;; esac

src=$(cd "$(dirname "$0")/.." && pwd -P)
tmp=$(cd "$(mktemp -d)" && pwd -P)
trap 'find "$tmp" -type l -delete; rm -rf "$tmp"' EXIT
repo=$tmp/repo home=$tmp/home
claude=$home/.claude/skills
script=$repo/skills/skills-sync/scripts/sync.sh
failed=0

commit() { git -C "$repo" add -A && git -C "$repo" -c user.name=t -c user.email=t@example.test commit -qm "$1"; }
run() { HOME=$home sh "$script" "$@" 2>&1 || true; }
expect() { # label, state, path
    printf '%s\n' "$out" | grep -q "^$2  *$3" || { echo "FAIL $1: expected $2 $3"; printf '%s\n' "$out"; failed=1; }
}
check() { # label, command
    label=$1; shift
    "$@" || { echo "FAIL $label"; failed=1; }
}

mkdir -p "$repo" "$claude" "$tmp/other" "$tmp/bin"
cp -R "$src/skills" "$src/instructions" "$repo/"
git -C "$repo" init -q
git -C "$repo" symbolic-ref HEAD refs/heads/main
commit init
cp -R "$repo/skills/session-review" "$claude/"
echo edit >> "$claude/session-review/SKILL.md"

out=$(run)
expect check copy-differs "$claude/session-review"
expect check missing "$claude/skills-sync"
check "check changes nothing" test ! -e "$claude/skills-sync"

printf '#!/bin/sh\nexit 1\n' > "$tmp/bin/ln"
chmod +x "$tmp/bin/ln"
out=$(PATH=$tmp/bin:$PATH run --no-pull --replace "$claude/session-review")
check "failed link keeps the copy" grep -q '^edit$' "$claude/session-review/SKILL.md"

out=$(run --apply --no-pull)
expect apply linked "$claude/skills-sync"
expect apply copy-differs "$claude/session-review"

out=$(run --no-pull --replace "$claude/session-review")
expect replace linked "$claude/session-review"
check "replace makes a link" test -L "$claude/session-review"
check "replace keeps a backup" grep -rq '^edit$' "$home/.skills-sync-backup"

out=$(HOME=$home sh "$claude/skills-sync/scripts/sync.sh")
expect "run through the link" ok "$claude/session-review"

rm "$claude/session-review"
ln -s "$tmp/other" "$claude/session-review"
out=$(run)
expect "foreign link" other-link "$claude/session-review"
rm "$claude/session-review"
ln -s "$repo/skills/session-review" "$claude/session-review"

out=$(run --target "$repo/skills")
check "the clone is not a target" test "${out#*the target is the clone}" != "$out"

touch "$repo/untracked"
out=$(run --apply --no-pull)
check "apply stops on changes" test "${out#*has changes}" != "$out"
rm "$repo/untracked"

out=$(run --no-pull --replace "$claude/typo")
check "unknown replace path stops" test "${out#*not an installed skill}" != "$out"

git clone -q "$repo" "$tmp/upstream"
git -C "$repo" remote add origin "$tmp/upstream"
git -C "$repo" fetch -q origin
git -C "$repo" branch -q --set-upstream-to=origin/main main
echo pulled >> "$tmp/upstream/skills/session-review/SKILL.md"
git -C "$tmp/upstream" -c user.name=t -c user.email=t@example.test commit -qam update
out=$(run --apply)
check "apply pulls the clone" grep -q '^pulled$' "$claude/session-review/SKILL.md"

rm "$claude/session-review"
git -C "$repo" remote set-url origin "$tmp/missing"
code=0
out=$(HOME=$home sh "$script" --apply 2>&1) || code=$?
expect "failed pull still links" linked "$claude/session-review"
check "failed pull is an error" test "$code" != 0
check "failed pull is reported" test "${out#*git pull failed}" != "$out"

git -C "$repo" rm -rq skills/session-review
commit remove
out=$(run)
expect stale stale "$claude/session-review"
out=$(run --no-pull --replace "$claude/session-review")
expect "remove stale" removed "$claude/session-review"

global=$home/.claude/CLAUDE.md
printf 'mine\n' > "$global"
git -C "$repo" remote remove origin
out=$(run --apply --no-pull)
check "instructions need the option" test "$(cat "$global")" = mine
out=$(run --instructions)
expect "instructions check" missing "$global"
check "instructions check changes nothing" test "$(cat "$global")" = mine
out=$(run --instructions --apply --no-pull)
expect "instructions write" written "$global"
check "instructions keep the user text" grep -q '^mine$' "$global"
check "instructions are added" grep -q '^## Code comments$' "$global"
check "no signatures rule is added" grep -q '^## No AI signatures$' "$global"
out=$(run --instructions --apply --no-pull)
expect "instructions twice" ok "$global"
echo after >> "$global"
echo 'new rule' >> "$repo/instructions/global.md"
commit rule
out=$(run --instructions)
expect "instructions change" outdated "$global"
out=$(run --instructions --apply --no-pull)
expect "instructions update" updated "$global"
check "update adds the rule" grep -q '^new rule$' "$global"
check "update keeps the text before" grep -q '^mine$' "$global"
check "update keeps the text after" grep -q '^after$' "$global"
check "one block" test "$(grep -c 'agent-skills:start' "$global")" = 1
cp "$repo/instructions/global.md" "$global"
out=$(run --instructions --apply --no-pull)
check "same unmarked text is not repeated" test "$(grep -c '^## Code comments$' "$global")" = 1
printf '<!-- agent-skills:start -->\nmine\n' > "$global"
out=$(run --instructions --apply --no-pull)
expect "broken markers" broken "$global"
check "broken file is not touched" test "$(wc -l < "$global")" -eq 2

[ $failed = 0 ] && echo "ok skills-sync.sh"
exit $failed

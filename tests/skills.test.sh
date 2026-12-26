#!/bin/sh
# Checks that apply to every skill.
set -eu
cd "$(dirname "$0")/.."
failed=0
fail() { echo "FAIL $1"; failed=1; }

for dir in skills/*/; do
    name=$(basename "$dir")
    file=skills/$name/SKILL.md
    [ -f "$file" ] || { fail "$name: no SKILL.md"; continue; }
    [ "$(sed -n 1p "$file")" = --- ] || fail "$name: no frontmatter"
    [ "$(sed -n "s/^name: *//p" "$file" | head -n 1)" = "$name" ] || fail "$name: name differs from the folder"
    description=$(sed -n "s/^description: *//p" "$file" | head -n 1)
    [ -n "$description" ] && [ ${#description} -le 1024 ] || fail "$name: description is empty or too long"
    [ "$(wc -l < "$file")" -le 90 ] || fail "$name: more than 90 lines"
    for path in $(grep -o 'scripts/[A-Za-z0-9_.-]*[A-Za-z0-9]' "$file" | sort -u); do
        [ "$path" = scripts/ ] || [ -f "skills/$name/$path" ] || fail "$name: $path does not exist"
    done
    grep -q "(skills/$name/SKILL.md)" README.md || fail "$name: not in README.md"
    ls tests/"$name".test.* >/dev/null 2>&1 || fail "$name: no tests/$name.test.*"
done

[ $failed = 0 ] && echo "ok skills"
exit $failed

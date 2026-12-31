#!/bin/sh
# Link the skills of this repository into the skill folders of the assistants.
# Without --apply or --replace it only reports.
set -eu

die() { echo "error: $*" >&2; exit 1; }

main() {
    apply=0 pull=1 pull_failed=0 instructions=0 repo='' targets='' replace=''
    nl='
'
    while [ $# -gt 0 ]; do
        case $1 in
            --apply) apply=1 ;;
            --no-pull) pull=0 ;;
            --instructions) instructions=1 ;;
            --repo|--target|--replace)
                [ $# -ge 2 ] || die "$1 needs a path"
                case $1 in
                    --repo) repo=$2 ;;
                    --target) targets="$targets${2%/}$nl" ;;
                    --replace) replace="$replace${2%/}$nl" ;;
                esac
                shift ;;
            *) die "unknown option: $1" ;;
        esac
        shift
    done

    case $(uname -s) in MINGW*|MSYS*|CYGWIN*) die "on Windows, use sync.ps1" ;; esac

    [ -n "$repo" ] || repo=$(cd "$(dirname "$0")" && cd "$(pwd -P)/../../.." && pwd -P)
    repo=$(cd "$repo" && pwd -P)
    [ -d "$repo/skills" ] && [ -e "$repo/.git" ] || die "not a clone of the skills repository: $repo (use --repo)"

    if [ $apply = 1 ] || [ -n "$replace" ]; then
        branch=$(git -C "$repo" branch --show-current)
        [ "$branch" = main ] || die "the clone is on '$branch', not main"
        [ -z "$(git -C "$repo" status --porcelain)" ] || die "the clone has changes"
        [ $pull = 0 ] || git -C "$repo" pull --ff-only --quiet || pull_failed=1
    fi

    if [ -z "$targets" ]; then
        [ ! -d "$HOME/.claude" ] || targets="$targets$HOME/.claude/skills$nl"
        if [ -d "$HOME/.copilot" ]; then targets="$targets$HOME/.copilot/skills$nl"
        elif [ -d "$HOME/.agents" ]; then targets="$targets$HOME/.agents/skills$nl"; fi
        [ ! -d "$HOME/.gemini" ] || targets="$targets$HOME/.gemini/config/skills$nl"
        [ -n "$targets" ] || die "no assistant found (use --target)"
    fi

    echo "clone: $repo"
    set -f
    IFS=$nl
    for path in $replace; do
        known "$path" || die "not an installed skill: $path (nothing replaced)"
    done
    for target in $targets; do
        set +f
        if [ -d "$target" ] && [ "$(cd "$target" && pwd -P)" = "$repo/skills" ]; then
            die "the target is the clone itself: $target"
        fi
        for source in "$repo"/skills/*/; do
            source=${source%/}
            [ -f "$source/SKILL.md" ] || continue
            sync_one "$source" "$target/${source##*/}"
        done
        for dest in "$target"/*; do
            stale "$dest" || continue
            if wanted "$dest"; then rm "$dest"; echo "removed       $dest"
            else echo "stale         $dest"; fi
        done
    done
    set -f
    [ $instructions = 0 ] || sync_all_instructions
    # The links are useful without the update, but the user must know.
    [ $pull_failed = 0 ] || die "git pull failed: the skills can be out of date"
}

sync_all_instructions() {
    [ -f "$repo/instructions/global.md" ] || die "no instructions/global.md in the clone"
    [ ! -d "$HOME/.claude" ] || sync_instructions "$HOME/.claude/CLAUDE.md"
    [ ! -d "$HOME/.copilot" ] || sync_instructions "$HOME/.copilot/copilot-instructions.md"
    [ ! -d "$HOME/.gemini" ] || sync_instructions "$HOME/.gemini/GEMINI.md"
}

sync_instructions() {
    file=$1
    start='<!-- agent-skills:start -->' end='<!-- agent-skills:end -->'
    wanted_text=$(tr -d '\r' < "$repo/instructions/global.md")
    text='' cr=''
    if [ -f "$file" ]; then
        text=$(tr -d '\r' < "$file")
        ! grep -q "$(printf '\r')" "$file" || cr=$(printf '\r')
    fi
    markers=$(printf '%s\n' "$text" | awk -v start="$start" -v end="$end" '$0 == start { printf "s" } $0 == end { printf "e" }')
    case $markers in
        se)
            current=$(printf '%s\n' "$text" | awk -v start="$start" -v end="$end" '$0 == end { inside = 0 } inside { print } $0 == start { inside = 1 }')
            [ "$current" != "$wanted_text" ] || { echo "ok            $file"; return; }
            state=outdated done_state=updated ;;
        '') state=missing done_state=written ;;
        *) echo "broken        $file"; return ;;
    esac
    [ $apply = 1 ] || { printf '%-13s %s\n' "$state" "$file"; return; }
    new=$(mktemp)
    if [ "$markers" = se ]; then
        awk -v start="$start" -v end="$end" -v source="$repo/instructions/global.md" -v cr="$cr" '
            { line = $0; sub(/\r$/, "", line) }
            line == start {
                print
                while ((getline added < source) > 0) { sub(/\r$/, "", added); print added cr }
                skip = 1
                next
            }
            line == end { skip = 0 }
            !skip' "$file" > "$new"
    else
        {
            [ -z "$text" ] || [ "$text" = "$wanted_text" ] || printf '%s\n%s\n' "$(cat "$file")" "$cr"
            printf '%s\n%s\n%s\n' "$start" "$wanted_text" "$end" | awk -v cr="$cr" '{ print $0 cr }'
        } > "$new"
    fi
    cat "$new" > "$file"
    rm "$new"
    printf '%-13s %s\n' "$done_state" "$file"
}

# A link to a skill that the clone no longer has.
stale() {
    [ -L "$1" ] && [ ! -e "$1" ] || return 1
    case $(readlink "$1") in "$repo"/skills/*) return 0 ;; *) return 1 ;; esac
}

# A path that --replace can act on: a skill of the clone, or a stale link, in a target.
known() {
    case "$nl$targets" in *"$nl${1%/*}$nl"*) ;; *) return 1 ;; esac
    [ -f "$repo/skills/${1##*/}/SKILL.md" ] || stale "$1"
}

wanted() {
    case "$nl$replace" in *"$nl$1$nl"*) return 0 ;; *) return 1 ;; esac
}

link() {
    mkdir -p "$(dirname "$2")" && ln -s "$1" "$2" || return 1
    echo "linked        $2"
}

sync_one() {
    if [ -L "$2" ]; then
        if [ -e "$2" ] && [ "$(cd "$2" && pwd -P)" = "$1" ]; then echo "ok            $2"
        elif wanted "$2"; then
            old=$(readlink "$2")
            rm "$2"
            link "$1" "$2" || { ln -s "$old" "$2"; die "could not link $2, the old link is back"; }
        else echo "other-link    $2 -> $(readlink "$2")"; fi
    elif [ -e "$2" ]; then
        if wanted "$2"; then
            backup="$HOME/.skills-sync-backup/$(date +%Y%m%d-%H%M%S)-$$$(dirname "$2" | tr '/' '_')"
            mkdir -p "$backup"
            mv "$2" "$backup/"
            link "$1" "$2" || { mv "$backup/${2##*/}" "$2"; die "could not link $2, the copy is back"; }
            echo "moved         $2 -> $backup"
        elif diff -rq "$1" "$2" >/dev/null 2>&1; then echo "copy-same     $2"
        else echo "copy-differs  $2"; fi
    elif [ $apply = 1 ]; then link "$1" "$2" || die "could not link $2"
    else echo "missing       $2"; fi
}

main "$@"

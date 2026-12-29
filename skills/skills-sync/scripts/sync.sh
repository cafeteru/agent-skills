#!/bin/sh
# Link the skills of this repository into the skill folders of the assistants.
# Without --apply or --replace it only reports.
set -eu

die() { echo "error: $*" >&2; exit 1; }

main() {
    apply=0 pull=1 pull_failed=0 repo='' targets='' replace=''
    nl='
'
    while [ $# -gt 0 ]; do
        case $1 in
            --apply) apply=1 ;;
            --no-pull) pull=0 ;;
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
    # The links are useful without the update, but the user must know.
    [ $pull_failed = 0 ] || die "git pull failed: the skills can be out of date"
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

#!/bin/sh
# Waits until a GitLab merge request needs attention, prints one EVENT line and exits.
# It only reads from GitLab. What it has already reported is kept in a state file,
# so that running it again does not report the same thing twice.
set -u
command -v jq >/dev/null || { echo "EVENT error: jq is not installed"; exit 1; }

usage() {
    echo "usage: watch.sh <mr-iid> [--interval seconds] [--timeout seconds] [--state file] [--mark]" >&2
    exit 2
}

iid= interval=30 timeout=14400 state= mark=0
while [ $# -gt 0 ]; do
    case $1 in
        --interval) [ $# -ge 2 ] || usage; interval=$2; shift ;;
        --timeout) [ $# -ge 2 ] || usage; timeout=$2; shift ;;
        --state) [ $# -ge 2 ] || usage; state=$2; shift ;;
        --mark) mark=1 ;;
        -*) usage ;;
        *) [ -z "$iid" ] || usage; iid=$1 ;;
    esac
    shift
done
case $iid in '' | *[!0-9]*) usage ;; esac
if [ -z "$state" ]; then
    gitdir=$(git rev-parse --git-dir) || exit 2
    state=$gitdir/mr-autofix-$iid
fi
touch "$state" || exit 2

seen() { grep -qxF "$1" "$state"; }
remember() { echo "$1" >>"$state"; }
forget() {
    grep -v "^$1:" "$state" >"$state.tmp"
    mv "$state.tmp" "$state"
}

# Ids of the comments that are not resolved and were not written by GitLab itself.
comments() {
    json=$(glab api "projects/:id/merge_requests/$iid/discussions?per_page=100" --paginate) || return 1
    printf '%s\n' "$json" |
        jq -r '.[].notes[] | select((.system | not) and ((.resolvable | not) or (.resolved | not))) | .id' |
        tr -d '\r'
}

if [ $mark = 1 ]; then
    ids=$(comments) || exit 1
    for id in $ids; do seen "note:$id" || remember "note:$id"; done
    echo "marked"
    exit 0
fi

elapsed=0 errors=0
while :; do
    if json=$(glab api "projects/:id/merge_requests/$iid") &&
        info=$(printf '%s\n' "$json" |
            jq -r '"\(.state) \(.has_conflicts) \(.sha) \(.head_pipeline.status // "none") \(.head_pipeline.id // 0)"') &&
        ids=$(comments); then
        errors=0
        # shellcheck disable=SC2086
        set -- $(echo "$info" | tr -d '\r')
        mr=$1 conflicts=$2 sha=$3 status=$4 pipeline=$5

        if [ "$mr" != opened ]; then
            echo "EVENT $mr"
            exit 0
        fi
        if [ "$conflicts" = true ] && ! seen "conflicts:$sha"; then
            remember "conflicts:$sha"
            echo "EVENT conflicts sha=$sha"
            exit 0
        fi
        new=
        for id in $ids; do
            seen "note:$id" && continue
            remember "note:$id"
            new="$new $id"
        done
        if [ -n "$new" ]; then
            echo "EVENT comments notes=$(echo "$new" | sed 's/^ //; s/ /,/g')"
            exit 0
        fi
        case $status in
            success | failed | canceled | manual)
                if ! seen "$status:$pipeline"; then
                    remember "$status:$pipeline"
                    echo "EVENT pipeline_$status pipeline=$pipeline"
                    exit 0
                fi
                ;;
            *)
                # A retried job runs again in the same pipeline: report its new result.
                forget success
                forget failed
                forget canceled
                forget manual
                ;;
        esac
    else
        errors=$((errors + 1))
        if [ $errors -ge 5 ]; then
            echo "EVENT error: glab failed 5 times in a row"
            exit 1
        fi
    fi
    if [ "$elapsed" -ge "$timeout" ]; then
        echo "EVENT timeout"
        exit 0
    fi
    sleep "$interval"
    elapsed=$((elapsed + interval))
done

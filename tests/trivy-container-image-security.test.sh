#!/bin/sh
# The skill is only text: check that the rules that protect the user stay in it.
set -eu
file=$(dirname "$0")/../skills/trivy-container-image-security/SKILL.md
failed=0

while IFS= read -r rule; do
    grep -qF "$rule" "$file" || { echo "FAIL trivy-container-image-security: missing rule: $rule"; failed=1; }
done <<'RULES'
Get explicit approval before each local image build
never move to an end-of-life base
avoid ad hoc binary downloads and unverified mirrors
obtain explicit user risk acceptance before publication
Do not silently suppress findings.
Obtain explicit permission before any registry push, pipeline trigger, or deployment.
RULES

[ $failed = 0 ] && echo "ok trivy-container-image-security"
exit $failed

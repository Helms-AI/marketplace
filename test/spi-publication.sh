#!/usr/bin/env bash
set -euo pipefail
source .github/spi-publication.sh
reject() { if "$@"; then echo "unexpected success: $*" >&2; exit 1; fi; }
for name in harness-spi harness-spi-registry harness-spi-architect; do
  candidate "Helms-AI/$name" "$name" 0.9.9 0.10.0
done
reject candidate Helms-AI/other harness-spi 0.1.0 0.2.0
reject candidate Helms-AI/other other 0.1.0 0.2.0
reject candidate Helms-AI/harness-spi harness-spi 0.16.0 0.16.0
reject candidate Helms-AI/harness-spi harness-spi 0.16.0 0.9.0
reject candidate Helms-AI/harness-spi harness-spi 0.16.0 0.16.1-beta
pr='{"state":"OPEN","isDraft":false,"baseRefName":"main","headRefOid":"abc","mergeStateStatus":"CLEAN","reviewDecision":"","reviews":[]}'
checks='[{"name":"public-only","workflowName":"guard","conclusion":"SUCCESS"},{"name":"plugin-versions","workflowName":"guard","conclusion":"SUCCESS"}]'
ready "$pr" "$checks" abc
reject ready "$pr" "$checks" def
reject ready "${pr/CLEAN/BLOCKED}" "$checks" abc
reject ready "$(jq '.reviews=[{state:"CHANGES_REQUESTED"}]' <<<"$pr")" "$checks" abc
reject ready "$pr" '[]' abc
reject ready "$pr" "${checks/SUCCESS/FAILURE}" abc
reject ready "$pr" "${checks/guard/other}" abc
published 'v0.16.1 1234567' '0.16.1' 123456789
reject published 'v0.16.0 1234567' '0.16.1' 123456789
reject published 'v0.16.1 1234567' '0.16.1' 7654321

# Use local git objects to exercise the same comparison as the publisher.
fixture=$(mktemp -d)
trap 'rm -r "$fixture"' EXIT
cd "$fixture"
git init -q
git config user.name Test
git config user.email test@example.invalid
git commit -qm base --allow-empty
folder=plugins/harness-spi
mkdir -p "$folder/.claude-plugin"
echo '{"name":"harness-spi","version":"0.16.1"}' > "$folder/.claude-plugin/plugin.json"
echo 'v0.16.1 1234567' > "$folder/.vendored-from"
git add .
git commit -qm package
blob=$(git rev-parse HEAD:"$folder/.claude-plugin/plugin.json")
curl() {
  case "$*" in
    *contents/vendor.json*) echo '{"enabled":true,"output":[".claude-plugin"]}' ;;
    *git/trees/*) jq -n --arg sha "$blob" '{truncated:false,tree:[{path:".claude-plugin/plugin.json",type:"blob",mode:"100644",sha:$sha}]}' ;;
    *) return 1 ;;
  esac
}
verify_payload harness-spi 0.16.1 123456789 HEAD^ HEAD
reject verify_payload harness-spi 0.16.1 7654321 HEAD^ HEAD
touch unrelated
git add unrelated
git commit -qm unrelated
reject verify_payload harness-spi 0.16.1 123456789 HEAD~2 HEAD
blob=wrong
reject verify_payload harness-spi 0.16.1 123456789 HEAD~2 HEAD^

# A reverse merge authenticated by GITHUB_TOKEN invalidates the checked head
# without triggering new PR checks. Only the three publisher branches opt out.
cd - >/dev/null
filter=$(sed -n "s/.*--jq '\\(.*\\)').*/\\1/p" .github/workflows/reverse-merge.yml)
test -n "$filter"
selected=$(jq -nr '[ "vendor/harness-spi-0.16.1", "vendor/harness-spi-architect-0.6.1",
  "vendor/harness-spi-registry-0.2.2", "vendor/other-1.2.3", "feature",
  "vendor/harness-spi-example-1.0.0" ] | to_entries | map({headRefName:.value,number:.key,mergeable:"MERGEABLE"})' | jq -r "$filter")
[[ "$selected" == $'3\n4\n5' ]]

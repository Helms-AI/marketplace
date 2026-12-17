#!/usr/bin/env bash
# Source only from the trusted marketplace checkout. All predicates fail closed.
candidate() {
  [[ $1 == "Helms-AI/$2" && $2 =~ ^harness-spi(-architect|-registry)?$ ]] &&
    jq -en --arg old "$3" --arg new "$4" '
      def semver: select(test("^(0|[1-9][0-9]*)(\\.(0|[1-9][0-9]*)){2}$")) | split(".") | map(tonumber);
      ($new | semver) > ($old | semver)' >/dev/null
}

ready() {
  jq -en --argjson pr "$1" --argjson checks "$2" --arg sha "$3" '
    ($pr | .state == "OPEN" and .isDraft == false and .baseRefName == "main" and
      .headRefOid == $sha and .mergeStateStatus == "CLEAN" and
      (.reviewDecision == "" or .reviewDecision == "APPROVED") and
      all(.reviews[]; .state != "CHANGES_REQUESTED")) and
    ([$checks[] | select(.workflowName == "guard") | .name] | sort == ["plugin-versions","public-only"]) and
    all($checks[]; .conclusion == "SUCCESS" or .state == "SUCCESS")' >/dev/null
}

published() {
  [[ $1 == "v$2 ${3:0:7}" ]]
}

# Read git objects only. Never execute files from the candidate in a privileged job.
verify_payload() {
  local plugin=$1 version=$2 sha=$3 base=$4 head=$5
  local folder="plugins/$plugin" source="https://api.github.com/repos/Helms-AI/$plugin" paths tree
  published "$(git show "$head:$folder/.vendored-from")" "$version" "$sha" || return 1
  git diff --quiet "$base...$head" -- . ":(exclude)$folder/" || return 1
  git show "$head:$folder/.claude-plugin/plugin.json" |
    jq -e --arg p "$plugin" --arg v "$version" '.name==$p and .version==$v' >/dev/null || return 1
  paths=$(curl -fsS -H 'Accept: application/vnd.github.raw+json' "$source/contents/vendor.json?ref=$sha" |
    jq -ce 'select(.enabled==true) | .output | select(length>0)') || return 1
  tree=$(curl -fsS "$source/git/trees/$sha?recursive=1" |
    jq -er --argjson paths "$paths" 'select(.truncated==false) | .tree[] | select(.type=="blob") |
      .path as $f | select(any($paths[]; . as $p | $f==$p or ($f|startswith($p+"/")))) |
      .mode+" blob "+.sha+"\t"+.path' | LC_ALL=C sort) || return 1
  [[ -n $tree && $tree == "$(git ls-tree -r "$head:$folder" | grep -v $'\t\\.vendored-from$' | LC_ALL=C sort)" ]]
}

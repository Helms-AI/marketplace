#!/usr/bin/env bash
set -euo pipefail
fixture=$(mktemp -d)
trap 'rm -r "$fixture"' EXIT
export GIT_AUTHOR_NAME=Fixture GIT_AUTHOR_EMAIL=fixture@example.invalid
export GIT_COMMITTER_NAME=$GIT_AUTHOR_NAME GIT_COMMITTER_EMAIL=$GIT_AUTHOR_EMAIL
git init -q --bare -b main "$fixture/remote"
git init -q -b main "$fixture/client"
mkdir "$fixture/client/scripts" "$fixture/bin"
source_file="$PWD/scripts/bump.mjs"
cp scripts/bump.mjs "$fixture/client/scripts/"
cat > "$fixture/bin/npx" <<'CLI'
#!/usr/bin/env bash
if [[ "$*" == *--bumped-version* ]]; then echo v1.0.1; else echo '## [1.0.1]'; fi
CLI
chmod +x "$fixture/bin/npx"
export PATH="$fixture/bin:$PATH"
cd "$fixture/client"
git remote add origin "$fixture/remote"
echo 1.0.0 > VERSION
git add .
git commit -qm 'fix: vendor patch'
git push -qu origin main
cat > "$fixture/remote/hooks/update" <<'HOOK'
#!/usr/bin/env bash
[[ $1 != refs/heads/main ]]
HOOK
chmod +x "$fixture/remote/hooks/update"
if node scripts/bump.mjs > "$fixture/log" 2>&1; then exit 1; fi
grep -q 'hook declined' "$fixture/log"
if git ls-remote --exit-code origin refs/tags/v1.0.1; then
  echo 'Tag escaped a rejected branch update' >&2
  exit 1
fi
rm "$fixture/remote/hooks/update"
git clone -q "$fixture/remote" "$fixture/retry"
cd "$fixture/retry"
node scripts/bump.mjs
git --git-dir="$fixture/remote" diff --exit-code main v1.0.1
test "$(git --git-dir="$fixture/remote" show main:VERSION)" = 1.0.1

if [[ -n ${MARKETPLACE_COPIES:-} ]]; then
  for copy in client retry; do
    cmp "$fixture/$copy/scripts/bump.mjs" "$source_file"
    printf '%s/scripts/bump.mjs\n' "$(cd "$fixture/$copy" && pwd -P)" >> "$MARKETPLACE_COPIES"
  done
fi

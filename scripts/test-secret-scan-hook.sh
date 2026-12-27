#!/usr/bin/env bash
# The pre-push secret scan runs on every push. lefthook skips a job when a
# push's files net to nothing, so these push for real, through the job as
# lefthook.yml writes it, with a fake hook-tool.sh recording what gitleaks got.
# Needs `bun install`, for lefthook.
set -euo pipefail

# A hook exports GIT_DIR, which would point every git call below at this repo.
for var in $(git rev-parse --local-env-vars); do unset "$var"; done
export GIT_CONFIG_GLOBAL=/dev/null GIT_AUTHOR_NAME=test GIT_COMMITTER_NAME=test
export GIT_AUTHOR_EMAIL=test@example.invalid GIT_COMMITTER_EMAIL=test@example.invalid
# The pre-push run that calls this may have narrowed lefthook by environment.
unset LEFTHOOK LEFTHOOK_EXCLUDE

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
export LEFTHOOK_BIN="$root/node_modules/.bin/lefthook"
[ -x "$LEFTHOOK_BIN" ] || { echo "no lefthook: run bun install" >&2; exit 1; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

job=$(awk '/^pre-push:/{s=1;next} /^[^ #]/{s=0}
  s && /^    - name: gitleaks$/{p=1;print;next} /^    (- |#)/{p=0} s && p' "$root/lefthook.yml")
[ -n "$job" ] || { echo "FAIL: lefthook.yml has no pre-push gitleaks job" >&2; exit 1; }

git init -q --bare -b main "$tmp/remote.git"
git init -q -b main "$tmp/repo"
cd "$tmp/repo"
git remote add origin "$tmp/remote.git"
mkdir scripts
printf 'pre-push:\n  jobs:\n%s\n' "$job" >lefthook.yml
cat >scripts/hook-tool.sh <<FAKE
#!/usr/bin/env sh
printf '%s\n' "\$*" >>"$tmp/seen"
FAKE
chmod +x scripts/hook-tool.sh
echo kept >kept
git add -A
git commit -qm base
git push -q -u origin main
"$LEFTHOOK_BIN" install >/dev/null

failed=0
# expect <case>: pushes, and wants one scan of the history with no path argument.
expect() {
  : >"$tmp/seen"
  if ! git push -q origin main >"$tmp/log" 2>&1; then
    echo "FAIL: $1: the push failed: $(cat "$tmp/log")"
    failed=1
  elif [ "$(cat "$tmp/seen")" != 'gitleaks git --redact --no-banner --log-opts=--full-history --all --diff-merges=remerge' ]; then
    echo "FAIL: $1: gitleaks got: '$(cat "$tmp/seen")'"
    failed=1
  else
    echo "ok: the secret scan runs on $1"
  fi
}

echo extra >extra
git add extra
git commit -qm extra
expect 'an ordinary push'

echo passing >passing
git add passing
git commit -qm add
git rm -q passing
git commit -qm remove
expect 'a file added and removed again'

git rm -q kept
git commit -qm delete
expect 'a deletion-only push'

exit "$failed"

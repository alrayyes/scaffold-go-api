#!/usr/bin/env bash
# Atomic coverage counters look like synchronisation to the race detector, so a
# -race run that also collects coverage misses races. CI keeps them apart.
set -euo pipefail

cd "$(dirname "$0")/.."
workflow=.github/workflows/ci.yml
failed=0

# The `test` job's commands, with continuation lines joined and comments dropped.
commands=$(sed -n '/^  test:$/,/^  reports:$/p' "$workflow" |
  grep -v '^[[:space:]]*#' |
  sed -e ':join' -e '/\\$/{N;s/\\\n */ /;b join' -e '}')

race=$(grep -E -- ' -race( |$)' <<<"$commands" || true)
if [[ -z $race ]]; then
  echo "FAIL: $workflow: the test job has no -race run"
  failed=1
elif grep -qE -- '-cover' <<<"$race"; then
  echo "FAIL: $workflow: the -race run collects coverage, which hides races"
  failed=1
fi

plain=$(grep -vE -- ' -race( |$)' <<<"$commands" || true)
if ! grep -qE -- '-coverprofile=coverage\.out' <<<"$plain"; then
  echo "FAIL: $workflow: no run without -race writes coverage.out"
  failed=1
fi

exit "$failed"

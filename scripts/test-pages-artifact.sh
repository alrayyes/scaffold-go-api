#!/usr/bin/env bash
# A rerun keeps the earlier attempt's Pages artifact, and deploy-pages fails
# when two share a name, so ci.yml has to name it per run attempt.
set -euo pipefail

cd "$(dirname "$0")/.."
workflow=.github/workflows/ci.yml
# A GitHub expression, matched as written.
# shellcheck disable=SC2016
name='github-pages-${{ github.run_attempt }}'
failed=0

for key in name artifact_name; do
  if ! grep -qxE "[[:space:]]+$key: github-pages-[$]\{\{ github\.run_attempt \}\}" "$workflow"; then
    echo "FAIL: $workflow: want '$key: $name'"
    failed=1
  fi
done

exit "$failed"

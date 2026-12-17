#!/usr/bin/env bash
# The coverage page is ReportGenerator's, not `go tool cover -html`'s, which
# opens on the first file with no total and a legend over its first line.
# The action stays pinned to a commit.
set -euo pipefail

cd "$(dirname "$0")/.."
workflow=.github/workflows/ci.yml
failed=0

if grep -q 'go tool cover -html' scripts/assemble-reports.sh; then
  echo "FAIL: scripts/assemble-reports.sh still writes the stock go tool cover page"
  failed=1
fi
if ! grep -qE 'uses: danielpalme/ReportGenerator-GitHub-Action@[0-9a-f]{40} # ' "$workflow"; then
  echo "FAIL: $workflow: want ReportGenerator-GitHub-Action pinned to a commit SHA"
  failed=1
fi
if ! grep -q 'reporttypes: Html_Light' "$workflow"; then
  echo "FAIL: $workflow: want 'reporttypes: Html_Light'"
  failed=1
fi
if ! grep -q 'viewport' "$workflow"; then
  echo "FAIL: $workflow: want a step that checks the page has a viewport tag"
  failed=1
fi

# The page links back to the reports page. ReportGenerator has no such link, so
# the assembly adds one after it runs.
fixture=$(mktemp)
trap 'rm -f "$fixture"' EXIT
printf '<!DOCTYPE html>\n<html><head><meta name="viewport" content="width=device-width"></head>\n<body class="x"><h1>Summary</h1></body></html>\n' >"$fixture"
if ! scripts/link-coverage-back.sh "$fixture" || ! grep -q 'href="../"' "$fixture"; then
  echo "FAIL: scripts/link-coverage-back.sh did not add a link to ../"
  failed=1
fi
# A second run changes nothing: still exactly one link.
if ! scripts/link-coverage-back.sh "$fixture" || [ "$(grep -c 'href="../"' "$fixture")" -ne 1 ]; then
  echo "FAIL: scripts/link-coverage-back.sh is not safe to run twice"
  failed=1
fi
# A page with no <body> tag is an error.
printf '<p>no body tag</p>\n' >"$fixture"
if scripts/link-coverage-back.sh "$fixture" 2>/dev/null; then
  echo "FAIL: scripts/link-coverage-back.sh passed a page with no <body> tag"
  failed=1
fi
# Alpine CI images have no perl.
if [[ $(grep -v '^[[:space:]]*#' scripts/link-coverage-back.sh) == *perl* ]]; then
  echo "FAIL: scripts/link-coverage-back.sh uses perl; Alpine images don't ship it"
  failed=1
fi
if ! grep -q 'scripts/link-coverage-back.sh' "$workflow"; then
  echo "FAIL: $workflow: want a step that runs scripts/link-coverage-back.sh"
  failed=1
fi

exit "$failed"

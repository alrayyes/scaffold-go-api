#!/usr/bin/env bash
# Report only: prints the functions no main can reach that .deadcode-allow
# doesn't list, and exits 0 whether or not there are any. `unused` in
# golangci-lint skips exported names; deadcode doesn't. A run that breaks still
# fails.
#
# No -test: it would count tests as callers and hide what only they call.
set -euo pipefail

cd "$(dirname "$0")/.."

new=$(
	go tool deadcode -f '{{range .Funcs}}{{printf "%s %s\n" $.Path .Name}}{{end}}' ./... |
		sed '/^$/d' | LC_ALL=C sort -u | LC_ALL=C comm -23 - .deadcode-allow
)

if [ -z "$new" ]; then
	echo "deadcode: nothing new"
else
	echo "deadcode: unreachable from any main and not in .deadcode-allow:"
	printf '%s\n' "$new"
fi

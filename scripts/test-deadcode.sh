#!/usr/bin/env bash
# deadcode.sh only reports: it has to name what's missing from .deadcode-allow,
# pass when it does, and still fail when deadcode itself can't run. A fake go
# stands in for the toolchain.
set -euo pipefail

cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/scripts" "$work/bin"
cp scripts/deadcode.sh "$work/scripts/"
printf 'example.com/a listed\n' >"$work/.deadcode-allow"
failed=0

fake_go() {
	printf '#!/bin/sh\n%s\n' "$1" >"$work/bin/go"
	chmod +x "$work/bin/go"
}

run() {
	status=0
	out=$(PATH="$work/bin:$PATH" bash "$work/scripts/deadcode.sh" 2>&1) || status=$?
}

fake_go "printf 'example.com/b planted\n\nexample.com/a listed\n'"
run
if [ "$status" -ne 0 ] || ! grep -q '^example.com/b planted$' <<<"$out" || grep -q 'listed$' <<<"$out"; then
	echo "FAIL: want only the unlisted function and exit 0, got $status: $out"
	failed=1
fi

fake_go 'echo "no main packages" >&2; exit 1'
run
if [ "$status" -eq 0 ]; then
	echo "FAIL: a broken deadcode run passed: $out"
	failed=1
fi

exit "$failed"

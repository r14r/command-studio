#!/usr/bin/env bash
set -euo pipefail
mkdir -p dist/quality
status=0
rm -f dist/quality/coverage.out dist/quality/coverage.txt dist/quality/coverage.html
go test -coverprofile=dist/quality/coverage.out ./... | tee dist/quality/tests.txt || status=1
if [[ -s dist/quality/coverage.out ]]; then
 go tool cover -func=dist/quality/coverage.out | tee dist/quality/coverage.txt || status=1
 go tool cover -html=dist/quality/coverage.out -o dist/quality/coverage.html || status=1
fi
git ls-files -z '*.go' | xargs -0 gofmt -l | tee dist/quality/gofmt.txt
if [[ "$status" != 0 ]]; then echo "Quality baseline incomplete: tests or coverage generation failed." >&2; fi
exit "$status"

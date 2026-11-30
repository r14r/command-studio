#!/usr/bin/env bash
set -euo pipefail
mkdir -p dist/quality
go test -coverprofile=dist/quality/coverage.out ./...
go tool cover -func=dist/quality/coverage.out | tee dist/quality/coverage.txt
go tool cover -html=dist/quality/coverage.out -o dist/quality/coverage.html
# Report formatting debt without claiming the pre-existing source is formatted.
gofmt -l $(git ls-files '*.go') | tee dist/quality/gofmt.txt

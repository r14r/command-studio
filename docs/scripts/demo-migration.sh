#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
demo="$(mktemp -d)"
trap 'rm -rf -- "$demo"' EXIT
cp examples/legacy-inline/justfile "$demo/justfile"

printf '\n$ command-studio migrate --root DEMO --remove-inline\n'
./dist/command-studio migrate --root "$demo" --remove-inline
sleep 1
printf '\n$ cat DEMO/studio.justfile.yaml\n'
cat "$demo/studio.justfile.yaml"
sleep 1
printf '\n$ command-studio check --root DEMO\n'
./dist/command-studio check --root "$demo"

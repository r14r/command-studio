#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
demo="$(mktemp -d)"
trap 'rm -rf -- "$demo"' EXIT
cp examples/legacy-inline/justfile "$demo/justfile"

printf '\n$ just-wizard migrate --root DEMO --remove-inline\n'
./dist/just-wizard migrate --root "$demo" --remove-inline
sleep 1
printf '\n$ cat DEMO/wizard.justfile.yaml\n'
cat "$demo/wizard.justfile.yaml"
sleep 1
printf '\n$ just-wizard check --root DEMO\n'
./dist/just-wizard check --root "$demo"

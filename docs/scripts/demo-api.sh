#!/usr/bin/env bash
set -euo pipefail
root="$(mktemp -d)"
cp examples/{studio.yaml,justfile,tools.just,demo.py,formats.json} "$root/"
port=18083
./dist/command-studio serve --no-browser --root "$root" --port "$port" >"$root/server.log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; rm -rf "$root"' EXIT
for i in {1..50}; do curl -fsS "http://127.0.0.1:$port/api/workflows" >/dev/null 2>&1 && break; sleep .2; done
curl -fsS "http://127.0.0.1:$port/api/workflows" | python3 -m json.tool
result=$(curl -fsS -X POST "http://127.0.0.1:$port/api/run" -H 'Content-Type: application/json' -H 'X-Studio-Request: 1' -d '{"id":"complete-book","workflow":true,"confirmed":true,"values":{"book":"26","engine":"local","model":"sdxl"}}')
id=$(printf '%s' "$result" | python3 -c 'import json,sys;print(json.load(sys.stdin)["id"])')
for i in {1..50}; do result=$(curl -fsS "http://127.0.0.1:$port/api/run?id=$id"); [[ "$result" != *'"status":"running"'* ]] && break; sleep .2; done
printf '%s\n' "$result" | python3 -m json.tool

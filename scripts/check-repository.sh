#!/usr/bin/env bash
set -euo pipefail
bad=0
while IFS= read -r -d '' path; do
 case "$path" in
  .DS_Store|*/.DS_Store|.studio/*|*/.studio/*|.studio-upload-*/*|*/.studio-upload-*/*|*.sqlite-wal|*.sqlite-shm|frontend/auto-imports.d.ts|frontend/components.d.ts)
   printf 'Tracked generated/runtime file: %s\n' "$path" >&2
   bad=1;;
 esac
done < <(git ls-files -z)
exit "$bad"

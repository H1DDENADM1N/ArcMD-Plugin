#!/usr/bin/env bash
# Builds every plugin for ArcMD's WASI runtime and reports its size.
# ArcMD loads plugins with wazero, so the target is always wasip1/wasm.
set -euo pipefail
cd "$(dirname "$0")/.."

GO=${ARCMD_GO:-go}
export GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0

status=0
for dir in plugins/*/; do
  name=$(basename "$dir")
  if ! (cd "$dir" && "$GO" build -trimpath -ldflags="-s -w" -o plugin.wasm .); then
    echo "FAIL  $name" >&2
    status=1
    continue
  fi
  size=$(wc -c <"$dir/plugin.wasm" | tr -d ' ')
  printf 'ok    %-14s %8d bytes\n' "$name" "$size"
done
exit $status

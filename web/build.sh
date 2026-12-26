#!/bin/sh
# Builds the static site into dist/web: the page, the cryptarot wasm module
# and Go's wasm_exec.js loader. Serve or deploy that directory as-is.
set -eu
cd "$(dirname "$0")/.."
out=dist/web
rm -rf "$out"
mkdir -p "$out"
cp web/index.html web/about.html web/style.css web/app.js "$out/"
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$out/cryptarot.wasm" ./cmd/cryptarot-wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
echo "built $out ($(du -h "$out/cryptarot.wasm" | cut -f1) wasm)"

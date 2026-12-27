#!/bin/sh
# Builds the static site into dist/web: the page, the cryptarot wasm module,
# Go's wasm_exec.js loader and the bespoke pair interpretations. The wasm is
# built without the pairs (-tags nopairs) to keep it small; the page fetches
# classic.pairs.txt (a .txt, so hosts serve it compressed) once it's running.
# Serve or deploy that directory as-is.
set -eu
cd "$(dirname "$0")/.."
out=dist/web
rm -rf "$out"
mkdir -p "$out"
cp web/index.html web/about.html web/style.css web/app.js "$out/"
GOOS=js GOARCH=wasm go build -tags nopairs -trimpath -ldflags="-s -w" -o "$out/cryptarot.wasm" ./cmd/cryptarot-wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
cp deck/decks/classic.pairs "$out/classic.pairs.txt"
echo "built $out ($(du -h "$out/cryptarot.wasm" | cut -f1) wasm, $(du -h "$out/classic.pairs.txt" | cut -f1) pairs)"

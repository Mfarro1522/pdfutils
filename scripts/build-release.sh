#!/usr/bin/env bash
# Builds the release binary: frontend bundle, stripped Go binary and
# UPX packing (the pdfcpu engine alone weighs ~18 MB uncompressed).
set -euo pipefail
cd "$(dirname "$0")/.."

# The build must work from a clean checkout: jobs do not share
# node_modules with the frontend job.
if [ ! -d frontend/node_modules ]; then
  (cd frontend && npm ci)
fi
(cd frontend && npm run build)
mkdir -p build/bin
go build -tags "desktop,production,webkit2_41" -ldflags "-s -w" -trimpath -o build/bin/pdfutils .

if command -v upx >/dev/null; then
  upx --best -q build/bin/pdfutils
else
  echo "warning: upx not found, binary stays uncompressed (~18 MB, over budget)" >&2
fi

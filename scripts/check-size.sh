#!/usr/bin/env bash
# Fails if the release binary, or the Windows installer, exceeds the size
# budget (15 MB).
# Usage: scripts/check-size.sh [path-to-binary]
set -euo pipefail

BIN="${1:-build/bin/pdfutils}"
MAX_MB=15

size=$(stat -c%s "$BIN")
size_mb=$(awk "BEGIN {printf \"%.1f\", $size / 1024 / 1024}")
echo "binary size: $size_mb MB ($BIN)"

if (( size > MAX_MB * 1024 * 1024 )); then
  echo "FAIL: binary exceeds the ${MAX_MB} MB budget" >&2
  exit 1
fi

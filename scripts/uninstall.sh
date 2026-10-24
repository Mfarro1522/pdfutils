#!/usr/bin/env bash
# Removes a pdfutils install made by scripts/install.sh. Only deletes the
# files that script creates, and only if its VERSION marker is present.
#
# Usage: scripts/uninstall.sh
#   PREFIX   install prefix used at install time (default: ~/.local)
set -euo pipefail

PREFIX="${PREFIX:-$HOME/.local}"
DATA_DIR="$PREFIX/share/pdfutils"
APPS_DIR="$PREFIX/share/applications"
MARKER="$DATA_DIR/VERSION"

if [ ! -f "$MARKER" ]; then
  echo "pdfutils is not installed in $PREFIX (no $MARKER)" >&2
  exit 1
fi

version=$(cat "$MARKER")
rm -f "$PREFIX/bin/pdfutils" "$APPS_DIR/pdfutils.desktop" \
  "$DATA_DIR/pdfutils.png" "$MARKER"
rmdir "$DATA_DIR" 2>/dev/null || true

command -v update-desktop-database >/dev/null && update-desktop-database "$APPS_DIR" || true

echo "pdfutils $version uninstalled from $PREFIX"

#!/usr/bin/env bash
# Installs pdfutils for the current user, fully offline (no sudo, no network).
#   - binary        -> $PREFIX/bin/pdfutils
#   - icon, VERSION -> $PREFIX/share/pdfutils/
#   - menu entry    -> $PREFIX/share/applications/pdfutils.desktop
# Re-running it upgrades an existing pdfutils install. It refuses to touch
# a $PREFIX/bin/pdfutils that it did not install.
#
# Usage: scripts/install.sh [--build]   (from the repo root)
#   --build  rebuild build/bin/pdfutils before installing
#   PREFIX   install prefix (default: ~/.local)
set -euo pipefail

PREFIX="${PREFIX:-$HOME/.local}"
SRC_BIN=build/bin/pdfutils
SRC_ICON=build/appicon.png

BIN_DIR="$PREFIX/bin"
DATA_DIR="$PREFIX/share/pdfutils"
APPS_DIR="$PREFIX/share/applications"
MARKER="$DATA_DIR/VERSION"

if [ "${1:-}" = "--build" ] || [ ! -x "$SRC_BIN" ]; then
  WAILS=$(command -v wails || echo "$HOME/go/bin/wails")
  "$WAILS" build -tags webkit2_41
fi

if [ -e "$BIN_DIR/pdfutils" ] && [ ! -f "$MARKER" ]; then
  echo "FAIL: $BIN_DIR/pdfutils exists and was not installed by this script" >&2
  exit 1
fi

version=$(git describe --tags --always --dirty 2>/dev/null || echo unknown)

install -Dm755 "$SRC_BIN" "$BIN_DIR/pdfutils"
install -Dm644 "$SRC_ICON" "$DATA_DIR/pdfutils.png"
install -d "$APPS_DIR"
cat >"$APPS_DIR/pdfutils.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=pdfutils
Comment=Offline PDF tools
Exec=$BIN_DIR/pdfutils
Icon=$DATA_DIR/pdfutils.png
Categories=Office;Utility;
Terminal=false
EOF
echo "$version" >"$MARKER"

command -v update-desktop-database >/dev/null && update-desktop-database "$APPS_DIR" || true

echo "pdfutils $version installed in $PREFIX"
case ":$PATH:" in
  *":$BIN_DIR:"*) ;;
  *) echo "note: $BIN_DIR is not in your PATH" ;;
esac

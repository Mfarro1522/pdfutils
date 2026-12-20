#!/usr/bin/env bash
# Packages the release binary as an AppImage.
#
# Requirements: build-release.sh ran first, and appimagetool (downloaded
# on demand into build/tools on first run).
#
# The AppImage embeds GitHub Releases update information, so AppImage
# managers such as Gear Lever can find and apply new versions. appimagetool
# also writes the matching .zsync file next to the AppImage; both must be
# uploaded to the release.
#   VERSION      version written into the .desktop entry (default: git describe)
#   UPDATE_INFO  update information to embed; set it empty to embed none
#
# Note: the AppImage expects webkit2gtk-4.1 on the target system, like
# any Wails/WebKitGTK app; bundling the webview stack is not attempted.
set -euo pipefail
cd "$(dirname "$0")/.."

APPDIR=build/AppDir
OUT=build/bin/pdfutils-x86_64.AppImage
VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo unknown)}"
UPDATE_INFO="${UPDATE_INFO-gh-releases-zsync|Mfarro1522|pdfutils|latest|pdfutils-*x86_64.AppImage.zsync}"

go run ./scripts/gen-icons

mkdir -p "$APPDIR/usr/bin"
cp build/bin/pdfutils "$APPDIR/usr/bin/pdfutils"

cat >"$APPDIR/AppRun" <<'EOF'
#!/bin/sh
HERE="$(dirname "$(readlink -f "$0")")"
exec "$HERE/usr/bin/pdfutils" "$@"
EOF
chmod +x "$APPDIR/AppRun"

cat >"$APPDIR/pdfutils.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=pdfutils
Comment=Offline PDF toolbox
Exec=pdfutils
Icon=pdfutils
Terminal=false
Categories=Utility;Office;
X-AppImage-Version=$VERSION
EOF

cp build/assets/icon.png "$APPDIR/pdfutils.png"
cp build/assets/icon.png "$APPDIR/.DirIcon"

TOOL=build/tools/appimagetool-x86_64.AppImage
if [ ! -x "$TOOL" ]; then
  mkdir -p build/tools
  curl -sL --max-time 120 -o "$TOOL" \
    https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage
  chmod +x "$TOOL"
fi

ZSYNC="$(basename "$OUT").zsync"
rm -f "$OUT" "$OUT.zsync" "$ZSYNC"
args=()
if [ -n "$UPDATE_INFO" ]; then
  args=(-u "$UPDATE_INFO")
fi
ARCH=x86_64 "$TOOL" --appimage-extract-and-run "${args[@]}" "$APPDIR" "$OUT"
# appimagetool writes the .zsync into the current directory.
if [ -f "$ZSYNC" ]; then
  mv "$ZSYNC" "$OUT.zsync"
fi
if [ -n "$UPDATE_INFO" ] && [ ! -f "$OUT.zsync" ]; then
  echo "FAIL: update information embedded but $OUT.zsync was not generated" >&2
  exit 1
fi
echo "built $OUT ($VERSION)"

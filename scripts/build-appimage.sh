#!/usr/bin/env bash
# Packages the release binary as an AppImage.
#
# Requirements: build-release.sh ran first, and appimagetool (downloaded
# on demand into build/tools on first run).
#
# Note: the AppImage expects webkit2gtk-4.1 on the target system, like
# any Wails/WebKitGTK app; bundling the webview stack is not attempted.
set -euo pipefail
cd "$(dirname "$0")/.."

APPDIR=build/AppDir
OUT=build/bin/pdfutils-x86_64.AppImage

go run ./scripts/gen-icons

mkdir -p "$APPDIR/usr/bin"
cp build/bin/pdfutils "$APPDIR/usr/bin/pdfutils"

cat >"$APPDIR/AppRun" <<'EOF'
#!/bin/sh
HERE="$(dirname "$(readlink -f "$0")")"
exec "$HERE/usr/bin/pdfutils" "$@"
EOF
chmod +x "$APPDIR/AppRun"

cat >"$APPDIR/pdfutils.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=pdfutils
Comment=Offline PDF toolbox
Exec=pdfutils
Icon=pdfutils
Terminal=false
Categories=Utility;Office;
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

rm -f "$OUT"
ARCH=x86_64 "$TOOL" --appimage-extract-and-run "$APPDIR" "$OUT"
echo "built $OUT"

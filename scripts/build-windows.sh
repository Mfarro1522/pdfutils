#!/usr/bin/env bash
# Builds the Windows release: the executable and its per-user installer.
# Runs on Windows (Git Bash) and on Linux, since the Windows build of
# Wails needs no cgo.
#
# Requirements: Go, Node and makensis (NSIS 3.13 or later) on PATH.
#
# Output: build/bin/pdfutils.exe and
#         build/bin/pdfutils-windows-amd64-setup.exe
#
# The version comes from info.productVersion in wails.json, which
# release-please keeps up to date. The executable is not packed with
# UPX: antivirus software flags packed executables, and the installer
# already compresses it.
set -euo pipefail
cd "$(dirname "$0")/.."

SETUP=build/bin/pdfutils-windows-amd64-setup.exe

if ! command -v makensis >/dev/null; then
  echo "FAIL: makensis not found; install NSIS 3.13 or later (winget install NSIS.NSIS) and put it on PATH" >&2
  exit 1
fi
NSIS=$(makensis -VERSION)
if [ "$(printf '%s\n' v3.13 "$NSIS" | sort -V | head -1)" != v3.13 ]; then
  echo "warning: NSIS $NSIS is older than v3.13; Windows Defender may flag the uninstaller it generates, do not publish this build" >&2
fi

if [ ! -d frontend/node_modules ]; then
  (cd frontend && npm ci)
fi
(cd frontend && npm run build)

rm -f "$SETUP"
WAILS=$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v2)
# -s -skipbindings: the frontend is already built and the bindings are
#   committed; generating them would need the webview of the host system.
# -webview2 error: a missing WebView2 runtime is reported, never
#   downloaded by the app. Only the installer may fetch it.
go run "github.com/wailsapp/wails/v2/cmd/wails@$WAILS" build \
  -platform windows/amd64 -s -skipbindings -trimpath \
  -webview2 error -nsis -installscope user

if [ ! -f "$SETUP" ]; then
  echo "FAIL: $SETUP was not generated" >&2
  exit 1
fi
echo "built $SETUP"

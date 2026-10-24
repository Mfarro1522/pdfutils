#!/usr/bin/env bash
# Measures the performance baseline of the release build and FAILS when
# a budget from docs/perf-baseline.md is exceeded:
#   - binary size  < 15 MB
#   - startup      < 1 s   (Go side, until Wails OnStartup)
#   - idle RAM     < 350 MB, measured as the sum of PSS over the whole
#     app process tree (main + WebKit helper processes)
#
# Requires a graphical session: the app opens a real window.
# Measures the CURRENT release binary; build it first with
# scripts/build-release.sh.
# Usage: scripts/perf/measure.sh   (from the repo root)
set -euo pipefail

BIN=build/bin/pdfutils
MAX_SIZE_MB=15
MAX_STARTUP_MS=1000
MAX_PSS_MB=350

LOG=$(mktemp)
"$BIN" >"$LOG" 2>&1 &
PID=$!
trap 'kill "$PID" 2>/dev/null || true' EXIT

# Wait for the startup log line (5 s timeout).
startup_raw=""
for _ in $(seq 1 50); do
  startup_raw=$(grep -oE 'elapsed=[0-9.]+(ms|s)' "$LOG" | head -1 | cut -d= -f2 || true)
  [ -n "$startup_raw" ] && break
  sleep 0.1
done
if [ -z "$startup_raw" ]; then
  echo "FAIL: no startup report within 5 s" >&2
  exit 1
fi
startup_ms=$(awk -v s="$startup_raw" 'BEGIN {
  if (s ~ /ms$/) { sub("ms$", "", s); printf "%.0f", s }
  else { sub("s$", "", s); printf "%.0f", s * 1000 }
}')

# Let the window settle, then measure.
sleep 2

# Collect the whole process tree: the WebKit helpers are children.
tree() { local p=$1 c; echo "$p"; for c in $(pgrep -P "$p" 2>/dev/null); do tree "$c"; done; }
pids=$(tree "$PID")
pss_kb=$(for p in $pids; do
  awk '/^Pss:/ {print $2}' "/proc/$p/smaps_rollup" 2>/dev/null || true
done | awk '{s+=$1} END {print s+0}')
pss_mb=$(awk "BEGIN {printf \"%.0f\", $pss_kb / 1024}")
proc_count=$(echo "$pids" | wc -w)
size_mb=$(awk "BEGIN {printf \"%.1f\", $(stat -c%s "$BIN") / 1024 / 1024}")

fail=0
check() { # name, value, budget, verdict
  if [ "$4" = ok ]; then echo "$1: $2 ($3) — PASS"; else echo "$1: $2 ($3) — FAIL"; fail=1; fi
}
[ $(awk "BEGIN {print ($size_mb < $MAX_SIZE_MB)}") = 1 ] && size_ok=ok || size_ok=bad
[ "$startup_ms" -lt "$MAX_STARTUP_MS" ] && startup_ok=ok || startup_ok=bad
[ "$pss_mb" -lt "$MAX_PSS_MB" ] && pss_ok=ok || pss_ok=bad

check "binary size" "$size_mb MB" "< $MAX_SIZE_MB MB" "$size_ok"
check "startup" "$startup_ms ms" "< $MAX_STARTUP_MS ms" "$startup_ok"
check "idle RAM (PSS, $proc_count processes)" "$pss_mb MB" "< $MAX_PSS_MB MB" "$pss_ok"

exit "$fail"

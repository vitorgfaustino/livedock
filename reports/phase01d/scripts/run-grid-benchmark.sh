#!/usr/bin/env bash
# Runs one CamDeck grid benchmark scenario.
# Usage: ADB_SERIAL=<serial> run-grid-benchmark.sh LABEL WARMUP DURATION URL [URL ...]
# UI coordinates match the 1280x800 landscape reference layout.
set -euo pipefail

: "${ADB_SERIAL:?set ADB_SERIAL to the adb device serial}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
: "${OUTPUT_DIR:?set OUTPUT_DIR to a scratch directory for CSV and logs}"
ROOT="$OUTPUT_DIR"
LABEL="$1"; WARM="$2"; DUR="$3"; shift 3
mkdir -p "$ROOT/runs"

adb -s "$ADB_SERIAL" shell am force-stop net.homepanellite.app
sleep 1
adb -s "$ADB_SERIAL" shell am start -W -n net.homepanellite.app/.MainActivity >/dev/null
sleep 1.5
adb -s "$ADB_SERIAL" shell input tap 1233 75
sleep 1
if ! adb -s "$ADB_SERIAL" shell dumpsys activity activities | grep -q 'mResumedActivity.*MultiActivity'; then
  echo "ERROR: MultiActivity did not open" >&2
  exit 1
fi
adb -s "$ADB_SERIAL" shell input tap 500 21
sleep 0.5
first=1
for url in "$@"; do
  if [ "$first" -eq 0 ]; then adb -s "$ADB_SERIAL" shell input keyevent 66; fi
  adb -s "$ADB_SERIAL" shell input text "$url"
  first=0
done
sleep 0.5

adb -s "$ADB_SERIAL" logcat -c
adb -s "$ADB_SERIAL" shell date +%s > "$ROOT/runs/$LABEL.device_start"
adb -s "$ADB_SERIAL" shell input tap 1065 27
sleep 1
if adb -s "$ADB_SERIAL" shell dumpsys input_method | grep -q 'mInputShown=true'; then
  adb -s "$ADB_SERIAL" shell input keyevent 4
fi
sleep 2
adb -s "$ADB_SERIAL" exec-out screencap -p > "$ROOT/runs/$LABEL.warmup.png"
echo "warmup_start=$(date +%T) label=$LABEL streams=$#"
sleep "$WARM"
python3 "$SCRIPT_DIR/sample-resources.py" --serial "$ADB_SERIAL" --duration "$DUR" \
  --label "$LABEL" --out "$ROOT/runs/$LABEL.csv" | tee "$ROOT/runs/$LABEL.summary"
adb -s "$ADB_SERIAL" shell date +%s > "$ROOT/runs/$LABEL.device_end"
adb -s "$ADB_SERIAL" logcat -d -v threadtime -s CamDeckApp:I > "$ROOT/runs/$LABEL.logcat"
adb -s "$ADB_SERIAL" shell input tap 1186 27
echo "stopped_at=$(date +%T)"

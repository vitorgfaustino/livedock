#!/usr/bin/env bash
#
# HomePanel Lite - Fase 03
# Amostragem de um cenario do protótipo. SOMENTE LEITURA no tablet.
#
# Uso: ./phase03-benchmark.sh <rotulo> <duracao_segundos>
# Ex.: ./phase03-benchmark.sh app-open 120
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
LABEL="${1:-}"
DURATION="${2:-120}"
OUT="$ROOT/reports/phase03/benchmarks/$LABEL"
INTERVAL=20

if [ -z "$LABEL" ]; then
  echo "Uso: $0 <rotulo> <duracao_segundos>" >&2
  exit 2
fi
mkdir -p "$OUT"

adb get-state >/dev/null 2>&1 || { echo "ADB sem dispositivo" >&2; exit 1; }

cap() {
  local name="$1" cmd="$2"
  adb shell "$cmd" > "$OUT/$name.txt" 2>&1
}

cap identity '
  echo "host_time=$(date -u +%FT%TZ)"
  echo "uptime=$(cat /proc/uptime)"
  echo "boot_id=$(cat /proc/sys/kernel/random/boot_id)"
  echo "boot_completed=$(getprop sys.boot_completed)"
  echo "selinux=$(getenforce)"
  echo "verifiedboot=$(getprop ro.boot.verifiedbootstate)"
  echo "flash_locked=$(getprop ro.boot.flash.locked)"
  echo "battery_level=$(dumpsys battery | sed -n "s/.*level: //p" | head -1)"
  echo "battery_temp=$(dumpsys battery | sed -n "s/.*temperature: //p" | head -1)"
'

cap app_state 'dumpsys activity activities | grep -m1 mResumedActivity; pidof net.homepanellite.app || true; dumpsys package net.homepanellite.app | grep -m1 versionName'
cap meminfo 'dumpsys meminfo'
cap proc-meminfo 'cat /proc/meminfo'
cap app-meminfo 'dumpsys meminfo net.homepanellite.app'
cap thermal 'dumpsys thermalservice'
cap ps 'ps -A -o USER,PID,PPID,VSZ,RSS,STAT,NAME'
cap top 'top -b -n 1 -m 25 -o PID,USER,PR,NI,RES,S,%CPU,%MEM,TIME+,ARGS'
cap media 'dumpsys media.player | grep -E "c2\\.allwinner\\.(avc|hevc|mjpeg)|OMX\\.allwinner" | sort -u'
cap crash 'logcat -d -b crash -t 120'

# Campanha de CPU: duracao total, amostras a cada 20 s.
SAMPLES=$((DURATION / INTERVAL + 1))
{
  echo "# Campanha de CPU - $LABEL - ${DURATION}s - amostras a cada ${INTERVAL}s"
  for i in $(seq 0 $((SAMPLES - 1))); do
    echo "===== amostra $i host=$(date -u +%FT%TZ) ====="
    adb shell 'echo "uptime=$(cat /proc/uptime)"; cat /proc/stat | head -5; cat /proc/loadavg; for c in 0 1 2 3; do echo "cpu$c cur=$(cat /sys/devices/system/cpu/cpu$c/cpufreq/scaling_cur_freq 2>/dev/null)"; done'
    echo "--- top ---"
    adb shell 'top -b -n 1 -m 20 -o PID,USER,PR,NI,RES,S,%CPU,%MEM,TIME+,ARGS' 2>/dev/null
    if [ "$i" -lt $((SAMPLES - 1)) ]; then sleep "$INTERVAL"; fi
  done
  echo "# fim host=$(date -u +%FT%TZ)"
} > "$OUT/cpu-campaign.txt" 2>&1

echo "Cenário '$LABEL' concluído em $OUT"

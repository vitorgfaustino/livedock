#!/usr/bin/env bash
#
# HomePanel Lite - Fase 02
# Snapshot de metricas SOMENTE LEITURA.
#
# Uso: ./phase02-snapshot.sh <diretorio_de_saida>
#
# Nao altera o tablet: getprop, dumpsys, cat, ps, top, pm list.
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
OUT="${1:-$ROOT/reports/phase02/pre-state}"
mkdir -p "$OUT"

cap() {
  local name="$1" cmd="$2"
  adb shell "$cmd" > "$OUT/$name.txt" 2>&1
}

cap identity '
  echo "host_time=$(date -u +%FT%TZ)"
  echo "model=$(getprop ro.product.model)"
  echo "build=$(getprop ro.build.id)"
  echo "firmware=$(getprop ro.fota.version)"
  echo "android=$(getprop ro.build.version.release)"
  echo "sdk=$(getprop ro.build.version.sdk)"
  echo "patch=$(getprop ro.build.version.security_patch)"
  echo "uptime=$(cat /proc/uptime)"
  echo "boot_id=$(cat /proc/sys/kernel/random/boot_id)"
  echo "loadavg=$(cat /proc/loadavg)"
  echo "verifiedboot=$(getprop ro.boot.verifiedbootstate)"
  echo "flash_locked=$(getprop ro.boot.flash.locked)"
  echo "verity=$(getprop ro.boot.veritymode)"
  echo "selinux=$(getenforce)"
  echo "boot_completed=$(getprop sys.boot_completed)"
'

adb shell pm list packages -e 2>/dev/null | tr -d '\r' > "$OUT/packages-enabled.txt"
adb shell pm list packages -d 2>/dev/null | tr -d '\r' > "$OUT/packages-disabled.txt"
echo "$(wc -l < "$OUT/packages-enabled.txt" | tr -d ' ') habilitados" > "$OUT/packages-count.txt"
echo "$(wc -l < "$OUT/packages-disabled.txt" | tr -d ' ') desabilitados" >> "$OUT/packages-count.txt"

cap meminfo 'dumpsys meminfo'
cap proc-meminfo 'cat /proc/meminfo'
cap cpuinfo 'dumpsys cpuinfo'
cap thermal 'dumpsys thermalservice'
cap battery 'dumpsys battery'
cap ps 'ps -A -o USER,PID,PPID,VSZ,RSS,STAT,NAME'
cap top 'top -b -n 1 -m 25 -o PID,USER,PR,NI,RES,S,%CPU,%MEM,TIME+,ARGS'
cap media-services 'service list | grep -iE "media|codec|drm"'
cap media-codecs 'dumpsys media.player | grep -E "c2\\.allwinner\\.(avc|hevc|mjpeg)|OMX\\.allwinner" | sort -u'
cap media-resource 'dumpsys media.resource_manager | head -20'
cap webview 'dumpsys webviewupdate | grep -E "Current WebView package|Multiprocess enabled|Preferred WebView"'
cap launcher 'cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.HOME'
cap ime 'settings get secure default_input_method'
cap defaults '
  echo "--- image ---"; cmd package resolve-activity --brief -a android.intent.action.VIEW -d content://media/external/images/media/1 -t image/jpeg 2>&1
  echo "--- video ---"; cmd package resolve-activity --brief -a android.intent.action.VIEW -d content://media/external/video/media/1 -t video/mp4 2>&1
  echo "--- open_document ---"; cmd package resolve-activity --brief -a android.intent.action.OPEN_DOCUMENT -t "*/*" 2>&1
  echo "--- assistant ---"; settings get secure assistant
'
cap crash 'logcat -d -b crash -t 120'
cap cpufreq '
  for c in 0 1 2 3; do
    echo "cpu$c cur=$(cat /sys/devices/system/cpu/cpu$c/cpufreq/scaling_cur_freq 2>/dev/null)"
  done
'

# Campanha de CPU: 4 amostras, 3 janelas de 20 s.
{
  echo "# Campanha de CPU - 4 amostras, intervalo de 20 s"
  for i in 0 1 2 3; do
    echo "===== amostra $i host=$(date -u +%FT%TZ) ====="
    adb shell 'echo "uptime=$(cat /proc/uptime)"; cat /proc/stat | head -5; cat /proc/loadavg; for c in 0 1 2 3; do echo "cpu$c cur=$(cat /sys/devices/system/cpu/cpu$c/cpufreq/scaling_cur_freq 2>/dev/null)"; done'
    echo "--- top ---"
    adb shell 'top -b -n 1 -m 20 -o PID,USER,PR,NI,RES,S,%CPU,%MEM,TIME+,ARGS' 2>/dev/null
    [ "$i" -lt 3 ] && sleep 20
  done
  echo "# fim host=$(date -u +%FT%TZ)"
} > "$OUT/cpu-campaign.txt" 2>&1

echo "Snapshot concluido em $OUT"

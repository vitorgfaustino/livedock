#!/usr/bin/env bash
#
# HomePanel Lite - Fase 02
# Validacao pos-reboot, somente leitura (exceto abrir Settings para teste).
#
# Uso: ./phase02-postcheck.sh
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
OUT="$ROOT/reports/phase02/tests/post-reboot.txt"

{
  echo "=== Validacao pos-reboot $(date -u +%FT%TZ) ==="
  echo "adb=$(adb get-state)"
  adb shell '
    echo "uptime=$(cat /proc/uptime)"
    echo "boot_id=$(cat /proc/sys/kernel/random/boot_id)"
    echo "boot_completed=$(getprop sys.boot_completed)"
    echo "verifiedboot=$(getprop ro.boot.verifiedbootstate)"
    echo "flash_locked=$(getprop ro.boot.flash.locked)"
    echo "verity=$(getprop ro.boot.veritymode)"
    echo "selinux=$(getenforce)"
    echo "patch=$(getprop ro.build.version.security_patch)"
  '
  echo "habilitados=$(adb shell pm list packages -e | wc -l | tr -d ' ') desabilitados=$(adb shell pm list packages -d | wc -l | tr -d ' ')"
  echo "--- alterados ---"
  adb shell 'pm list packages -d | grep -E "vending|googlequicksearchbox|chromecast|mediahome|wellbeing|nbu.files|bard"'
  echo "--- protegidos ---"
  for p in com.google.android.gms com.google.android.gsf com.google.android.verifier com.google.android.setupwizard com.google.android.webview com.google.android.inputmethod.latin com.android.chrome com.android.launcher3 com.android.systemui com.android.settings com.android.phone com.teclast.update com.cghs.stresstest com.clock.pt1.keeptesting com.sktl.pcbtest com.softwinner.dragonatt com.softwinner.awmanager com.allwinnertech.packageoverride com.anydesk.anydeskandroid com.anydesk.adcontrol.ad1 com.google.android.documentsui com.google.android.packageinstaller com.google.android.apps.photos; do
    if adb shell pm list packages -e | grep -qx "package:$p"; then echo "$p=enabled"; else echo "$p=NOT_ENABLED"; fi
  done
  echo "--- interface ---"
  adb shell '
    echo -n "home="; cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.HOME | tail -1
    echo -n "ime="; settings get secure default_input_method
    echo -n "webview="; dumpsys webviewupdate | grep -m1 "Current WebView package"
    echo -n "wifi="; dumpsys wifi | grep -m1 -E "Wi-Fi is (enabled|disabled)"
    echo -n "image="; cmd package resolve-activity --brief -a android.intent.action.VIEW -d content://media/external/images/media/1 -t image/jpeg | tail -1
    echo -n "open_document="; cmd package resolve-activity --brief -a android.intent.action.OPEN_DOCUMENT -t "*/*" | tail -1
    for k in window_animation_scale transition_animation_scale animator_duration_scale; do echo "$k=$(settings get global $k)"; done
  '
  echo "--- settings abre ---"
  adb shell 'am start -W -n com.android.settings/.Settings -f 0x10000000' 2>&1 | grep -E 'Status|Activity'
  sleep 2
  adb shell 'dumpsys window | grep -m1 mCurrentFocus'
  adb shell input keyevent KEYCODE_HOME
  echo "--- midia ---"
  adb shell 'service list | grep -E "media.player|media.extractor|media.resource_manager|media.metrics"; ps -A | grep -E "media.codec|media.swcodec|android.hardware.media.aw.c2"; dumpsys media.player | grep -E "c2\\.allwinner\\.(avc|hevc|mjpeg)" | sort -u'
  echo "--- processos remanescentes do grupo ---"
  adb shell 'ps -A | grep -E "chromecast|mediahome|wellbeing|nbu.files|bard|vending|googlequicksearchbox" || echo "nenhum"'
  echo "--- crashes ---"
  adb shell 'logcat -d -b crash -t 150' | tail -30
  echo "--- erros recentes ---"
  adb shell 'logcat -d -t 1200' | grep -E 'FATAL EXCEPTION|ANR in|Force finishing|Google Play services.*(stopped|crash)|com.google.android.gms.*died' | tail -20 || echo "nenhum"
} > "$OUT" 2>&1

echo "Postcheck salvo em $OUT"

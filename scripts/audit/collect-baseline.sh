#!/usr/bin/env bash
#
# HomePanel Lite - Fase 01
# Coleta de baseline SOMENTE LEITURA via ADB.
#
# Nenhum comando deste script altera o estado do tablet:
# apenas getprop, dumpsys, cat, ls, df, ps, top, settings get e
# consultas de listagem do pm/cmd.
#
# Uso: ./collect-baseline.sh [diretorio_de_saida]
# Padrao: reports/baseline/raw
set -u

RAW="${1:-reports/baseline/raw}"
LOG="$RAW/00-comandos.log"
mkdir -p "$RAW"

: > "$LOG"

note() {
  printf '%s\n' "$*" >> "$LOG"
}

# sh <arquivo> <nome> <comando...>
sh_cap() {
  local name="$1"; shift
  local cmd="$*"
  note "### $(date -u +%Y-%m-%dT%H:%M:%SZ) | adb shell $cmd"
  adb shell "$cmd" > "$RAW/$name.txt" 2>&1
  local rc=$?
  note "--- exit=$rc bytes=$(wc -c < "$RAW/$name.txt" | tr -d ' ')"
}

host_cap() {
  local name="$1"; shift
  note "### $(date -u +%Y-%m-%dT%H:%M:%SZ) | $*"
  "$@" > "$RAW/$name.txt" 2>&1
  note "--- exit=$? bytes=$(wc -c < "$RAW/$name.txt" | tr -d ' ')"
}

note "HomePanel Lite - coleta de baseline (somente leitura)"
note "Host: $(uname -a)"
note "ADB: $(adb version | head -1)"
note "Inicio: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
note ""

# ---------- 6.1 Ambiente ----------
host_cap 01-adb-devices adb devices -l
host_cap 02-adb-version adb version

sh_cap 03-getprop-all "getprop"
sh_cap 04-identidade "getprop ro.product.manufacturer; getprop ro.product.model; getprop ro.product.device; getprop ro.product.board; getprop ro.product.name; getprop ro.build.fingerprint; getprop ro.build.display.id; getprop ro.build.version.release; getprop ro.build.version.sdk; getprop ro.build.version.security_patch; getprop ro.build.date; getprop ro.build.type; getprop ro.build.tags"
sh_cap 05-kernel "uname -a; cat /proc/version; getprop ro.kernel.version"
sh_cap 06-abis "getprop ro.product.cpu.abi; getprop ro.product.cpu.abilist; getprop ro.product.cpu.abilist32; getprop ro.product.cpu.abilist64; getprop ro.zygote"
sh_cap 07-boot-security "getprop ro.boot.verifiedbootstate; getprop ro.boot.flash.locked; getprop ro.boot.veritymode; getprop ro.boot.vbmeta.device_state; getprop ro.boot.warranty_bit; getprop ro.secure; getprop ro.debuggable; getprop ro.adb.secure; getprop ro.boot.selinux; getenforce; cat /sys/fs/selinux/enforce 2>/dev/null; getprop ro.build.selinux"
sh_cap 08-treble-dsu-particoes "getprop ro.treble.enabled; getprop ro.build.version.preview_sdk; getprop ro.dynamic_partitions; getprop ro.boot.dynamic_partitions; getprop ro.boot.slot_suffix; getprop ro.boot.slot; getprop ro.boot.slot_count; getprop ro.virtual_ab.enabled; getprop ro.virtual_ab.retrofit; getprop ro.boot.dsu; getprop ro.gsid.image_running; getprop ro.gsis; getprop ro.boot.dynamic_partitions_retrofit; getprop ro.product.first_api_level; getprop ro.board.platform; getprop ro.hardware; getprop ro.soc.manufacturer; getprop ro.soc.model; ls -l /dev/block/by-name 2>/dev/null; cat /proc/partitions"
sh_cap 09-slot-e-boot "getprop | grep -E 'boot|slot|vbmeta|verity|dm-verity'"
sh_cap 10-display "wm size; wm density; dumpsys display | head -80"

# ---------- 6.2 Desempenho ----------
sh_cap 11-meminfo "cat /proc/meminfo; echo '--- swaps ---'; cat /proc/swaps"
sh_cap 12-zram "ls -l /sys/block/zram0/ 2>/dev/null; cat /sys/block/zram0/disksize 2>/dev/null; cat /sys/block/zram0/mem_used_total 2>/dev/null; cat /sys/block/zram0/comp_algorithm 2>/dev/null; cat /sys/block/zram0/mm_stat 2>/dev/null; getprop | grep -i zram"
sh_cap 13-dumpsys-meminfo "dumpsys meminfo"
sh_cap 14-procstats "dumpsys procstats --hours 3"
sh_cap 15-cpuinfo "cat /proc/cpuinfo; echo '--- loadavg ---'; cat /proc/loadavg; echo '--- uptime ---'; cat /proc/uptime; echo '--- online ---'; cat /sys/devices/system/cpu/online; cat /sys/devices/system/cpu/possible"
sh_cap 16-cpufreq "for c in /sys/devices/system/cpu/cpu[0-9]*; do echo \"== \$c\"; cat \$c/cpufreq/scaling_cur_freq 2>/dev/null; cat \$c/cpufreq/scaling_min_freq 2>/dev/null; cat \$c/cpufreq/scaling_max_freq 2>/dev/null; cat \$c/cpufreq/cpuinfo_min_freq 2>/dev/null; cat \$c/cpufreq/cpuinfo_max_freq 2>/dev/null; cat \$c/cpufreq/scaling_governor 2>/dev/null; cat \$c/cpufreq/scaling_available_governors 2>/dev/null; cat \$c/cpufreq/scaling_available_frequencies 2>/dev/null; done"
sh_cap 17-cpufreq-policy "for p in /sys/devices/system/cpu/cpufreq/policy*; do echo \"== \$p\"; ls \$p 2>/dev/null; cat \$p/affected_cpus 2>/dev/null; cat \$p/scaling_cur_freq 2>/dev/null; cat \$p/scaling_max_freq 2>/dev/null; cat \$p/scaling_governor 2>/dev/null; done"
sh_cap 18-dumpsys-cpuinfo "dumpsys cpuinfo"
sh_cap 19-thermal "for z in /sys/class/thermal/thermal_zone*; do printf '%s ' \$z; cat \$z/type 2>/dev/null; printf '  temp='; cat \$z/temp 2>/dev/null; done; echo '--- cooling ---'; for c in /sys/class/thermal/cooling_device*; do printf '%s ' \$c; cat \$c/type 2>/dev/null; printf '  cur='; cat \$c/cur_state 2>/dev/null; printf ' max='; cat \$c/max_state 2>/dev/null; done"
sh_cap 20-thermalservice "dumpsys thermalservice"
sh_cap 21-battery "dumpsys battery; echo '--- power ---'; dumpsys power | head -60"
sh_cap 22-storage "df -h; echo '--- mounts ---'; cat /proc/mounts; echo '--- diskstats ---'; dumpsys diskstats"
sh_cap 23-storage-detail "ls -l /data 2>/dev/null | head; echo '--- fstype ---'; mount | grep -E 'data|sdcard|emulated'; echo '--- df -i ---'; df -i"
sh_cap 24-servicos-dumpsys "dumpsys -l"
sh_cap 25-servicos-service-list "service list"
sh_cap 26-ps "ps -A -o USER,PID,PPID,VSZ,RSS,STAT,NAME 2>/dev/null || ps -A"
sh_cap 27-top-1 "top -b -n 1 -m 25 -o PID,USER,PR,NI,VIRT,RES,SHR,S,%CPU,%MEM,TIME+,ARGS 2>/dev/null || top -b -n 1 -m 25"
sh_cap 28-proc-stat-1 "cat /proc/stat"
sh_cap 29-proc-pidstat-1 "cat /proc/pressure/cpu 2>/dev/null; cat /proc/pressure/memory 2>/dev/null; cat /proc/pressure/io 2>/dev/null"

note "Aguardando 30 s para a segunda janela de amostragem..."
sleep 30
sh_cap 30-top-2 "top -b -n 1 -m 25 -o PID,USER,PR,NI,VIRT,RES,SHR,S,%CPU,%MEM,TIME+,ARGS 2>/dev/null || top -b -n 1 -m 25"
sh_cap 31-proc-stat-2 "cat /proc/stat; echo '--- vmstat ---'; cat /proc/vmstat | grep -E 'pgfault|pgmajfault|pswpin|pswpout|pgscan|pgsteal|oom'"
sh_cap 32-cpufreq-2 "for c in /sys/devices/system/cpu/cpu[0-9]*; do printf '%s ' \$c; cat \$c/cpufreq/scaling_cur_freq 2>/dev/null; done"

note "Aguardando mais 30 s para a terceira janela de amostragem..."
sleep 30
sh_cap 33-top-3 "top -b -n 1 -m 25 -o PID,USER,PR,NI,VIRT,RES,SHR,S,%CPU,%MEM,TIME+,ARGS 2>/dev/null || top -b -n 1 -m 25"
sh_cap 34-proc-stat-3 "cat /proc/stat"
sh_cap 35-dumpsys-cpuinfo-2 "dumpsys cpuinfo"
sh_cap 36-cpufreq-3 "for c in /sys/devices/system/cpu/cpu[0-9]*; do printf '%s ' \$c; cat \$c/cpufreq/scaling_cur_freq 2>/dev/null; done"
sh_cap 37-thermal-2 "for z in /sys/class/thermal/thermal_zone*; do printf '%s ' \$z; cat \$z/type 2>/dev/null; printf '  temp='; cat \$z/temp 2>/dev/null; done"

# ---------- 6.3 Inventario de aplicativos ----------
sh_cap 40-pacotes-sistema "pm list packages -s"
sh_cap 41-pacotes-terceiros "pm list packages -3"
sh_cap 42-pacotes-desabilitados "pm list packages -d"
sh_cap 43-pacotes-habilitados "pm list packages -e"
sh_cap 44-pacotes-todos "pm list packages -f"
sh_cap 45-usuarios "pm list users; echo '--- user 0 ---'; pm list packages --user 0"
sh_cap 46-pacotes-user0-desabilitados "pm list packages --user 0 -d"
sh_cap 47-dumpsys-package "dumpsys package"
sh_cap 48-launcher "cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.HOME; echo '--- preferred ---'; cmd package query-activities --brief -a android.intent.action.MAIN -c android.intent.category.HOME 2>/dev/null || pm query-activities -a android.intent.action.MAIN -c android.intent.category.HOME"
sh_cap 49-ime "settings get secure default_input_method; settings get secure enabled_input_methods; ime list -a -s 2>/dev/null; dumpsys input_method | grep -E 'mCurMethodId|mCurId|mBoundToMethod|mInputShown'"
sh_cap 50-webview "cmd webviewupdate getCurrentWebViewPackage 2>/dev/null; dumpsys webviewupdate"
sh_cap 51-gms-e-gsf "dumpsys package com.google.android.gms | head -120; echo '=== GSF ==='; dumpsys package com.google.android.gsf | head -60"
sh_cap 52-play-store "dumpsys package com.android.vending | head -80"
sh_cap 53-google-app "dumpsys package com.google.android.googlequicksearchbox | head -80; echo '=== ASSISTANT ==='; dumpsys package com.google.android.apps.googleassistant | head -60"
sh_cap 54-testes-fabrica "dumpsys package com.cghs.stresstest | head -60; echo '=== KEEPTESTING ==='; dumpsys package com.clock.pt1.keeptesting | head -60; echo '=== TECLAST UPDATE ==='; dumpsys package com.teclast.update | head -80"
sh_cap 55-permissoes-especiais "dumpsys package | grep -E 'android.permission.(SYSTEM_ALERT_WINDOW|REQUEST_INSTALL_PACKAGES|PACKAGE_USAGE_STATS|BIND_ACCESSIBILITY_SERVICE|BIND_DEVICE_ADMIN|BIND_NOTIFICATION_LISTENER_SERVICE)'"
sh_cap 56-device-admin "dumpsys device_policy | head -80"
sh_cap 57-acessibilidade "settings get secure enabled_accessibility_services; dumpsys accessibility | head -60"
sh_cap 58-appops "dumpsys appops | grep -E 'ACTIVE|RUN_IN_BACKGROUND|WAKE_LOCK' | head -40"

# ---------- 6.4 Multimidia ----------
sh_cap 60-media-codec-service "dumpsys media.codec; echo '---'; dumpsys media.player; echo '---'; dumpsys media.extractor"
sh_cap 61-media-servicos "service list | grep -i -E 'media|codec|omx|drm|audio|display|gralloc'; echo '--- dumpsys -l ---'; dumpsys -l | grep -i -E 'media|codec|omx|drm'"
sh_cap 62-media-processos "ps -A | grep -i -E 'codec|media|omx|stagefright'; echo '--- props ---'; getprop | grep -i -E 'media|codec|omx|drm|widevine'"
sh_cap 63-media-files "ls -l /vendor/etc/ | grep -i -E 'media|codec|omx'; echo '=== system ==='; ls -l /system/etc/ | grep -i -E 'media|codec|omx'; echo '=== libs vendor ==='; ls -l /vendor/lib64/ 2>/dev/null | grep -i -E 'codec|omx|aw|cedar|ve'; echo '=== libs system ==='; ls -l /system/lib64/ 2>/dev/null | grep -i -E 'codec2|omx|stagefright'"
sh_cap 64-media-codecs-xml "for f in /vendor/etc/media_codecs*.xml /system/etc/media_codecs*.xml /vendor/etc/media_profiles*.xml /system/etc/media_profiles*.xml; do if [ -f \"\$f\" ]; then echo \"===== \$f =====\"; cat \"\$f\"; fi; done"
sh_cap 65-media-codecs-perf "for f in /vendor/etc/media_codecs_performance*.xml /system/etc/media_codecs_performance*.xml; do if [ -f \"\$f\" ]; then echo \"===== \$f =====\"; cat \"\$f\"; fi; done"
sh_cap 66-codec2-store "ls -l /vendor/lib64/libcodec2* /system/lib64/libcodec2* 2>/dev/null; echo '--- codec2 hals ---'; lshal 2>/dev/null | grep -i -E 'codec|media' ; echo '--- hals list ---'; lshal 2>/dev/null | head -20"
sh_cap 67-media-player-dump "dumpsys media.audio_flinger | head -40; echo '--- audio policy ---'; dumpsys media.audio_policy | head -40"
sh_cap 68-logcat-media "logcat -d -b all -t 400 | grep -i -E 'codec|c2\.|omx|cedar|mediacodec' | tail -80"
sh_cap 69-media-drmservice "dumpsys media.drm; echo '--- drm ---'; getprop | grep -i drm"

# ---------- 6.5 Seguranca ----------
sh_cap 70-adb-config "settings get global adb_enabled; settings get global development_settings_enabled; settings get global stay_on_while_plugged_in; settings get secure install_non_market_apps; getprop service.adb.tcp.port; getprop persist.adb.tcp.port; getprop sys.usb.config; getprop persist.sys.usb.config; getprop ro.adb.secure; getprop ro.debuggable"
sh_cap 71-acesso-remoto "pm list packages | grep -i -E 'teamviewer|anydesk|rustdesk|vnc|remote|airdroid|splashtop|parsec|chrome.remote|besure|assist'"
sh_cap 72-contas "dumpsys account | head -60"
sh_cap 73-selinux "getenforce; cat /sys/fs/selinux/enforce; cat /sys/fs/selinux/policyvers 2>/dev/null; getprop ro.boot.selinux; getprop selinux.restorecon_recursive; ls -Z /data 2>/dev/null | head"
sh_cap 74-verified-boot "getprop ro.boot.verifiedbootstate; getprop ro.boot.flash.locked; getprop ro.boot.veritymode; getprop ro.boot.vbmeta.device_state; getprop ro.boot.vbmeta.hash_alg; getprop ro.boot.vbmeta.size; getprop ro.boot.vbmeta.digest"
sh_cap 75-patch "getprop ro.build.version.security_patch; getprop ro.build.version.release; getprop ro.build.version.sdk; getprop ro.vendor.build.security_patch; getprop ro.system.build.version.security_patch"
sh_cap 76-settings-globais "settings get global auto_time; settings get global auto_time_zone; settings get secure location_mode; settings get secure user_setup_complete; settings get global device_provisioned"
sh_cap 77-debug-prop "getprop | grep -i -E 'debug|log|trace'"

# ---------- Fechamento ----------
sh_cap 90-uptime-final "uptime; cat /proc/uptime; dumpsys battery | grep -E 'level|temperature|status'"
note ""
note "Fim: $(date -u +%Y-%m-%dT%H:%M:%SZ)"

echo "Coleta concluida em $RAW"
echo "Log: $LOG"

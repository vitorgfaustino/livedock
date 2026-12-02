#!/usr/bin/env bash
#
# HomePanel Lite - Fase 02
# Benchmark pos-reboot: T+2 min, T+5 min, T+15 min.
# Somente leitura.
#
# Uso: ./phase02-benchmark.sh
#
# T0 = instante em que sys.boot_completed=1.
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
OUT="$ROOT/reports/phase02/benchmark"
mkdir -p "$OUT"
TIMELINE="$OUT/timeline.txt"

log() { printf '%s\n' "$*" | tee -a "$TIMELINE"; }

log "Aguardando ADB e boot completo..."
adb wait-for-device
for _ in $(seq 1 180); do
  bc="$(adb shell getprop sys.boot_completed 2>/dev/null | tr -d '\r')"
  [ "$bc" = "1" ] && break
  sleep 2
done
[ "${bc:-}" = "1" ] || { log "ERRO: boot nao completou"; exit 1; }

T0="$(date +%s)"
log "T0=$T0 host=$(date -u +%FT%TZ)"
log "boot_id=$(adb shell cat /proc/sys/kernel/random/boot_id | tr -d '\r')"
log "uptime=$(adb shell cat /proc/uptime | tr -d '\r')"

for spec in "120:T+2min" "300:T+5min" "900:T+15min"; do
  target="${spec%%:*}"
  label="${spec##*:}"
  now="$(date +%s)"
  wait_s=$((T0 + target - now))
  if [ "$wait_s" -gt 0 ]; then
    sleep "$wait_s"
  fi
  log "START $label host=$(date -u +%FT%TZ) alvo=T+${target}s uptime=$(adb shell cat /proc/uptime | tr -d '\r')"
  bash "$ROOT/scripts/audit/phase02-snapshot.sh" "$OUT/$label" >/dev/null 2>&1
  log "END $label host=$(date -u +%FT%TZ) uptime=$(adb shell cat /proc/uptime | tr -d '\r')"
done

log "Benchmark concluido."

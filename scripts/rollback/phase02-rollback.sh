#!/usr/bin/env bash
#
# HomePanel Lite - Fase 02
# Rollback dos grupos A, B e C para o estado capturado antes da Fase 02.
#
# Uso: ./phase02-rollback.sh <A|B|C|all> --confirm [--dry-run]
#
# Restaura:
#   - pacotes para enabled=0 (default), enabled=1, etc., conforme o snapshot;
#   - animacoes para o valor original (inclusive "null" -> settings delete).
#
# Nao desinstala, nao limpa dados, nao altera firmware/SELinux/rede.
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
PHASE="$ROOT/reports/phase02"
PRE="$PHASE/pre-state"
LOGS="$PHASE/logs"
GROUP="${1:-}"
CONFIRM="${2:-}"
DRY_RUN="${3:-}"
LOG="$LOGS/rollback-${GROUP}-$(date +%Y%m%d-%H%M%S).log"
[ "$DRY_RUN" = "--dry-run" ] && LOG="$LOGS/rollback-${GROUP}-dryrun-$(date +%Y%m%d-%H%M%S).log"

mkdir -p "$LOGS"

log() {
  printf '%s\n' "$*" | tee -a "$LOG"
}

die() {
  log "ERRO: $*"
  exit 1
}

case "$GROUP" in
  A|B|C|all) ;;
  *) echo "Uso: $0 <A|B|C|all> --confirm" >&2; exit 2 ;;
esac

if [ "$CONFIRM" != "--confirm" ]; then
  echo "Recusado: passe --confirm explicitamente." >&2
  exit 3
fi

[ -f "$PRE/packages.tsv" ] || die "snapshot ausente: $PRE/packages.tsv"
[ -f "$PRE/animations.tsv" ] || die "snapshot ausente: $PRE/animations.tsv"
adb get-state >/dev/null 2>&1 || die "ADB sem dispositivo"

is_disabled() {
  adb shell pm list packages -d </dev/null 2>/dev/null | tr -d '\r' | grep -qx "package:$1"
}

restore_package() {
  local p="$1" ev="$2" current
  if is_disabled "$p"; then
    current="desabilitado"
  else
    current="habilitado"
  fi
  log "RESTAURANDO $p (enabled_value inicial=$ev, atual=$current)"
  local cmd=""
  case "$ev" in
    0) cmd="pm default-state --user 0 $p" ;;
    1) cmd="pm enable --user 0 $p" ;;
    2) cmd="pm disable --user 0 $p" ;;
    3) cmd="pm disable-user --user 0 $p" ;;
    4) cmd="pm disable-until-used --user 0 $p" ;;
    *) log "AVISO: enabled_value desconhecido para $p; usando pm enable"; cmd="pm enable --user 0 $p" ;;
  esac
  if [ "$DRY_RUN" = "--dry-run" ]; then
    log "[dry-run] adb shell $cmd"
  else
    adb shell $cmd </dev/null >> "$LOG" 2>&1
  fi
}

rollback_packages() {
  local group_filter="$1"
  local grp pkg inst dis ev
  while IFS=$'\t' read -r grp pkg inst dis ev; do
    [ "$grp" = "group" ] && continue
    if [ "$group_filter" != "all" ] && [ "$grp" != "$group_filter" ]; then
      continue
    fi
    [ "$inst" = "yes" ] || { log "SKIP $pkg: nao instalado"; continue; }
    if [ "$dis" = "yes" ]; then
      # Ja estava desabilitado antes da fase; garantir que continua assim.
      if ! is_disabled "$pkg"; then
        log "CORRIGINDO $pkg: deveria continuar desabilitado"
        if [ "$DRY_RUN" = "--dry-run" ]; then
          log "[dry-run] adb shell pm disable-user --user 0 $pkg"
        else
          adb shell pm disable-user --user 0 "$pkg" </dev/null >> "$LOG" 2>&1
        fi
      else
        log "SKIP $pkg: ja estava desabilitado antes da Fase 02"
      fi
      continue
    fi
    if ! is_disabled "$pkg"; then
      log "SKIP $pkg: nao foi desabilitado nesta fase"
      continue
    fi
    restore_package "$pkg" "$ev"
    if [ "$DRY_RUN" = "--dry-run" ]; then
      log "[dry-run] estado nao alterado para $pkg"
      continue
    fi
    if is_disabled "$pkg"; then
      log "FALHA: $pkg continua desabilitado apos rollback"
      return 1
    fi
    log "OK $pkg restaurado"
  done < "$PRE/packages.tsv"
}

rollback_animations() {
  local k v cur
  log "Restaurando animacoes..."
  while IFS=$'\t' read -r k v; do
    [ -z "$k" ] && continue
    if [ "$v" = "null" ] || [ -z "$v" ]; then
      log "DELETE $k (valor original ausente)"
      if [ "$DRY_RUN" = "--dry-run" ]; then
        log "[dry-run] adb shell settings delete global $k"
      else
        adb shell settings delete global "$k" </dev/null >> "$LOG" 2>&1
      fi
    else
      log "SET $k=$v"
      if [ "$DRY_RUN" = "--dry-run" ]; then
        log "[dry-run] adb shell settings put global $k $v"
      else
        adb shell settings put global "$k" "$v" </dev/null >> "$LOG" 2>&1
      fi
    fi
    if [ "$DRY_RUN" != "--dry-run" ]; then
      cur="$(adb shell settings get global "$k" </dev/null 2>/dev/null | tr -d '\r')"
      log "  $k agora=$cur"
    fi
  done < "$PRE/animations.tsv"
}

if [ "$GROUP" = "A" ] || [ "$GROUP" = "B" ] || [ "$GROUP" = "all" ]; then
  rollback_packages "$GROUP" || die "rollback de pacotes incompleto"
fi
if [ "$GROUP" = "C" ] || [ "$GROUP" = "all" ]; then
  rollback_animations
fi

log "=== Pacotes desabilitados apos rollback ==="
adb shell pm list packages -d 2>/dev/null | tr -d '\r' | tee -a "$LOG"
log "Rollback concluido. Log: $LOG"

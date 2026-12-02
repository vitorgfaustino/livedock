#!/usr/bin/env bash
#
# HomePanel Lite - Fase 02
# Aplica os grupos autorizados (A, B, C) de forma incremental.
#
# Uso: ./phase02-apply.sh <A|B|C|all> --confirm
#
# Requisitos:
#   - Fase 02 autorizada pelo responsavel.
#   - ADB conectado e autorizado.
#   - pre-state capturado antes da primeira alteracao (o script faz isso).
#
# Nao desinstala, nao limpa dados, nao altera firmware/SELinux/rede.
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
PHASE="$ROOT/reports/phase02"
PRE="$PHASE/pre-state"
LOGS="$PHASE/logs"
GROUP="${1:-}"
CONFIRM="${2:-}"

PKG_A=(
  com.android.vending
  com.google.android.googlequicksearchbox
  com.google.android.apps.googleassistant
)

PKG_B=(
  com.google.android.apps.photos
  com.google.android.apps.chromecast.app
  com.google.android.apps.mediahome.launcher
  com.google.android.apps.wellbeing
  com.google.android.apps.nbu.files
  com.google.android.apps.bard
  com.google.android.apps.docs
  com.google.android.apps.books
  com.google.android.apps.youtube.music
  com.google.android.apps.youtube.kids
  com.google.android.videos
  com.google.android.keep
  com.google.android.apps.tachyon
)

# Preservados por exercerem funcao padrao (imagem/video) nesta fase.
PRESERVE=(
  com.google.android.apps.photos
)

PROTECTED=(
  com.google.android.gms
  com.google.android.gsf
  com.google.android.verifier
  com.google.android.setupwizard
  com.google.android.webview
  com.google.android.inputmethod.latin
  com.android.chrome
  com.android.launcher3
  com.android.systemui
  com.android.settings
  com.android.phone
  com.teclast.update
  com.cghs.stresstest
  com.clock.pt1.keeptesting
  com.sktl.pcbtest
  com.softwinner.dragonatt
  com.softwinner.awmanager
  com.allwinnertech.packageoverride
  com.anydesk.anydeskandroid
  com.anydesk.adcontrol.ad1
)

ANIM_KEYS=(
  window_animation_scale
  transition_animation_scale
  animator_duration_scale
)

mkdir -p "$PRE" "$LOGS" "$PHASE/tests"
LOG="$LOGS/apply-${GROUP}-$(date +%Y%m%d-%H%M%S).log"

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
  echo "Recusado: passe --confirm explicitamente apos a aprovacao da Fase 02." >&2
  exit 3
fi

adb get-state >/dev/null 2>&1 || die "ADB sem dispositivo"

in_list() {
  local needle="$1"; shift
  local item
  for item in "$@"; do
    [ "$item" = "$needle" ] && return 0
  done
  return 1
}

is_installed() {
  adb shell pm list packages 2>/dev/null | tr -d '\r' | grep -qx "package:$1"
}

is_disabled() {
  adb shell pm list packages -d 2>/dev/null | tr -d '\r' | grep -qx "package:$1"
}

enabled_value() {
  adb shell "dumpsys package $1" 2>/dev/null \
    | tr -d '\r' \
    | grep -m1 '^    User 0:' \
    | sed -n 's/.*enabled=\([0-9]\).*/\1/p'
}

capture_pre_state() {
  [ -f "$PRE/packages.tsv" ] && return 0
  log "Capturando estado inicial dos pacotes A+B..."
  printf 'group\tpackage\tinstalled\tinitial_disabled\tenabled_value\n' > "$PRE/packages.tsv"
  mkdir -p "$PRE/packages"
  local p inst dis ev
  for p in "${PKG_A[@]}" "${PKG_B[@]}"; do
    inst=no; dis=no; ev=""
    is_installed "$p" && inst=yes
    is_disabled "$p" && dis=yes
    ev="$(enabled_value "$p")"
    printf '?\t%s\t%s\t%s\t%s\n' "$p" "$inst" "$dis" "$ev" >> "$PRE/packages.tsv"
    adb shell "dumpsys package $p" 2>/dev/null | tr -d '\r' \
      | grep -E 'versionName|codePath|flags=|User 0:|firstInstallTime' \
      > "$PRE/packages/$(echo "$p" | tr '.' '_').txt" 2>/dev/null || true
  done
  # Marca o grupo de cada pacote sem alterar o restante.
  local tmp
  tmp="$(mktemp)"
  awk -F'\t' -v OFS='\t' -v a="${PKG_A[*]}" -v b="${PKG_B[*]}" '
    NR==1 {print; next}
    {g="B"; n=split(a,x," "); for(i=1;i<=n;i++) if($2==x[i]) g="A"; $1=g; print}
  ' "$PRE/packages.tsv" > "$tmp" && mv "$tmp" "$PRE/packages.tsv"
  log "Estado inicial salvo em $PRE/packages.tsv"
}

capture_animations() {
  [ -f "$PRE/animations.tsv" ] && return 0
  log "Capturando valores originais das animacoes..."
  : > "$PRE/animations.tsv"
  local k v
  for k in "${ANIM_KEYS[@]}"; do
    v="$(adb shell settings get global "$k" 2>/dev/null | tr -d '\r')"
    printf '%s\t%s\n' "$k" "$v" >> "$PRE/animations.tsv"
    log "  $k=$v"
  done
}

record_change() {
  printf '%s\t%s\t%s\t%s\t%s\t%s\n' "$(date -u +%FT%TZ)" "$1" "$2" "$3" "$4" "$5" >> "$PHASE/alteracoes.tsv"
}

apply_pkg() {
  local p="$1" g="$2"
  if ! is_installed "$p"; then
    log "SKIP $p: nao instalado"
    record_change "$g" "skip" "$p" "ausente" "nao instalado"
    return 0
  fi
  if is_disabled "$p"; then
    log "SKIP $p: ja desabilitado (nao repetir)"
    record_change "$g" "skip" "$p" "desabilitado" "ja desabilitado"
    return 0
  fi
  if in_list "$p" "${PROTECTED[@]}"; then
    die "pacote protegido na lista de alteracao: $p"
  fi
  if in_list "$p" "${PRESERVE[@]}"; then
    log "SKIP $p: preservado (funcao padrao de imagem/video)"
    record_change "$g" "skip" "$p" "habilitado" "preservado por funcao padrao"
    return 0
  fi
  log "DESABILITANDO $p"
  adb shell pm disable-user --user 0 "$p" >> "$LOG" 2>&1
  if is_disabled "$p"; then
    log "OK $p agora desabilitado"
    record_change "$g" "disable" "$p" "habilitado" "desabilitado"
  else
    die "falha ao desabilitar $p"
  fi
}

apply_group_a() {
  log "=== Grupo A: principais consumidores de CPU ==="
  local p
  for p in "${PKG_A[@]}"; do
    apply_pkg "$p" A
  done
}

apply_group_b() {
  log "=== Grupo B: Google opcionais ==="
  local p
  for p in "${PKG_B[@]}"; do
    apply_pkg "$p" B
  done
}

apply_group_c() {
  log "=== Grupo C: animacoes ==="
  local k v new
  for k in "${ANIM_KEYS[@]}"; do
    v="$(awk -F'\t' -v key="$k" '$1==key{print $2}' "$PRE/animations.tsv")"
    new="$(adb shell settings get global "$k" 2>/dev/null | tr -d '\r')"
    if [ "$new" = "0.0" ] || [ "$new" = "0" ]; then
      log "SKIP $k: ja esta em $new"
      record_change C skip "$k" "$v" "$new"
      continue
    fi
    log "ALTERANDO $k: $new -> 0.0"
    adb shell settings put global "$k" 0.0 >> "$LOG" 2>&1
    new="$(adb shell settings get global "$k" 2>/dev/null | tr -d '\r')"
    if [ "$new" = "0.0" ]; then
      log "OK $k=$new"
      record_change C setting "$k" "$( [ -z "$v" ] && echo null || echo "$v" )" "$new"
    else
      die "falha ao ajustar $k (valor atual: $new)"
    fi
  done
}

capture_pre_state
capture_animations

case "$GROUP" in
  A) apply_group_a ;;
  B) apply_group_b ;;
  C) apply_group_c ;;
  all) apply_group_a; apply_group_b; apply_group_c ;;
esac

log "=== Estado final do grupo $GROUP ==="
adb shell pm list packages -d 2>/dev/null | tr -d '\r' | tee -a "$LOG"
log "Concluido. Log: $LOG"

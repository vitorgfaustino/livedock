#!/usr/bin/env bash
# Shared release-set verification for the native install and update wrappers.
#
# First install requires a Server public key, key id and fingerprint obtained
# through a channel independent from the release set. The release set's own
# trust/ directory must never be the root of trust for its first install.
# shellcheck shell=bash

release_die() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

release_snapshot_path() {
  local source="$1" dest="$2/${1#/}"
  mkdir -p -- "$(dirname -- "$dest")"
  cp -a -- "$source" "$dest"
}

release_restore_record() {
  local journal="$1" version="$2" checkpoint="$3"
  local action prior target phase saved digest media extra
  {
    IFS= read -r action && IFS= read -r prior && IFS= read -r target &&
      IFS= read -r phase && IFS= read -r saved && IFS= read -r digest &&
      IFS= read -r media && ! IFS= read -r extra
  } < "$journal" || return 1
  [[ -z "$extra" && "$action" == restore && "$prior" == "$version" &&
     "$target" == "$version" && "$saved" == "$checkpoint" &&
     "$checkpoint" =~ ^checkpoint\.[A-Za-z0-9]{8}$ &&
     "$digest" =~ ^[a-f0-9]{64}$ && "$media" =~ ^(on|off)$ ]] || return 1
  [[ "$phase" == offline-review || "$phase" == verified ]] || return 1
  printf '%s %s %s\n' "$digest" "$media" "$phase"
}

release_verifier() {
  local set_root="$1" mode="$2" override="$3"
  if [[ -n "$override" ]]; then
    [[ -x "$override" ]] || release_die "verifier is not executable: $override"
    case "$(cd "$(dirname "$override")" && pwd -P)/$(basename "$override")" in
      "$(cd "$set_root" && pwd -P)"/*)
        if [[ "$mode" == "install" ]]; then
          release_die "first-install verifier must come from an independently trusted location, not the release set"
        fi
        ;;
    esac
    printf '%s' "$override"
    return
  fi
  if [[ "$mode" == "update" && -x /opt/livedock/current/bin/livedock-verify-release ]]; then
    printf '%s' /opt/livedock/current/bin/livedock-verify-release
    return
  fi
  release_die "no trusted verifier found; pass --verifier with a reviewed livedock-verify-release binary"
}

release_external_file() {
  local set_root="$1" file="$2" label="$3" resolved
  [[ -f "$file" ]] || release_die "$label not found: $file"
  resolved="$(cd "$(dirname "$file")" && pwd -P)/$(basename "$file")"
  case "$resolved" in
    "$(cd "$set_root" && pwd -P)"/*)
      release_die "$label must come from outside the release set: $file"
      ;;
  esac
  printf '%s' "$resolved"
}

release_fingerprint() {
  local key="$1"
  if command -v sha256sum >/dev/null 2>&1; then
    openssl pkey -pubin -in "$key" -outform DER 2>/dev/null | tail -c 32 | sha256sum | awk '{print $1}'
  else
    openssl pkey -pubin -in "$key" -outform DER 2>/dev/null | tail -c 32 | shasum -a 256 | awk '{print $1}'
  fi
}

release_prepare_trust() {
  local set_root="$1" tmp="$2" key_file="$3" key_id="$4" pin_file="$5" revoked_file="$6"
  local key_abs pin_abs expected actual key_dir
  key_abs="$(release_external_file "$set_root" "$key_file" "trusted Server public key")" || return 1
  pin_abs="$(release_external_file "$set_root" "$pin_file" "trusted Server key pin")" || return 1
  [[ "$key_id" =~ ^[A-Za-z0-9._-]{1,64}$ ]] || release_die "invalid trusted key id"
  expected="$(tr -d '[:space:]' < "$pin_abs" | tr '[:upper:]' '[:lower:]')"
  [[ "$expected" =~ ^[0-9a-f]{64}$ ]] || release_die "trusted Server key pin must be 64 hexadecimal characters"
  actual="$(release_fingerprint "$key_abs")"
  [[ "$actual" == "$expected" ]] \
    || release_die "trusted Server public key does not match the independent pin"
  key_dir="$tmp/trust/server-release-keys"
  mkdir -p "$key_dir"
  install -m 0644 "$key_abs" "$key_dir/$key_id.pub"
  printf '%s\n' "$expected" > "$tmp/trust/server-release-key.sha256"
  if [[ -n "$revoked_file" ]]; then
    local revoked_abs
    revoked_abs="$(release_external_file "$set_root" "$revoked_file" "revoked key list")" || return 1
    install -m 0644 "$revoked_abs" "$tmp/trust/revoked-keys.txt"
  else
    : > "$tmp/trust/revoked-keys.txt"
  fi
  printf '%s' "$expected"
}

release_verify_set() {
  local set_root="$1" bundle_rel="$2" allow_unsigned="$3" mode="$4"
  local verifier_override="$5" trusted_key="$6" key_id="$7" key_pin="$8" revoked_file="$9"
  local manifest="$set_root/release-manifest.json"
  local signature="$set_root/release-manifest.json.ed25519.sig"
  local bundle="$set_root/$bundle_rel"
  local verifier trust pin args tmp=""

  [[ -f "$manifest" ]] || release_die "release manifest not found: $manifest"
  [[ -f "$bundle" ]] || release_die "release bundle not found: $bundle"
  case "$(cd "$(dirname "$bundle")" && pwd -P)/$(basename "$bundle")" in
    "$(cd "$set_root" && pwd -P)"/*) ;;
    *) release_die "bundle must be inside the release set" ;;
  esac

  verifier="$(release_verifier "$set_root" "$mode" "$verifier_override")" \
    || release_die "trusted verifier unavailable"

  if [[ "$allow_unsigned" == "1" ]]; then
    tmp="$(mktemp -d "${TMPDIR:-/tmp}/livedock-trust.XXXXXX")"
    trust="$tmp/trust/server-release-keys"
    mkdir -p "$trust"
    : > "$tmp/trust/revoked-keys.txt"
    pin=""
  elif [[ "$mode" == "install" ]]; then
    [[ -n "$trusted_key" && -n "$key_id" && -n "$key_pin" ]] \
      || release_die "first install requires --trusted-key, --key-id and --key-pin from an independent trusted channel"
    tmp="$(mktemp -d "${TMPDIR:-/tmp}/livedock-trust.XXXXXX")"
    pin="$(release_prepare_trust "$set_root" "$tmp" "$trusted_key" "$key_id" "$key_pin" "$revoked_file")" \
      || release_die "independent Server trust preparation failed"
    trust="$tmp/trust/server-release-keys"
  else
    if [[ -n "$trusted_key" || -n "$key_id" || -n "$key_pin" ]]; then
      [[ -n "$trusted_key" && -n "$key_id" && -n "$key_pin" ]] \
        || release_die "key rotation requires --trusted-key, --key-id and --key-pin together"
      tmp="$(mktemp -d "${TMPDIR:-/tmp}/livedock-trust.XXXXXX")"
      pin="$(release_prepare_trust "$set_root" "$tmp" "$trusted_key" "$key_id" "$key_pin" "$revoked_file")" \
        || release_die "rotated Server trust preparation failed"
      trust="$tmp/trust/server-release-keys"
    else
      trust=/etc/livedock/trust/server-release-keys
      [[ -d "$trust" ]] || release_die "installed Server trust store not found: $trust"
      pin=""
      if [[ -f /etc/livedock/trust/server-release-key.sha256 ]]; then
        pin="$(tr -d '[:space:]' < /etc/livedock/trust/server-release-key.sha256)"
      fi
      [[ -n "$pin" ]] || release_die "installed Server key pin not found"
    fi
  fi

  args=(--manifest "$manifest" --root "$set_root" --trusted-keys-dir "$trust" --subset server)
  [[ -f "$signature" ]] && args+=(--signature "$signature")
  local revoked=""
  if [[ -f "$(dirname "$trust")/revoked-keys.txt" ]]; then
    revoked="$(dirname "$trust")/revoked-keys.txt"
  elif [[ -f /etc/livedock/trust/revoked-keys.txt ]]; then
    revoked=/etc/livedock/trust/revoked-keys.txt
  fi
  [[ -n "$revoked" ]] && args+=(--revoked-keys "$revoked")
  [[ -n "$pin" ]] && args+=(--expected-key-sha256 "$pin")
  if [[ -f "$set_root/trust/android-release-cert.sha256" ]]; then
    args+=(--cert-pin-file "$set_root/trust/android-release-cert.sha256")
  elif [[ -f /etc/livedock/trust/android-release-cert.sha256 ]]; then
    args+=(--cert-pin-file /etc/livedock/trust/android-release-cert.sha256)
  fi
  if [[ "$allow_unsigned" == "1" ]]; then
    echo "WARNING: development mode accepts an unsigned candidate release set." >&2
    args+=(--allow-unsigned --require-state release-candidate)
  else
    args+=(--require-state homologated-artifact)
  fi
  if ! "$verifier" "${args[@]}"; then
    if [[ -n "$tmp" ]]; then
      rm -rf "$tmp"
    fi
    return 1
  fi
  if [[ -n "$tmp" ]]; then
    rm -rf "$tmp"
  fi
  return 0
}

release_protected() {
  local path="$1" attrs mode owner
  [[ "$path" == /* && "$path" == "$(realpath -e -- "$path")" ]] || return 1
  while :; do
    [[ ! -L "$path" ]] || return 1
    attrs="$(stat -c '%u %a' -- "$path")" || return 1
    read -r owner mode <<< "$attrs"
    [[ "$owner" == 0 && "$mode" =~ ^[0-7]+$ ]] && (( (8#$mode & 022) == 0 )) || return 1
    [[ "$path" != / ]] || break
    path="${path%/*}"
    path="${path:-/}"
    [[ -d "$path" ]] || return 1
  done
}

release_linux() {
  export PATH=/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C
  umask 077
  [[ "$(uname -s)" == Linux && "$(id -u)" == 0 ]] || release_die "Run as root on Linux with systemd."
  release_protected "$1" || release_die "Use an independently trusted bootstrap in a root-owned, non-writable directory."
}

release_lock() {
  release_protected /run || release_die "Unsafe runtime directory."
  mkdir -m 0700 /run/livedock-maintenance 2>/dev/null || :
  release_protected /run/livedock-maintenance || release_die "Unsafe lock directory."
  if [[ -e /run/livedock-maintenance/operation.lock || -L /run/livedock-maintenance/operation.lock ]]; then
    release_protected /run/livedock-maintenance/operation.lock &&
      [[ -f /run/livedock-maintenance/operation.lock ]] || release_die "Unsafe lock file."
  fi
  exec 9>/run/livedock-maintenance/operation.lock
  flock -n 9 || release_die "Another LiveDock maintenance operation is in progress."
}

# The standalone bootstrap is for clean installations only. Run this again
# under the maintenance lock before staging or invoking the signed installer.
release_bootstrap_host() {
  local arch os version missing=() cmd path active directory
  case "$(uname -m)" in
    x86_64) arch=amd64 ;;
    aarch64) arch=arm64 ;;
    *) release_die "Native bootstrap requires Linux AMD64 or ARM64." ;;
  esac
  os="$(sed -n 's/^ID=//p' /etc/os-release 2>/dev/null | tr -d '"')" ||
    release_die "Could not identify the Linux distribution."
  case "$os" in debian|ubuntu) ;; *) release_die "Native bootstrap requires Debian or Ubuntu with systemd." ;; esac
  version="$(sed -n 's/^VERSION_ID=//p' /etc/os-release | tr -d '"')"
  printf 'HOST=%s %s ARCH=%s\n' "$os" "$version" "$arch"

  if [[ -e /opt/livedock/.restore-review || -L /opt/livedock/.restore-review ]]; then
    release_die "Offline restore review required. Follow the livedock-backup recovery runbook."
  fi
  if [[ -e /opt/livedock/.deployment || -L /opt/livedock/.deployment ]]; then
    release_die "Interrupted deployment. Follow the recovery runbook and use livedock-update recover."
  fi
  if [[ -f /opt/livedock/.active && -L /opt/livedock/current ]] && release_protected /opt/livedock/.active; then
    IFS= read -r active < /opt/livedock/.active || active=""
    if [[ "$active" =~ ^[0-9][A-Za-z0-9.-]{0,63}$ ]]; then
      release_die "LiveDock $active is already installed. Use livedock-update check or install."
    fi
  fi
  for path in /opt/livedock /opt/mediamtx /etc/livedock /etc/mediamtx \
      /var/lib/{livedock,livedock-watchdog,mediamtx} /var/backups/livedock \
      /var/log/{livedock,mediamtx} /etc/{tmpfiles.d/livedock-watchdog.conf,logrotate.d/{livedock,mediamtx}} \
      /usr/local/sbin/livedock-{update,backup}; do
    if [[ -e "$path" || -L "$path" ]]; then
      release_die "Existing or partial native state at $path. Follow the recovery runbook."
    fi
  done
  for cmd in bash awk cmp curl df diff du find flock getent grep groupadd install logrotate \
      mktemp openssl realpath runuser sed sha256sum ss stat sync systemctl systemd-run systemd-tmpfiles \
      useradd usermod; do
    command -v "$cmd" >/dev/null || missing+=("$cmd")
  done
  (( ${#missing[@]} == 0 )) ||
    release_die "Missing native dependencies: ${missing[*]}. See the installation guide for Debian/Ubuntu packages."
  [[ -d /run/systemd/system && -n "$(systemctl show -p Version --value 2>/dev/null)" ]] ||
    release_die "An active systemd system manager is required."
  for path in livedock-server.service livedock-watchdog.service livedock-watchdog-apply.path \
      livedock-watchdog-apply.service mediamtx.service; do
    [[ "$(systemctl show -p LoadState --value "$path")" == not-found ]] ||
      release_die "Existing or masked systemd unit $path. Follow the recovery runbook."
    for directory in /etc/systemd/system /run/systemd/system /usr/local/lib/systemd/system /usr/lib/systemd/system /lib/systemd/system; do
      [[ ! -e "$directory/$path.d" && ! -L "$directory/$path.d" ]] ||
        release_die "Existing systemd drop-in for $path. Follow the recovery runbook."
    done
  done
  for cmd in livedock livedock-watchdog mediamtx livedock-db; do
    if getent passwd "$cmd" >/dev/null || getent group "$cmd" >/dev/null; then
      release_die "Existing service identity $cmd. Follow the recovery runbook."
    fi
  done
  release_bootstrap_ports
  release_bootstrap_space $((32 * 1024 * 1024)) /opt /var/lib /var/backups
  printf 'HOST_CHECK=ready INSTALLATION=clean\n'
}

release_bootstrap_ports() {
  local listeners port
  for port in 8080 8554 8888 8889 9997; do
    listeners="$(ss -H -tan "sport = :$port")" || release_die "Could not inspect TCP port $port."
    [[ -z "$listeners" ]] || release_die "TCP port $port is in use."
  done
  listeners="$(ss -H -uan 'sport = :8189')" || release_die "Could not inspect UDP port 8189."
  [[ -z "$listeners" ]] || release_die "UDP port 8189 is in use."
}

release_bootstrap_space() {
  local required="$1" path free
  shift
  for path in "$@"; do
    free="$(df -PB1 -- "$path" | awk 'NR==2 {print $4}')"
    [[ "$free" =~ ^[0-9]+$ && "$free" -ge "$required" ]] ||
      release_die "Insufficient staging or installation space on $path (need $required bytes free)."
  done
}

release_stage() {
  local src="$1" bundle="$2" verifier="$3" key="$4" keyid="$5" pin="$6" revoked="$7" trust expected
  if [[ -n "$verifier" ]]; then
    verifier="$(realpath -e -- "$verifier")" || release_die "Verifier not found."
  else
    verifier="$(realpath -e -- /opt/livedock/current/bin/livedock-verify-release)" ||
      release_die "Supply the independently obtained native verifier (--verifier)."
  fi
  release_protected "$verifier" && [[ -f "$verifier" && -x "$verifier" && "$verifier" != "$src"/* ]] ||
    release_die "The verifier must be independently trusted and protected."
  release_protected /var/lib || release_die "Unsafe staging parent."
  release_stage_dir="$(mktemp -d /var/lib/.livedock-stage.XXXXXXXX)"
  trap 'rm -rf -- "$release_stage_dir"' EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM HUP
  mkdir -m 0700 "$release_stage_dir/staged"

  trust=/etc/livedock/trust
  if [[ -e "$trust" ]]; then
    [[ -z "$key$keyid$pin$revoked" ]] || release_die "Update the installed trust store offline; a package cannot rotate trust."
    release_protected "$trust/server-release-key.sha256" &&
      release_protected "$trust/server-release-keys" &&
      release_protected "$trust/revoked-keys.txt" ||
      release_die "Installed trust store is missing or unsafe."
    local pub
    for pub in "$trust/server-release-keys/"*.pub; do
      [[ -f "$pub" ]] && release_protected "$pub" || release_die "Unsafe or absent installed public key."
    done
  else
    [[ -n "$key" && -n "$keyid" && -n "$pin" && -n "$revoked" ]] ||
      release_die "Supply an independent public key, key id, pin and revocation list."
    local path
    for path in "$key" "$pin" "$revoked"; do
      [[ -f "$path" ]] && release_protected "$(realpath -e -- "$path")" &&
        [[ "$(realpath -e -- "$path")" != "$src"/* ]] || release_die "Unsafe or artifact-provided trust input."
    done
    expected="$(release_prepare_trust "$src" "$release_stage_dir" "$(realpath -e -- "$key")" \
      "$keyid" "$(realpath -e -- "$pin")" "$(realpath -e -- "$revoked")")" ||
      release_die "Could not prepare independent trust."
    trust="$release_stage_dir/trust"
  fi
  expected="$(tr -d '[:space:]' < "$trust/server-release-key.sha256")"
  local resolved_revoked="$trust/revoked-keys.txt"
  env -i PATH="$PATH" LC_ALL=C "$verifier" --root "$src" --stage-native "$release_stage_dir/staged" \
    --bundle "$bundle" --trusted-keys-dir "$trust/server-release-keys" --expected-key-sha256 "$expected" \
    --revoked-keys "$resolved_revoked"
}

release_dispatch() {
  local action="$1"; shift
  local src="" bundle="" verifier="" key="" keyid="" pin="" revoked="" target="" item current
  for item in "$@"; do
    if [[ "$item" == --development-unsigned ]]; then
      release_die "Unsigned candidates are verified only by development tooling, never installed here."
    fi
  done
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --verifier|--trusted-key|--key-id|--key-pin|--revoked-keys-file)
        [[ $# -gt 1 && -n "$2" ]] || release_die "Missing option value."
        case "$1" in
          --verifier) verifier="$2" ;;
          --trusted-key) key="$2" ;;
          --key-id) keyid="$2" ;;
          --key-pin) pin="$2" ;;
          --revoked-keys-file) revoked="$2" ;;
        esac
        shift 2 ;;
      -*) release_die "Unknown option: $1" ;;
      *) if [[ -z "$src" ]]; then src="$1"
         elif [[ -z "$bundle" ]]; then bundle="$1"
         else release_die "Unexpected argument."; fi
         shift ;;
    esac
  done
  if [[ "$action" == bootstrap-* ]] && ! command -v flock >/dev/null; then
    release_die "Missing native dependency: flock (util-linux)."
  fi
  release_lock
  if [[ "$action" == bootstrap-* ]]; then release_bootstrap_host; fi
  if [[ -L /opt/livedock/current ]]; then
    current="$(realpath -e -- /opt/livedock/current)" || release_die "Invalid current release."
    release_protected "$current" || release_die "Unsafe current release."
    case "$current" in /opt/livedock/releases/*) ;; *) release_die "Invalid current release location.";; esac
    printf 'INSTALLED=%s\n' "${current##*/}"
  else
    current=""
    printf 'INSTALLED=none\n'
  fi

  local source_config=/etc/livedock/release-source
  if [[ -z "$src" && ( "$action" == check || "$action" == install ) && -e "$source_config" ]]; then
    release_protected "$source_config" && [[ -f "$source_config" && "$(stat -c '%s' -- "$source_config")" -le 4096 ]] ||
      release_die "Unsafe local release source configuration."
    src="$(cat -- "$source_config")"
    [[ "$src" == /* && "$src" != *$'\n'* ]] || release_die "Configure one absolute local release-set directory."
  fi
  case "$action" in
    rollback|recover)
      release_protected /opt/livedock || release_die "No protected installation."
      if [[ "$action" == rollback && -z "$src" ]]; then
        [[ ! -e /opt/livedock/.deployment ]] || release_die "A deployment is incomplete. Use recover."
        if [[ -f /opt/livedock/.previous ]]; then
          printf 'Previous release (subject to signature, trust and schema checks): %s\n' "$(cat /opt/livedock/.previous)"
        else
          printf 'No previous coordinated release recorded.\n'
        fi
        return
      fi
      if [[ "$action" == recover && -z "$src" ]]; then
        [[ -f /opt/livedock/.deployment ]] || release_die "No interrupted deployment."
        src="$(sed -n '3p' /opt/livedock/.deployment)"
      fi
      [[ -z "$bundle" && "$src" =~ ^[0-9][A-Za-z0-9.-]{0,63}$ ]] ||
        release_die "Specify a retained release version."
      target="$src"
      src="/opt/livedock/sources/$target"
      release_protected "$src" || release_die "Retained signed release source unavailable."
      ;;
    check)
      if [[ -z "$src" ]]; then
        if [[ -e /opt/livedock/.deployment ]]; then printf 'DEPLOYMENT=incomplete\n'; fi
        if [[ -e /opt/livedock/.restore-review ]]; then printf 'RESTORE_REVIEW=required\n'; fi
        if [[ -e /var/lib/livedock-watchdog/containment || -L /var/lib/livedock-watchdog/containment ]]; then
          printf 'WATCHDOG=contained\n'
        elif [[ -n "$current" ]]; then printf 'WATCHDOG=inspect-with-livedock-watchdog-status\n'; fi
        printf 'ARCH=%s\nAVAILABLE=unknown (supply a local release set)\nSIGNATURE=not-checked\n' "$(uname -m)"
        return
      fi
      ;;
    first|install|bootstrap-check|bootstrap-install) [[ -n "$src" ]] || release_die "Supply a local release-set directory." ;;
    *) release_die "Unknown release action." ;;
  esac
  src="$(realpath -e -- "$src")" || release_die "Release set not found."
  [[ -d "$src" ]] || release_die "Release set is not a directory."
  release_stage "$src" "$bundle" "$verifier" "$key" "$keyid" "$pin" "$revoked"
  if [[ "$action" == bootstrap-* ]]; then
    local staged_bytes
    staged_bytes="$(du -sB1 -- "$release_stage_dir/staged" | awk '{print $1}')"
    [[ "$staged_bytes" =~ ^[0-9]+$ ]] || release_die "Could not size the verified native payload."
    release_bootstrap_space "$((staged_bytes + 32*1024*1024))" /opt /var/lib
    printf '%s\n' 'PLAN=install signed Server, MediaMTX and Watchdog with systemd; initialize local data and trust'
    if [[ "$action" == bootstrap-check ]]; then
      printf 'DRY_RUN=verified; no services or product state changed\n'
      return
    fi
    action=first
  fi
  env -i PATH="$PATH" LC_ALL=C "$release_stage_dir/staged/payload/native.sh" \
    "$action" "$release_stage_dir" "$target"
}

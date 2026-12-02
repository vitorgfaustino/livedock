#!/usr/bin/env bash
# Controlled migration from a CamDeck-era development installation to LiveDock.
#
# Usage:
#   sudo ./migrate-legacy.sh migrate
#   sudo ./migrate-legacy.sh rollback <checkpoint-name>
#
# The migration is non-destructive: the old unit is stopped, a complete
# checkpoint is written under /var/backups/livedock, and the old state and
# configuration remain in place for rollback. No Git history or external service
# is changed. MediaMTX is not replaced; only LiveDock-managed paths are cleaned.
set -euo pipefail
umask 077

bundle="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
old_prefix=/opt/camdeck
old_state=/var/lib/camdeck
old_config=/etc/camdeck
old_unit=camdeck-server.service
old_rotate=/etc/logrotate.d/camdeck
new_prefix=/opt/livedock
new_state=/var/lib/livedock
new_config=/etc/livedock
new_unit=livedock-server.service
new_rotate=/etc/logrotate.d/livedock
backups=/var/backups/livedock
lock=/run/lock/livedock-alpha.lock

die() { printf '%s\n' "$*" >&2; exit 1; }
version_ok() { [[ "$1" =~ ^[0-9][A-Za-z0-9.-]{0,63}$ ]]; }

[[ "$(uname -s)" == Linux && "$(id -u)" == 0 ]] || die "Run as root on Linux with systemd."
for command in systemctl getent useradd groupadd flock install openssl sha256sum runuser; do
    command -v "$command" >/dev/null || die "Required command not found: $command"
done
exec 9>"$lock"
flock -n 9 || die "Another LiveDock maintenance operation is in progress."

version="$(cat "$bundle/BUNDLE_VERSION" 2>/dev/null || true)"
version_ok "$version" || die "Run from a verified release bundle."
(cd "$bundle" && sha256sum --check --strict SHA256SUMS >/dev/null) || die "Bundle checksum verification failed."
[[ -x "$bundle/bin/livedock-server" ]] || die "Missing LiveDock Server binary in the bundle."

service_user() {
    local user="$1" home="$2"
    getent group "$user" >/dev/null || groupadd --system "$user"
    getent passwd "$user" >/dev/null ||
        useradd --system --gid "$user" --home-dir "$home" --shell /usr/sbin/nologin --no-create-home "$user"
    [[ "$(id -u "$user")" != 0 && "$(id -gn "$user")" == "$user" ]] || die "Unsafe service account."
}

make_checkpoint() {
    local stamp dest
    stamp="$(date -u +%Y%m%dT%H%M%SZ)"
    dest="$(mktemp -d "$backups/camdeck-migration.XXXXXXXX")"
    cp -a -- "$old_state" "$dest/state" || die "Could not checkpoint server state."
    cp -a -- "$old_config" "$dest/server-config" || die "Could not checkpoint server configuration."
    install -m 0644 "/etc/systemd/system/$old_unit" "$dest/$old_unit" ||
        die "Could not checkpoint the old unit."
    [[ ! -f "$old_rotate" ]] || install -m 0644 "$old_rotate" "$dest/logrotate"
    if [[ -x "$old_prefix/camdeck-server" ]]; then
        install -m 0755 "$old_prefix/camdeck-server" "$dest/camdeck-server"
    fi
    printf '%s\n' "$stamp" > "$dest/migrated_at"
    touch "$dest/complete"
    printf '%s\n' "${dest##*/}"
}

install_release() {
    local slot="$new_prefix/releases/$version" staging
    install -d -m 0755 "$new_prefix" "$new_prefix/releases"
    if [[ ! -d "$slot" ]]; then
        staging="$(mktemp -d "$new_prefix/releases/.stage.XXXXXXXX")"
        chmod 0755 "$staging"
        install -d -m 0755 "$staging/bin"
        install -m 0755 "$bundle/bin/livedock-server" "$bundle/bin/mediamtx" "$staging/bin/"
        mv -T -- "$staging" "$slot"
    fi
    ln -sfnT "$slot" "$new_prefix/current"
    ln -sfnT "$new_prefix/current/bin/livedock-server" "$new_prefix/livedock-server"
}

wait_healthy() {
    local binary="$1" attempt
    for ((attempt = 1; attempt <= 30; attempt++)); do
        if "$binary" --healthcheck-server >/dev/null 2>&1; then
            return 0
        fi
        sleep 1
    done
    return 1
}

migrate() {
    [[ -x "$old_prefix/camdeck-server" ]] || die "No CamDeck-era binary at $old_prefix/camdeck-server."
    [[ -f "/etc/systemd/system/$old_unit" ]] || die "No CamDeck-era unit at /etc/systemd/system/$old_unit."
    [[ -d "$old_state" && -d "$old_config" ]] || die "CamDeck-era state or configuration is missing."
    [[ ! -e "$new_prefix/.alpha-install" ]] || die "A LiveDock installation already exists; use native.sh upgrade."

    install -d -m 0700 "$backups"
    checkpoint="$(make_checkpoint)" || die "Checkpoint failed."
    checkpoint_dir="$backups/$checkpoint"
    printf 'Checkpoint: %s\n' "$checkpoint_dir"

    systemctl stop "$old_unit" || die "Could not stop $old_unit."
    systemctl disable "$old_unit" >/dev/null 2>&1 || true
    # Dynamic MediaMTX paths are held in memory. Stopping the gateway removes
    # only those managed paths and all media sessions; static YAML config and
    # origins not managed by LiveDock are preserved.
    systemctl stop mediamtx.service >/dev/null 2>&1 || true

    service_user livedock "$new_state"
    install -d -o livedock -g livedock -m 0700 "$new_state"
    install -d -o root -g livedock -m 0750 "$new_config"
    install -d -o livedock -g livedock -m 0750 /var/log/livedock

    cp -a -- "$old_state/." "$new_state/"
    find "$new_state" -xdev -exec chown livedock:livedock {} +
    find "$new_state" -xdev -type d -exec chmod 0700 {} +
    find "$new_state" -xdev -type f -exec chmod 0600 {} +
    if [[ -f "$new_state/camdeck.db" ]]; then
        mv -T -- "$new_state/camdeck.db" "$new_state/livedock.db"
    fi
    for sidecar in camdeck.db-wal camdeck.db-shm; do
        [[ ! -e "$new_state/$sidecar" ]] || mv -T -- "$new_state/$sidecar" "$new_state/livedock.db${sidecar#camdeck.db}"
    done
    install -o livedock -g livedock -m 0400 "$old_config/master.key" "$new_config/master.key"
    sed -e 's/^CAMDECK_/LIVEDOCK_/' \
        -e 's#/var/lib/camdeck#/var/lib/livedock#g' \
        -e 's#/etc/camdeck#/etc/livedock#g' \
        -e 's#/var/log/camdeck#/var/log/livedock#g' \
        -e 's#camdeck\.db#livedock.db#g' \
        -e 's#camdeck-server#livedock-server#g' \
        "$old_config/server.env" > "$new_config/server.env"
    chown root:livedock "$new_config/server.env"
    chmod 0640 "$new_config/server.env"
    if [[ -f "$old_state/setup-token" ]]; then
        install -o livedock -g livedock -m 0600 "$old_state/setup-token" "$new_state/setup-token"
    fi
    if [[ -f /var/log/camdeck/camdeck-server.log && ! -e /var/log/livedock/livedock-server.log ]]; then
        install -o livedock -g livedock -m 0640 /var/log/camdeck/camdeck-server.log /var/log/livedock/livedock-server.log
    fi

    install_release
    install -m 0644 "$bundle/units/$new_unit" "/etc/systemd/system/$new_unit"
    install -m 0644 "$bundle/rotate/livedock" "$new_rotate"
    touch "$new_prefix/.alpha-install"
    printf '%s\n' "$version" > "$new_prefix/.alpha-version"
    systemctl daemon-reload

    cmd=(runuser -u livedock -- "$new_prefix/livedock-server" --config "$new_config/server.env" --migrate-legacy-identity --skip-gateway-cleanup)
    if ! "${cmd[@]}"; then
        systemctl disable "$new_unit" >/dev/null 2>&1 || true
        rm -f "/etc/systemd/system/$new_unit" "$new_rotate"
        systemctl daemon-reload
        systemctl enable "$old_unit" >/dev/null 2>&1 || true
        systemctl start mediamtx.service "$old_unit" || true
        die "Data migration failed; the old service was restarted. Checkpoint: $checkpoint_dir"
    fi

    systemctl enable "$new_unit" >/dev/null
    if ! systemctl start mediamtx.service "$new_unit" || ! wait_healthy "$new_prefix/livedock-server"; then
        systemctl stop "$new_unit" >/dev/null 2>&1 || true
        systemctl stop mediamtx.service >/dev/null 2>&1 || true
        systemctl disable "$new_unit" >/dev/null 2>&1 || true
        rm -f "/etc/systemd/system/$new_unit" "$new_rotate"
        systemctl daemon-reload
        systemctl enable "$old_unit" >/dev/null 2>&1 || true
        systemctl start mediamtx.service "$old_unit" || true
        die "LiveDock Server did not become healthy; the old service was restarted. Checkpoint: $checkpoint_dir"
    fi

    rm -f "/etc/systemd/system/$old_unit" "$old_rotate"
    systemctl daemon-reload
    printf 'Migration complete. Old state remains at %s and %s.\n' "$old_state" "$old_config"
    printf 'Rollback: sudo ./migrate-legacy.sh rollback %s\n' "$checkpoint"
}

rollback() {
    local name="$1" checkpoint old_binary
    [[ "$name" =~ ^camdeck-migration\.[A-Za-z0-9]{8}$ ]] || die "Invalid checkpoint name."
    checkpoint="$backups/$name"
    [[ -f "$checkpoint/complete" && -d "$checkpoint/state" && -d "$checkpoint/server-config" ]] || die "Incomplete checkpoint."
    old_binary="$checkpoint/camdeck-server"
    [[ -x "$old_binary" ]] || old_binary="$old_prefix/camdeck-server"
    [[ -x "$old_binary" ]] || die "Old server binary is unavailable."

    systemctl stop "$new_unit" >/dev/null 2>&1 || true
    systemctl stop mediamtx.service >/dev/null 2>&1 || true
    systemctl disable "$new_unit" >/dev/null 2>&1 || true
    rm -f "/etc/systemd/system/$new_unit" "$new_rotate"
    install -m 0644 "$checkpoint/$old_unit" "/etc/systemd/system/$old_unit"
    [[ ! -f "$checkpoint/logrotate" ]] || install -m 0644 "$checkpoint/logrotate" "$old_rotate"
    install -m 0755 "$old_binary" "$old_prefix/camdeck-server"
    systemctl daemon-reload
    systemctl enable "$old_unit" >/dev/null
    if ! systemctl start mediamtx.service "$old_unit" || ! wait_healthy "$old_prefix/camdeck-server"; then
        die "The old service did not become healthy. Inspect journalctl -u $old_unit."
    fi
    printf 'Rollback complete. LiveDock state remains at %s for inspection.\n' "$new_state"
    printf 'Remove any remaining livedock-* paths in MediaMTX manually before returning to normal operation.\n'
}

case "${1:-}" in
    migrate) [[ $# == 1 ]] || die "Usage: sudo ./migrate-legacy.sh migrate" ; migrate ;;
    rollback) [[ $# == 2 ]] || die "Usage: sudo ./migrate-legacy.sh rollback <checkpoint-name>" ; rollback "$2" ;;
    *) die "Usage: sudo ./migrate-legacy.sh migrate|rollback <checkpoint-name>" ;;
esac

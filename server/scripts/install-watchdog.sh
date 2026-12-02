#!/usr/bin/env bash
# Install the LiveDock operational media watchdog on a native systemd host.
#
# This component installer does not replace the signed Server release lifecycle.
# It creates the dedicated watchdog account, the read-only database group, the
# state directory, units, the MediaMTX start guard and the fixed stop helper.
# It never starts MediaMTX, changes camera configuration or grants sudo.
#
# Usage: sudo ./install-watchdog.sh [--binary PATH] [--no-start]
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SOURCE_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
BINARY="$SOURCE_ROOT/livedock-watchdog"
START_SERVICE=1
SERVICE_USER=livedock-watchdog
DB_GROUP=livedock-db
STATE_DIR=/var/lib/livedock-watchdog
RUNTIME_DIR=/run/livedock-watchdog
INSTALL_DIR=/opt/livedock
UNIT_DIR=/etc/systemd/system
MEDIAMTX_DROPIN_DIR="$UNIT_DIR/mediamtx.service.d"

while [[ $# -gt 0 ]]; do
    case "$1" in
        --binary) BINARY="${2:-}"; shift 2 ;;
        --no-start) START_SERVICE=0; shift ;;
        -h|--help) sed -n '2,12p' "$0"; exit 0 ;;
        *) echo "Unknown argument: $1" >&2; exit 2 ;;
    esac
done

if [[ "$(id -u)" -ne 0 ]]; then
    echo "Run as root (sudo)." >&2
    exit 1
fi
if [[ "$(uname -s)" != "Linux" ]]; then
    echo "This installer targets Linux." >&2
    exit 1
fi
for command in systemctl getent groupadd useradd usermod install systemd-tmpfiles curl; do
    command -v "$command" >/dev/null 2>&1 || { echo "Required command not found: $command" >&2; exit 1; }
done
[[ -x "$BINARY" ]] || { echo "Watchdog binary not found: $BINARY" >&2; exit 1; }
for file in "$SOURCE_ROOT/systemd/livedock-watchdog.service" \
    "$SOURCE_ROOT/systemd/livedock-watchdog-apply.service" \
    "$SOURCE_ROOT/systemd/livedock-watchdog-apply.path" \
    "$SOURCE_ROOT/systemd/mediamtx-watchdog.conf" \
    "$SOURCE_ROOT/systemd/livedock-watchdog.tmpfiles.conf"; do
    [[ -f "$file" ]] || { echo "Missing component: $file" >&2; exit 1; }
done

getent group "$DB_GROUP" >/dev/null 2>&1 || groupadd --system "$DB_GROUP"
getent group "$SERVICE_USER" >/dev/null 2>&1 || groupadd --system "$SERVICE_USER"
if ! id -u "$SERVICE_USER" >/dev/null 2>&1; then
    useradd --system --gid "$SERVICE_USER" --home-dir "$STATE_DIR" \
        --shell /usr/sbin/nologin --no-create-home "$SERVICE_USER"
fi
id -nG livedock | tr ' ' '\n' | grep -Fxq "$DB_GROUP" || usermod -aG "$DB_GROUP" livedock
id -nG "$SERVICE_USER" | tr ' ' '\n' | grep -Fxq "$DB_GROUP" || usermod -aG "$DB_GROUP" "$SERVICE_USER"

# The database is owner-livedock and group-readable only by the dedicated
# group. The setgid directory preserves that group on WAL and SHM files.
install -d -o livedock -g "$DB_GROUP" -m 0750 /var/lib/livedock
chown livedock:"$DB_GROUP" /var/lib/livedock
chgrp "$DB_GROUP" /var/lib/livedock
chmod 2750 /var/lib/livedock
for path in /var/lib/livedock/livedock.db /var/lib/livedock/livedock.db-wal /var/lib/livedock/livedock.db-shm; do
    [[ -e "$path" ]] || continue
    chgrp "$DB_GROUP" "$path"
    chmod 0640 "$path"
done

install -d -o root -g "$SERVICE_USER" -m 1770 "$STATE_DIR"
install -d -o root -g "$SERVICE_USER" -m 0775 "$RUNTIME_DIR"
install -d -o root -g root -m 0755 "$INSTALL_DIR"
install -o root -g root -m 0755 "$BINARY" "$INSTALL_DIR/livedock-watchdog"
install -o root -g root -m 0644 "$SOURCE_ROOT/systemd/livedock-watchdog.service" "$UNIT_DIR/livedock-watchdog.service"
install -o root -g root -m 0644 "$SOURCE_ROOT/systemd/livedock-watchdog-apply.service" "$UNIT_DIR/livedock-watchdog-apply.service"
install -o root -g root -m 0644 "$SOURCE_ROOT/systemd/livedock-watchdog-apply.path" "$UNIT_DIR/livedock-watchdog-apply.path"
install -d -o root -g root -m 0755 "$MEDIAMTX_DROPIN_DIR"
install -o root -g root -m 0644 "$SOURCE_ROOT/systemd/mediamtx-watchdog.conf" "$MEDIAMTX_DROPIN_DIR/10-livedock-watchdog.conf"
install -d -o root -g root -m 0755 "$UNIT_DIR/livedock-server.service.d"
install -o root -g root -m 0644 "$SOURCE_ROOT/systemd/livedock-server-db.conf" "$UNIT_DIR/livedock-server.service.d/20-livedock-db.conf"
install -o root -g root -m 0644 "$SOURCE_ROOT/systemd/livedock-watchdog.tmpfiles.conf" /etc/tmpfiles.d/livedock-watchdog.conf
systemd-tmpfiles --create /etc/tmpfiles.d/livedock-watchdog.conf
chmod 0775 "$RUNTIME_DIR"
chown root:"$SERVICE_USER" "$RUNTIME_DIR"

if [[ ! -e "$STATE_DIR/installed" ]]; then
    LIVEDOCK_WATCHDOG_STATE_DIR="$STATE_DIR" LIVEDOCK_WATCHDOG_RUNTIME_DIR="$RUNTIME_DIR" \
        "$INSTALL_DIR/livedock-watchdog" init
fi
systemctl daemon-reload
systemctl enable livedock-watchdog.service livedock-watchdog-apply.path >/dev/null
# Apply the group/UMask policy and ensure new WAL/SHM files are readable by
# the watchdog. This restarts the control plane, not MediaMTX.
systemctl try-restart livedock-server.service
for _ in $(seq 15); do
    if curl -fsS --max-time 1 http://127.0.0.1:8080/healthz >/dev/null 2>&1; then break; fi
    sleep 1
done
if [[ "$START_SERVICE" -eq 1 ]]; then
    systemctl start livedock-watchdog-apply.path
    systemctl restart livedock-watchdog.service
fi
echo "Watchdog installed. State: $STATE_DIR; runtime: $RUNTIME_DIR"
echo "MediaMTX was not restarted. The start guard applies on its next start."
echo "Manual resume: sudo $INSTALL_DIR/livedock-watchdog resume --confirm"

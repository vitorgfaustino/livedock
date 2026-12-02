#!/usr/bin/env bash
# LiveDock Server — native installation helper.
#
# Target: Linux with systemd. The binary must be built for the host
# architecture (see scripts/build.sh). This script creates a dedicated
# service user, protected configuration, persistent data directory and
# systemd unit. It does not modify MediaMTX, the firewall or the network.
#
# Usage: sudo ./install.sh [--binary PATH] [--start]
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SOURCE_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
BINARY="$SOURCE_ROOT/livedock-server"
UNIT_FILE="$SOURCE_ROOT/systemd/livedock-server.service"
SERVICE_USER="livedock"
INSTALL_DIR="/opt/livedock"
CONFIG_DIR="/etc/livedock"
STATE_DIR="/var/lib/livedock"
START_SERVICE=0

while [[ $# -gt 0 ]]; do
    case "$1" in
        --binary) BINARY="${2:-}"; shift 2 ;;
        --start) START_SERVICE=1; shift ;;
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
for command in systemctl install openssl base64; do
    command -v "$command" >/dev/null 2>&1 || { echo "Required command not found: $command" >&2; exit 1; }
done
[[ -x "$BINARY" ]] || { echo "Server binary not found or not executable: $BINARY" >&2; exit 1; }
[[ -f "$UNIT_FILE" ]] || { echo "Missing unit: $UNIT_FILE" >&2; exit 1; }

if ! getent group "$SERVICE_USER" >/dev/null 2>&1; then
    groupadd --system "$SERVICE_USER"
fi
if ! id -u "$SERVICE_USER" >/dev/null 2>&1; then
    useradd --system --gid "$SERVICE_USER" --home-dir "$STATE_DIR" \
        --shell /usr/sbin/nologin --no-create-home "$SERVICE_USER"
fi

install -d -o root -g root -m 0755 "$INSTALL_DIR"
install -d -o root -g "$SERVICE_USER" -m 0750 "$CONFIG_DIR"
install -d -o "$SERVICE_USER" -g "$SERVICE_USER" -m 0700 "$STATE_DIR"
install -o root -g root -m 0755 "$BINARY" "$INSTALL_DIR/livedock-server"

umask 077
if [[ ! -f "$CONFIG_DIR/master.key" ]]; then
    openssl rand -base64 32 > "$CONFIG_DIR/master.key"
    chown "$SERVICE_USER:$SERVICE_USER" "$CONFIG_DIR/master.key"
    chmod 0600 "$CONFIG_DIR/master.key"
    echo "Generated master key: $CONFIG_DIR/master.key"
else
    echo "Preserving existing master key: $CONFIG_DIR/master.key"
fi

if [[ ! -f "$CONFIG_DIR/server.env" ]]; then
    api_password="$(openssl rand -hex 24)"
    cat > "$CONFIG_DIR/server.env" <<EOF
# LiveDock Server configuration. Keep this file private.
LIVEDOCK_LISTEN=127.0.0.1:8080
LIVEDOCK_DB=$STATE_DIR/livedock.db
LIVEDOCK_UPDATES_DIR=$STATE_DIR/updates
LIVEDOCK_ANDROID_PACKAGE=app.livedock.android
LIVEDOCK_UPDATE_MAX_BYTES=134217728
LIVEDOCK_UPDATES_MAX_TOTAL_BYTES=2147483648
LIVEDOCK_UPDATE_CONCURRENCY=2
LIVEDOCK_MASTER_KEY=$CONFIG_DIR/master.key
LIVEDOCK_PUBLIC_RTSP_BASE=rtsp://127.0.0.1:8554
LIVEDOCK_MEDIAMTX_API=http://127.0.0.1:9997
LIVEDOCK_MEDIAMTX_USER=livedock-server
LIVEDOCK_MEDIAMTX_PASSWORD=$api_password
LIVEDOCK_MEDIAMTX_HLS=http://127.0.0.1:8888
LIVEDOCK_MEDIAMTX_WHEP=http://127.0.0.1:8889
LIVEDOCK_SECURE_COOKIES=false
LIVEDOCK_SESSION_TTL=12h
LIVEDOCK_AUTH_EXPIRE=30m
# Temporary playback credentials and the maximum life of an established
# WebRTC/HLS session. Shorter values reduce residual access after a server loss.
LIVEDOCK_PLAYBACK_GRANT_TTL=2m
LIVEDOCK_PLAYBACK_SESSION_TTL=5m
# Comma-separated proxy CIDRs allowed to set X-Forwarded-For/Proto.
LIVEDOCK_TRUSTED_PROXIES=
# Explicit exceptions for loopback/link-local origins. Leave empty in production.
LIVEDOCK_ORIGIN_ALLOWED_CIDRS=
EOF
    chown root:"$SERVICE_USER" "$CONFIG_DIR/server.env"
    chmod 0640 "$CONFIG_DIR/server.env"
    echo "Installed configuration: $CONFIG_DIR/server.env"
else
    echo "Preserving existing configuration: $CONFIG_DIR/server.env"
fi

install -o root -g root -m 0644 "$UNIT_FILE" /etc/systemd/system/livedock-server.service
if [[ -d /etc/logrotate.d ]]; then
    install -o root -g root -m 0644 "$SOURCE_ROOT/systemd/logrotate.d-livedock" /etc/logrotate.d/livedock
fi
systemctl daemon-reload
systemctl enable livedock-server.service >/dev/null
echo "Installed LiveDock Server and enabled the systemd unit."

if [[ "$START_SERVICE" -eq 1 ]]; then
    systemctl restart livedock-server.service
    echo "Service started. Check: systemctl status livedock-server"
else
    echo "Service not started. After editing $CONFIG_DIR/server.env:"
    echo "  systemctl start livedock-server"
fi
echo "First-run setup token: $STATE_DIR/setup-token (read it with sudo)"

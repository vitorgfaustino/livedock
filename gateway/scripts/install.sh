#!/usr/bin/env bash
# LiveDock MediaMTX Gateway — native installation/update helper.
#
# Target: Debian 13 (or a compatible systemd distribution), Linux AMD64/ARM64.
# The release version is pinned. The archive is verified against the official
# SHA-256 before installation. Existing configuration is never overwritten.
#
# Usage: sudo ./gateway/scripts/install.sh [--start]
#   --start   start or restart the service after installing (default: only enable)
#
# This script does not install a real configuration for you and does not print
# credentials. Edit /etc/mediamtx/mediamtx.yml before exposing the gateway.
set -euo pipefail

VERSION="1.21.4"
SHA256_AMD64="be0c05d9c8af8338116977e7f1c3fcb409fbf882075e5ab075cf8baad76a59d2"
SHA256_ARM64="47784081da54c0608ea4dc359f5cfb19880209434769c532b3ed3a67ea99c29d"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SOURCE_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
CONFIG_EXAMPLE="$SOURCE_ROOT/config/mediamtx.example.yml"
UNIT_FILE="$SOURCE_ROOT/systemd/mediamtx.service"
SERVICE_USER="mediamtx"
CONFIG_DIR="/etc/mediamtx"
CONFIG_FILE="$CONFIG_DIR/mediamtx.yml"
ENV_FILE="$CONFIG_DIR/mediamtx.env"
INSTALL_DIR="/opt/mediamtx"
STATE_DIR="/var/lib/mediamtx"
START_SERVICE=0
TMP_DIR=""

usage() {
    sed -n '2,12p' "$0"
}

cleanup() {
    if [[ -n "$TMP_DIR" && -d "$TMP_DIR" ]]; then
        rm -rf "$TMP_DIR"
    fi
}
trap cleanup EXIT

for arg in "$@"; do
    case "$arg" in
        --start) START_SERVICE=1 ;;
        -h|--help) usage; exit 0 ;;
        *) echo "Unknown argument: $arg" >&2; usage >&2; exit 2 ;;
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

case "$(uname -m)" in
    x86_64|amd64) ARCH="amd64"; EXPECTED_SHA="$SHA256_AMD64" ;;
    aarch64|arm64) ARCH="arm64"; EXPECTED_SHA="$SHA256_ARM64" ;;
    *) echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

for command in curl tar sha256sum systemctl install; do
    command -v "$command" >/dev/null 2>&1 || {
        echo "Required command not found: $command" >&2
        exit 1
    }
done
for file in "$CONFIG_EXAMPLE" "$UNIT_FILE"; do
    [[ -f "$file" ]] || { echo "Missing file: $file" >&2; exit 1; }
done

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

TMP_DIR="$(mktemp -d)"
ARCHIVE="$TMP_DIR/mediamtx.tar.gz"
URL="https://github.com/bluenviron/mediamtx/releases/download/v${VERSION}/mediamtx_v${VERSION}_linux_${ARCH}.tar.gz"

echo "Downloading MediaMTX v${VERSION} (${ARCH})..."
curl -fsSL --proto '=https' --tlsv1.2 -o "$ARCHIVE" "$URL"
ACTUAL_SHA="$(sha256sum "$ARCHIVE" | awk '{print $1}')"
if [[ "$ACTUAL_SHA" != "$EXPECTED_SHA" ]]; then
    echo "SHA-256 mismatch for $URL" >&2
    echo "expected: $EXPECTED_SHA" >&2
    echo "actual:   $ACTUAL_SHA" >&2
    exit 1
fi
echo "SHA-256 verified."

tar -xzf "$ARCHIVE" -C "$TMP_DIR"
[[ -x "$TMP_DIR/mediamtx" ]] || { echo "Archive does not contain mediamtx." >&2; exit 1; }

install -o root -g root -m 0755 "$TMP_DIR/mediamtx" "$INSTALL_DIR/mediamtx"
if [[ -f "$TMP_DIR/LICENSE" ]]; then
    install -o root -g root -m 0644 "$TMP_DIR/LICENSE" "$INSTALL_DIR/LICENSE"
fi

if [[ ! -f "$CONFIG_FILE" ]]; then
    install -o root -g "$SERVICE_USER" -m 0640 "$CONFIG_EXAMPLE" "$CONFIG_FILE"
    echo "Installed reference configuration: $CONFIG_FILE"
    echo "Edit the placeholders before starting or exposing the gateway."
else
    echo "Preserving existing configuration: $CONFIG_FILE"
fi
if [[ ! -f "$ENV_FILE" ]]; then
    install -o root -g root -m 0600 /dev/null "$ENV_FILE"
fi

install -o root -g root -m 0644 "$UNIT_FILE" /etc/systemd/system/mediamtx.service
if [[ -d /etc/logrotate.d ]]; then
    install -o root -g root -m 0644 "$SOURCE_ROOT/systemd/logrotate.d-mediamtx" /etc/logrotate.d/mediamtx
fi
systemctl daemon-reload
systemctl enable mediamtx.service >/dev/null
echo "Installed MediaMTX v${VERSION} and enabled the systemd unit."

if [[ "$START_SERVICE" -eq 1 ]]; then
    if ! "$INSTALL_DIR/mediamtx" --validate-conf="$CONFIG_FILE"; then
        echo "Configuration validation failed; service was not started." >&2
        exit 1
    fi
    systemctl restart mediamtx.service
    echo "Service restarted. Check: systemctl status mediamtx"
else
    echo "Service not started. After editing the configuration:"
    echo "  systemctl start mediamtx"
fi
echo "Configuration: $CONFIG_FILE (root:${SERVICE_USER}, 0640)"
echo "Environment:   $ENV_FILE (root:root, 0600)"

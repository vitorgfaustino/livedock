#!/usr/bin/env bash
# LiveDock MediaMTX Gateway — service removal helper.
#
# Usage: sudo ./gateway/scripts/uninstall.sh [--purge]
#   default  stop/disable service, remove unit and binary, preserve configuration
#   --purge  also remove /etc/mediamtx and the service user
set -euo pipefail

PURGE=0
for arg in "$@"; do
    case "$arg" in
        --purge) PURGE=1 ;;
        -h|--help)
            sed -n '2,6p' "$0"
            exit 0
            ;;
        *) echo "Unknown argument: $arg" >&2; exit 2 ;;
    esac
done

if [[ "$(id -u)" -ne 0 ]]; then
    echo "Run as root (sudo)." >&2
    exit 1
fi

systemctl disable --now mediamtx.service >/dev/null 2>&1 || true
rm -f /etc/systemd/system/mediamtx.service
systemctl daemon-reload
rm -f /opt/mediamtx/mediamtx /opt/mediamtx/mediamtx.previous /opt/mediamtx/LICENSE
rmdir /opt/mediamtx 2>/dev/null || true

if [[ "$PURGE" -eq 1 ]]; then
    rm -rf /etc/mediamtx /var/lib/mediamtx
    if id -u mediamtx >/dev/null 2>&1; then
        userdel mediamtx 2>/dev/null || true
    fi
    if getent group mediamtx >/dev/null 2>&1; then
        groupdel mediamtx 2>/dev/null || true
    fi
    echo "Service, binary, configuration and service user removed."
else
    echo "Service and binary removed. Configuration and state preserved."
fi

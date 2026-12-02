#!/usr/bin/env bash
# LiveDock Server — removal helper.
#
# Usage: sudo ./uninstall.sh [--purge]
#   default  stop/disable service, remove unit and binary, preserve config/data
#   --purge  also remove /etc/livedock and /var/lib/livedock and the service user
set -euo pipefail

PURGE=0
for arg in "$@"; do
    case "$arg" in
        --purge) PURGE=1 ;;
        -h|--help) sed -n '2,7p' "$0"; exit 0 ;;
        *) echo "Unknown argument: $arg" >&2; exit 2 ;;
    esac
done

if [[ "$(id -u)" -ne 0 ]]; then
    echo "Run as root (sudo)." >&2
    exit 1
fi

systemctl disable --now livedock-server.service >/dev/null 2>&1 || true
rm -f /etc/systemd/system/livedock-server.service
systemctl daemon-reload
rm -f /opt/livedock/livedock-server
rmdir /opt/livedock 2>/dev/null || true
rm -f /etc/logrotate.d/livedock

if [[ "$PURGE" -eq 1 ]]; then
    rm -rf /etc/livedock /var/lib/livedock /var/log/livedock
    if id -u livedock >/dev/null 2>&1; then
        userdel livedock 2>/dev/null || true
    fi
    if getent group livedock >/dev/null 2>&1; then
        groupdel livedock 2>/dev/null || true
    fi
    echo "Service, binary, configuration, data, logs and service user removed."
else
    echo "Service and binary removed. Configuration and data preserved."
fi

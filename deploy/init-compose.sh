#!/usr/bin/env bash
# Prepare the persistent state for the LiveDock Docker Compose profile.
# Run as root on the Linux Docker host, before the first `docker compose up`.
set -euo pipefail
umask 077
root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
[[ "$(id -u)" == 0 && $# == 1 && "$1" == /* && "$1" != / ]] || {
    echo "Usage: sudo ./init-compose.sh /absolute/new-state-directory" >&2
    exit 2
}
state="$1"
[[ "$state" != *$'\n'* && "$state" != *'"'* ]] || {
    echo "State path cannot contain quotes or newlines." >&2
    exit 2
}
[[ -d "$(dirname -- "$state")" && ! -e "$state" && ! -L "$state" ]] || {
    echo "State directory must be new and its parent must already exist." >&2
    exit 1
}
mkdir -m 0700 -- "$state"
install -d -o 10001 -g 10001 -m 0700 "$state/database" "$state/server-logs"
install -d -o 10002 -g 10002 -m 0750 "$state/gateway-logs"
# Create the MediaMTX file before start so mode and cross-service access are fixed.
install -o 10002 -g 10002 -m 0640 /dev/null "$state/gateway-logs/mediamtx.log"
openssl rand -base64 32 > "$state/master.key"
chown 10001:10001 "$state/master.key"
chmod 0400 "$state/master.key"
{
    sed '/^LIVEDOCK_MEDIAMTX_PASSWORD=/d' "$root/server.env.example"
    printf 'LIVEDOCK_MEDIAMTX_PASSWORD=%s\n' "$(openssl rand -hex 32)"
} > "$state/server.env"
install -o root -g 10002 -m 0640 "$root/mediamtx.yml" "$state/mediamtx.yml"
if [[ -x "$root/bin/mediamtx" ]]; then
    "$root/bin/mediamtx" --validate-conf="$state/mediamtx.yml" >/dev/null
fi
{
    printf '"%s/server-logs/livedock-server.log" "%s/gateway-logs/mediamtx.log" {\n' "$state" "$state"
    printf '    daily\n    rotate 7\n    maxsize 10M\n    missingok\n    notifempty\n'
    printf '    compress\n    delaycompress\n    copytruncate\n    su root root\n}\n'
} > "$state/logrotate.conf"
echo "Initialized LiveDock Compose state at $state"
echo "Review $state/server.env and set LIVEDOCK_PUBLIC_RTSP_BASE to the address"
echo "the managed APP can reach, then start the stack with docker compose."

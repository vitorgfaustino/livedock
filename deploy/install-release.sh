#!/usr/bin/env bash
set -euo pipefail
export PATH=/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C
SCRIPT="$(realpath -e -- "${BASH_SOURCE[0]}")"
LIB="${SCRIPT%/*}/release-verify.sh"
[[ -f "$LIB" && ! -L "$LIB" && "$(stat -c '%u:%h' -- "$LIB")" == 0:1 ]] && \
    (( (8#$(stat -c '%a' -- "$LIB") & 022) == 0 )) || { echo "Unsafe bootstrap library." >&2; exit 1; }
# shellcheck source=deploy/release-verify.sh
source "$LIB"
release_linux "$SCRIPT"
case "${1:-}" in
    --bootstrap-host) [[ $# == 1 ]] || release_die "Unexpected host-check argument."; release_bootstrap_host ;;
    --bootstrap-check|--bootstrap-install) action="${1#--}"; shift; release_dispatch "$action" "$@" ;;
    *) release_dispatch first "$@" ;;
esac

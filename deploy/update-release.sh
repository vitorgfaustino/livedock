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
if [[ "${0##*/}" == livedock-backup ]]; then
    release_lock
    if [[ "${1:-}" == restore ]]; then
        installed="${SCRIPT%/*}"
        release_protected "/opt/livedock/sources/${installed##*/}" || release_die "Missing retained signed release."
        release_stage "/opt/livedock/sources/${installed##*/}" "" "" "" "" "" "" >/dev/null
    fi
    env -i PATH="$PATH" LC_ALL=C "${SCRIPT%/*}/native.sh" backup "$@"
    exit
fi
case "${1:-}" in
    check|install|rollback|recover) action="$1"; shift ;;
    -h|--help|'')
        echo "Usage: livedock-update check [SET] | install [SET] | rollback [VERSION] | recover [VERSION]"
        exit ;;
    *) action=install ;; # legacy update-release.sh SET [bundle]
esac
release_dispatch "$action" "$@"

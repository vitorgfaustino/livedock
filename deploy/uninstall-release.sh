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
[[ $# == 0 ]] || release_die "Usage: uninstall-release.sh"
NATIVE="$(realpath -e -- /opt/livedock/current/native.sh)"
release_protected "$NATIVE" || release_die "Unsafe installed lifecycle tool."
release_lock
exec env -i PATH="$PATH" LC_ALL=C "$NATIVE" uninstall

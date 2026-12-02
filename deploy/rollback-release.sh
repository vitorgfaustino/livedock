#!/usr/bin/env bash
set -euo pipefail
export PATH=/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C
SCRIPT="$(realpath -e -- "${BASH_SOURCE[0]}")"
exec "${SCRIPT%/*}/update-release.sh" rollback "$@"

#!/usr/bin/env bash
# Reproducible LiveDock Server, bootstrap and maintenance builds for Linux.
#
# Usage: ./build.sh [amd64|arm64] [version]
#
# Official builds use the Go toolchain pinned in ci/tool-versions.env. A caller
# may override GOTOOLCHAIN explicitly, but a mismatched toolchain fails instead
# of silently changing the build.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SERVER_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
REPO_ROOT="$(cd "$SERVER_ROOT/.." && pwd)"
ARCH="${1:-amd64}"
VERSION="${2:-0.1.0-beta.2}"

case "$ARCH" in
    amd64|arm64) ;;
    *) echo "Usage: $0 [amd64|arm64] [version]" >&2; exit 2 ;;
esac
[[ "$VERSION" =~ ^[0-9][A-Za-z0-9.-]{0,63}$ ]] || { echo "Invalid version." >&2; exit 2; }

if [[ ! -f "$REPO_ROOT/ci/tool-versions.env" ]]; then
    echo "ERROR: ci/tool-versions.env is required to pin the Go toolchain." >&2
    exit 1
fi
# shellcheck source=/dev/null
source "$REPO_ROOT/ci/tool-versions.env"
export GOTOOLCHAIN="${GOTOOLCHAIN:-go$GO_VERSION}"
expected="go$GO_VERSION"
actual="$(go env GOVERSION)"
if [[ "$actual" != "$expected" ]]; then
    echo "ERROR: Go $GO_VERSION is required; found $actual (GOTOOLCHAIN=$GOTOOLCHAIN)." >&2
    exit 1
fi

cd "$SERVER_ROOT"
mkdir -p dist
export CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH"

build_binary() {
    local output="$1" ldflags="$2" package="$3"
    go build -trimpath -buildvcs=false -ldflags="$ldflags" -o "dist/$output" "$package"
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "dist/$output" > "dist/$output.sha256"
    else
        shasum -a 256 "dist/$output" > "dist/$output.sha256"
    fi
    echo "Built dist/$output"
}

build_binary "livedock-server-linux-$ARCH" "-s -w -X main.version=$VERSION" ./cmd/livedock-server
build_binary "livedock-verify-release-linux-$ARCH" "-s -w" ./cmd/livedock-verify-release
build_binary "livedock-admin-linux-$ARCH" "-s -w" ./cmd/livedock-admin
build_binary "livedock-watchdog-linux-$ARCH" "-s -w -X main.version=$VERSION" ./cmd/livedock-watchdog
build_binary "livedock-install-linux-$ARCH" "-s -w -X main.version=$VERSION" ./cmd/livedock-install

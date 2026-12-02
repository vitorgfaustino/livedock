#!/usr/bin/env bash
# Assemble a separate first-install bootstrap from a reviewed checkout.
set -euo pipefail
umask 022
root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
if [[ $# != 2 || ! "$1" =~ ^(amd64|arm64)$ ]]; then
    printf 'Usage: %s amd64|arm64 NEW_DIRECTORY\n' "$0" >&2
    exit 2
fi
arch="$1" output="$2"
dist="$root/server/dist"
if [[ ! -f "$dist/livedock-install-linux-$arch" || ! -f "$dist/livedock-verify-release-linux-$arch" ]]; then
    printf 'Build both binaries from this checkout with server/scripts/build.sh %s VERSION.\n' "$arch" >&2
    exit 1
fi
shopt -s nullglob
keys=("$root/deploy/trust/server-release-keys/"*.pub)
if (( ${#keys[@]} != 1 )); then
    printf 'Exactly one reviewed Server public key is required.\n' >&2
    exit 1
fi

mkdir -m 0755 -- "$output"
trap 'rm -rf -- "$output"' EXIT
install -m 0755 -- "$dist/livedock-install-linux-$arch" "$output/livedock-install"
install -m 0755 -- "$dist/livedock-verify-release-linux-$arch" "$output/livedock-verify-release"
install -m 0755 -- "$root/deploy/install-release.sh" "$output/"
install -m 0644 -- "$root/deploy/release-verify.sh" "$output/"
mkdir -m 0755 -- "$output/trust" "$output/trust/server-release-keys"
install -m 0644 -- "${keys[0]}" "$output/trust/server-release-keys/"
install -m 0644 -- "$root/deploy/trust/"{server-release-key.sha256,revoked-keys.txt} "$output/trust/"
(
    cd -- "$output"
    files=(livedock-install livedock-verify-release install-release.sh release-verify.sh
        trust/server-release-keys/*.pub trust/server-release-key.sha256 trust/revoked-keys.txt)
    if command -v sha256sum >/dev/null; then
        sha256sum -- "${files[@]}" > SHA256SUMS
        sha256sum -- SHA256SUMS
    else
        shasum -a 256 -- "${files[@]}" > SHA256SUMS
        shasum -a 256 -- SHA256SUMS
    fi
)
trap - EXIT

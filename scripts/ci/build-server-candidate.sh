#!/usr/bin/env bash
# Build the Server AMD64/ARM64 binaries, native bundles and checksums.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
# shellcheck source=/dev/null
source ci/tool-versions.env
SOURCE_DATE_EPOCH="$(git show -s --format=%ct HEAD)"
LIVEDOCK_BUILD_COMMIT="$(git rev-parse HEAD)"
export SOURCE_DATE_EPOCH LIVEDOCK_BUILD_COMMIT

VERSION=""
OUT=""
CACHE="${MEDIAMTX_CACHE:-$ROOT/artifacts/cache/mediamtx}"
while [[ $# -gt 0 ]]; do
  case "$1" in
    --version) VERSION="$2"; shift 2 ;;
    --out) OUT="$2"; shift 2 ;;
    --cache) CACHE="$2"; shift 2 ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac
done
[[ -n "$VERSION" && -n "$OUT" ]] || { echo "usage: $0 --version VERSION --out DIR" >&2; exit 2; }
[[ "$VERSION" =~ ^[0-9][A-Za-z0-9.-]{0,63}$ ]] || { echo "invalid version" >&2; exit 2; }

hash_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

mkdir -p "$OUT/server" "$OUT/trust/server-release-keys" "$OUT/build-policy" "$CACHE"
rm -rf server/dist
server/scripts/build.sh amd64 "$VERSION"
server/scripts/build.sh arm64 "$VERSION"
inspect_root="$(mktemp -d "${TMPDIR:-/tmp}/livedock-native-build.XXXXXXXX")"
trap 'rm -rf -- "$inspect_root"' EXIT
(cd server && go build -trimpath -buildvcs=false -o "$inspect_root/verifier" ./cmd/livedock-verify-release)

for arch in amd64 arm64; do
  case "$arch" in
    amd64) expected="$MEDIAMTX_AMD64_SHA256" ;;
    arm64) expected="$MEDIAMTX_ARM64_SHA256" ;;
  esac
  tarball="$CACHE/mediamtx_v${MEDIAMTX_VERSION}_linux_${arch}.tar.gz"
  if [[ ! -f "$tarball" ]]; then
    curl --fail --location --silent --show-error --retry 3 --proto '=https' --tlsv1.2 \
      "https://github.com/bluenviron/mediamtx/releases/download/v${MEDIAMTX_VERSION}/mediamtx_v${MEDIAMTX_VERSION}_linux_${arch}.tar.gz" \
      --output "$tarball"
  fi
  actual="$(hash_file "$tarball")"
  [[ "$actual" == "$expected" ]] \
    || { echo "MediaMTX $arch checksum mismatch" >&2; exit 1; }

  bundle_dir="$OUT/server/livedock-bundle-$arch-$VERSION"
  deploy/package.sh "$arch" "$VERSION" \
    "server/dist/livedock-server-linux-$arch" "$tarball" "$bundle_dir" \
    "server/dist/livedock-verify-release-linux-$arch" \
    "server/dist/livedock-admin-linux-$arch" \
    "server/dist/livedock-watchdog-linux-$arch"
  python3 scripts/release/pack-bundle.py "$bundle_dir" \
    "$OUT/server/livedock-bundle-$arch-$VERSION.tar.gz"
  "$inspect_root/verifier" --inspect-native-build \
    "$OUT/server/livedock-bundle-$arch-$VERSION.tar.gz" "$bundle_dir/NATIVE.json" \
    "$inspect_root/$arch" "$arch" "$VERSION" "$LIVEDOCK_BUILD_COMMIT"
  rm -rf -- "${inspect_root:?}/${arch:?}"

  install -m 0755 "server/dist/livedock-server-linux-$arch" "$OUT/server/"
  install -m 0755 "server/dist/livedock-verify-release-linux-$arch" "$OUT/server/"
  install -m 0755 "server/dist/livedock-admin-linux-$arch" "$OUT/server/"
  install -m 0755 "server/dist/livedock-watchdog-linux-$arch" "$OUT/server/"
  install -m 0644 "server/dist/livedock-server-linux-$arch.sha256" "$OUT/server/"
  install -m 0644 "server/dist/livedock-verify-release-linux-$arch.sha256" "$OUT/server/"
  install -m 0644 "server/dist/livedock-admin-linux-$arch.sha256" "$OUT/server/"
  install -m 0644 "server/dist/livedock-watchdog-linux-$arch.sha256" "$OUT/server/"
  install -m 0644 "$bundle_dir/SBOM.cdx.json" "$OUT/server/SBOM-$arch.cdx.json"
  install -m 0644 "$bundle_dir/NATIVE.json" "$OUT/server/NATIVE-$arch.json"
  printf '%s  %s\n' "$(hash_file "$OUT/server/livedock-bundle-$arch-$VERSION.tar.gz")" \
    "livedock-bundle-$arch-$VERSION.tar.gz" > "$OUT/server/livedock-bundle-$arch-$VERSION.tar.gz.sha256"
  rm -rf "$bundle_dir"
done

for file in ci/tool-versions.env ci/critical-dependencies.json; do
  install -m 0644 "$file" "$OUT/build-policy/"
done
for file in docs/release/android-release-cert.sha256 deploy/trust/revoked-keys.txt   deploy/trust/server-release-key.sha256.example deploy/trust/README.md; do
  install -m 0644 "$file" "$OUT/trust/"
done
install -m 0644 deploy/trust/server-release-keys/README.md "$OUT/trust/server-release-keys/"

(
  cd "$OUT/server"
  files=(livedock-server-linux-* livedock-verify-release-linux-* livedock-admin-linux-* livedock-watchdog-linux-* NATIVE-*.json SBOM-*.cdx.json livedock-bundle-*.tar.gz)
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "${files[@]}" > SHA256SUMS
  else
    shasum -a 256 "${files[@]}" > SHA256SUMS
  fi
)

echo "SERVER_OUT=$OUT/server"
echo "VERSION=$VERSION"

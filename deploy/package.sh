#!/usr/bin/env bash
# Assemble one offline architecture bundle from pre-built artifacts.
set -euo pipefail
if [[ $# -ne 8 ]]; then
    echo "Usage: ./deploy/package.sh amd64|arm64 bundle-version server-binary upstream-mediamtx-tar.gz NEW-output-directory verify-release-binary admin-binary watchdog-binary" >&2
    exit 2
fi
arch="$1" version="$2" server="$3" gateway="$4" output="$5" verifier="$6" admin="$7" watchdog="$8"
[[ "$version" =~ ^[0-9][A-Za-z0-9.-]{0,63}$ ]] || exit 2
case "$arch" in
    amd64) expected=be0c05d9c8af8338116977e7f1c3fcb409fbf882075e5ab075cf8baad76a59d2 ;;
    arm64) expected=47784081da54c0608ea4dc359f5cfb19880209434769c532b3ed3a67ea99c29d ;;
    *) exit 2 ;;
esac
hash() {
    if command -v sha256sum >/dev/null; then sha256sum "$@"; else shasum -a 256 "$@"; fi
}
actual="$(hash < "$gateway")"
[[ "${actual%% *}" == "$expected" ]] || { echo "MediaMTX v1.21.4 checksum mismatch." >&2; exit 1; }
root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
mkdir -m 0755 "$output"
mkdir -p "$output"/{bin,units,rotate,licenses}
install -m 0755 "$server" "$output/bin/livedock-server"
tar -xOf "$gateway" mediamtx > "$output/bin/mediamtx"
chmod 0755 "$output/bin/mediamtx"
tar -xOf "$gateway" LICENSE > "$output/licenses/MediaMTX.txt"
install -m 0755 "$verifier" "$output/bin/livedock-verify-release"
install -m 0755 "$admin" "$output/bin/livedock-admin"
install -m 0755 "$watchdog" "$output/bin/livedock-watchdog"
install -m 0755 "$root/deploy/"{native,install-release,update-release,rollback-release,uninstall-release,release-verify,version-order,init-compose,migrate-legacy}.sh "$output/"
install -m 0644 "$root/deploy/"{compose.yml,mediamtx.yml,server.env.example,Dockerfile,.dockerignore,README.md,RELEASE-NOTES.md} "$output/"
mkdir -m 0755 "$output/trust"
install -m 0644 "$root/deploy/trust/README.md" "$root/deploy/trust/revoked-keys.txt" "$root/deploy/trust/server-release-key.sha256.example" "$output/trust/"
python3 "$root/deploy/generate-sbom.py" "$output/SBOM.cdx.json" "$arch" "$version" \
    "$output/bin/livedock-server" "$output/bin/mediamtx" "$root/server/go.mod" \
    "$output/bin/livedock-verify-release" "$output/bin/livedock-admin" "$output/bin/livedock-watchdog"
install -m 0644 "$root/server/systemd/livedock-server.service" "$root/gateway/systemd/mediamtx.service" "$output/units/"
install -m 0644 "$root/server/systemd/"{livedock-server-db.conf,livedock-watchdog.service,livedock-watchdog-apply.service,livedock-watchdog-apply.path,livedock-watchdog.tmpfiles.conf,mediamtx-watchdog.conf} "$output/units/"
install -m 0644 "$root/deploy/units/"*.conf "$output/units/"
install -m 0644 "$root/server/systemd/logrotate.d-livedock" "$output/rotate/livedock"
install -m 0644 "$root/gateway/systemd/logrotate.d-mediamtx" "$output/rotate/mediamtx"
install -m 0644 "$root/"{LICENSE,NOTICE} "$output/licenses/"
install -m 0644 "$root/server/internal/web/static/HTMX-LICENSE.txt" "$root/server/internal/web/static/HLS-LICENSE.txt" "$output/licenses/"
printf '%s\n' "$arch" > "$output/BUNDLE_ARCH"
printf '%s\n' "$version" > "$output/BUNDLE_VERSION"
python3 "$root/deploy/generate-native-metadata.py" "$output" "$arch" "$version" "${LIVEDOCK_BUILD_COMMIT:-$(git -C "$root" rev-parse HEAD)}"
(
    cd "$output"
    hash BUNDLE_ARCH BUNDLE_VERSION NATIVE.json .dockerignore Dockerfile README.md RELEASE-NOTES.md SBOM.cdx.json bin/* compose.yml \
        init-compose.sh install-release.sh licenses/* mediamtx.yml migrate-legacy.sh native.sh release-verify.sh \
        rollback-release.sh rotate/* server.env.example trust/* units/* uninstall-release.sh update-release.sh version-order.sh > SHA256SUMS
)

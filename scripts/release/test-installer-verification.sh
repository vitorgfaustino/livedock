#!/usr/bin/env bash
# Exercise the corrected first-install bootstrap and installer fail-closed rules
# with disposable keys. The actual systemd install is not executed on this Mac.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/livedock-installer-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT
cd "$ROOT"

COMMIT="$(git rev-parse HEAD)"
VERSION="0.1.0-alpha.2"
CERT="$(tr -d '[:space:]' < docs/release/android-release-cert.sha256)"
KEY_ID="owner-trusted-key"
SET="$TMP/set"
mkdir -p "$SET/server" "$SET/android" "$SET/build-policy" "$SET/homologation" "$SET/trust/server-release-keys" "$TMP/owner"

hash() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | awk '{print $1}'; else shasum -a 256 "$1" | awk '{print $1}'; fi
}

printf 'server fixture\n' > "$SET/server/livedock-server-linux-amd64"
printf 'unsigned apk fixture\n' > "$SET/android/livedock-app-$VERSION-release-unsigned.apk"
printf '{"test": true}\n' > "$SET/build-policy/critical-dependencies.json"
mkdir -p "$TMP/bundle-src"
printf '#!/bin/sh\nexit 0\n' > "$TMP/bundle-src/native.sh"
chmod +x "$TMP/bundle-src/native.sh"
"$ROOT/scripts/release/pack-bundle.py" "$TMP/bundle-src" "$SET/server/livedock-bundle-amd64-$VERSION.tar.gz" >/dev/null
APK="$SET/android/livedock-app-$VERSION-release-unsigned.apk"
SHA="$(hash "$APK")"
SIZE="$(wc -c < "$APK" | tr -d ' ')"
cat > "$SET/android/livedock-app-$VERSION-release-unsigned.metadata.json" <<EOF
{
  "schema": "livedock.android.release-metadata/v1",
  "artifact": {"file": "livedock-app-$VERSION-release-unsigned.apk", "size_bytes": $SIZE, "sha256": "$SHA"},
  "identity": {"application_id": "app.livedock.android", "version_name": "$VERSION", "version_code": 2},
  "signing": {"status": "unsigned"},
  "source": {"commit": "$COMMIT", "worktree_dirty": false}
}
EOF
cp docs/release/android-release-cert.sha256 "$SET/trust/"
printf '%s\n' "# revoked keys" > "$SET/trust/revoked-keys.txt"
printf '%s\n' "not-a-real-key" > "$SET/trust/server-release-keys/README.md"

python3 scripts/release/create-manifest.py \
  --root "$SET" --version "$VERSION" --channel alpha-internal --state release-candidate \
  --commit "$COMMIT" --ref refs/heads/agents/phase-07f-ci-cd \
  --android-metadata "android/livedock-app-$VERSION-release-unsigned.metadata.json" \
  --dependencies build-policy/critical-dependencies.json >/dev/null

(
  cd server
  GOTOOLCHAIN=local go build -trimpath -o "$TMP/verifier" ./cmd/livedock-verify-release
)
# shellcheck source=deploy/release-verify.sh
source "$ROOT/deploy/release-verify.sh"
# shellcheck source=deploy/version-order.sh
source "$ROOT/deploy/version-order.sh"
BUNDLE="server/livedock-bundle-amd64-$VERSION.tar.gz"

echo "== development unsigned candidate =="
release_verify_set "$SET" "$BUNDLE" 1 install "$TMP/verifier" "" "" "" "" >/dev/null
echo "verified"

echo "== official mode refuses candidate state =="
if ( release_verify_set "$SET" "$BUNDLE" 0 install "$TMP/verifier" "" "" "" "" >/dev/null 2>&1 ); then
  echo "ERROR: official mode accepted a release-candidate manifest" >&2
  exit 1
fi
echo "rejected"

echo "== prepare signed and homologated fixture =="
printf 'signed apk fixture\n' > "$SET/android/livedock-app-$VERSION-release.apk"
SIGNED_SHA="$(hash "$SET/android/livedock-app-$VERSION-release.apk")"
SIGNED_SIZE="$(wc -c < "$SET/android/livedock-app-$VERSION-release.apk" | tr -d ' ')"
printf '{"bomFormat":"CycloneDX","specVersion":"1.5","version":1}\n' > "$SET/android/signed-SBOM.cdx.json"
cat > "$SET/android/livedock-app-$VERSION-release.metadata.json" <<EOF
{
  "schema": "livedock.android.release-metadata/v1",
  "artifact": {"file": "livedock-app-$VERSION-release.apk", "size_bytes": $SIGNED_SIZE, "sha256": "$SIGNED_SHA"},
  "identity": {"application_id": "app.livedock.android", "version_name": "$VERSION", "version_code": 2},
  "signing": {"status": "signed", "certificate_sha256": "$CERT"},
  "source": {"commit": "$COMMIT", "worktree_dirty": false}
}
EOF
python3 scripts/release/promote-release.py \
  --manifest "$SET/release-manifest.json" --root "$SET" --to signed-artifact \
  --signed-apk "android/livedock-app-$VERSION-release.apk" \
  --signed-metadata "android/livedock-app-$VERSION-release.metadata.json" \
  --signed-sbom "android/signed-SBOM.cdx.json" >/dev/null
python3 - "$SET" "$VERSION" "$SIGNED_SHA" "$CERT" <<'PY'
import json, sys
from pathlib import Path
set_root, version, signed_sha, cert = sys.argv[1:]
record = {
    "schema": "livedock.android.homologation/v1",
    "status": "approved-with-caveats",
    "artifact": {"file": f"livedock-app-{version}-release.apk", "size_bytes": 20, "sha256": signed_sha},
    "identity": {"application_id": "app.livedock.android", "version_name": version, "version_code": 2},
    "signing": {"certificate_sha256": cert},
}
Path(set_root, "homologation", f"{version}.json").write_text(json.dumps(record) + "\n")
PY
python3 scripts/release/promote-release.py \
  --manifest "$SET/release-manifest.json" --root "$SET" --to homologated-artifact \
  --record "homologation/$VERSION.json" >/dev/null

echo "== independent owner trust =="
openssl genpkey -algorithm ED25519 -out "$TMP/owner-key.pem" 2>/dev/null
openssl pkey -in "$TMP/owner-key.pem" -pubout -out "$TMP/owner/$KEY_ID.pub" 2>/dev/null
chmod 600 "$TMP/owner-key.pem"
OWNER_PIN="$(release_fingerprint "$TMP/owner/$KEY_ID.pub")"
printf '%s\n' "$OWNER_PIN" > "$TMP/owner/key-pin.sha256"
sign_output="$(scripts/release/sign-server-release.sh \
  "$SET/release-manifest.json" "$TMP/owner-key.pem" "$KEY_ID" \
  "$SET/release-manifest.json.ed25519.sig" \
  --key-pin "$TMP/owner/key-pin.sha256")"
KEY_SHA="$(printf '%s\n' "$sign_output" | sed -n 's/^KEY_SHA256=//p')"
[[ "$KEY_SHA" == "$OWNER_PIN" ]] || { echo "ERROR: signer pin mismatch" >&2; exit 1; }
printf '%s\n' "# revoked keys" > "$TMP/owner/revoked-keys.txt"

# Malicious material in the release set must be ignored on first install.
openssl genpkey -algorithm ED25519 -out "$TMP/malicious.pem" 2>/dev/null
openssl pkey -in "$TMP/malicious.pem" -pubout -out "$SET/trust/server-release-keys/malicious.pub" 2>/dev/null
MALICIOUS_PIN="$(release_fingerprint "$SET/trust/server-release-keys/malicious.pub")"
printf '%s\n' "$MALICIOUS_PIN" > "$TMP/malicious.pin.sha256"
printf '%s\n' "$MALICIOUS_PIN" > "$SET/trust/server-release-key.sha256"

echo "== official install with independent trust =="
release_verify_set "$SET" "$BUNDLE" 0 install "$TMP/verifier" \
  "$TMP/owner/$KEY_ID.pub" "$KEY_ID" "$TMP/owner/key-pin.sha256" "$TMP/owner/revoked-keys.txt" >/dev/null
echo "verified"

echo "== missing independent pin =="
if ( release_verify_set "$SET" "$BUNDLE" 0 install "$TMP/verifier" \
  "$TMP/owner/$KEY_ID.pub" "$KEY_ID" "" "" >/dev/null 2>&1 ); then
  echo "ERROR: install accepted a missing independent key pin" >&2
  exit 1
fi
echo "rejected"

echo "== release-set key and pin are not trusted =="
if ( release_verify_set "$SET" "$BUNDLE" 0 install "$TMP/verifier" \
  "$SET/trust/server-release-keys/malicious.pub" "malicious" "$SET/trust/server-release-key.sha256" "" >/dev/null 2>&1 ); then
  echo "ERROR: install accepted trust material from inside the release set" >&2
  exit 1
fi
echo "rejected"

echo "== verifier inside the release set is not trusted for first install =="
cp "$TMP/verifier" "$SET/server/verifier"
if ( release_verify_set "$SET" "$BUNDLE" 0 install "$SET/server/verifier" \
  "$TMP/owner/$KEY_ID.pub" "$KEY_ID" "$TMP/owner/key-pin.sha256" "" >/dev/null 2>&1 ); then
  echo "ERROR: install accepted a first-install verifier from the release set" >&2
  exit 1
fi
rm -f "$SET/server/verifier"
echo "rejected"

echo "== tampered server binary =="
cp "$SET/server/livedock-server-linux-amd64" "$TMP/server.original"
printf 'tampered\n' > "$SET/server/livedock-server-linux-amd64"
if ( release_verify_set "$SET" "$BUNDLE" 0 install "$TMP/verifier" \
  "$TMP/owner/$KEY_ID.pub" "$KEY_ID" "$TMP/owner/key-pin.sha256" "" >/dev/null 2>&1 ); then
  echo "ERROR: installer accepted a tampered binary" >&2
  exit 1
fi
cp "$TMP/server.original" "$SET/server/livedock-server-linux-amd64"
echo "rejected"

echo "== simultaneous manifest, signature and set trust replacement =="
cp "$SET/release-manifest.json" "$TMP/manifest.original"
cp "$SET/release-manifest.json.ed25519.sig" "$TMP/signature.original"
python3 - "$SET/release-manifest.json" "$TMP/manifest.malicious.json" <<'PY'
import json, sys
source, target = sys.argv[1:]
data = json.load(open(source))
data["history"] = data.get("history", []) + [{"state": "tampered", "manifest_sha256": "0" * 64, "at": "2026-11-27T00:00:00Z"}]
open(target, "w").write(json.dumps(data, indent=2, sort_keys=True) + "\n")
PY
cp "$TMP/manifest.malicious.json" "$SET/release-manifest.json"
rm -f "$SET/release-manifest.json.ed25519.sig"
scripts/release/sign-server-release.sh \
  "$SET/release-manifest.json" "$TMP/malicious.pem" "malicious" \
  "$SET/release-manifest.json.ed25519.sig" \
  --key-pin "$TMP/malicious.pin.sha256" >/dev/null
if ( release_verify_set "$SET" "$BUNDLE" 0 install "$TMP/verifier" \
  "$TMP/owner/$KEY_ID.pub" "$KEY_ID" "$TMP/owner/key-pin.sha256" "" >/dev/null 2>&1 ); then
  echo "ERROR: installer accepted a simultaneously replaced manifest/signature/key" >&2
  exit 1
fi
cp "$TMP/manifest.original" "$SET/release-manifest.json"
cp "$TMP/signature.original" "$SET/release-manifest.json.ed25519.sig"
echo "rejected"

echo "== downgrade ordering =="
version_order_ok "0.1.0-alpha.1" "0.1.0-alpha.2" || { echo "ERROR: upgrade rejected" >&2; exit 1; }
if version_order_ok "0.1.0-alpha.2" "0.1.0-alpha.2"; then echo "ERROR: same version accepted" >&2; exit 1; fi
if version_order_ok "0.1.0-alpha.2" "0.1.0-alpha.1"; then echo "ERROR: downgrade accepted" >&2; exit 1; fi
version_order_ok "0.1.0-alpha.2" "0.1.0-alpha.10" || { echo "ERROR: version 10 ordering failed" >&2; exit 1; }
version_order_ok "0.1.0-alpha.3.13-alpha3e1" "0.1.0-alpha.3.14-alpha3e2" || exit 1
version_order_ok "0.1.0-alpha.3.14-alpha3e2" "0.1.0-beta.1" || exit 1
version_order_ok "0.1.0-beta.1" "0.1.0" || exit 1
if version_order_ok "0.1.0" "0.1.0-beta.1"; then exit 1; fi
if version_order_ok "0.1.0-alpha.3.14-test" "0.1.0-alpha.3.14-other"; then exit 1; fi

mkdir -p "$TMP/snapshot-input/unit.d" "$TMP/snapshot"
printf '[Service]\nUMask=0027\n' > "$TMP/snapshot-input/unit.d/fixture.conf"
release_snapshot_path "$TMP/snapshot-input/unit.d" "$TMP/snapshot"
cmp -- "$TMP/snapshot-input/unit.d/fixture.conf" "$TMP/snapshot/${TMP#/}/snapshot-input/unit.d/fixture.conf"
echo "ordering ok"

echo "== offline restore recovery record =="
record="$TMP/restore-journal"
scope="0.1.0-alpha.3.26-alpha3e2"
saved="checkpoint.Ab1234Zx"
digest="$(printf '%064d' 0)"
printf '%s\n' restore "$scope" "$scope" offline-review "$saved" "$digest" on > "$record"
[[ "$(release_restore_record "$record" "$scope" "$saved")" == "$digest on offline-review" ]] || exit 1
printf '%s\n' restore "$scope" "$scope" verified "$saved" "$digest" off > "$record"
[[ "$(release_restore_record "$record" "$scope" "$saved")" == "$digest off verified" ]] || exit 1
printf '%s\n' restore "$scope" "$scope" offline-review "$saved" "$digest" on > "$record"
if release_restore_record "$record" "$scope" checkpoint.Before0; then exit 1; fi
if release_restore_record "$record" 0.1.0-alpha.3.25-alpha3e2 "$saved"; then exit 1; fi
printf '%s\n' dangerous >> "$record"
if release_restore_record "$record" "$scope" "$saved"; then exit 1; fi
printf '%s\n' restore "$scope" "$scope" stopped > "$record"
if release_restore_record "$record" "$scope" "$saved"; then exit 1; fi

echo "== bootstrap preflight port and space fixtures =="
(
  ss() { return 0; }
  release_bootstrap_ports
  ss() {
    if [[ "$*" == *8554 ]]; then printf 'LISTEN fixture\n'; fi
  }
  [[ "$( (release_bootstrap_ports) 2>&1 || : )" == "ERROR: TCP port 8554 is in use." ]]
  ss() {
    if [[ "$*" == *8189 ]]; then printf 'UNCONN fixture\n'; fi
  }
  [[ "$( (release_bootstrap_ports) 2>&1 || : )" == "ERROR: UDP port 8189 is in use." ]]
  df() { printf 'Filesystem 1-blocks Used Available Capacity Mounted\nfixture 200 100 100 50%% /fixture\n'; }
  release_bootstrap_space 100 /fixture
  [[ "$( (release_bootstrap_space 101 /fixture) 2>&1 || : )" == \
     "ERROR: Insufficient staging or installation space on /fixture (need 101 bytes free)." ]]
)

echo "INSTALLER_VERIFICATION_TEST=PASS"

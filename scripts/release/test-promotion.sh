#!/usr/bin/env bash
# Exercise the candidate -> signed -> homologated -> official promotion chain
# with disposable keys and fake APK bytes. No official key or APK is touched.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/livedock-promotion-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT
cd "$ROOT"

COMMIT="$(git rev-parse HEAD)"
VERSION="0.1.0-beta.1"
CERT="$(tr -d '[:space:]' < docs/release/android-release-cert.sha256)"
KEY_ID="disposable-promotion-key"
SET="$TMP/set"
mkdir -p "$SET/android" "$SET/server" "$SET/build-policy" "$SET/homologation" "$TMP/trust"

printf 'unsigned candidate\n' > "$SET/android/livedock-app-$VERSION-release-unsigned.apk"
printf 'server fixture\n' > "$SET/server/fixture.bin"
printf '{"test": true}\n' > "$SET/build-policy/critical-dependencies.json"
APK="$SET/android/livedock-app-$VERSION-release-unsigned.apk"
if command -v sha256sum >/dev/null 2>&1; then SHA="$(sha256sum "$APK" | awk '{print $1}')"; else SHA="$(shasum -a 256 "$APK" | awk '{print $1}')"; fi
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

python3 scripts/release/create-manifest.py \
  --root "$SET" --version "$VERSION" --channel beta --state release-candidate \
  --commit "$COMMIT" --ref refs/heads/main \
  --build-ref "refs/heads/release/candidates/$VERSION/attempt-01" \
  --repository example/livedock \
  --android-metadata "android/livedock-app-$VERSION-release-unsigned.metadata.json" \
  --dependencies build-policy/critical-dependencies.json >/dev/null

printf 'signed candidate\n' > "$SET/android/livedock-app-$VERSION-release.apk"
SIGNED="$SET/android/livedock-app-$VERSION-release.apk"
if command -v sha256sum >/dev/null 2>&1; then SIGNED_SHA="$(sha256sum "$SIGNED" | awk '{print $1}')"; else SIGNED_SHA="$(shasum -a 256 "$SIGNED" | awk '{print $1}')"; fi
SIGNED_SIZE="$(wc -c < "$SIGNED" | tr -d ' ')"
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

if python3 scripts/release/promote-release.py \
  --manifest "$SET/release-manifest.json" --root "$SET" --to signed-artifact \
  --signed-apk "android/livedock-app-$VERSION-release.apk" \
  --signed-metadata "android/livedock-app-$VERSION-release.metadata.json" \
  --signed-sbom "android/signed-SBOM.cdx.json" >/dev/null 2>&1; then
  echo "ERROR: duplicate signed-artifact promotion was accepted" >&2
  exit 1
fi

python3 - "$SET" "$VERSION" "$SIGNED_SHA" "$CERT" "$COMMIT" <<'PY'
import json, sys
from pathlib import Path
set_root, version, signed_sha, cert, commit = sys.argv[1:]
record = {
    "schema": "livedock.android.homologation/v1",
    "status": "approved-with-caveats",
    "artifact": {"file": f"livedock-app-{version}-release.apk", "size_bytes": 17, "sha256": signed_sha},
    "identity": {"application_id": "app.livedock.android", "version_name": version, "version_code": 2},
    "signing": {"certificate_sha256": cert},
}
Path(set_root, "homologation", f"{version}.json").write_text(json.dumps(record) + "\n")
bad = dict(record)
bad["artifact"] = dict(record["artifact"], sha256="0" * 64)
Path(set_root, "homologation", "bad.json").write_text(json.dumps(bad) + "\n")
PY

if python3 scripts/release/promote-release.py \
  --manifest "$SET/release-manifest.json" --root "$SET" --to homologated-artifact \
  --record "homologation/bad.json" >/dev/null 2>&1; then
  echo "ERROR: mismatched homologation record was accepted" >&2
  exit 1
fi
rm -f "$SET/homologation/bad.json"

python3 scripts/release/promote-release.py \
  --manifest "$SET/release-manifest.json" --root "$SET" --to homologated-artifact \
  --record "homologation/$VERSION.json" >/dev/null

promote_official() {
  python3 scripts/release/promote-release.py \
    --manifest "$SET/release-manifest.json" --root "$SET" --to official-release "$@"
}

if promote_official \
  --tag "v$VERSION" --release-url "https://github.com/example/livedock/releases/tag/v$VERSION" \
  --public-repository example/livedock --channel beta \
  --authorized-by owner --authorized-at 2026-11-27T00:00:00Z --confirm NO >/dev/null 2>&1; then
  echo "ERROR: official promotion without confirmation was accepted" >&2
  exit 1
fi

if promote_official \
  --tag "v$VERSION" --release-url "https://github.com/example/livedock/releases/tag/v$VERSION" \
  --public-repository example/livedock --channel beta \
  --authorized-by owner --authorized-at 2026-11-27 --confirm OFFICIAL >/dev/null 2>&1; then
  echo "ERROR: date-only authorization was accepted" >&2
  exit 1
fi

if promote_official \
  --tag "v9.9.9" --release-url "https://github.com/example/livedock/releases/tag/v$VERSION" \
  --public-repository example/livedock --channel beta \
  --authorized-by owner --authorized-at 2026-11-27T00:00:00Z --confirm OFFICIAL >/dev/null 2>&1; then
  echo "ERROR: mismatched tag was accepted" >&2
  exit 1
fi

if promote_official \
  --tag "v$VERSION" --release-url "https://github.com/example/other/releases/tag/v$VERSION" \
  --public-repository example/other --channel beta \
  --authorized-by owner --authorized-at 2026-11-27T00:00:00Z --confirm OFFICIAL >/dev/null 2>&1; then
  echo "ERROR: unauthorized repository was accepted" >&2
  exit 1
fi

if promote_official \
  --tag "v$VERSION" --release-url "https://github.com/example/livedock/releases/tag/v$VERSION" \
  --public-repository example/livedock --channel alpha-internal \
  --authorized-by owner --authorized-at 2026-11-27T00:00:00Z --confirm OFFICIAL >/dev/null 2>&1; then
  echo "ERROR: experimental channel was accepted as official" >&2
  exit 1
fi

if promote_official \
  --tag "v$VERSION" --release-url "https://github.com/example/livedock/releases/tag/v$VERSION" \
  --public-repository example/livedock --channel beta \
  --authorized-by "" --authorized-at 2026-11-27T00:00:00Z --confirm OFFICIAL >/dev/null 2>&1; then
  echo "ERROR: missing authorization owner was accepted" >&2
  exit 1
fi

promote_official \
  --tag "v$VERSION" --release-url "https://github.com/example/livedock/releases/tag/v$VERSION" \
  --public-repository example/livedock --channel beta \
  --authorized-by owner --authorized-at 2026-11-27T00:00:00Z --confirm OFFICIAL >/dev/null

openssl genpkey -algorithm ED25519 -out "$TMP/private.pem" 2>/dev/null
openssl pkey -in "$TMP/private.pem" -pubout -out "$TMP/trust/$KEY_ID.pub" 2>/dev/null
chmod 600 "$TMP/private.pem"
if command -v sha256sum >/dev/null 2>&1; then
  PIN="$(openssl pkey -pubin -in "$TMP/trust/$KEY_ID.pub" -outform DER | tail -c 32 | sha256sum | awk '{print $1}')"
else
  PIN="$(openssl pkey -pubin -in "$TMP/trust/$KEY_ID.pub" -outform DER | tail -c 32 | shasum -a 256 | awk '{print $1}')"
fi
printf '%s\n' "$PIN" > "$TMP/trust/$KEY_ID.sha256"
scripts/release/sign-server-release.sh \
  "$SET/release-manifest.json" "$TMP/private.pem" "$KEY_ID" \
  "$SET/release-manifest.json.ed25519.sig" \
  --key-pin "$TMP/trust/$KEY_ID.sha256" >/dev/null
scripts/release/verify-server-release.sh \
  --manifest "$SET/release-manifest.json" \
  --root "$SET" \
  --trusted-keys-dir "$TMP/trust" \
  --cert-pin-file docs/release/android-release-cert.sha256 \
  --require-state official-release \
  --subset all >/dev/null

echo "PROMOTION_TEST=PASS"

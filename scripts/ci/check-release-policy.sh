#!/usr/bin/env bash
# Preserve the homologated Alpha APK and the official Android certificate pin.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

OFFICIAL_SHA256="5ec0454005c20c25c6f748c85072afdb11c3dd30e6e79b37d1214d9eae9fd87d"
OFFICIAL_SIZE="1858498"
OFFICIAL_CERT="ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b"
RECORD="docs/release/homologation/0.1.0-alpha.1.json"
PIN="docs/release/android-release-cert.sha256"
CERT="docs/release/livedock-release-cert.pem"

[[ -f "$RECORD" ]] || { echo "ERROR: missing $RECORD" >&2; exit 1; }
[[ -f "$PIN" ]] || { echo "ERROR: missing $PIN" >&2; exit 1; }
[[ -f "$CERT" ]] || { echo "ERROR: missing $CERT" >&2; exit 1; }

pin="$(tr -d '[:space:]' < "$PIN" | tr '[:upper:]' '[:lower:]')"
[[ "$pin" == "$OFFICIAL_CERT" ]] || { echo "ERROR: certificate pin changed" >&2; exit 1; }

cert_fp="$(openssl x509 -in "$CERT" -noout -fingerprint -sha256 | sed 's/^.*=//' | tr -d ':\r' | tr '[:upper:]' '[:lower:]')"
[[ "$cert_fp" == "$OFFICIAL_CERT" ]] \
  || { echo "ERROR: public certificate does not match the official fingerprint" >&2; exit 1; }

python3 - "$RECORD" "$OFFICIAL_SHA256" "$OFFICIAL_SIZE" "$OFFICIAL_CERT" <<'PY'
import json
import sys
from pathlib import Path

record_path, expected_sha, expected_size, expected_cert = sys.argv[1:]
record = json.loads(Path(record_path).read_text(encoding="utf-8"))
artifact = record.get("artifact", {})
signing = record.get("signing", {})
identity = record.get("identity", {})
errors = []
if record.get("status") not in {"approved", "approved-with-caveats"}:
    errors.append("homologation status is not approved")
if artifact.get("sha256") != expected_sha:
    errors.append("official APK SHA-256 changed")
if artifact.get("size_bytes") != int(expected_size):
    errors.append("official APK size changed")
if signing.get("certificate_sha256") != expected_cert:
    errors.append("official certificate fingerprint changed")
if identity.get("application_id") != "app.livedock.android":
    errors.append("official applicationId changed")
if identity.get("version_name") != "0.1.0-alpha.1" or identity.get("version_code") != 1:
    errors.append("official Alpha version changed")
if errors:
    print("\n".join(errors), file=sys.stderr)
    raise SystemExit(1)
PY

while IFS= read -r tracked; do
  [[ -z "$tracked" ]] && continue
  echo "ERROR: forbidden artifact tracked in Git: $tracked" >&2
  exit 1
done < <(git ls-files '*.apk' '*.aab' '*.jks' '*.keystore' '*.p12' '*.key')

if [[ -f "artifacts/release/0.1.0-alpha.1/livedock-app-0.1.0-alpha.1-release.apk" ]]; then
  cp_via_shasum() {
    if command -v sha256sum >/dev/null 2>&1; then
      sha256sum "$1" | awk '{print $1}'
    else
      shasum -a 256 "$1" | awk '{print $1}'
    fi
  }
  actual="$(cp_via_shasum "artifacts/release/0.1.0-alpha.1/livedock-app-0.1.0-alpha.1-release.apk")"
  [[ "$actual" == "$OFFICIAL_SHA256" ]] \
    || { echo "ERROR: local official APK artifact was modified" >&2; exit 1; }
fi

echo "Official Alpha APK preserved: $OFFICIAL_SHA256"
echo "Official certificate pin preserved: $OFFICIAL_CERT"

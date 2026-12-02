#!/usr/bin/env bash
# Owner-operated official APK signing.
#
# Usage:
#   scripts/release/sign-release.sh <unsigned-apk> <output-apk>
#
# Environment:
#   LIVEDOCK_KEYSTORE              keystore path (default: $HOME/livedock-signing/livedock-release.jks)
#   LIVEDOCK_KEY_ALIAS             key alias (default: livedock-release)
#   LIVEDOCK_EXPECTED_CERT_SHA256  expected signer fingerprint
#   LIVEDOCK_EXPECTED_CERT_FILE    file with the expected fingerprint
#                                  (default: docs/release/android-release-cert.sha256)
#   ANDROID_HOME                   Android SDK path
#
# The keystore password and key password are requested interactively by
# apksigner. They are never accepted as arguments, environment variables, files
# or logs. The official keystore must remain outside this repository.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

die() {
  echo "ERROR: $*" >&2
  exit 1
}

usage() {
  echo "Usage: $0 <unsigned-apk> <output-apk>" >&2
  exit 2
}

hash_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

[[ $# -eq 2 ]] || usage
INPUT="$1"
OUTPUT="$2"
[[ -f "$INPUT" ]] || die "unsigned APK not found: $INPUT"
[[ ! -e "$OUTPUT" ]] || die "output already exists: $OUTPUT"

EXPECTED_CERT="${LIVEDOCK_EXPECTED_CERT_SHA256:-}"
EXPECTED_CERT_FILE="${LIVEDOCK_EXPECTED_CERT_FILE:-$ROOT/docs/release/android-release-cert.sha256}"
if [[ -z "$EXPECTED_CERT" && -f "$EXPECTED_CERT_FILE" ]]; then
  EXPECTED_CERT="$(tr -d '[:space:]' < "$EXPECTED_CERT_FILE")"
fi
[[ -n "$EXPECTED_CERT" ]] \
  || die "expected certificate fingerprint is required; set LIVEDOCK_EXPECTED_CERT_SHA256 or create $EXPECTED_CERT_FILE"
EXPECTED_CERT="$(printf '%s' "$EXPECTED_CERT" | tr '[:upper:]' '[:lower:]')"
[[ "$EXPECTED_CERT" =~ ^[0-9a-f]{64}$ ]] \
  || die "expected certificate fingerprint must be 64 hexadecimal characters"

KEYSTORE="${LIVEDOCK_KEYSTORE:-$HOME/livedock-signing/livedock-release.jks}"
KEY_ALIAS="${LIVEDOCK_KEY_ALIAS:-livedock-release}"
[[ -f "$KEYSTORE" ]] || die "keystore not found: $KEYSTORE (generate it manually; see docs/development/RELEASE-SIGNING.md)"

KEYSTORE_DIR="$(cd "$(dirname "$KEYSTORE")" && pwd -P)"
KEYSTORE_ABS="$KEYSTORE_DIR/$(basename "$KEYSTORE")"
ROOT_ABS="$(cd "$ROOT" && pwd -P)"
case "$KEYSTORE_ABS" in
  "$ROOT_ABS"/*) die "the official keystore must stay outside the Git repository" ;;
esac

if [[ -z "${JAVA_HOME:-}" || ! -x "$JAVA_HOME/bin/java" ]]; then
  if [[ "$(uname -s)" == "Darwin" ]]; then
    JAVA_HOME="$(/usr/libexec/java_home -v 17 2>/dev/null || true)"
  fi
  if [[ -z "${JAVA_HOME:-}" && -d "/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home" ]]; then
    JAVA_HOME="/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home"
  fi
fi
[[ -n "${JAVA_HOME:-}" && -x "$JAVA_HOME/bin/java" ]] || die "JDK 17 not found. Set JAVA_HOME."
export JAVA_HOME
export PATH="$JAVA_HOME/bin:$PATH"

if [[ -z "${ANDROID_HOME:-}" ]]; then
  for candidate in "$HOME/Library/Android/sdk" "/opt/homebrew/share/android-commandlinetools"; do
    if [[ -d "$candidate" ]]; then
      ANDROID_HOME="$candidate"
      break
    fi
  done
fi
[[ -n "${ANDROID_HOME:-}" ]] || die "Android SDK not found. Set ANDROID_HOME."

BUILD_TOOLS=""
for candidate in "$ANDROID_HOME/build-tools/35.0.0" "$ANDROID_HOME"/build-tools/*; do
  if [[ -x "$candidate/apksigner" && -x "$candidate/zipalign" ]]; then
    BUILD_TOOLS="$candidate"
    break
  fi
done
[[ -n "$BUILD_TOOLS" ]] || die "apksigner and zipalign not found in the Android SDK."

# Never promote an already signed build, especially a debug-signed one.
if "$BUILD_TOOLS/apksigner" verify "$INPUT" >/dev/null 2>&1; then
  die "input is already signed; provide the Gradle unsigned release artifact"
fi

mkdir -p "$(dirname "$OUTPUT")"
umask 077
TMP="$(mktemp -d "${TMPDIR:-/tmp}/livedock-sign.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

"$BUILD_TOOLS/zipalign" -f -p 4 "$INPUT" "$TMP/aligned.apk"
"$BUILD_TOOLS/zipalign" -c -p 4 "$TMP/aligned.apk" >/dev/null

echo "Signing with alias '$KEY_ALIAS'."
echo "apksigner will request the keystore and key passwords interactively."
echo "Do not paste passwords into chat, scripts, arguments or logs."

# No --ks-pass or --key-pass: apksigner prompts on the terminal.
"$BUILD_TOOLS/apksigner" sign \
  --ks "$KEYSTORE_ABS" \
  --ks-key-alias "$KEY_ALIAS" \
  --v4-signing-enabled false \
  --out "$OUTPUT" \
  "$TMP/aligned.apk"

VERIFY_HEADER="$("$BUILD_TOOLS/apksigner" verify --verbose --print-certs "$OUTPUT")"
printf '%s\n' "$VERIFY_HEADER" | grep -E '^(Verifies|Verified using v[23] scheme|Signer #1 certificate (DN|SHA-256))' || true

CERT_SHA256="$(printf '%s\n' "$VERIFY_HEADER" | sed -n 's/^Signer #1 certificate SHA-256 digest: //p' | head -1)"
[[ -n "$CERT_SHA256" ]] || die "could not read the signing certificate fingerprint"
[[ "$CERT_SHA256" != "88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620" ]] \
  || die "the output is signed with the Android debug certificate"

if [[ -n "$EXPECTED_CERT" && "$CERT_SHA256" != "$EXPECTED_CERT" ]]; then
  rm -f "$OUTPUT"
  die "signing key does not match the expected fingerprint; output removed"
fi

chmod 0644 "$OUTPUT"
echo "APK=$OUTPUT"
echo "SHA256=$(hash_file "$OUTPUT")"
echo "CERT_SHA256=$CERT_SHA256"
echo "EXPECTED_CERT_SHA256=$EXPECTED_CERT"
echo "EXPECTED_CERT_MATCH=yes"
echo "Next: scripts/release/package-release.sh $OUTPUT"

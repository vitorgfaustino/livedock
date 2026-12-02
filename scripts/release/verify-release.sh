#!/usr/bin/env bash
# Validate an official LiveDock APP release APK.
#
# Usage: scripts/release/verify-release.sh [--expected-cert SHA256] <apk>
#
# Environment:
#   LIVEDOCK_EXPECTED_CERT_SHA256  expected signer fingerprint (required)
#   LIVEDOCK_EXPECTED_CERT_FILE    file with the expected fingerprint
#                                  (default: docs/release/android-release-cert.sha256)
#   LIVEDOCK_CERT_FILE             public certificate
#                                  (default: docs/release/livedock-release-cert.pem)
#   ANDROID_HOME                   Android SDK path
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GRADLE_FILE="$ROOT/android/app/build.gradle.kts"

die() {
  echo "ERROR: $*" >&2
  exit 1
}

EXPECTED_CERT="${LIVEDOCK_EXPECTED_CERT_SHA256:-}"
EXPECTED_CERT_FILE="${LIVEDOCK_EXPECTED_CERT_FILE:-$ROOT/docs/release/android-release-cert.sha256}"
APK=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --expected-cert)
      [[ $# -ge 2 ]] || die "--expected-cert requires a SHA-256 value"
      EXPECTED_CERT="$2"
      shift 2
      ;;
    -*)
      die "unknown option: $1"
      ;;
    *)
      [[ -z "$APK" ]] || die "only one APK may be verified"
      APK="$1"
      shift
      ;;
  esac
done
[[ -n "$APK" ]] || { echo "Usage: $0 [--expected-cert SHA256] <apk>" >&2; exit 2; }
[[ -f "$APK" ]] || die "APK not found: $APK"

if [[ -z "$EXPECTED_CERT" && -f "$EXPECTED_CERT_FILE" ]]; then
  EXPECTED_CERT="$(tr -d '[:space:]' < "$EXPECTED_CERT_FILE")"
fi
[[ -n "$EXPECTED_CERT" ]] \
  || die "expected certificate fingerprint is required; set LIVEDOCK_EXPECTED_CERT_SHA256 or create $EXPECTED_CERT_FILE"
EXPECTED_CERT="$(printf '%s' "$EXPECTED_CERT" | tr '[:upper:]' '[:lower:]')"
[[ "$EXPECTED_CERT" =~ ^[0-9a-f]{64}$ ]] \
  || die "expected certificate fingerprint must be 64 hexadecimal characters"

CERT_FILE="${LIVEDOCK_CERT_FILE:-$ROOT/docs/release/livedock-release-cert.pem}"
[[ -f "$CERT_FILE" ]] || die "public release certificate not found: $CERT_FILE"
CERT_FILE_FP="$(openssl x509 -in "$CERT_FILE" -noout -fingerprint -sha256 2>/dev/null \
  | sed 's/^.*=//' | tr -d ':\r' | tr '[:upper:]' '[:lower:]')"
[[ "$CERT_FILE_FP" == "$EXPECTED_CERT" ]] \
  || die "expected fingerprint does not match $CERT_FILE"
CERT_TEXT="$(openssl x509 -in "$CERT_FILE" -noout -text 2>/dev/null)" \
  || die "could not parse $CERT_FILE"
printf '%s\n' "$CERT_TEXT" | grep -q 'Public Key Algorithm: rsaEncryption' \
  || die "release certificate is not RSA"
printf '%s\n' "$CERT_TEXT" | grep -q 'Public-Key: (4096 bit)' \
  || die "release certificate key is not 4096 bits"
openssl x509 -in "$CERT_FILE" -noout -checkend 0 >/dev/null \
  || die "release certificate is expired or not yet valid"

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
  if [[ -x "$candidate/aapt" && -x "$candidate/apksigner" && -x "$candidate/zipalign" ]]; then
    BUILD_TOOLS="$candidate"
    break
  fi
done
[[ -n "$BUILD_TOOLS" ]] || die "aapt, apksigner and zipalign not found in the Android SDK."

EXPECTED_PACKAGE="$(sed -n 's/.*applicationId = "\(.*\)"/\1/p' "$GRADLE_FILE" | head -1)"
EXPECTED_CODE="$(sed -n 's/.*versionCode = \([0-9]*\)/\1/p' "$GRADLE_FILE" | head -1)"
EXPECTED_NAME="$(sed -n 's/.*versionName = "\(.*\)"/\1/p' "$GRADLE_FILE" | head -1)"
[[ -n "$EXPECTED_PACKAGE" && -n "$EXPECTED_CODE" && -n "$EXPECTED_NAME" ]] \
  || die "could not read the expected identity from $GRADLE_FILE"

VERIFY_HEADER="$("$BUILD_TOOLS/apksigner" verify --verbose --print-certs "$APK")" \
  || die "APK signature does not verify"

if ! printf '%s\n' "$VERIFY_HEADER" | grep -q '^Verifies$'; then
  die "apksigner did not report a verified signature"
fi
if ! printf '%s\n' "$VERIFY_HEADER" | grep -Eq '^Verified using v[23] scheme .*: true$'; then
  die "the APK is missing APK Signature Scheme v2 or v3"
fi
"$BUILD_TOOLS/zipalign" -c -p 4 "$APK" >/dev/null \
  || die "APK is not zipaligned with 4-byte page alignment"

CERT_SHA256="$(printf '%s\n' "$VERIFY_HEADER" | sed -n 's/^Signer #1 certificate SHA-256 digest: //p' | head -1)"
CERT_DN="$(printf '%s\n' "$VERIFY_HEADER" | sed -n 's/^Signer #1 certificate DN: //p' | head -1)"
[[ -n "$CERT_SHA256" ]] || die "could not read the signer certificate fingerprint"
[[ "$CERT_SHA256" != "88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620" ]] \
  || die "APK is signed with the Android debug certificate"

if [[ -n "$EXPECTED_CERT" ]]; then
  [[ "$CERT_SHA256" == "$EXPECTED_CERT" ]] \
    || die "signer fingerprint mismatch: expected $EXPECTED_CERT, found $CERT_SHA256"
fi

BADGING="$("$BUILD_TOOLS/aapt" dump badging "$APK")"
ACTUAL_PACKAGE="$(printf '%s\n' "$BADGING" | sed -n "s/^package: name='\([^']*\)'.*/\1/p" | head -1)"
ACTUAL_CODE="$(printf '%s\n' "$BADGING" | sed -n "s/^package: .* versionCode='\([^']*\)'.*/\1/p" | head -1)"
ACTUAL_NAME="$(printf '%s\n' "$BADGING" | sed -n "s/^package: .* versionName='\([^']*\)'.*/\1/p" | head -1)"
LABEL="$(printf '%s\n' "$BADGING" | sed -n "s/^application-label:'\([^']*\)'.*/\1/p" | head -1)"
MIN_SDK="$(printf '%s\n' "$BADGING" | sed -n "s/^sdkVersion:'\([^']*\)'.*/\1/p" | head -1)"
TARGET_SDK="$(printf '%s\n' "$BADGING" | sed -n "s/^targetSdkVersion:'\([^']*\)'.*/\1/p" | head -1)"
ACTIVITY="$(printf '%s\n' "$BADGING" | sed -n "s/^launchable-activity: name='\([^']*\)'.*/\1/p" | head -1)"

[[ "$ACTUAL_PACKAGE" == "$EXPECTED_PACKAGE" ]] \
  || die "package mismatch: expected $EXPECTED_PACKAGE, found $ACTUAL_PACKAGE"
[[ "$ACTUAL_CODE" == "$EXPECTED_CODE" ]] \
  || die "versionCode mismatch: expected $EXPECTED_CODE, found $ACTUAL_CODE"
[[ "$ACTUAL_NAME" == "$EXPECTED_NAME" ]] \
  || die "versionName mismatch: expected $EXPECTED_NAME, found $ACTUAL_NAME"
[[ "$LABEL" == "LiveDock" ]] || die "unexpected application label: ${LABEL:-<missing>}"
[[ "$ACTIVITY" == "app.livedock.android.CameraListActivity" ]] \
  || die "unexpected launcher activity: ${ACTIVITY:-<missing>}"
if printf '%s\n' "$BADGING" | grep -q '^application-debuggable'; then
  die "release APK is debuggable"
fi

echo "VERIFIED=yes"
echo "PACKAGE=$ACTUAL_PACKAGE"
echo "VERSION_NAME=$ACTUAL_NAME"
echo "VERSION_CODE=$ACTUAL_CODE"
echo "LABEL=$LABEL"
echo "MIN_SDK=$MIN_SDK"
echo "TARGET_SDK=$TARGET_SDK"
echo "LAUNCHER=$ACTIVITY"
echo "CERT_DN=$CERT_DN"
echo "CERT_SHA256=$CERT_SHA256"
echo "EXPECTED_CERT_SHA256=$EXPECTED_CERT"
echo "EXPECTED_CERT_MATCH=yes"

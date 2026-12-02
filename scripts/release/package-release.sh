#!/usr/bin/env bash
# Assemble the owner-signed release artifact set.
#
# Usage: [OFFLINE=1] scripts/release/package-release.sh <signed-apk> [output-dir]
#
# The APK must be signed by the owner with the official release key. This script
# verifies package, versions, signature and the pinned certificate fingerprint,
# then writes the SBOM, artifact metadata and SHA256SUMS. It never signs and
# never publishes.
#
# Environment:
#   LIVEDOCK_EXPECTED_CERT_SHA256  required expected signer fingerprint
#   LIVEDOCK_EXPECTED_CERT_FILE    optional file with the fingerprint
#                                  (default: docs/release/android-release-cert.sha256)
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GRADLE_FILE="$ROOT/android/app/build.gradle.kts"

die() {
  echo "ERROR: $*" >&2
  exit 1
}

hash_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

[[ $# -ge 1 && $# -le 2 ]] || { echo "Usage: $0 <signed-apk> [output-dir]" >&2; exit 2; }
APK="$1"
[[ -f "$APK" ]] || die "APK not found: $APK"

VERSION="$(sed -n 's/.*versionName = "\(.*\)"/\1/p' "$GRADLE_FILE" | head -1)"
VERSION_CODE="$(sed -n 's/.*versionCode = \([0-9]*\)/\1/p' "$GRADLE_FILE" | head -1)"
[[ -n "$VERSION" && -n "$VERSION_CODE" ]] || die "could not read version from $GRADLE_FILE"

EXPECTED_CERT="${LIVEDOCK_EXPECTED_CERT_SHA256:-}"
EXPECTED_CERT_FILE="${LIVEDOCK_EXPECTED_CERT_FILE:-$ROOT/docs/release/android-release-cert.sha256}"
if [[ -z "$EXPECTED_CERT" && -f "$EXPECTED_CERT_FILE" ]]; then
  EXPECTED_CERT="$(tr -d '[:space:]' < "$EXPECTED_CERT_FILE")"
fi
if [[ -z "$EXPECTED_CERT" ]]; then
  die "expected certificate fingerprint is required; set LIVEDOCK_EXPECTED_CERT_SHA256 or create $EXPECTED_CERT_FILE"
fi
EXPECTED_CERT="$(printf '%s' "$EXPECTED_CERT" | tr '[:upper:]' '[:lower:]')"
[[ "$EXPECTED_CERT" =~ ^[0-9a-f]{64}$ ]] \
  || die "expected certificate fingerprint must be 64 hexadecimal characters"
export LIVEDOCK_EXPECTED_CERT_SHA256="$EXPECTED_CERT"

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

OUT_DIR="${2:-$ROOT/artifacts/release/$VERSION}"
mkdir -p "$OUT_DIR"

echo "Verifying signature and identity..."
VERIFY_OUTPUT="$("$ROOT/scripts/release/verify-release.sh" "$APK")" || die "release verification failed"
printf '%s\n' "$VERIFY_OUTPUT"
CERT_SHA256="$(printf '%s\n' "$VERIFY_OUTPUT" | sed -n 's/^CERT_SHA256=//p' | head -1)"
[[ -n "$CERT_SHA256" ]] || die "could not read the certificate fingerprint"

DEST_APK="$OUT_DIR/$(basename "$APK")"
if [[ "$(cd "$(dirname "$APK")" && pwd -P)/$(basename "$APK")" != "$(cd "$OUT_DIR" && pwd -P)/$(basename "$APK")" ]]; then
  cp "$APK" "$DEST_APK"
fi
[[ -f "$DEST_APK" ]] || die "failed to place the APK in $OUT_DIR"

TMP="$(mktemp -d "${TMPDIR:-/tmp}/livedock-release.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT
DEPENDENCIES_FILE="${LIVEDOCK_DEPENDENCIES_FILE:-$TMP/dependencies.txt}"
if [[ ! -f "$DEPENDENCIES_FILE" ]]; then
  if [[ -z "${ANDROID_HOME:-}" ]]; then
    for candidate in "$HOME/Library/Android/sdk" "/opt/homebrew/share/android-commandlinetools"; do
      if [[ -d "$candidate" ]]; then
        ANDROID_HOME="$candidate"
        break
      fi
    done
  fi
  [[ -n "${ANDROID_HOME:-}" ]] || die "Android SDK not found. Set ANDROID_HOME."
  export JAVA_HOME ANDROID_HOME
  GRADLE_ARGS=(--no-daemon)
  if [[ "${OFFLINE:-0}" == "1" ]]; then
    GRADLE_ARGS+=(--offline)
  fi
  (
    cd "$ROOT/android"
    ./gradlew :app:dependencies --configuration releaseRuntimeClasspath "${GRADLE_ARGS[@]}" > "$DEPENDENCIES_FILE"
  ) || die "failed to resolve the release runtime dependencies"
fi

python3 "$ROOT/scripts/release/generate-metadata.py" \
  "$OUT_DIR" "$DEST_APK" "$VERSION" "$VERSION_CODE" "$DEPENDENCIES_FILE" "$CERT_SHA256"

APK_NAME="$(basename "$DEST_APK")"
METADATA_NAME="${APK_NAME%.apk}.metadata.json"
(
  cd "$OUT_DIR"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$APK_NAME" SBOM.cdx.json "$METADATA_NAME" > SHA256SUMS
  else
    shasum -a 256 "$APK_NAME" SBOM.cdx.json "$METADATA_NAME" > SHA256SUMS
  fi
)

echo "OUTPUT_DIR=$OUT_DIR"
echo "APK=$OUT_DIR/$APK_NAME"
echo "SHA256=$(hash_file "$DEST_APK")"
echo "CERT_SHA256=$CERT_SHA256"
echo "EXPECTED_CERT_SHA256=$EXPECTED_CERT"
echo "SHA256SUMS=$OUT_DIR/SHA256SUMS"

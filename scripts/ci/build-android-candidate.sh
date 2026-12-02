#!/usr/bin/env bash
# Build the debug APK and the unsigned release candidate with SBOM/metadata.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
SOURCE_DATE_EPOCH="$(git show -s --format=%ct HEAD)"
export SOURCE_DATE_EPOCH

OUT=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --out) OUT="$2"; shift 2 ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac
done
[[ -n "$OUT" ]] || { echo "usage: $0 --out DIR" >&2; exit 2; }
if [[ -n "$(git status --porcelain)" && "${LIVEDOCK_ALLOW_DIRTY:-0}" != "1" ]]; then
  echo "ERROR: Android candidate build requires a clean worktree" >&2
  exit 1
fi

if [[ -z "${JAVA_HOME:-}" && -d "/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home" ]]; then
  JAVA_HOME="/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home"
fi
if [[ -z "${ANDROID_HOME:-}" ]]; then
  for candidate in "$HOME/Library/Android/sdk" "/opt/homebrew/share/android-commandlinetools"; do
    [[ -d "$candidate" ]] && { ANDROID_HOME="$candidate"; break; }
  done
fi
[[ -n "${JAVA_HOME:-}" ]] || { echo "ERROR: JDK 17 not found" >&2; exit 1; }
[[ -n "${ANDROID_HOME:-}" ]] || { echo "ERROR: Android SDK not found" >&2; exit 1; }
export JAVA_HOME ANDROID_HOME
export PATH="$JAVA_HOME/bin:$ANDROID_HOME/platform-tools:$PATH"

VERSION="$(sed -n 's/.*versionName = "\(.*\)"/\1/p' android/app/build.gradle.kts | head -1)"
[[ -n "$VERSION" ]] || { echo "ERROR: cannot read Android version" >&2; exit 1; }
mkdir -p "$OUT/android"

GRADLE_ARGS=(--no-daemon)
if [[ "${OFFLINE:-0}" == "1" ]]; then
  GRADLE_ARGS+=(--offline)
fi
(
  cd android
  ./gradlew :app:assembleDebug :app:assembleRelease "${GRADLE_ARGS[@]}"
)
DEBUG_APK="$ROOT/android/app/build/outputs/apk/debug/app-debug.apk"
UNSIGNED_APK="$ROOT/android/app/build/outputs/apk/release/app-release-unsigned.apk"
[[ -f "$DEBUG_APK" && -f "$UNSIGNED_APK" ]] || { echo "ERROR: expected APKs were not generated" >&2; exit 1; }

DEBUG_DEST="$OUT/android/livedock-app-$VERSION-debug.apk"
UNSIGNED_DEST="$OUT/android/livedock-app-$VERSION-release-unsigned.apk"
install -m 0644 "$DEBUG_APK" "$DEBUG_DEST"
install -m 0644 "$UNSIGNED_APK" "$UNSIGNED_DEST"

TMP="$OUT/dependencies.txt"
(
  cd android
  ./gradlew :app:dependencies --configuration releaseRuntimeClasspath "${GRADLE_ARGS[@]}" > "$TMP"
)
python3 scripts/release/generate-metadata.py \
  "$OUT/android" "$UNSIGNED_DEST" "$VERSION" \
  "$(sed -n 's/.*versionCode = \([0-9]*\)/\1/p' android/app/build.gradle.kts | head -1)" \
  "$TMP" UNSIGNED
rm -f "$TMP"

scripts/ci/check-android-identity.sh "$DEBUG_DEST" "$UNSIGNED_DEST"

rm -f "$OUT/android/SHA256SUMS"
(
  cd "$OUT/android"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum ./* > SHA256SUMS
  else
    shasum -a 256 ./* > SHA256SUMS
  fi
)

echo "ANDROID_OUT=$OUT/android"
echo "VERSION=$VERSION"
echo "UNSIGNED_APK=$UNSIGNED_DEST"

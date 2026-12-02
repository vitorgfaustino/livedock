#!/usr/bin/env bash
# Builds the LiveDock APP APK and records size and SHA-256.
#
# Usage: [OFFLINE=1] scripts/build/build-apk.sh [debug|release]
# Debug builds are signed with the Android debug key and use a separate
# applicationId suffix. The release variant is minified and UNSIGNED; official
# signing is a separate owner-operated step. Gradle never falls back to the
# debug key for a release artifact.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
ANDROID_DIR="$ROOT/android"
VARIANT="${1:-debug}"
OUT_DIR="$ROOT/artifacts"

case "$VARIANT" in
  debug|release) ;;
  *)
    echo "Usage: $0 [debug|release]" >&2
    exit 2
    ;;
esac

if [[ -z "${JAVA_HOME:-}" && "$(uname -s)" == "Darwin" ]]; then
  JAVA_HOME="$(/usr/libexec/java_home -v 17 2>/dev/null || true)"
fi
if [[ -z "${JAVA_HOME:-}" && -d "/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home" ]]; then
  JAVA_HOME="/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home"
fi
if [[ -z "${JAVA_HOME:-}" || ! -x "$JAVA_HOME/bin/java" ]]; then
  echo "JDK 17 not found. Set JAVA_HOME to a JDK 17 installation." >&2
  exit 1
fi

if [[ -z "${ANDROID_HOME:-}" ]]; then
  for candidate in "$HOME/Library/Android/sdk" "/opt/homebrew/share/android-commandlinetools"; do
    if [[ -d "$candidate" ]]; then
      ANDROID_HOME="$candidate"
      break
    fi
  done
fi
if [[ -z "${ANDROID_HOME:-}" || ! -d "$ANDROID_HOME" ]]; then
  echo "Android SDK not found. Set ANDROID_HOME." >&2
  exit 1
fi

export JAVA_HOME ANDROID_HOME
export PATH="$JAVA_HOME/bin:$ANDROID_HOME/platform-tools:$PATH"

VERSION="$(sed -n 's/.*versionName = "\(.*\)"/\1/p' "$ANDROID_DIR/app/build.gradle.kts" | head -1)"
VERSION="${VERSION:-0.0.0-unknown}"

case "$VARIANT" in
  debug)
    TASK=":app:assembleDebug"
    SRC="$ANDROID_DIR/app/build/outputs/apk/debug/app-debug.apk"
    DEST="$OUT_DIR/livedock-app-$VERSION-debug.apk"
    ;;
  release)
    TASK=":app:assembleRelease"
    SRC="$ANDROID_DIR/app/build/outputs/apk/release/app-release-unsigned.apk"
    DEST="$OUT_DIR/livedock-app-$VERSION-release-unsigned.apk"
    ;;
esac

GRADLE_ARGS=()
if [[ "${OFFLINE:-0}" == "1" ]]; then
  GRADLE_ARGS+=(--offline)
fi

mkdir -p "$OUT_DIR"
cd "$ANDROID_DIR"

echo "JAVA_HOME=$JAVA_HOME"
echo "ANDROID_HOME=$ANDROID_HOME"
java -version 2>&1 | head -3

if [[ ${#GRADLE_ARGS[@]} -gt 0 ]]; then
  ./gradlew "$TASK" --no-daemon "${GRADLE_ARGS[@]}" --stacktrace
else
  ./gradlew "$TASK" --no-daemon --stacktrace
fi

if [[ ! -f "$SRC" ]]; then
  echo "APK not found at $SRC" >&2
  exit 1
fi

cp "$SRC" "$DEST"
if command -v shasum >/dev/null 2>&1; then
  SHA="$(shasum -a 256 "$DEST" | awk '{print $1}')"
else
  SHA="$(sha256sum "$DEST" | awk '{print $1}')"
fi
SIZE="$(wc -c < "$DEST" | tr -d ' ')"

echo "APK=$DEST"
echo "SHA256=$SHA"
echo "SIZE_BYTES=$SIZE"

BUILD_TOOLS=""
for candidate in "$ANDROID_HOME/build-tools/35.0.0" "$ANDROID_HOME"/build-tools/*; do
  if [[ -x "$candidate/aapt" && -x "$candidate/apksigner" ]]; then
    BUILD_TOOLS="$candidate"
    break
  fi
done

if [[ -n "$BUILD_TOOLS" ]]; then
  "$BUILD_TOOLS/aapt" dump badging "$DEST" | head -12
  if [[ "$VARIANT" == "debug" ]]; then
    "$BUILD_TOOLS/apksigner" verify --print-certs "$DEST"
  else
    if "$BUILD_TOOLS/apksigner" verify "$DEST" >/dev/null 2>&1; then
      echo "ERROR: release artifact is signed; Gradle must emit an unsigned release." >&2
      exit 1
    fi
    echo "SIGNED=no (official signing is a separate owner-operated step)"
  fi
fi

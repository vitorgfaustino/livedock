#!/usr/bin/env bash
# Validate debug/release package identity, labels and release signing boundary.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GRADLE="$ROOT/android/app/build.gradle.kts"
DEBUG_APK="${1:-}"
RELEASE_APK="${2:-}"
[[ -f "$DEBUG_APK" ]] || { echo "usage: $0 <debug.apk> <release-unsigned.apk>" >&2; exit 2; }
[[ -f "$RELEASE_APK" ]] || { echo "usage: $0 <debug.apk> <release-unsigned.apk>" >&2; exit 2; }

if [[ -z "${ANDROID_HOME:-}" ]]; then
  for candidate in "$HOME/Library/Android/sdk" "/opt/homebrew/share/android-commandlinetools"; do
    [[ -d "$candidate" ]] && { ANDROID_HOME="$candidate"; break; }
  done
fi
[[ -n "${ANDROID_HOME:-}" ]] || { echo "ERROR: Android SDK not found" >&2; exit 1; }
BUILD_TOOLS=""
for candidate in "$ANDROID_HOME/build-tools/35.0.0" "$ANDROID_HOME"/build-tools/*; do
  if [[ -x "$candidate/aapt" && -x "$candidate/apksigner" ]]; then
    BUILD_TOOLS="$candidate"
    break
  fi
done
[[ -n "$BUILD_TOOLS" ]] || { echo "ERROR: aapt/apksigner not found" >&2; exit 1; }

VERSION="$(sed -n 's/.*versionName = "\(.*\)"/\1/p' "$GRADLE" | head -1)"
CODE="$(sed -n 's/.*versionCode = \([0-9]*\)/\1/p' "$GRADLE" | head -1)"
[[ -n "$VERSION" && -n "$CODE" ]] || { echo "ERROR: cannot read version" >&2; exit 1; }
# The debug variant may carry a distinct DEV build identity. It must not
# change the official release version/name checked below.
DEBUG_VERSION="$VERSION-debug"
DEBUG_CODE="$CODE"
OVERRIDE_NAME="$(sed -n 's/.*output.versionName.set("\([^"]*\)").*/\1/p' "$GRADLE" | head -1)"
OVERRIDE_CODE="$(sed -n 's/.*output.versionCode.set(\([0-9]*\)).*/\1/p' "$GRADLE" | head -1)"
[[ -n "$OVERRIDE_NAME" ]] && DEBUG_VERSION="$OVERRIDE_NAME"
[[ -n "$OVERRIDE_CODE" ]] && DEBUG_CODE="$OVERRIDE_CODE"

debug_badging="$("$BUILD_TOOLS/aapt" dump badging "$DEBUG_APK")"
release_badging="$("$BUILD_TOOLS/aapt" dump badging "$RELEASE_APK")"

debug_package="$(printf '%s\n' "$debug_badging" | sed -n "s/^package: name='\([^']*\)'.*/\1/p" | head -1)"
debug_code="$(printf '%s\n' "$debug_badging" | sed -n "s/^package: .* versionCode='\([^']*\)'.*/\1/p" | head -1)"
debug_name="$(printf '%s\n' "$debug_badging" | sed -n "s/^package: .* versionName='\([^']*\)'.*/\1/p" | head -1)"
debug_label="$(printf '%s\n' "$debug_badging" | sed -n "s/^application-label:'\([^']*\)'.*/\1/p" | head -1)"
release_package="$(printf '%s\n' "$release_badging" | sed -n "s/^package: name='\([^']*\)'.*/\1/p" | head -1)"
release_code="$(printf '%s\n' "$release_badging" | sed -n "s/^package: .* versionCode='\([^']*\)'.*/\1/p" | head -1)"
release_name="$(printf '%s\n' "$release_badging" | sed -n "s/^package: .* versionName='\([^']*\)'.*/\1/p" | head -1)"
release_label="$(printf '%s\n' "$release_badging" | sed -n "s/^application-label:'\([^']*\)'.*/\1/p" | head -1)"

[[ "$debug_package" == "app.livedock.android.debug" ]] || { echo "ERROR: debug package: $debug_package" >&2; exit 1; }
[[ "$debug_code" == "$DEBUG_CODE" && "$debug_name" == "$DEBUG_VERSION" ]] || { echo "ERROR: debug version identity" >&2; exit 1; }
[[ "$debug_label" == "LiveDock DEV" ]] || { echo "ERROR: debug label: $debug_label" >&2; exit 1; }
printf '%s\n' "$debug_badging" | grep -q '^application-debuggable' \
  || { echo "ERROR: debug APK is not debuggable" >&2; exit 1; }
[[ "$release_package" == "app.livedock.android" ]] || { echo "ERROR: release package: $release_package" >&2; exit 1; }
[[ "$release_code" == "$CODE" && "$release_name" == "$VERSION" ]] || { echo "ERROR: release version identity" >&2; exit 1; }
[[ "$release_label" == "LiveDock" ]] || { echo "ERROR: release label: $release_label" >&2; exit 1; }
if printf '%s\n' "$release_badging" | grep -q '^application-debuggable'; then
  echo "ERROR: release APK is debuggable" >&2
  exit 1
fi
if "$BUILD_TOOLS/apksigner" verify "$RELEASE_APK" >/dev/null 2>&1; then
  echo "ERROR: release APK is signed; the candidate must be unsigned" >&2
  exit 1
fi

echo "ANDROID_IDENTITY=ok"
echo "DEBUG_PACKAGE=$debug_package DEBUG_LABEL=$debug_label"
echo "RELEASE_PACKAGE=$release_package RELEASE_LABEL=$release_label"
echo "VERSION=$VERSION VERSION_CODE=$CODE"
echo "RELEASE_SIGNED=no"

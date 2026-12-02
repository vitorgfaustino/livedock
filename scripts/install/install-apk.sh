#!/usr/bin/env bash
# Installs a LiveDock APP APK on a connected device through ADB.
#
# Usage: scripts/install/install-apk.sh <path-to-apk>
# Installation is a manual, authorized operation. This script never picks an APK
# on its own and never changes device settings.
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "Usage: $0 <path-to-apk>" >&2
  exit 2
fi

APK="$1"
if [[ ! -f "$APK" ]]; then
  echo "APK not found: $APK" >&2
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

PACKAGE=""
ACTIVITY=""
for candidate in "${ANDROID_HOME:+$ANDROID_HOME/build-tools/35.0.0}" "${ANDROID_HOME:+$ANDROID_HOME}"/build-tools/*; do
  if [[ -x "$candidate/aapt" ]]; then
    BADGING="$("$candidate/aapt" dump badging "$APK")"
    PACKAGE="$(sed -n "s/^package: name='\([^']*\)'.*/\1/p" <<< "$BADGING")"
    ACTIVITY="$(sed -n "s/^launchable-activity: name='\([^']*\)'.*/\1/p" <<< "$BADGING")"
    break
  fi
done

if [[ -z "$PACKAGE" ]]; then
  echo "Could not read the package name. Set ANDROID_HOME with build-tools installed." >&2
  exit 1
fi

adb get-state >/dev/null
echo "Installing $APK ($PACKAGE)"
adb install -r "$APK"
if [[ -n "$ACTIVITY" ]]; then
  adb shell am start -W -n "$PACKAGE/$ACTIVITY"
fi
adb shell pidof "$PACKAGE" || true

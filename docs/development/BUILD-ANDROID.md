# Android build guide

The Android application lives in `android/` and builds independently from the
rest of the monorepo. The Gradle root is `android/`; the application module is
`android/app/`.

## Requirements

- JDK 17.
- Android SDK Platform 35.
- Android SDK Build-Tools 35.0.0.
- targetSdk permanece 34; compileSdk 35 é exigido pelo Media3 1.8.0.
- Gradle Wrapper 8.7 (included in the repository).

The reference build environment used for Phase 00:

| Item | Value |
|---|---|
| OS | macOS 26.6.2, arm64 |
| JDK | OpenJDK 17.0.21.1 (Homebrew) |
| Android SDK | command-line tools with Platform 34 and Build-Tools 34.0.0 (historical) |
| Gradle | 8.7 (wrapper) |
| Android Gradle Plugin | 8.5.2 |
| Kotlin | 1.9.24 |

The Phase 06A build uses Platform 35 and Build-Tools 35.0.0; targetSdk remains
34. Alpha.3A uses versionName `0.1.0-alpha.3` and versionCode 3.

`android/local.properties` is local machine configuration and is ignored by Git.
The build reads `ANDROID_HOME` when `local.properties` is absent.

## Environment

```bash
export JAVA_HOME=/path/to/jdk-17
export ANDROID_HOME=/path/to/android-sdk
export PATH="$JAVA_HOME/bin:$ANDROID_HOME/platform-tools:$PATH"
```

On the reference machine, JDK 17 is available at
`/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home` and the SDK at
`/opt/homebrew/share/android-commandlinetools`. These paths are examples, not
requirements.

## Build

From the repository root:

```bash
scripts/build/build-apk.sh debug
scripts/build/build-apk.sh release
```

With a previously populated, trusted Gradle cache, add `OFFLINE=1` to run the
wrapper with `--offline`:

```bash
OFFLINE=1 scripts/build/build-apk.sh release
```

`OFFLINE=1` is development tooling only. It changes no application code,
dependency, identity or build output semantics.

Or directly:

```bash
cd android
./gradlew :app:assembleDebug
./gradlew :app:assembleRelease
```

Outputs:

- `android/app/build/outputs/apk/debug/app-debug.apk`
- `android/app/build/outputs/apk/release/app-release-unsigned.apk`
- copies in `artifacts/` created by the script, ignored by Git

The debug variant uses `app.livedock.android.debug`, versionName
`0.1.0-alpha.3-debug`, label `LiveDock Dev`, and the Android debug key. The
release variant is minified with R8 and **unsigned**; it is not a production
artifact until the owner signs it with the official release key. Gradle never
falls back to the debug key for a release build.

## CI and candidate builds

The CI runs:

```bash
cd android
./gradlew --no-daemon :app:testDebugUnitTest :app:lintDebug :app:assembleDebug :app:assembleRelease
```

The manual candidate workflow uses:

```bash
scripts/ci/build-android-candidate.sh --out /path/to/candidate
```

It copies the debug and unsigned release APKs, generates the CycloneDX SBOM and
metadata, validates labels/version/signing boundary and writes `SHA256SUMS`. It
never signs the release APK.

## Checks

```bash
cd android
./gradlew :app:lintDebug
./gradlew :app:testDebugUnitTest
```

Phase 01A added JUnit tests that run on the JVM without a device. See
[Android testing](../android/TESTING.md) for coverage and report locations.

Inspect the built APK:

```bash
$ANDROID_HOME/build-tools/35.0.0/aapt dump badging artifacts/livedock-app-*-debug.apk
$ANDROID_HOME/build-tools/35.0.0/apksigner verify --print-certs artifacts/livedock-app-*-debug.apk
$ANDROID_HOME/build-tools/35.0.0/aapt dump badging artifacts/livedock-app-*-release-unsigned.apk
```

Expected official identity:

- package: `app.livedock.android`
- label: `LiveDock`
- versionName: `0.1.0-alpha.3`
- versionCode: `3`
- minSdkVersion: `31`
- targetSdkVersion: `34`

The debug artifact shows `app.livedock.android.debug`, label `LiveDock Dev` and
`0.1.0-alpha.3-debug`. The release artifact is unsigned and must not show a
signer. `scripts/release/verify-release.sh` checks the official signed identity,
including signature scheme v2/v3 and the absence of the debug certificate.

## Installation

Installation is a separate, authorized operation:

```bash
scripts/install/install-apk.sh artifacts/livedock-app-0.1.0-alpha.3-debug.apk
```

The debug package is `app.livedock.android.debug`; it does not replace an
official installation of `app.livedock.android`. Do not install on the reference
tablet during a foundation phase. Do not assume that a successful build proves
functional homologation.

## Dependency policy

Versions are pinned in `android/app/build.gradle.kts`. Do not upgrade
dependencies only to silence warnings. A Media3 upgrade, for example, changes
RTSP and codec behavior and requires a full regression with 1, 2 and 4 streams,
720p, 1440p and a soak test.

Current dependencies:

- `androidx.core:core-ktx:1.13.1`
- `androidx.appcompat:appcompat:1.7.0`
- `androidx.media3:media3-exoplayer:1.8.0`
- `androidx.media3:media3-exoplayer-rtsp:1.8.0`

A Fase 06A subiu o compileSdk para 35 por exigência do Media3 1.8.0 e manteve
targetSdk 34, versionCode, versionName e assinatura.

## Signing

No keystore is stored in the repository. The official release key is maintained
offline and must not be created automatically. The release build is intentionally
unsigned; official signing is a manual, owner-operated step outside Gradle:

1. build the unsigned release with `scripts/build/build-apk.sh release`;
2. sign with `scripts/release/sign-release.sh`, which runs `zipalign` and
   `apksigner` and prompts for passwords interactively;
3. verify and package with `scripts/release/package-release.sh`, which produces
   the SBOM, metadata and `SHA256SUMS`.

The signing key parameters, key generation, certificate export, backup and
recovery procedures are in [RELEASE-SIGNING.md](RELEASE-SIGNING.md). The
distribution policy and installation methods are in
[ANDROID-DISTRIBUTION.md](ANDROID-DISTRIBUTION.md).

The absence of the official key, the pinned certificate or a valid signature
blocks an official release. There is no debug fallback and no script that labels
a debug-signed APK as an official release.

## Launcher icons

The adaptive icon uses a 108 dp canvas and keeps the essential isotipo at
52-53 dp. The content is inside the 66 x 66 dp safe area and inside the 72 dp
circular launcher mask; the farthest point is at most about 35.4 dp from the
center. Legacy square icons use 70% and legacy round icons use 60% inside a
graphite circle. Android 13+ gets a per-density monochrome layer.

Regenerate and validate only the Android resources:

```bash
python3 scripts/branding/generate-assets.py --android-icons-only
python3 scripts/audit/check-android-icons.py
python3 scripts/audit/check-android-icons.py --write-previews
```

The Web branding assets are not modified by the Android-only command. The
previews are written to `docs/audits/assets/phase-07f-icon-mask-*.png`.

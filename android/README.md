# LiveDock APP: Android application

Native Android application for live RTSP viewing. This is the migrated
HomePanel Lite prototype, now part of the LiveDock monorepo. It is experimental
and not fully homologated.

## Identity

| Item | Value |
|---|---|
| Visible name | LiveDock |
| applicationId | `app.livedock.android` |
| namespace | `app.livedock.android` |
| versionName | `0.1.0-alpha.2` |
| versionCode | `2` |
| minSdk | 31 |
| targetSdk / compileSdk | 34 / 35 |
| Kotlin | 1.9.24 |
| AndroidX Media3 | 1.8.0 |
| Gradle Wrapper | 8.7 |

Phase 07E adopted the definitive LiveDock identity. The new package is an
independent installation: it does not update `net.homepanellite.app` in place
and cannot read that package's database, preferences or Android Keystore keys.
Standalone cameras and managed registration must be configured again. The
database `livedock_standalone.db`, preferences, Keystore aliases and AAD strings
use the LiveDock identity. See
[the migration record](../docs/development/LIVEDOCK-MIGRATION.md).

The debug build uses `app.livedock.android.debug`, the visible label `LiveDock Dev` and the Android debug key. The release build is unsigned and uses the `LiveDock` label. The
release build is unsigned until the owner signs it with the official key. See
[release signing](../docs/development/RELEASE-SIGNING.md).

## Build

Requirements: JDK 17 and Android SDK Platform 35 with Build-Tools 35.0.0.
The targetSdk remains 34; compileSdk 35 is required by Media3 1.8.0.

```bash
export JAVA_HOME=/path/to/jdk-17
export ANDROID_HOME=/path/to/android-sdk
cd android
./gradlew :app:assembleDebug
```

From the repository root:

```bash
scripts/build/build-apk.sh debug
scripts/build/build-apk.sh release
```

The release variant is minified with R8 and left unsigned by Gradle. Official
signing is an owner-operated step with the release key; see
[`docs/development/RELEASE-SIGNING.md`](../docs/development/RELEASE-SIGNING.md).
The debug variant is signed with the Android debug key and is not a
distribution artifact. See
[`docs/development/BUILD-ANDROID.md`](../docs/development/BUILD-ANDROID.md).

## Features inherited from the prototype

- RTSP URL input, connect/stop, RTP over TCP, fullscreen landscape.
- Media3 ExoPlayer with RTSP and one SurfaceView per stream.
- Audio disabled per player.
- Progress watchdog: 2 s check interval, 10 s without frames, 15 s buffering,
  30 s initial connection timeout.
- Reconnection backoff of 2, 4, 8, 16 and 30 seconds, reset only after 30 s of
  stable playback.
- RTSP credentials encrypted with AES-GCM; key stored in the Android Keystore.
- Experimental `MultiActivity` with 1, 2, 3, 4 or 6 slots, independent players
  and watchdogs, staggered start and tap-to-maximize.
- Decoder, resolution, effective FPS, dropped frames and connection time.
- Sanitized logs; no userinfo or query in the persisted URL.

## Known limitations

- H.265 playback failed with `ERROR_CODE_IO_UNSPECIFIED` on the reference
  device; earlier attempts produced a vendor media HAL SIGSEGV.
- Four and six camera scenarios are not homologated.
- The 30 minute soak requires an untouched repetition.
- Real RTSP authentication and RTSPS were not validated end to end.
- The URL field can keep focus and the keyboard can cover part of the grid.
- RTSP is currently cleartext on the local network.

Do not treat a successful build as functional homologation.

## Security notes

Effective permissions are `INTERNET` and `ACCESS_NETWORK_STATE` (the latter
required by Media3 and a normal permission). The app does not request camera,
microphone, location, contacts or external storage. It has no GMS, Firebase,
analytics or telemetry dependency.

The app enables cleartext traffic because RTSP is currently used without TLS.
This is a known limitation, not an endorsement for exposing the app to untrusted
networks.

## Module layout

```text
android/
├── app/                    Android application module
│   ├── build.gradle.kts
│   ├── proguard-rules.pro
│   └── src/main/
│       ├── AndroidManifest.xml
│       ├── java/app/livedock/android/
│       └── res/
├── gradle/wrapper/
├── build.gradle.kts
├── settings.gradle.kts
├── gradle.properties
├── gradlew
└── gradlew.bat
```

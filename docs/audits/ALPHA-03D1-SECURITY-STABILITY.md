# Alpha.3D.1: security, stability and regressions

## Baseline and scope

Alpha.3C closed in `develop` at `8f217415c27466da844cb44aee6d0fc2b90750c5`
(PR #7). The handoff records post-merge CI run 134 as 6/6 successful; this
activity did not start or rerun remote CI. `git fetch --prune` confirmed that
local and remote-tracking `develop` both pointed to the expected merge. The
initial checkout was clean. Work is on `agents/alpha-03d1-security-stability`;
all prior local branches are preserved.

Server and Web changes: `4d82452`, with the final audio/state correction in
`5436c50`. Android changes: `83b7161`.
No push, PR, merge, tag, release or remote CI run was performed for Alpha.3D.1.

The starting DEV Server was `0.1.0-alpha.3.8-alpha3c`, SQLite schema 7. The
final review corrections in PR #7 were newer than that Server build. Android
release identity is still `app.livedock.android`, `LiveDock`,
`0.1.0-alpha.3`, VersionCode 3. The isolated debug identity is still
`app.livedock.android.debug`, `LiveDock Dev`, `0.1.0-alpha.3-debug`, VersionCode 3.
No official signing material was used. README and its commercial backlog were
left untouched.

## Findings and backlog

Severity reflects demonstrated impact, not the maximum theoretical consequence.
Priorities: P1 before production; P2 validate or decide before production; P3
tracking until the named stage.

| Item | Evidence / severity | Preconditions and impact | Operational impact | Complexity / priority | Disposition |
|---|---|---|---|---|---|
| Multipart staging before CSRF, confirmation and validation slot | Confirmed, medium | An administrator session could reach temporary storage without a valid CSRF token on the HTML route. Anonymous and viewer authorization still preceded the handler. | Concurrent temporaries consumed disk outside the validation budget. | Medium / P1 | Gate writes and reserve capacity before streaming; keep API CSRF in the header. |
| ZIP directory and binary manifest allocation | Confirmed source behavior, medium | An authorized upload reached ZIP entry allocation before counting actual records; the manifest dependency allocated from declared fields and built expanded XML. Out-of-memory behavior was not induced or tested. | A shared Server could lose memory headroom during validated uploads. | Medium / P1 | Bound the input before the existing parsers, no custom signature verifier. |
| Admin deletion with APK or audit history | Confirmed, medium | A foreign key blocked uploader deletion, but devices were revoked first. Publication-only actors remained in the audit snapshot without explicit deletion policy. | A failed deletion could interrupt valid devices. | Low / P1 | Block deletion transactionally for uploaders and audit actors; direct admins to disable instead. |
| Camera-specific revocation killed Web sessions; monitor-wide 403 kept polling | Confirmed, medium | Permission edits invalidated a legitimate login. A 403 on the monitor poll used the transient failure path. | Unrelated playback could stop, while denied tabs kept issuing requests. | Medium / P1 | Preserve the session on camera-only edits; revoke both paths for that camera. Stop monitor polling on 403 without global logout. |
| Audio reprobe, stale callbacks and listeners | Confirmed, low | Repeated `playing` restarted the probe and erased known WebRTC audio. A read of stats could finish after a transport switch. Recreating a player on the same tile retained old listeners. | Audio controls could remain in checking or show stale state; repeated lifecycle use retained handlers. | Medium / P2 | Probe once per transport, guard old callbacks and detach per-player listeners. |
| Android cached recommendation, staging visibility and readiness | Confirmed source behavior, medium | Cached availability/backoff had no Managed identity binding. Partial and ready APKs shared a provider root; predictable names and eager cleanup coupled simultaneous activities. Retryable HTTP errors during installation could delete a verified APK. No external URI grant for a partial was observed. | Stale UI across server/user changes, wasted downloads and interruption of pending install. | Medium / P1 | Scope operations and cache; separate staging from `FileProvider`; serialize downloads and use unique ready paths; fail closed while preserving verified files on temporary errors. |
| SHA-256 on downloads, including HEAD and Range | Confirmed cost, no integrity bypass | A currently authorized device issues a download request. Every request reads the full file before responding. | I/O and CPU on the control plane can rise during concurrent resumes. | Medium / P2 | Measure, preserve full verification; investigate only in Alpha.3D.2. |
| Orphaned stored APKs, conservative quota near capacity, invalid configured package | Confirmed limitations, low | Metadata and the filesystem are separate; crashes and some metadata failures can leave private orphans. Content-Length includes multipart overhead; unknown lengths reserve the configured file limit. Invalid package configuration fails at validation. | Manual reconciliation or conservative upload refusal. | Medium / P2 | Count orphans in quota. No automatic deletion or configuration rewrite. |
| Proxy buffering, external filesystem writers and Android install lifetime | Needs validation | Backend cannot limit bytes already buffered by an upstream proxy or reserve space against unrelated filesystem writers. Installer behavior after long process interruptions remains device-dependent. | Scope boundaries, not demonstrated bypasses. | Medium / P2 | Do not change proxy, TLS or operating system policy in this phase. |
| Alpha.3A/3B/3C physical matrix | Needs validation | Managed revocation and installer retry on real hardware, touch/virtual keyboard, foreground playback, and actual MediaMTX reconciliation latency. | Automated tests are not physical evidence. | Medium / P2 | Use disposable identities and normally trusted HTTPS. |
| Device capacity, layout/RSS/thermal growth; real H.265; cooldowns and soaks | Planned | Separate performance and compatibility work. | Not measured by this phase. | High / P3 | Alpha.3D.2, .3 and .4 respectively. |

## Controls and automation

- Uploads keep the 128 MiB per-file limit, 2 GiB aggregate default and two
  default validation slots. Slots cover streaming and parsing, including
  validation during publication. Actor authorization, HTML prelude or API
  CSRF header, and the origin acknowledgment precede temporary file creation.
  The HTML multipart prelude is capped at 64 KiB; the body cap allows 1 MiB
  framing overhead. Actual written bytes cannot exceed the reservation. The
  checked disk margin is 64 MiB. Reservations, completed APKs and abandoned
  partials share the budget; `0700` directories and `0600` files are preserved.
- ZIP preflight caps the central directory at 16 MiB and 65,534 records.
  It confirms the scan matches the declared directory/count and restricts the
  layout to single-disk, non-ZIP64 APKs. The existing 2 MiB manifest decompression
  cap remains; preflight bounds 8,192 string-pool items, 16,384 chunks, 256
  namespace chunks, 256 attributes per element and an 8 MiB estimated expanded
  XML budget. Existing uncompressed limits and ratio checks remain. A passing
  APK is not certified safe, validly signed or official.
- Download hashes match the bytes previously uploaded, not the signer. Same-size
  corruption fails closed even on `HEAD` and small Range requests. The Android
  client and platform installer retain their existing identity checks.
- Protected account deletion leaves VersionCode, publications, archival history,
  audit actor name and ID intact. There is no SQLite migration. Device access is
  revoked on an intentional account disable, not on a refused deletion.
- Web: 401 still goes to login; monitor 403 is terminal for that page without
  logout. Two transient failures suspend playback; polling continues and a
  valid success resumes eligibility. A media denial does not trigger MAIN/SUB
  or WebRTC/HLS fallback. WHEP cleanup and server-side MediaMTX kick remain
  best effort under connectivity failures.
- Android: only `files/updates/ready/` is shared. The receiver gets read
  permission only. A supplied download path must match the update ID exactly.
  Untrusted IDs do not determine local filenames. A cancelled
  or failed write removes its temporary file; cold startup can clean remaining
  partials when no writer is active. Ready APKs are not overwritten and the
  existing seven-day cleanup horizon remains. Process death does not restore the
  install UI or resume a partial. Optional update failures remain separate from
  normal Managed synchronization and do not clear Managed state.

### Local and integrated checks

The Linux Go suite uses isolated loopback, synthetic accounts and SQLite in a
bounded container. New regressions exercise unauthenticated/viewer/CSRF/origin
rejections before the file body, two in-flight uploads versus a third, a
1,025-byte unknown-length upload with a 1,024-byte limit, aggregate reservations
using a 3,000-byte quota, impossible free space without filling a disk, malformed
small ZIP and manifest bounds, same-size corruption and Range/HEAD, and refused
account deletion with both an uploader row and audit-only attribution.
Tests for device revocation/expiry, stream kick, SQL migrations and Web
handlers use disposable state and a simulated MediaMTX control plane.

`go test ./...`, `go test -race ./...`, `go vet ./...` and the `gofmt` check
passed with Go 1.26.11 at the final HEAD. `check-context`, `check-scripts`
(including ShellCheck 0.10.0 and actionlint 1.7.7), `check-workflows`,
`check-tool-versions`, `check-release-policy`, `check-android-identity`,
`check-compose`, `check-js` and Gitleaks on the working tree also passed again
at the final HEAD. `GOTOOLCHAIN=go1.26.11 scripts/ci/check-dependencies.sh`
verified modules and Android pins; govulncheck v1.1.4 found no known reachable
vulnerabilities in the downloaded Go advisory snapshot, not proof of absence.
Its history scan exited 1 for the same three historical documentation
placeholders recorded in the Alpha.3C report; no global exception or history
rewrite was added.

The JavaScript harness exercises monitor 401/403, retry gating, camera-scoped
denial, WHEP release, PiP exit, repeated playing/rebuffer, late stats, listener
cleanup, Escape, backdrop click and volume resize. Existing selector and
pagination tests cover bulk selection and the six-active-player cap. A DOM
harness does not confirm physical gestures, visual viewport coverage or live
decoder behavior.

Android JVM: 147 tests without failures. Debug lint returned 0 errors and 84
warnings with SDK 35 and local JDK 17.0.21.1 (a different patch from the CI
pin). The most relevant existing flags are
`OldTargetApi` (policy decision, no target/min SDK changes), `DiscouragedApi`
on fixed orientation (future device compatibility), and `ApplySharedPref` in
the existing Managed store (review call sites and durability before changing
encrypted session or selection semantics). Remaining warnings are mostly
resources, presentation and localization; there was no blanket suppression.
Debug, unsigned release and androidTest assembled. An unsigned release built
with Gradle passed the Server ZIP/manifest preflight as well as the Android
identity gate. The first combined build lost the Gradle daemon in R8; the
release passed with a separate bounded 3 GiB Gradle invocation and no pin or
check changes.

### SHA-256 initial reference

Go 1.26.11, Linux ARM64, three CPUs, synthetic file on hot tmpfs, 200 ms
benchmark target per case. `GET` serves bytes to an in-process discard writer;
the benchmark excludes network, authentication/database lookup, cold disk
and playback. Concurrent values are wall time per group of requests.

| APK | HEAD | GET | Range 64 KiB | 2 GETs | 4 Range 64 KiB |
|---|---:|---:|---:|---:|---:|
| 8 MiB | 4.17 ms | 4.62 ms | 4.14 ms | 5.31 ms | 8.79 ms |
| 32 MiB | 18.53 ms | 21.79 ms | 18.66 ms | 24.49 ms | 33.82 ms |
| 128 MiB | 70.11 ms | 94.26 ms | 71.78 ms | 113.86 ms | 106.79 ms |

An authorized Range for 64 KiB on a 128 MiB artifact still reads 128 MiB plus
the served range. No inode/mtime cache or Range bypass was added. The Go harness
does not provide DEV CPU/RSS, disk contention or playback measurements, nor
Android PSS/RSS/temperature. Carry those separately into Alpha.3D.2.

## Signature compatibility and maintainer debug app

The pre-existing package on the physical tablet was `app.livedock.android.debug`,
`0.1.0-alpha.3-debug`, VersionCode 3. Its installed signer certificate SHA-256
was `88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620`.
The Android debug keystore in the maintainer environment produces exactly that
certificate. The APK built in the isolated sandbox used a different debug
keystore (`59f3fdae…`) and was not signature-compatible.

The debug APK was rebuilt offline with the original signing configuration, no
package, label or VersionCode change. Compatible APK:
`artifacts/alpha-03d1/livedock-app-0.1.0-alpha.3-debug.apk`, 14,147,049 bytes,
SHA-256 `a3b963b4b0d4542b435528b926d78a3b7ce9d454c70347ef866b21eb127be842`,
signer `88fe1128…`. With explicit maintainer authorization it was installed
using `adb install -r`; `pm clear`, uninstall and signature bypass were not
used. The app data directory, package, VersionCode and install identity were
preserved, and `ManagedCameraListActivity` resumed without a crash.

The earlier disposable package `app.livedock.android.alpha03d1fixture` and its
test package were removed. `app.livedock.android.debug` was not modified by
that cleanup. Screen capture is blocked or unavailable on the device
(`screencap` produced zero bytes), so no screenshot evidence is claimed.

## Disposable v1 to v2 update rehearsal

Executed on the physical tablet with package `app.livedock.alpha03d1test`, a
disposable RSA-3072 key and release builds signed only by that key. v1
`0.1.0-a3d1test.1` (VersionCode 1, SHA-256 `9cabb985…`) and v2
`0.1.0-a3d1test.2` (VersionCode 2, SHA-256 `fade869e…`) were non-debuggable,
with the same signer `fd9133cc…`. The isolated Server used SQLite, a disposable
master key and a HTTPS reverse proxy. The APK trusted only a disposable CA with
retroactive validity (`Nov 27` to `Dec 27`) embedded in the fixture; there was
no trust-all or TLS bypass. The first TLS attempt failed because the tablet
clock was about ten minutes behind the CA `notBefore`; the CA was regenerated
with valid retroactive dates, not bypassed. A hostname mismatch with the first
certificate was resolved by using the IP SAN and `https://127.0.0.1:9443`.

Flow actually executed:

1. v1 installed by ADB as the initial fixture.
2. Managed login with a disposable viewer account succeeded over HTTPS, and
   one disposable camera was authorized and synchronized.
3. The camera was selected (`1/1 na grade`) as representative persisted state.
4. v2 was uploaded and published by the disposable administrator.
5. The APP discovered `0.1.0-a3d1test.2`, downloaded it with a Bearer token,
   and the Server logged the authenticated download.
6. The APP reported `Download concluído`; size, SHA-256, package, VersionCode
   and signer identity passed. `Instalar atualização` opened the Android
   unknown-source permission screen and then the platform installer.
7. The maintainer authorized the disposable source and confirmed the install
   manually. ADB was not used for v1→v2.
8. v2 (`versionCode=2`, `0.1.0-a3d1test.2`) started with the Managed session,
   catalog and `1/1` selection preserved; no login was requested.
9. A subsequent update check refreshed the inventory to
   `0.1.0-a3d1test.2 (2)`, `up_to_date`.

ADB was used only for initial v1 installation, instrumentation fixtures and
cleanup. The disposable package and its test package were removed afterwards.
The maintainer debug app remained installed.

### Negative scenarios

- **Revocation:** the disposable device was revoked through the admin API
  (`204`). The next update check failed closed with the session-unavailable
  message and the list screen returned to login showing “Este dispositivo foi
  revogado”. This confirms revocation and 401 handling on the physical device.
- **Server-side token expiry:** setting only `api_expires_at` in the Server DB
  did not trigger refresh because the local session still held an unexpired
  access deadline; the app used the old token and received `401`. This was a
  flaw in the test setup, not a confirmed product defect. A true expiry test
  needs a short `LIVEDOCK_DEVICE_ACCESS_TTL` (minimum 5 min) and waiting for
  the local deadline; it was not completed in this session. Automated Android
  tests cover the refresh path.
- **Withdrawal, cancellation, account/server switch and file isolation:**
  covered by automated tests and earlier component checks, not re-executed as
  separate physical sessions in this round. No maintainer identity was used.


## FileProvider

Validated on physical hardware with the isolated package and real
`FileProvider`: only a verified APK under `files/updates/ready/` produced a
content URI. Staging `.part` files, an old update pathname, unrelated files,
cache, database and preferences were rejected with
`IllegalArgumentException`. The receiver grant is read-only. The ready file is
not overwritten while the installer may read it; cancelled or invalid downloads
remove their temporary file. These are component checks, not the v1→v2 flow.

## Web audio regression

The regression was reproduced on the DEV monitor. Both cameras played WebRTC
SUB with an audio receiver track whose `track.muted` was `true`. The Alpha.3D.1
change marked audio as available on `ontrack` alone, so the control showed
“Ativar áudio”. Activating it only unmuted a silent track; it never tried the
MAIN/HLS path that carries audio.

Correction: `ontrack` no longer treats track presence as delivered audio. The
track starts as unavailable unless it is already unmuted, and an `unmute`
listener promotes it to available when packets actually flow. The existing
single probe per transport, packet-based confirmation, HLS detection and HLS
fallback remain. No transcoding, autoplay or camera configuration was added.

Validated in an authenticated browser on DEV:

- initial SUB WebRTC exposes no delivered audio and offers “Áudio via HLS”;
- activation switches to MAIN/HLS, reports one audio track, unmutes the element
  and applies the stored volume (`0.7`);
- the maintainer confirmed the audio was audible;
- changing volume to `0.25` and back took effect on the element;
- muting returned to the preferred SUB/WebRTC role and muted the element;
- activating audio on the second camera disabled audio on the first
  (exclusive audio);
- statistics on showed `1280×720 · 6 fps` and `704×480 · 6 fps` for the two SUB
  streams, then statistics were turned off.

The 6 FPS SUB / 15 FPS MAIN smoothness investigation remains Alpha.3D.2; no
camera, NVR, Frigate, buffer or playback-policy setting was changed.

## Device update states and counters

`/devices` now derives the state from current telemetry plus the published
reference instead of trusting a stored status. Labels:

- `atualizado` (green): installed VersionCode equals the published code;
- `desatualizado` (yellow): lower code and compatible SDK;
- `sem versão publicada` (neutral): telemetry exists but nothing is published;
- `versão de desenvolvimento` (informative): VersionName has the `-debug`
  suffix, the only current debug evidence;
- `sem informação` (neutral): no reported VersionCode;
- `incompatível` (red): lower code and Android SDK below `minSdk`;
- `versão superior` (informative): installed code is above the published code;
- `revogado` (neutral).

VersionName is never compared lexicographically. The active badge still means
authorization, not online presence. No serial, MAC, IMEI or other hardware
identifier was added. `/updates` renames the counter to “Sem informação”,
separates “Sem versão publicada”, “Desenvolvimento” and “Versão superior” when
present, and explains that a missing publication is not missing telemetry.
Visual tokens, layout and responsiveness were preserved.

DEV currently has no published APK: `android_updates = 0`, `published = 0`,
`updates/` contains only the private `.upload` directory, and the six audit
events are preserved. No disposable APK was imported into the main DEV.

## Domain change

The authorized DEV address is now `https://livedock-dev.example/`; the
old `camdeck-dev` name is historical. Read-only checks of the new endpoint
showed HTTPS with HSTS, CSP restricted to `'self'`, `frame-ancestors 'none'`,
`X-Frame-Options: DENY`, `no-referrer`, restrictive Permissions-Policy and a
host-only `Secure; HttpOnly; SameSite=Lax` CSRF cookie. No DNS, NPM, firewall or
certificate was changed. The APP stores the full server base URL, so the new
hostname is a new Server identity for an existing installation and requires a
new Managed login/device registration; identities are not merged automatically.
No private HomeLab address is recorded in public documentation.

## DEV, physical checks and rollback

The authorized native DEV Server now runs `0.1.0-alpha.3.10-alpha3d1`, built for
Linux AMD64 with Go 1.26.11. This is an intermediate build, not a release.
A consistent checkpoint was created before the update:
`/var/backups/livedock/alpha3d1fix-20261129T133353Z.jkuC9j`, containing the
SQLite backup, private `updates/`, master key, configuration, previous
executable and release pointer, systemd units, MediaMTX configuration and
ownership. No state backup or master key was copied off DEV.

The earlier `0.1.0-alpha.3.9-alpha3d1` deployment is preserved in the history
below. Its first start failed with `203/EXEC` because the release directory
inherited mode `0700`; automatic rollback restored Alpha.3C and verified health.
The retry installed directories with explicit mode `0755` and checked
executability as the service user. The `0.1.0-alpha.3.10-alpha3d1` update kept
schema 7, integrity and foreign keys clean, and preserved users, cameras,
streams, devices, sessions, audit history and configuration. MediaMTX stayed
active. The deployed monitor matched the local script and the browser validated
the audio path. No disposable APK was imported into DEV.

Android instrumentation passed on physical hardware with the isolated package
`app.livedock.android.alpha03d1fixture`, not the maintainer's app. The Managed
suite checked encrypted persistence. The update suite initially exposed an
inconsistent download-path contract; after the fix it passed metadata,
package signer identity, SHA-256 and real `FileProvider` checks. Only a ready
file produced a URI. Staging, old update paths, unrelated files, cache,
database and preferences were rejected. The isolated instrumentation packages used earlier were removed after the
component checks. The maintainer APK was not uninstalled or cleared.

Debug APK: `artifacts/alpha-03d1/livedock-app-0.1.0-alpha.3-debug.apk`,
14,147,049 bytes, SHA-256
`a3b963b4b0d4542b435528b926d78a3b7ce9d454c70347ef866b21eb127be842`,
signed by the original debug certificate `88fe1128…`. This replaced the
sandbox-signed build with SHA-256 `a28ade6e…`.

Authenticated UI/mobile geometry, playback during downloads and live MediaMTX
revocation timing were not measured in this deployment smoke. The complete
Android physical Managed matrix (refresh before check/download/install, transient
network loss and recovery, withdrawal, revocation, account/server switches,
cancellation and installer installation) is still a maintainer gate using
disposable identities and normally trusted HTTPS. ADB installation of an
instrumentation fixture is not evidence of that flow. No maintainer device was
revoked and no maintainer APK was replaced. Known MediaMTX reconciliation
limits remain unchanged.

No migration or official version bump is needed. For a DEV rollback after a
binary-only update, restore the previous release pointer, restart the Server,
and confirm health and SQLite integrity before considering any data restore.
Restore database and updates only as a consistent set if corrupted, after
accounting for writes since the checkpoint. Keep backups and the master key
inside the authorized DEV environment.

Alpha.3D.2 (performance), Alpha.3D.3 (H.265/Main10/relay/software decoding,
Safari/iOS and audio focus/ducking), Alpha.3D.4 (long soaks and 10/20/30-minute
cooldowns), and Alpha.3E/F and 4A/B were not started.

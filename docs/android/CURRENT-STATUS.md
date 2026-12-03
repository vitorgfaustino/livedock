# LiveDock APP: Current technical status

> **Publication note.** This is a technical snapshot with historical phase
> references. Environment names such as `livedock-dev` are examples, not
> installation requirements. Private hostnames, addresses and paths have been
> generalized or removed. See the
> [publication privacy audit](../development/PUBLICATION-PRIVACY-AUDIT.md).

> **Documentation note.** The commercial README uses real Web screenshots.
> Commercial Android screenshots are BETA.2+ backlog: Prompt 38A installed no
> APK, did not bypass Privacy Mode or `FLAG_SECURE`, and changed no Android
> source, identity or VersionCode.

**BETA.2 candidate.** The development branch builds `0.1.0-beta.2` / VersionCode
5 for `app.livedock.android` on Android 12 or later. The native Standalone and
Managed grids share configurable limits and optional page rotation. Wallmount
adds immersive playback, optional local PIN protection and Android screen
pinning. See [grid preferences and recovery](GRID-PREFERENCES.md) for the
owner controls. Physical qualification of this candidate is pending.

**Historical BETA.1 release.** VersionCode history was
verified before the bump: the only previous official artifact in the
`app.livedock.android` identity is `0.1.0-alpha.1` (versionCode 1); the preserved
unsigned candidates used versionCode 2 and 3. The signed BETA.1 APK is published
on GitHub; physical acceptance on a device is recorded as a caveat and validated
with the first production installation. This document preserves the Android
technical history; the frozen scope and the BETA.2+ backlog are in
[ROADMAP.md](../../ROADMAP.md).

**Distribution boundary 39D:** Local pipeline work only. At that review the
Android `versionName` was `0.1.0-alpha.3` and VersionCode 3; the BETA.1
preparation later moved them to `0.1.0-beta.1` / 4. No `main`,
official tag, release, signature or device installation was created. The
distribution exporter and boundary gate are now integrated in `develop`. See
[DISTRIBUTION-ARCHITECTURE.md](../development/DISTRIBUTION-ARCHITECTURE.md).

**Alpha.3E.2:** Native Server lifecycle only. Android source, application
identity, installed APK and VersionCode 3 are unchanged. The final review
installed `.31`/`.32` on AMD64 DEV and revalidated safe, verified, divergent
and reboot-hold restores; the remote Android job remains required for
integration. The local JDK 17 unit tests, lint and debug build passed in the
earlier round and were not repeated during physical closure. The DEV
backup/restore test used a different package and a disposable signing key
with no access from real devices. No APK was installed on a device. See the
[native lifecycle evidence](../audits/ALPHA-03E2-NATIVE-LIFECYCLE.md).

**Alpha.3E.1:** Server, Web and a native watchdog only. The historical DEV
baseline ran `0.1.0-alpha.3.13-alpha3e1`, SQLite schema 9. Automatic containment after a
critical unconfirmed revocation, persistent blocking across host reboot and
manual resume were homologated. No Android source, installed APK, release
identity or VersionCode changed. See the
[operational security report](../audits/ALPHA-03E1-OPERATIONAL-SECURITY.md)
for measured residual exposure and the availability/DoS decision still
required before BETA.1.

**Previous snapshot:** Alpha.3D.2 (PR #9) measured WHEP/HLS/RTSP revocation,
origin sharing, 30-minute two-player Android stability and token renewal.
A ~22 s Control API outage was measured; the focused 10-minute Web run
remains pending. Alpha.3D.1 integrated in `develop` by `c8a9871`. Alpha.3B was merged
into `develop` by `301af616d6b70639c8f85e681ec3bc22cd0dcb2e` (PR #6). The
Alpha.3C closed with merge `8f217415` (PR #7). An earlier Alpha.3C build was
deployed only to the authorized DEV environment
(`0.1.0-alpha.3.8-alpha3c`, SQLite schema 7) and physically exercised with a
disposable non-debuggable v1/v2 package. Official update homologation remains
pending. The definitive Android identity is
`app.livedock.android`. The official signed APK remains `0.1.0-alpha.1`
(versionCode 1), preserved byte-for-byte. The preserved `0.1.0-alpha.2`
candidate (versionCode 2) is unchanged. The current source tree builds
`0.1.0-alpha.3` (versionCode 3) as an **unsigned development candidate**,
with the Alpha.3A playback policy plus a modernized interface,
configurable grid layouts, immersive fullscreen, optional statistics and
persistent grid preferences. Alpha.2 homologation evidence remains historical.
Alpha.3A was physically validated with local synthetic H.264/H.265/audio
fixtures and integrated in `develop` by merge `071d639` (PR #5). Alpha.3B Android
and Web were visually approved and the development Server was deployed
(`0.1.0-alpha.3` plus development revisions `.1`, `.2` and `.3`). The final
review found no critical, high or medium blocker; the branch was merged into
`develop` by `301af61` (PR #6). Alpha.3C adds the private APK distribution and
update flow through the LiveDock Server, with basic structure/metadata/SHA-256
checks, administrator responsibility and confirmation, a draft/publish/withdraw
lifecycle, an administrative panel, device version inventory and an Android
update screen. The Server does not verify the APK signature; the installed-app
identity and the Android installer own that boundary. Alpha.3D.1 binds update
state to the Managed server, account and device and narrows URI sharing to the
verified APK directory. The maintainer's debug app was reinstalled in place with
the original debug signer after explicit authorization. A disposable v1→v2
update completed through the Android installer with session, catalog and
selection preserved; inventory and revocation were confirmed. Authenticated
DEV Web regression remains pending. See the
[Alpha.3D.1 report](../audits/ALPHA-03D1-SECURITY-STABILITY.md) for current
validation; no maintainer-signed update was installed. The
10/20/30-min cooldown progression, real-camera H.265/Main10 and long soaks
remain pending.
**Application:** LiveDock APP `0.1.0-alpha.3` unsigned development candidate;
official `0.1.0-alpha.1` and preserved `0.1.0-alpha.2` unchanged
**Package:** `app.livedock.android`; debug `app.livedock.android.debug`

The project moved to the official repository `your-org/livedock` in Phase
07D. Standalone is preserved; managed mode was merged by PR #12 and HTTPS
validated by Phase 06A (PR #13). Phase 06B added MAIN/SUB, audio controls and the
reduced launcher icon. Phase 07A is integrated in `develop` and fixes
mute/return-to-SUB behavior in the Web and APP. Phase 07B applies the LiveDock
name, icon, splash and neutral palette. Phase 07C aligns the managed APP with
the LiveDock Server API header and gateway path prefix and was homologated in
place on the reference Android tablet. Phase 07E consolidates the Android identity and prepares
the independent release-signing pipeline.

Name note: the product was CamDeck before Phase 07B. Historical build tables
below keep the name, package, version and hashes in effect at the time. Phase
07E changed the package and storage identity; sections before "Phase 07E Android
identity" are historical evidence. Current state and instructions use LiveDock
and `app.livedock.android`.
**Phase 01A:** technically approved and merged into `develop` (`a7b345c`)
**Phase 01B:** approved with caveats and merged into `develop` in PR #2 (`b36c4b6`)
**Phase 01C:** approved with caveats and merged into `develop` in PR #3 (`9f7fa6f`)
**Phase 01D:** approved with caveats; merged into `develop` in PR #4 (`a78e885`)
**Phase 01E:** approved with caveats; merged into `develop` in PR #5 (`60c1f4b`)
**Phase 02A:** approved with caveats; merged into `develop` in PR #6 (`0ba83af`)
**Phase 02B:** approved on 2026-11-25; merged into `develop` in PR #7
**Phase 05 branding complement:** applied and installed in place on 2026-11-25;
version and signing unchanged
**Phase 06 managed mode:** approved with caveats and merged into `develop` by
PR #12 (`5ebde47`) on 2026-11-26. Phase 06A was merged by PR #13 (`9313e02`).
Phase 06B was merged by PR #14 (`f8cb362`). Phase 07A was approved with caveats
and merged into `develop` by PR #15 (`88e6cd0`). Phase 07B was merged by PR #16
(`16712c3`). Phase 07C was merged by PR #17 (`4b7159c`). Phase 07D was merged by
PR #1 (`f4ab95e`). Phase 07E was merged by PR #2 (`9433ce1`); the official
certificate is pinned, the signed APK is preserved and the branch awaits no
further merge. Phase 07F prepared the `0.1.0-alpha.2` unsigned candidate and the
CI/CD pipeline.
**Historical phase status:** **FASE 03C — AGUARDANDO REVISÃO**

This document consolidates evidence from the independent HomePanel Lite period,
the Phase 00 migration and the Phase 01A/01B audits. It does not promote the
historical status to approved. Historical measurements are identified as such
and were not re-run with the original method. The
[Phase 01B recovery document](PLAYBACK-RECOVERY.md) describes the implemented
watchdog, backoff, lifecycle and resource-release behavior.

## Alpha.3B development deployment and Web homologation

The Android visual interface was approved by the maintainer. The current branch
was deployed only to the authorized native development environment with a
consistent pre-deployment checkpoint and native rollback checkpoints; production
and non-authorized containers were untouched. The server build was
`0.1.0-alpha.3`, followed by the development hotfix `0.1.0-alpha.3.1` that fixed
the Web audio probe when statistics are off. SQLite integrity, health, HTTPS,
users, cameras, sources, devices, permissions and the Android managed session
were preserved.

Integrated Web tests used the maintainer's manually authenticated session
without reading cookies or credentials: live WebRTC and HLS audio, SUB/MAIN,
maximize/restore, page 1↔2, stats, PiP, and `/logs` filters/auto-refresh passed.
Fullscreen API and real-touch swipe still require manual visual confirmation.
The browser state was reset to the default (no selection, layout 2, stats off).
Final Web UX adjustments followed visual review: SVG-centered 56 px pagination
arrows with 14 px margins, working double-click/double-tap maximize/restore, and
a grouped, vertically centered `/logs` auto-refresh/Atualizar pair with a 13.6 px
label. The final development build is `0.1.0-alpha.3.3`, an intermediate
development revision and not an official release.

## Alpha.3B final review

- The complete Alpha.3B diff against `develop` was reviewed: no critical, high
  or medium blocker. Low-severity items are documented in
  [the technical report](../audits/ALPHA-03B-ANDROID-UX.md): Web `403` on the
  monitor poll stops playback without ending the session; the Web audio probe
  re-detects audio on a repeated `playing` event (pre-existing); debug APKs are
  not byte-reproducible.
- The Android (`MAX_SIMULTANEOUS_PLAYERS`) and Web (`WEB_ACTIVE_LIMIT`) playback
  limits are independent six-player defaults; visual layouts 9/12 paginate.
- The default Server build version was corrected from `0.1.0-alpha.2` to the
  planned `0.1.0-alpha.3`. Numeric suffixes such as `.3.3` identify development
  revisions only.
- Validation: 138 JVM tests, lint 0 errors/81 warnings, both APK variants,
  instrumentation PASS, Go test/`-race`/vet/gofmt, JS and pagination checks,
  policy/secret/script/workflow/tool-version/release-policy/compose checks, no
  dependency vulnerabilities and no new Gitleaks findings.

## Alpha.3C Android updates through the Server

- Implemented on `agents/alpha-03c-app-updates`; final review completed and
  PR #7 opened. No merge or official APK installation was performed. The
  authorized DEV environment was updated to `0.1.0-alpha.3.8-alpha3c` (SQLite
  schema 7) and physically tested with a disposable package. The official identity remains
  `app.livedock.android`, `0.1.0-alpha.3` (versionCode 3); the debug package
  remains `app.livedock.android.debug` with label `LiveDock Dev`. Effective APK
  labels were checked with `aapt dump badging`: release `LiveDock`, debug
  `LiveDock Dev`; `check-android-identity.sh` enforces both.
- The Server checks an uploaded APK's ZIP structure, binary manifest, package,
  VersionName/VersionCode, minSdk/targetSdk, debuggable/testOnly flags and
  SHA-256. It rejects AAB, split APKs, debug builds, malformed archives and
  oversized files. It does **not** verify the APK signature or authenticate a
  certificate and never holds the Android private key. The administrator confirms
  responsibility for the APK origin; the Android app and installer own the
  signature/identity boundary.
- APKs are stored under `/var/lib/livedock/updates/` (configurable) with 0700
  directory and 0600 server-generated `<sha256>.apk` names. SQLite stores only
  metadata. Uploads are streamed, size-limited (128 MiB default), aggregate-limited
  (2 GiB default), space-checked, moved atomically after checks and never exposed
  by a static directory.
- Migration 6 adds channels, APK metadata, one recommendation per channel,
  administrative audit and declared device version telemetry while preserving
  existing devices. Migration 7 removes the obsolete certificate field and
  replaces the validation text with a precise metadata summary.
- Draft/publish/withdraw/archive states are explicit. Publication revalidates
  the stored file and requires a strictly higher VersionCode. Withdrawal blocks
  new downloads without uninstalling the app.
- Device routes use the existing Managed Bearer session and recheck
  authorization, revocation and publication on every request. Downloads support
  Range; tokens are never placed in query strings or logs.
- The `/updates` administrative panel shows the published version, managed,
  outdated and unknown devices, history, metadata summary, responsibility notice,
  required origin confirmation, notes and audited actions. The `/devices` page shows installed VersionName/VersionCode, Android
  version and update state when reported.
- The Android update screen is reachable from the Standalone header, the
  managed Server menu and the grid menu. It shows the installed version,
  availability, size, notes and progress, with **Verificar atualizações**,
  **Baixar e atualizar**, **Cancelar download** and **Agora não**. Automatic
  checks use a 24-hour interval and backoff; there is no permanent background
  service.
- Android downloads use HTTPS with normal TLS validation, no redirects, a
  private directory, free-space checks, size/hash limits and cancellation. The
  client independently verifies SHA-256, package, VersionCode, VersionName,
  minSdk and the signature identity reported by the official Android APIs against
  the installed app before opening the Package Installer through `FileProvider`.
  The installer performs the final cryptographic validation. No Server-provided
  certificate or remote trust anchor is accepted. No silent/root/ADB install is
  implemented.
- The Standalone screen explains that managed distribution is unavailable and
  does not require a Managed account. Old Servers without the update API are
  reported as unsupported, not as an invalid session.
- Validation: Go tests, `-race`, vet and gofmt; structural fixtures including
  wrong package, debug/split/AAB/non-APK/truncated/oversize, missing
  responsibility confirmation and aggregate limits; Web flow upload → draft →
  publish → device check →
  Range download → telemetry → withdrawal → revocation; migration/store tests;
  Android JVM tests and instrumentation build; lint and APK builds are recorded
  in the Alpha.3C report.
- DEV deployment: `0.1.0-alpha.3.8-alpha3c` on `livedock-dev`, schema 7,
  `integrity_check=ok`; users/cameras/sources/devices/sessions preserved; health,
  login, monitor (WebRTC 1280×720), logs, devices and updates validated. The
  proxy accepted the 1.86 MB fixture upload; NPM was not changed.
- Web panel: the same Server revision contains the Alpha.3C responsive Mobile
  refinement (shared offcanvas menu, compact controls, volume popover, searchable
  camera selector, responsive admin tables, simplified selector, bulk selection
  and removal of the fixed 12-camera Web selection limit while keeping 6 active
  players, plus final mobile pill/status/badge cleanup). No Android source,
  package, signing identity or installed data was changed. The Web result is documented
  in `docs/audits/ALPHA-03C-APP-UPDATES.md` and `docs/web/USAGE.md`.
- Physical disposable update: `app.livedock.updatetest`, non-debuggable release
  v1/v2 signed with the same disposable key, isolated HTTPS Server. v1 was
  installed, Managed session and Standalone camera data created, v2 uploaded and
  published, downloaded and verified by the app, installed after the
  maintainer's manual **ATUALIZAR** confirmation, and reported as v2
  `up_to_date`; session and data survived. The fixture package was uninstalled.
- Final review corrections: fresh Managed session before download/install,
  verified APK preserved on transient network/session failures, optional update
  checks no longer clear the managed session/catalog/selection, filename-safe
  update IDs, and published/withdrawn versions can be archived but not deleted.
- Official update homologation remains pending: no maintainer-signed APK was
  installed and the existing official/debug packages were not modified. The
  preserved official `0.1.0-alpha.1` APK was inspected structurally and by
  `apksigner verify`.
- See [Android updates architecture](../architecture/ANDROID-UPDATES.md),
  [Server API](../server/API.md) and the
  [Alpha.3C report](../audits/ALPHA-03C-APP-UPDATES.md).

## Alpha.3B Android interface, layouts and fullscreen

- Version `0.1.0-alpha.3` (versionCode 3). Debug remains
  `app.livedock.android.debug` / `0.1.0-alpha.3-debug`; the release build is
  minified and unsigned. The official Alpha.1 and preserved Alpha.2 artifacts
  were not modified.
- Startup now opens the Server section directly when a managed session exists.
  The session and cached catalog are reused; a new login is not requested while
  the session remains valid. Without a managed session, the Standalone list is
  the initial screen. Standalone remains available from the Server screen.
- The Standalone list uses a compact header, row actions in an overflow menu, a
  visible selection count and a prominent **Abrir grade** action. Up to 12
  cameras can be selected. The whole row and a 48 dp checkbox toggle selection
  with a subtle green highlight; only the separate **Abrir** button (play icon +
  label) opens an individual camera. Managed uses the same interaction.
- The managed selection is scoped by a SHA-256 digest of server, username and
  device ID, so it is never reused by another identity. The pre-update selection
  is migrated once. Standalone keeps a separate selection. Both preserve the
  chosen order and prune removed/disabled cameras without substituting others.
- Session persistence only clears local state on explicit revocation or
  definitive refresh expiry. Temporary/unknown authentication failures keep the
  encrypted session for retry; refreshes are serialized and rotated tokens are
  saved. The Alpha.3B re-login was caused by test data clearing/reinstallation,
  not by an in-place APK update.
- The Server screen shows connection state (connected, syncing, offline or
  attention), a synchronization indicator, hierarchical server/device details,
  a cached-catalog offline state, password visibility control and a prominent
  **Abrir grade** action. Cached playback remains subject to Gateway
  authorization; maximized-camera restore waits for a live managed sync, not a
  cached catalog. Logout/standalone remain available.
- The grid removes the permanent diagnostic terminal. It uses a compact top
  bar (back, layout, fullscreen, menu), a bottom page bar and an optional
  statistics panel. Secondary actions are in the menu: refresh, stop, grid
  settings, statistics and About.
- Layouts 1, 2, 4, 6, 9 and 12 are available. Visual capacity is separate from
  the number of active players: at most 6 players run at the same time. Layouts
  9 and 12 show all positions but paginate at most 6 active cameras; empty
  positions are explicit and inactive pages release their players. The 12
  layout is not a claim of 12 simultaneous decoders.
- Horizontal and vertical layouts are persisted independently. The grid can
  follow the device orientation or be locked to portrait/landscape. Video
  aspect ratio is preserved by default; crop is an explicit preference. Cell
  reflow on orientation change preserves active players.
- Immersive fullscreen hides the toolbar, bottom bar and Android system bars,
  expands the video area and reveals controls on tap. Back exits fullscreen
  before leaving the grid. A single tap toggles controls; double tap maximizes
  or restores a camera. The full-screen reveal layer was removed so the gesture
  reaches the camera. Fullscreen does not block Home, Recents or system
  settings. Maximizing one camera remains a separate state and switches that
  camera to MAIN; restoring returns it to the grid and SUB.
- The per-cell full-width scrim was removed. Camera names/states use a compact
  wrap-content badge; the audio control is a small corner icon with no
  full-width strip. Volume is a temporary menu dialog, not a permanent SeekBar
  over the image. The bottom bar carries only pagination and statistics, so it
  is hidden when there is a single page and statistics are off. FIT letterboxing
  remains by design; crop is explicit.
- Grid preferences are persistent and separate from credentials: landscape and
  portrait layouts, orientation, names, connection indicators, statistics,
  start-in-fullscreen, fit/crop and auto-open grid. Defaults: fullscreen on,
  names off, statistics off, indicators on, aspect FIT and auto-open on.
  Explicit user values are preserved across updates.
- Auto-open applies to the managed mode: a new application task with a valid
  session, live catalog and saved selection opens the grid, respecting the
  fullscreen preference. The guard is task-scoped and the launcher must be the
  task root, so closing the task from Recents and reopening the icon works even
  when the process stayed in memory; a foreground resume, rotation or voluntary
  exit does not reopen it. Cached catalogs are never used as authorization;
  offline preserves the session, shows the Server screen and keeps the intent
  pending for the next successful live sync. Standalone auto-open remains future
  work.
- The Standalone header is **Standalone** with a camera icon and a direct-local-
  connection subtitle; the managed header is **Servidor** with a server icon,
  host, device, account, grid count and connection pill. Both share typography,
  height and spacing.
- A temporary MAIN/SUB control appears for a single-camera view (layout 1,
  maximized or individual). It reflects the effective profile, resets on page/
  camera/mode changes and is not persisted. Manual SUB with no audio may use MAIN
  temporarily and returns to SUB on mute. The web monitor exposes the same
  control in layout 1 or maximized, using the existing streamRole machinery.
- Statistics moved to a compact top-end panel (not full-width, not clickable)
  so they no longer cover the bottom audio control; its width is limited to the
  screen. Pagination uses 56 dp side arrows with a translucent graphite/green
  style and an `N de M` indicator, hidden on a single page or with fullscreen
  controls hidden. Horizontal swipe changes pages in normal and fullscreen,
  including controls hidden, with distance/velocity/edge/cooldown guards. Page
  changes release the previous players, reset profiles and audio.
- The per-camera connection dot remains visible in fullscreen when the
  indicators preference is on; turning it off hides the dot. It is not clickable
  and reuses the existing playback state.
- The managed Server screen uses a ConnectivityManager default-network callback
  with debounce to retry the pending auto-open as soon as the authorized server
  is reachable, without pressing Atualizar and without public-internet-only
  validation. The 60 s periodic sync remains a fallback.
- The Web monitor adds pagination while preserving the full selection (up to
  12), a Web page limit of six active cameras for layouts 9/12, 56 px arrows,
  page indicator, horizontal swipe, focused-arrow-key navigation, transient
  fullscreen controls, a per-tile indicator dot and an indicators preference.
  Page state and manual MAIN/SUB are not persisted; hidden pages stop their
  WHEP/HLS/video sessions; PiP blocks page changes until it ends.
- The managed selection is scoped by SHA-256 of server/user/device. An unscoped
  legacy selection is discarded (selection only) because its provenance cannot
  be proven. A catalog `unauthorized`/`invalid_token` triggers one refresh before
  logout; offline playback is blocked when the cached playback grant expired.
- Statistics are off by default. When enabled, the compact panel shows profile,
  state, codec, resolution, FPS, dropped frames and reconnects without URLs or
  credentials. Audio uses speaker icons and preserves the Alpha.3A policy:
  SUB in the grid, MAIN for individual/maximize, temporary MAIN only for audio,
  return to SUB on mute and one audible camera.
- Maximized state is restored after background/resume only while playback was
  not explicitly stopped and the camera remains authorized. Explicit stop and
  revocation do not restart playback.
- The Standalone form was reorganized into cards with mandatory/optional labels,
  validation messages, grouped MAIN/SUB fields, explicit password visibility and
  a primary save action. Cards, inputs, buttons, dialogs, status tags and video
  overlay controls share a soft 10 dp corner radius. The managed login card is
  vertically centered and remains scrollable with the keyboard. Credential
  storage, aliases and AAD values did not change.
- An **Sobre** option/link shows the app summary, version, author
  `Vitor Faustino`, Apache-2.0 license and the authorized planned GitHub link
  `https://github.com/vitorgfaustino/livedock`.
- Validation: 114 JVM tests, 0 failures/errors; lint 0 errors and 81 warnings;
  debug and unsigned release builds; 7/8 standalone instrumentation scenarios
  passed and 1 was skipped because it requires the historical isolated package;
  managed and credential instrumentation passed. Physical tests used the
  authorized debug package with local synthetic H.264/AAC fixtures: 12 selected
  cameras, 1/2/4/6/9/12 layouts, 6 active players per page, portrait/landscape,
  fullscreen, maximize/restore, background restore, stop/update, audio icons,
  statistics, About, aspect fit/crop and form validation. Managed physical login
  remains blocked by the absence of authorized credentials.
- Short resource sample: 6x 640x360@6 H.264 with statistics off used about 106%
  of one CPU core (single `top` sample) and PSS 73.5 MiB / RSS 185.6 MiB on the
  reference Android tablet. The 63.3 °C sample came from
  `/sys/class/thermal/thermal_zone0` (`cpu_thermal_zone`), not battery or GPU.
  This is a short window, not a soak or thermal homologation.
- See [the Alpha.3B report](../audits/ALPHA-03B-ANDROID-UX.md) and
  [grid preferences](GRID-PREFERENCES.md).

## Alpha.3A playback, MAIN/SUB, audio and recovery

- Version `0.1.0-alpha.3` (versionCode 3). The debug build is
  `app.livedock.android.debug` / `0.1.0-alpha.3-debug` with label
  `LiveDock Dev`; the release build is minified and unsigned. The official
  Alpha.1 APK and the preserved Alpha.2 candidate were not modified.
- A pure `PlaybackProfilePolicy` now separates the desired profile, the
  effective profile, a temporary fallback and the audio intent. The individual
  screen prefers MAIN and the grid prefers SUB; the other profile is used only
  when justified.
- Transport failures keep the 2/4/8/16/30 s backoff. The grid spreads attempts
  by up to 1.5 s per slot. After 30 s of stable fallback playback, the client
  retries the profile required by the mode. A failed recovery returns to the
  known-good fallback and blocks a new attempt for 5/10/20/30 minutes.
- Authentication (401) and authorization (403) are separated from transport
  failures and never trigger a MAIN/SUB fallback. A managed 401 may refresh the
  catalog once to renew a legitimate playback credential; 403 is terminal.
  Confirmed device/user revocation, permission removal or disabled camera stops
  playback immediately and blocks in-flight reloads. Decoder/unsupported-format
  failures still try the alternate profile once before a terminal message.
- Grid audio stays on SUB when SUB exposes a compatible track, moves to MAIN
  only when necessary, and returns to SUB on mute when the change was
  audio-driven. Individual audio never changes MAIN to SUB only for audio.
  Only one slot has audio active; stop, background, revocation and maximize
  release it.
- Backgrounding releases players and decoders without discarding the desired
  session; returning to the foreground reloads the catalog/credentials and
  resumes. No playback runs hidden in the background.
- Maximize switches the selected slot to individual mode; restore returns it to
  the grid and recreates released slots with the 700 ms stagger.
- Every player has a callback token; callbacks from released players are
  ignored, preventing duplicate players and stale audio/profile changes.
- H.265 is identified from the RTP format. Software decoders are logged and
  warned about; unsupported decoder/format failures use the alternate profile
  once before a terminal message. No software decoder, FFmpeg or transcoding
  was added. Universal H.265 support is not claimed.
- Audio controls expose "Habilitar áudio"/"Desabilitar áudio" and a disabled
  "Sem áudio" state; the technical "Áudio MAIN" label was removed.
- Validation: 103 JVM tests, 0 failures/errors; lint 0 errors and 102 warnings;
  debug and unsigned release builds; identity, release policy, workflows,
  scripts, tool versions and Gitleaks passed. Go tests, vet and gofmt passed
  with Go 1.26.11; govulncheck reported no vulnerabilities. On the authorized
  `P80T_EEA` tablet, the debug APK was tested with local synthetic fixtures:
  H.264/H.265 individual and grid, MAIN/SUB, audio, fallback/recovery,
  maximization, background/resume, release, FLAG_SECURE and physical 401/403
  terminal handling passed. Managed physical mode and the 10/20/30-min cooldown
  progression remain pending. The maintainer approved the phase with documented
  caveats. Alpha.4A (Kiosk/Launcher) and Alpha.4B (low-performance devices) are
  planned and were not implemented. The release APK is unsigned and no official
  artifact was generated.
- See [the Alpha.3A report](../audits/ALPHA-03A-PLAYBACK.md),
  [playback recovery](PLAYBACK-RECOVERY.md) and
  [ADR 0002](../architecture/decisions/ADR-0002-PLAYBACK-PROFILE-POLICY.md).

## Phase 07F CI/CD, login and Android icon corrections

- The Android version is now `0.1.0-alpha.2` (versionCode 2). The official
  `0.1.0-alpha.1` signed APK remains untouched in
  `artifacts/release/0.1.0-alpha.1/` with SHA-256
  `5ec0454005c20c25c6f748c85072afdb11c3dd30e6e79b37d1214d9eae9fd87d`.
- The debug package is `app.livedock.android.debug`, versionName
  `0.1.0-alpha.2-debug`, visible label `LiveDock Dev`. The official release
  label remains `LiveDock`. This distinguishes the development build from the
  official and legacy packages without changing either applicationId.
- Adaptive icons now keep the essential isotipo at 52–53 dp of the 108 dp
  canvas, inside the 66 × 66 dp safe area and the 72 dp circular launcher mask.
  The farthest point is at most about 35.4 dp from the center. Legacy square
  icons use 70%, legacy round icons use 60% inside a graphite circle, and
  Android 13+ has per-density monochrome layers. The splash uses the same 53%
  scale. The Web branding assets were not changed.
- The launcher was validated on the reference Android tablet app drawer. It shows the
  official `LiveDock`, the legacy `LiveDock` (historical package) and
  `LiveDock Dev`. The debug label and the new safe-zone icon are visible; no
  essential part is clipped by the launcher's circular mask. The legacy and
  test packages were not uninstalled.
- The Web login error alert was moved inside the auth card, below the subtitle
  and above the username field. It no longer shifts the card horizontally and
  keeps `role="alert"`/`aria-live="assertive"`. Validated at 360, 390, 768, 1280
  and 1920 px widths, for normal login, invalid password, invalid user and
  validation messages.
- The administrative login failure was investigated without a reset. The SQLite
  database passes `integrity_check`; the original account is an active
  administrator with a valid Argon2id hash; there is one user, no trigger/view
  anomaly, and the service uses `/var/lib/livedock/livedock.db`. The hash is
  unchanged across all available backups from 00:55 onward. The account record
  was updated at 00:05:13Z, before the earliest available backup, so the exact
  prior password cannot be compared. Authentication code and dependencies did
  not change between 07B, 07C and 07E. The evidence is consistent with a
  credential mismatch, not a code regression. A local interactive
  `livedock-admin -verify|-reset` tool was added; no password was requested,
  printed or reset.
- New unsigned release APK:
  `livedock-app-0.1.0-alpha.2-release-unsigned.apk`, 1.827.332 bytes, SHA-256
  `2757f12f05cfbbb7dd404d0b3508c7722a06fc5403ea8f2f47ef91554915e8df`.
  The APK produced by the CI runner is byte-identical. The debug Runner APK
  has SHA-256 `362bfa2a...`. Neither is a signed distribution artifact.
- CI/CD: CI and candidate workflows, pinned tools/actions, Server
  AMD64/ARM64 bundles, CycloneDX SBOMs, Docker AMD64/ARM64 local builds,
  release manifest, Ed25519 Server authenticity, and prepared GitHub/GHCR
  publication workflows. Branch `agents/phase-07f-ci-cd` published; PR #3 open
  to `develop` without merge. CI run 106 passed 6/6 jobs. Candidate run 107
  passed Android/Server; its Docker job failed because the Runner job container
  has no Docker daemon and assemble was skipped. The Android job of run 111 was
  re-executed alone (`run_attempt=2`) and passed 6/6. The native profile
  (`candidate-native.yml`) builds Server + Android without Docker and keeps the
  full profile's Docker failure explicit. A complete 36-file full candidate was
  assembled with the Runner Android/Server artifacts and local Docker
  (manifest SHA-256 `f32fc0ce...`), and a 31-file native set was preserved in
  ignored `artifacts/runner-candidate-native/` with APK `2757f12f...`, commit
  `7aecb49` and native manifest `32b0ae12...`. No official publication, release
  or tag was performed. See [the Phase 07F report](../audits/PHASE-07F-CI-CD.md).
- The Web login fix is deployed on `livedock-dev` as `0.1.0-alpha.2-07f.1`
  (checkpoint `checkpoint.BUISEYJi`): health, login, monitor redirect, static
  assets, HTTPS via the existing reverse proxy hostname, DB integrity and
  camera/device counts passed; invalid login renders inside the card.
- Administrative recovery was prepared with a consistent root-only SQLite
  backup and `livedock-admin`; no password was verified or reset. Google
  developer verification is not a project release blocker; direct signed APK
  distribution is the decision, with independent audit as the public gate.
- Validation: Go tests, race, vet and gofmt; JVM tests; lint; debug and unsigned
  release builds; package/version/label checks; icon safe-zone and mask
  previews; Web login viewports and deployed HTTPS login; color tokens;
  Gitleaks; govulncheck; actionlint; shellcheck; disposable
  Ed25519/promotion/installer/sign-and-upload tests.

## Phase 07E Android identity

- applicationId and namespace: `app.livedock.android`.
- Visible name: `LiveDock`.
- versionName: `0.1.0-alpha.1`; versionCode: `1`. The lower number is
  intentional for a new package with no previous public distribution.
- minSdk 31; targetSdk 34; compileSdk 35; Media3 1.8.0; Kotlin 1.9.24.
- Debug build: `app.livedock.android.debug`, versionName
  `0.1.0-alpha.1-debug`, Android debug signature. It is not a distribution
  artifact and cannot update the official package.
- Release build: R8-minified and unsigned in Gradle. Official signing is
  owner-operated, outside Gradle, with `livedock-release.jks` in
  `$HOME/livedock-signing/`. The public certificate is pinned in
  `docs/release/livedock-release-cert.pem` and
  `docs/release/android-release-cert.sha256`.
- Official signed APK: `livedock-app-0.1.0-alpha.1-release.apk`, 1.858.498
  bytes, SHA-256
  `5ec0454005c20c25c6f748c85072afdb11c3dd30e6e79b37d1214d9eae9fd87d`,
  APK Signature Scheme v3, certificate `ce48ca35...`. The installed copy is
  byte-identical to the artifact.
- Storage: database `livedock_standalone.db`; preferences `livedock`,
  `livedock_credentials`, `livedock_credentials_by_source_v1`,
  `livedock_managed_v1`, `livedock_managed_selection_v1`; Keystore aliases
  `livedock_rtsp_credentials_by_source_v1`, `livedock_standalone_catalog_v1`,
  `livedock_managed_v1`; AAD `livedock:standalone:*` and `livedock:managed:*`.
- The source tree moved to `android/app/src/*/java/app/livedock/android/`.
- The new package is independent. It does not access the old package's database,
  preferences or Keystore keys. There is no automatic migration of Standalone
  cameras or managed sessions. The owner must register cameras again and
  connect to the Server again; the Server protocol is unchanged.
- The historical app `net.homepanellite.app` was not uninstalled or modified.
- Managed authentication persistence review: the session and catalog survive a
  new repository instance; Access Token renewal and Refresh Token rotation are
  persisted; temporary Server/Wi-Fi/VPN failures keep the session and cached
  catalog; `rate_limited`, `https_required` and `token_expired` are recoverable;
  revocation and voluntary disconnect clear local state. The cached catalog now
  preserves MAIN and SUB instead of only the primary path. The managed
  `APP_VERSION` was corrected to `0.1.0-alpha.1`.
- Validation: 70 JVM tests, 0 failures/errors; lint 0 errors and 105 warnings;
  debug build succeeded; unsigned release build succeeded. The signed official
  APK passed package/version/v3/certificate/zipalign verification. The
  instrumentation suite for the real encrypted managed store was executed on
  the separate debug package: `result=PASS`. Go tests and color-token checks
  passed. Gitleaks v8.30.1 scanned the tree with 0 leaks; files larger than
  5 MB, including APKs, DEX and the R8 mapping, were skipped by the size limit.
  A manual review of the changed files also found no secret.
- Physical homologation: session persistence after force-stop and Android
  reboot, token renewal/rotation, cached catalog after Server restart, admin
  revocation, voluntary disconnect, MAIN/SUB, audio/mute, return to SUB,
  Standalone isolation and FLAG_SECURE passed. H.265 individual/audio individual,
  splash and portrait/landscape were partial or not revalidated. The tablet had
  no active LAN/VPN; the managed path used a reversible USB/HTTPS tunnel.
- CI/CD strategy documented in
  [CI-CD-STRATEGY.md](../development/CI-CD-STRATEGY.md); no workflow was
  implemented.
- Unsigned release APK: `livedock-app-0.1.0-alpha.1-release-unsigned.apk`,
  1,815,427 bytes, SHA-256
  `7a4ee82b32511fa3c194959af5bf19fed57523fbed1363ad3b56a9d1aef8b210`.
- Official certificate fingerprint:
  `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b`
  (RSA 4096, valid until 2076-11-13).
- The official APK is installed on the reference Android tablet. The legacy app remains
  installed and untouched.
- See [Phase 07E report](../audits/PHASE-07E-ANDROID-IDENTITY.md),
  [release signing](../development/RELEASE-SIGNING.md),
  [distribution](../development/ANDROID-DISTRIBUTION.md),
  [CI/CD strategy](../development/CI-CD-STRATEGY.md) and the
  [homologation checklist](PHASE-07E-HOMOLOGATION-CHECKLIST.md).

## Phase 06 managed mode

The APP now exposes a **Servidor** action from the Standalone list. The managed
screen uses the current identity and a card-based login with HTTPS address,
account user, password and optional device name. The account password is used
only for registration and is not persisted.

- The managed session and catalog are encrypted with a dedicated Android
  Keystore key, isolated from the Standalone database and per-origin credentials.
- The Server issues an access token, a single-use rotating refresh token and a
  separate RTSP credential in the `dev#<id>` namespace.
- The catalog is synchronized on connect, on open/resume, manually and every 60
  seconds while managed monitoring is active.
- Removing a permission or disabling a camera stops only the affected player;
  device revocation stops the device sessions and returns the APP to the login
  screen.
- Disconnect clears managed data and preserves the Standalone catalog.
- `FLAG_SECURE` protects login, individual playback and grid screens.
- Phase 06 introduced the previous four-tile CamDeck mark and the CamDeck Dark
  token set. Phase 07B replaced both with the LiveDock dock-and-play mark and
  the neutral graphite palette. The current values are in
  `assets/branding/color-tokens.json` and `docs/design/COLOR-TOKENS.md`.
- Favicons and app icons use the symbol only. Headers use the symbol plus the
  LiveDock name; login and setup use the horizontal logo with the
  `RTSP · HLS · WebRTC` signature.
- APP and Web consume the same 18-token set. The page background is `#0A0E11`,
  panels are `#10161B`, raised surfaces `#151D23`, elevated surfaces `#1B252D`,
  inputs `#0C1216`, and green `#00CC66` remains an accent.
- All activities run in sensor orientation: portrait and landscape are both
  supported. The list/login were verified at 800x1280 and the existing playback
  and grid screens reflow with the Media3 surface.
- 55 JVM tests passed, lint had 0 errors and 91 warnings; debug and release
  builds succeeded. The release APK was 1,808,543 bytes.
- The managed flow was validated with a local isolated Server, a test-only TLS
  trust anchor in a debug instrumentation build and synthetic H.264 origins. A
  self-signed certificate was rejected by the release build.
- Blocked: real-network release homologation requires reverse proxy HTTPS, DNS and
  firewall. RTSP remains cleartext; the device RTSP callback was not exercised
  against real MediaMTX with a real camera.
- See [Managed mode](MANAGED-MODE.md), the
  [Phase 06 report](../audits/PHASE-06-MANAGED-APP.md) and the
  [security review](../security/PHASE-06-MANAGED-APP.md).

## Phase 06A HTTPS and real-camera validation

HTTPS is operational through reverse proxy at the development hostname. The Server runs
with `LIVEDOCK_SECURE_COOKIES=true`, `LIVEDOCK_TRUSTED_PROXIES=<reverse proxy-address>`
and `LIVEDOCK_LISTEN=0.0.0.0:8080`. reverse proxy, firewall and DNS were not modified by
this activity.

### WebRTC/WHEP

The WHEP 403s observed locally came from loopback tunnel requests after
`SecureCookies` was enabled: the origin check forced the expected scheme to
HTTPS even when the tunnel request was HTTP. The check now derives the expected
scheme from direct TLS or from `X-Forwarded-Proto`/`X-Forwarded-Scheme` only
when the peer is a trusted proxy. Direct loopback uses HTTP. Host comparison
normalizes default `:443`/`:80` ports. CSRF, `Sec-Fetch-Site`, Origin and
trusted-proxy validation remain enabled.

reverse proxy requests reached the Server with the external `Host`, `X-Forwarded-Proto:
https` and the expected session CSRF. H264 WebRTC through reverse proxy returned `201`
and played in Chromium. H265 WebRTC returns `502` when the browser does not
offer H265; Chromium reports `codecs not supported by client`, so HLS is the
compatible path for that codec.

### HLS fMP4

MediaMTX now uses `hlsVariant: fmp4`. H264 and H265 master playlists, variant
playlists, `init.mp4` and `.mp4` segments were fetched through the Server proxy
with the session cookie. H264 and H265 played in Chromium/HLS.js with
`readyState=4` and advancing `currentTime`. The Server rewrites the playlist
base and forwards init/segment files without transcoding. The MPEG-TS variant
remains H264-only in MediaMTX 1.21.4 and was removed from the reference
templates.

### Android H265

The real H265 camera exposes `hvc1.1.6.L150` at 704x480. Media3 1.4.1
initialized `c2.allwinner.hevc.decoder`, received the format and then failed in
`RtpH265Reader.consume` with `UnsupportedOperationException` because the camera
uses RTP Aggregation Packets (AP). Media3 1.8.0 implements
`processAggregationPacket`; upgrading from 1.4.1 to 1.8.0 and `compileSdk` from
34 to 35 fixed individual playback and the two-camera grid. The release build
played H265 with zero dropped frames in the short validation. Media3 1.8.0
requires Platform 35; targetSdk, versionCode, versionName and signing remain
unchanged.

## Phase 06B Stream profiles, audio and icon

### MAIN/SUB in the APP

The Standalone catalog now edits MAIN and SUB independently, each with its own
RTSP URL and credential. At least one stream is required; a camera may have only
MAIN or only SUB. Existing SINGLE sources remain valid and are treated as the
MAIN stream when a catalog is opened. `saveCameraStreams` updates the camera,
both streams, credentials and removals in one SQLite transaction.

The camera list chooses MAIN for individual playback and SUB for the grid. The
managed catalog accepts `main` and `sub` objects while keeping the legacy
`path`/`endpoint`. In the Phase 06B tablet measurements the paths were
`camdeck-<id>` and `camdeck-<id>-sub`. Phase 07C migrated the gateway prefix; the
current paths are:

- individual Câmera 1: `livedock-<id>` (MAIN);
- grid Câmera 1: `livedock-<id>-sub` (SUB);
- maximize Câmera 1: back to `livedock-<id>` (MAIN);
- restore grid: back to `livedock-<id>-sub` (SUB);
- Câmera 2, which has only MAIN: `livedock-<id-2>`.

The transition released the previous RTSP session before opening the new one.

### Audio

Audio is off by default (`volume=0`). The APP exposes an individual audio button
and a persisted volume slider on the individual and grid screens. Only one grid
slot can have audio active; the previous slot is muted. When the SUB has no
audio and MAIN exists, the grid button shows `Áudio MAIN` and restarts that slot
on MAIN.

Validated on the reference Android tablet with real and synthetic sources:

- MAIN H264 + AAC-LC 16 kHz: `c2.android.aac.decoder` initialized, AudioTrack
  active at -3.1 dB.
- MAIN H265 + AAC-LC 8 kHz: track recognized; the source carried no measurable
  signal during the test.
- MAIN synthetic H264 + G711 μ-law 8 kHz: decoder initialized and AudioTrack
  active.
- Grid SUB (video-only) -> `Áudio MAIN` -> AAC/H264 MAIN, AudioTrack active.
- Switching audio between two grid slots muted the previous track.
- Volume at 100% produced approximately 0 dB; the default 70% produced -3.1 dB.
- Phase 07C, real camera, grid: SUB video-only -> audio MAIN (AAC-LC 8 kHz,
  mono, `c2.android.aac.decoder`) -> mute returned the slot to SUB and released
  the MAIN RTSP session. MediaMTX showed 2 SUB sessions and 0 MAIN after mute.

### Camera list and grid

`/cameras` has Lista/Grade views. The grid highlights the camera name, keeps
metadata small and shows the active badge inline with the title. The compact
cards contain no images, thumbnails or snapshots; the Lista is the default view.
The actions menu uses the native Popover API and opens without clipping or
internal table scrolling. The Privacy Mode is unchanged, and legacy snapshot
keys in the browser's localStorage are removed globally by the Web bootstrap on
any page before components initialize.

### Launcher icon

The adaptive foreground was reduced to a visible symbol occupying about 55% of
the 108 dp canvas, inside the 66 dp safe zone. The legacy launcher icon uses the
same symbol at about 74% over the dark rounded background. All mdpi–xxxhdpi
assets were regenerated. This prevents the four-tile symbol from being clipped
by circular, squircle and rounded-square launcher masks.

### Validation

- 57 JVM tests, 0 failures/errors; lint 0 errors and 104 warnings.
- Release APK installed in place; versionCode 2, versionName `0.1.0-alpha.2`,
  applicationId, namespace and signing preserved.
- Standalone and managed H264/H265 individual and grid playback passed on the
  reference Android tablet.
- Real device revocation ended the managed grid and returned the APP to the
  disconnected state.
- Real camera 1 delivered AAC-LC 16 kHz and played with an active AudioTrack;
  real camera 2 exposed AAC but carried no measurable signal during the test.
  WebRTC AAC is not supported and the Web UI falls back to HLS.
- Phase 07C: APK `af1beef5...`, 1.822.583 bytes, installed in place with
  `firstInstallTime` and debug certificate `88fe1128...` preserved. Managed
  login/catalog over HTTPS, individual MAIN and grid SUB playback passed with
  real cameras and `livedock-*` paths. The tablet had no active Wi-Fi, so the
  APP test used a reversible `adb reverse`/local proxy harness; it was removed
  afterwards. Standalone data was preserved, and the temporary managed session
  was disconnected.

## Phase 07A Alpha readiness

- The APP build remains `0.1.0-alpha.2` (versionCode 2), package
  `net.homepanellite.app`, with Media3 1.8.0 and compileSdk 35.
- Audio mute now restores the previous SUB session. When the grid switched a
  slot to MAIN only to obtain audio, pressing mute returns that slot to SUB and
  releases the temporary MAIN connection. The same rule is applied by the Web
  controller.
- The release-test APK is 1.864.199 bytes, SHA-256
  `70fe8d0c405a9576ea97a3088454d600bb770a86f8d82da6aa203d0636adf689`,
  signed with the Android debug certificate
  `88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620`.
- 57 JVM tests passed with 0 failures/errors; lint reported 0 errors and 100
  warnings; debug and release builds succeeded.
- The APK was installed in-place on the reference Android tablet (versionCode 2, debug signature
  preserved, firstInstallTime preserved). A synthetic RTSP fixture returned
  `DESCRIBE 400` in Phase 07A, so SUB playback, MAIN audio, mute/return-to-SUB
  and MAIN release were not proven then. Phase 07C revalidated the same paths
  with real cameras on the reference Android tablet: individual MAIN, grid SUB, audio MAIN, mute,
  return to SUB and MAIN release passed. The test account and managed session
  were removed; Standalone data was preserved.
- The definitive applicationId, namespace, signing key and keystore were not
  generated or changed. See
  [ANDROID-IDENTITY-PLAN.md](ANDROID-IDENTITY-PLAN.md).
- The APK release-test is signed with the debug key and is not suitable for
  public distribution. Android developer verification, package registration and
  the official key are owner decisions.

## Phase 07B LiveDock rebranding

- The visible name is LiveDock. The mark is a two-by-two dock grid with a green
  playback tile. The splash, adaptive foreground, legacy launcher icons, header
  mark and palette were regenerated.
- The palette moved from green-black surfaces to neutral graphite. The 18 color
  tokens are shared by Web CSS and Android XML; the audit script reports 18
  synchronized mappings and 20 WCAG AA contrast pairs passing.
- The release build reports label `LiveDock`, package
  `net.homepanellite.app`, version `0.1.0-alpha.2` (versionCode 2), and the
  Android debug certificate
  `88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620`.
- 57 JVM tests passed with 0 failures/errors; lint reported 0 errors and 109
  warnings; release build succeeded.
- Release APK: `livedock-app-0.1.0-alpha.2-release.apk`, 1.822.583 bytes,
  SHA-256
  `ae0ac64b883546c4c79b32ffcde1c27bff658cf5e0bc865bdb655f3476ff8003`.
- The Web interface was validated on the HTTPS development host. Login, health
  and static assets returned `200`; HTTP redirected with `301`; the certificate
  chain was valid. Login, header, monitor, cameras, logs and devices were
  inspected with a temporary administrator account, which was removed after the
  checks.
- The APK was installed in place on the reference Android tablet. The APK pulled from the device
  is byte-identical to the release artifact, with the same package, version and
  debug certificate. `firstInstallTime` was preserved.
- Standalone opened with the LiveDock header and empty state. Managed login and
  catalog synchronization returned two authorized cameras; selecting one
  enabled the managed grid button. Managed data was disconnected and the
  temporary user, device and sessions were removed.
- The launcher icon is visible in the app drawer. The splash window is created
  on cold start, but `screencap` and `screenrecord` captured only the dark
  starting window. Splash icon visibility on the reference Android tablet remains a visual
  verification caveat.
- Managed login and managed list use `FLAG_SECURE`, so they were validated by UI
  state and accessibility rather than screenshots.
- applicationId, namespace, signing key, database, preferences, Keystore
  aliases, AAD values and gateway paths were not changed.
- The branch was published and a Pull Request was opened to `develop`. No merge
  or public release was performed.

See the
[Phase 07B homologation report](../audits/PHASE-07B-LIVEDOCK-REBRAND.md).

## Phase 05 branding complement (historical)

This section records the Phase 05 identity work. Its assets were replaced in
Phase 07B; the measurements and hashes below are historical. The owner-provided
CamDeck mark and palette were applied at the time without touching the playback
engine, persistence, security, applicationId, namespace, signature, versionCode
or versionName:

- adaptive launcher icon and legacy density icons;
- splash screen background and mark;
- header and empty-state mark;
- palette tokens in `colors.xml` and theme background/status bar;
- buttons and status accents aligned with the Web palette.

Build results on 2026-11-25:

| Item | Value |
|---|---|
| APK | `app-release.apk` |
| Size | 2,138,331 bytes (2.04 MiB) |
| SHA-256 | `a72e951529d73b3196188c8337aec47c45d1332896a824cc497e3a5e7d6ef360` |
| Version | `0.1.0-alpha.2` (versionCode 2), unchanged |
| Install | `adb install -r`, data preserved (`firstInstallTime` unchanged) |
| Tests | 50 JVM tests passed; lint 0 errors; release build successful |

The catalog was already empty. Playback was not rehomologated; the engine and
dependencies were not changed. The visual change does not promote the
historical Phase 03C status.

---

## Standalone catalog

Phase 02A added a native SQLite v1 catalog for cameras, independent sources
and ordered panels. Source endpoints and credentials are encrypted with the
Android Keystore. Phase 02B adds the camera list, add/edit/delete screens and
single/grid playback selection. The basic grid selection is stored in the
existing `Grade` panel. The release-test was installed in place on the reference Android tablet;
the synthetic validation cameras were removed and the catalog was left empty
for real use. No schema migration or new dependency was introduced. The phase
was approved on 25/11/2026 and awaits merge into `develop`. Work on the
MediaMTX Gateway is the next phase.
See [Persistence](PERSISTENCE.md), [Usage](USAGE.md), the
[Phase 02A evidence](../audits/PHASE-02A-DATA-ARCHITECTURE.md) and the
[Phase 02B evidence](../audits/PHASE-02B-STANDALONE-CORE.md).

## 1. Relationship to the historical project

The application is the migrated HomePanel Lite prototype, not a new app. Only
the visible identity changed to LiveDock APP. The following were preserved:

| Item | Value |
|---|---|
| applicationId | `app.livedock.android` |
| namespace | `app.livedock.android` |
| versionName | `0.1.0-alpha.1` |
| versionCode | `1` |
| minSdk | 31 |
| targetSdk / compileSdk | 34 / 35 |
| signing | release unsigned in Gradle; official certificate pinned; APK unsigned |
| SharedPreferences names | `livedock`, `livedock_credentials` |
| Keystore aliases | `livedock_rtsp_credentials_by_source_v1`, `livedock_managed_v1` |

The historical `net.homepanellite.app` installation keeps its own data and
Keystore entries in a separate Android sandbox. Phase 07E did not attempt to
read or migrate them.

---

## 2. Reference hardware

Tablet reference Android tablet, revision referência:

| Item | Value |
|---|---|
| SoC | Allwinner A133 |
| CPU | 4x ARM Cortex-A53, ARM64 |
| RAM | 4 GB nominal, about 3.70 GiB visible |
| Storage | 64 GB nominal, 54 GB `/data`, F2FS |
| GPU | Imagination PowerVR GE8300 |
| Display | 1280 x 800, about 180 dpi |
| Android | 12 / API 31 |
| Kernel | Linux 5.4.161, aarch64 |
| Firmware | V1.04_20230703 |
| Bootloader | locked |
| Verified Boot | green |
| SELinux | Enforcing |
| Security patch | 2022-09-05 |

The original Android image is preserved to keep vendor video drivers and
hardware acceleration working. The device was not modified during Phase 00.

Full audit: `docs/history/homepanel-lite/HARDWARE.md`.

---

## 3. Implementation present in the code

- Kotlin, Android Views/XML, AndroidX Media3 1.8.0, SurfaceView.
- `CameraListActivity` launcher with camera list, add/edit/delete and persisted
  grid selection.
- `CameraEditActivity` with protected endpoint and optional credential fields,
  explicit keep/replace/remove modes and `FLAG_SECURE`.
- Single-stream `MainActivity` in catalog mode with RTSP/TCP, fullscreen
  landscape, status, reconnect/stop/back and codec diagnostics. The legacy
  manual URL flow remains in code but is not reachable from the launcher.
- `MultiActivity` with 1, 2, 3, 4 or 6 slots, fed by selected catalog cameras.
- Independent player and watchdog per slot.
- Staggered initial grid start of 700 ms between players.
- Audio disabled per player.
- Tap to maximize one camera; other players are released and later recreated.
- Release of invisible slots.
- Progress watchdog:
  - check interval: 2 s;
  - no new frames: 10 s;
  - buffering during playback: 15 s;
  - initial connection timeout: 30 s;
  - backoff: 2, 4, 8, 16 and 30 s;
  - backoff reset only after 30 s of stable playback.
- Credentials encrypted with AES-GCM; 256-bit key in the Android Keystore.
- URL sanitized before persistence; userinfo, query and fragment are not saved.
- App connection logs describe TCP selection, recovery reason and status.
- Benchmark Intent extras removed; `MultiActivity` is `exported=false`.
- No benchmark service, no analytics, no GMS, no Firebase.
- Phase 01B made `stopAll()` clear `FLAG_KEEP_SCREEN_ON` after the grid stops.

Phase 01A shares the watchdog timing rules and backoff across single-stream
and grid playback. Local JVM tests cover those rules, URL storage and slot
counts. [Android testing](TESTING.md) tracks device-level validation separately.

---

## 4. Historical benchmark results

Source: `reports/phase03/benchmarks/summary.csv`,
`docs/audits/FASE-03C-BENCHMARK.md`, `reports/phase03/RELATORIO-FINAL.md`.
Measurements were made on the reference Android tablet before the monorepo migration.

| Scenario | CPU mean / peak | App PSS | CPU/GPU temperature | Result |
|---|---:|---:|---:|---|
| 1 camera 720p, 120 s | 17.6% / 17.8% | 21.0 MiB | 57.0 / 54.8 °C | Below the 20% target |
| 2 cameras H.264, 120 s | 29.4% / 29.7% | 24.2 MiB | 59.2 / 55.3 °C | Below the 35% target |
| 3 cameras H.264, 120 s | 46.3% / 47.1% | 24.6 MiB | 65.2 / 61.1 °C | Functional, above target |
| 4 cameras | not measured | not measured | not measured | Not homologated |
| 6 cameras | not measured | not measured | not measured | Not tested |

Additional historical values, kept separate because they come from different
scenarios:

- 1 camera confirmation run: CPU 17.4% mean / 17.7% peak, PSS 28,488 kB.
  The higher PSS reflects a process that had accumulated previous tests.
- 2 camera soak retry: PSS 28,881 kB at start, 30,989 kB before stopping and
  27,377 kB after releasing the players. Memory did not grow continuously.
- All H.264 cameras used hardware decoding and reported 0 dropped frames in the
  120 s scenarios.
- Effective frame rate was about 6 FPS because the source delivered about 6 FPS.
- No thermal throttling (`Thermal Status: 0`) was observed up to 3 cameras.

The units above follow the original reports. Some documents use MiB for PSS and
some use MB for soak values. They were not converted or normalized.

---

## 5. Soak test of 30 minutes with 2 cameras

### 5.1 First attempt

- Duration: 1,800 s, but not continuous.
- External unavailability of about 9 minutes affected both cameras with
  `ConnectException`.
- 20 errors and 20 reconnections per camera; backoff reached 30 s.
- CPU mean 22.4%, peak 32.1%.
- Video was present for about 72.5% of the window.
- The watchdog detected the stall and recovered without crash or ANR.
- Not homologated as a continuous 30 minute soak.

### 5.2 Retry

- Duration: 1,800 s, 91 samples.
- CPU mean 29.1%, peak 33.9%.
- PSS 28,881 kB to 30,989 kB before stopping; 27,377 kB after releasing players.
- 0 drops, 0 errors and 0 reconnections in the measured window.
- Maximum CPU/GPU temperature 65.7 / 60.5 °C, battery 34.6 °C.
- No throttling, crash or ANR.
- Around 18.7 minutes into the run, a sequence of four maximize/restore events
  occurred, compatible with external touch or phantom touch. Players were
  released and recreated without error and returned to 6 FPS in about 1 second.

Correct classification:

- stability **with interaction**: tested;
- stability for 30 minutes completely untouched: **not homologated**;
- continuous operation for long periods: **pending**.

---

## 6. H.265 and multiple streams

The fourth available camera endpoint was H.265 704x480, not H.264.

Observed behavior:

- `c2.allwinner.hevc.decoder` initialized as hardware/vendor;
- playback failed with `ERROR_CODE_IO_UNSPECIFIED` before the first frame;
- earlier H.265 attempts produced a SIGSEGV in the vendor media HAL
  (`android.hardware.media.aw.c2@1.0-service`,
  `libcodec2_hw_common.so`, `VdecComponent::ensureDecoderState`);
- the three H.264 cameras kept working while the H.265 slot failed and retried;
- backoff progression was observed as 2, 4, 8 and 16 seconds.

The available evidence does not prove whether the cause is application code,
the RTSP source, the vendor decoder or the hardware. Do not assign a definitive
cause without new evidence.

Phase 01D added positive evidence with a different, conformant fixture:
H.265 Main 8-bit at 854x480 and 1280x720 was decoded by
`c2.allwinner.hevc.decoder` through RTSP/TCP, and a grid of three H.264 plus one
H.265 stream ran for 120 s with no drops, errors or reconnections. The
historical camera failure was not reproduced; Main10, real H.265 cameras and
relays remain unproven. See [PERFORMANCE.md](PERFORMANCE.md#7-h265--hevc).

Consequences:

- 4 cameras: validated in a 120 s test with four independent H.264 sources and
  a 10-minute soak; mixed 3x H.264 + 1x H.265 is functional;
- 6 cameras: six H.264 720p6 sources functional in 120 s and a 10-minute soak,
  classified as maximum observed rather than sustained recommendation;
- 6x360p6 was FUNCTIONAL in a 30-minute soak but is not recommended for
  continuous operation because of PSS growth and 67.3 °C;
- 9 and 12 local decoders: not supported by the evidence and not tested;
- the LiveDock Server does not compose mosaics, transcode or generate Birdseye
  in the MVP; an external source that already provides a mosaic may be
  configured when compatible, and Frigate Birdseye is an optional external
  origin, not a dependency;
- FFmpeg, software decoding and transcoding were not introduced.

---

## 7. Credentials and transport

- The single player and each grid slot use credentials authorized for their
  source endpoint. Updated endpoints require their own association.
- Scoped records use Android Keystore AES-GCM with endpoint-bound AAD.
  The legacy encrypted pair and its key stay isolated from playback.
- Credentials and URLs are excluded from view-state storage. Backup and device
  transfer exclusions remain in effect.
- Conclusive authentication errors suspend the affected session. Transient
  connectivity failures retain the existing per-player backoff.
- RTSP uses cleartext transport. Unsupported RTSPS is rejected before opening
  a connection. See [credentials](CREDENTIALS.md),
  [compatibility](RTSP-COMPATIBILITY.md) and
  [Phase 01C validation](../security/PHASE-01C-RTSP-SECURITY.md).

---

## 8. Historical artifacts

| Variant | Bytes | SHA-256 |
|---|---:|---|
| release-test | 1,576,133 | `8feabf110fa6c67c28fd242e5d9d423eb24c8f0c155cf99983c97797cb0e7e71` |
| debug | 13,131,452 | `ca04915b80f6ea89e403547b9450511c6bd95c7b9b6b66022b4b74ffe0e8bb55` |

The installed release-test APK was extracted with `pm path` and its SHA-256 was
reported as identical to the artifact above. The artifacts were not reinstalled
or re-benchmarked during Phase 00. Both local copies were checked and match the
recorded hashes.

Both historical APKs were signed with the Android debug certificate
`C=US, O=Android, CN=Android Debug`, SHA-256 digest
`88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620`.

---

## 9. Phase 00 build verification

This is a new verification, not a hardware homologation.

| Item | Debug | Release-test |
|---|---:|---:|
| Build result | success | success |
| Bytes | 13,045,968 | 1,576,121 |
| SHA-256 | `ba6705b97a66fe41116c13be4307b7d0ceb70ebf2da4da883ed4aa27f47d2979` | `510c6acdf1a4767c76088e8aeeded0bbdbc59f020ef68254e0ccf2d9b33577c6` |
| Package | `net.homepanellite.app` | `net.homepanellite.app` |
| Label | CamDeck APP (historical) | CamDeck APP (historical) |
| versionName / versionCode | `0.1.0-alpha.2` / `2` | `0.1.0-alpha.2` / `2` |
| Signature | Android Debug, same certificate | Android Debug, same certificate |

Difference from the historical release-test: 12 bytes smaller. Checksums are
expected to differ because the build root, module name and visible label
changed. No functional behavior was intentionally changed.

Lint: 0 errors, 74 warnings, mostly existing text internationalization and small
text-size warnings. Unit tests: `NO-SOURCE`; the project has no unit tests. This
absence is registered as technical debt for Phase 01, together with the need for
tests around watchdog, backoff, URL sanitization and credential storage.

The build does not prove runtime behavior on the tablet. No APK was installed and
no benchmark was executed in Phase 00.

---

## 10. Dependencies

| Dependency | Version | Situation |
|---|---|---|
| Kotlin | 1.9.24 | Pinned; not upgraded |
| Android Gradle Plugin | 8.5.2 | Pinned; not upgraded |
| Gradle Wrapper | 8.7 | Preserved |
| AndroidX Core KTX | 1.13.1 | Pinned |
| AndroidX AppCompat | 1.7.0 | Pinned |
| AndroidX Media3 ExoPlayer | 1.8.0 | Pinned; Phase 06A H265 AP support |
| AndroidX Media3 ExoPlayer RTSP | 1.8.0 | Pinned; Phase 06A H265 AP support |

The Phase 01C review records applicability and mitigations for Gradle,
Kotlin Gradle Plugin and Guava. Gradle and the plugin are build-time
components. Guava is present in the APK and reachability of its affected
deserialization path remains undetermined. Dependency versions stay pinned.
[Advisory review](DEPENDENCIES.md#investigação-dirigida-da-fase-01c).

---

## 11. Known functional gaps

- H.265 works with the Phase 01D conformant fixture, but the historical real
  camera endpoint remains unexplained and unproven.
- 2x H.264 720p6 was VALIDATED in a 30-minute untouched soak; 4x720p6 was
  validated with a memory caveat (PSS peak 43.3 MiB, 66.1 °C).
- 6x H.264 360p6 was FUNCTIONAL in a 30-minute soak but is not recommended for
  continuous operation because of PSS growth and 67.3 °C. 6x720p6 remains the
  maximum observed in 10 minutes, without a 30-minute soak.
- E06 real client Wi-Fi loss remains BLOCKED; E07 H.265 real remains NOT TESTED.
- Basic, Digest and authenticated reconnect passed the 01C device fixtures.
  RTSPS remains unavailable and is blocked before connecting.
- The single-stream `MainActivity` playback/watchdog path was exercised in
  Phase 01E using the isolated `phase01e` package, with synthetic Basic
  credentials and controlled origin recovery. The main app's stored URL and
  credentials were not overwritten.
- Activity recreation through a configuration change was executed in Phase 01E
  with a temporary font-scale change, restored afterwards. Players were
  released without duplicates; the grid does not auto-resume.
- Client connectivity loss (T13/E06) remains blocked: the tablet and the test
  workstation do not have a bidirectional isolated Wi-Fi path, and the test
  transport uses USB `adb reverse`.
- URL field can keep focus and the IME can cover part of the grid after
  connecting.
- No standalone camera list, named cameras, persistent grids or automatic
  rotation yet; the current app accepts URL lists per session.
- No managed mode, server, web interface or MediaMTX integration.
- No Android TV support yet.
- No M3U export yet.
- Privacy Mode remains a product requirement; the current FLAG_SECURE and
  no-snapshot controls are implemented, not the complete specification.
- The official release key exists under owner custody, the public certificate is
  pinned, and the first signed APK was homologated. The official APK remains
  pending merge/publication authorization.
- Residual homologation gaps: H.265 individual and individual audio were partial;
  splash and portrait/landscape were not revalidated; direct LAN/VPN was not
  available (USB/HTTPS tunnel used).
- Permanent failures keep retrying at the 30 s backoff cap; there is no
  terminal failure state for generic transport errors. Authentication,
  authorization and unsupported codec/decoder failures now have terminal
  handling; profile recovery is bounded by cooldown.
- Alpha.3A and Alpha.3B were validated by JVM/build tests and by Standalone
  physical tests with local synthetic fixtures on the authorized debug package.
  Alpha.3B added 12-camera selection, 1/2/4/6/9/12 layouts, a 6-player active
  limit with pagination, fullscreen, orientation layouts, optional statistics
  and background maximize restore. Managed physical mode, real-camera H.265,
  real Wi-Fi/VPN loss, 10/20/30-min cooldown, 9/12 simultaneous decoding and
  long-duration soaks remain for Alpha.3D. The official Alpha.2 package was not
  modified.
- H.265 software fallback is reported but not blocked; Main10, real cameras and
  relays remain unproven. The Annex B fixture passed; a MediaMTX-relayed x265
  synthetic stream lost references in the independent host decoder as well.

---

## 12. Pending decisions

- integration review of the `0.1.0-alpha.3` Alpha.3B candidate (physical
  Standalone tests passed with synthetic fixtures); Alpha.3C/D/E/F remain
  planned;
- Managed physical homologation with an authorized manual login, 10/20/30-min
  cooldown progression and real-camera H.265 before Alpha.3D;
- owner signature and physical homologation of the preserved `0.1.0-alpha.2`
  candidate;
- execution of the CI workflows on a compatible runner and review of any
  compatibility failure;
- offline ceremony for the official Server Ed25519 release key;
- release distribution authorization (GitHub Releases and public repository);
- fresh Standalone registration and managed device re-registration on the new
  package (the official `0.1.0-alpha.1` is already installed and homologated);
- Phase 07G production update mechanism (not started);
- independent security audit before public direct-APK distribution; Google
  developer verification is not a project blocker and will not be performed
  (no account, fee, Play Store or package registration), although device policy
  may still require the Android advanced installation flow;
- Privacy Mode full behavior;
- M3U format and authentication;
- MediaMTX version;
- supported camera count per device class.

---

## 13. Phase 01B device verification

Phase 01B was approved with caveats on 25/11/2026 and integrated into
`develop` in PR #2 (`b36c4b6`). The approval covers the Android fix `1b9bc25` and the documentation
and homologation commit `f2b09e5`, based on `a7b345c`.

The audit ran on the reference Android tablet with the release-test APK installed in
place. Test sources were temporary H.264 RTSP servers bound to loopback and
reached through USB `adb reverse`; no production camera or infrastructure was
used.

Classification: **11 functional tests passed, 1 partial (T12) and 1 blocked
(T13)**. Unit tests: **23 passed, 0 failed, 0 skipped**. Five recovery cycles
and ten maximize/restore cycles completed. The 10 minute soak had no
interaction, errors or reconnections, with 0 dropped frames on C1 and 2 on C2.
The installed APK SHA-256 is
`6a00f53a8d5bfd998bf6745a0efdece63026480882957c28d3470ff2b93cb47b`.
No infrastructure was changed.

### Build and artifacts

| Item | Debug | Release-test |
|---|---:|---:|
| Bytes | 13,134,311 | 1,577,569 |
| SHA-256 | `8360e8267217e1340455fdfc9d61332407a3e556b5eecef94900cb7b22d616ba` | `6a00f53a8d5bfd998bf6745a0efdece63026480882957c28d3470ff2b93cb47b` |
| Version | `0.1.0-alpha.2` / 2 | `0.1.0-alpha.2` / 2 |
| Signature | Android Debug | Android Debug |

Unit tests: 23 executed, 23 passed, 0 failures, 0 skipped. Lint: 0 errors and
73 warnings in online mode (the four extra warnings versus the offline Phase
01A run are `GradleDependency`). The installed `base.apk` hash matched the
release-test artifact. `firstInstallTime` was preserved.

### Functional results

| Area | Result |
|---|---|
| One H.264 720p stream | Passed; hardware `c2.allwinner.avc.decoder`; first frame 328–571 ms |
| Two H.264 streams | Passed; independent players, watchdogs and backoff |
| Unavailable endpoint | Passed; `ConnectException`; backoff 2/4/8/16 s |
| Silent TCP listener | Passed; 30 s initial timeout; no false first frame |
| Working stream interrupted | Passed; `ended` or `no-new-frames`; automatic recovery |
| Slot independence | Passed; the healthy slot did not reconnect during five failure cycles |
| Backoff progression | 2/4/8/16/30 s observed; reset after 30 s stable |
| Five recovery cycles | Passed; no crash, duplicate player or PSS growth |
| Ten maximize/restore cycles | Passed; selected player preserved; PSS 30,204 → 30,011 kB |
| Lifecycle and pending reconnect | Passed; players released and pending callback cancelled |
| Configuration-change recreation | Not executed (would require changing system settings) |
| Client connectivity loss | Not tested; no isolated safe method |

### Ten minute soak

Two H.264 720p 6 FPS streams, 600 s, no intentional interaction:

| Metric | Value |
|---|---:|
| CPU mean / peak | 33.62% / 47.14% |
| PSS start / end / max | 26,525 / 28,503 / 29,528 kB |
| CPU temperature start / end / max | 50.4 / 52.0 / 53.4 °C |
| GPU temperature start / end / max | 51.3 / 51.4 / 51.9 °C |
| Frames rendered / dropped | 3,721 / 0 (slot 1), 3,716 / 2 (slot 2) |
| Reconnections / errors | 0 / 0 |

The PSS difference over the soak was +1,978 kB with fluctuations in both
directions; it is not evidence of a continuous leak. The measured CPU was above
the historical values while temperatures were lower; the sources and method
differ from the historical benchmark, so no regression is declared. The full
matrix, including the blocked and partial tests, is in the
[Phase 01B audit](../audits/PHASE-01B-PLAYBACK-RECOVERY.md).

## 14. Phase 01C approval

The review confirmed 33 JVM tests and 17 device scenarios passed. The two
TLS scenarios were blocked by the current playback engine. The release-test
installed during homologation had SHA-256
`281f27cc4760511e08eabb422df957127ea8f4bd6cb44876c00d4d6663bb0fb6`.
The TEE result applies to the isolated test key. The level of the main APK's
key remains unmeasured. The Phase 01B APK is retained for authorized internal
recovery because it can restore global credential reuse.
[Phase 01C security report](../security/PHASE-01C-RTSP-SECURITY.md).

## 15. Phase 01D performance execution

Phase 01D ran on the reference Android tablet with the Phase 01C release-test APK
(1,602,189 bytes, SHA-256 `281f27cc...`). The final rebuilt APK has the same
size and all 357 APK entries identical, was installed in place and confirmed
with 4x720p6, 6x720p6 and one 6-camera restore cycle (SHA-256 `b1a790ec...`).
The APKs are **not binary-identical**; the difference is in the
signature/packaging block. The full resolution/FPS/H.265 matrix was not repeated
on the final APK. No production code, dependency, identity, version or signing
key was changed. The 01C APK was preserved and application data was not
cleared.

The controlled matrix used local synthetic fixtures: H.264 Main 8-bit at
360p, 480p, 720p and 1080p, 6 to 25 FPS, RTP/TCP, and H.265 Main 8-bit through
a validated local RTSP fixture. Full methodology, tables and limitations are in
[PERFORMANCE.md](PERFORMANCE.md). The tested-device matrix is in
[DEVICES.md](../compatibility/DEVICES.md).

### H.264 capacity

CPU is normalized to one core: 100% = one core. The reference Android tablet has four cores, so
100% of one core equals 25% of the nominal aggregate capacity. This is an
arithmetic conversion, not real CPU availability or total system usage;
decoders, drivers, frequency and temperature can limit capacity independently.

| Streams | CPU mean / peak (one core) | PSS mean | CPU temp max | Drops / reconnections | Result |
|---:|---:|---:|---:|---:|---|
| 1x 720p6 | 18.53% / 34.45% | 24.2 MiB | 47.8 °C | 0 / 0 | Functionally tested |
| 2x 720p6 | 27.17% / 36.39% (r1) | 25.0 MiB | 48.9 °C | 0 / 0 | Validated in 3x120 s |
| 3x 720p6 | 53.02% / 73.89% | 28.3 MiB | 55.8 °C | 0 / 0 | Functional; above CPU target |
| 4x 720p6 | 59.13% / 82.49% | 31.1 MiB | 58.2 °C | 0 / 0 (120 s); 2 / 0 (10 min) | Validated: 120 s + 10 min soak |
| 6x 720p6 | 84.41% / 104.85% | 32.1 MiB | 66.3 °C | 0 / 0 (120 s); 13 / 0 (10 min) | Functional: maximum observed/tested, not a physical limit |
| 4x 360p6 | 49.86% / 69.14% | 29.3 MiB | 55.2 °C | 0 / 0 | Functional; substream |
| 6x 360p6 | 63.76% / 78.40% | 29.6 MiB | 60.2 °C | 2 / 0 | Functional short; candidate after 30 min soak |

The four-camera 10-minute soak measured 55.84% mean CPU, 80.21% peak, 62.7 °C
maximum CPU temperature, 2 dropped frames, 0 reconnections and thermal status 0.
The six-camera soak measured 81.79% mean CPU, 70.1 °C maximum, 13 dropped
frames, 0 reconnections and PSS rising from 31.4 to 37.5 MiB; it is classified
as FUNCTIONAL (maximum observed and tested), not a physical limit and not the
sustained recommendation. The PSS rise is not a proven leak. Six 360p6 streams
are functional in the short test and a candidate for continuous operation only
after the 30-minute soak in Phase 01E. Nine and twelve local streams were not
tested.

### Resolution, FPS and H.265

- One 1080p6 stream used 19.94% mean CPU, versus 18.53% for 720p6 and 17.00%
  for 360p6. At 6 FPS, resolution had a modest CPU cost in this range.
- One 720p stream at 15 FPS used 24.93%; at 25 FPS, 30.87%. FPS had more impact
  than resolution in the tested range.
- H.265 Main 8-bit worked through the validated local RTSP fixture on
  `c2.allwinner.hevc.decoder`: 854x480 and 1280x720 at 6 FPS, first frame in
  950 ms and 829 ms. A grid of 3x H.264 720p6 + 1x H.265 720p6 ran for 120 s
  with 0 drops, 0 errors and 0 reconnections.
- The historical H.265 camera failure was not reproduced and its cause remains
  unproven. The Phase 01D result does not declare all H.265 cameras compatible.

### Grid restore

Maximize/restore cycles re-create released slots without the 700 ms initial
stagger. Four cameras stayed within 71–86% CPU peak during restore; six cameras
peaked at 104–127% of one core. All slots returned, with no allocation failure,
crash or ANR. No scheduling change was made in this phase because no functional
failure was demonstrated. The decision and measurements are in
[PERFORMANCE.md](PERFORMANCE.md#9-restauração-da-grade).

### Approval record

Phase 01D was approved with caveats on 25/11/2026: 33 JVM tests passed, lint
reported 0 errors and 74 warnings, four 720p6 cameras were validated in the
short test and the 10-minute soak, six cameras remain the maximum observed and
tested, H.265 worked with the Main 8-bit fixtures, and no application code,
dependency, identity, signature or infrastructure changed. The dependency
advisories and residual risks remain recorded in `DEPENDENCIES.md`.

### Security and tests

The 33 JVM tests remained green. No credential, crypto, URL policy, watchdog
timing, buffer, signing or dependency change was made. The Phase 01C
S01–S19 matrix was not repeated because no affected production code changed.
The 30-minute soaks, single-screen playback and Activity recreation were
completed in Phase 01E. Real client Wi-Fi loss remains blocked and H.265 with
a real camera remains not tested.


## 16. Phase 01E final validation

Phase 01E completed with caveats on 25/11/2026, pending human review.

- E01: 2x720p6, 1,799.3 s untouched; 32.42% CPU mean; 4 drops/22,265 cumulative frames; 0 errors/reconnections; 53.8 °C; VALIDATED.
- E02: 4x720p6, 1,801.0 s untouched; 51.84% CPU mean; 5 drops/44,600 cumulative frames; 0 errors/reconnections; 66.1 °C; VALIDATED with a memory caveat (PSS 30.9 → 36.1 MiB, peak 43.3 MiB).
- E03: 6x360p6, 1,799.6 s untouched; 60.31% CPU mean; 16 drops/66,861 cumulative frames; 0 errors/reconnections; 67.3 °C; FUNCTIONAL, not recommended for continuous operation because PSS rose to 44.5 MiB (peak 51.7) without a demonstrated plateau. Post-stop PSS fell to 29.3 MiB; no leak was proven.
- E04: individual screen passed in the isolated `phase01e` package with synthetic Basic credentials; first frame 1,577 ms; controlled origin interruption recovered after 2 s and 4 s backoff; KEEP_SCREEN_ON cleared after stop; no credential material in logs.
- E05: Activity recreation passed with players released and no duplicates; font scale was restored from 1.10 to 1.15. The grid does not auto-resume; that is a Phase 02 product requirement.
- E06: real client Wi-Fi loss remains BLOCKED; there was no bidirectional isolated network path, and `adb reverse` is USB/loopback.
- E07: H.265 with a real camera remains NOT TESTED because no authorized origin was available.
- E08: 33 JVM tests passed; targeted Basic auth and log inspection passed; Phase 01C controls were preserved.
- E09: after stop, PSS fell from 28.1 to 23.9 MiB in 30 s and KEEP_SCREEN_ON was absent.
- E10: 2 and 4 camera maximize/restore cycles passed with zero drops/errors; peaks were 48.9–52.9% and 66.5–69.8% of one core. Six-camera restore was not run because of battery and the E03 memory finding.

Frame counters include the 60 s warm-up and initial connection; drop rates use `dropped / rendered`. Durations 1,799–1,801 s carry the documented ±1 s tolerance. The final build is the same release-test `b1a790ec...`; 33 tests and 0 lint errors/74 warnings remain. Phase 01 was closed when PR #5 was merged into `develop`.

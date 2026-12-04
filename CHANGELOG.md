# Changelog

All notable changes to LiveDock are documented in this file. The project does not
yet publish stable releases.

Historical entries below use the product name and technical identifiers that
were current at the time. CamDeck was renamed to LiveDock in Phase 07B; the
technical identity was migrated in Phase 07C and the Android package identity in
Phase 07E. Remaining `camdeck` values are limited to the historical Android
package, legacy server AAD read support, historical log sanitization, old
snapshot cleanup, migration tooling and historical evidence.

> **Publication note.** This is a historical changelog. Private hostnames,
> addresses, repository URLs, absolute paths and account data have been
> generalized or removed. Some entries mention the original development
> environment; they are not installation instructions. See the
> [publication privacy audit](docs/development/PUBLICATION-PRIVACY-AUDIT.md).

## [Unreleased]

## [0.1.0-beta.2] - 2026-12-04

Beta release. Server, Web and Android report `0.1.0-beta.2`; Android
VersionCode is 5. Native profile only: Server and native bundles for Linux
AMD64/ARM64, SBOMs, signed Android APK, release manifest and checksums.

- Added playback profiles of 2, 4, 6, 9 and 12 concurrent players and optional
  page rotation to Web and Android. Existing installations default to six.
- Made the Web monitor installable with local branding and optional Screen
  Wake Lock. Authentication and playback remain online and same-origin.
- Added managed native HLS over HTTPS and persisted playback protocol policy.
- Added Android Wallmount, local PIN recovery through the Android screen
  credential, and optional Android screen pinning. Android VersionCode is 5.
- Simplified device version labels and clarified pending Gateway revocations.
- Web/PWA drag-and-drop now swaps positions directly in either direction and
  keeps the sidebar, grid, pagination, rotation and saved order aligned.
- Added Web image-fit modes: full image by default, conservative automatic
  crop and fill with an explicit edge-cropping warning.
- Fixed fullscreen exit focus/selection cleanup and aligned all info icons.
- Polished Android settings with selected-tab indicators, rotation shortcuts,
  six-dot drag handles, dedicated Help/About pages, expandable technical
  details and version labels without VersionCode in common views.
- Fixed Wallmount PIN feedback and latency, made a correct PIN open the
  requested action immediately, and added optional Android screen pinning when
  Wallmount activates. Layout and orientation moved to their own grid menu,
  leaving grid settings for monitoring preferences.
- Made the Web playback section collapsible, replaced the protocol dropdown
  with exclusive radio choices, and hid the rotation interval until rotation is
  enabled.
- Reworked Wallmount PIN verification to use a non-exportable Android Keystore
  HMAC key, preserving and migrating existing PBKDF2 records. Added a
  configurable in-memory unlock window (always, 30 s, 1 min, 5 min), manual
  re-lock, and separate PIN/screen-pinning settings.
- Consolidated private temporary-branch checks into PR CI and retained the
  required integration and distribution checks.

## [0.1.0-beta.1] - 2026-12-01

First official Beta. Distribution starts from an independent history: the tree
is exported from a reviewed `develop` commit through `ci/distribution-policy.json`
and does not descend from the private development history. The private
development repository remains the integration point; publication uses only the
sanitized export.

Release identity:

- Server, Web and Android report `0.1.0-beta.1`.
- Android versionCode is 4. The only official artifact in the
  `app.livedock.android` identity before this release is `0.1.0-alpha.1`
  (versionCode 1). The preserved unsigned candidates used versionCode 2 and 3.
- Native profile: Linux AMD64/ARM64 Server, native bundles, release verifier,
  bootstrap installer, media watchdog, MediaMTX `1.21.4`, unsigned Android
  release APK, SBOMs, release manifest and SHA-256 checksums.
- No Docker image or GHCR package is part of this release.

Signing and publication are manual maintainer operations. The Android APK and
the release manifest are signed offline with the existing official keys, and an
unsigned artifact is never distributed as a release.

### Release preparation

- Report the distribution pipeline test as explicitly skipped on an already
  exported tree. The exporter requires every policy exclusion to exist in its
  source, which is true for the private history and false for a sanitized
  export, so the test now distinguishes "not applicable" from "regression".
- Generalize a private development hostname that two historical audit reports
  still carried.

### System requirements and compatibility

- Add concise English and Brazilian Portuguese system requirements and sizing
  guidance, linked from both READMEs. Measured evidence remains in the phase
  reports.
- Record the Alpha.3F Linux AMD64 sample in the homologation document. No
  product, installer, workflow, dependency or VersionCode changed.

### Alpha.3F native bootstrap

- Add `livedock-install` for clean Debian and Ubuntu systemd installations,
  with preflight, authenticated offline input and explicit official HTTPS
  release selection on Linux AMD64 and ARM64.
- Prepare an independently authenticated bootstrap directory for distributors.
  Reuse protected native staging, the deployment lock, service checks and
  maintenance commands. Document the first administrator through an SSH
  loopback tunnel or a trusted HTTPS reverse proxy.
- Print the first-access tunnel, the setup token location and the essential
  maintenance commands after a successful activation.
- Require the declared official state at the publication gate and cover the
  accepted and rejected manifest cases.
- Share canonical publication metadata rules between promotion, the boundary
  gate and the installer. Official releases require the authorized public
  repository, an explicit stable or Beta channel and matching tag, URL,
  version, source and RFC 3339 authorization.
- Sanitize the maintenance wrapper environment before resolving external
  commands and reject a hardlinked verification library.
- Build with the Go toolchain pinned in `ci/tool-versions.env`; a mismatched
  local toolchain fails instead of silently changing the build.
- Document protected bootstrap placement, the exact first-access commands and
  the effective port exposure checks.
- Add a reproducible clean Linux AMD64 homologation plan. It was not executed
  in this activity.
- Require an RFC 3339 `publication.authorized_at` when promoting an official
  release, matching the installer's authorization check.
- Preflight the core utilities used before staging in the native bootstrap.

### Distribution boundary review 39E

- Reject candidate references whose version segment does not match the artifact
  and manifest version; a nominal Beta ref cannot build an Alpha artifact.

- Bind candidate provenance to a real local candidate ref, matching HEAD and
  clean worktree. Simulated `build_ref` values are rejected.
- Require an explicit build-ref check in distribution manifest creation.
- Pin the trusted export policy by SHA-256 in the boundary gate.
- Require the GitHub publication validation to run from `refs/heads/main`.
- Harden export extraction against symlinks, submodules, Git LFS, path
  traversal, duplicate paths and case collisions.
- Reject stale-main candidates and candidate policy tampering in local tests.
- Build the sanitized tree in an isolated repository and verify the manifest
  commit belongs to that repository, not to the private development history.

### Distribution boundary 39D

- Add `ci/distribution-policy.json` and a deterministic exporter that reads a
  committed tree, applies explicit exclusions and transformations, preserves
  executable modes and writes an external inventory report.
- Add a fail-closed boundary gate for root ancestry, merge rejection, previous
  `main`, private-history intersection, all-commit path and secret scans,
  official tags, export inventory and manifest metadata.
- Use immutable `release/candidates/<version>/attempt-NN` refs and promote the
  approved SHA to `main` by initial creation or fast-forward. No merge commit is
  introduced.
- Distinguish `source.ref=refs/heads/main` from the actual `source.build_ref`.
- Adapt Gitea context, candidate assembly, workflow policy and GitHub
  publication checks for the independent distribution history.
- Remove the hardcoded Android VersionCode 2 from the signing helper; the
  manifest and candidate now define the expected code.
- Add local tests for deterministic export, rejected candidates, retry, initial
  promotion, fast-forward, bundle filtering, Gitleaks, private ancestry and
  boundary rejection.
- `main`, official tags, BETA.1 and Release Manager changes remain disabled.

### Alpha.3E.2 native lifecycle

- Package the watchdog, apply path, root helper and drop-ins with the Server
  and MediaMTX for Linux AMD64/ARM64. Sign and verify the existing release
  manifest; stage bounded files before verification and extraction.
- Add native update and backup commands, supervised startup, an interrupted
  deployment journal, private SQLite/APK checkpoints and APK quarantine.
- Keep the current database, trust and containment on binary rollback. A
  restore that cannot prove authorization continuity keeps both services
  offline for review.
- Fix symlink replacement and checkpoint directory copying on the DEV
  coreutils implementation, and retain the original rollback predecessor
  after recovery of an interrupted update.
- Before a divergent restore, create and verify a checkpoint of the
  current state. Offline recovery accepts only the checkpoint bound to
  the restore journal.
- Record a verified safety checkpoint before every restore journal. Accept
  `verified` and `offline-review` recovery records so an interrupted safe
  restore remains recoverable without manual journal deletion.
- See [validation and pending gates](docs/audits/ALPHA-03E2-NATIVE-LIFECYCLE.md).
  No Android source, signing identity, installed APK or VersionCode changed.

### Alpha.3E.1 operational security

- Persist media revocation scopes with the authorization changes in SQLite
  schema 9. Separate critical access changes from routine Web/device
  credential scope so logout or expiry cannot stop all media. Confirm session
  absence before clearing a scope.
- Add the native `livedock-watchdog`: read-only SQLite supervision, a fixed
  root stop helper, a persistent containment marker and a MediaMTX start guard.
  A critical unconfirmed scope triggers global containment after 30 s by
  default. The block survives Server and host restart and requires manual
  resume.
- Report Control API, pending-scope and watchdog containment state on the
  administrator Gateway panel. A stale or corrupt watchdog status is never
  shown as operational.
- Homologate A-I DEV scenarios: no-revocation outage, short outage, prolonged
  containment, partial API failure, Server stop, watchdog restart, host reboot,
  selective manual resume, corrupt/missing state, WHEP and routine logout.
- Document that 30 s is not a universal delivery bound, that a device holder
  can force one global stop during an existing API outage and that the
  watchdog is not yet part of the signed installer. No BETA.1 release is
  approved.
- Security review correction: the root helper now owns the authoritative
  containment marker/lock; the unprivileged watchdog cannot clear a confirmed
  block. Resume starts and verifies both the watchdog service and apply path.
  DEV revalidated containment, unprivileged lock denial and recovery.

### Alpha.3D.2 performance measurements

- Measured DEV WebRTC: SUB 5.76 decoded FPS, MAIN 14.40 FPS; zero loss, one
  0.27 s MAIN freeze in 29 s. The 6 FPS SUB source is the dominant plausible
  cause of the reported frame-by-frame perception; focused-window presentation
  and Frigate/NVR comparison remain pending.
- Teclast P80T with two authorized cameras: 65.7 MB PSS, 180.3 MB RSS,
  49 threads, ~1% app CPU, 44-49 °C. Larger Android matrices were not executed.
- DEV Server/MediaMTX sampled under one viewer: Server 40.9 MB RSS/9 threads/
  0.3% CPU; MediaMTX 61.4 MB RSS/9 threads/0.2% CPU.
- DEV WHEP revocation closed the disposable MediaMTX session in <=279 ms; HLS
  playlist access returned 403 in 22 ms, and the other camera/session stayed
  valid. Two WHEP readers shared one MediaMTX SUB path source (`readers=2`).
- A 30-minute 2-player Android sample stayed stable: PSS 71.0->71.3 MB, RSS
  187.3->188.5 MB, threads 49->57, temperature ~48 C; the two streams were
  one 720p6 and one 480p6, not 2x720p6. Ten background cycles returned PSS to
  68.7 MB.
- RTSP Managed was authenticated with a Basic-auth harness; revocation closed
  the live session immediately and reconnect returned 401. A valid 155-second
  two-player WebRTC sample showed 5.9/6.0 FPS with zero loss. A ~22 s Control API
  outage kept existing RTSP media alive until recovery (0.95 s close after API
  return) while refusing new connections. A full focused 10-minute Web run is
  still invalid due to visibility loss/player recreation.
- Physical token renewal with a 5-minute disposable access TTL succeeded via
  `POST /api/v1/devices/token`, preserving session and catalog. Media revocation
  in MediaMTX remains a pre-production blocker.
- First `main` publication is planned as BETA.1, not Alpha.

### Alpha.3D.1 security and residual regressions

- Alpha.3C closed with `8f217415` (PR #7). Alpha.3D is split into security and
  regressions, performance, compatibility, and long-duration recovery.
- APK uploads verify administrator access, CSRF and the origin confirmation
  before writing the file. Bounded multipart parsing, shared validation slots
  and storage reservations cover concurrent and partially received uploads.
- ZIP directory and binary manifest sizes and structure are checked before
  handing data to `archive/zip` and `androidbinary`. Download integrity
  remains fail-closed and hashes the full APK for every authorized request.
- Accounts in the Android update history cannot be deleted. Administrators can
  disable them without losing publication records or audit attribution.
- The monitor stops polling after a confirmed monitor-wide 403 without logging
  the user out. Camera permission changes revoke only the affected streams.
  Audio probing no longer restarts after each `playing` event.
- Android scopes cached update recommendations and active operations to the
  Managed origin and shares only verified APKs through `FileProvider`.
  Temporary Server or network failures during revalidation do not delete a
  verified APK or permit installation without confirmation.
- Web audio no longer treats a muted WebRTC track as available audio. SUB
  streams offer MAIN/HLS, and activating audio was validated as audible on DEV.
  Device update states are derived from VersionCode and compatibility, with
  distinct no-release, development, superior, revoked and no-telemetry states.
- Maintainer debug APK rebuilt with the original debug signer
  (`88fe1128…`), installed in place with `adb install -r` after authorization.
  A disposable v1→v2 update completed through the platform installer on physical
  hardware, preserving session, catalog and selection. Revocation and inventory
  update were confirmed. Authenticated DEV Web regression remains pending.

See the [Alpha.3D.1 report](docs/audits/ALPHA-03D1-SECURITY-STABILITY.md) for the
validation and deployment status.

### Final Alpha.3C review corrections

- Android update screen now obtains a fresh Managed session for check, download
  and pre-install revalidation instead of reusing the session captured when the
  screen opened.
- A transient network/authentication failure during install preparation no
  longer deletes an already verified APK or reports it as a local verification
  failure.
- The optional update check no longer clears the managed session, catalog and
  saved camera selection on a lost refresh; normal catalog sync remains the
  authority.
- Update IDs are restricted to filename-safe characters.
- Published/withdrawn APK versions can no longer be deleted, only archived; this
  preserves their VersionCode and prevents identity reuse through the unique
  constraint.
- Web navigation backdrop is again a full-viewport sibling of the header, so
  tapping outside closes the menu and dims the page.
- Mobile critical errors use a compact visible alert while the status element
  remains an accessible live region; search Escape, volume resize and PiP
  exclusivity state were corrected.
- Added Android tests for optional-check state preservation and safe IDs.
  Final Android result: 146 JVM tests, 0 lint errors, 88 warnings.

### Final mobile monitor visual cleanup

- Reduced the Câmeras pill to a 36 px visual height inside a 44 px interactive
  target, with 13 px text, a 17 px camera icon, a 19 px counter, a 12 px chevron
  and smaller horizontal padding.
- Moved the mobile live-status line out of visual flow while keeping it as an
  sr-only live region; pagination, error, unavailability and recovery messages
  remain visible.
- Increased the lighter Estatísticas, Volume and Tela cheia icons to 23 px while
  preserving 44×44 targets and active states.
- Hid AO VIVO/WEBRTC/HLS badges in mobile player headers; the camera name,
  connection dot, contextual controls, statistics protocol and HLS audio note
  remain. Desktop keeps the approved badges and status line.
- Freed 24 px of vertical monitor space without changing the grid or stream
  aspect policy. Deployed as `0.1.0-alpha.3.8-alpha3c`.

### Web selector simplification and bulk selection

- Reduced the camera selector to name, checkbox and selection state. Removed
  technical paths, active-camera badges, duplicate counters, layout/WebRTC/HLS
  explanations and permanent privacy text from the main presentation.
- Moved protocol, connection indicators, privacy summary and necessary technical
  notes into a collapsed **Configurações avançadas** section.
- Added **Selecionar todas**, **Selecionar exibidas** (when a search is active)
  and **Limpar seleção**. Bulk changes are applied once, preserve existing order,
  append in catalog order, and do not rebuild players per checkbox.
- Removed the fixed 12-camera Web selection limit. The full authorized catalog
  can be selected while the active player limit remains 6 and hidden pages keep
  no players or media sessions.
- Persisted and restored the current page alongside layout and selection.
- Replaced the square mobile selector button with a green horizontal Câmeras
  pill carrying the selected count; Estatísticas, Volume and Tela cheia now use
  lighter 44 px icon controls.
- Added harness coverage for 2, 12, 16, 30, 50 and 100 cameras. With 100 selected,
  layout 2 opened 2 players and layout 12 opened 6; no hidden-page media requests
  were made. Deployed the final revision to the authorized DEV environment as
  `0.1.0-alpha.3.7-alpha3c`.

### Web Mobile refinement (Alpha.3C)

- Added a shared responsive header and off-canvas navigation with the user's
  authorized pages, icons, current-page state, focus trapping/restoration,
  Escape/backdrop closing and no interruption to active monitoring.
- Reworked the monitor for small screens: compact 44×44 icon controls, a separate
  status line, a volume popover with percentage and focus return, and icon-based
  maximize/PiP/audio controls while keeping MAIN/SUB textual and the desktop
  labels/slider.
- Rebuilt the camera selector as a scrollable off-canvas with fixed header and
  footer, safe-area/dynamic viewport sizing, name search that does not start
  players, authorized/visible/selected counters, empty state and an initial
  12-selection limit, later removed in the following refinement. The full
  authorized catalog remains listed and pagination still limits the grid to 6
  active players.
- Made administrative pages responsive without document-level horizontal
  overflow; wide tables scroll inside their own container, `/devices` keeps row
  separators and right-aligned actions, and `/updates` shows its responsibility
  notice once in the interface language.
- Replaced the footer text with `Operação local · sem telemetria externa` and
  documented the English equivalent.
- Deployed that revision to the authorized DEV environment as
  `0.1.0-alpha.3.6-alpha3c` after a validated checkpoint, preserving schema 7,
  users, cameras, streams, devices, sessions, update configuration and MediaMTX.
  Real DEV playback remained 2/2 WebRTC (1280×720 and 704×480) while the Mobile
  menu and selector were exercised.
- Added synthetic catalog tests for 2, 16, 30, 50 and 100 cameras and Chrome
  viewport checks from 320 to 1920 px, portrait and landscape. Go tests total 121
  (1 conditional skip), JavaScript selector/pagination tests pass, and no Android
  source or package was changed.

### Web footer attribution

- Replaced the Web footer protocol signature with the project attribution
  `Projeto por Vitor Faustino · GitHub · Apache-2.0`, linking to the planned
  public repository. Removed the duplicate Apache-2.0 suffix from the Server
  version label.

### Documentation backlog

- Registered the pre-publication task to rewrite the README as a commercial
  product presentation (problem, centralized stream benefits, origin traffic and
  camera load, privacy, external-service independence, shared origin profiles,
  simplicity) with comparative diagrams and English/Portuguese versions. The
  README was not rewritten in this activity.

### Alpha.3C Android updates through the LiveDock Server

- Added private Android APK distribution through the LiveDock Server. The Server
  checks ZIP structure, binary manifest, configured package, VersionName,
  VersionCode, minSdk/targetSdk, debuggable/testOnly flags and SHA-256. It does
  not verify the APK signature or authenticate a certificate; the administrator
  confirms responsibility for the origin, and the Android app/installer verify
  signature identity. AAB, split APKs, debug builds, malformed archives and
  oversized files are rejected. The Server never signs APKs and does not hold the
  Android release key.
- Added a private content-addressed APK store under
  `LIVEDOCK_UPDATES_DIR` (default `/var/lib/livedock/updates`), with 0700/0600
  permissions, 128 MiB per-file default, 2 GiB aggregate default, streamed
  temporary uploads, atomic moves, free-space checks, path-traversal protection
  and stale-upload cleanup. SQLite stores metadata only.
- Added SQLite migration 6 and the simplifying migration 7: update channels,
  APK metadata, one recommendation per channel, administrative audit, declared
  device version/SDK/update-state fields, removal of the obsolete certificate
  column and a precise metadata summary. Existing devices and rows are
  preserved.
- Added draft/publish/withdraw/archive states. Publication revalidates the stored
  file and requires a strictly higher VersionCode. Withdrawal blocks new
  downloads without uninstalling the app.
- Added Bearer-authenticated device endpoints for update discovery, version
  reporting and APK download with Range support, plus administrator JSON
  endpoints. Every request rechecks device revocation, token expiry, user state
  and publication. Tokens are never accepted in query strings or logged.
- Added the `/updates` administrative panel with upload, mandatory origin
  responsibility confirmation, permanent bilingual warning, metadata summary,
  notes, publish/withdraw/archive/delete confirmations, device counts and audit
  history. The `/devices` page now shows installed version, Android version and
  update state when reported.
- Added the Android update screen, discreet indicators, 24-hour foreground check
  with backoff, HTTPS-only private download with progress/cancellation, and
  independent SHA-256/package/version and installed-app signature-identity
  validation before opening the official Package Installer through
  `FileProvider`. The installer performs the final signature validation. A
  Server-provided certificate is neither required nor trusted. Standalone mode
  explains that managed distribution is unavailable; older Servers are treated
  as unsupported, not as an invalid session.
- Deployed the simplified Server only to the authorized DEV environment as
  `0.1.0-alpha.3.7-alpha3c`, migrating SQLite schema 5 to 7 while preserving
  users, cameras, sources, devices, sessions and settings. Health, login,
  monitor WebRTC, `/logs`, `/devices` and `/updates` were validated; the existing
  proxy accepted a 1.86 MB fixture upload without configuration changes.
- Homologated the disposable physical update flow with a non-debuggable v1/v2
  package, unique package/key, isolated HTTPS Server, Managed login, representative
  standalone data, upload/publish, discovery, download, SHA-256/package/signature
  validation, manual installer confirmation, v2 launch, data/session preservation
  and server inventory update. The fixture was removed; official/debug packages
  and official update homologation remain untouched/pending.
- Added English and Portuguese architecture, API, installation/backup and
  threat-model documentation, structural fixtures and the
  Alpha.3C report. The official `0.1.0-alpha.1` APK was inspected structurally
  and by `apksigner`; no official update was installed, signed or deployed, and
  no push/PR/merge was performed.

### Alpha.3B final review and integration

- Reviewed the complete Alpha.3B change set against `develop`: no critical, high
  or medium blocker was found. The low-severity items are recorded in the
  technical report, including the non-terminal Web `403` handling and the
  non-reproducible debug APK checksum.
- Confirmed that the Android and Web playback limits are independent six-player
  defaults (`MAX_SIMULTANEOUS_PLAYERS` and `WEB_ACTIVE_LIMIT`) and that layouts
  9/12 paginate instead of opening extra decoders.
- Corrected the stale default Server build version: `server/scripts/build.sh`
  now defaults to the planned `0.1.0-alpha.3`, and the README records that
  `0.1.0-alpha.3.1`/`.2`/`.3` are development revisions, not releases.
- Re-ran the Android JVM tests (138, 0 failures), lint (0 errors, 81 warnings),
  both APK variants, instrumentation, Go tests including `-race`, vet, gofmt,
  JavaScript/pagination checks, context/secrets/script/workflow/tool-version/
  release-policy/compose policies, the dependency audit (no vulnerabilities) and
  Gitleaks (no new findings).
- Pushed `agents/alpha-03b-interface` and opened the authorized pull request to
  `develop`. The merge remains subject to explicit maintainer approval.

### Alpha.3B Android interface, layouts and fullscreen

- Modernized the Standalone, managed Server, individual and grid screens around
  a compact dark interface that gives video priority to the camera image.
- The app opens the managed Server section directly when a session exists,
  reusing the session and cached catalog. Without a managed session it keeps
  the Standalone list; Standalone remains reachable from the Server screen.
- The Standalone list uses an overflow row menu, a visible selection count and a
  prominent **Abrir grade** action. Camera selection now accepts up to 12
  cameras.
- The managed Server screen adds connection state, synchronization progress,
  explicit offline/cached and error states, a prominent **Abrir grade** action,
  password visibility and About.
- The grid removes the permanent diagnostic terminal and adds a compact top bar,
  a bottom page bar, an overflow menu and an optional statistics panel.
  Secondary actions are refresh, stop, grid settings, statistics, volume and
  About.
- Removed the full-width per-camera scrim/label band that appeared under each
  camera. Names/states now use a compact 10 dp label only when visible, the audio
  control is a small corner icon, no opaque strip spans the cell width, and the
  duplicated master audio button was removed from the bottom bar.
- Fullscreen now uses the image as the primary surface: the top bar, bottom bar,
  statistics and cell labels are hidden after the transient timeout; only the
  small audio icon of the currently audible camera remains. The bottom bar is
  also hidden when there is no pagination or statistics to show.
- The permanent volume SeekBar was removed from the grid and individual toolbars.
  Volume is adjusted through a temporary **Volume** dialog in the overflow menu;
  this does not change Android global volume and keeps the exclusive per-camera
  audio policy.
- Touch is now unambiguous: one tap toggles the fullscreen controls (and the
  individual toolbar); double tap maximizes or restores a camera. The old
  full-screen reveal layer was removed so a double tap reaches the camera.
- The individual screen also supports tap-to-show/hide of its top bar without
  restarting playback.
- Added layouts of 1, 2, 4, 6, 9 and 12 positions. Visual capacity is separate
  from the active player count: at most 6 players run simultaneously. Layouts 9
  and 12 show all positions but paginate at most 6 active cameras; inactive
  pages release their players and empty positions are explicit. The 12 layout is
  not a claim of 12 simultaneous decoders.
- Horizontal and vertical layouts persist independently. Orientation can be
  automatic, portrait or landscape; video aspect ratio is preserved by default
  with an explicit crop option. Orientation changes reflow the grid without
  recreating active players.
- Added immersive fullscreen: Android system bars and the toolbar are hidden,
  a tap temporarily reveals controls and Back exits fullscreen before leaving
  the grid. Fullscreen remains distinct from maximizing one camera and does not
  block Home, Recents or system settings.
- Added persistent grid preferences for layouts, orientation, names, connection
  indicators, statistics, fullscreen-on-open and fit/crop. Preferences are
  separate from credentials and reusable by the future Kiosk Mode.
- Statistics are off by default and show profile, state, codec, resolution, FPS,
  dropped frames and reconnects without URLs or credentials. Audio actions now
  use speaker icons while preserving the Alpha.3A MAIN/SUB/audio policy.
- Maximized state is restored after background/resume only when playback was not
  explicitly stopped and the camera remains authorized. Explicit stop and
  revocation do not restart playback.
- Reorganized the Standalone camera form into cards with mandatory/optional
  labels, grouped MAIN/SUB fields, validation, password visibility and a primary
  save action. Credential storage, aliases and AAD values were not changed.
- Added an **Sobre** dialog/link with a short app summary, version, author
  `Vitor Faustino`, Apache-2.0 license and the authorized planned GitHub link
  `https://github.com/vitorgfaustino/livedock`.
- Standardized rectangular surfaces and buttons on a soft 10 dp corner radius:
  cards, inputs, primary actions, dialogs, statistics panels, status tags and
  video overlay controls. The managed login card is now vertically centered in
  portrait and landscape while remaining scrollable when the keyboard or a
  small screen reduces the viewport.
- Stop now restores the normal grid geometry when invoked from a maximized
  camera and handles partial pages without indexing empty positions; restored
  pages and maximized cameras are resolved by camera key rather than a stale
  page-local index.
- Prepared preferences and launch extras for the future Kiosk/Launcher phase
  without adding a launcher, boot receiver, Device Admin or Lock Task Mode.
- Validation: 114 JVM tests, 0 failures/errors; lint 0 errors and 81 warnings;
  debug and unsigned release builds. Standalone instrumentation passed 7 of 8
  scenarios; 1 was skipped because it requires the historical isolated package.
  Credential and managed instrumentation passed. On the authorized debug
  package with local synthetic H.264/AAC fixtures: 12 selected cameras,
  1/2/4/6/9/12 layouts, 6 active players per page, portrait/landscape,
  fullscreen, maximize/restore, background restore, stop/update, audio, stats,
  About, fit/crop and form validation passed. Managed physical login remains
  blocked by the absence of authorized credentials. A short 6x640x360@6 sample
  measured about 106% of one CPU core, PSS 73.5 MiB and a 63.3 °C
  `cpu_thermal_zone` sample; it is not a soak.
  See [the Alpha.3B report](docs/audits/ALPHA-03B-ANDROID-UX.md) and
  [grid preferences](docs/android/GRID-PREFERENCES.md).

### Alpha.3B final Web UX adjustments

- Replaced typographic pagination chevrons with centered 24x24 SVG icons, kept
  56 px touch targets, increased side margins to 14 px and preserved the
  graphite/green/active/disabled/fullscreen behavior.
- Restored double-click/double-tap maximize on the video (the listener was
  absent), with page preservation, SUB→MAIN→SUB, a de-duplication guard and no
  effect on controls. The explicit Maximizar button remains.
- Grouped the `/logs` auto-refresh checkbox and Atualizar button, aligned the
  44 px pair, reduced the checkbox label to 13.6 px and preserved natural
  wrapping at smaller widths.
- Deployed the final development build `0.1.0-alpha.3.3` with health, assets,
  SQLite and Android compatibility checks. Rollback checkpoints remain.

### Alpha.3B development deployment and Web homologation

- Deployed the current development build only to the authorized native
  development environment, with a consistent SQLite/config/master-key/binary
  checkpoint and native rollback checkpoints. Production and non-authorized
  containers were not touched.
- Verified services, health, HTTPS, static assets, SQLite integrity and the
  preservation of users, cameras, sources, devices and permissions.
- Integrated Web homologation found and fixed an audio-probe blocker: with
  statistics off, the probe depended on the statistics poll and left the audio
  action disabled. A one-shot probe timer was added and deployed as development
  hotfix `0.1.0-alpha.3.1`.
- Validated live WebRTC/HLS, SUB/MAIN, maximizing/restoring, pagination,
  statistics, audio, PiP, and authenticated `/logs` filters/auto-refresh.
  Fullscreen API and real-touch swipe remain for manual visual confirmation.
- The Android session and auto-open remained compatible after the Server update.

### Alpha.3B Android and Web player refinement

- Diagnosed the tablet's app internet failure as a residual global HTTP proxy to
  a loopback port with no listener. The proxy was cleared with approval after
  recording rollback values; direct DNS/HTTPS and the LiveDock session then
  worked. No HomeLab, VPN, firewall or server configuration was changed.
- The Android pagination arrows now use a more opaque graphite background,
  LiveDock-green chevrons and outline, a green pressed ripple and a clear
  disabled state, keeping 56 dp touch areas.
- Added horizontal swipe pagination in normal and fullscreen modes, including
  with controls hidden, with 64 dp/velocity/edge/cooldown guards and one page
  change per gesture.
- The per-camera connection dot remains visible in fullscreen when indicators
  are enabled; the individual bar received an equivalent discrete dot.
- Statistics now cap their width to the screen, stay above interactive controls
  and no longer intercept gestures.
- Managed auto-open now recovers autonomously when the default network returns,
  using a debounced ConnectivityManager callback plus the existing periodic
  sync, without requiring Atualizar.
- The Web monitor keeps the full selection and paginates it (Web active limit
  six for 9/12; selection up to 12), with 56 px arrows, `N de M`, swipe,
  focused keyboard navigation, transient fullscreen controls, indicator dots and
  an indicators preference. Hidden pages release WHEP/HLS/video sessions, audio
  and callbacks; PiP blocks page changes until it ends. Page and manual
  MAIN/SUB state are not persisted.

### Alpha.3B complementary interface, streams and navigation

- Fixed managed auto-open after closing the task from Recents. The shortcut is
  now task-scoped and requires the launcher to be the task root, so a resident
  process no longer blocks a new utilization session; a launcher resume keeps
  the existing screen and players. Offline keeps the intent pending and opens
  the grid after the next successful live synchronization.
- Added distinct Standalone and Servidor headers with camera/server icons,
  host/account details and the existing connection state.
- Added a temporary MAIN/SUB control to layout 1, maximized and individual
  views in the APP and to layout 1/maximized tiles in the Web monitor. It shows
  the effective profile, is never persisted, resets on page/camera/mode change
  and supports the existing audio fallback/return-to-SUB policy.
- Moved statistics to a compact top-end panel so they no longer cover the audio
  control or intercept video gestures. Pagination now uses 56 dp side arrows and
  an `N de M` indicator, with players released on page changes.
- Scoped the managed selection by SHA-256 of server/user/device; an unscoped
  legacy selection is discarded rather than assigned to the first identity.
  Catalog `unauthorized`/`invalid_token` now retries one legitimate refresh
  before logout, and expired cached playback grants cannot be reused offline.
- The Web `/logs` filter keeps the refresh button and auto-refresh checkbox
  inline with the filters on wide screens and wraps on narrow screens.

### Alpha.3B complementary UX, persistence and startup

- Camera selection now uses the whole row in both Standalone and managed
  modes. Tapping the row or the 48 dp checkbox toggles selection; the separate
  **Abrir** button (play icon + label) is the only action that opens an
  individual camera. Selected rows use a subtle LiveDock-green fill with
  breathing room and no outline or side bar.
- Default grid preferences are now: open in fullscreen **on**, camera names
  **off**, statistics **off**, connection indicators **on**, aspect **FIT** and
  auto-open grid **on**. Explicitly stored user values are preserved.
- The managed grid selection is bound to a SHA-256 scope of server, username
  and device ID, so a selection is never reused by another identity. The
  pre-update selection is migrated once to the current identity. Standalone
  keeps its own selection and both preserve the chosen order.
- On catalog changes, unavailable or unauthorized cameras are removed from the
  effective selection without substituting other cameras and without opening
  an empty grid.
- Added **Abrir grade ao iniciar o aplicativo** (default on, managed priority).
  The cold start validates the session and live catalog before restoring the
  selection, respects the fullscreen preference, preserves the session during
  temporary offline failures and opens the Server section when no valid
  selection exists. It runs once per process, does not reopen after a voluntary
  exit or a foreground resume, and never uses a cached catalog as authorization.
- Managed session persistence is hardened: only explicit revocation or
  definitive refresh expiry clear local state; unknown or temporary
  authentication failures preserve the encrypted session for retry. Refresh is
  serialized and rotated tokens are persisted. The previous re-login during
  Alpha.3B validation was caused by test data clearing and package replacement,
  not by an in-place update.
- The web `/logs` filter keeps the refresh button and the auto-refresh checkbox
  inline with the filter fields on wide screens and wraps on narrow screens.

### Alpha.3A playback, MAIN/SUB, audio and recovery

- Added a pure playback profile policy shared by individual playback and every
  grid slot. The policy keeps the desired profile, the effective profile, a
  temporary fallback and the audio intent as separate state.
- Individual playback prefers MAIN and falls back to SUB on transport or codec
  failure; the grid prefers SUB and uses MAIN only when needed or as a
  justified fallback. A temporary fallback is never persisted as the new
  preference.
- The preferred profile is retried after 30 s of stable fallback playback. A
  failed recovery returns immediately to the known-good profile and blocks a
  new attempt for 5, 10, 20 and 30 minutes. This avoids profile oscillation.
- Transport failures keep the existing 2/4/8/16/30 s backoff. Grid attempts are
  spread by up to 1.5 s per slot so a network loss does not open six RTSP
  sessions in the same tick.
- Authentication (401) and authorization (403) are never retried as transport
  and never trigger a MAIN/SUB fallback. A managed 401 may refresh the catalog
  once to renew a legitimate playback credential; a 403 is terminal. Decoder
  and unsupported-format failures still try the alternate profile once before
  stopping with a clear message.
- Confirmed device revocation, disabled user, removed permission or disabled
  camera stops playback immediately and blocks in-flight reloads; the alternate
  profile is not used to bypass the denial. Temporary service failures (5xx,
  timeout) remain transport failures.
- Grid audio remains on SUB when SUB exposes a compatible track, moves to MAIN
  only when necessary, and returns to SUB on mute when the change was
  audio-driven. Individual playback keeps MAIN and reports "Sem áudio" instead
  of silently changing the video profile.
- At most one grid slot has audio active. Muting, stopping, maximizing another
  slot, revocation and backgrounding release the audio player without residual
  audio.
- Added a per-player callback token. Callbacks from released players are
  ignored, preventing duplicate players, stale state and audio changes after a
  profile switch.
- Backgrounding now releases decoders and keeps the desired session; returning
  to the foreground reloads the catalog/credentials and resumes playback. No
  stream plays hidden in the background.
- Maximize and restore now switch the individual/grid mode, release unused
  players and restore the mosaic with the same 700 ms stagger used at startup.
- H.265 is identified from the RTP format, decoder and software fallback are
  logged, and unsupported decoder/format errors use the alternate profile once
  before a comprehensible terminal message. No software decoder, FFmpeg or
  transcoding was added.
- Accessibility: audio actions expose "Habilitar áudio"/"Desabilitar áudio";
  the technical "Áudio MAIN" label was removed from the interface.
- Bumped Android to `0.1.0-alpha.3` (versionCode 3). Debug remains
  `app.livedock.android.debug` with label `LiveDock Dev`; the release build is
  unsigned. The official Alpha.1 and preserved Alpha.2 artifacts were not
  touched.
- The maintainer approved Alpha.3A with documented caveats; it was integrated in
  `develop` by merge `071d639` (PR #5). Alpha.3B implements the Android
  interface/fullscreen/configurable layouts; Alpha.3C (APK update through the
  Server), Alpha.3D (performance/final regression), Alpha.3E (Server
  install/update/rollback), Alpha.3F (final internal homologation), Alpha.4A
  (Kiosk/Launcher) and Alpha.4B (low-performance devices) are planned and were
  not implemented.
- Validation: 103 JVM tests, 0 failures/errors; lint 0 errors and 102 warnings;
  debug and unsigned release builds; identity, release policy, workflows,
  scripts, tool versions and Gitleaks passed. Go 1.26.11 tests, vet and
  govulncheck passed (no vulnerabilities). The authorized debug package was
  physically tested with local synthetic fixtures: H.264/H.265 individual and
  grid, MAIN/SUB, audio, fallback/recovery, maximize, background/resume,
  release, FLAG_SECURE and physical 401/403 terminal handling passed. Managed
  physical mode and 10/20/30-min cooldown progression remain pending. See
  [the Alpha.3A report](docs/audits/ALPHA-03A-PLAYBACK.md).

### Phase 07F CI/CD, login recovery and Android 0.1.0-alpha.2

- Added encrypted PKCS#8 Ed25519 signing support. The signer prompts for the
  key password on the terminal, keeps the decrypted key only in memory, validates
  the raw public-key fingerprint against the registered pin before signing, and
  never writes a decrypted key to disk. Encrypted PKCS#8 parsing uses
  `github.com/youmark/pkcs8` (MIT, pure Go); no cryptographic primitive is
  implemented by LiveDock.
- Added self-hosted CI workflows for pull requests, authorized development branches
  and manual candidate builds. They run Go tests, race tests, vet, gofmt, JVM
  tests, Android lint, debug and unsigned release builds, JavaScript and vendor
  hash checks, color-token validation, Android icon safe-zone checks, Gitleaks,
  govulncheck, dependency inventory, actionlint and shell validation. All tools
  and actions are pinned; workflows use no secrets and cannot publish.
- Added a manual candidate workflow that builds Server AMD64/ARM64 binaries,
  native bundles with install/update/rollback/uninstall wrappers, verified
  MediaMTX 1.21.4, CycloneDX SBOMs, licenses and SHA-256; the Android debug APK,
  the unsigned release APK, SBOM and metadata; local AMD64/ARM64 Docker images,
  Compose validation and hardening checks. It assembles an unsigned
  `release-manifest.json` in state `release-candidate` and never publishes.
- Added a deterministic release manifest schema and state machine
  (`release-candidate` -> `signed-artifact` -> `homologated-artifact` ->
  `official-release`) with commit/version/architecture/size/SHA-256,
  dependency inventory, Android identity, SBOM references, homologation state
  and promotion history. `promote-release.py` refuses changed artifacts,
  skipped states, unsigned-to-signed identity mismatches and differing
  homologation hashes.
- Added independent Server artifact authenticity: detached Ed25519 signatures
  over the exact manifest, a static offline Go verifier, a public-key trust
  store, a fingerprint pin, revocation and rotation documentation. Evaluated
  Minisign, Sigstore/cosign keyless and OpenSSL alternatives. No official Server
  key was generated; the trust store is empty and official install/update fail
  closed. All signature, promotion and installer tests used disposable keys.
- Added `livedock-verify-release`, `livedock-sign-release` and the local
  interactive `livedock-admin` tool. The admin tool reads passwords from a
  terminal without echo, never accepts them in arguments/environment/files and
  revokes web sessions in the same transaction.
- Added signed native release-set wrappers (`install-release.sh`,
  `update-release.sh`, `rollback-release.sh`, `uninstall-release.sh`). The
  lifecycle engine refuses install/upgrade unless the wrapper marks the set as
  verified; `LIVEDOCK_ALLOW_UNSIGNED_BUNDLE=1` is the explicit development-only
  bypass. First install uses the reviewed public key pin; updates use
  `/etc/livedock/trust/`.
- Investigated the owner-reported administrator login failure without resetting
  the password. SQLite integrity is `ok`; the original account is one active
  administrator with valid Argon2id parameters; the service uses
  `/var/lib/livedock/livedock.db`; no trigger/view anomaly or duplicate/disabled
  account was found. The hash is unchanged across all available backups from
  00:55 onward. The account record was updated at 00:05:13Z, before the earliest
  available backup. Authentication code and dependencies did not change between
  Phases 07B, 07C and 07E. The evidence is consistent with a credential
  mismatch, not a code regression; no password was requested, printed or reset.
- Fixed the Web login error layout: the alert now renders inside the auth card,
  below the subtitle and above the username field, with `role="alert"` and
  `aria-live="assertive"`, without horizontal shift. Validated at 360, 390, 768,
  1280 and 1920 px for normal login, invalid password, invalid user and
  validation states.
- Fixed the Android launcher icon safe zone. Adaptive foreground content is
  52–53 dp of the 108 dp canvas, inside the 66 × 66 dp safe area and the 72 dp
  circular mask; the farthest point is at most about 35.4 dp from the center.
  Added per-density legacy round icons and Android 13+ monochrome layers, and
  rescaled the splash. The Web branding assets were preserved. The reference Android tablet
  launcher showed the official `LiveDock`, the legacy `LiveDock` and the debug
  `LiveDock Dev` without clipping the debug icon.
- Bumped Android to `0.1.0-alpha.2` (versionCode 2). The debug label is
  `LiveDock Dev`; the official label remains `LiveDock`. The new unsigned
  release APK is 1.827.332 bytes with SHA-256
  `2757f12f05cfbbb7dd404d0b3508c7722a06fc5403ea8f2f47ef91554915e8df`.
  The official `0.1.0-alpha.1` APK, certificate and homologation record were
  preserved byte-for-byte; no official Keystore or backup was accessed and no
  new APK was signed.
- Added GitHub Release and GHCR publication workflows, manual-only and gated by
  protected environments, which validate the signed manifest, certificate,
  homologation hash, commit ancestry and intake checksum and publish only the
  already-homologated assets. They do not build or sign the APK. No GitHub
  repository, tag, release, environment or GHCR image was created or activated.
- Updated the CI/CD strategy, release pipeline, manifest, Server authenticity,
  GitHub publication, environments, installation, build, signing, roadmap,
  security and current-status documentation. Production update belongs to Phase
  07G and was not started.
- Validation: Go tests, `go test -race`, `go vet`, gofmt, 70 JVM tests, lint,
  debug and unsigned release builds, package/version/label checks, icon mask
  previews, login viewport screenshots, 18 color tokens, 20 WCAG AA pairs,
  Gitleaks (0 leaks), govulncheck with Go 1.26.11 (no vulnerabilities),
  actionlint, shellcheck and `git diff --check`. The Gitea Runner execution,
  authorized push, PR #3 and final candidate are recorded in the Phase 07F
  final homologation section below. No merge, official release, tag or
  publication was performed.

### Phase 07F final homologation

- Published branch `agents/phase-07f-ci-cd` and opened PR #3
  (`https://github.com/your-org/livedock/pulls/3`) to `develop`; no merge
  was performed. A branch-specific protection exception allows only
  `.gitea/workflows/**` and `.github/workflows/**`; `.gitattributes`, force-push
  rules and every other branch protection remain unchanged. The exception must
  be removed at phase closure.
- The global `gitea-runner` accepted `ubuntu-latest`. CI run 106 on commit
  `7aecb49` passed 6/6 jobs in about 13 min: policy, Go tests/race/vet/gofmt,
  Android JVM/lint/debug/release, Web checks, Gitleaks/govulncheck/signing tests
  and Compose. The documentation commit `f6b33fc` also passed 6/6 in runs 108
  (push) and 109 (pull request). The candidate run 107 passed policy, Server
  and Android; Docker
  failed because the job container has no Docker daemon, and assemble was
  skipped. The exact `act_runner` socket/daemon configuration is documented in
  the audit; it was not modified.
- The Runner Android APK is byte-identical to the local unsigned candidate:
  `2757f12f05cfbbb7dd404d0b3508c7722a06fc5403ea8f2f47ef91554915e8df`.
  The Runner Server AMD64 binary is byte-identical to the deployed one:
  `aff95c09a44899d8b3bd6353adfb509eb753952e71212e448fa473001356fe83`.
  A complete 36-file candidate was assembled with the Runner Android/Server
  artifacts and local Docker, manifest SHA-256
  `f32fc0ce046e7f5e0df1838262f7b6d0dcf415507566e4b4dbb8f82187df70c7`, and
  preserved in ignored `artifacts/runner-candidate/`.
- Added and tested `scripts/release/sign-and-upload.sh` with a disposable
  RSA 4096 JKS and a mock Gitea API: signing v3, fingerprint check,
  `signed-artifact` promotion, private candidate release upload, no-overwrite
  rule and post-upload SHA-256 verification. No official Keystore was accessed
  and no official APK was signed.
- Corrected the first-install trust bootstrap: the Server public key, key id and
  fingerprint must come from an independent channel; a key, pin or verifier
  from inside the release set is rejected. Added explicit rotation,
  `--rotate-trust`, downgrade rejection and tests for simultaneous key/manifest
  replacement, tampered binaries, revocation and fail-closed behavior.
- Prepared `livedock-dev` administrative recovery: consistent SQLite backup at
  `/var/backups/livedock/manual/<timestamp>/` (integrity `ok`,
  root-only), `livedock-admin` hash
  `eb12fe2a4a8b6ca705115ba4fda932ccb40e3f61355607c9579f7b1332cea428`, and
  documented session/device/token impact. No password was verified or reset.
- Deployed the Web login correction to `livedock-dev` as
  `0.1.0-alpha.2-07f.1`, checkpoint `checkpoint.BUISEYJi`. Health, login,
  monitor redirect, static assets, HTTPS via the existing reverse proxy hostname, DB
  integrity and camera/device counts passed; invalid login renders the alert
  inside the card. reverse proxy/DNS/firewall/VPN were not changed. The existing HTTPS
  hostname still uses the legacy environment name.
- Corrected the Android distribution policy: no Google developer registration,
  no fee, no Play Store and no package registration; direct signed APK is the
  channel. Device verification may require the Android advanced flow and is a
  device/OS limitation, not a project release blocker. Independent audit remains
  the public-distribution gate.
- Added the `native` distribution profile (`candidate-native.yml`,
  `assemble-candidate.sh --profile native`, `create-manifest.py --profile`,
  `--subset native`). A native candidate contains Server + Android and no
  `docker/`; a full candidate keeps the Docker job and fails explicitly when
  the daemon is unavailable. Manifests now declare
  `distribution.profile`/`includes_docker`.
- Preserved the Runner Alpha.2 APK in a native set:
  `artifacts/runner-candidate-native/`, 31 files, commit `7aecb49`, APK
  `2757f12f...`, native manifest `32b0ae12...`. The APK bytes are unchanged;
  only the manifest hash differs because it now carries the profile field.
- Decided not to expose the host Docker socket to shared Runner job containers
  and not to change the global `act_runner` configuration. Docker/GHCR
  automation remains a future activity; the native profile is the priority.
- Re-ran only the failed Android job of run 111 (`run_attempt=2`); it passed.
  The original failure was a transient Gradle daemon JVM crash
  (`hs_err_pid442.log`), not a code or test regression.
- Documented the definitive owner procedure for signing the preserved Alpha.2
  native set and uploading it to the self-hosted Git service candidate release, plus the
  complete manual Ed25519 key ceremony under
  `$HOME/livedock-signing/Server/` with encrypted backup, recovery test,
  manifest signing and independent verification. No official key or APK was
  generated or signed.
- Status: native CI/CD and Android pipeline homologated; awaiting official
  Android/Server signatures and physical Alpha.2 homologation. No merge,
  release, tag or GitHub/GHCR publication.

### Phase 07E Android identity and release signing

- Adopted `app.livedock.android` as the definitive applicationId and namespace
  and moved the Kotlin sources to `app/livedock/android`. The visible name
  remains `LiveDock`; the new package uses versionName `0.1.0-alpha.1` and
  versionCode `1` because it has no previous public distribution.
- Renamed the Android database to `livedock_standalone.db`, preferences to
  `livedock`, `livedock_credentials`, `livedock_credentials_by_source_v1`,
  `livedock_managed_v1` and `livedock_managed_selection_v1`, Keystore aliases to
  `livedock_rtsp_credentials_by_source_v1`, `livedock_standalone_catalog_v1` and
  `livedock_managed_v1`, AAD strings to `livedock:standalone:*` and
  `livedock:managed:*`, and the source hash domain to
  `livedock:standalone:rtsp:v1`.
- Removed active `net.homepanellite.app`, `homepanel` and `camdeck` identifiers
  from the new Android app. The historical `net.homepanellite.app` package and
  its private data are left intact and isolated by the Android sandbox. No
  cross-package migration or direct Keystore access was implemented.
- Added a separate debug identity `app.livedock.android.debug` with versionName
  suffix `-debug` and the Android debug key. The Gradle release variant is
  minified and **unsigned**; there is no debug-key fallback for release.
- Reviewed managed authentication persistence. Cached catalogs now preserve
  MAIN/SUB streams, the managed `User-Agent` version is `0.1.0-alpha.1`,
  recoverable auth outcomes (`token_expired`, `rate_limited`, `https_required`)
  no longer end the session or stop playback, and unknown/temporary failures do
  not clear local state. The encrypted session still restores after process
  recreation, renews and persists rotating tokens, keeps the cached catalog
  offline, preserves the camera selection, and clears local state only on
  voluntary disconnect, revocation and definitive expiry.
- Added `scripts/release/sign-release.sh` (zipalign + interactive apksigner),
  `scripts/release/verify-release.sh` (signature v2/v3, certificate, package,
  version, label, launcher and non-debuggable checks),
  `scripts/release/package-release.sh` (SBOM, metadata and SHA256SUMS) and
  `scripts/release/generate-metadata.py`.
- Documented the official key parameters (`livedock-release.jks`, JKS, RSA 4096,
  alias `livedock-release`, ~50 years, owner custody), key generation,
  certificate export, SHA-256 fingerprint, encrypted independent backups,
  recovery testing and password manager storage. No private key was generated.
- Pinned the expected release certificate fingerprint. The owner generated the
  official Keystore; the public certificate was validated and versioned at
  `docs/release/livedock-release-cert.pem` with SHA-256
  `5c67a3f015fce6adc8a93cb6277f562382e3f08b6e8d827d01d750c10ecca656`.
  The certificate fingerprint
  `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b`
  (RSA 4096, valid until 2076-11-13) is fixed in
  `docs/release/android-release-cert.sha256`.
- Hardened release verification: `sign-release.sh`, `verify-release.sh` and
  `package-release.sh` require the official pin; the verifier also checks the
  pinned public certificate, RSA 4096, validity, zipalign and APK signature
  v2/v3; `sign-release.sh` removes its output if the signing key does not match
  the pin. No private key was accessed and no APK was signed.
- Formalized the `livedock-dev` development/homologation environment and the
  not-yet-deployed `livedock` production environment. Production updates will
  use GitHub Releases with administrator authorization, authenticity and
  integrity checks, backup, healthcheck, rollback and planned Stable/Beta
  channels, implemented only in Phase 07F.
- Documented independent distribution without Google Play or an Android
  Developer Console account, including ADB installation, unknown-source
  installation, advanced verification flow limitations, package/version/OS
  restrictions and no circumvention of Android protections.
- Documented future consent-based updates through the LiveDock Server with
  HTTPS, package and signature matching, increasing versionCode, SHA-256,
  cryptographic validation, Stable/Beta channels and no silent or forced
  installation. The update system was not implemented.
- Validation: 70 JVM tests passed with 0 failures/errors, including 13 new
  managed-session tests; the real-store instrumentation suite was compiled but
  not executed without an authorized device install. Lint reported 0 errors and
  105 warnings; debug and unsigned release builds succeeded. The unsigned
  release APK is `livedock-app-0.1.0-alpha.1-release-unsigned.apk`, 1,815,427
  bytes, SHA-256
  `7a4ee82b32511fa3c194959af5bf19fed57523fbed1363ad3b56a9d1aef8b210`.
  The final manifest has package `app.livedock.android`, versionCode `1`,
  versionName `0.1.0-alpha.1`, label `LiveDock`, no signature and no
  `debuggable`. The official certificate was validated (RSA 4096, valid until
  2076-11-13, fingerprint
  `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b`) and
  pinned; pipeline negative tests for missing pin, divergent pin, debug
  certificate and unsigned APK passed. Go tests, 18 color tokens, 20 WCAG AA
  pairs and `git diff --check` passed. Gitleaks v8.30.1 (`go run`, no global
  install) scanned the tree and found 0 leaks; files larger than 5 MB, including
  APKs, DEX and the R8 mapping, were skipped by the size limit.
- The owner signed the first official APK with the pinned key. The signed
  artifact is `livedock-app-0.1.0-alpha.1-release.apk`, 1.858.498 bytes,
  SHA-256 `5ec0454005c20c25c6f748c85072afdb11c3dd30e6e79b37d1214d9eae9fd87d`,
  APK Signature Scheme v3, certificate `ce48ca35...`. The installed copy on the
  reference Android tablet is byte-identical to the artifact.
- Physical homologation on the reference Android tablet passed for managed login,
  session/catalog persistence after force-stop and Android reboot, Access Token
  renewal, Refresh Token rotation, cached catalog after Server restart,
  administrative revocation, voluntary disconnect, H.264/H.265 grid SUB,
  H.265 MAIN 4K maximized, audio MAIN, mute/return to SUB, reader release,
  Standalone/Managed isolation and FLAG_SECURE. H.265 individual, individual
  audio, splash and portrait/landscape were partial; direct LAN/VPN was blocked
  because the tablet had no active network, so a reversible USB/HTTPS tunnel was
  used. The temporary Server setting and test accounts/devices were removed.
- Documented the definitive CI/CD strategy in
  `docs/development/CI-CD-STRATEGY.md`: Gitea/Gitea Runner development,
  unsigned APK release, owner-only signing, controlled transfer, GitHub Actions
  validation/publication, independent cryptographic authentication for Server
  artifacts, production updates via GitHub Releases, Stable/Beta channels and
  end-to-end traceability. No workflow, runner, GHCR image or production
  environment was created.
- No old app was uninstalled, no Server or infrastructure was left changed, and
  no APK/GitHub/GHCR publication or merge was performed. The Phase 07E branch
  and PR await human review and merge.

### Phase 07D LiveDock repository migration

- Transferred only the consolidated `develop` history from `your-org/livedock-legacy` to
  the official private `your-org/livedock` repository. Source and destination
  share commit `4b7159c`, tree `bf354631...` and 85 commits.
- Did not publish `main`, `beta`, old `agents/*` branches, tags or
  `archive/phase-00-original-history`. The CamDeck remote and PRs #1–#17 remain
  intact.
- Audited the full reachable history with Gitleaks and path/content checks. Only
  three documentation placeholders were reported; no real credentials, private
  keys, private IPs, SSIDs, MACs, build artifacts or signing files were found.
- Created and verified two Git Bundle backups outside the repositories: a
  develop-only bundle and a private full-history bundle. Both were checksummed
  and the develop bundle recovery was tested.
- Reproduced the CamDeck branch protections in LiveDock, set `develop` as the
  default branch and compared all six rules field by field. The `develop` rule
  was temporarily removed for the first push into the empty repository and
  immediately recreated with the same fields.
- Prepared the definitive checkout at `$HOME/src/livedock`: `origin`
  points only to LiveDock, `develop` tracks `origin/develop`, `origin/HEAD`
  points to `develop`, there is no local `main` or archive ref, and `git fsck`
  passes.
- Updated README, AI-START, AGENTS, ROADMAP, CONTRIBUTING, CURRENT-STATUS,
  LIVEDOCK-MIGRATION and Android references. The Android identity migration
  previously planned as 07D was renumbered to Phase 07E.
- Validation in the new checkout: `git fsck`, `git diff --check`,
  `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./...`,
  57 JVM tests, Android debug build, 18 color-token mappings, 20 WCAG AA pairs
  and Gitleaks clean on the new tree.
- Published only `agents/phase-07d-repository-migration` and opened PR #1 for
  `develop`; no merge was performed.

### Phase 07C LiveDock technical identity
### Phase 07C LiveDock technical identity

- Adopted `github.com/livedock/livedock/server` as the Go module. The future
  GitHub owner is provisional; no external repository was created.
- Renamed the Server entry point to `cmd/livedock-server`, the binary to
  `livedock-server`, the unit to `livedock-server.service`, the service account
  to `livedock`, and the installed directories to `/opt/livedock`,
  `/etc/livedock`, `/var/lib/livedock`, `/var/log/livedock` and
  `/var/backups/livedock`.
- Replaced `CAMDECK_*` with `LIVEDOCK_*`, `camdeck_session`/`camdeck_csrf` with
  `livedock_session`/`livedock_csrf`, and `X-CamDeck-API-Version` with
  `X-LiveDock-API-Version`. API routes, JSON fields, status codes, permissions
  and the media proxy contract are unchanged.
- Migrated managed MediaMTX paths from `camdeck-<id>`/`camdeck-<id>-sub` to
  `livedock-<id>`/`livedock-<id>-sub`. The reconciler now owns only the LiveDock
  prefix and still ignores unmanaged paths.
- New source ciphertext uses `livedock:v1:source:`. `OpenSource` keeps a
  read-only fallback to the legacy CamDeck AAD so migrated credentials remain
  decryptable. The migration command verifies every stored stream credential.
- Renamed Web local storage keys to `livedock.monitor.v1.*` and
  `livedock.cameras.view.v1.*`, the internal event to `livedock:view-change` and
  the diagnostic global to `window.__livedock`. Existing Web sessions are
  invalidated by the cookie rename; the user signs in again. Legacy snapshot
  keys with `camdeck.cameras.snapshots.` are still removed. No image storage was
  reintroduced.
- Updated the managed Android client tests to the new gateway path fixtures. The
  applicationId, namespace, version, debug signature, database, preferences,
  Keystore aliases and AAD values were preserved for the later Android identity phase (now Phase 07E).
- Renamed Docker images and containers to `livedock-server` and
  `livedock-mediamtx`, and Compose variables to `LIVEDOCK_*`. Hardening,
  non-root execution, read-only filesystems and state persistence are unchanged.
- Added `deploy/migrate-legacy.sh` and a one-time
  `livedock-server --migrate-legacy-identity` mode. The migration stops the old
  unit, checkpoints state, copies it to the LiveDock paths, renames the SQLite
  database, rewrites camera paths, checks SQLite integrity before and after,
  verifies RTSP credential decryption, restarts MediaMTX with an empty dynamic
  path set, starts the new unit and supports explicit rollback.
- Added CycloneDX 1.5 `SBOM.cdx.json` to each architecture bundle.
- Updated README, AI-START, AGENTS, ROADMAP, Server/Web/Gateway/Android
  documentation and the migration record. Historical audits, old CHANGELOG
  entries, old hashes and screenshots keep their original CamDeck references.
- Validation: `go test ./...`, `go test -race ./...`, `go vet ./...` and
  `gofmt -l .` passed; 57 JVM tests passed with 0 failures/errors; Android lint
  reported 0 errors and 109 warnings; release APK built with label `LiveDock`,
  package/version/signature preserved; JavaScript syntax and 18 color-token
  mappings/20 WCAG AA pairs passed; Gitleaks found no leaks in the current tree.
- Native clean install passed on Debian 13 AMD64 and ARM64. Upgrade, rollback and
  uninstall passed with checkpoints. Migration and rollback passed on a cloned
  Debian 13 AMD64 development installation with a real 07A database: 1 camera,
  2 streams decrypted, SQLite `ok`, paths rewritten to `livedock-<id>`, old state
  and master key preserved.
- Docker Compose smoke passed on a Linux host: both containers healthy, Server
  health `200`, LiveDock image/container names, no active CamDeck names, no GHCR
  publication.
- Artifacts: Server AMD64 `6e6963ab...` (15,040,674 bytes), ARM64
  `46035df9...` (14,155,938 bytes); APK `af1beef5...` (1,822,583 bytes);
  AMD64 bundle `13aa98d6...`; ARM64 bundle `c7ba4f89...`. Full hashes are in
  `docs/audits/PHASE-07C-TECHNICAL-IDENTITY.md`.
- Homologation on the development installation: consistent pre-migration
  backup, verified AMD64 bundle, checkpoint, 1 user / 2 cameras / 4 streams /
  1 device / 1 session preserved, SQLite `ok`, 4 stream credentials decrypted,
  4 `livedock-*` gateway paths and 0 `camdeck-*`. Old state and master key were
  preserved for rollback.
- HTTPS login, Web session, monitor, API, device header/catalog/revocation, HLS
  MAIN/SUB, WebRTC/WHEP, RTSP MAIN/SUB, logs and forced log rotation validated.
- The Phase 07C APK was installed in place on the reference Android tablet with package,
  version, `firstInstallTime` and debug signature preserved. Individual MAIN,
  grid SUB, AAC audio on MAIN, mute, return to SUB and MAIN release were
  validated with real cameras. `FLAG_SECURE` was not changed.
- The tablet had no active Wi-Fi; the APP validation used a reversible
  `adb reverse`/local proxy harness, removed afterwards. The temporary
  homologation account, device and sessions were removed and the database
  returned to its baseline counts.
- The new `livedock` repository was inspected without modification: empty,
  `main` unborn, no refs, no tracked or untracked files. It requires an
  owner-authenticated strategy for default branch, protection and sanitized
  history transfer in the definitive migration.
- The Phase 07C branch was published to the CamDeck Gitea remote with a Pull
  Request open to `develop`; no merge was performed.

### Phase 07B LiveDock rebranding

- Renamed the visible product to LiveDock across the Web interface, Android app,
  README, brand documentation and current technical documentation.
- Added the LiveDock mark, wordmark, horizontal lockup, favicon set, Apple touch
  icon, Android adaptive icon, legacy launcher icons, splash and brand sheet.
  Removed the previous active CamDeck asset files. Historical audit screenshots
  and reports are unchanged.
- Replaced the green-tinted dark palette with a neutral graphite palette.
  Centralized 18 color tokens in `assets/branding/color-tokens.json`, mirrored
  them in Web CSS and Android resources, and added WCAG AA contrast checks.
- Updated Web login, setup, header, footer, monitor, cameras, logs and devices
  copy and imagery. Removed the SSH tunnel guidance from the login interface;
  the operational documentation keeps it. Removed the footer link to the old
  public GitHub path because the new public repository does not exist yet.
- Updated Android `app_name`, managed login, device name, theme names, log tag,
  User-Agent, launcher label, splash and palette. Preserved applicationId,
  namespace, signing configuration, database name, preferences, Keystore
  aliases, AAD values and encryption behavior.
- Changed the release APK artifact prefix to `livedock-app-`.
- Added `docs/design/BRAND-IDENTITY.md`, updated `docs/design/COLOR-TOKENS.md`
  and added `docs/development/LIVEDOCK-MIGRATION.md` with the repository and
  technical identity migration plan. The plan now makes the full LiveDock
  technical identity a gate before the official Alpha.
- Preserved the MediaMTX path prefix `camdeck-`, the server unit, service
  account, data paths, environment variables, cookies and API header. These
  require separate migrations.
- Validation: `go test ./...`, `go test -race ./...`, `go vet ./...` and
  `gofmt -l .` passed; 57 JVM tests passed with 0 failures/errors; Android lint
  reported 0 errors and 109 warnings; release build succeeded with label
  `LiveDock` and package `net.homepanellite.app`; 18 token mappings and 20
  contrast pairs passed; Web pages returned 200 and showed no horizontal
  overflow; JavaScript syntax checks passed.
- The Server was deployed to the development host as
  `0.1.0-alpha.2-07b.1`, SHA-256
  `ed322671d2e6de6baf8fbc961818d8b0e012404de888a3b0d28d74612e15d74c`, with a
  binary backup and a database checkpoint. The HTTPS login, health and static
  assets returned 200; HTTP redirected with 301; the certificate chain was
  valid. The previous login SSH guidance is absent from the rendered page.
- Release APK: `livedock-app-0.1.0-alpha.2-release.apk`, 1.822.583 bytes,
  SHA-256
  `ae0ac64b883546c4c79b32ffcde1c27bff658cf5e0bc865bdb655f3476ff8003`,
  signed with the Android debug key. The APK was installed in place on the
  reference Android tablet with package, version, signature and `firstInstallTime` preserved.
  Standalone and managed login/catalog synchronization were validated. The
  temporary homologation user and device were removed.
- The launcher icon was verified in the tablet app drawer. The splash window is
  created on cold start, but `screencap` and `screenrecord` captured only the
  dark starting window. Splash icon visibility on the reference Android tablet remains a visual
  verification caveat.
- No merge or public release was performed. The branch was published and a Pull
  Request was opened to `develop`.

### Phase 07A Alpha readiness, security and packaging

- Phase 07A runs on `agents/phase-07a-alpha-readiness` from `origin/develop`
  after `f8cb362` and PR #14. The branch was published and Pull Request #15 to `develop` was opened for
  review. No merge, public release or Phase 07B work
  was performed.
- Fixed MAIN/SUB revocation: `camdeck-<id>` and `camdeck-<id>-sub` now belong to
  the same camera for `RevokePath` and `RevokeUserPath`. Failed Control API
  revocations are retried for a bounded two-minute window without closing
  sessions created after the request. A periodic session audit also runs after
  each successful reconciliation and closes RTSP/HLS/WebRTC sessions whose
  current authorization no longer exists, including after a Control API outage
  longer than the retry window.
- Fixed WHEP session isolation: a WHEP play session is bound to the browser
  session hash that created it; another session cannot reuse its `playID`.
- Hardened origin validation against DNS rebinding and SSRF: DNS is resolved
  once, every answer is checked, the MediaMTX source is pinned to a numeric
  destination, local interface addresses are rejected, and explicit denied
  CIDRs are supported. `rtsp+ws`, `rtsps`, userinfo and non-RTSP schemes are
  rejected.
- Fixed gateway authorization for the `-sub` path, sanitized URL userinfo and
  query strings from logs, and changed request logging to route patterns.
- Fixed audio mute/return behavior: the Web controller and APP return to the
  preferred SUB stream and release the temporary MAIN transport.
- Consolidated the offline native installer and Docker Compose profile. Native
  installation now supports clean install, upgrade with checkpoint, rollback
  and non-destructive uninstall. Compose uses Linux host networking, read-only
  containers, dropped capabilities, healthchecks and persistent state.
- Corrected logrotate to `maxsize` with daily rotation, fixed Compose logrotate
  ownership, enabled `AF_NETLINK` for local-interface validation and ICE, and
  updated systemd hardening.
- Prepared AMD64 and ARM64 server bundles, a release-test APK, SHA-256
  manifests, CycloneDX SBOMs, licenses and preliminary release notes. The final
  bundle version is `0.1.0-alpha.2-07a.3`.
- Validation: Go `test`, `-race` and `vet` passed; 57 JVM tests passed with 0
  failures/errors; Android lint reported 0 errors and 100 warnings; release APK
  built; native AMD64 installation, RTSP/HLS MAIN/SUB, revocation retry, log
  rotation, restart persistence and 30-minute soak passed; ARM64 and AMD64
  Compose profiles started healthy; ARM64 Compose setup, camera API, logs and
  internal Control API auth passed; the final Server was deployed to
  livedock-dev with backup, preserving 1 user, 2 cameras, 1 device, 1 session and
  4 MediaMTX paths; HTTPS `/healthz`, `/login`, `/monitor`, `/cameras` and
  `/logs` returned 200; HLS MAIN/SUB for both cameras returned 200; logout
  returned 204 and cleared all HLS sessions; a session removed without logout
  was audited and its HLS session closed in under 40 seconds.
- Security audit: no runtime vulnerabilities in the Go server, Web dependencies
  or browser assets in the consulted databases. MediaMTX 1.21.4 carries
  GO-2026-6278 in `gorilla/websocket` v1.5.3; the vulnerable client path requires
  `rtsp+ws`/`rtsps+ws`, which CamDeck rejects. Guava 33.3.1-android and Kotlin
  Gradle Plugin 1.9.24 advisories were triaged as not reachable in the shipped
  APP / build environment; no dependency was updated.
- Artifacts: Server AMD64 `f90d00b5…` (15.077.538 bytes), Server ARM64
  `6d3533c8…` (14.155.938 bytes), APK `70fe8d0c…` (1.864.199 bytes). Exact
  values are in the Phase 07A report.
- Limitations: the APK is debug-signed; the definitive Android identity and key
  were not generated; the APK was installed in-place on the reference Android tablet, but the
  synthetic RTSP fixture returned `DESCRIBE 400`, so the new APP mute
  interaction was not proven on the physical tablet; test cameras were removed;
  Safari/native HLS, 12 streams and long production capacity remain pending;
  RTSP is cleartext; MediaMTX GO-2026-6278 remains a residual risk only for
  manually configured WebSocket origins.
- See the [Phase 07A report](docs/audits/PHASE-07A-ALPHA-READINESS.md) and the
  [security review](docs/security/PHASE-07A-SECURITY-REVIEW.md).

### Phase 06B stream profiles, audio and admin improvements

- Phase 06B runs on `agents/phase-06b-stream-profiles` from `develop` after PR
  #13 (`9313e02`). reverse proxy, DNS, firewall, VPN, virtualization host, network controller, Frigate, go2rtc and
  physical camera configurations were not modified.
- Added additive migration 5 (`camera_streams`) and migrated each legacy
  `sources` row to MAIN without changing the legacy `camdeck-<id>` path.
  Cameras can have MAIN, SUB or both, each with independent encrypted URL and
  credentials. At least one stream is required.
- The MediaMTX reconciler publishes `camdeck-<id>` for the primary stream and
  `camdeck-<id>-sub` when MAIN and SUB coexist, both with `sourceOnDemand`.
  Permissions, revocation and the auth callback resolve both paths to the same
  camera.
- The Web and APP now use SUB in the grid, MAIN for individual playback and
  maximization, and return to SUB when restoring the grid. MAIN failure falls
  back to SUB. The managed catalog exposes `main`/`sub` while keeping the legacy
  `path`/`endpoint` fields.
- Added audio controls to the Web and APP: off by default, one active camera at
  a time, persisted volume, per-stream audio detection and a disabled
  `Sem áudio` state. No microphone, bidirectional audio or transcoding.
- Audio homologation found that go2rtc exposes AAC only on the MAIN streams;
  the SUB streams are video-only and MediaMTX/WebRTC skips MPEG-4 Audio. The Web
  now offers `Áudio via HLS` and switches to MAIN/HLS when needed; the APP offers
  `Áudio MAIN` in the grid and restarts that slot on MAIN. AAC-LC 16/8 kHz,
  G711 μ-law 8 kHz, HLS and WebRTC audio were validated with synthetic and real
  sources.
- Redesigned `/cameras` with Lista/Grade views. A Lista uses four compact
  columns (Câmera, Streams, Estado, Ações), camera icon, stream count and
  availability indicators without opening video connections. Added an endpoint
  dialog with MAIN/SUB copy buttons, an actions menu with enable/disable and
  confirmed deletion, compact grid cards and an inline active badge. The actions
  menu uses the native Popover API, opens above the page without changing table
  height or causing internal scrolling, flips according to viewport space and
  aligns its full-width items to the left. Keyboard navigation uses Enter/Space,
  arrows, Home/End, Tab and Escape. The Lista is the default view; Grade is used
  only when selected and the choice persists across reloads. The main navigation
  wraps on narrow viewports to remove horizontal page overflow. Added form
  spacing, inline desktop checkboxes and a full-width volume track. Snapshot
  capture, buttons, storage and references were removed; legacy snapshot keys
  are purged globally during Web initialization, including login, while layout,
  volume and camera-selection preferences are preserved. No image or thumbnail
  persistence remains.
- Added Web Picture-in-Picture: only the PiP player survives a hidden tab,
  closing PiP stops playback, returning restores the grid, and logout/session
  loss/revocation close PiP. Validated in Chromium 158.
- Fixed the automatic WebRTC→HLS fallback: codec/network failures fall back
  once, authorization errors do not; the media element is reset between
  protocols, avoiding duplicate connections and repeated manifest retries.
- Added the administrator `/logs` page for the CamDeck Server and MediaMTX
  dedicated files, with service/severity/period/text filters, manual/automatic
  refresh, limits, sanitization and HTML escaping. Viewers receive `403`.
- Fixed Web logout to clear session and CSRF cookies, revoke playback, stop
  players/PiP and redirect to `/login` on the first click.
- Reduced the launcher symbol to the adaptive-icon safe zone and regenerated
  the legacy/adaptive PNGs for mdpi–xxxhdpi, preventing mask clipping.
- Validation: Go `test`, `-race` and `vet` passed; 57 JVM tests passed with 0
  failures/errors; lint reported 0 errors and 104 warnings; release APK built.
  Standalone and managed H264/H265 individual, grid, maximize and restore
  passed on the reference Android tablet; real device revocation ended the managed grid.
- Artifacts and hashes are recorded in the
  [Phase 06B report](docs/audits/PHASE-06B-STREAM-PROFILES.md).
- Limitations: no real camera with an audio track was available for audible
  validation; Safari/native HLS, a long soak and 12 simultaneous streams remain
  pending; RTSP is still cleartext.

### Phase 06A HTTPS and real-camera validation

- Phase 06A runs on `agents/phase-06a-https-validation` from `develop` after PR
  #12 (`5ebde47`). reverse proxy, firewall, DNS, VPN, Frigate, go2rtc and camera
  configurations were not modified.
- Fixed WebRTC/WHEP `403` after `CAMDECK_SECURE_COOKIES=true`: the expected
  `Origin` scheme now comes from direct TLS or from
  `X-Forwarded-Proto`/`X-Forwarded-Scheme` only when the peer is in
  `CAMDECK_TRUSTED_PROXIES`; loopback SSH tunnels use HTTP and default
  `:443`/`:80` ports are normalized. CSRF, `Sec-Fetch-Site`, Origin and
  trusted-proxy validation remain enforced. A new Go test covers tunnel,
  proxied HTTPS, host normalization, wrong scheme and missing CSRF; existing
  tests keep rejecting proxy headers on the internal callback.
- Changed the MediaMTX reference profile to `hlsVariant: fmp4`. MediaMTX
  1.21.4 MPEG-TS HLS supports H264 only; fMP4 serves H264 and H265 without
  transcoding. Master/variant playlists, `init.mp4` and segments for both
  codecs returned `200` through the Server proxy and reverse proxy.
- Upgraded AndroidX Media3 from 1.4.1 to 1.8.0 and `compileSdk` from 34 to 35.
  Media3 1.4.1 `RtpH265Reader` threw `UnsupportedOperationException` for RTP
  Aggregation Packets from the real H265 camera; 1.8.0 implements
  `processAggregationPacket`. `targetSdk` 34, versionCode 2, versionName
  `0.1.0-alpha.2`, applicationId, namespace and signing were preserved.
  Guava transitively moved to 33.3.1-android.
- Media3 debug logging is enabled only in debuggable builds, and playback
  failures now log the cause message in addition to the class.
- Web validation through reverse proxy: H264 WHEP `201` and `readyState=4`; H264 and
  H265 HLS played with `readyState=4` and advancing `currentTime`. H265 WHEP
  returns `502` because Chromium reports `codecs not supported by client`.
- APP release validation: H264 1280x720 and H265 704x480 played individually
  and in the two-camera grid with hardware decoders; existing players survived
  a `camdeck-server` restart; real device revocation returned `204`, terminated
  the MediaMTX RTSP sessions and returned the APP to the disconnected state.
- Validation: Go `test`, `-race` and `vet` passed; 55 JVM tests passed with
  0 failures/errors; lint reported 0 errors and 91 warnings; release APK built.
- Artifacts: Server AMD64 `a7489ff6…` (14,917,794 bytes), Server ARM64
  `b01d7c80…` (14,024,866 bytes), release APK `e998452a…` (1,820,927 bytes).
  The development container runs the AMD64 binary; MediaMTX and Server backups are
  retained for rollback.
- Limitations: H265 WebRTC is not supported by Chromium, so HLS is required
  there and auto-fallback was not homologated; Safari/native HLS, a long soak
  and 12 simultaneous streams were not tested; RTSP remains cleartext.
- See the [Phase 06A report](docs/audits/PHASE-06A-HTTPS-VALIDATION.md).

### Phase 06 Managed CamDeck APP

- Owner approved Phase 06 with caveats on 26/11/2026 and authorized publication
  of `agents/phase-06-managed-app` and a PR to `develop`; merge remains human.
- Implemented the managed Android mode on `agents/phase-06-managed-app` from
  `develop` after PR #11 (`7f7cf00`), preserving the Standalone catalog and the
  existing Media3 player.
- Added device registration with the account password used once over HTTPS and
  never persisted, Server-generated device IDs, 30-minute access tokens,
  single-use 30-day refresh rotation and a separate 30-day RTSP credential.
- Added `/api/v1/devices/*` with register, token, me, catalog, playback
  credential, disconnect and administrative list/revoke. Contract is
  `api_version: 1`; the catalog exposes only stable ID, name, enabled state,
  gateway path and RTSP endpoint.
- Added migration 4 (`devices`), the `/devices` admin screen with name, user,
  registration, last contact, state and revocation, and isolated revocation:
  one device, all devices of a disabled user, or the affected camera path.
- Added the `dev#<id>` RTSP namespace to the MediaMTX HTTP auth callback,
  validating device, user, current permission, camera, path, credential
  validity and read-only action. API tokens, account passwords and Web playback
  credentials are not accepted there.
- Added `kick` revocation for device sessions across `rtspconns`,
  `rtspsessions`, `hlssessions` and `webrtcsessions`, while returning the
  playback credential expiry (not a short TTL) to avoid periodic playback
  interruption.
- Added the Android managed UI with the owner-provided visual identity, the
  refreshed login card, HTTPS-only validation, standard certificate/hostname
  verification, no redirects and no HTTP fallback.
- Added encrypted managed session/catalog storage with Android Keystore AES-GCM,
  automatic token refresh, catalog sync on connect/open/resume/manual/every 60
  seconds, removal of revoked cameras from the active selection and graceful
  handling of transient outages.
- Added `FLAG_SECURE` to managed connection, individual playback, grid and
  credential screens. No thumbnails, frames or screenshots are stored.
- Replaced the camera mark with the new four-tile/play symbol across the Web,
  Android app, favicons, launcher icons, splash and login. Preserved the
  owner-provided CamDeck wordmark and `RTSP · HLS · WebRTC` signature; favicons
  and app icons use the symbol alone, while headers/login use the horizontal
  symbol + wordmark lockup.
- Reworked the managed login header to a single horizontal logo row and removed
  one vertical line, reducing the card height.
- Standardized APP and Web on the `CamDeck Dark` token set: darker green-black
  background `#08100C`, panel `#0D1512`, raised surface `#121C18`, input
  `#070D0A` and border `#24352D`. The canonical tokens are in
  `assets/branding/color-tokens.json` with the mapping in
  `docs/design/COLOR-TOKENS.md`; green remains an accent.
- Enabled sensor orientation on all activities so the app works in portrait and
  landscape. Verified the list and login at 800x1280 and 1280x800.
- Validated with an isolated CamDeck Server and synthetic RTSP origins:
  registration, catalog, individual 720p playback, two-camera grid, permission
  removal preserving unaffected players, device revocation restoring the login
  screen, restart persistence, disconnect preserving the Standalone database,
  no account password in app data and blocked `screencap`.
- 55 JVM tests passed with 0 failures/errors; Go tests, `-race` and `go vet`
  passed; lint reported 0 errors and 91 warnings. Server AMD64/ARM64 and release
  APK hashes are recorded in the report.
- Deployed the new Server binary to the development container preserving the database,
  master key, configuration, users and two real cameras; migration 4 applied and
  the previous binary/database were retained for rollback.
- Blocked: the release APK requires HTTPS with a valid certificate. reverse proxy, DNS and
  firewall were not changed, so real-network managed homologation is pending.
  RTSP remains cleartext. The device RTSP callback was validated at the HTTP
  authorization layer, not yet against real MediaMTX with a real camera.
- Closing review added a defense-in-depth guard: `/internal/mediamtx/auth` rejects
  `Forwarded`, `X-Forwarded-For`, `X-Forwarded-Proto` and `X-Real-IP`, so a
  loopback reverse proxy cannot expose the callback accidentally. The reverse proxy
  reference now denies `/internal/` explicitly.
- Closing review corrected the SQLite backup/rollback procedure for WAL/SHM,
  owner and permissions, and documented that a lost refresh response requires
  reconnection without weakening single-use rotation. Store persistence across a
  SQLite reopen and callback proxy-header rejection have tests.
- Registered Phase 06B as mandatory for the internal Alpha: MAIN/SUB automatic,
  per-camera audio control and Web Picture-in-Picture. It was not implemented.
- Next operational activity: HTTPS/reverse proxy/firewall homologation with a valid
  certificate and real cameras.
- See the [Phase 06 report](docs/audits/PHASE-06-MANAGED-APP.md),
  [managed mode](docs/android/MANAGED-MODE.md) and
  [security review](docs/security/PHASE-06-MANAGED-APP.md).

### Phase 05 CamDeck Web monitoring

- Owner approved Phase 05 with caveats on 26/11/2026, conditioned on clarifying
  the Android test count. The review confirmed 50 JVM tests, 0 failures, 0
  errors and 0 skipped from a clean offline run; the earlier count of 33 was a
  documentation error copied from Phase 01E. The report was corrected. The
  branch was published and PR #11 was opened against `develop`; merge remains
  human.
- Added `/monitor` with authorized camera selection, layouts 1/2/4/6/9/12,
  individual maximize/restore, Fullscreen API and an immersive fallback,
  protocol selection (automatic/WebRTC/HLS), automatic reconnection and local
  stream statistics (resolution, FPS, bitrate, loss/dropped frames, RTT).
- Added same-origin `/media/hls/...` and `/media/whep/...` proxies. The browser
  does not receive upstream credentials, the master key, the MediaMTX admin
  password, the CamDeck password or permanent media tokens.
- Added ephemeral playback grants bound to user, session, camera and path,
  validated by the MediaMTX HTTP auth callback. HLS session cookies stay on the
  server and are not exposed to the browser.
- Added playback revocation for permission changes, logout, session expiry,
  user disable/delete and camera disable/delete. Fixed the Control API session
  endpoints to `rtspconns`, `rtspsessions`, `hlssessions` and `webrtcsessions`.
- Added `users.disabled` with migration, API/HTML toggles and session/media
  revocation.
- Added trusted-proxy handling for `X-Forwarded-For`/`Proto`, secure-cookie
  configuration, HSTS when enabled, a stricter CSP (`media-src blob:`,
  `worker-src blob:`), CORP, no-store authenticated responses and a no-referrer
  policy.
- Added a basic Privacy Mode: no recording, thumbnails or image persistence;
  players released when the tab is hidden, when leaving the page or on logout;
  unselected cameras do not start streams.
- Added local HLS.js 1.7.4 (Apache-2.0), HLS.js license, local monitor CSS/JS
  and no CDN or external runtime dependency.
- Added the owner-provided CamDeck identity: original assets under
  `assets/branding/`, optimized WebP/favicons, unified palette and typography,
  login/setup branding, footer license/version/author/GitHub link, Android
  adaptive icon and splash resources.
- Added shared footer with CamDeck Server version, Apache-2.0 license,
  "Desenvolvido por Vitor Faustino" and the public repository link.
- Added `docs/web/USAGE.md`, `docs/web/SECURITY.md`,
  `docs/web/REVERSE-PROXY.md` and the Phase 05 audit.
- Validated Chromium with synthetic H.264 1280x720 6 fps origins over WebRTC
  and HLS, two-camera grid, maximize/restore, statistics, fullscreen fallback,
  logout, session expiry, permission revocation, camera disable and
  fail-closed behaviour while the Server was stopped.
- Revalidated the Android JVM suite from a clean offline build: 50 tests, 0
  failures, 0 errors and 0 skipped. The earlier Phase 05 report incorrectly
  said 33, a historical Phase 01E count; no regression was found.
- Deployed the Server `0.1.0-alpha.2` to the development container with MediaMTX
  1.21.4. MediaMTX ICE now listens on UDP `:8189` and advertises a LAN host;
  the systemd unit allows `AF_NETLINK`. reverse proxy, DNS, firewall and VPN were not
  modified.
- Caveats: Safari automation was unavailable; H.265 real, 12 simultaneous
  cameras, NAT/VPN and many viewers were not homologated. A monitor with more
  than 12 cameras currently requires manual swapping; pagination/decks are an
  evaluation item for the next phase.
- See the [Phase 05 report](docs/audits/PHASE-05-WEB-MONITORING.md).

### Phase 04 CamDeck Server core

- Owner approved Phase 04 with caveats on 25/11/2026, covering the functional
  HEAD `e0e3010` over base `c9c81a4`. Publication of the phase branch and a PR
  to `develop` were authorized; merge remains human.
- Mandatory post-merge items: HTTPS and reverse proxy; firewall refinement;
  real-camera homologation; APP validation with Server authentication; HLS and
  WebRTC session revocation; additional SSRF and DNS-rebinding protection;
  hostname divergence verification; Docker and ARM64 homologation; and an
  independent security audit before public distribution. RTSP revocation was
  validated; full HLS/WebRTC revocation is not claimed.
- Added the CamDeck Server in Go with SQLite, versioned migrations, embedded
  HTML/HTMX administration, `/api/v1`, Argon2id passwords, sessions, CSRF and
  login rate limiting.
- Added administrator bootstrap with a one-time token, no default credentials.
- Added persistent cameras, stable `camdeck-<id>` paths, encrypted RTSP origins
  (AES-256-GCM with a separate master key), viewer accounts and per-camera read
  permissions.
- Integrated MediaMTX with external HTTP authentication and a loopback-only
  Control API. The Server is authoritative for managed paths and reconciles
  them after changes, partial failures and MediaMTX restarts.
- Added session revocation through MediaMTX `kick` for permission, role,
  password, camera disable and camera delete changes.
- Added SSRF validation that permits private camera networks while blocking
  loopback, link-local and special-use destinations unless explicitly allowed.
- Installed and validated the Server on the development container: systemd active and
  enabled, loopback listeners on `8080` and `9997`, RTSP on `8554`, HLS, WebRTC
  and ICE on loopback.
- Validated setup, login/logout, session expiry, CSRF, rate limiting, camera
  persistence, Control API add/patch/delete, reconciliation after MediaMTX
  restart, partial-failure recovery, anonymous/wrong/cross-path/publish denial,
  HLS/WHEP authentication, revocation of an established RTSP session, and
  fail-closed behaviour while the Server was stopped.
- Reproduced a synthetic H.264 1280x720 6 fps origin through the Server-managed
  gateway with VLC.
- Final database has only the bootstrap administrator and no cameras; synthetic
  fixtures were removed. No real camera, firewall, network segment, VPN, virtualization host, Frigate
  or go2rtc configuration was changed.
- Caveats: the hostname still differs from the intended value; HTTPS/proxy,
  firewall/VPN approval, real cameras and H.265/NAT/VPN validation remain
  pending. The phase branch and PR were authorized; merge remains human.
- See the [Phase 04 report](docs/audits/PHASE-04-SERVER-CORE.md) and the
  [Server documentation](docs/server/INSTALLATION.md).

### Phase 03 MediaMTX Gateway

- Owner approved Phase 03 with caveats on 25/11/2026, based on commits
  `32eb1e1` (gateway) and `b0e968c` (documentation). Publication of the phase
  branch and a PR to `develop` were authorized; merge remains human.
- PR #8 was integrated in `develop` by merge `d4ef83c`.
- Deployed to the authorized development container on Ubuntu 26.10 (container, systemd
  261, AMD64). The official installer verified the pinned archive SHA-256 and
  installed MediaMTX 1.21.4; the installed binary SHA-256 is
  `e64868f1cfedc3d4d3d009021216c8d1b5d4dcac94562e07ce1665a04f76c72c`.
- The service is enabled and active under the dedicated `mediamtx` user, with
  the configuration at `root:mediamtx 0640`, environment at `0600`, and state
  and runtime directories at `0700`.
- Validated Argon2id (`m=19456,t=2,p=1`) and RTSP Basic: anonymous access,
  wrong password and publish with a read-only user returned `401`; a valid
  credential returned `200`.
- Reproduced a synthetic H.264 1280x720 6 fps origin through the gateway with
  an RTSP reader and the unchanged CamDeck APP. The APP used hardware decoding,
  first frame in 1.691 s, 6 fps and zero drops.
- Only RTSP/TCP `8554` was reachable from the LAN/VPN; HLS, WebRTC signaling
  and ICE stayed on loopback. Administrative services and unused protocols
  remained disabled. No real camera, firewall, network segment, VPN, virtualization host, Frigate,
  go2rtc or production service was changed.
- Fixed the systemd unit to set `StateDirectoryMode=0700` and
  `RuntimeDirectoryMode=0700`; systemd otherwise created the state and runtime
  directories with mode `0755`. The official installer was rerun and preserved
  the existing configuration.
- Deployment leaves these items pending: HTTPS for HLS/WebRTC, firewall/VPN
  approval, real camera registration, APP recovery after a real upstream
  interruption, proxy validation and session revocation design.
- The approval records MediaMTX 1.21.4, MIT license, verified artifact
  integrity, 16 functional scenarios, RTSP/HLS/WebRTC, per-path isolation,
  source-on-demand and shared upstream connection, unchanged APP compatibility,
  and prepared native/Compose installation. Debian 13, HTTPS, VPN and real
  cameras remain unhomologated; systemd was validated on Ubuntu 26.10. Neither
  the macOS measurement nor the 1 vCPU/512 MiB container represents production
  sizing.
- Deployment status: Argon2id and host permissions were validated on the
  development container. Still pending: HTTPS for HLS/WebRTC signaling, firewall/VPN
  approval, real camera registration, APP recovery after a real upstream
  interruption, HLS/WebRTC proxy validation, and session revocation for the
  future Server integration. Control API remains disabled.
- Added a pinned **MediaMTX 1.21.4** gateway profile with MIT license,
  verified Linux AMD64/ARM64 checksums and a review of the 13 published
  advisories.
- Added a sanitized secure configuration, loopback test profile, hardened
  systemd unit, native install/uninstall helpers and an optional official-image
  Docker Compose file. Binaries and local configurations remain unversioned.
- Validated RTSP/TCP Basic authentication, per-path read permissions, denied
  anonymous access, denied publish and path isolation. Upstream credentials are
  not delivered to clients or written to MediaMTX logs.
- Validated HLS and WebRTC playback in Chromium, `sourceOnDemand`, one shared
  upstream session for two readers, release after the timeout and recovery after
  an origin restart for new readers.
- Validated the unchanged Phase 02B CamDeck APP against the gateway: individual
  playback and a two-camera grid, both with hardware decoding.
- Recorded G01–G16 as PASS, with caveats: an existing RTSP reader did not
  transparently resume after origin loss. At that functional validation,
  native Debian 13/systemd execution, TLS, NAT/VPN and real cameras remained
  pending; the later authorized Linux deployment is recorded above.
- No real camera, firewall, network segment, VPN, virtualization host, Frigate or go2rtc configuration
  was changed during the functional validation. That validation installed no
  permanent service; the subsequent authorized deployment installed MediaMTX
  only on the development container.
- See the [Phase 03 report](docs/audits/PHASE-03-MEDIAMTX-GATEWAY.md) and the
  [gateway documentation](docs/gateway/INSTALLATION.md).

### Phase 02B Standalone core

- Owner approved Phase 02B for integration on 25/11/2026, with approved HEAD
  `aa446b7` and commits `0b48413` (implementation) and `aa446b7`
  (documentation). Publication of the phase branch and a PR to `develop` were
  authorized; merge remains human.
- Completed basic persistent camera registration: list, add, edit and delete
  over the Phase 02A SQLite v1 catalog, with optional per-origin credentials.
- Added single-camera playback and persisted selection for the existing
  1/2/3/4/6-slot grid, reusing the homologated Media3 engine, watchdog and
  maximize/restore behavior.
- Editing a name preserves the credential; changing the endpoint clears the
  association. The edit screen distinguishes keep, replace and remove and uses
  `FLAG_SECURE`.
- Preserved the catalog schema, applicationId, namespace, versionCode,
  versionName, signing identity and logo. No dependency was added.
- 50 JVM tests and 8 isolated instrumentation cases passed, plus the four
  01C regression cases. Lint reported 0 errors and 73 warnings. The
  release-test is 1,676,101 bytes, SHA-256 `0e0b495d...`.
- Installed in place on the reference Android tablet with `firstInstallTime` preserved;
  synthetic validation cameras were removed and the main catalog was left
  empty. No 30-minute soak was run. The ADB automation logging of the synthetic
  input text remains documented as a test-harness limitation; no real
  credentials were used in ADB commands.
- See the [Phase 02B report](docs/audits/PHASE-02B-STANDALONE-CORE.md) and the
  [usage guide](docs/android/USAGE.md).

### Phase 02A Standalone data foundation

- Owner approved Phase 02A with caveats. The prior evidence covers 39 JVM
  tests, nine isolated instrumentation scenarios, zero lint errors and a
  1,627,725-byte release-test. The main app has yet to be updated.
- Prioritized the internal Alpha. Basic persistent camera registration
  with the existing player precedes the MediaMTX Gateway, essential Server
  and Web, managed APP integration and internal deployment. Public MVP
  requirements remain in the roadmap.
- Added a native SQLite v1 catalog for cameras, independent video sources,
  panels and ordered membership. Source credentials and full endpoints are
  protected with AES-256-GCM and a dedicated Android Keystore alias.
- Preserved the prototype preference and credential stores. Catalog creation
  starts empty, with no inferred camera or credential associations.
- Recorded Phases 02A–02G in the roadmap and the SQLite decision in
  [ADR 0001](docs/architecture/decisions/ADR-0001-STANDALONE-PERSISTENCE.md).
  See the [Phase 02A validation report](docs/audits/PHASE-02A-DATA-ARCHITECTURE.md).

### Phase 01E final engine validation

- Approved with caveats on 25/11/2026 and merged into `develop` in PR #5
  (`60c1f4b`). No
  production code, dependency, version, package or signing identity changed.
- 33 JVM tests passed; 0 lint errors and 74 warnings. Final release-test remains
  1,602,189 bytes, SHA-256 `b1a790ec...`.
- 2x H.264 720p6, 30-minute untouched soak: VALIDATED; 4 drops/22,265, zero
  errors/reconnections, 53.8 °C, 32.42% mean CPU.
- 4x H.264 720p6, 30-minute untouched soak: VALIDATED with a memory caveat;
  5 drops/44,600 cumulative frames, zero errors/reconnections, 66.1 °C, PSS peak 43.3 MiB.
- 6x H.264 360p6, 30-minute untouched soak: FUNCTIONAL but not recommended for
  continuous operation; 16 drops/66,861 cumulative frames, zero errors/reconnections, 67.3 °C,
  PSS peak 51.7 MiB. Post-stop PSS fell to 29.3 MiB; no leak was proven.
- Individual playback passed in the isolated `phase01e` package with synthetic
  Basic credentials, hardware decoding and controlled origin recovery. Activity
  recreation released players without duplicates; automatic grid resume remains
  a Phase 02 requirement.
- Real client Wi-Fi loss remains BLOCKED (no bidirectional isolated path) and
  H.265 with a real camera remains NOT TESTED (no authorized origin).
- Release of resources passed: PSS 28.1→23.9 MiB after 30 s and no lingering
  KEEP_SCREEN_ON. Maximize/restore passed with 2 and 4 cameras.
- Added the Phase 01E report, `PLAYBACK-VALIDATION.md` and sanitized evidence in
  `reports/phase01e/`. Phase 02 was not started.

### Phase 01D performance and compatibility

- Approved with caveats and merged into `develop` in PR #4 (`a78e885`). No
  production code, dependency, version, package or signing identity changed.
  33 JVM tests passed; lint reported 0 errors and 74 warnings.
- Measured 0, 1, 2, 3, 4 and 6 H.264 Main 720p6 streams on the reference Android tablet.
  Four streams were validated in a 120 s test and a 10-minute soak (2 dropped
  frames, 0 errors/reconnections). Six streams are the maximum observed and
  tested, not a proven physical limit, and are FUNCTIONAL due to CPU, 70.1 °C
  and a PSS rise that is not a proven leak. Six 360p6 streams are functional
  in the short test and a candidate for continuous operation after a
  30-minute soak. Two streams stayed within the inherited 35%-of-one-core
  target; 3, 4 and 6 exceeded it.
- Measured 360p, 480p, 720p and 1080p at 6 FPS and 720p at 15/25 FPS. Accepted
  H.265 Main 8-bit through validated local RTSP fixtures, including a mixed
  3x H.264 + 1x HEVC grid. This is not a universal H.265 homologation; the
  historical camera failure remains unexplained.
- Measured maximize/restore bursts with 4 and 6 streams. No allocation failure,
  crash or reconnection occurred; no staggering change was made.
- Added [PERFORMANCE.md](docs/android/PERFORMANCE.md),
  [DEVICES.md](docs/compatibility/DEVICES.md), the
  [Phase 01D report](docs/audits/PHASE-01D-PERFORMANCE.md) and sanitized
  benchmark evidence in `reports/phase01d/`.
- Added an optional `OFFLINE=1` flag to `scripts/build/build-apk.sh`; it is
  development tooling and does not change the application.
- Recorded that the CamDeck Server will not compose mosaics, transcode or
  generate Birdseye in the MVP; an external pre-composed mosaic origin may be
  configured, and Frigate Birdseye is optional.
- Recorded configurable mainstream/substream selection as a Phase 02
  architecture requirement. It was not implemented in Phase 01D.
- Preserved pinned dependencies and the residual Gradle, Kotlin Gradle Plugin
  and Guava advisory risks; no dependency was updated. No infrastructure was
  changed.
- The 30-minute soaks, PSS trend, single-screen playback and Activity recreation
  were executed in Phase 01E. Real client Wi-Fi loss remains blocked and H.265
  with a real camera remains not tested.

### Phase 01C RTSP security

- Approved with caveats on 25/11/2026, pending human merge into `develop`.
  The validation passed 33 JVM tests and 17 device scenarios. Two TLS
  scenarios were blocked by the current playback engine.
- Validated Basic, Digest and authenticated reconnection. The isolated
  Keystore probe reported TEE for its test key.
- Recorded the Gradle, Kotlin Gradle Plugin and Guava advisory review,
  the RTSPS decision and the internal-only 01B rollback policy.

- Bound standalone RTSP credentials to an exact source endpoint. Single-stream
  playback and each grid slot resolve their own credentials.
- Preserved the encrypted legacy pair outside automatic lookup. Scoped
  records use a dedicated Android Keystore key, versioned AES-GCM and
  endpoint-bound AAD.
- Suspended conclusively rejected sessions. Blocked redirection,
  invalid track destinations and unsupported RTSPS before transmission.
- Recorded the validation and remaining compatibility limits in the
  [Phase 01C security report](docs/security/PHASE-01C-RTSP-SECURITY.md).

### Phase 01D documentation scope

- Added `docs/android/PERFORMANCE.md` and `docs/compatibility/DEVICES.md` as
  mandatory Phase 01D deliverables. They must consolidate measured benchmarks,
  methodology, decoder limits, bandwidth estimates and an extensible
  community compatibility matrix, while separating measured, estimated, target
  and non-homologated results.
- Recorded that reference Android tablet results are not universal requirements and that
  four, six, nine or twelve stream capacity cannot be declared without
  evidence. The documentation is not implemented during Phase 01C.

### Phase 01B playback recovery

- Approved with caveats on 25/11/2026 and merged into `develop` in PR #2
  (`b36c4b6`).
  The approval covers `1b9bc25` (Android fix) and `f2b09e5` (documentation and
  homologation), based on `a7b345c`.
- Device matrix: 11 functional tests passed, 1 partial (T12) and 1 blocked
  (T13); 23 JVM tests passed. Five recovery cycles and ten maximize/restore
  cycles completed. The 10 minute soak had no interaction, errors or
  reconnections, with 0 dropped frames on C1 and 2 on C2.
- Executed Phase 01B on the reference Android tablet after confirming the Phase 01A
  merge (`a7b345c`) in `develop`.
- Validated the existing watchdog timings, 2/4/8/16/30 s backoff, automatic
  recovery, slot independence, five interruption/recovery cycles, ten
  maximize/restore cycles, lifecycle stops and cancellation of a pending
  reconnect when leaving the screen.
- Removed `FLAG_KEEP_SCREEN_ON` when the grid is stopped; the flag previously
  remained set with no active player.
- Ran a 10 minute two-camera 720p H.264 soak: 0 reconnections, 0 errors, 0 and
  2 dropped frames, no external interaction.
- Added the Phase 01B audit and the playback recovery document.
- Recorded limitations: single-stream `MainActivity` not exercised with a
  stream on device, configuration-change recreation not executed, client
  connectivity loss not tested, and the untouched 30 minute soak remains
  pending.
- Established that `main` and `beta` will only be created when homologated
  stable and beta versions exist. `develop` remains the integration and default
  branch.
- Recorded the approved scope for Phase 01C (per-origin credentials, legacy
  handling, RTSP authentication, Keystore validation, RTSPS), Phase 01D
  (controlled performance, multiple streams, H.265, restore staggering and
  decoder capacity), Phase 01E (untouched 30 minute soak, single-screen
  playback, configuration recreation, full client connectivity loss) and
  Phase 02 (foreground resume, prolonged reconnect policy, jitter and failure
  classification). No implementation for those phases started.

### Phase 01A Android audit

- Approved with caveats and merged into `develop` through PR #1
  (`a7b345cf052b403f833d0044ffc0c628bf878d11`). Mandatory per-origin RTSP
  credential isolation remains assigned to Phase 01C, together with the pending
  investigation of the Gradle, Kotlin Gradle Plugin and Guava advisories.
- Added local JVM tests for RTSP URL storage, reconnect backoff, watchdog
  timing and grid dimensions.
- Kept RTSP endpoints out of app connection logs and disabled automatic
  view-state persistence for URL and credential fields.
- Added Android 12+ backup and device-transfer exclusions.
- Tightened player ownership during setup and cleanup, ignored queued errors
  from replaced single-stream players and cleared stopped grid URLs.
- Recorded the player, security, dependency and Android TV audits and the
  remaining validation work.

### Phase 00 foundation closure

- Phases 00, 00.1 and 00.2 received technical approval.
- Established `develop` as the default branch in self-hosted Git service from the
  single foundation commit `2587b57514b880d2ec80365327b4ca8c3da202ef`.
- Kept preparatory history locally. No GitHub publication took place.

### Added

- Monorepo foundation for the CamDeck project.
- Android application migrated to `android/` with its own Gradle Wrapper and
  independent build.
- Centralized documentation: project specification, current Android status,
  roadmap, agent rules and AI entry guide.
- Sanitized historical audit reports and benchmark evidence.
- Apache License 2.0 and third-party notice.
- Ignore rules for secrets, local configuration, build output and private
  evidence.

### Changed

- Visible application name changed from HomePanel Lite to CamDeck APP.
- Android Gradle root project renamed to CamDeckApp.
- Android module directory renamed from `homepanel` to `app`.
- Internal theme names and log tag updated to CamDeck.
- Build scripts adapted to the monorepo layout and to environment-provided JDK
  and Android SDK paths.

### Phase 00.1 review

- Audited all five Phase 00 commits and every reachable blob for secrets,
  private data and machine paths; none were found in committed content.
- Replaced the invalid rollback procedure that assumed an existing `main`
  commit with a bundle-based backup and independent recovery procedure.
- Normalized `gradlew.bat` line endings so a fresh clone does not show a
  modified file.
- Expanded the master specification with Docker and native installation, GHCR,
  GitHub Releases and the missing unit-test technical debt for Phase 01.
- Recorded public author options ahead of Phase 00.2.

### Preserved

- application ID `net.homepanellite.app`.
- namespace `net.homepanellite.app`.
- version `0.1.0-alpha.2` (versionCode 2).
- dependency versions, including AndroidX Media3 1.4.1.
- release-test signing with the Android debug key.
- SharedPreferences names and Android Keystore alias used by existing
  installations.
- historical reports, including the Phase 03C status "awaiting review".

### Known issues

- H.265 playback failed with `ERROR_CODE_IO_UNSPECIFIED` on the reference
  device.
- Four and six camera scenarios are not homologated.
- The 30 minute soak requires a fully untouched repetition.
- Real RTSP authentication and RTSPS are not validated.

## Historical prototype

The Android application existed before this monorepo as HomePanel Lite. Its last
independent state was version `0.1.0-alpha.2` (versionCode 2), with the historical
Phase 03C awaiting review. That state was imported as reviewed source files; the
original project had no Git history. See
`docs/development/PHASE-00-MIGRATION.md`.

No public release has been created.

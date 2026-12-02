# Alpha.3B — Android interface, layouts and fullscreen

**Status:** Android and Web interfaces approved by the maintainer; final review
concluded. Integrated into `develop` by merge
`301af616d6b70639c8f85e681ec3bc22cd0dcb2e` (PR #6); post-merge CI run 126
reported 6/6 successful jobs. This closes Alpha.3B. The Alpha.3C update subsystem
started from that commit.
**Date:** 2026-11-27; visual/interaction complement 2026-11-28; persistence and
startup complement 2026-11-28; interface, streams and navigation complement
2026-11-28; Android/Web player refinement and development deployment 2026-11-28;
final Web UX deployment 2026-11-28; final review and integration 2026-11-28.
**Base:** `develop` at `071d63935c7b4699028d0b11ec9d24ca57149e8d`
(Alpha.3A integrated by PR #5).
**Branch:** `agents/alpha-03b-interface`.
**App:** LiveDock APP `0.1.0-alpha.3` (versionCode 3), unsigned development
candidate. Debug package `app.livedock.android.debug`; release package
`app.livedock.android`, unsigned.
**Scope constraint:** no Kiosk/Launcher/Device Owner/Lock Task/PIN/boot receiver,
merge, push, tag, release or official signing was performed. Debug in-place
updates and local synthetic fixtures were used; managed validation used the
maintainer's existing authorized session without exposing credentials.

## 1. Starting point and diagnosis

The Alpha.3A playback policy, MAIN/SUB fallback, bounded recovery, exclusive grid
audio, callback tokens and foreground resume were preserved. The previous
interface had these UX problems:

- a permanent diagnostic log terminal occupied the bottom of the grid;
- the grid exposed only 1, 2, 3, 4 or 6 slots and started every visible slot;
- there was no layout selection, fullscreen toggle or optional statistics;
- the grid top area mixed URL controls, status, stop/back, audio and volume;
- the individual catalog bar used text buttons and exposed technical profile
  text;
- the managed login card had a fixed width that could overflow small screens;
- the Standalone camera form was a long, dense sequence of fields;
- there was no About entry, version/author/repository information;
- a maximized camera was lost after background because only the mosaic was
  restored.

## 2. Implemented

### Startup and navigation

- When a managed session exists, `CameraListActivity` routes to
  `ManagedCameraListActivity` without requesting a new login. The stored session
  and cached catalog are reused and synchronized.
- Without a managed session, the Standalone list is shown. Standalone remains
  reachable from the Server screen.
- The Server screen opens the managed catalog directly when a session is valid.
  Managed mode never starts camera playback automatically at startup.

### Standalone list and form

- Compact header with the LiveDock mark, title, add and Server icons.
- Row selection, visible selection count, prominent **Abrir grade** action and a
  footer **Sobre** link.
- Row actions moved to an overflow menu (edit/delete); open remains explicit.
- Selection accepts up to 12 cameras. Layout and pagination are chosen in the
  grid, not inferred from the number of selected cameras.
- Camera form reorganized into cards: camera name, MAIN stream, SUB stream and
  help. Mandatory/optional labels, field-level validation, explicit
  **Mostrar senha**, remove-credential/remove-stream options, bottom Cancel/Save
  actions and header back action.
- Rectangular UI surfaces use a consistent soft 10 dp corner radius: cards,
  inputs, buttons, primary actions, dialogs, statistics panels, status tags and
  video overlay controls. The managed login card is centered vertically in the
  available area and remains scrollable with the keyboard.
- Credential storage, aliases, AAD values and database schema were not changed.

### Managed Server screen

- Connection pill: connected, syncing, offline or attention.
- Synchronization progress indicator and status footer.
- Server/device/user/selection hierarchy in the header.
- Cached catalog remains visible in offline mode with an explicit warning.
  Cached playback remains subject to the Gateway's current authorization; a
  pending maximized-camera restore is not applied from a cached managed
  snapshot and waits for a live synchronization.
- Session loss, device revocation and HTTPS errors return to the login view with
  a readable message.
- Password visibility checkbox; account password is still not persisted.
- Prominent **Abrir grade (N)** action.
- Header menu with disconnect/Standalone; footer About link.
- Login card is vertically centered in the available viewport in portrait and
  landscape, with a 420 dp maximum width and scrollable behavior when the
  keyboard reduces the area.
- `FLAG_SECURE` preserved.

### Grid

- Permanent diagnostic terminal removed. The grid has a compact top bar
  (back, layout, fullscreen, menu), a bottom audio/page bar and an optional
  statistics panel.
- Menu: refresh, stop, grid settings, statistics (checkable) and About.
- Layouts 1, 2, 4, 6, 9 and 12. The visual capacity is separate from the number
  of active players.
- At most 6 players are active. Layouts 9 and 12 show all positions but paginate
  at most 6 active cameras; inactive pages release players and empty positions
  are explicit.
- Header subtitle and page controls show the current page and active players.
- Per-cell overlay: optional name, optional connection dot, state text and a
  speaker icon. Error/reconnecting states never expose a URL or credential.
- Video aspect ratio is preserved by default; crop is an explicit preference.
  `AspectRatioFrameLayout` measures the SurfaceView for FIT/CROP.
- Maximize switches the slot to individual mode (MAIN), releases the other
  players and hides layout/page controls. Restore returns to the grid, SUB and
  the previous page.
- Orientation/layout changes reflow cells without recreating players whose
  camera remains on the current page.
- Background releases all players. On resume, the catalog/credentials reload and
  the current page/maximized camera are restored only if the session,
  authorization and user intent still allow it. Explicit stop and revocation
  block automatic resume.
- `FLAG_SECURE` and the existing privacy behavior are preserved.

### Fullscreen

- Hides the top/bottom bars and Android status/navigation bars.
- The grid fills the screen and a tap reveals controls for 6 seconds.
- Exit button, Back and the transient system bars are available.
- Fullscreen is distinct from single-camera maximize and does not block Home,
  Recents or system settings.
- Starting fullscreen is configurable (`grid_start_fullscreen` and the
  `EXTRA_START_FULLSCREEN` launch extra).

### Layouts, orientation and preferences

- Landscape and portrait layouts are independent.
- Orientation preference: automatic, portrait or landscape.
- Persisted keys: landscape layout, portrait layout, orientation, names,
  connection indicators, statistics, start-in-fullscreen and fit/crop.
- Preferences are stored in `livedock` SharedPreferences and contain no
  credentials, tokens or temporary MAIN/SUB state.
- The preference model is reusable by Alpha.4A Kiosk Mode. No launcher, boot
  receiver, Device Admin, Lock Task Mode or PIN was added.

### Statistics and audio

- Statistics are off by default. When enabled, a compact panel shows profile,
  state, codec, resolution, FPS, dropped frames and reconnects. No URL, user,
  password or token is shown.
- When statistics are off, the periodic statistics log/UI update is skipped;
  watchdog and security/recovery logs remain active.
- Audio actions use speaker icons with accessible descriptions. The Alpha.3A
  policy is unchanged: SUB in the grid, MAIN in individual/maximize, temporary
  MAIN only when needed for audio, return to SUB on mute and one audible slot.

### About

- Added a shared **Sobre** dialog/link in Standalone, Server, grid and individual
  screens.
- Shows summary, installed version/versionCode, author `Vitor Faustino`,
  Apache-2.0 license and a GitHub repository button.
- The GitHub URL is the planned public target
  `https://github.com/vitorgfaustino/livedock`; the dialog states that the
  address is planned and must be operational only before the authorized public
  publication.

### Splash

- Reviewed the existing Android 12 splash resources: deep graphite background,
  official LiveDock icon (`livedock_splash.webp`, 320×320), no custom delay or
  animation.
- Cold start measured 1,633 ms and warm start 1,515 ms with `am start -W`.
- A `screenrecord` frame captured the starting window but later frames were
  black/inconclusive on the reference device. Visual splash confirmation remains
  a caveat, as in Phase 07B.

## 3. Automated validation

Environment: JDK 17, Gradle Wrapper 8.7, Android SDK 35 / Build-Tools 35.0.0,
Go 1.26.11 for repository checks.

| Check | Result |
|---|---|
| `:app:testDebugUnitTest` | **138 tests, 0 failures, 0 errors, 0 skipped** (final complementary build) |
| `:app:lintDebug` | **0 errors, 81 warnings** |
| `:app:assembleDebug` | success |
| `:app:assembleRelease` | success; unsigned by design |
| Instrumentation credentials | `result=PASS` |
| Instrumentation managed | `result=PASS` |
| Instrumentation Standalone | 7 scenarios PASS; 1 SKIP (`schemaAndLegacyIsolation` requires the historical `app.livedock.android.phase02b` package) |
| Go test/vet/gofmt | pass with `GOTOOLCHAIN=go1.26.11`; web source only, no Go code changed |
| `check-dependencies.sh` | PASS with `GOTOOLCHAIN=go1.26.11`; govulncheck reported no vulnerabilities |
| `check-context`, tool versions, workflows, scripts, release policy | pass |
| Android identity | `DEBUG_PACKAGE=app.livedock.android.debug`, release `app.livedock.android`, version `0.1.0-alpha.3` / 3, release unsigned |
| Color tokens | 18 mappings, 20 WCAG AA pairs pass |
| Gitleaks 8.30.1 | no findings after quarantining an untracked local test key (section 7) |

### New JVM coverage

- `GridLayoutPolicyTest`: layouts, landscape/portrait columns/rows, visual
  capacity, six-player page size, page count/index clamp, default resolution and
  selection/active limits.
- `GridPreferencesTest`: safe defaults, independent layouts by orientation,
  first-use resolution, invalid stored layout fallback, reset, maximized restore
  preconditions.
- Updated `CameraFormPolicyTest` to accept selection storage for 1–12 cameras.
- `StandaloneInstrumentation` updated for 12-camera selection storage and the
  current debug test package; the historical isolated-package preference test is
  skipped when the package is not isolated.

### Artifacts

| Artifact | Size | SHA-256 |
|---|---:|---|
| Debug APK (Android/Web player refinement) | 14,354,733 bytes | `ad18d27ad984f889ba8411de0958beaa7f184559077869269da3049f62574aeb` |
| Unsigned release APK (Android/Web player refinement) | 1,942,112 bytes | `4a9b588a9b1aa6bda3cd486015cb0948abd461b85afa0f4f855e5681ff6e8a19` |

Earlier builds: persistence/startup debug `0fb5c8609b30a18c5c766478ebae69cc9c9a2946e31265e354ffc2a5a57a05e6` (14,788,153 bytes) and release `53631fe9c12ac4f883dee6af0a7aee1e361e9d30b7b500596263c4d8aa224aaf` (1,933,992 bytes); visual refinement debug `e04533e3...` and release `2397c6ff...`; original Alpha.3B debug `fd641b07...` and release `a65bca51...`. All hashes changed with the complementary artifacts.

The release APK does not verify as signed and is not an official artifact. The
official Alpha.1 APK and certificate pin remained unchanged.

## 4. Physical validation

Device: authorized `P80T_EEA` reference tablet, Android 12 / API 31. Package:
`app.livedock.android.debug`. Local synthetic H.264/AAC sources via MediaMTX
1.21.4 and FFmpeg on a loopback port, reached through `adb reverse`. No real
camera, production Server, reverse proxy, DNS, firewall, VPN or official app was
modified.

| Area | Result |
|---|---|
| Standalone list and form | PASS; add/edit/save, required validation, MAIN/SUB, password visibility, 12 cameras |
| Startup routing | Code path verified; managed physical login blocked (no authorized credentials) |
| Managed login UI | PASS; layout, password visibility, About, explicit HTTPS note |
| Layouts 1/2/4/6/9/12 | PASS; 1x1, 2x1/1x2, 2x2, 3x2/2x3, 3x3, 4x3/3x4 |
| 12 selected cameras | PASS; layout 1 used 12 pages of 1, layout 2 used 6 pages of 2, layouts 9/12 used 2 pages of 6; layout 4 with 6 cameras used 2 pages; layout 6 with 6 cameras used one page |
| Empty positions | PASS; explicit **Posição vazia**, no player started |
| Page changes | PASS; previous page players stopped, next page started |
| Portrait/landscape | PASS; independent layout preferences, grid reflowed, active players preserved |
| Fullscreen | PASS; bars hidden, tap revealed controls, 6 s auto-hide, Back exited fullscreen |
| Maximize/restore | PASS; MAIN switched, other players released, grid/SUB restored on page 2 |
| Background restore | PASS; maximized camera and fullscreen restored after Home/relaunch |
| Explicit stop | PASS; partial page (3 cameras in a 2x2 layout) and stop from maximized camera both restored the normal grid and **Parado** cells; Home/relaunch did not restart; **Atualizar** restarted |
| Audio | PASS; SUB AAC/H.264 on Cam1, speaker icon enabled, volume shown, mute returned to non-audible state; only one slot audible |
| Statistics | PASS; off by default, on-demand panel shows profile/codec/resolution/FPS/drops/reconnects, no URL/credential |
| Aspect ratio | PASS; FIT surface 400×225 in 400×360 cell; CROP surface 640×360 in 400×360 cell (clipped) |
| About | PASS; version `0.1.0-alpha.3-debug (3)`, author `Vitor Faustino`, license and GitHub button |
| FLAG_SECURE | Preserved in login, individual and grid windows |
| Splash | Starting window present; cold/warm timing measured; visual capture inconclusive |
| Administrative captures | Standalone list and camera form captured locally; grid/player screens remain protected by `FLAG_SECURE` and were not captured. Images are not versioned. |

Managed physical mode remains **blocked** by the absence of an authorized manual
login. The app was not pointed at the production Server or real cameras.

## 5. Short resource sample

Scenario: six simultaneous H.264 640×360@6 streams, grid layout 9 (six active
players), statistics off, debug build, reference tablet.

- CPU: approximately **106% of one core** (`top`, single short sample; not an
  average over a soak).
- PSS: **73.5 MiB**; RSS: **185.6 MiB** (`dumpsys meminfo`).
- Thermal zone sample: **63.3 °C** from `/sys/class/thermal/thermal_zone0`
  (`cpu_thermal_zone`, CPU sensor); one sample, not a thermal curve. An idle
  reading after the sample was 43.6 °C.
- No long-duration soak, temperature trend, battery measurement or 9/12
  simultaneous decoder test was performed.

The numbers are a short comparison point for Alpha.3D, not a regression claim
and not a universal requirement. Historical Alpha.3A four-camera PSS was
61.8–64.4 MiB and CPU 89.6–106% of one core in a short window; the six-stream
sample adds one more decoder and the new UI.

## 5.1 Consolidated review (post-implementation)

The review found and this branch fixed:

- **Critical:** Stop/Back on a partial page or on an empty managed load threw
  `IndexOutOfBoundsException` because the stop loop used page capacity instead
  of the sources present. It now iterates the current page sources.
- **High:** Stop while maximized left the grid in a 1x1 geometry; it now
  restores the normal layout. Resume-load failure also restores the normal
  layout instead of a stale maximized cell.
- **High:** The saved page index was discarded when the initial empty source
  list clamped it to zero; it is now preserved until sources load.
- **High:** Restore mapped the maximized camera by a stale page-local index.
  It now resolves the camera key and its current page/slot, restarting safely
  if the page size changed.
- **High:** A source refresh that removed a profile could leave an old player
  running when the next decision targeted the missing profile. The old player
  is released and profile-set changes restart the slot.
- **High:** Managed disconnect could be undone by an in-flight sync; generation
  invalidation and state reset now prevent resurrection. A fresh login also
  schedules the 60 s periodic catalog sync.
- **Medium:** Empty manual grids no longer persist a 1-camera default layout.
  Manual URLs are saved sanitized in instance state. Aspect ratio now honors
  rotation and pixel aspect ratio. The maximized-restore helper is wired into
  the production path.
- **Medium:** The managed login card is centered vertically and the 10 dp
  corner-radius standard is applied to cards, inputs, buttons, panels, tags and
  video overlay controls.

The review also identified these open, non-blocking items:

- Managed physical homologation remains blocked without an authorized login.
- Cached managed playback remains subject to Gateway authorization; the
  maximized UI restore is not applied from cache, but grid playback can still
  start from the cached catalog until a terminal 401/403 or live sync.
- Full lifecycle leak/duplicate-player soak, audio focus and 9/12 simultaneous
  decoding remain Alpha.3D work.
- Layouts 9/12 with fewer than six cameras leave empty positions; a hint points
  to layout 6. Adaptive active-cell fitting is a future UX improvement.
- The active limit is parameterized in policy but not exposed in the UI/device
  profile yet.
- Splash visual capture and crop clipping still need broader hardware review.

## 5.2 Visual refinement: grid overlay and fullscreen interaction (2026-11-28)

### Diagnosis and cause of the black bottom band

The dominant black band was **not** the RTSP image and **not** the audio SeekBar
inside the camera. Each non-empty cell had a full-width `LinearLayout` overlay
with `bg_cell_scrim` (a gradient ending at `#CC000000`) and 22 dp top padding,
added to hold the camera name/state and reserve the bottom-right audio button.
That overlay was visible even when the name was hidden and spanned the entire
cell width, producing the perceived black bar. In 2-camera layouts the cell was
much taller than the video, so the bar sat far below the image and was less
noticeable; in 1- and 4-camera layouts it sat directly under the video, matching
the report.

A second, separate contribution was the global bottom control bar, which could
also carry a permanent volume SeekBar and a duplicated master audio icon even
when only one camera was on screen. The volume control was not inside the cell,
but it added another dark horizontal element and kept the full-width bar
visible. The audio icon itself is only a small 36 dp button and was not the
full-width band.

FIT letterboxing remains by design: `AspectRatioFrameLayout` centers the stream
and preserves its aspect ratio. On the reference 1280x800 display this leaves
40 px at the top and bottom for a single fullscreen camera (1280x720 image) and
20 px in each 640x400 cell of a 4-camera landscape grid (640x360 image). A
2-camera landscape layout uses 640x800 columns, so each 640x360 image sits in a
tall column with larger margins above and below. Those are video-aspect margins,
not opaque overlays. `Preencher com recorte` remains the explicit way to fill the
cell and crop.

### Changes

- Removed `bg_cell_scrim` and the full-width overlay. Name/state now use a
  compact `bg_cell_label` wrap-content badge with 10 dp corners, only when
  visible.
- Kept the audio control as a small 36 dp rounded icon at the bottom-right of the
  camera; it has no full-width container or track.
- Removed the volume SeekBar from the grid and individual toolbars. Volume is
  now a temporary dialog opened from the overflow menu (**Volume**), using the
  per-player ExoPlayer volume and the persisted preference.
- Removed the duplicated master audio button from the bottom bar. The bottom bar
  now contains only pagination and the optional statistics panel, so it is
  hidden when there is a single page and statistics are off. The per-camera icon
  is the single audio control.
- Removed the full-screen `control_reveal_layer` that intercepted touches.
- One tap on a camera now toggles the fullscreen controls; double tap maximizes
  or restores. One tap in the individual screen toggles its top bar.
- Fullscreen hides the top bar, bottom bar, statistics and cell chrome after the
  timeout; only the audible camera's small audio icon remains.
- Reduced the bar background weight by removing the stroke and using a
  translucent graphite surface.

### Physical validation

- 1 camera fullscreen (1280x800): 1280x720 image, 40 px aspect margin, no
  full-width overlay; only the 40x40 audible icon remains when chrome hides.
- 2 cameras, 2-camera layout (640x800 columns): 640x360 image centered, no
  full-width overlay; the large margins are FIT letterboxing.
- 4 cameras (640x400 cells): 640x360 image, no full-width overlay; label badge
  measured 87x32 px at bottom-left and audio icon 40x40 px at bottom-right.
- Normal grid 1, 2 and 4 cameras: no per-cell black band.
- Single tap toggles controls; double tap maximizes and restores, including
  from fullscreen. A single tap in the normal grid does not maximize.
- Volume dialog opens from the menu and does not create a persistent bar; the
  bottom bar stayed hidden (0x0) while audio was enabled on a single camera.
- Portrait 1 camera (800x1280): 800x450 image centered; portrait 4 cameras
  (400x640 cells): 400x225 image centered; no full-width overlay in either.
- Individual screen: single tap toggles the top bar without interrupting
  playback.
- Only synthetic sources were used (four H.264 video cameras plus one
  H.264/AAC camera); no production camera or credential was touched.
- Grid and video screenshots cannot be captured because every playback
  activity sets `FLAG_SECURE`. The visual checks used `dumpsys` view bounds and
  direct observation on the device; UI-only screenshots outside playback remain
  the permitted exception.

**Residual visual caveat:** aspect-ratio letterboxing remains for FIT; the user
can select **Preencher com recorte** explicitly. A future adaptive layout may
choose cell arrangements that use more area for 2 or 12 cameras, but that is a
layout-policy change, not part of this visual correction.

## 5.3 Complementary refinement: session, selection and startup (2026-11-28)

### Authentication persistence: cause and correction

The re-login reported during Alpha.3B was caused by the validation procedure, not
by an in-place update. The debug package was repeatedly cleared with
`adb shell pm clear app.livedock.android.debug`; that deletes
`SharedPreferences`, including the encrypted managed session, catalog and
selection. A reinstall/uninstall would additionally delete the Android Keystore
key that decrypts the session. With the same package and signing identity, an
in-place `adb install -r` preserved the data.

The correction keeps the existing security policy and hardens the failure
classification:

- `ManagedAuthPolicy` clears local state only for explicit `device_revoked`,
  `user_disabled`, `refresh_expired`, `invalid_refresh`, `invalid_token`,
  `unauthorized` and `not_connected`. Unknown authentication codes now preserve
  the encrypted session for retry instead of failing closed and forcing login.
- Network failures remain `ManagedOfflineException` and never clear the
  session. A cached catalog is displayed but is not accepted as authorization.
- `ManagedRepository.sync` and `ensureAccess` remain serialized by one process
  lock, so concurrent callers cannot refresh with the same single-use refresh
  token. The rotated access/refresh pair is persisted after every refresh.
- Only the account password is sent during registration; it is never stored.
  Access/refresh tokens and the playback password remain inside the encrypted
  session record. TTLs, expiration, revocation and authorization were not
  relaxed.
- The managed selection is now bound to a SHA-256 scope of server, username and
  device ID, and the pre-update selection is migrated once to the first
  identity that reads it.

### Camera selection interaction

Standalone and managed lists share the same row component:

- the whole row and the 48 dp checkbox toggle selection;
- the separate **Abrir** button (play icon + text, 48 dp, LiveDock green) is the
  only control that opens an individual camera;
- row/checkbox taps never navigate and duplicate events are ignored by comparing
  the requested state with the current selection;
- selected rows use a subtle LiveDock-green fill (8% alpha), 10 dp corners,
  8 dp side inset and 3 dp vertical inset. The previous outline and left bar
  were removed and the list divider was replaced by the row breathing room;
- unavailable managed cameras stay disabled/dimmed; **Abrir grade (N)** remains
  the prominent primary action.

### Defaults and persistence

New defaults are: fullscreen **on**, names **off**, statistics **off**,
connection indicators **on**, aspect **FIT** and auto-open grid **on**. Only
keys absent from storage use the new defaults; explicit user values are read
unchanged and survive updates.

The last valid selection is persisted with stable IDs and its chosen order:
Standalone in its catalog panel, managed in a scope-bound preferences entry.
Landscape/portrait layouts, orientation, fullscreen, names, indicators,
statistics, fit and auto-open remain in the existing grid preferences. Removed,
disabled or unauthorized cameras are pruned from the effective selection, the
remaining cameras keep their order, no replacement is chosen automatically and
an empty selection does not open the grid.

### Startup behavior

`AppLaunchPolicy` is a pure policy reusable by the future Kiosk Mode and is
covered by JVM tests. On a cold start with a managed session:

1. the encrypted session is loaded;
2. the live catalog is requested and the access token is refreshed if needed;
3. the catalog/authorization is validated;
4. the scoped selection is pruned against enabled cameras;
5. the grid opens with the resolved IDs and the fullscreen preference.

If there is no valid selection, the Server section remains visible. A
permanent authentication failure shows authentication; a temporary network
failure preserves the session and shows the offline/cached state. The shortcut
runs at most once per process, so a foreground resume, rotation or voluntary
exit does not reopen the grid. No cached catalog is used to authorize playback.
Standalone auto-open remains future work.

### Physical validation (2026-11-28)

- In-place debug update with `adb install -r` (same package/signature) kept the
  managed session: the app reached the managed grid without requesting login.
  It also kept the Standalone catalog, Standalone selection, managed selection
  and grid preferences. Repeated once after changing the auto-open preference.
- Cold start with a valid managed session and live catalog opened the grid in
  fullscreen, with names hidden and statistics off.
- Exiting the grid to the Server screen and returning from Home did not reopen
  the grid. A new cold start did open it again.
- Disabling **Abrir grade ao iniciar o aplicativo**, force-stopping and
  launching again kept the Server section visible; re-enabling it restored the
  shortcut.
- With the device network unavailable, a cold start preserved the session and
  showed **Offline** with the cached catalog and 2/2 selection; it did not open
  the grid, did not use the cache as authorization and did not ask for login.
- Standalone: 4 synthetic cameras, row taps at different horizontal positions,
  checkbox taps, repeated toggles and the independent **Abrir** button were
  exercised. Selection reached 4/4, survived process restart and an in-place
  APK update, and opened in the chosen order (Cam2, Cam4, Cam1, Cam3).
- Deleting Cam4 from the catalog reduced the effective selection to 3 without
  substitution; the grid opened as Cam2, Cam1, Cam3.
- Managed: row selection toggled 2/2 to 1/2 and back to 2/2 without navigation;
  **Abrir** opened the individual camera and Back returned to the list.
- Measured controls: checkbox 54x54 px, **Abrir** 101x54 px at the reference
  density; selected row fill inset 8 dp horizontally and 3 dp vertically.
- Instrumentation: credentials `PASS`; managed Keystore/session/catalog/scoped
  selection/migration `PASS`; Standalone 7 scenarios `PASS` + 1 historical
  `SKIP`. Instrumentation uses random prefs/aliases and did not clear the debug
  data.

## 5.4 Complementary interface, streams and navigation (2026-11-28)

### Auto-open diagnosis and correction

The previous shortcut was guarded by a **process-scoped boolean**
(`AppLaunchState.autoOpenAttempted`). Removing the task from Recents can leave
the Android process alive; reopening the icon therefore found the flag already
set and showed the Server screen. A new CameraListActivity created on top of an
existing task could also trigger a second Managed screen. The policy was
validated only as a pure function, not through the real task lifecycle.

The correction distinguishes process, task and Activity:

- `AppLaunchState` records the **task ID**, not the process. A new task can
  auto-open even when the previous process is still resident.
- `CameraListActivity` only attempts the shortcut when it is the **task root**.
  A launcher resume that creates CameraListActivity on top of a live task
  finishes immediately and keeps the existing screen.
- `ManagedCameraListActivity` marks the task as attempted only when it actually
  opens the grid. A temporary offline failure keeps the pending intent; the
  controlled 60 s sync (or the user's **Atualizar**) opens the grid when the
  live catalog succeeds.
- The pending intent is cancelled when the user disables auto-open, disconnects,
  changes server, selects/opens a camera, opens Standalone, backgrounds the
  Server screen or receives a definitive revocation.
- No cached catalog is used as authorization. A permanent auth failure shows
  authentication; a temporary network failure preserves the encrypted session.

Physical results:

- Cold start with network opened the managed grid in fullscreen.
- After removing task 340 with `am stack remove` while PID 4486 stayed alive,
  launching the icon created task 343 and auto-opened the grid, same PID.
  This reproduces and fixes the reported scenario.
- Home/resume with the task alive kept the same MultiActivity, no duplicate
  players and no new grid.
- Auto-open disabled, task removed and process alive: the launcher stayed on the
  Server screen.
- Offline launch (airplane mode, session valid) showed **Offline**, no login and
  no grid. After network returned, **Atualizar** synchronized the live catalog
  and auto-opened the grid.
- In-place `adb install -r` kept the managed session and preferences.

### Standalone and Managed headers

- Standalone title is **Standalone**, with a camera icon and the subtitle
  "Câmeras locais · conexão direta, sem servidor gerenciado".
- Managed title is **Servidor**, with a server icon; the second line starts with
  the host, then device, account and grid count. The connection pill remains
  beside the title.
- Both use the same header height, typography, spacing, LiveDock palette and
  navigation placement. No new color family was introduced.

### Temporary MAIN/SUB control

Android and Web now expose a compact profile control when a single camera is in
view. Defaults remain: grid = SUB, maximized = MAIN, individual = MAIN, restore
= SUB. The control is hidden in a multi-camera mosaic.

- Android: a 64x40 px pill in the grid top bar and in the individual bar, text
  `MAIN ⇄`/`SUB ⇄`; a single available profile is shown disabled without the
  arrow.
- Web: a `SUB ⇄` control in the tile controls, visible for layout 1 and for a
  maximized tile; hidden otherwise. It uses the existing `streamRole` /
  `preferredRole` implementation.
- The label reflects `effective`/`streamRole`, not only the requested profile.
  A transport fallback therefore displays the profile actually playing.
- The manual choice is memory-only, is not written to SharedPreferences, the
  database, localStorage or the server, and is cleared by a new page, another
  camera, maximize/restore, leaving the view or restarting the session.
- Android `requestManual`/`clearManual` and the Web `setStreamRole` restart the
  same single player; the old player and callbacks are released before the new
  stream starts.
- Audio interaction: a manual SUB that lacks audio may use MAIN temporarily;
  the label shows MAIN, and muting returns to the manual SUB. Android policy
  covers this in both GRID (layout 1) and INDIVIDUAL modes. The Web already had
  this behavior through `preferredRole` and now exposes it.
- Only one player is created per switch. 401/403 remain terminal; no alternate
  profile is used to bypass authorization.

### Statistics overlay and pagination

- The global statistics panel moved from the bottom bar to a compact 300 dp
  panel at the **top-end**. It is not full-width, is not clickable/focusable and
  does not intercept video gestures. The bottom audio icon remains free.
- The page indicator moved to bottom-center with 56 dp bottom margin, above the
  audio row, and the pagination arrows are 56 dp side overlays.
- Pagination shows `1 de 4` style text. Arrows are disabled and dimmed at the
  first/last page and hidden when there is one page or when fullscreen controls
  are hidden. A page change releases the previous page's players and starts only
  the current page; manual profiles reset to the default.
- Tested 4 cameras in layout 1 (4 pages), 4 cameras in layout 2 (2 pages) and 3
  cameras in layout 2 (page 2 with one camera). Page 2 of 3 cameras had one
  active player and the next arrow disabled.

### Managed persistence security review

- The unscoped legacy selection is no longer migrated to the first identity that
  reads it. It has no server/account/device provenance; the migration now
  **discards only that ambiguous selection** and keeps the encrypted session.
  The user selects again. The scoped selection remains keyed by a SHA-256 digest
  of server, username and device ID.
- Unknown or temporary authentication failures keep the encrypted session but do
  not authorize new work: sync throws, the cached catalog is not used for
  auto-open, and no player starts.
- A catalog rejection with `unauthorized`, `invalid_token` or `token_expired`
  triggers one legitimate refresh before any logout; the session is cleared only
  if the refresh itself is definitively rejected.
- Offline playback from cache is blocked once the cached playback grant
  (`playbackExpiresAt`) has expired; the session remains, but a new live sync is
  required. The Gateway still enforces 401/403.
- TTLs, revocation, backoff, cooldown and authorization were not relaxed.

### Gitleaks historical findings

The three historical findings are documentation placeholders, not live
credentials:

| Commit | File | Rule | Nature |
|---|---|---|---|
| `f0a91d3` | `docs/server/API.md` | `generic-api-key` | example account password in a JSON example |
| `32eb1e1` | `gateway/tests/README.md` | `curl-auth-user` | `viewer-a:<password>` placeholder in two curl examples |

The current files use environment variables or generic placeholders. No values
were printed, no Gitleaks allowlist was added, and history was not rewritten.
A working-tree scan and the new commits are clean; the full historical audit
remains a publication prerequisite.

### Complementary validation

- JVM: **138 tests, 0 failures, 0 errors, 0 skipped** (final complementary
  build; includes task-ID launch policy, manual profile transitions, scoped
  selection, refresh retry, expired cached grant and page-count cases).
- Instrumentation: credentials PASS; Managed Keystore/session/catalog/scoped
  selection/ambiguous-legacy-discard PASS; Standalone 7 PASS + 1 historical SKIP.
- Physical: cold start, task removal with PID retained, foreground resume,
  auto-open off/on, offline recovery, fullscreen, MAIN→SUB and SUB→MAIN on grid
  and individual, audio fallback/mute return, stats + audio, 1/2-camera pages,
  partial page, 56 dp arrows, hidden controls after timeout, headers.
- Web: `node --check monitor.js`; real `monitor.css` + `monitor.js` exercised in
  a local harness at layout 1/2 and maximized; profile button hidden in layout 2,
  visible and effective in layout 1, stats top-left not overlapping the bottom
  controls. Go tests/vet/gofmt pass. No authenticated production `/logs` or
  monitor session was used.

## 5.5 Android and Web player refinement (2026-11-28)

### Tablet connectivity diagnosis

The tablet lost app internet access while other devices remained online. Read-only
checks found Wi-Fi connected with a valid IP, gateway, default route and DNS;
private DNS unset, no VPN, no always-on VPN, airplane mode off, correct clock and
no data/power restriction. ICMP, DNS resolution and a direct TCP connection to
port 443 worked. The **global HTTP proxy was set to a loopback address on port
18080**, but nothing listened there (`Connection refused`). Apps honoring the
system proxy therefore failed while raw connectivity worked.

The proxy was not created by LiveDock: the Android tests used `adb reverse
tcp:19554`, airplane mode and local RTSP sources, never an HTTP proxy on 18080.
With the maintainer's approval, the global proxy host/port/exclusion/PAC fields
were saved and cleared. The rollback values were `127.0.0.1:18080` plus the
original host/port. After clearing, the network reported `VALIDATED`, direct
HTTPS worked and the LiveDock managed session synchronized normally. No other
network, VPN, DNS, firewall, HomeLab, Omada, NPM or production setting was
changed.

### Android pagination arrows

The 56 dp side controls keep their position and touch area. The background is a
translucent graphite (`#CC10161B`, not fully opaque), with a subtle LiveDock
green outline; the chevrons use `hp_accent`. The ripple is green, corners remain
10 dp, enabled controls are fully opaque and disabled controls use 30% alpha.
No full-width bar was added. Normal mode keeps the controls available; fullscreen
shows them only with the transient controls; one page hides them.

### Android horizontal swipe

A manual horizontal tracker on each cell complements `GestureDetector` taps:

- right-to-left goes to the next page, left-to-right to the previous page;
- minimum 64 dp, at least 1.5x horizontal dominance, at least 0.25 px/ms and at
  most 900 ms;
- starts within 20 dp of the screen edge are ignored, preserving system edge
  gestures;
- a 450 ms cooldown and a single ACTION_UP prevent multiple pages per gesture;
- taps starting on buttons/controls never enter the swipe path;
- maximized cameras and single-page grids do not paginate;
- fullscreen works with controls hidden and does not require revealing them;
- a page change releases the previous players, starts only the new page, resets
  manual MAIN/SUB and audio, and updates the page indicator.

`GridSwipePolicyTest` covers direction, dominance, distance, velocity, edge and
cooldown; physical tests changed 1→2 and 2→1 with controls visible and hidden.

### Fullscreen connection indicator

The per-cell dot moved to the top-right and is no longer tied to the transient
chrome. With **Mostrar indicadores** enabled it remains visible in normal,
fullscreen, maximized and individual views; disabling the preference removes it.
Colors remain semantic (playing accent, connecting/recovering warn, error error,
other muted), and the dot is not clickable. The individual bar received an
equivalent small dot driven by its status. No polling was added; existing render
state updates it.

### Responsive statistics

The top-end stats panel width is now `min(300 dp, screen width - 24 dp)` with a
180 dp floor, so 320/360 dp screens do not overflow. It remains non-clickable,
does not intercept gestures, stays above the audio controls and is hidden with
the fullscreen controls. The statistics timer in the Web player now runs only
while statistics are enabled.

### Autonomous network recovery

`ManagedCameraListActivity` registers a default-network `ConnectivityManager`
callback while resumed and unregisters it on pause. Availability/capability
changes debounce for 1.2 s and trigger one controlled sync; the existing 60 s
sync remains a fallback. The callback does not require public internet
validation, only an available default path to the authorized server. The pending
auto-open intent survives the offline sync and is consumed only when the grid
opens. Physical test: app started offline, task 13/PID 5972, no app taps; network
became available at ~38 s and the grid opened automatically ~6 s later in the
same task/PID. It did not ask for login or use the cached catalog as
authorization.

### Web player pagination and controls

- Selection is no longer truncated when the layout shrinks. It keeps up to 12
  cameras and their order; pagination shows the visible page.
- `monitor-pagination.js` is a small dependency-free helper used by the player
  and by `scripts/ci/check-monitor-pagination.js`. Page size is
  `min(layout, 6)`; this is a deliberate Web resource protection, not a claim of
  twelve simultaneous WebRTC/HLS sessions. Examples: 4/layout 1 = 4 pages,
  4/layout 2 = 2, 6/layout 2 = 3, 8/layout 4 = 2, 12/layout 4 = 3,
  12/layout 6/9/12 = 2.
- Side arrows are 56 px, green with a translucent dark background, and a
  `N de M` indicator sits above the bottom controls. They hide for one page,
  while maximized or in PiP, and in fullscreen until controls are revealed.
- Next/previous clamp at the edges. A page change releases WHEP/HLS/video
  sessions, invalidates timers/listeners/callbacks, clears audio, resets MAIN/SUB
  and starts only the new page. Page state and manual MAIN/SUB are not persisted.
- A layout change preserves the first visible camera when possible; removing
  cameras clamps the page. PiP is an explicit exception: page/maximize changes
  are blocked while PiP is active.
- Keyboard ArrowLeft/ArrowRight work only while the monitor stage has focus and
  are ignored on inputs/selects/editables. Touch swipe uses Pointer Events with
  the same horizontal-dominance threshold; vertical scroll and pinch-zoom remain.
- Fullscreen now reveals the stage bar, tile controls and pagination on pointer
  move/tap and hides them after 4 s. The per-tile dot remains; no full-width
  permanent bar is added. The Fullscreen API still requires a user gesture;
  immersive mode remains the fallback.
- Web indicators are a persisted user preference and drive the small dot. Stats
  remain optional/off by default for new configurations, compact at the top of
  the tile, and do not block the controls.
- MAIN/SUB remains the existing `streamRole`/`preferredRole` implementation: the
  control is visible in layout 1 or maximized, reflects the effective role,
  resets to SUB on restore, and never bypasses authorization. WHEP/WebRTC and
  HLS selection are unchanged.
- Responsive harness checks at 360, 390, 768, 1024, 1280 and 1920 px found no
  horizontal document/grid overflow; page arrows and indicator stayed inside the
  viewport at 360 px. This was a local CSS/JS harness, not an authenticated
  server session.

### Validation summary

- Android: 138 JVM tests, 0 failures/errors/skips; lint 0 errors/81 warnings;
  debug and unsigned release builds; instrumentation PASS (Managed selection
  ambiguity discard included).
- Go: test/vet/gofmt PASS; `GOTOOLCHAIN=go1.26.11` dependency audit PASS; JS
  syntax, vendor hashes and pagination tests PASS.
- Physical: connectivity/proxy fix, cold/warm task auto-open, foreground resume,
  autonomous offline recovery, swipe both directions with controls visible and
  hidden, page boundaries, arrows, fullscreen dot on/off, stats/audio, headers,
  MAIN/SUB, audio fallback and page changes.
- Web: local harness with real CSS/JS; 1/2/4 layouts, four cameras, page 2
  partial/invalid clamping, manual role visibility, stats placement,
  responsive widths. No authenticated production/dev monitor, `/logs`, WHEP or
  HLS session was used in this round.

## 5.6 Development deployment and integrated Web homologation (2026-11-28)

The maintainer approved the Android visual interface. The current branch was
deployed only to the authorized development environment; production, LXC 125,
NPM, DNS, firewall, VPN, Proxmox and camera configuration were not changed.

### Pre-deployment and backup

- The environment identity was confirmed as the dedicated development
  container with native installation and the expected MediaMTX gateway.
- Baseline: Server `0.1.0-alpha.2-07f.1`, MediaMTX v1.21.4, SQLite integrity
  `ok`, 1 user, 2 cameras, 2 sources, 4 devices and 1 session.
- A private pre-deployment checkpoint was created inside the environment with a
  consistent SQLite online backup, encrypted configuration/master key copies,
  units, rotate profiles, current binary and checksums. The backup integrity was
  `ok` and the counts matched. The checkpoint is not copied to this repository
  or to the Mac.
- The native installer created additional rollback checkpoints before each
  activation. No database, master key, credential or private configuration was
  transferred out of the environment.

### Build and deployment

- Server built from the current branch HEAD with Go 1.26.11, `-trimpath`,
  `-buildvcs=false` and `-X main.version=...`; Go test, vet, gofmt and the pinned
  dependency audit passed.
- JS/Web checks, context/secrets/scripts/workflows/tool-versions, release
  policy, Android identity and Gitleaks were run. The historical Gitleaks
  findings remain the three documentation placeholders already recorded.
- First deployment from `24277a8`: `0.1.0-alpha.3`; the server binary SHA-256
  was `f823652242faa7c539ca33aa8218f3227df06cefff7945926480041879135fb7`.
- Integrated Web homologation found a blocker: with statistics off, the audio
  probe stayed disabled because it depended on the statistics poll. A one-shot
  3.1 s probe timer was added in `4fcab42` and deployed as development hotfix
  `0.1.0-alpha.3.1` with binary SHA-256
  `4cf0f9948189dd14f0e2b6ec3877c598147ed1a97ba5f76afabc92897580cb51`.
- Admin and release-verifier CLI binaries were rebuilt for the new slot to
  preserve the existing operational tooling.
- Services stayed active; `healthz` and login returned 200; the new
  `monitor-pagination.js`, `monitor.js`, `monitor.css` and `app.css` were served
  with hashes matching the source tree; SQLite integrity remained `ok` and
  users/cameras/sources/devices were preserved. The Web login created an
  additional session; no user, camera or permission was changed.

### Integrated Web results

With the maintainer's manual authenticated session (no credentials or cookies
were read by the agent):

- `/monitor` loaded with the authorized cameras.
- Layout 1 selected, WebRTC live video 1280x720, green dot, page `1 de 2`.
- Next page released the first tile/video and started the second camera; only
  one video element remained.
- Layout 1 profile control showed SUB; manual SUB→MAIN switched to 3840x2160 and
  back to SUB 704x480; page stayed on 2/2.
- Maximize showed MAIN 3840x2160; manual MAIN→SUB; restore returned to SUB and
  preserved page 2/2.
- Audio via HLS worked with statistics on (4K HLS, unmuted, volume 0.7,
  "Silenciar"); mute returned to WebRTC SUB 704x480.
- With statistics off, the hotfix made the audio action available as
  "Áudio via HLS" instead of remaining stuck on the probe.
- Statistics rendered at the tile top without overlapping the bottom controls.
- Picture-in-Picture entered and exited explicitly; the page returned cleanly.
- `/logs` loaded authenticated; the five filters, Atualizar and the
  auto-refresh checkbox were inline on the large viewport with no horizontal
  overflow. Filtering by service worked; auto-refresh reloaded the page after
  the 15 s interval and was then disabled again.
- Fullscreen API activation could not be exercised by the automation browser
  (user-activation restriction); the explicit button remains available for the
  maintainer's visual test. Synthetic PointerEvent swipe did not move the page;
  the real touch gesture remains for manual verification. Arrow navigation,
  keyboard binding and pagination were exercised.
- The monitor state was reset to default (no selected cameras, layout 2, stats
  off) after testing, and sessions/tiles were closed.

### Android after the Server update

The existing debug package was not cleared or reinstalled. The managed session
remained valid, the catalog loaded, cold start auto-opened the grid in
fullscreen, both cameras played SUB, maximizing switched to MAIN, and the
previous page/auto-open behavior remained intact. No Android code was changed
for this deployment.

### Residual limitations

- Fullscreen API and real-touch swipe require manual visual confirmation in the
  maintainer's browser; the automation browser could not grant the user
  activation.
- Safari/iOS and 12 simultaneous Web sessions remain untested.
- The Web active page limit remains six for 9/12 layouts; it is configurable in
  the pagination model but not promoted to a higher default without
  homologation.
- H.265/Main10, relay, software decoding, cooldowns and long soaks remain
  Alpha.3D.

## 5.7 Final Web UX deployment (2026-11-28)

### Pagination arrows

The chevrons were typographic `‹`/`›` characters inside a 56 px button with
`font-size: 2rem`, `line-height: 1` and grid centering. The glyph baseline and
side bearings made the visible mark look off-center, and the buttons sat 10 px
from the stage edge. They are now inline SVG icons with a 24x24 viewBox, explicit
24x24 dimensions, `stroke="currentColor"` and a 2.4 stroke width, centered by
flex `align-items/justify-content: center`. Buttons remain 56x56, use the
LiveDock green, graphite translucent background, 1 px green outline, 10 px
radius, green active state and 32% disabled alpha; side margins are 14 px.
Left/right geometry is symmetric and the SVG center offset is 0 px on both.

### Double-click maximize

The cause was not event interception: the monitor had **no `dblclick` listener**
on the tile/video, only the explicit Maximizar button. Added a `dblclick`
listener on the `<video>` and a touch double-tap detector (two pointerups within
320 ms and 30 px). A 450 ms de-duplication guard prevents the browser `dblclick`
and the touch double-tap from toggling twice. Double-click/restore preserves the
page, follows SUB→MAIN→SUB and does not fire on controls because the listener is
on the video, not on the tile or buttons. `touch-action: manipulation` avoids
double-tap zoom. The explicit Maximizar/Restaurar button remains.

Live page validation: dblclick on the video maximized MAIN (2560x1440) while the
page stayed 1/2; a second dblclick restored SUB (1280x720) and page 1/2.
Buttons were untouched.

### /logs filter alignment

The checkbox and button were independent flex items, so the checkbox could stay
on the field row while the button wrapped, and the inherited 16 px label font
made the checkbox look larger and lower. They are now grouped in
`.logs-actions`, a 44 px flex pair with 12 px gap, `align-self: flex-end` and
vertical centering. The checkbox label is 13.6 px (`.85rem`) with a 44 px
interactive row; no global checkbox or field font was changed. At 1280/1920 px
the five filters and the action pair are on one line; at 1024/768/390/360 px they
wrap naturally with the checkbox and button remaining together. No horizontal
overflow at 360–1920 px in the component harness.

### Deployment

- Final deployment: `0.1.0-alpha.3.3`, built from `e0208d2`; server SHA-256
  `3e048f2ebe5fe092a5aec63a6eedd30da73808ee81f65377c2d99fa16293c8f5`.
- Arrow/double-click change: `4b23463`; logs alignment: `e0208d2`.
- Native checkpoint before activation: `checkpoint.wNujxbBj`.
- Services active; health/login 200; served `app.css`, `monitor.js` and
  `monitor.css` hashes match the source tree; SQLite integrity `ok`; users,
  cameras, sources and devices unchanged; sessions preserved.
- Android was not changed; the approved debug app still auto-opens the managed
  grid with the existing session.

### Residual limitations

- Real mouse double-click and touch double-tap are represented by a real DOM
  `dblclick` in the live page; manual visual confirmation is still recommended.
- Fullscreen API activation could not be exercised by the automation browser;
  the explicit control remains.
- Live responsive checks were performed at a 776 px CSS viewport plus a component
  harness for 360–1920 px; Safari/iOS and 12 simultaneous streams remain
  untested.

## 5.8 Final review, integration and CI (2026-11-28)

The maintainer expressed approval of the Android and Web interfaces and
authorized the final review, the push and the pull request. The review covered
the whole Alpha.3B change set against `develop` (`071d639`), not only the last
commit: the Android grid rewrite, the managed session/selection work, the Web
player and pagination, the `/logs` corrections and all documentation.

### Findings by severity

- **Critical:** none.
- **High:** none.
- **Medium:** none proven.
- **Low:** four items, listed below.

Candidates that were investigated and dismissed with evidence:

- **Double-click:** the tile had no `dblclick` listener at all. There was no
  overlay, swipe or fullscreen interception; the defect and its correction are
  recorded in 5.7. Verified again in the live page.
- **Double tap versus page gesture:** the Web page change uses a 350 ms guard
  plus `swipeDirection` and the Android grid uses `PAGE_GESTURE_COOLDOWN_MS`
  (450 ms) in both single and double tap handlers, so a page change cannot be
  interpreted as maximize or the reverse.
- **Android cell click:** `setOnClickListener` exists for accessibility only.
  The custom touch listener consumes the events and never calls `performClick`,
  so a physical double tap is handled once by `GestureDetector`.
- **Web preference isolation:** the storage key is
  `livedock.monitor.v1.<user-id>`, so two accounts in the same browser do not
  share layout, selection, volume or statistics.
- **Android selection isolation:** the persisted selection is keyed by the
  SHA-256 of server base, username and device id. A legacy unscoped key is
  discarded instead of being attributed to a new identity.
- **Concurrent token renewal:** `ManagedRepository` serializes refresh with a
  process-wide lock, renews 90 s before expiry, retries a rejected access token
  once and clears the encrypted state only for the codes listed in
  `ManagedAuthPolicy`.
- **Playback limits:** Android `MAX_SIMULTANEOUS_PLAYERS` and Web
  `WEB_ACTIVE_LIMIT` are independent constants, both defaulting to six. The
  visual capacity (layout 9/12) is a separate value, so the limit can be raised
  per platform in the future without changing the grid model.
- **Hidden playback:** Android releases the players in `onStop`, Web stops all
  transports on `visibilitychange`, `pagehide` and logout, and both deny
  playback after revocation or a lost session.

Low-severity items (accepted for this integration):

- `POST`/`GET /api/v1/monitor/cameras` returns 401 for an expired session, which
  the Web player treats as terminal (stops everything and redirects to login).
  A 403 is treated as an ordinary failure: playback is stopped after two
  consecutive failures and the 20 s poll keeps retrying instead of clearing the
  session. Authorization is never bypassed and no media is started; the
  behavior is conservative, but a terminal treatment for 403 would be clearer.
- The Web audio probe resets `hasAudio` on every `playing` event. For an HLS
  stream with muxed audio this could hide the audio action after a rebuffer.
  The behavior predates this branch, was not reproduced in the live test and was
  not changed.
- `server/scripts/build.sh` still defaulted to `0.1.0-alpha.2` while the planned
  official Server version is `0.1.0-alpha.3`. **Corrected** in this round (see
  below).
- The debug APK is not byte-reproducible because the debug signature carries a
  random salt: a rebuild of the same source produced
  `4b6e2601ecd937300e93a43e07e54308c44cfbd3ea241eb1fb0540064127cb1e` where the
  previous build produced `ad18d27a…`. The functional identity
  (`0.1.0-alpha.3`, versionCode 3, same package and permissions) is unchanged.
  APK integrity for a release must come from the signed artifact and its
  checksum, not from a rebuild.

### Correction applied in this round

Only one inconsistency was corrected, and it does not change the approved
interface or any runtime behavior:

- `server/scripts/build.sh` default version `0.1.0-alpha.2` → `0.1.0-alpha.3`
  (the planned official Server version), with the `server/README.md` examples
  updated and a note that `0.1.0-alpha.3.1`, `.2`, `.3` are intermediate
  development revisions, not official releases. The CI always passes the
  version explicitly, so the pipeline behavior is unchanged.

### Versioning boundaries

- Android: `0.1.0-alpha.3`, versionCode 3 (official plan). The debug package
  keeps the `.debug` suffix and the `LiveDock Dev` label.
- Server: planned official `0.1.0-alpha.3`. The development environment was
  deployed with intermediate revisions `0.1.0-alpha.3`, `.1`, `.2` and `.3`; the
  `.N` suffix is only a development revision identifier.
- No tag, release, signed artifact or official Server bundle was produced.
- The `livedock-admin` and `livedock-verify-release` tools are built from the
  same commit as the Server to keep the operational tooling aligned.

### Final automated validation

| Check | Result |
|---|---|
| Android `testDebugUnitTest` (forced rerun) | 138 tests, 0 failures, 0 errors, 0 skipped |
| Android `lintDebug` (forced rerun) | 0 errors, 81 warnings |
| `assembleDebug` / `assembleRelease` | success; release unsigned |
| `check-android-identity.sh` | `ANDROID_IDENTITY=ok`, Alpha.3, versionCode 3, unsigned |
| Instrumentation (`CredentialInstrumentation`) | PASS |
| Instrumentation `-e suite managed` | PASS |
| Instrumentation `-e suite standalone` | 7 PASS, 1 SKIP (historical isolated package) |
| Go `test ./...` | PASS |
| Go `test -race ./...` | PASS |
| Go `vet` / `gofmt` | PASS |
| `check-js.sh` (syntax, pagination, vendor hashes) | PASS |
| Color tokens / contrast | 18 mappings, 20 pairs at WCAG AA |
| Android icon audit | PASS |
| `check-context`, `check-secrets`, `check-scripts`, `check-workflows` | PASS |
| `check-tool-versions`, `check-release-policy`, `check-compose` | PASS |
| `check-dependencies.sh` with Go 1.26.11 | `No vulnerabilities found` |
| `test-server-signing.sh` (disposable Ed25519) | PASS |
| Gitleaks on `origin/develop..HEAD` | no findings |
| Gitleaks full history | 3 historical documentation placeholders |

### Residual limitations

- Fullscreen API activation and a real-touch swipe/double tap were validated by
  DOM events and geometry, not by a physical gesture in the automation browser.
- The authenticated `/logs` responsive check used the component harness below
  1881 px; the live viewport was 776 px in this session.
- Safari/iOS, 9/12 simultaneous Web players and long soaks remain Alpha.3D.
- Instrumentation used the existing debug package and isolated fixtures; no
  application data was cleared.

## 6. Residual limitations and risks

- Layouts 9 and 12 show all positions but only six players are active; 9/12
  simultaneous decoding is not supported or claimed. With fewer than six
  cameras the extra positions remain empty; the layout dialog shows an
  explanatory note and a utilization hint suggests the 6 layout. A future
  adaptive layout could fit active cells more tightly, but that is a UX
  improvement, not an integration blocker.
- The six-player limit is evidence-based on the reference tablet; lower-end
  devices may need a lower limit in Alpha.4B.
- The limit is centralized in `GridSpec`/`gridPage` through the `activeLimit`
  parameter (default 6). A future device profile can request 9 or 12 without
  changing the layout or player architecture; the UI/device policy and new
  homologation remain future work.
- Managed physical homologation, real-camera H.265, Main10, relay, software
  decoder, 10/20/30-min cooldown and 6-camera soak/thermal testing remain for
  Alpha.3D.
- Audio uses only the per-player ExoPlayer volume and never changes the global
  Android volume (`AudioManager`/`setStreamVolume` are not called). Audio focus,
  ducking and interruption were not implemented/rehomologated, so another app
  may play simultaneously; this remains Alpha.3D work.
- Splash visual confirmation is limited by the device capture/starting-window
  behavior.
- Crop clipping was validated by view geometry; final visual review on more
  hardware is advisable.
- The GitHub URL in **Sobre** points to the planned public repository; it will
  resolve only after authorized publication.
- `surface`/`SurfaceView` remains the video path; no transcoding, FFmpeg or
  software decoder was added.
- The standalone instrumentation suite depends on the historical isolated
  package for one preference-isolation scenario; it was explicitly skipped.
- No production or official artifact was signed, updated or distributed.
- Device revocation was not executed against the maintainer's server; it would
  alter production authorization. The clearing policy is covered by JVM policy
  and repository tests and preserves the existing server behavior.
- The maintainer confirmed that the official `app.livedock.android` Alpha.2
  package was removed voluntarily from the reference device. Its absence is not
  a failure of the update procedure. This activity did not restore, reinstall or
  read its data; only `app.livedock.android.debug` was used.
- Auto-open was implemented and validated for Managed only, as authorized;
  Standalone auto-open remains future work.
- The `/logs` filter layout correction is a separate web commit and is not part
  of the Android artifact.
- A Web `403` on the monitor poll stops the players but does not end the
  session; only `401` redirects to login. No media is played in either case.
- Debug APKs are not byte-reproducible because the debug signature carries a
  random salt. Integrity of a release depends on the signed artifact and its
  checksum, never on rebuilding the same source.
- Development Server revisions use a numeric suffix (`0.1.0-alpha.3.1`, `.2`,
  `.3`). They are intermediate identifiers for the development environment and
  are not official releases.

## 7. Security note: local test key

During the final Gitleaks scan, an **untracked** EC private key pair
(`auto.key`/`auto.crt`) was found in the worktree root. `.gitignore` already
ignored the key; it was never staged or committed. The values were not displayed.
The origin was identified: MediaMTX generated a local self-signed
`CN=mediamtx` certificate pair when it was started from the worktree root during
synthetic fixture testing. It was not used by the application, CI or release
pipeline. Both files were moved with mode `0600` to an approved temporary
quarantine directory outside the repository. The root paths are now explicitly
ignored by `.gitignore`, and fixture instructions keep MediaMTX in a temporary
directory. After quarantine, `scripts/ci/check-secrets.sh` reported **no
leaks**. The maintainer should delete or review the quarantined files; they are
outside the repository and are not part of the commit.

## 8. Files changed

Main implementation:

- `android/app/src/main/java/app/livedock/android/GridLayoutPolicy.kt` (new)
- `android/app/src/main/java/app/livedock/android/GridPreferences.kt` (new)
- `android/app/src/main/java/app/livedock/android/AspectRatioFrameLayout.kt` (new)
- `android/app/src/main/java/app/livedock/android/AboutDialog.kt` (new)
- `android/app/src/main/java/app/livedock/android/AppLaunchPolicy.kt` (new)
- `android/app/src/main/java/app/livedock/android/managed/ManagedSelectionScope.kt` (new)
- `MultiActivity.kt` (grid rewrite, settings, defaults)
- `MainActivity.kt` (individual bar, statistics, About)
- `ManagedCameraListActivity.kt` (server screen)
- `CameraListActivity.kt` (Standalone list/routing)
- `CameraEditActivity.kt` (form behavior)
- `standalone/CameraRegistration.kt`, `standalone/StandaloneRepository.kt`
- `AndroidManifest.xml` (grid theme)
- `managed/ManagedSessionStore.kt`, `managed/ManagedRepository.kt`,
  `managed/ManagedAuthPolicy.kt`, `managed/ManagedContracts.kt`
- `item_camera.xml`, `bg_camera_row.xml`, `bg_camera_row_selected.xml`,
  `ic_play.xml`, `ic_camera.xml`, `activity_multi.xml`, `activity_main.xml`,
  `activity_managed_cameras.xml`, colors, strings and instrumentation tests
- `AppLaunchPolicyTest.kt`, `ManagedRepositoryTest.kt`,
  `ManagedSelectionScopeTest.kt`, `GridPreferencesTest.kt`,
  `PlaybackProfilePolicyTest.kt`, `GridLayoutPolicyTest.kt`,
  `GridSwipePolicy.kt`/`GridSwipePolicyTest.kt`, `bg_page_arrow.xml`
- `AndroidManifest.xml` (ACCESS_NETWORK_STATE), network callback and task-aware
  auto-open in `ManagedCameraListActivity.kt`, `CameraListActivity.kt`

Web corrections:

- `server/internal/web/static/app.css` — `/logs` filters and refresh controls
  inline on wide screens with responsive wrapping (commit `502ca35`).
- `server/internal/web/static/monitor.js`, `monitor.css`,
  `monitor-pagination.js` — temporary MAIN/SUB, pagination, transient
  fullscreen controls, indicators, stats above the controls.
- `server/internal/web/templates/monitor.html`, `base.html` — page arrows,
  indicator and indicators preference.
- `scripts/ci/check-monitor-pagination.js`, `scripts/ci/check-js.sh` — Web
  pagination/swipe regression tests.
- `MultiGridLayout.kt` and `MultiGridLayoutTest.kt` removed/replaced by
  `GridLayoutPolicy.kt` and `GridLayoutPolicyTest.kt`

Documentation:

- `docs/audits/ALPHA-03B-ANDROID-UX.md` (this report)
- `docs/android/GRID-PREFERENCES.md`
- `docs/architecture/decisions/ADR-0003-GRID-LAYOUTS.md`
- `AI-START.md`, `CHANGELOG.md`, `ROADMAP.md`, `README.md`,
  `README.pt-BR.md`, `docs/android/CURRENT-STATUS.md`,
  `docs/android/USAGE.md`, `docs/android/TESTING.md`,
  `docs/android/PERFORMANCE.md`, `docs/android/PLAYBACK-RECOVERY.md`

## 9. Git and rollback

Final state: branch `agents/alpha-03b-interface`. Existing commits `1e52e65`,
`509cf8f`, `502ca35`, `cef1eb0`, `3a800aa`, `5a9fee4`, `ab15966`, `b3b06a0`,
`ee940a1`, `cde4d38`, `7507804`, `4fcab42`, `c5136aa`, `4b23463`, `e0208d2` and
`5128605` were preserved. This round adds the final review documentation and the
version-default correction, followed by the authorized push of the branch and a
pull request to `develop`. The development Server was deployed through `0.1.0-alpha.3`,
`0.1.0-alpha.3.1`, `0.1.0-alpha.3.2` and `0.1.0-alpha.3.3`; the environment was
not modified during the review. No merge, tag, release, official signature or
force push was performed. The debug package data is intentionally preserved for
the maintainer's visual test; it was not cleared.
Rollback of the development deployment: use the native checkpoint created
before the last activation; the pre-deployment checkpoint is documented in the
private operational record. Rollback of the repository: return to `ee940a1`
for the state before the player refinement; keep `502ca35` for the web `/logs`
fix. Returning to `071d639` drops all Alpha.3B work.
The maintainer confirmed that the official `app.livedock.android` Alpha.2
package was removed voluntarily from the reference device; its absence is not a
failure of the update procedure. This activity did not restore, reinstall or
read it. The preserved Alpha.1/Alpha.2 artifacts were not modified.

## 10. Final state

**ALPHA.3B — APROVADA PELO MANTENEDOR, REVIEW CONCLUÍDO, EM INTEGRAÇÃO POR PULL
REQUEST PARA `DEVELOP`; MERGE AGUARDA AUTORIZAÇÃO.**

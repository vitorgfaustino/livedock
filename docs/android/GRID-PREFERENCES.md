# LiveDock APP — grid layouts and preferences

BETA.2 separates the visual layout, the selection (up to 12 cameras),
and the maximum number of active native players per page.

## Visual capacity and active players

| Layout | Landscape grid | Portrait grid |
|---|---|---|
| 1 | 1x1 | 1x1 |
| 2 | 2x1 | 1x2 |
| 4 | 2x2 | 2x2 |
| 6 | 3x2 | 2x3 |
| 9 | 3x3 | 3x3 |
| 12 | 4x3 | 3x4 |

In Grid settings, choose Economy (2), Light (4), Balanced (6, default),
Performance (9) or Advanced (12). The page size is the smaller of the chosen
layout and the profile limit. Empty positions have no player. Choose a lower
profile if decoding is unstable on the device. Grid playback favors SUB;
maximizing favors MAIN. Each camera keeps its own fallback and reconnection.

## Preferences

The preferences are stored in the existing `livedock` SharedPreferences, separate
from credentials and managed tokens.

| Key | Values | Default |
|---|---|---|
| `grid_layout_landscape` | 1, 2, 4, 6, 9, 12 | resolved from selection on first use |
| `grid_layout_portrait` | 1, 2, 4, 6, 9, 12 | resolved from selection on first use |
| `grid_orientation` | `AUTO`, `PORTRAIT`, `LANDSCAPE` | `AUTO` |
| `grid_show_names` | boolean | `false` |
| `grid_show_indicators` | boolean | `true` |
| `grid_show_stats` | boolean | `false` |
| `grid_start_fullscreen` | boolean | `true` |
| `grid_fit_mode` | `FIT`, `CROP` | `FIT` |
| `grid_auto_open` | boolean | `true` |
| `grid_active_limit` | 2, 4, 6, 9, 12 | 6 |
| `grid_rotation_seconds` | 0 (off) or 3–600 | 0 (off) |
| `grid_rotation_value` | 3–600 | 30 |
| `wallmount_enabled` | boolean | `false` |
| `wallmount_restore_selection`, `wallmount_restore_layout` | boolean | `true` |
| `wallmount_keep_screen_on`, `wallmount_hide_controls`, `wallmount_block_interactions` | boolean | `true` |
| `wallmount_allow_maximize` | boolean | `false` |

Only absent keys use these defaults. Existing explicit values are preserved
across in-place updates.

The two layouts are independent, so rotating the tablet does not overwrite the
other orientation. `FIT` preserves the stream aspect ratio. `CROP` is an explicit
fill option and can clip the image.

No MAIN/SUB fallback, audio intent, credential, token or temporary page state is
persisted in these preferences. The manual MAIN/SUB control is memory-only and
is not written to SharedPreferences, the catalog database or the server. The current page and maximized camera are kept
only in the activity state and are restored only while the camera remains
authorized and playback was not explicitly stopped.

## Paging and page controls

With twelve cameras in layout 12, the Balanced profile uses two pages of six;
Advanced uses one page of twelve. Manual paging uses the side arrows or a
horizontal swipe when interactions are enabled. Automatic rotation can be
enabled with any interval from 3 to 600 seconds (quick choices: 5, 15, 30, 60
and 120). It skips pages without playable cameras and wraps to the first
eligible page. Short intervals can be less suitable for HLS because of
initialization and buffering. Previous players are released before opening the
next page in staggered order. Rotation pauses while a camera is
maximized, a dialog holds focus, the grid is in the background, or the grid is
being edited. Restoring the grid returns to the page containing the maximized
camera.

`wallmount_pin_screen` defaults to false and stores whether Wallmount should
request Android screen pinning when it activates. The PIN and screen pinning
are complementary: the PIN authorizes LiveDock actions, while screen pinning
uses the native Android confirmation and can be left with the system gesture.
The app reports the effective lock-task state and never claims pinning when the
system did not confirm it.

`wallmount_unlock_seconds` accepts 0 (always ask), 30, 60 (default) or 300.
The authorization deadline uses `SystemClock.elapsedRealtime()`, lives only in
memory, and is cleared on background, app exit, Wallmount exit, PIN change or
manual re-lock. The PIN verifier prefers a non-exportable Android Keystore HMAC
key; PBKDF2 records from earlier BETA.2 builds are verified once and migrated.

BETA.2 does not preload the next rotation page. Reusing player objects, keeping
playback buffers alive or waiting for the first frame are not pre-connection.
Pre-connection, adaptive preloading, decoder reuse, faster page transitions and
temporarily retained MediaMTX connections are BETA.3 priorities and are not
implemented in this version.

## Auto-open

`ManagedCameraListActivity` opens the grid automatically only for a new
application task, after a live catalog sync, when `grid_auto_open` is on and a
valid selection exists. A task-scoped ID plus the launcher `isTaskRoot` check
distinguishes a new utilization session from a launcher resume. Offline keeps
the intent pending; a successful live sync opens the grid. A cached catalog is
never used as authorization. The intent is cancelled by an explicit navigation,
disconnect, server change, auto-open disablement, task end or definitive
revocation. A `ConnectivityManager` default-network callback (1.2 s debounce)
retries the sync when connectivity returns; the 60 s loop remains a fallback and
there is no high-frequency polling.

## Wallmount and basic kiosk

Open a Standalone or Managed grid and select **Settings → Wallmount**. Enable
Wallmount and choose automatic opening and selection/layout restoration. The
existing orientation, performance, names and indicators apply. The mode opens
immersively. Keep-screen-on applies while the grid is foregrounded and playing.
Managed Wallmount requires a live catalog on open and resume. Standalone checks
that the restored cameras and their sources are still enabled locally.

With the interaction lock enabled, the grid presents a **Wallmount controls**
button. If enabled, the local PIN protects settings, layouts, exit and managed
disconnection. Set a PIN of 6–12 digits after enabling Android screen security.
Five failed attempts impose a 30-second wait. **Recover** asks Android to verify
the device screen credential and clears the local PIN. After device credential
recovery, reopen the controls and set a new PIN. If Android screen security was
removed, the owner can re-enable it and use the recovery flow. If the owner has
lost access to Android itself, follow the device owner's official recovery
instructions. Clearing LiveDock data in Android settings is a last resort and
removes local cameras, credentials and preferences.

**Pin screen** asks Android to use its optional screen pinning feature. Follow
system instructions to unpin before exiting. The app offers a local interaction
lock. Corporate managed kiosk requires separate Android provisioning.

Automatic grid opening runs when the user launches a new app task. On an Android
restart, launch LiveDock after unlocking the device to revalidate and restore
the grid. Automatic app launch at boot is outside BETA.2.

## Safe limits and validation

The policy is covered by `GridLayoutPolicyTest` and `GridPreferencesTest`.
Historical Alpha.3B physical validation selected 12 cameras and confirmed six active players on page
1 and six different active players on page 2. Page changes, orientation changes,
maximization and background restoration were exercised with local synthetic
streams. See [ALPHA-03B-ANDROID-UX](../audits/ALPHA-03B-ANDROID-UX.md).

# LiveDock APP — grid layouts and preferences

This document describes the Alpha.3B grid model, the safe playback limit and the
preferences that can be reused by the future Kiosk Mode. It is not a claim of
simultaneous decoding capacity.

## Visual capacity and active players

| Layout | Landscape grid | Portrait grid | Active players per page |
|---|---|---|---|
| 1 camera | 1x1 | 1x1 | 1 |
| 2 cameras | 2x1 | 1x2 | 2 |
| 4 cameras | 2x2 | 2x2 | 4 |
| 6 cameras | 3x2 | 2x3 | 6 |
| 9 cameras | 3x3 | 3x3 | 6 |
| 12 cameras | 4x3 | 3x4 | 6 |

The layout is the number of visible positions. The active-player limit is six,
the maximum observed in the Alpha.3A/Phase 01E evidence. Layouts 9 and 12 show
all positions but use pages of at most six cameras. Page 2 reuses the same six
player slots; players from the previous page are released. Positions without a
camera remain visibly empty and never start a player.

A 12-position layout therefore means "twelve visible positions with two pages of
six active players", not twelve simultaneous RTSP sessions. Devices and codecs
may support less than six; the limit is a safety bound, not a hardware
guarantee. The policy accepts an `activeLimit` parameter, so a future device
profile can request 9 or 12 without changing the layout model; that requires new
homologation and a UI/device policy.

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

The page size is the selected layout capacity capped by the six-player active
limit. Examples: 4 cameras in layout 1 use 4 pages; 4 in layout 2 use 2 pages;
6 in layout 2 use 3 pages; 8 in layout 4 use 2 pages; 12 in layout 6, 9 or 12
use 2 pages (the 9/12 layouts still paginate at six active players). The page
indicator uses `N de M`; 56 dp side arrows with a translucent graphite
background, LiveDock-green chevrons and a green pressed state are disabled at the
first/last page, and all page controls are hidden when there is one page or when
fullscreen controls are hidden. A horizontal swipe also changes pages (right to
left = next, left to right = previous), including with fullscreen controls
hidden; it requires 64 dp, horizontal dominance, velocity and a 450 ms cooldown,
and ignores gestures starting at the screen edges. A page change releases the
previous players and starts only the current page with the default SUB profile.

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

## Kiosk readiness

The same values are ready for Alpha.4A:

- a default grid can read the current selection and persisted layouts;
- `MultiActivity` accepts `EXTRA_START_FULLSCREEN` and reads
  `grid_start_fullscreen`;
- the grid already supports orientation locking and `FLAG_KEEP_SCREEN_ON` while
  playing;
- state restoration after background uses the authorization and session rules
  above;
- the connection dot remains visible in fullscreen when `grid_show_indicators`
  is on, without polling;
- statistics use a width limited to the screen and stay above the interactive
  controls.

Alpha.3B does **not** register a launcher, a boot receiver, Device Admin, Lock
Task Mode or a PIN. Those remain Alpha.4A scope.

## Safe limits and validation

The policy is covered by `GridLayoutPolicyTest` and `GridPreferencesTest`.
Physical validation selected 12 cameras and confirmed six active players on page
1 and six different active players on page 2. Page changes, orientation changes,
maximization and background restoration were exercised with local synthetic
streams. See [ALPHA-03B-ANDROID-UX](../audits/ALPHA-03B-ANDROID-UX.md).

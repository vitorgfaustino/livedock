# ADR 0003 — Grid visual capacity, six active players and pagination

**Status:** implemented in Alpha.3B, awaiting maintainer review.
**Date:** 2026-11-27.
**Context:** LiveDock APP Standalone and Managed grid.

## Problem

The historical grid exposed only 1, 2, 3, 4 and 6 slots and started every
visible slot. Alpha.3B asked for 1, 2, 4, 6, 9 and 12 layouts, but the available
evidence supports six simultaneous players as the observed maximum and does not
homologate 9 or 12 decoders. Removing the six-player limit without protection
would allow excessive decoders, memory use and hardware failure.

## Decision

1. Separate the visual layout from playback capacity. Layouts 1, 2, 4, 6, 9 and
   12 position the visible cells; the active player limit is six.
2. Use pages of `min(layout capacity, 6)` cameras. Layouts up to 6 have one page
   of their own size; layouts 9 and 12 use pages of six.
3. Start only cameras on the current page. Empty positions remain explicitly
   empty. Changing pages releases players from the previous page before opening
   the next page.
4. Persist landscape and portrait layouts independently and expose automatic,
   portrait and landscape orientation preferences.
5. Keep aspect ratio by default (`FIT`); offer `CROP` as an explicit preference.
6. Keep the grid preference store separate from credentials and temporary
   MAIN/SUB/audio state. Reuse the values in the future Kiosk Mode.
7. On orientation or layout changes, reflow cells without restarting players
   whose camera remains on the current page.
8. Restore a maximized camera after background only when the session and
   authorization remain valid and playback was not explicitly stopped.

## Consequences

- The 12-position layout is honest about its visual capacity and does not claim
  twelve simultaneous decoders.
- A user selecting more than six cameras must page; this is visible in the
  subtitle and page controls.
- The six-player limit is based on the reference evidence, not a universal
  guarantee. Lower-end devices may need a lower limit in Alpha.4B. The
  `GridSpec`/`gridPage` policy accepts an `activeLimit` parameter, so a future
  device profile can request 9 or 12 without changing the grid or player
  architecture; new device policy and homologation remain future work.
- The layout and page state are not credentials; they are safe to persist.
- Players on inactive pages are released, preserving the existing resource
  policy.
- A future Kiosk can choose a default grid and fullscreen behavior without
  changing the playback policy.

## Alternatives considered

- **Open all 9/12 players:** rejected; no evidence and a high risk of decoder,
  memory and thermal failure.
- **Only expose six positions:** rejected; the phase explicitly requires the
  larger visual layouts and the Web already offers them.
- **Scale down the 9/12 layouts to six cells:** rejected; it would misrepresent
  the selected layout and hide the pagination model.
- **Persist the last active page in credentials:** rejected; it is view state,
  not a secret, and must remain subject to the current authorization.

## References

- `android/app/src/main/java/app/livedock/android/GridLayoutPolicy.kt`
- `android/app/src/main/java/app/livedock/android/GridPreferences.kt`
- `docs/android/GRID-PREFERENCES.md`
- `docs/audits/ALPHA-03B-ANDROID-UX.md`

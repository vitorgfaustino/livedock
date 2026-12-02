# ADR 0002 — Playback profile policy and bounded recovery

**Status:** implemented in Alpha.3A, awaiting maintainer review.
**Date:** 2026-11-27.
**Context:** LiveDock APP Standalone and Managed playback, individual and grid.

## Problem

The Android client preferred MAIN for individual playback and SUB for the grid,
but the preference existed only as a one-time choice of `RtspSession`. There was
no explicit distinction between:

- the profile required by the current mode;
- the profile actually playing;
- a temporary fallback;
- the audio request and the profile carrying audio.

As a consequence, a transport failure could replace the original profile
permanently, a reconnection could reset the backoff and open sessions too
frequently, audio intent could be lost during a profile change, and returning
from the background discarded the playback session. Authentication and decoder
failures shared the transport retry path.

## Decision

1. Add a pure Kotlin state machine, `PlaybackProfilePolicy`, shared by the
   individual screen and by every grid slot. The activity owns players,
   surfaces, handlers and network calls; the policy owns profile, fallback,
   audio and recovery decisions.
2. Keep the desired profile derived from the mode:
   - individual: MAIN when configured, otherwise SUB;
   - grid: SUB when configured, otherwise MAIN.
3. Keep the effective profile separate and mark a non-preferred profile as a
   temporary fallback. The preferred profile is retried only after 30 s of
   stable playback, and a failed recovery returns to the known-good fallback
   with an exponential cooldown (5, 10, 20, 30 minutes).
4. Classify failures:
   - transport: one immediate fallback per episode, then 2/4/8/16/30 s backoff;
   - authentication/authorization: never retried as transport and never used
     to justify a MAIN/SUB fallback. A managed 401 may refresh the catalog once
     to renew a legitimate playback credential; a 403 is terminal. Confirmed
     device/user revocation or permission removal stops playback immediately
     and blocks in-flight reloads;
   - codec/decoder: the alternate profile is tried once, then playback stops
     with a message. H.265 software decoders are reported, not silently
     accepted as universal support.
5. Keep audio as a user intent independent from the video profile. The grid
   may move SUB to MAIN only to obtain audio and returns to SUB on mute when the
   change was audio-driven. The individual screen never abandons MAIN only
   because of audio. At most one grid slot has audio active.
6. Spread grid reconnect attempts by slot (0–1.500 ms) on top of the existing
   backoff. Do not add jitter to the individual screen progression.
7. Give every player instance a callback token. Releasing a player or starting
   another invalidates the token, so stale callbacks cannot mutate the new
   session.
8. Release players in `onStop`; keep the desired catalog/session intent and
   reload it on resume. No playback runs hidden in the background.

## Consequences

- The policy is deterministic and covered by JVM tests without Android mocks.
- Profile recovery may cause a brief interruption when the preferred profile is
  still unavailable; the cooldown prevents oscillation.
- A transport fallback is not discarded by a mute action; normal stable
  recovery restores the mode profile.
- A managed RTSP credential rejection triggers at most one catalog refresh
  before the error becomes terminal.
- No transcoding, software decoder injection, new video engine or new
  dependency is introduced.
- The grid returns to the full mosaic after background; restoring a maximized
  layout is deferred to Alpha.3B.

## Alternatives considered

- **Patch each activity separately:** rejected; duplicated state and divergent
  audio/fallback behavior.
- **Persist the last profile in preferences:** rejected; a temporary fallback
  would survive process restarts and defeat the mode preference.
- **Retry authentication failures with backoff:** rejected by the security
  policy; it hides credential and revocation problems.
- **Use one state machine per profile:** rejected; a single slot must coordinate
  video, audio and fallback.
- **Add software H.265 decoding:** rejected; no evidence that it is acceptable
  on the reference hardware and no new dependency is justified.

## References

- `android/app/src/main/java/app/livedock/android/PlaybackProfilePolicy.kt`
- `android/app/src/main/java/app/livedock/android/PlaybackDiagnostics.kt`
- `docs/audits/ALPHA-03A-PLAYBACK.md`
- `docs/android/PLAYBACK-RECOVERY.md`

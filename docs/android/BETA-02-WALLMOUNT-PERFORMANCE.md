# BETA.2 Wallmount PIN and Android responsiveness

Date: 2026-12-03. Device: Teclast P80T. APP DEV
`app.livedock.android.debug` 0.1.0-beta.2-dev.1, VersionCode 6. The untouched
official BETA.1 `app.livedock.android`, VersionCode 4, was used only for
side-by-side observations.

Measurements are from one physical device and are not a general performance
claim. Video decode, network state and the debug APK are not like-for-like
release benchmarks.

## Root cause found

The PIN verifier used `PBKDF2WithHmacSHA256` with 600,000 iterations. On the
P80T this took approximately 30 seconds; with four RTSP players active, a
100,000-iteration record took approximately 55 seconds. The work ran on a
background executor, but the UI had no progress feedback, so the PIN appeared
to do nothing. The PIN was stored correctly; the delay and the lack of feedback
caused the observed restart and "correct PIN does nothing" reports.

## Changes

- New verifier records use a non-exportable Android Keystore HMAC-SHA256 key:
  `keystore_v1:<salt>:<mac>`.
- Existing `pbkdf2_v1`/`pbkdf2_v2` records remain valid. A successful legacy
  verification migrates the record to Keystore.
- Verification shows `Verificando PIN…`; saving shows `Salvando PIN…`.
- A configurable in-memory unlock window (0, 30, 60 or 300 seconds) avoids
  repeated prompts. The deadline uses `SystemClock.elapsedRealtime()`.
- PIN and screen-pinning settings are separate cards and actions.
- PIN change/removal still requires its own verification and clears the
  temporary authorization.

## Measurements

| Metric | BETA.1 | BETA.2 before | BETA.2 after | Difference | Conclusion |
|---|---:|---:|---:|---:|---|
| Keystore HMAC encode (includes test key creation) | N/A | N/A | 62.47 ms | N/A | Instrumentation test, test-only alias |
| Keystore HMAC verify | N/A | N/A | 36.11 ms | N/A | Well below 1 s |
| PIN verification, 4 streams | N/A | ~30 s at 600k; ~55 s observed at 100k with 4 streams | < 1 s end-to-end; 36.11 ms crypto | > 98% | Proven bottleneck removed |
| PIN prompt repeated inside 60 s window | N/A | Prompted every time after the slow KDF | No prompt until expiry, manual lock or background | Removes repeated cost | Tested on P80T |
| Cold app launch | 660-797 ms | 3.42-3.65 s debug cold | 3.42-3.65 s debug cold | 0% | Debug vs official and different data; not comparable |
| PSS with 4 visible tiles | 42.5 MB official | 76.7 MB debug | 76.7 MB debug | 0% | Different stream state/build; no code change |
| CPU with 4 visible tiles | 31% official | 237% debug observed | 237% debug observed | 0% | Video/debug state; no artificial stream change |
| Thermal zone 0 | 53.4 °C official | 57.4 °C debug | 57.4 °C debug | Small delta | Device/load observation only |
| Startup jank | 47.2% (36 frames) | 95.1% (41 frames) | same build measurement | Not comparable | Startup/decode; no speculative UI rewrite |

The Keystore benchmark was run with `KioskPinCryptoInstrumentation` and a
random test alias. Production verification uses the same code with the
production alias. The PIN is never stored in clear text.

## Not changed

No decoder, player, stream, retry or layout engine was changed to manufacture
a benchmark improvement. Opening grid settings does not stop the playback
pipeline by design; leaving the grid Activity does release players through the
existing lifecycle path. No duplicate coroutine or listener was found in the
reviewed Wallmount path.

## Remaining physical gates

- The P80T has no Android screen lock. Creating or changing a PIN through the
  UI therefore remains unexecuted; the app correctly refuses to set a PIN
  without device credential recovery.
- The OEM screen-pinning confirmation overlay was captured. Automated input
  could not confirm or cancel it; the owner must complete that interaction.

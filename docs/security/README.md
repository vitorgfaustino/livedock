# Security review records

This directory contains phase-specific security reviews. They are historical
evidence and are not the current security policy.

> Private hostnames, addresses, paths and account data have been generalized or
> removed. Commit hashes and historical review context are retained for
> traceability. See the
> [publication privacy audit](../development/PUBLICATION-PRIVACY-AUDIT.md).

The product was named CamDeck when these reviews were written. It was renamed
to LiveDock in Phase 07B. The reports keep the original product name, paths,
asset names and hashes. Current policy and component guidance are in:

- [`SECURITY.md`](../../SECURITY.md)
- [`docs/server/SECURITY.md`](../server/SECURITY.md)
- [`docs/web/SECURITY.md`](../web/SECURITY.md)
- [`docs/gateway/SECURITY.md`](../gateway/SECURITY.md)
- [`docs/android/CREDENTIALS.md`](../android/CREDENTIALS.md)
- [`docs/android/RTSP-COMPATIBILITY.md`](../android/RTSP-COMPATIBILITY.md)

The technical identity became LiveDock in Phase 07C and the Android package and
local storage identity in Phase 07E. The remaining `camdeck` boundaries are
legacy server AAD read support, historical log sanitization, old snapshot
cleanup, migration tooling, the historical Android package and historical
evidence. They are documented in the
[migration record](../development/LIVEDOCK-MIGRATION.md). The current Android
release key is still pending; see
[release signing](../development/RELEASE-SIGNING.md).

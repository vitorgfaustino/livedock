# Preserved official Alpha APK 0.1.0-alpha.1

This record preserves the first owner-signed LiveDock APP artifact. It must not
be rebuilt, re-signed or replaced.

| Item | Value |
|---|---|
| File | `artifacts/release/0.1.0-alpha.1/livedock-app-0.1.0-alpha.1-release.apk` |
| Size | 1.858.498 bytes |
| SHA-256 | `5ec0454005c20c25c6f748c85072afdb11c3dd30e6e79b37d1214d9eae9fd87d` |
| Package | `app.livedock.android` |
| versionName / versionCode | `0.1.0-alpha.1` / 1 |
| Signature | APK Signature Scheme v3 |
| Certificate SHA-256 | `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b` |
| Public certificate | `docs/release/livedock-release-cert.pem` |
| Pin | `docs/release/android-release-cert.sha256` |
| Homologation | `docs/release/homologation/0.1.0-alpha.1.json` |
| Checklist | `docs/android/PHASE-07E-HOMOLOGATION-CHECKLIST.md` |
| Device | reference Android tablet |
| Installed copy | byte-identical to the signed artifact |

The local artifact is outside Git via `.gitignore`. It was not modified during
Phase 07F. The Phase 07F check
`scripts/ci/check-release-policy.sh` re-reads its SHA-256 and fails if it
changes.

The new `0.1.0-alpha.2` candidate is a different unsigned APK prepared for the
icon correction. It does not replace this artifact. Signing `0.1.0-alpha.2`
requires a separate owner operation and a new homologation record.

No private key, Keystore password, backup or password manager item is part of this
record.

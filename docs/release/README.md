# Android release trust anchors

This directory contains the **public** Android release identity. It never
contains the private key, keystore, passwords or token.

## Official certificate

| Item | Value |
|---|---|
| Certificate | `docs/release/livedock-release-cert.pem` |
| PEM SHA-256 | `5c67a3f015fce6adc8a93cb6277f562382e3f08b6e8d827d01d750c10ecca656` |
| Certificate SHA-256 | `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b` |
| Key | RSA 4096 bits |
| Validity | 2026-11-26 to 2076-11-13 |
| Pin file | `android-release-cert.sha256` |

The `.pem` file contains one public certificate and no private material. The
source certificate was copied and its line endings normalized to LF for Git;
the X.509 content and fingerprint are unchanged. The `.sha256` file contains
exactly one 64-character lowercase hexadecimal digest.

## Enforcement

`scripts/release/sign-release.sh`, `verify-release.sh` and
`package-release.sh` require the official fingerprint. They compare the APK
signer and the versioned public certificate against the pin. A mismatch or a
debug certificate blocks the release. `package-release.sh` refuses to create an
official package without the pin.

A new certificate requires an approved rotation phase and an explicit update to
both public files. Never create a pin from an unverified certificate and never
store private key material here.

Detailed procedure: [RELEASE-SIGNING.md](../development/RELEASE-SIGNING.md).

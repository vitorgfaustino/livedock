# Server release trust store

This directory pins the Ed25519 public key(s) used to authenticate LiveDock
Server release manifests. It contains public material only.

## Current state

The official Server public key (`server-release-keys/livedock-server-release-2026.pub`)
and its fingerprint pin (`server-release-key.sha256`) are registered. The
private key remains offline and encrypted with AES-256-CBC. No official signed
Server release has been published yet; unsigned input fails closed. See
[`docs/development/SERVER-ARTIFACT-AUTHENTICITY.md`](../../docs/development/SERVER-ARTIFACT-AUTHENTICITY.md).

## Files

| File | Purpose |
|---|---|
| `server-release-keys/<key-id>.pub` | Ed25519 public key, PKIX PEM |
| `server-release-key.sha256` | Fingerprint pin of the currently trusted key |
| `revoked-keys.txt` | One revoked key id per line; comments start with `#` |

The key id is part of the signed manifest envelope. A key file is trusted only
when its SHA-256 matches the installed pin and it is not listed as revoked.

## Rotation

1. Generate the new key on the offline signing station.
2. Publish the new public key and a new pin in an authorized repository change.
3. Sign a manifest with the new key id.
4. Install the new public key and pin on hosts through an authenticated update.
5. Keep the old public key available for verifying earlier releases.
6. Add the old key id to `revoked-keys.txt` only after the rotation window.

Never commit a private key, a password, a keystore or an unencrypted backup.

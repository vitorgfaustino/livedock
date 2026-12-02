# LiveDock 0.1.0-beta.1 release notes

Version: `0.1.0-beta.1`
Channel: Beta (prerelease)
Distribution profile: native

This is the first official LiveDock Beta. It is published from an independent
distribution history that is exported from a reviewed development commit; it
does not contain the private development history. The first deployment target is
the maintainer HomeLab.

## Included

- LiveDock Server Linux AMD64 and ARM64 static binaries.
- Official MediaMTX `1.21.4` Linux binary, verified against the pinned upstream
  SHA-256 for each architecture.
- Native systemd bundles with clean install, update, checkpoint, rollback and
  uninstall flow.
- `livedock-install` bootstrap: preflight, authenticated offline input and
  explicit official HTTPS release selection for Linux AMD64 and ARM64.
- `livedock-watchdog` media containment for unconfirmed critical revocations.
- `livedock-verify-release` offline verification of artifacts, hashes and the
  Ed25519 release manifest.
- LiveDock Web interface served by the Server, with HLS/WebRTC playback.
- Unsigned Android release APK. The published APK is the same artifact after
  the maintainer signs it offline.
- CycloneDX SBOMs, `SHA256SUMS` and `release-manifest.json` with an Ed25519
  signature.

No Docker image and no GHCR package is part of this release. The Docker Compose
profile remains documented and unsupported as an official artifact for BETA.1.

## Android identity

- Package: `app.livedock.android`
- versionName / versionCode: `0.1.0-beta.1` / 4
- Minimum SDK 31 (Android 12), target SDK 34
- Signer: the existing official release certificate, pinned in
  `docs/release/android-release-cert.sha256`

The previous official artifact in this identity is `0.1.0-alpha.1`
(versionCode 1). An installation that already has a higher versionCode is not
downgraded by the Android installer.

## Installation

On a supported Debian or Ubuntu host with systemd:

```bash
sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
sudo /usr/local/lib/livedock-bootstrap/livedock-install --local /path/to/release-set
```

Verify the bootstrap checksum from an independent channel before running it.
Create the first administrator through an SSH loopback tunnel or a trusted HTTPS
reverse proxy, then add a camera and check playback in **Monitoramento**.

## Verification

```bash
scripts/release/verify-server-release.sh \
  --manifest release-manifest.json \
  --root . \
  --trusted-keys-dir trust/server-release-keys \
  --revoked-keys trust/revoked-keys.txt \
  --expected-key-sha256 "$(cat trust/server-release-key.sha256)" \
  --cert-pin-file trust/android-release-cert.sha256 \
  --require-state official-release \
  --subset native

shasum -a 256 -c SHA256SUMS
```

An artifact whose hash, signature, version, tag or channel does not match the
signed manifest is not a LiveDock release.

## Technical identity

- Go module: `github.com/livedock/livedock/server`
- Binaries, unit, account and directories: `livedock-server`,
  `livedock-server.service`, `livedock`, `/opt/livedock`, `/etc/livedock`,
  `/var/lib/livedock`, `/var/log/livedock`, `/var/backups/livedock`.
- Environment variables: `LIVEDOCK_*`
- Web cookies: `livedock_session`, `livedock_csrf`
- Device API header: `X-LiveDock-API-Version`
- Managed gateway paths: `livedock-<id>`, `livedock-<id>-sub`
- Android applicationId and namespace: `app.livedock.android`

## Known limitations

- No independent security audit has been performed. This is a Beta, not a stable
  release.
- RTSP is cleartext and must stay on a trusted LAN or VPN.
- Docker Compose requires a Linux host with real host networking; Docker Desktop
  is not equivalent.
- Layouts of 9 and 12 positions show the visual capacity but paginate at most 6
  active players. Simultaneous 9/12 decoding is not claimed.
- Safari and H.265 WebRTC coverage remains limited; see the compatibility
  matrix.
- Physical ARM64 server homologation and broader Android device coverage remain
  backlog items.
- Android devices that enforce developer verification may require the advanced
  installation flow. LiveDock does not bypass device policy.
- The Docker image does not include `livedock-admin`; Compose recovery uses the
  static host binary against the bind-mounted database.

## Licensing

LiveDock is distributed under Apache-2.0. See `LICENSE` and `NOTICE`.

Five generated illustrations are absent from this distribution pending
provider-rights confirmation. Their absence does not affect the software.

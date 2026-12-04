# LiveDock Server installation, update and rollback

This guide covers LiveDock Server, the watchdog and MediaMTX `1.21.4` from
pre-built release artifacts. The target host does not need Go, Python, Git,
Gradle, a compiler, Docker or access to a Git forge for native installation.

A detailed Portuguese version is available at
[INSTALLATION.pt-BR.md](INSTALLATION.pt-BR.md).

For a clean native host, see the
[livedock-install bootstrap guide](NATIVE-BOOTSTRAP.md).

> **Status:** Alpha. The official Ed25519 public key is registered, but no
> official signed Server release has been published. See the
> [Alpha.3E.2 evidence](../audits/ALPHA-03E2-NATIVE-LIFECYCLE.md) for the tested
> environments and remaining limits.

## 1. Requirements

### Native

- Linux AMD64 or ARM64 with systemd.
- Root or sudo.
- Bash, GNU coreutils, diffutils, findutils, grep/sed/awk, OpenSSL, systemd and
  its transient-unit/tmpfiles commands, logrotate, account tools
  (`getent`, `useradd`, `usermod`, `groupadd`), util-linux (`flock`, `runuser`),
  curl and iproute2 (`ss`).
- Free ports `8554/tcp` (RTSP) and `8189/udp` (ICE) on the trusted LAN/VPN.
- `8080/tcp`, `8888/tcp`, `8889/tcp` and `9997/tcp` bound to loopback.
- An SSH loopback tunnel for local administration, or an HTTPS reverse proxy
  for direct Web access and the device API.

### Docker Compose

- Linux Docker Engine with Compose v2.
- Linux host networking (`network_mode: host`).
- The same port and firewall restrictions.
- Docker Desktop is not supported for the Compose profile because it does not
  provide Linux host-networking semantics for WebRTC ICE.

## 2. Release set and integrity

A release set contains:

```text
release-manifest.json
release-manifest.json.ed25519.sig
SHA256SUMS
trust/
  server-release-key.sha256
  revoked-keys.txt
  android-release-cert.sha256
  server-release-keys/<key-id>.pub
server/
  livedock-bundle-amd64-<version>.tar.gz
  livedock-bundle-arm64-<version>.tar.gz
  NATIVE-amd64.json
  NATIVE-arm64.json
android/
docker/
build-policy/
homologation/<version>.json
```

The native bundle contains:

```text
BUNDLE_ARCH
BUNDLE_VERSION
NATIVE.json
SHA256SUMS
SBOM.cdx.json
bin/livedock-server
bin/mediamtx
bin/livedock-verify-release
bin/livedock-admin
bin/livedock-watchdog
units/
rotate/
licenses/
native.sh
install-release.sh
update-release.sh
rollback-release.sh
uninstall-release.sh
release-verify.sh
migrate-legacy.sh
compose.yml
init-compose.sh
mediamtx.yml
server.env.example
Dockerfile
.dockerignore
README.md
RELEASE-NOTES.md
trust/
```

The manifest signs the selected archive and inventory. The inventory identifies
the paired Server and watchdog builds, pinned MediaMTX, schema 9, commit,
architecture and each bundled member's size and SHA-256. Do not execute any
script or binary directly from a received bundle, even to print its version.

### 2.1 Trust bootstrap

Install an independently reviewed bootstrap (the wrapper, its sibling
`release-verify.sh` and the native verifier) under a root-owned,
non-group-writable directory. Obtain the trusted public key, key ID, fingerprint
and current revocation list separately from the input set. Even an empty
revocation list must be explicitly provided. The native installer has no
unsigned mode.

The official Server key pair exists; the public key and fingerprint pin are
registered under `deploy/trust/`. The private key is offline and encrypted. No
official signed Server release has been published, so official unsigned input
fails closed. See
[SERVER-ARTIFACT-AUTHENTICITY.md](../development/SERVER-ARTIFACT-AUTHENTICITY.md).

The native verifier checks the minimum `homologated-artifact` state, Ed25519
signature, pin and revocations. It snapshots the selected native input, verifies
the signed sizes and hashes, then extracts only the expected files into
protected staging. It does not install Android or Docker artifacts. Full release
verification is a separate release-pipeline command.

## 3. Clean native installation

```bash
sudo /trusted/install-release.sh /path/to/release-set \
  --verifier /trusted/livedock-verify-release-linux-amd64 \
  --trusted-key /trusted/livedock-server-release-<year>.pub \
  --key-id livedock-server-release-<year> \
  --key-pin /trusted/livedock-server-release-<year>.sha256 \
  --revoked-keys-file /trusted/revoked-keys.txt
```

The verifier selects the architecture automatically. Confirm `YES` after
reviewing the displayed release identity. First install creates separate
`livedock`, `livedock-watchdog` and `mediamtx` accounts, the read-only
`livedock-db` access path, service units, drop-ins, tmpfiles, logrotate rules,
and a private master key and Control API password. It retains the signed input
under `/opt/livedock/sources/` and uses `/opt/livedock/current` to select all
three components together. Reinstalling the same signed bytes preserves data,
configuration and containment. Unknown layouts and mismatched release slots
are refused.

### 3.1 MediaMTX configuration

Manage cameras and credentials through LiveDock. Keep the Control API and
HTTP authorization on their native loopback endpoints. Use
`webrtcAdditionalHosts` only when automatic discovery is not reachable.

Keep the file root-owned and restricted:

```bash
sudo chown root:mediamtx /etc/mediamtx/mediamtx.yml
sudo chmod 0640 /etc/mediamtx/mediamtx.yml
```

The Gateway guide has the full field reference:
[Gateway configuration](../gateway/CONFIGURATION.md).

### 3.2 Server configuration

Edit `/etc/livedock/server.env`. A minimal example behind a local reverse proxy:

```bash
LIVEDOCK_LISTEN=127.0.0.1:8080
LIVEDOCK_DB=/var/lib/livedock/livedock.db
LIVEDOCK_UPDATES_DIR=/var/lib/livedock/updates
LIVEDOCK_ANDROID_PACKAGE=app.livedock.android
LIVEDOCK_UPDATE_MAX_BYTES=134217728
LIVEDOCK_UPDATES_MAX_TOTAL_BYTES=2147483648
LIVEDOCK_UPDATE_CONCURRENCY=2
LIVEDOCK_MASTER_KEY=/etc/livedock/master.key
LIVEDOCK_PUBLIC_RTSP_BASE=rtsp://livedock.example.com:8554
LIVEDOCK_MEDIAMTX_API=http://127.0.0.1:9997
LIVEDOCK_MEDIAMTX_USER=livedock-server
LIVEDOCK_MEDIAMTX_PASSWORD=<strong-local-secret>
LIVEDOCK_MEDIAMTX_HLS=http://127.0.0.1:8888
LIVEDOCK_MEDIAMTX_WHEP=http://127.0.0.1:8889
LIVEDOCK_SECURE_COOKIES=true
LIVEDOCK_SESSION_TTL=12h
LIVEDOCK_AUTH_EXPIRE=30m
LIVEDOCK_PLAYBACK_GRANT_TTL=2m
LIVEDOCK_PLAYBACK_SESSION_TTL=5m
LIVEDOCK_DEVICE_ACCESS_TTL=30m
LIVEDOCK_DEVICE_REFRESH_TTL=720h
LIVEDOCK_DEVICE_PLAYBACK_TTL=720h
LIVEDOCK_TRUSTED_PROXIES=127.0.0.1/32
LIVEDOCK_ORIGIN_ALLOWED_CIDRS=
```

Replace every value marked with `<...>`. Do not reuse example secrets. Keep the
file root-owned with mode `0600` or `0640` according to your service setup.

Validate and start:

```bash
sudo /opt/mediamtx/mediamtx --validate-conf=/etc/mediamtx/mediamtx.yml
sudo systemctl status livedock-server livedock-watchdog livedock-watchdog-apply.path mediamtx
curl -fsS http://127.0.0.1:8080/healthz
```

### 3.3 Operational watchdog

Coordinated packages install the watchdog, apply path, fixed root stop helper
and boot guard. The old component-only installer is for legacy development
hosts, not coordinated installations. A confirmed containment blocks MediaMTX
through updates and reboots. See the [watchdog runbook](../administration/MEDIA-WATCHDOG.md).

## 4. First access

Open `/setup` through the [SSH loopback tunnel](NATIVE-BOOTSTRAP.md#first-administrator-and-camera)
or a trusted HTTPS reverse proxy. The setup token is single-use and removed
after success. Keep the Server's HTTP listener on loopback.

## 5. Ports and firewall

| Port | Protocol | Exposure |
|---|---|---|
| `8080` | TCP | loopback or trusted reverse proxy |
| `8888` | TCP | loopback, proxied by the Server |
| `8889` | TCP | loopback, proxied by the Server |
| `9997` | TCP | loopback only |
| `8554` | TCP | trusted LAN/VPN |
| `8189` | UDP | trusted LAN/VPN |

Do not expose RTSP, the Control API or the admin listener directly to the
internet. The reverse proxy terminates TLS; WebRTC media uses UDP and does not
pass through the HTTP proxy.

## 6. Logs and backup

Logs are under `/var/log/livedock` and `/var/log/mediamtx`. The native installer
configures logrotate. Create and verify a private checkpoint with
`livedock-backup`, as described in the [native operations runbook](../administration/NATIVE-LIFECYCLE.md).

The Android update directory stores APKs supplied by the administrator. It never
contains the Android signing key. The Server checks structure, declared manifest
metadata and SHA-256; it does not verify the APK signature or certify the APK's
origin. Publish only files from a trusted source. `LIVEDOCK_ANDROID_PACKAGE`
selects the accepted package (default `app.livedock.android`), and
`LIVEDOCK_UPDATES_MAX_TOTAL_BYTES` limits the aggregate storage used by updates.

Back up the database and `updates/` together. After a restore, the Server checks
the file name, size, SHA-256, structure and metadata before serving an artifact
and refuses inconsistent files. A database backup without the matching APK files
intentionally makes those versions unavailable for new downloads; publication
checks also fail closed. The Android installer, not the Server, performs the
definitive signature validation.

Never copy a live SQLite database without its official backup mechanism.
Keep checkpoints root-only, outside Git, and on encrypted storage if copied
off-host with the operator's approval.

## 7. Update and rollback

`/healthz` checks the LiveDock HTTP process and its SQLite connection, not
gateway or stream availability. Inspect **Gateway** as an administrator after
an install or restart. A Control API outage alone is not a reason to restart a
healthy Server. For a risk that cannot wait for selective closure, follow the
[emergency media stop](../administration/EMERGENCY-MEDIA-STOP.md).

```bash
sudo livedock-update check /path/to/local-release-set
sudo livedock-update install /path/to/local-release-set
sudo livedock-update rollback               # list the prior eligible release
sudo livedock-update rollback <version>     # binaries and units only
```

The update uses independent trust in `/etc/livedock/trust/`, takes a stopped
checkpoint and verifies the Server, SQLite, watchdog, apply path, and, when
clear, the authenticated loopback Control API. Rollback never restores SQLite.
The coordinated lifecycle only accepts schema 9 on existing installations.
See the [native operations runbook](../administration/NATIVE-LIFECYCLE.md) for
interrupted deployment, restore, retention and APK maintenance.

## 8. Uninstall

```bash
sudo /opt/livedock/current/uninstall-release.sh
```

The command disables the coordinated services and preserves all files, trust,
checkpoints and containment. It does not delete data.

## 9. Docker Compose

The Compose profile uses Linux host networking. It is not supported on Docker
Desktop.

```bash
export LIVEDOCK_ARCH=amd64          # or arm64
export LIVEDOCK_BUNDLE=<version>
export LIVEDOCK_STATE=/srv/livedock
docker compose -f deploy/compose.yml up -d
```

The state directory must contain `server.env`, `master.key`, `database/`,
`server-logs/`, `gateway-logs/` and `mediamtx.yml` as described in
[deploy/README.md](../../deploy/README.md). The Server container is read-only
and runs as UID/GID `10001:10001`; preserve the ownership of the bind mounts.

The image does not include `livedock-admin`. Compose recovery is not
homologated in this release; the native installation is the supported recovery
path. See [Administrator recovery](../administration/ADMIN-RECOVERY.md).

## 10. Troubleshooting

1. `systemctl status livedock-server mediamtx`
2. `journalctl -u livedock-server -u mediamtx --since "1 hour ago"`
3. `curl -fsS http://127.0.0.1:8080/healthz`
4. `ss -lntup` and confirm that only the intended ports are exposed.
5. Verify the release manifest, signature and `SHA256SUMS`.
6. Confirm the reverse proxy sends `X-Forwarded-Proto: https` and that
   `LIVEDOCK_TRUSTED_PROXIES` contains only the proxy address.

Do not disable TLS verification, cookies or origin checks to work around a
configuration error.

## 11. Beta limitations

- The official Beta `0.1.0-beta.2` is published, with a signed APK and a signed
  Server manifest. There is no stable release and no independent security
  audit.
- Physical installation, service health checks and physical Android acceptance
  are validated with the first production installation.
- RTSP is cleartext and must stay on a trusted LAN/VPN.
- H.265, Safari/WebRTC, 12 simultaneous streams, NAT and long soaks are not
  fully homologated.
- GHCR publication remains disabled.
- The Compose profile is Linux-only.
- Site-specific hostnames, addresses and backup paths belong in a private
  operations vault, not in this repository.

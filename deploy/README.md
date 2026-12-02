# LiveDock Alpha bundle

This directory contains the offline Server, watchdog and MediaMTX bundle, the
native lifecycle wrappers and the Compose profile for one architecture.

## Contents

```text
BUNDLE_ARCH / BUNDLE_VERSION
NATIVE.json              native compatibility and file inventory
SHA256SUMS
SBOM.cdx.json           CycloneDX 1.5 component inventory
bin/livedock-server
bin/mediamtx
bin/livedock-verify-release
bin/livedock-admin
bin/livedock-watchdog
units/                  systemd, drop-ins and tmpfiles
rotate/                 logrotate profiles
licenses/               project, MediaMTX, HTMX and HLS.js notices
native.sh               lifecycle engine
install-release.sh      verified first install
update-release.sh       verified upgrade
rollback-release.sh     compatible binary and unit rollback
uninstall-release.sh    stop and disable services, leaving data in place
release-verify.sh       shared manifest verification
migrate-legacy.sh       controlled CamDeck-era development migration
compose.yml             Linux Docker Compose profile
init-compose.sh         creates the Compose state directory
mediamtx.yml            gateway configuration template
server.env.example      Server environment template
Dockerfile / .dockerignore
trust/                  public trust documentation and example pin
```

The release set, which is distributed outside Git, also contains
`release-manifest.json`, its `.ed25519.sig` envelope, `SHA256SUMS`, the public
trust key and pin, and the Android/Server artifacts listed in the manifest.

## Authenticity

SHA-256 and HTTPS are not authenticity proofs. Use an independently obtained
bootstrap and key, pin and revocation list. The native verifier checks the
Ed25519 signature, minimum promotion and signed sizes and hashes, and
unpacks the selected archive in protected staging. There is no unsigned
install switch. The official public key exists and the first official signed
Server release (`0.1.0-beta.1`) is published.

## Build requirements

Bundle assembly (`package.sh`) requires Python 3 for the CycloneDX SBOM
generator. The target host does not need Python.

## Requirements

Native profile:

- Linux AMD64 or ARM64 with systemd;
- root access;
- `openssl`, `logrotate`, `sha256sum`, `systemctl`, `getent`, `useradd`,
  `groupadd`, `flock`, `runuser` and `install`;
- RTSP `8554/tcp` and ICE `8189/udp` available on the trusted LAN/VPN;
- the signed release set and its pin/trust key.

Docker profile:

- a Linux Docker host with host-network support;
- Docker Engine with Compose v2;
- the same LAN/VPN ports. Docker Desktop does not provide Linux host-network
  semantics for this profile.

Do not expose `8080/tcp`, `8888/tcp`, `8889/tcp` or `9997/tcp` to the LAN or
internet. Publish the administrative interface through the HTTPS reverse proxy.

## Release set layout

```text
release-set/
├── release-manifest.json
├── release-manifest.json.ed25519.sig
├── SHA256SUMS
├── trust/
│   ├── server-release-key.sha256
│   ├── revoked-keys.txt
│   ├── android-release-cert.sha256
│   └── server-release-keys/<key-id>.pub
├── server/
│   ├── livedock-server-linux-amd64
│   ├── livedock-bundle-amd64-<version>.tar.gz
│   ├── ... arm64 ...
│   ├── SBOM-amd64.cdx.json / SBOM-arm64.cdx.json
│   └── NATIVE-amd64.json / NATIVE-arm64.json
├── android/
│   ├── livedock-app-<version>-release.apk
│   ├── livedock-app-<version>-release.metadata.json
│   ├── livedock-app-<version>-release-unsigned.apk (non-distribution)
│   ├── livedock-app-<version>-debug.apk (non-distribution)
│   └── SBOM.cdx.json
├── docker/
│   ├── livedock-server-<version>-<commit>-<arch>.docker.tar
│   ├── livedock-mediamtx-<version>-<commit>-<arch>.docker.tar
│   └── docker-images.json
├── build-policy/
│   ├── tool-versions.env
│   └── critical-dependencies.json
└── homologation/<version>.json
```

## Verified native installation

Follow [first installation](../docs/server/INSTALLATION.md). Do not run the
wrapper shipped in an unverified bundle. Install the reviewed wrapper, its
shared library and verifier from an independent channel under `/trusted`
or another root-protected directory.

```bash
sudo /trusted/location/install-release.sh /path/to/release-set \
  --verifier /trusted/location/livedock-verify-release-linux-amd64 \
  --trusted-key /trusted/location/livedock-server-release-2026.pub \
  --key-id livedock-server-release-2026 \
  --key-pin /trusted/location/livedock-server-release-2026.sha256 \
  --revoked-keys-file /trusted/location/revoked-keys.txt
```

For update, recovery, rollback or backup commands, use the
[native operations runbook](../docs/administration/NATIVE-LIFECYCLE.md).

```bash
sudo livedock-update check /path/to/release-set
sudo livedock-update install /path/to/release-set
sudo livedock-update rollback
sudo livedock-backup create
sudo /opt/livedock/current/uninstall-release.sh
```

## Native installation details

The verified installer creates separate service accounts, restricted state and
configuration, a master key, the internal Control API password and systemd
supervision. It preserves existing configuration, authorizations and data.

Before exposing the service, edit `/etc/livedock/server.env`:

- `LIVEDOCK_PUBLIC_RTSP_BASE`: the LAN/VPN address the managed APP can reach;
- `LIVEDOCK_TRUSTED_PROXIES`: only the reverse-proxy CIDR;
- `LIVEDOCK_ORIGIN_ALLOWED_CIDRS`: only explicit loopback/link-local exceptions;
- `LIVEDOCK_ORIGIN_DENIED_CIDRS`: optional hard denials.

Then read the one-time setup token:

```bash
sudo cat /var/lib/livedock/setup-token
```

Open the Server through the HTTPS reverse proxy or an SSH tunnel and create the
first administrator at `/setup`. The token is consumed and removed.

`mediamtx.yml` binds RTSP and ICE on the trusted network and keeps HLS, WHEP
signaling and the Control API on loopback. Edit `webrtcAdditionalHosts` only
when clients cannot reach the automatically discovered interface addresses.

## Local administrator recovery

`bin/livedock-admin` is an interactive, local-only recovery tool. It never
accepts a password in arguments, environment variables or files, and it uses a
terminal without echo. Stop the service, run it as the service owner/root, then
start the service again.

```bash
sudo systemctl stop livedock-server
sudo /opt/livedock/current/bin/livedock-admin \
  -db /var/lib/livedock/livedock.db -username <admin> -verify
sudo /opt/livedock/current/bin/livedock-admin \
  -db /var/lib/livedock/livedock.db -username <admin> -reset
sudo systemctl start livedock-server
```

`-verify` checks the current password and prints only `PASSWORD_MATCH=yes|no`.
`-reset` requires typing `RESET`, reads the new password twice without echo and
revokes all web sessions for that user in the same transaction. It does not
change cameras, devices, permissions or other rows. Do not automate it and do
not paste a password into chat.

## Migration from a CamDeck-era development installation

A previous development installation used `/opt/camdeck`, `/etc/camdeck`,
`/var/lib/camdeck`, the `camdeck` account and `camdeck-server.service`. The
bundle provides a controlled migration:

```bash
sudo ./migrate-legacy.sh migrate
```

It stops the old unit, writes a complete checkpoint under
`/var/backups/livedock/camdeck-migration.XXXXXXXX`, copies state and
configuration to the LiveDock paths, renames the SQLite database, rewrites
managed camera paths from `camdeck-<id>` to `livedock-<id>`, verifies the
database and decrypts every stored RTSP credential before starting the new
service. Old files remain in place for rollback.

Explicit rollback:

```bash
sudo ./migrate-legacy.sh rollback camdeck-migration.XXXXXXXX
```

Rollback stops the LiveDock service and restarts the old unit from the
checkpoint. Remove any remaining `livedock-*` paths in MediaMTX manually before
returning to normal operation. Writes made after the checkpoint are not merged
back.

## Update and rollback details

The lifecycle engine validates the bundle, installs a new release slot, updates
the units and logrotate profiles, stops the services, creates a complete
checkpoint (database with WAL/SHM, master key, server and gateway configuration,
APK storage, watchdog state and release references), activates the new release
and starts the services. The checkpoint name is printed.

If activation fails, the deployment journal and media gate stay in place. The
installer does **not** restore an old database automatically. Fix the reported
problem and run `sudo livedock-update recover` to retry the recorded signed
target, or supply the prior signed release to recover with it. Current
authorizations, APK history and watchdog containment are retained. For an
explicit binary rollback that also keeps current data:

```bash
sudo livedock-update rollback              # list the eligible prior release
sudo livedock-update rollback <version>
```

Binary rollback never restores SQLite. For a data restore, create and verify a
checkpoint and use `sudo livedock-backup restore checkpoint.XXXXXXXX`. A
restore that cannot prove authorization continuity keeps Server and MediaMTX
blocked and records a safety checkpoint of the pre-restore state; use
`sudo livedock-backup restore` with that recorded checkpoint after offline
review. See the [native operations runbook](../docs/administration/NATIVE-LIFECYCLE.md).

## Uninstall

```bash
sudo /opt/livedock/current/uninstall-release.sh
```

This stops and disables the Server, watchdog, apply path and MediaMTX services.
It leaves the release slots, units, logrotate files, binary links, data,
configuration, checkpoints and containment in place. There is no automatic
purge. Remove data manually only after an encrypted backup and explicit
confirmation.

## Docker Compose

```bash
sudo ./init-compose.sh /absolute/new/state-directory
# Edit /absolute/new/state-directory/server.env before starting.
export LIVEDOCK_STATE=/absolute/new/state-directory
export LIVEDOCK_ARCH="$(cat BUNDLE_ARCH)"
export LIVEDOCK_BUNDLE="$(cat BUNDLE_VERSION)"
docker compose -f compose.yml up -d --build --wait
```

The state directory contains the SQLite database, master key, Server
environment, MediaMTX configuration and logs. Back up the whole directory
together. The profile uses host networking so RTSP and ICE behave like the
native deployment; it does not publish container ports.

The candidate pipeline builds AMD64 and ARM64 images tagged with the release
version, architecture and commit. It saves exact `.docker.tar` archives and
records their hashes and image ids in the signed manifest. It does **not** push
to GHCR.

Update by replacing the bundle and running the same `docker compose up -d
--build --wait` with the new `LIVEDOCK_BUNDLE`. The state directory is reused.
Rollback by setting `LIVEDOCK_BUNDLE` to the previous value and recreating the
stack, after taking a state backup.

## Security notes

RTSP has no transport encryption. Use only a trusted LAN or VPN and restrict
`8554/tcp` and `8189/udp` in the host firewall. HLS/WHEP signaling must be
published through HTTPS. The Server does not accept userinfo in origin URLs,
rejects `rtsp+ws`/`rtsps` origins, resolves origins to a numeric destination and
applies the origin CIDR policy before MediaMTX connects. Keep the state
directory outside the repository and never commit the master key, server
environment or logs.

See the repository report `docs/audits/PHASE-07F-CI-CD.md` and
`docs/development/SERVER-ARTIFACT-AUTHENTICITY.md`.

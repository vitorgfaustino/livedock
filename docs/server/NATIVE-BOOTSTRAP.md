# Install LiveDock natively

[Português brasileiro](NATIVE-BOOTSTRAP.pt-BR.md)

`livedock-install` installs the Server, MediaMTX and Media Watchdog on a clean
Debian or Ubuntu host with an active systemd system manager. The bootstrap and
native bundle target Linux AMD64 and ARM64. A successful build or fixture test
does not establish support on physical hardware, other distributions or LXC.
An LXC guest must support the existing systemd hardening and service isolation;
an Ubuntu 26.10 AMD64 LXC sample is recorded in the Alpha.3F homologation, and
other LXC configurations remain unvalidated. See
[requirements](../REQUIREMENTS.md) for the tested combinations. Version
`0.1.0-beta.1` is published on GitHub and this guide describes the installation
from the public artifacts.

## Requirements

- Root access, a Linux AMD64 or ARM64 system, and the normal Debian or Ubuntu
  system tools. Go, Java, Android SDK, Git, Docker and Node.js are unnecessary on
  the target host.
- Bash, coreutils, diffutils, findutils, awk, grep, sed, logrotate, OpenSSL, curl,
  iproute2, util-linux, passwd, libc-bin and systemd. HTTPS downloads also need
  the system CA bundle from `ca-certificates`.
- Space for the download if used, the verified staging copy, the installed
  release and future backups. The bootstrap checks free space before staging
  and checks the actual staging size plus a 32 MiB reserve before activation.
  Reserve additional capacity for SQLite, APKs, logs and checkpoints according
  to use. No CPU or RAM minimum has been homologated for this bootstrap.
- A trusted SSH connection for local administration, or a configured HTTPS
  reverse proxy. Each setup can use its own firewall rules.

On a minimal host, review the package manager's plan before confirming the
installation of missing packages:

```bash
sudo apt install bash coreutils diffutils findutils mawk grep sed logrotate \
  openssl curl iproute2 util-linux passwd libc-bin systemd ca-certificates
```

## Authenticate the bootstrap

Obtain the **bootstrap directory for your architecture** from the distributor.
The directory contains the CLI, the existing native wrapper and verification
library, the native verifier, and the public key, its fingerprint and the
revocation list. Obtain the SHA-256 digest of the bootstrap's `SHA256SUMS` from a
separate, already authenticated source, such as a maintainer-signed statement
verified with a previously trusted key. Confirm that it covers the right
architecture and the current revocation list. The package and a digest listed
beside it on the same unauthenticated channel cannot establish initial trust.

In a private staging directory controlled by your account, set
`BOOTSTRAP_SHA256` to that authenticated digest and run:

```bash
cd /path/to/received-bootstrap
printf '%s  SHA256SUMS\n' "$BOOTSTRAP_SHA256" | sha256sum --check --strict &&
  sha256sum --check --strict SHA256SUMS
```

Proceed only after both checks pass. Provision the verified directory at
`/usr/local/lib/livedock-bootstrap`, on a trusted parent path, with root
ownership and no group or other write permission. Create the destination once
and keep its name separate from the release set:

```bash
sudo mkdir -m 0755 /usr/local/lib/livedock-bootstrap &&
  sudo cp -RP -- \
    livedock-install livedock-verify-release install-release.sh release-verify.sh trust SHA256SUMS \
    /usr/local/lib/livedock-bootstrap/
sudo chown -R root:root /usr/local/lib/livedock-bootstrap
sudo chmod -R go-w /usr/local/lib/livedock-bootstrap
```

Confirm the protected placement before the first privileged run. Both commands
must print nothing:

```bash
sudo find /usr/local/lib/livedock-bootstrap -xdev \
  \( ! -user root -o -perm /022 \) -print
sudo find /usr/local/lib/livedock-bootstrap -xdev -type f ! -links 1 -print
```

The installer repeats the ownership, permission, regular-file and
single-hardlink checks on the executable, wrapper, verifier and trust anchors.
The out-of-band `SHA256SUMS` digest remains the initial trust anchor; these
runtime checks detect a partial or unsafe copy but do not replace it.

The distributor builds from a reviewed checkout using the pinned Go toolchain:

```bash
server/scripts/build.sh amd64 VERSION
scripts/release/prepare-native-bootstrap.sh amd64 /path/to/new-bootstrap
```

Use `arm64` for that architecture. Verify the build provenance and authenticate
the printed digest through the independent channel. The helper prepares a
directory and does not sign or publish it.

## Check, verify and install

### Install from the public release

With the bootstrap provisioned and verified, the official Beta installs from the
public release:

```bash
sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
sudo /usr/local/lib/livedock-bootstrap/livedock-install --release 0.1.0-beta.1
```

The installer selects the exact tag, downloads the signed set and checks the
Ed25519 signature, key ID, pin, revocations, hashes, inventory and architecture
before writing anything. Bootstrap integrity references and the initial-trust
limitation are in [Trust and verification](BOOTSTRAP-TRUST.en.md).

Optionally, `--dry-run` shows the plan without installing:

```bash
sudo /usr/local/lib/livedock-bootstrap/livedock-install --release 0.1.0-beta.1 --dry-run
```

### Install from an offline set

```bash
sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
sudo /usr/local/lib/livedock-bootstrap/livedock-install --local /path/to/release-set --dry-run
sudo /usr/local/lib/livedock-bootstrap/livedock-install --local /path/to/release-set
```

`--local` accepts a directory from offline media. Prepare the unpacked set away
from the bootstrap directory. The native verifier requires at least
`homologated-artifact` for explicit offline input, including signed experimental
sets with separate test trust. It checks the Ed25519 signature, key ID, pin,
revocation list, signed SHA-256 and size, homologation record, architecture and
complete native inventory. The installer extracts only those verified payloads
into private staging.

`--check` checks the host, dependencies, occupied ports and available space
without a release or network access. `--dry-run` also verifies the selected
release and prints the plan. It uses temporary staging and the maintenance
lock. With no arguments, the command displays help. `--version` prints the
bootstrap build version. On installation, reviewing the signed version and
typing `YES` authorizes the existing native installer to provision and verify
the services.

### HTTPS releases

Once an authorized version is published, `--release VERSION` selects that
exact tag from the LiveDock GitHub releases API. Stable versions have the form
`X.Y.Z` and Beta versions `X.Y.Z-beta.N`. Downloads require a signed
`official-release` manifest for the matching version, channel, tag and
authorization, sourced from the public repository's `main`. A draft is
rejected even when its prerelease flag is clear. An authorized Beta can have
its prerelease flag set. There is no automatic version selection.

For a private GitHub release, add `--private` and enter a fine-grained token
limited to that repository with read-only `Contents` access and the shortest
practical expiry. A broader classic token is unnecessary. An administrator can
also use `--release VERSION --mirror HTTPS_DIRECTORY --private` for a
controlled HTTPS directory serving the selected release. It must serve the
manifest, detached signature, architecture bundle and homologation record by
their existing asset basenames. The inventory is checked both inside the signed
bundle and against its individual signed manifest entry. The same official
release policy applies to either transport. Private Alpha fixtures use
`--local`.

Tokens are entered on a terminal without echo and sent in the authorization
header only. The token goes to the selected HTTPS origin, so do not reuse a
GitHub token with a mirror you do not control. Mirror requests reject
redirects. GitHub asset requests can follow one HTTPS redirect to a GitHub
asset host without forwarding the token. Downloads use the host's trusted CA
bundle and fail if the TLS certificate, signature, file size or hash cannot be
validated. Proxy environment variables are ignored; use `--mirror` for a
controlled HTTPS source reachable from the host.

## First administrator and camera

1. From your workstation, establish a loopback-only SSH tunnel. Verify the
   server's SSH host key through your normal trusted provisioning channel:

   ```bash
   ssh -o StrictHostKeyChecking=yes -o ExitOnForwardFailure=yes -N -L 127.0.0.1:8080:127.0.0.1:8080 user@server
   ```

   Replace `user` and `server` with the administration account and host whose
   key you verified.

2. Open `http://127.0.0.1:8080/setup` in a browser that honors Secure cookies on
   loopback, such as Chromium. Each HTTP hop is loopback-only and SSH
   encrypts the connection between machines. Use the same hostname for setup
   and login. A LAN or VPN IP in an HTTP browser URL is outside this flow.
3. Read the setup token on the host in a private privileged terminal:

   ```bash
   sudo cat /var/lib/livedock/setup-token
   ```

   Enter it in the form with a unique, strong password. LiveDock
   invalidates the setup token after the first administrator is created.
   Keep Secure cookies and CSRF settings enabled.
4. In **Cameras**, register an authorized camera and enter its credentials in
   the designated fields. Use **Monitoramento** to select it and verify
   playback. For Managed Android, configure a trusted HTTPS endpoint and set
   `LIVEDOCK_PUBLIC_RTSP_BASE` to the RTSP address reachable on your LAN or VPN.

The bootstrap refuses a second installation over an existing `/opt/livedock`.
The update path never creates an administrator, and the Server deletes the setup
token once a user exists, so reinstalling cannot recreate the first
administrator.

For access over an IP or hostname without a tunnel, use the
[HTTPS reverse proxy guide](../web/REVERSE-PROXY.md). A reverse proxy with a
certificate trusted by the client can serve a private address, including over
a VPN. Restrict the trusted proxy CIDR and preserve the external Host and HTTPS
scheme. Keep the normal TLS checks enabled. A VPN can also carry the SSH tunnel.

| Port | Purpose and exposure |
| --- | --- |
| TCP 8080 | Server Web/API and internal media authorization, loopback |
| TCP 8888 | HLS upstream for the Server, loopback |
| TCP 8889 | WebRTC signaling upstream for the Server, loopback |
| TCP 9997 | Authenticated MediaMTX Control API, loopback |
| TCP 8554 | RTSP distribution, trusted LAN or VPN only |
| UDP 8189 | WebRTC media (ICE), trusted LAN or VPN only |
| TCP 443 | Optional HTTPS reverse proxy, according to deployment policy |

SSH uses the host's configured SSH port. The installer does not change the
firewall, DNS, VPN or reverse proxy.

Confirm the effective exposure before creating an administrator:

```bash
sudo ss -ltnp | grep -E ':(8080|8888|8889|9997)[[:space:]]'
sudo ss -ltnup | grep -E ':(8554|8189)[[:space:]]'
```

The first group must show `127.0.0.1`. The second may show the trusted LAN or
VPN address. A loopback port bound to a wildcard address is a finding to resolve
before continuing; do not disable Secure cookies or CSRF to compensate.

## Maintenance and diagnosis

- Check service state with `systemctl status livedock-server mediamtx livedock-watchdog`
  and verify the local health endpoint at `http://127.0.0.1:8080/healthz`.
- Existing coordinated installations use `livedock-update check` and
  `livedock-update install` with a local release set. An already installed
  version is reported before the bootstrap touches product state.
- Use `livedock-backup create` and `livedock-backup verify CHECKPOINT`. For a
  deployment journal, partial state or restore hold, follow the
  [native recovery runbook](../administration/NATIVE-LIFECYCLE.md).
- The native rollback command uses the retained signed release and preserves
  the database. A first installation has no previous release. The coordinated
  `/opt/livedock/current/uninstall-release.sh` stops and disables the services
  while retaining data, configuration, backups and containment.

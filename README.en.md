# LiveDock

**Centralize. Distribute. View.**
Your cameras. Your devices. Your infrastructure.

[![License](https://img.shields.io/badge/license-Apache--2.0-00CC66?style=flat-square)](LICENSE)
[![Version](https://img.shields.io/badge/version-0.1.0--beta.2-2A3640?style=flat-square)](https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.2)
[![Server](https://img.shields.io/badge/server-Linux-2A3640?style=flat-square)](docs/server/NATIVE-BOOTSTRAP.md)
[![Clients](https://img.shields.io/badge/clients-Android%20%7C%20Web-22B8CF?style=flat-square)](docs/compatibility/DEVICES.md)

[Português](README.md) · **English**


LiveDock brings your cameras together in one place and delivers the video to the
devices you already use. It runs on your own hardware, keeps camera credentials
on your network, and needs no cloud account, telemetry or server-side
transcoding.

**Current version: `0.1.0-beta.2`** — Beta release published under
[Releases](https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.2).

## What you get

- **One place for every source.** IP cameras, NVR/DVR channels, Frigate, go2rtc
  and other RTSP servers are registered once and shared with the people you
  authorize.
- **Fewer camera connections.** Several viewers of the same profile use a single
  origin connection instead of one per screen.
- **No transcoding.** The video plane forwards the streams your cameras already
  produce; the server does not re-encode them.
- **Your hardware, your rules.** Server, database, credentials and permissions
  stay on your infrastructure.
- **Any screen.** Android (12+) and modern browsers, with configurable grids,
  fullscreen, audio and picture-in-picture.
- **Reversible operation.** Signed releases, checkpoints, coordinated updates,
  documented rollback and a media watchdog.

## One camera, many viewers


*Without LiveDock: four viewers, twelve direct connections.*


*With LiveDock: three origin connections shared by four viewers.*

| Example with 3 cameras and 4 viewers | Without LiveDock | With LiveDock |
|---|---:|---:|
| Connections to the sources | 12 | 3 |

This is a theoretical example, not a benchmark: it assumes every viewer uses the
same 2 Mbps profile and it is not a universal bandwidth claim. The camera's own
connection limits still apply.

### Protocols in BETA.2

LiveDock centralizes access to streams. Cameras and NVRs can be direct
sources. go2rtc and Frigate are optional integrations. Managed viewers reach
the gateway without access to the camera VLAN.

- **Android over HTTPS/HLS:** uses the Server's HTTPS listener, usually
  `443/tcp`. Use this option for HTTPS proxies, VPNs and restricted VLANs.
  HLS segments can add latency.
- **Android over RTSP/TCP:** uses HTTPS for device management and an additional
  media port, usually `8554/tcp`. Conventional RTSP is cleartext. Use a trusted
  network or VPN. RTSP remains the default.
- **Web/PWA:** HLS uses HTTPS. WebRTC signals over HTTPS and sends media over
  the MediaMTX ICE listener. The native Android app provides Wallmount and
  basic kiosk controls.

See the [proxy and ports guide](docs/web/REVERSE-PROXY.md) and
[Android grid and kiosk settings](docs/android/GRID-PREFERENCES.md).

## Gallery

<table>
  <tr>
    <td width="50%"><img src="docs/assets/screenshots/web-monitoring-desktop.webp" alt="LiveDock Web monitoring with a four-camera grid in a desktop browser"></td>
    <td width="50%"><img src="docs/assets/screenshots/web-monitoring-mobile.webp" alt="LiveDock Web monitoring with the same cameras in a mobile browser"></td>
  </tr>
  <tr>
    <td colspan="2"><em>Illustration omitted from this distribution pending rights confirmation.</em></td>
  </tr>
</table>

The screenshots show the real interface running with synthetic fixtures.

## Quick install

Requirements: a clean Debian or Ubuntu host with systemd, root access, `curl`
and the Debian/Ubuntu system utilities. AMD64 is the validated architecture;
ARM64 builds and has install evidence but no physical homologation yet. Go,
Java, Docker, Node.js and a GPU are not required on the server.

Replace `amd64` with `arm64` in the file names on ARM64 servers. The
`SHA256SUMS` integrity anchor differs by architecture: use
`161d1050616a4d11b00f78d3044ebe91c5a56332e4a83faaaaccd3eaa28dad63` for AMD64 and
`383c6999d4304e778c692af4a85924b3b72d329b51aa087af7c6e31974ada840` for ARM64.
Copy the whole block into a single shell: `set -euo pipefail` stops the sequence
on the first download, extraction, checksum, provisioning or verification
failure, and nothing is installed.

```bash
set -euo pipefail

# 1. Download and extract the installer
curl -fLO https://github.com/vitorgfaustino/livedock/releases/download/v0.1.0-beta.2/livedock-bootstrap-amd64-0.1.0-beta.2.tar.gz
tar -xzf livedock-bootstrap-amd64-0.1.0-beta.2.tar.gz
cd livedock-bootstrap-amd64-0.1.0-beta.2

# 2. Verify the installer integrity
export BOOTSTRAP_SHA256="161d1050616a4d11b00f78d3044ebe91c5a56332e4a83faaaaccd3eaa28dad63"
printf '%s  SHA256SUMS\n' "$BOOTSTRAP_SHA256" | sha256sum --check --strict
sha256sum --check --strict SHA256SUMS

# 3. Provision the verified bootstrap
sudo mkdir -m 0755 /usr/local/lib/livedock-bootstrap
sudo cp -RP -- livedock-install livedock-verify-release \
  install-release.sh release-verify.sh trust SHA256SUMS \
  /usr/local/lib/livedock-bootstrap/
sudo chown -R root:root /usr/local/lib/livedock-bootstrap
sudo chmod -R go-w /usr/local/lib/livedock-bootstrap

# 4. Install the public release
sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
sudo /usr/local/lib/livedock-bootstrap/livedock-install --release 0.1.0-beta.2
```

The installer downloads the exact release, checks the Ed25519 signature, the
pinned key, the revocation list, hashes, inventory and architecture, and only
then writes files. Review the presented version and type `YES`. To see the plan
without installing, add `--dry-run` before the final command.

After installation, open the setup over an SSH tunnel and create the first
administrator:

```bash
ssh -o StrictHostKeyChecking=yes -o ExitOnForwardFailure=yes -N \
  -L 127.0.0.1:8080:127.0.0.1:8080 user@server
# open http://127.0.0.1:8080 and read the token on the server:
sudo cat /var/lib/livedock/setup-token
```

Full guide: [native installation](docs/server/NATIVE-BOOTSTRAP.md) ·
[trust and verification](docs/server/BOOTSTRAP-TRUST.en.md).

## Android app

Download `livedock-app-0.1.0-beta.2-release.apk` from the
[release](https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.2)
and install it on Android 12 or newer. The APK is `app.livedock.android`,
versionCode 5, signed with APK Signature Scheme v3. Expected APK SHA-256:
`a4fd07ca18793f15554c849dc5eaba50b27eaee7c83d0057ade2bd85b15e5491`.
Expected certificate SHA-256:
`ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b`.

## Recommended requirements

| Usage | CPU | RAM | SSD |
|---|---:|---:|---:|
| 1–4 cameras | 1 vCPU | 1 GB | 10 GB |
| 5–10 cameras | 2 vCPU | 2 GB | 15 GB |
| 11–20 cameras | 2 vCPU | 2 GB | 20 GB |

These are starting points for provisioning, not homologated limits. Ports
`8080`, `8888`, `8889` and `9997` stay on loopback; `8554/tcp` and `8189/udp`
must stay on a trusted LAN or VPN. Details in
[requirements](docs/REQUIREMENTS.md) and
[compatibility](docs/compatibility/DEVICES.md).

## Trust and verification

- **Initial trust:** the installer package comes from the official GitHub
  release, published by the `vitorgfaustino` account. The integrity reference is
  the SHA-256 of the `SHA256SUMS` file, documented in
  [BOOTSTRAP-TRUST](docs/server/BOOTSTRAP-TRUST.en.md).
- **Integrity:** the step 2 check detects corruption or replacement during
  download. It is **not** independent authentication when the value is read from
  the same channel.
- **Releases:** every release artifact is authenticated by an Ed25519 signature
  (key `livedock-server-release-2026`) and verified by the installer. The public
  key and fingerprint ship with the installer.

Independent authentication of the installer itself is a known limitation since
BETA.1, with the fix proposal documented in
[BOOTSTRAP-TRUST](docs/server/BOOTSTRAP-TRUST.en.md).

## Documentation

| Document | Content |
|---|---|
| [Native installation](docs/server/NATIVE-BOOTSTRAP.md) | Install, verification, first access and maintenance |
| [Requirements](docs/REQUIREMENTS.md) | Requirements, compatibility and sizing |
| [Native operations](docs/administration/NATIVE-LIFECYCLE.md) | Update, checkpoint, rollback and recovery |
| [Security](SECURITY.md) | Security model and vulnerability reporting |
| [Roadmap](ROADMAP.md) | Product status and known limits |
| [Documentation index](docs/README.md) | All technical guides |

## License

Apache License 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).

LiveDock is an independent project. It is not affiliated with camera or NVR
vendors, Frigate, go2rtc or MediaMTX. Trademarks belong to their owners.

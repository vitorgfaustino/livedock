# LiveDock

**Centralize. Distribute. View.**
Your cameras. Your devices. Your infrastructure.

[![License](https://img.shields.io/badge/license-Apache--2.0-00CC66?style=flat-square)](LICENSE)
[![Status](https://img.shields.io/badge/status-Beta-00CC66?style=flat-square)](ROADMAP.md)
[![Server](https://img.shields.io/badge/server-Linux-2A3640?style=flat-square)](docs/server/INSTALLATION.md)
[![Clients](https://img.shields.io/badge/clients-Android%20%7C%20Web-22B8CF?style=flat-square)](docs/compatibility/DEVICES.md)

[Português](README.pt-BR.md) · English


LiveDock brings your cameras together in one place and shares them with the
devices you already use. It runs on your own hardware, keeps camera credentials on
your network and gives you one place to manage people, devices and access, with
no cloud account and no transcoding on the server.

**LiveDock Beta**

LiveDock is in active development, focused on performance, stability, privacy and
ease of use. New features and compatibility improvements will arrive in upcoming
versions. Current capabilities and known limits are tracked in the
[roadmap](ROADMAP.md).

For remote access, we recommend a VPN or a secure access setup.

## Why LiveDock?

- **One place for every source.** Cameras, NVR channels, Frigate, go2rtc and
  other RTSP servers are registered once and shared with the people who need
  them.
- **Fewer connections to the cameras.** When several viewers watch the same
  stream profile, LiveDock keeps one origin connection per profile instead of
  one per viewer. This is the main difference from connecting every device
  straight to every camera.
- **No transcoding in the middle.** The video plane forwards the streams your
  cameras already produce. LiveDock does not re-encode them on the server.
- **Your hardware, your rules.** The control plane, the database, the
  credentials and the access rules stay on your infrastructure.
- **Any screen.** Watch on Android and in a modern browser, with configurable
  camera walls for a desk, a living room or a small office.
- **Operations that can be undone.** Signed releases, checkpoints, coordinated
  updates, a documented rollback and a watchdog that contains media when a
  security-critical change cannot be confirmed.

## One camera, many viewers

There are two ways to give four screens the same three cameras.

**Without LiveDock** — each device establishes its own connections to the
cameras, increasing bandwidth consumption and the number of simultaneous
connections at the video sources.

**With LiveDock** — LiveDock centralises the connections to the cameras and shares
the streams with authorised devices, reducing redundant connections and the load
on the video sources.


*Without LiveDock: four viewers, twelve direct connections.*


*With LiveDock: three origin connections shared by four viewers.*

| Metric | Without LiveDock | LiveDock |
|---|---:|---:|
| Cameras | 3 | 3 |
| Viewers | 4 | 4 |
| Connections at the sources | 12 | 3 |
| Aggregated traffic at the sources | 24 Mbps | 6 Mbps |

In this example the sources carry **75% fewer connections and 75% less
aggregated traffic**. The numbers describe one specific situation:

- it is a theoretical example, not a benchmark;
- every viewer uses the same stream profile for each camera, at 2 Mbps;
- the reduction happens **at the sources**;
- it is not a universal bandwidth saving and not an equivalent reduction in
  total network traffic — distribution to the four viewers still costs the
  corresponding output traffic;
- MAIN and SUB profiles may require separate origin connections;
- real results depend on the profiles in use, the number of viewers and the
  behaviour of each source.

## More devices, fewer connections on the cameras

Many IP cameras and NVRs limit how many viewers can watch at the same time,
especially on the high-resolution stream. Reolink, for example, documents two
simultaneous viewers on the clear stream for most of its cameras and NVRs.

LiveDock keeps one connection per shared stream profile at the camera and lets
several authorised devices watch it. You can add monitoring screens without
opening a new connection to the camera for each one, which reduces the load on
the sources and makes better use of the equipment you already have.

- The camera's own limit still applies to the connections LiveDock opens.
- A LiveDock viewer does not need a new direct connection to the camera when it
  uses the same shared profile.
- MAIN and SUB are separate profiles and may use separate origin connections.
- Other systems connected directly to the camera keep consuming their own
  connections.
- Publishing the same origin under different paths can create additional
  connections.
- LiveDock capacity is not unlimited: it depends on the server, the network and
  the video profiles in use.

LiveDock does not change or remove the manufacturer's internal limits. Reference:
[Reolink — How many online users can live view the camera at the same
time](https://support.reolink.com/articles/360008742233-How-Many-Online-Users-can-Live-View-the-Camera-at-the-Same-Time/).

## Product gallery

<table>
  <tr>
    <td width="50%"><img src="docs/assets/screenshots/web-monitoring-desktop.webp" alt="LiveDock Web monitoring a four-camera grid on a desktop browser"></td>
    <td width="50%"><img src="docs/assets/screenshots/web-maximized.webp" alt="A single camera maximised, showing the MAIN stream and the restore control"></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/assets/screenshots/web-monitoring-mobile.webp" alt="LiveDock Web monitoring the same cameras on a phone-sized browser"></td>
    <td width="50%"><img src="docs/assets/screenshots/web-camera-selection.png" alt="Camera selection panel with layout picker, search and per-camera permissions"></td>
  </tr>
  <tr>
    <td colspan="2"><em>Illustration omitted from this distribution pending rights confirmation.</em></td>
  </tr>
</table>

The screenshots show the real interface running in a local demonstration
environment. The video scenes are synthetic fixtures, not real installations.
The interface is currently in Portuguese; localisation is on the roadmap.

## Main features

**Distribution and playback**

- RTSP sources, including IP cameras, individual NVR/DVR channels, Frigate,
  go2rtc and other MediaMTX instances.
- Separate MAIN and SUB streams per camera, with automatic selection: SUB for
  the grid, MAIN for the maximised view and a fallback when a profile is
  unavailable.
- WebRTC (WHEP) and HLS in the browser, with automatic fallback and no server
  transcoding.
- Native RTSP playback on Android.

**Monitoring**

- Camera walls with 1, 2, 4, 6, 9 and 12 positions, a safe limit of six active
  players and pagination for the larger layouts.
- Camera selection with search, bulk selection and independent limits for
  selection and active players.
- Maximised view, picture-in-picture, fullscreen, audio controls and optional
  statistics.
- Persistent per-orientation layouts on Android.

**Access and security**

- Users, per-camera read permissions, administrator roles and session
  revocation.
- Managed Android devices with device-scoped credentials; the account password
  is never stored on the device.
- Privacy defaults: no recording, no thumbnails, no-store responses, players
  released when the tab is hidden or the session ends.
- Android `FLAG_SECURE` on connection, playback and grid screens.
- Optional statistics and per-camera indicators that can be turned off.

**Operations**

- Native Linux installation with systemd, or a Docker Compose profile on a
  Linux host.
- Signed release manifests (Ed25519) plus SHA-256 verification, checkpoints and
  coordinated updates.
- `livedock-backup`, `livedock-update` and rollback of binaries and units.
- Watchdog supervision with media containment when a critical revocation cannot
  be confirmed.
- Administrator panels for cameras, users, devices, gateway state, logs and
  Android update distribution.

## Compatibility

The table separates what has been validated from what depends on configuration
or is still planned. "Supported" means the feature exists and was exercised;
"conditional" means it depends on the device, browser, profile or codec;
"planned" means it is not implemented.

| Capability | Status | Notes |
|---|---|---|
| RTSP sources | Supported | `rtsp://` only, with no embedded credentials, Basic or Digest. RTSPS is rejected. |
| IP cameras | Supported | Any camera exposing a standard RTSP stream. No vendor is individually certified. |
| NVR/DVR channels | Supported | Register one RTSP channel per camera. |
| Frigate, go2rtc, other MediaMTX instances | Supported | Used as RTSP sources. None of them is required. |
| H.264 / AVC | Supported | Validated in Web (HLS and WebRTC) and on Android. |
| H.265 / HEVC | Conditional | Functional on the Android reference tablet with a hardware decoder and a synthetic Main 8-bit fixture; real H.265 cameras are not homologated. Browser playback depends on the browser, GPU and stream. |
| Android client | Supported | Standalone and Managed. One reference tablet (Android 12 / API 31) physically homologated. |
| Web client | Supported | Chromium 158 on desktop; responsive mobile layout approved. Safari and Firefox are not individually homologated. |
| Linux AMD64 | Supported | Native installation and Docker Compose profile. |
| Linux ARM64 | Built, not homologated | Bundles compile and were inspected; no physical ARM64 server homologation yet. |
| Android TV, kiosk mode, pre-Android 12 | Planned | Not implemented. |
| Simultaneous 9/12 decoders | Not claimed | Larger layouts paginate at six active players. |

Server-side requirements are Linux with systemd for the native installation, or
a Linux Docker host with Compose v2. Docker Desktop does not provide the Linux
host networking semantics the Compose profile relies on.

## Standalone and Managed modes

The Android app runs in two isolated modes. Data from one mode is never read by
the other.

| | Standalone | Managed |
|---|---|---|
| Server required | No | Yes, one LiveDock Server per app |
| Catalog | Local database | Server catalog, cached encrypted on the device |
| Camera credentials | Per-origin, encrypted with an Android Keystore key | Device-scoped credential issued by the server |
| Access control | The device owner | Account role and per-camera permissions |
| Revocation | Not applicable | Device revocation and disconnect |
| Updates | Manual APK installation | Optional APK distribution by the server, confirmed in the Android installer |

Managed mode registers each device separately, so a lost tablet can be revoked
without changing the account password. The server stores the APK and its
metadata; the Android installer, not the server, validates the signature.

## Architecture

![Diagram: IP cameras, NVR/DVR, Frigate and go2rtc feed a self-hosted LiveDock group containing the Server, MediaMTX, SQLite and the watchdog, which distributes video to Android, a browser and compatible RTSP clients](docs/assets/illustrations/livedock-architecture.webp)

LiveDock separates the control plane from the video plane:

```text
LiveDock Web / LiveDock APP        clients
            |
            | HTTPS / API
            v
    LiveDock Server (Go, SQLite)   configuration, authorization, APIs
            |
            | control and authorization
            v
        MediaMTX 1.21.4            video distribution (RTSP, HLS, WebRTC)
            |
            | RTSP
            v
      Camera sources
```

- **LiveDock Server** is the control plane: users, cameras, permissions,
  sessions, playback authorization, the device API, Android update
  distribution and MediaMTX integration. It stores state in local SQLite.
- **MediaMTX** is the official external video plane, pinned to release 1.21.4.
  It pulls the camera streams and serves them over RTSP, HLS and WebRTC.
- **SQLite** holds configuration and authorization data. It is not part of the
  media path.
- **livedock-watchdog** supervises gateways and revocation state. It is not an
  intermediary for media traffic.

LiveDock does not fork MediaMTX and does not implement its own video engine,
transcoder, recorder, object detection or facial recognition. There is no
central cloud service: the server is the only coordination point, and it is
yours.

## Security and privacy

- **Privacy by design.** LiveDock runs on your infrastructure, does not require an
  account with a cloud service and does not send usage telemetry to the
  developers. Operational information — app version, device state and playback
  indicators — is used locally for management and diagnostics. In Managed mode,
  the information needed to administer the devices is sent to your own LiveDock
  Server. Your images, credentials and operational information stay under your
  control.
- HTTPS is required in front of the web interface and the managed device API;
  RTSP is cleartext, so keep camera traffic inside a trusted LAN or VPN.
- Camera credentials are encrypted at rest with AES-GCM and a key from the
  Android Keystore on the device, and bound to the account on the server.
- Managed sessions use a separate Keystore key. The account password is used
  once and is not persisted.
- Server releases and native bundles are authenticated with a detached Ed25519
  signature over the manifest, in addition to SHA-256 verification. The first
  installation must obtain the public key and fingerprint from an independent
  channel: the release set is not its own trust anchor.
- Revocations are durable. Access changes are persisted and, when a critical
  revocation cannot be confirmed, the watchdog contains media after 30 seconds
  by default, survives a Server restart or host reboot and requires a manual
  resume. This is a containment mechanism, not a guaranteed delivery bound:
  already buffered media and a failed supervisor remain residual risks.
- Privacy is a set of defaults, not a guarantee against a compromised device. A
  browser or operating system can still take screenshots, and media already
  delivered can persist briefly in a buffer.

| Information | Where it stays |
|---|---|
| Camera credentials | Encrypted on the device (Android Keystore) and in your server database |
| Device registration, app version, Android version and state | Your LiveDock Server |
| Sessions and playback authorisation | Your LiveDock Server |
| Playback statistics and connection indicators | Your device or browser only |
| Request logs and audit records | Your server filesystem and SQLite |
| Server to media plane | Loopback Control API, HLS and WHEP |
| RTSP camera sources | MediaMTX connects directly to the origins you configure |
| Browsers and managed devices | They connect to your LiveDock Server over HTTPS |
| Other external services | Only what you configure: origins, reverse proxy, DNS resolver |
| Usage telemetry sent to the developers | None |

LiveDock does not contact the developers. External connections are the ones you
configure: the RTSP origins MediaMTX connects to, your reverse proxy, your DNS
resolver and the devices that reach your server.

Known security limitations and the threat model are documented in
[SECURITY.md](SECURITY.md). Report vulnerabilities privately, never as a public
issue.

## Quick install

On a clean Debian or Ubuntu host with systemd, use the authenticated
`livedock-install` bootstrap for Linux AMD64 or ARM64. The distributor supplies
the bootstrap and an independently authenticated checksum. For an offline
installation, also obtain the signed release set.

```bash
sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
sudo /usr/local/lib/livedock-bootstrap/livedock-install --local /path/to/release-set
```

After installation, open the admin setup through a local SSH tunnel or an
HTTPS reverse proxy. Create the first administrator, add a camera and verify
playback in **Monitoramento**. The guide covers trust verification, first
access, and maintenance. BETA.1 is pending publication.
[Native installation guide](docs/server/NATIVE-BOOTSTRAP.md)

## Updates and maintenance

![Five-step lifecycle: signed release, verification, checkpoint, coordinated deployment and healthcheck, with a protected recovery path returning to the checkpoint](docs/assets/illustrations/signed-update-lifecycle.webp)

```bash
sudo livedock-update check /path/to/local-release-set
sudo livedock-update install /path/to/local-release-set
sudo livedock-update rollback               # list the prior eligible release
sudo livedock-update rollback <version>     # binaries and units only
```

- Updates are never automatic. An operator starts every update and reviews the
  release identity.
- The update takes a stopped checkpoint, verifies the Server, SQLite, watchdog
  and Control API, and activates the components together.
- Rollback restores binaries and units; it never restores the database. A
  restore that cannot prove authorization continuity keeps both services offline
  for review, and a divergent restore may require offline recovery.
- `livedock-backup create` writes a private, verified checkpoint. Back up the
  database together with `updates/` so published Android versions remain
  consistent.
- `livedock-update` and `livedock-backup` are part of the native installation.
  The Docker Compose profile does not include `livedock-admin`, and Compose
  recovery is not homologated.

See [Native operations](docs/administration/NATIVE-LIFECYCLE.md) for interrupted
deployments, restore, retention and APK maintenance.

## System Requirements

**Suggested Server sizing**

These are starting points for provisioning, not homologated capacity. They
assume H.264 streams at 1–2 Mbps and a few simultaneous viewers. Active paths,
bitrate and viewer count matter more than registered cameras.

| Cameras | CPU | RAM | SSD |
|---|---:|---:|---:|
| 1–4 | 1 vCPU | 1 GB | 10 GB |
| 5–10 | 2 vCPU | 2 GB | 15 GB |
| 11–20 | 2 vCPU | 2 GB | 20 GB |
| 21–40 | 4 vCPU | 4 GB | 30 GB |

No dedicated GPU is required. LiveDock does not record or transcode; it
distributes the streams your cameras already produce.

**Suggested hardware**

- Reused Intel Core i3/i5 or AMD equivalent computers.
- Corporate mini PCs such as Dell OptiPlex, Lenovo ThinkCentre and HP EliteDesk.
- Intel N100/N150 mini PCs or equivalents.
- A VM or LXC on Proxmox.
- Raspberry Pi 4/5: ARM64 builds exist, but physical ARM64 is not homologated
  yet.

**Software**

- Linux AMD64 (validated) or ARM64 (builds; physical hardware not yet homologated)
  with systemd, or a Linux Docker host with Compose v2.
- An HTTPS reverse proxy for the Web interface and managed devices.
- RTSP `8554/tcp` and WebRTC ICE `8189/udp` reachable only on a trusted LAN or
  VPN.

**Android**

- Android 12 (API 31) or newer.
- 4 GB RAM recommended; 2 GB for basic use (initial guidance, not a measured
  minimum).
- Hardware H.264 decoding. H.265 depends on a compatible hardware decoder and a
  validated profile.
- One reference tablet was homologated. Other devices and Android TV are not
  homologated yet.

**Browser**

- A current Chromium-based browser. Firefox and Safari are not homologated.
- WebRTC needs UDP `8189` on the trusted network.

See [requirements and sizing](docs/REQUIREMENTS.md) for the full tables and
limits, and [measured devices and codecs](docs/compatibility/DEVICES.md) for the
Android evidence. Building from source is documented in
[Build Android](docs/development/BUILD-ANDROID.md).

## Roadmap

The public roadmap is in [ROADMAP.md](ROADMAP.md). In short:

**Available today**

- Server control plane, web monitoring, Android Standalone and Managed modes.
- MAIN/SUB policy, layouts, fullscreen, audio, privacy defaults.
- Native installation, signed lifecycle, backup, restore, rollback and watchdog.
- Android update distribution through the server.

**In development**

- A guided installer that downloads and verifies a signed release set.
- Performance and stability work, longer soaks and broader device coverage.
- Extended ARM64 homologation.
- Kiosk and launcher modes for dedicated tablets.
- Localised interfaces, starting with the web pages and the Android app.

**Planned**

- Complete Privacy Mode specification and M3U export with per-camera permissions.
- Additional update channels for beta and stable releases.
- Independent security audit before a stable public release.

No release dates are promised.

## Documentation

| Document | Purpose |
|---|---|
| [Documentation index](docs/README.md) | Entry point for all public docs |
| [Requirements and sizing](docs/REQUIREMENTS.md) | Server and Android requirements, compatibility matrix and network sizing |
| [Server installation](docs/server/INSTALLATION.md) | Native bundle, Compose, backup and rollback |
| [Native operations](docs/administration/NATIVE-LIFECYCLE.md) | Update, checkpoint, restore and recovery |
| [Administrator recovery](docs/administration/ADMIN-RECOVERY.md) | Local password verify/reset and recovery |
| [Web usage](docs/web/USAGE.md) | Monitoring, profiles, protocols and limits |
| [Android status](docs/android/CURRENT-STATUS.md) | APP identity, builds and known limits |
| [Device compatibility](docs/compatibility/DEVICES.md) | Measured devices and codecs |
| [Architecture](docs/server/ARCHITECTURE.md) | Control plane and data model |
| [Security policy](SECURITY.md) | Disclosure process and security model |
| [Release pipeline](docs/development/RELEASE-PIPELINE.md) | Candidate, signing and publication |
| [Roadmap](ROADMAP.md) | Product status and planned work |

## License

Copyright 2026 the LiveDock project contributors.

LiveDock is licensed under the Apache License 2.0. See [LICENSE](LICENSE) and
[NOTICE](NOTICE) for third-party components. The illustrations in
`docs/assets/` are AI-generated assets; their origin, model and usage conditions
are recorded in [docs/assets/README.md](docs/assets/README.md) and
[docs/assets/LICENSE.md](docs/assets/LICENSE.md).

Contributions are welcome under the same license. Read
[CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md) before opening a
pull request.

## Credits and technologies

- **Go** and the Go standard library — Server and operational tooling.
- **SQLite** (`modernc.org/sqlite`, pure Go) — local state.
- **MediaMTX** — the pinned external video plane; the project is not forked.
- **AndroidX Media3 / ExoPlayer** — native Android RTSP playback.
- **HTMX** and **HLS.js** — server-rendered administration and browser
  playback, both served locally without a CDN.
- **Inter** — wordmark design source, not redistributed.
- **Magnific** — AI-generated commercial illustrations, created for this project
  and documented in the asset inventory.
- The LiveDock maintainers and contributors, who keep the project small,
  auditable and honest about its limits.

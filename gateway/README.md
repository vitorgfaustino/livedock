# LiveDock MediaMTX Gateway

Operational MediaMTX gateway for the LiveDock internal Alpha. MediaMTX is the
video plane; the LiveDock APP continues to use RTSP, while browsers can use HLS
and WebRTC. No transcoding, recording, mosaic generation, AI or custom streaming
engine is part of this directory.

## Pinned component

| Item | Value |
|---|---|
| Version | **MediaMTX 1.21.4** |
| License | MIT |
| Linux artifacts | `linux_amd64`, `linux_arm64` |
| Reference release | [v1.21.4](https://github.com/bluenviron/mediamtx/releases/tag/v1.21.4) |
| Configuration reference | [`mediamtx.yml` at v1.21.4](https://github.com/bluenviron/mediamtx/blob/v1.21.4/mediamtx.yml) |

Binaries are downloaded by the installation script and are **not versioned**.
Do not use `latest`. The script verifies the release SHA-256 before installing.

## Layout

| Path | Purpose |
|---|---|
| `config/mediamtx.example.yml` | Sanitized secure reference configuration with placeholders |
| `systemd/mediamtx.service` | Hardened systemd unit for a dedicated service user |
| `scripts/install.sh` | Native install/update helper with pinned version and checksum |
| `scripts/uninstall.sh` | Stop/remove helper; configuration preserved by default |
| `docker-compose.example.yml` | Optional official-image Compose profile for Linux |
| `tests/mediamtx.test.yml` | Loopback-only test profile with synthetic environment placeholders |
| `tests/README.md` | Test prerequisites, environment variables and G01–G16 guidance |

## Native quick start

```bash
sudo ./gateway/scripts/install.sh
sudo editor /etc/mediamtx/mediamtx.yml
sudo /opt/mediamtx/mediamtx --validate-conf=/etc/mediamtx/mediamtx.yml
sudo systemctl enable --now mediamtx
```

Use placeholders only until the real host configuration is prepared. The
installed configuration contains upstream credentials and must be restricted to
`root:mediamtx` mode `0640` (the installer does this). See
[INSTALLATION.md](../docs/gateway/INSTALLATION.md),
[CONFIGURATION.md](../docs/gateway/CONFIGURATION.md) and
[SECURITY.md](../docs/gateway/SECURITY.md).

## Ports

| Service | Default | Exposure |
|---|---:|---|
| RTSP/TCP | `8554/tcp` | Trusted LAN or VPN only |
| HLS | `8888/tcp` | Behind HTTPS reverse proxy / VPN |
| WebRTC signaling | `8889/tcp` | Behind HTTPS reverse proxy / VPN |
| WebRTC ICE | `8189/udp` | Trusted LAN or VPN; not carried by an HTTP reverse proxy |

The reference configuration disables the Control API, metrics, pprof, RTMP,
SRT, MoQ, playback and recording. In the first Linux deployment (Phase 03),
only RTSP/TCP was reachable from the LAN/VPN; HLS, WebRTC signaling and ICE
stayed on loopback. Argon2id and RTSP Basic were validated against the
installed 1.21.4 binary. In Phase 04 the gateway was integrated with LiveDock
Server through external HTTP authentication and a loopback-only Control API.

## Tests

The Phase 03 validation used synthetic H.264 origins and a loopback test profile.
See [tests/README.md](tests/README.md) and the
[Phase 03 audit](../docs/audits/PHASE-03-MEDIAMTX-GATEWAY.md). The test profile
is not a production configuration.

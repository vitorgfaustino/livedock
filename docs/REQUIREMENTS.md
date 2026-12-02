# LiveDock system requirements and sizing

[Português brasileiro](REQUIREMENTS.pt-BR.md)

LiveDock runs on Linux and serves the streams your cameras already produce. The
Server is a control plane and distributor: it does not record, transcode,
compose mosaics or run artificial intelligence. A dedicated GPU is not required.

**About the numbers.** Measured values come from the Alpha.3F AMD64 LXC sample,
the Phase 07A Debian 13 VM soak and the documented Android and Web tests.
Sizing tables, hardware suggestions and network examples are initial
provisioning guidance, not homologated capacity. Another host, camera, codec or
viewer count needs its own validation.

## 1. Server

| Item | Requirement |
|---|---|
| Operating system | Debian or Ubuntu with systemd for the native installation. Ubuntu 26.10 in an AMD64 LXC and Debian 13 AMD64 in a VM were exercised. |
| Architecture | AMD64 is the validated architecture. ARM64 bundles build and have install evidence, but no physical ARM64 server has been homologated. |
| Virtualization | A VM or LXC with working systemd. Proxmox is a common example; other hypervisors were not tested. |
| Docker Compose | Linux Docker Engine with Compose v2 and host networking. Docker Desktop does not provide the required Linux networking semantics. |
| Ports | `8080`, `8888`, `8889` and `9997` stay on loopback. `8554/tcp` (RTSP) and `8189/udp` (WebRTC ICE) are reachable only on a trusted LAN or VPN. |
| Runtime | Bash, coreutils, OpenSSL, `logrotate`, `curl`, `iproute2`, util-linux and systemd. Go, Java, Git, Docker and Node.js are not needed on the target host. |

No dedicated GPU is required for the current flow. MediaMTX forwards encoded
streams; the Server does not decode them. LiveDock is not an NVR and does not
record continuously.

## 2. Suggested sizing

These are starting points for provisioning, not homologated limits. They assume
H.264 streams around 1–2 Mbps and a few simultaneous viewers.

| Cameras | CPU | RAM | SSD |
|---|---:|---:|---:|
| 1–4 | 1 vCPU | 1 GB | 10 GB |
| 5–10 | 2 vCPU | 2 GB | 15 GB |
| 11–20 | 2 vCPU | 2 GB | 20 GB |
| 21–40 | 4 vCPU | 4 GB | 30 GB |

Active origin paths, bitrate, MAIN/SUB use, protocol, viewers and reconnections
matter more than the number of cameras registered in the catalogue. A camera
that is registered but not being watched consumes no video bandwidth.

The disk figures include the operating system, the product, retained releases,
checkpoints, logs and Android update storage. The Alpha.3F sample used 7.8 GB of
total storage with one source; 10 GB leaves little headroom for updates and
backups. Use an SSD and keep free space for staging and checkpoints.

## 3. Example hardware

- Reused Intel Core i3/i5 or AMD equivalent desktop computers.
- Corporate mini PCs such as Dell OptiPlex, Lenovo ThinkCentre and HP EliteDesk.
- Intel N100/N150 mini PCs or equivalents.
- A VM or LXC on Proxmox.
- Raspberry Pi 4/5: ARM64 builds exist, but physical ARM64 is not homologated
  yet.

These are examples, not certifications. Any Linux AMD64 machine with enough RAM
and SSD space can run the Server. A GPU is not part of the requirement.

## 4. Network sizing

Use the bitrate of the active profiles, not the camera's marketing resolution:

```text
Ingress = sum of bitrate of every active origin path
Egress  = sum of bitrate delivered to every viewer session
```

Example: 8 cameras at 1 Mbps, 3 viewers watching all cameras. LiveDock keeps
8 origin paths, so ingress is 8 Mbps and egress is 24 Mbps. Without sharing, the
cameras would carry 24 Mbps and 24 connections; the reduction at the source is
66.7%. The 24 Mbps still crosses the network to the viewers.

| Cameras | Viewers | Ingress | Egress |
|---:|---:|---:|---:|
| 4 | 3 | 4 Mbps | 12 Mbps |
| 8 | 3 | 8 Mbps | 24 Mbps |
| 16 | 3 | 16 Mbps | 48 Mbps |
| 32 | 3 | 32 Mbps | 96 Mbps |

MAIN and SUB are independent paths and may use two origin connections per
camera. Count them separately. Video bitrate varies, and protocols add overhead;
leave 20–30% headroom for bursts and keyframes. Gigabit Ethernet is ample for
the examples above, but Wi-Fi, VPN and internet uplinks often become the limit
before the Server does.

## 5. Android

- Android 12 (API 31) or newer. No Google Play Services dependency.
- 2 GB RAM for basic use; 4 GB or more recommended. These are initial guidance,
  not a measured minimum.
- Hardware H.264 decoding. H.265 works only with a compatible hardware decoder
  and a validated profile; real H.265 cameras are not homologated.
- The app plays up to six active players at once. Layouts with 9 or 12 positions
  paginate.
- On the reference tablet (Android 12, 4 GB, 1280x800), 2x and 4x 720p at 6 FPS
  were stable for 30 minutes; 4x had a memory caveat. 6x 720p at 6 FPS was the
  maximum observed in 10 minutes, not a continuous recommendation. 6x 360p at
  6 FPS ran for 30 minutes but was warm and is not recommended for continuous
  use.
- Other phones and tablets, Android TV, TV boxes, audio, RTP/UDP, real Wi-Fi and
  VPN were not validated. There is no Android TV launcher integration.
- Managed mode requires a LiveDock Server; Standalone mode does not.

## 6. Web

- Chromium 158 was tested with H.264 over HLS and WebRTC/WHEP on a trusted
  network. Firefox and Safari are not homologated.
- HTTPS through a reverse proxy is the normal deployment. Chromium accepted
  Secure cookies over the SSH loopback tunnel in the Alpha.3F homologation;
  do not generalize that result to browsers that were not tested.
- WebRTC needs UDP `8189`. LiveDock does not provide a TURN relay; use HLS when
  ICE cannot connect through a VPN, firewall or symmetric NAT.
- H.265 playback depends on the browser, GPU and stream. The browser decodes the
  video; the Server does not transcode or compose mosaics.
- The Web interface also limits active players to six and paginates larger
  layouts.

## 7. Measured consumption

| Sample | Result |
|---|---|
| Alpha.3F: Server / MediaMTX / Watchdog | About 45 / 50 / 10.5 MB PSS; total about 105.5 MB. CPU about 0.1% / 0–1% / 0% during HLS playback. |
| Alpha.3F: disk | Bootstrap about 11 MB; release set about 44 MB; first install about 136 MB; three retained releases about 406 MB; four checkpoints about 1.6 MB. |
| Phase 07A: Debian 13 VM, 30 min, MAIN/SUB | Server RSS about 53 MiB; MediaMTX RSS about 73 MiB. |
| Android: 2x 720p6, 30 min | About 32% of one core, 28 MiB peak PSS, 54 °C. |
| Android: 4x 720p6, 30 min | About 52% of one core, 43 MiB peak PSS, 66 °C. |
| Android: 6x 720p6, 10 min | About 82% of one core, 39 MiB peak PSS, 70 °C. Maximum observed. |

These are samples from the stated environments, not guaranteed maxima. PSS and
RSS are different measurements and are not added together.

## 8. Compatibility and limitations

- Linux AMD64 native, VM and LXC installations were exercised. Physical ARM64
  and Raspberry Pi are not homologated.
- Docker Compose works on Linux; Compose recovery is not homologated and
  Docker Desktop is not supported.
- Android was validated on one reference tablet. Other devices and Android TV
  are not homologated.
- Chromium is the validated browser. Firefox and Safari were not tested, and
  WebRTC across a general LAN, NAT, VPN or mobile network remains unvalidated.
- Eight or more Android streams, 1080p grids, H.265 Main 10 and real H.265
  cameras, audio, UDP, real Wi-Fi and VPN were not tested.
- MAIN/SUB selection works, but each profile is a separate origin path. Nine and
  twelve tile layouts paginate at six active players.
- LiveDock does not record, transcode, compose server-side mosaics or run
  artificial intelligence. It is not an NVR.

## 9. Detailed documentation

- [Server installation, update and rollback](server/INSTALLATION.md)
- [Native bootstrap](server/NATIVE-BOOTSTRAP.md)
- [Native lifecycle operations](administration/NATIVE-LIFECYCLE.md)
- [Server architecture](server/ARCHITECTURE.md)
- [Web usage](web/USAGE.md)
- [Android performance](android/PERFORMANCE.md)
- [Device compatibility](compatibility/DEVICES.md)
- [Alpha.3F Linux homologation](development/ALPHA-03F-LINUX-HOMOLOGATION.md)
- [Phase 07A readiness](audits/PHASE-07A-ALPHA-READINESS.md)
- [Alpha.3D.2 performance](audits/ALPHA-03D2-PERFORMANCE.md)

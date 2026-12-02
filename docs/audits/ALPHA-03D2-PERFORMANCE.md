# Alpha.3D.2: performance, fluidity and capacity

Status: **diagnostic and initial homologation complete. Measurements were
executed on DEV, physical Android and an authenticated desktop browser; no
speculative optimization was implemented.** This closes Alpha.3D.2 as a
diagnostic phase. It does not approve BETA.1 for production: the focused
10-minute Web run is transferred to final BETA.1 operational preparation, and
the Control API residual exposure requires mitigation or explicit acceptance.

Base: `c8a9871bbefa3e0fe24bcd9b45a5f1b35f53f0a3` (`develop`, PR #8 merged).
Branch: `agents/alpha-03d2-performance`. Server DEV:
`0.1.0-alpha.3.10-alpha3d1`, SQLite schema 7. No official VersionCode changed.

## 1. Method and environment

- Web: authenticated Chrome 152 on macOS (8 logical cores, 16 GB RAM,
  1440x900 at DPR 2), DEV monitor via
  `https://livedock-dev.example/`.
- Android: Teclast P80T, Android 12/API 31, 1280x800, ~3.9 GB RAM, debug app
  `0.1.0-alpha.3-debug` (VersionCode 3) connected to DEV. Existing app data was
  preserved; no uninstall or clear.
- Server: DEV native install, 2 vCPU, 2 GB RAM, Server and MediaMTX sampled
  with `ps`, `/proc`, `ss` and service status.
- WebRTC deltas were computed from `RTCPeerConnection.getStats()` cumulative
  counters over 29-30 s. Unavailable fields are reported as null, not zero.
- The browser tab was visible but not focused/occluded, so
  `requestVideoFrameCallback` and compositor presentation throttled to about
  1 Hz. **Presented FPS is therefore not claimed**; decoded/received FPS and
  decoder stats are valid. This is an environment limitation, not a product
  measurement.
- Android frame counters were not exposed by the approved UI without enabling
  the stats overlay; PSS/RSS/threads/CPU/thermal and player counts were
  collected.

## 2. Web fluidity diagnosis

| Scenario | Transport | Samples | Frames received | Frames decoded | Decoded FPS | Dropped (RTP) | Freezes | Decode ms/frame | Jitter buffer |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Frente 1 SUB | WebRTC/WHEP | 30 | 168 | 168 | 5.76 | 0 | 0 | 3.0 | 14.8 ms |
| Frente 1 MAIN | WebRTC/WHEP | 30 | 420 | 419 | 14.40 | 0 | 1 (0.27 s) | 6.4 | 100 ms |

- Reported nominal rates are 6 FPS (SUB) and 15 FPS (MAIN); measured decoded
  rates match within 4%.
- Jitter was 48 ms (SUB) and 39 ms (MAIN); packet loss was zero in both samples.
- MAIN produced one freeze of 0.27 s in 29 s. SUB produced none.
- `getVideoPlaybackQuality` reported 2 dropped presented frames for SUB and 19
  of 419 for MAIN, but presentation was throttled by the occluded browser tab,
  so this is not representative of a focused window.
- The earlier user perception of a "frame-by-frame" Web player is consistent
  with a 6 FPS SUB source. It is not yet proven to be a LiveDock rendering
  defect. The 6 FPS source is the dominant plausible cause; MAIN at 15 FPS
  looks materially smoother in the same client.
- No evidence that LiveDock imposes a lower FPS than the source. No buffer,
  WebRTC, HLS or visual change was made.

Limitations: no focused-window rVFC sample, no Frigate/NVR side-by-side, no
GPU/compositor trace, and no 60-120 s uninterrupted sample per matrix cell.
Those comparisons remain Alpha.3D.2 follow-up.

## 3. Android measurements

| State | PSS | RSS | Threads | App CPU | CPU/GPU temperature |
|---|---:|---:|---:|---:|---|
| Managed grid, 2 cameras selected, 1 active player | 65.7 MB | 180.3 MB | 49 | ~1% | 44-49 °C |
| Managed grid, 2 active players, start | 71.0 MB | 187.3 MB | 49 | ~28% | ~48.1 °C |
| Managed grid, 2 active players, 30 min | 71.3 MB | 188.5 MB | 57 | ~28% | ~48.3 °C |
| Idle DEV Server reference (for contrast, not Android) | — | 40.9 MB | 9 | 0.3% | — |

- The tablet played the DEV grid with two authorized cameras and no crash.
- PSS/RSS include Media3/ExoPlayer, surfaces and app runtime; no hardware
  serial, MAC or IMEI was collected.
- With the horizontal layout explicitly set to 2 cameras, the physical tablet
  reported **2 players ativos** (1280x720 main stream of one camera and
  704x480 sub stream of the other; this is not 2x720p6). A 30-minute sample
  ran with both players. Fixtures would require publishing
  synthetic streams and are reserved for the next performance round.
### 30-minute continuous sample

Executed on the physical Teclast with the managed DEV grid. The grid remained
with **one active player** (the accessibility-driven layout dialog did not
apply a 2-camera horizontal layout reliably); this is not a 2x720p result.

| Metric | Start | After 30 min |
|---|---:|---:|
| PSS | 69.6 MB | 70.4 MB |
| RSS | 184.6 MB | 186.6 MB |
| Threads | 49 | 49 |
| App CPU | ~15% | ~14% |
| CPU/GPU temperature | 47.1/47.6 °C | 47.7/46.6 °C |

- Two-player growth was about 0.3 MB PSS and 1.3 MB RSS over 30 minutes;
  threads increased from 49 to 57 (decoder/player threads), temperature stayed
  near 48 °C, and no restart, ANR or crash occurred.
- Ten background/foreground cycles afterwards returned PSS to 68.7 MB,
  RSS 184.2 MB and 58 threads with 6 SurfaceView entries (three per player
  including BLAST variants). No hidden playback was observed in the resumed
  activity; a universal leak-free claim is not made.
- The earlier 1-player 30-minute sample remains in the history; the 2-player
  sample is the current evidence.
- This is a preliminary 1-player stability sample, not proof of multi-day
  stability and not the required 2x720p6 matrix cell.
- Recommendations are therefore limited to the measured 1-2 camera 6 FPS case.

## 4. Server and MediaMTX

Sampled with one Web viewer and the normal idle workload:

| Process | CPU | RSS | Threads | Open FDs |
|---|---:|---:|---:|---:|
| livedock-server | 0.3% | 40.9 MB | 9 | 10 |
| mediamtx | 0.2% | 61.4 MB | 9 | 12 |

- With two WHEP readers on the same SUB path, MediaMTX reported `readers=2`,
  `ready=true` and a single path source. Multiple viewers of the same profile
  therefore share the MediaMTX path source; MAIN and SUB are distinct paths.
- One established TCP connection was observed during the single-viewer sample.
- No MAIN+SUB simultaneous, page-switch, audio, reconnection or download-impact
  matrix was executed.
- MediaMTX remained active and the DEV service stayed healthy throughout.
- No session/goroutine/FD growth conclusion is possible from this short sample.

## 5. APK download cost

The Alpha.3D.1 ARM64/tmpfs reference remains: 128 MiB HEAD 70 ms, GET 94 ms,
64 KiB Range 72 ms, two GETs 114 ms, four Ranges 107 ms. It was not repeated on
the DEV filesystem in this round. The full SHA-256 remains mandatory on GET,
HEAD and Range; no optimization was applied without real-storage evidence.

## 6. Token renewal

Executed with an isolated Server, disposable viewer/device and disposable
signed APK, access TTL 5 minutes, refresh TTL 1 hour, normally validated HTTPS
with a test CA embedded only in the fixture.

- Login Managed succeeded.
- After local access expiry, opening `/updates` triggered
  `POST /api/v1/devices/token` with HTTP 200 at the expected time.
- The session remained connected, catalog remained available and no login was
  requested.
- Rotation happened through the normal refresh token; only `api_expires_at`
  was not edited (the earlier incorrect method was avoided).
- Renewal before download and before installer revalidation uses the same
  `freshSession()` path but was not repeated physically in this round.

The disposable package was removed afterwards; the maintainer app was not
touched.

## 7. Media revocation on DEV

Executed against DEV with a disposable viewer and disposable device; camera,
NVR, Frigate and MediaMTX configuration were not changed.

- WHEP: a viewer session was created through the authenticated proxy. The
  MediaMTX WebRTC session list showed two sessions on the same SUB path (the
  maintainer's browser and the disposable viewer). After revoking only that
  viewer's camera, the disposable session disappeared in **≤279 ms**; the
  maintainer session remained. A precise watcher sampled the MediaMTX API every
  250 ms; the first sample after revocation already showed only the preserved
  session.
- HLS: a viewer master playlist and segment were served (`200`). After
  revocation, the next playlist request returned `403` in **22 ms**, and the
  MediaMTX HLS session count returned to zero.
- Camera isolation: with two cameras authorized, revoking only camera 1 made
  camera 1 return `403`, camera 2 remained `200`, `/api/v1/monitor/cameras`
  remained `200`, and the viewer session still listed only camera 2.
- Attempted reconnect to the revoked camera was refused; no MAIN/SUB or
  transport fallback bypassed the denial.
- Device revocation returned `204`; the disposable device was then removed
  with the disposable user. No real user, device or camera was revoked.
- RTSP Managed: a disposable device was registered and a minimal RTSP harness
  sent `Authorization: Basic` with the literal `dev#<id>` username, bypassing
  the ffmpeg URL fragment limitation. DESCRIBE, SETUP (TCP interleaved) and PLAY
  returned `200` and RTP data flowed. After device revocation the live socket
  closed at `1795970186189` ms, while the revocation HTTP request completed at
  `1795970186196` ms (close observed within the request window, effectively
  immediate). A new DESCRIBE with the revoked credentials returned `401`. The
  remaining MediaMTX RTSP session belonged to the maintainer device and stayed
  active.
- Camera-permission revocation for RTSP was not separately repeated; the same
  authorization callback and kick path was validated for WHEP/HLS and by the
  server session-audit tests. Device revocation is the destructive RTSP case.
- Control API outage: executed on DEV with a temporary loopback proxy between
  the Server and MediaMTX API. MediaMTX and media transport stayed up; the
  Server env was restored and restarted afterwards.

  Timeline (monotonic milliseconds from the same host):

  | Event | ms |
  |---|---:|
  | Proxy set to HTTP 503 | 1795973531816 |
  | Camera 1 permission revoked (HTTP 200, 40 ms) | 1795973534954 |
  | Proxy restored | 1795973554034 |
  | Camera 1 RTSP socket closed | 1795973554986 |

  Results:

  - Revocation persisted in the Server in 40 ms while the API was unavailable.
  - Camera 1 RTSP continued delivering new data for ~20.0 s after revocation
    (until recovery). Camera 2 remained playing throughout.
  - A new RTSP DESCRIBE for camera 1 returned `401` during the outage.
  - After restoring the API, camera 1 closed in **0.95 s**; the next
    reconciliation/kick succeeded.
  - Server logs showed `gateway reconciliation failed: HTTP 503` and
    `device path kick failed` for all four MediaMTX protocols during the fault.
  - No new connection bypassed authorization. Existing sessions are **not
    fail-closed**: their closure depends on Control API recovery.
  - If the API never recovers, the already-authorized session can remain until
    its MediaMTX/playback expiration; this is an unbounded residual exposure
    while the control plane is down. No goroutine or queue growth was measured.
  - Outages of 5 s, 30 s, 120 s and beyond the retry window were not run
    separately; only the ~22 s outage above was measured. This is still a
    residual item, not a fully characterized failure matrix.

  Risk: medium, requiring an administrator revocation during a Control API
  outage. Mitigations proposed, not implemented: persistent revocation plus
  reconciliation (already exists at 30 s), administrative health alert,
  bounded playback-session expiry, and an explicit emergency stop procedure.
  Restarting MediaMTX globally is not proposed as a default.

WebRTC, HLS and RTSP device revocation are homologated on DEV. A ~22 s Control
API outage was measured: new connections were refused, existing sessions kept
receiving media until recovery, and the revoked RTSP session closed 0.95 s
after recovery. Longer/persistent outage windows remain residual.

## 8. Capacity and profiles

Current limits remain: Android selects up to 12 and plays at most 6; Web
selects the full authorized catalog and plays at most 6; layouts 1/2/4/6/9/12.
Selection is not decoding capacity. The measured tablet handled the available
2-camera 6 FPS grid; 6 simultaneous players were not revalidated.

Proposal for evaluation, not implemented:

- Economy: 2 active players.
- Balanced: 4 active players.
- Performance: 6 active players (current default).
- Advanced: 9/12 only after dedicated homologation.

Profiles should be a local preference with a conservative default; a Server
policy can be evaluated later. Do not lower the current 6-player default
without evidence and do not enable 9/12 by default.

## 9. Findings and disposition

| Item | Severity | Evidence | Action |
|---|---|---|---|
| SUB at 6 FPS perceived as low fluidity | Medium / product | Measured 5.76 decoded FPS; MAIN 14.4 | Alpha.3D.2 follow-up: compare same source/profile with Frigate/NVR and measure focused-window presentation |
| MAIN freeze 0.27 s in 29 s | Low | One freeze, no loss | Monitor in longer samples; no code change yet |
| Browser presentation metrics invalid when occluded | Measurement limitation | rVFC ~1 Hz; 10-min players stopped in occluded tab | Repeat with focused visible window |
| Web 2-camera 10-min test not valid | Medium pre-Beta | Occluded browser stopped players | Repeat in focused window |
| Existing sessions survive Control API outage | Medium pre-production | Revoked RTSP kept receiving 20 s; closed 0.95 s after recovery | Accept with alert/emergency procedure or add bounded session expiry before production |
| Control API outage matrix incomplete | Low pre-production | Only ~22 s outage measured | Test 5/30/120 s and persistent failure in Beta |
| Multi-camera/tablet capacity only 1 active player measured | Medium | Accessibility layout switch did not apply 2-camera layout; only 2 real cameras | Repeat 2x720p6/4x/6x with synthetic fixtures |
| SHA-256 download cost unmeasured on DEV storage | Low | Prior tmpfs reference only | Measure on real storage in Alpha.3D.2 follow-up |

No speculative code optimization was implemented. No resource leak was
demonstrated; lifecycle harness and manual cycles from Alpha.3D.1 remain green.

## 9.1 Alpha.3E operational security backlog

Required before BETA.1 production approval, to be designed/implemented in
Alpha.3E with architectural approval:

- expose Control API health in the administrative panel;
- local alert for Control API unavailability;
- identify revocations still pending while the API is down;
- test outages longer than the initial retry window and after Server restart;
- reconcile pending revocations after prolonged failure/recovery;
- emergency media-distribution stop that does not depend on the Control API;
- evaluate a watchdog conditioned on pending revocations.

A 30-second tolerance is a proposal, not approved policy. Do not restart
MediaMTX globally as a default. The emergency mechanism must not depend on the
unavailable Control API. No watchdog is implemented in Alpha.3D.2.

## 10. Beta.1 roadmap

Before the first `main` publication:

1. Alpha.3D.2: diagnostic complete; broader fluidity comparison, Android
   matrices, real-storage download cost and the focused 10-minute Web run move
   to subsequent Beta preparation.
2. Alpha.3E: signed artifact install/update/rollback, backup/full restore, and
   the operational Control API security backlog below.
3. Commercial README and illustrations.
4. Full Git history privacy audit.
5. Alpha.3F: final first-Beta preparation.

First `main` publication: **BETA.1**, proposed `0.1.0-beta.1`, private GitHub,
signed artifacts, first internal production install. No Alpha release on
`main`. After BETA.1, continue as BETA.2/BETA.3; historical Alpha references and
branches remain unchanged. VersionCode is not changed in this activity.

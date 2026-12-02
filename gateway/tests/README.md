# Gateway tests

This directory contains a loopback-only MediaMTX test profile. It is not a
production configuration. The Phase 03 matrix was executed with synthetic
H.264 360p6 origins requiring Basic authentication; no real camera or
credential was used.

## Test profile

`mediamtx.test.yml`:

- binds RTSP, HLS, WebRTC and ICE to `127.0.0.1`;
- exposes `camera01` and `camera02` with `sourceOnDemand`;
- has two read-only users, `viewer-a` (camera01) and `viewer-b` (camera02);
- has no anonymous user, no publish permission, no API, metrics or pprof;
- takes passwords and source URLs from environment variables so no usable
  test credential is committed.

Path names use underscores in this profile (`camera01`, `camera02`) so that
MediaMTX environment overrides are unambiguous. The production example uses
hyphenated names such as `camera-01`.

## Prerequisites

- MediaMTX 1.21.4 binary, not versioned in this repository;
- two synthetic RTSP H.264 origins on `127.0.0.1:18554` and `127.0.0.1:18555`
  requiring independent Basic credentials;
- `ffmpeg` for RTSP reads and publish-denial checks;
- `curl` for HLS and WHEP checks;
- optionally Chromium/Playwright for browser HLS/WebRTC playback.

The fixture server used in the Phase 03 execution was host-only test tooling,
not part of the gateway. It served an H.264 Main 640x360 6 FPS synthetic stream
with one upstream connection per path.

## Run

Set test-only values in the shell; do not use production credentials:

```bash
export MTX_AUTHINTERNALUSERS_0_PASS='<viewer-a-test-password>'
export MTX_AUTHINTERNALUSERS_1_PASS='<viewer-b-test-password>'
export MTX_PATHS_CAMERA01_SOURCE='rtsp://<origin-a-user>:<origin-a-password>@127.0.0.1:18554/live'
export MTX_PATHS_CAMERA02_SOURCE='rtsp://<origin-b-user>:<origin-b-password>@127.0.0.1:18555/live'

./mediamtx --validate-conf=gateway/tests/mediamtx.test.yml
./mediamtx gateway/tests/mediamtx.test.yml
```

Then, in another shell:

```bash
export VIEWER_PASSWORD='<senha-do-usuario>'
# G02: authorized read
ffmpeg -rtsp_transport tcp -i "rtsp://viewer-a:${VIEWER_PASSWORD}@127.0.0.1:8554/camera01" -t 3 -f null -

# G03/G04: anonymous and invalid credentials must fail with 401
ffmpeg -rtsp_transport tcp -i 'rtsp://127.0.0.1:8554/camera01' -t 3 -f null -
ffmpeg -rtsp_transport tcp -i 'rtsp://viewer-a:wrong@127.0.0.1:8554/camera01' -t 3 -f null -

# G05: cross-path access must fail
ffmpeg -rtsp_transport tcp -i "rtsp://viewer-a:${VIEWER_PASSWORD}@127.0.0.1:8554/camera02" -t 3 -f null -

# G06: publish with a read-only user must fail
ffmpeg -re -i fixture.mp4 -t 2 -c copy -f rtsp -rtsp_transport tcp \
  "rtsp://viewer-a:${VIEWER_PASSWORD}@127.0.0.1:8554/camera01"

# G11: HLS authorization. The first response is a cookie-check redirect.
curl -L -c /tmp/hls.jar -b /tmp/hls.jar -u "viewer-a:${VIEWER_PASSWORD}" \
  http://127.0.0.1:8888/camera01/index.m3u8
curl -L -c /tmp/hls.jar -b /tmp/hls.jar -u "viewer-a:${VIEWER_PASSWORD}" \
  http://127.0.0.1:8888/camera01/main_stream.m3u8
curl -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8888/camera01/index.m3u8
```

For browser WebRTC:

```text
http://127.0.0.1:8889/camera01
```

Use the browser credential dialog or an HTTP client that sets
`Authorization: Basic ...`. HLS and WebRTC signaling use HTTP Basic in this
phase. HLS session cookies are HttpOnly/Secure; serve production traffic over
HTTPS. WebRTC media requires the UDP/ICE listener (`8189/udp` by default) and
does not travel through an HTTP reverse proxy.

## Expected matrix

The Phase 03 execution recorded G01–G16 as PASS. G10 recovered after the origin
was restarted, but an existing RTSP reader did not transparently resume; a new
reader succeeded. See
[PHASE-03-MEDIAMTX-GATEWAY.md](../../docs/audits/PHASE-03-MEDIAMTX-GATEWAY.md).

## Cleanup

Stop MediaMTX and the synthetic origin processes after testing. Do not leave the
loopback test profile running. Remove test logs, screenshots and any local
configuration with test credentials. The versioned test profile contains only
placeholders and environment-variable names.

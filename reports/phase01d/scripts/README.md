# Phase 01D benchmark scripts

Small, reproducible helpers used for the CamDeck APP performance work. They are
test tooling only; none of them is part of the application.

## Requirements

- `adb` with an authorized device;
- Python 3 (standard library only);
- FFmpeg built with `libx264` and `libx265` (Phase 01D used 9.0.1);
- optional: MediaMTX 1.21.4 for H.264 RTSP publishing, run on `127.0.0.1`.
  The macOS arm64 archive used in Phase 01D had SHA-256
  `20dfa23c1db149b935c2f23439ffbf0820a0ac1d6979a6eb9b21f74fc8376647`.

Every URL in this directory is loopback. Do not replace them with production
camera addresses in committed evidence.

## H.264 fixtures

`generate-fixtures.sh` creates 60 s H.264/H.265 MP4 fixtures from
`testsrc2`, with continuous motion, no audio, Main profile, 8-bit 4:2:0 and a
2 s GOP. Set `FFMPEG` and an output directory:

```bash
FFMPEG=/path/to/ffmpeg ./generate-fixtures.sh /tmp/camdeck-fixtures
```

Fixture parameters as generated for Phase 01D:

| Name | Codec | Resolution | FPS | Target bitrate | Measured average |
|---|---|---:|---:|---:|---:|
| `h264_360p6` | H.264 Main | 640x360 | 6 | 250 kbps | 237 kbps |
| `h264_480p6` | H.264 Main | 854x480 | 6 | 400 kbps | 390 kbps |
| `h264_720p6` | H.264 Main | 1280x720 | 6 | 800 kbps | 798 kbps |
| `h264_720p10` | H.264 Main | 1280x720 | 10 | 1,000 kbps | 1,002 kbps |
| `h264_720p15` | H.264 Main | 1280x720 | 15 | 1,200 kbps | 1,206 kbps |
| `h264_720p25` | H.264 Main | 1280x720 | 25 | 1,500 kbps | 1,509 kbps |
| `h264_1080p6` | H.264 Main | 1920x1080 | 6 | 1,200 kbps | 1,138 kbps |
| `h264_1080p15` | H.264 Main | 1920x1080 | 15 | 2,000 kbps | 2,002 kbps |
| `h264_1080p25` | H.264 Main | 1920x1080 | 25 | 3,000 kbps | 3,007 kbps |
| `hevc_480p6` | HEVC Main | 854x480 | 6 | 300 kbps | 300 kbps |
| `hevc_720p6` | HEVC Main | 1280x720 | 6 | 600 kbps | 600 kbps |

Measured average is file size × 8 / 60 s. It is the encoded fixture bitrate,
not a network capture of the tablet.

## Publish H.264 fixtures with MediaMTX

Use a loopback-only configuration such as `mediamtx.example.yml`, then publish
each path with FFmpeg in real time:

```bash
mediamtx mediamtx.example.yml
ffmpeg -re -stream_loop -1 -i /tmp/camdeck-fixtures/h264_720p6.mp4 \
  -c copy -f rtsp -rtsp_transport tcp rtsp://127.0.0.1:8554/cam1
```

Repeat with distinct paths (`cam2`, `cam3`, ...). Each path is an independent
RTSP connection and an independent decoder allocation in the app.

Forward only the test port over USB:

```bash
adb reverse tcp:8554 tcp:8554
```

## HEVC fixture server

MediaMTX relaying a looped HEVC MP4 produced lost-reference errors in an
independent host FFmpeg decoder during this phase, so it was not used to judge
the app. `rtsp-hevc-fixture.py` serves an Annex B HEVC file starting at the first
access unit, with VPS/SPS/PPS in the SDP and in band. Each NAL travels in one
interleaved RTP/TCP packet. The tool supports fixtures up to 720p, where a NAL
fits the 16-bit interleaved length.

```bash
python3 rtsp-hevc-fixture.py --port 19011 --file /tmp/camdeck-fixtures/hevc_720p6.h265 --fps 6
adb reverse tcp:19011 tcp:19011
# App URL: rtsp://127.0.0.1:19011/live
```

Validate the fixture with an independent client before attributing a failure to
the app:

```bash
ffmpeg -rtsp_transport tcp -i rtsp://127.0.0.1:19011/live -t 5 -f null -
```

## Run a benchmark

The reference layout is 1280x800 landscape at 180 dpi. The script opens the app,
opens the grid, types the supplied URLs, connects, waits for the warm-up and
samples. It force-stops the app first (not a data clear) to guarantee an empty
grid field and a fresh decoder state.

```bash
ADB_SERIAL=<serial> OUTPUT_DIR=/tmp/camdeck-runs \
  ./run-grid-benchmark.sh P05-4x720p6 60 120 \
  rtsp://127.0.0.1:8554/cam1 rtsp://127.0.0.1:8554/cam2 \
  rtsp://127.0.0.1:8554/cam3 rtsp://127.0.0.1:8554/cam4
```

`sample-resources.py` can be used independently:

```bash
python3 sample-resources.py --serial <serial> --duration 120 \
  --label P02-1x720p6 --out /tmp/p02.csv
```

CPU is read from `/proc/<pid>/stat` and normalized to **one core**: 100% means
one core fully busy. Divide by four for the fraction of the four-core SoC. The
same formula was used for the Phase 01B comparison. PSS and RSS come from
`dumpsys meminfo`; temperatures and thermal status from `dumpsys thermalservice`;
battery temperature from `dumpsys battery`. App logcat provides decoder names,
first-frame time, rendered/dropped counters and reconnection counts.

## Maximize/restore cycles

Start a grid, leave it playing, then run:

```bash
python3 restore-cycle-test.py --serial <serial> --cycles 3 \
  --max-x 320 --max-y 300 --out /tmp/restore4
```

Coordinates are the center of slot 1 in the 2x2 grid (`320,300`) or the 3x2
grid (`213,300`). The script maximizes slot 1, restores at t=10 s, and records
CPU, PSS and temperature around the decoder re-creation burst.

## Cleanup

Stop FFmpeg, MediaMTX and the HEVC server. Remove only the reverse forwards
created for the test:

```bash
adb reverse --remove tcp:8554
adb reverse --remove tcp:19011
```

The scripts do not alter the device firmware, system settings, app data or any
development environment service.

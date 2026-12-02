#!/usr/bin/env bash
set -euo pipefail
: "${FFMPEG:?set FFMPEG to an ffmpeg binary with libx264 and libx265}"
OUT="${1:-fixtures}"
mkdir -p "$OUT"
h264() {
  local name="$1" size="$2" fps="$3" bitrate="${4}k" level="$5"
  local gop=$((fps * 2))
  "$FFMPEG" -hide_banner -loglevel error -y \
    -f lavfi -i "testsrc2=size=${size}:rate=${fps}:duration=60" \
    -c:v libx264 -preset veryfast -profile:v main -level:v "$level" \
    -pix_fmt yuv420p -b:v "$bitrate" -maxrate "$bitrate" -bufsize "$((${bitrate%k} * 2))k" \
    -g "$gop" -keyint_min "$gop" -sc_threshold 0 \
    -x264-params "aud=1:keyint=${gop}:min-keyint=${gop}:scenecut=0" \
    -an -movflags +faststart "$OUT/$name.mp4"
}
hevc() {
  local name="$1" size="$2" fps="$3" bitrate="${4}k"
  local gop=$((fps * 2))
  "$FFMPEG" -hide_banner -loglevel error -y \
    -f lavfi -i "testsrc2=size=${size}:rate=${fps}:duration=60" \
    -c:v libx265 -preset ultrafast -profile:v main \
    -pix_fmt yuv420p -b:v "$bitrate" -maxrate "$bitrate" -bufsize "$((${bitrate%k} * 2))k" \
    -g "$gop" -keyint_min "$gop" -sc_threshold 0 \
    -x265-params "log-level=error:aud=1:keyint=${gop}:min-keyint=${gop}:scenecut=0" \
    -an -tag:v hvc1 -movflags +faststart "$OUT/$name.mp4"
}
h264 h264_360p6  640x360   6  250  3.0
h264 h264_480p6  854x480   6  400  3.1
h264 h264_720p6  1280x720  6  800  3.1
h264 h264_720p10 1280x720  10 1000 3.1
h264 h264_720p15 1280x720  15 1200 3.2
h264 h264_720p25 1280x720  25 1500 3.2
h264 h264_1080p6  1920x1080 6  1200 4.0
h264 h264_1080p15 1920x1080 15 2000 4.0
h264 h264_1080p25 1920x1080 25 3000 4.0
hevc hevc_480p6  854x480   6  300
hevc hevc_720p6  1280x720  6  600
for f in "$OUT"/*.mp4; do
  bytes=$(wc -c < "$f" | tr -d ' ')
  kbps=$((bytes * 8 / 60 / 1000))
  printf '%-28s %10s bytes  %6s kbps\n' "$(basename "$f")" "$bytes" "$kbps"
done

#!/usr/bin/env bash
# Build local AMD64/ARM64 Server and MediaMTX images without publishing.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
SOURCE_DATE_EPOCH="$(git show -s --format=%ct HEAD)"
export SOURCE_DATE_EPOCH

VERSION=""
OUT=""
SERVER_DIR=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --version) VERSION="$2"; shift 2 ;;
    --out) OUT="$2"; shift 2 ;;
    --server-dir) SERVER_DIR="$2"; shift 2 ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac
done
[[ -n "$VERSION" && -n "$OUT" ]] || { echo "usage: $0 --version VERSION --out DIR [--server-dir DIR]" >&2; exit 2; }
SERVER_DIR="${SERVER_DIR:-$OUT/server}"
[[ -d "$SERVER_DIR" ]] || { echo "ERROR: server artifacts not found: $SERVER_DIR" >&2; exit 1; }
command -v docker >/dev/null 2>&1 || { echo "ERROR: docker is required" >&2; exit 1; }
docker version >/dev/null 2>&1 || { echo "ERROR: docker daemon is unavailable" >&2; exit 1; }
docker compose version >/dev/null 2>&1 || { echo "ERROR: docker compose v2 is required" >&2; exit 1; }

COMMIT="$(git rev-parse HEAD)"
SHORT="$(git rev-parse --short=12 HEAD)"
mkdir -p "$OUT/docker"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/livedock-docker.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

hash_file() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | awk '{print $1}'; else shasum -a 256 "$1" | awk '{print $1}'; fi
}

build_image() {
  local arch="$1" target="$2" tag="$3" context="$4"
  if docker buildx version >/dev/null 2>&1; then
    docker buildx build --platform "linux/$arch" --target "$target" --load --provenance=false --sbom=false --build-arg SOURCE_DATE_EPOCH="$SOURCE_DATE_EPOCH" -t "$tag" "$context"
  else
    docker build --platform "linux/$arch" --target "$target" --build-arg SOURCE_DATE_EPOCH="$SOURCE_DATE_EPOCH" -t "$tag" "$context"
  fi
}

for arch in amd64 arm64; do
  bundle="$(find "$SERVER_DIR" -maxdepth 1 -type f -name "livedock-bundle-$arch-$VERSION.tar.gz" | head -1)"
  [[ -n "$bundle" ]] || { echo "ERROR: missing bundle for $arch" >&2; exit 1; }
  extract="$TMP/$arch"
  mkdir -p "$extract"
  tar -xzf "$bundle" -C "$extract"
  context="$extract/livedock-bundle-$arch-$VERSION"
  [[ -f "$context/Dockerfile" ]] || { echo "ERROR: bundle Dockerfile missing for $arch" >&2; exit 1; }

  scripts/ci/check-compose.sh "$context/compose.yml" "$context/Dockerfile"
  mkdir -p "$TMP/state-$arch"
  : > "$TMP/state-$arch/server.env"
  LIVEDOCK_STATE="$TMP/state-$arch" LIVEDOCK_ARCH="$arch" LIVEDOCK_BUNDLE="$VERSION-$SHORT" \
    docker compose -f "$context/compose.yml" config --quiet

  for target in server mediamtx; do
    tag="livedock-$target:$VERSION-$SHORT-$arch"
    build_image "$arch" "$target" "$tag" "$context"
    archive="$OUT/docker/livedock-$target-$VERSION-$SHORT-$arch.docker.tar"
    docker save -o "$archive" "$tag"
    image_id="$(docker image inspect --format '{{.Id}}' "$tag")"
    user="$(docker image inspect --format '{{.Config.User}}' "$tag")"
    case "$target" in
      server) [[ "$user" == "10001:10001" ]] || { echo "ERROR: server image user: $user" >&2; exit 1; } ;;
      mediamtx) [[ "$user" == "10002:10002" ]] || { echo "ERROR: gateway image user: $user" >&2; exit 1; } ;;
    esac
    printf '%s\t%s\t%s\t%s\t%s\t%s\n' \
      "$target" "$VERSION-$SHORT-$arch" "linux/$arch" "$image_id" "$(basename "$archive")" "$(hash_file "$archive")" \
      >> "$TMP/images.tsv"
  done
done

python3 - "$TMP/images.tsv" "$OUT/docker/docker-images.json" "$VERSION" "$COMMIT" <<'PY'
import json
import sys
from datetime import datetime, timezone
from pathlib import Path

lines, output, version, commit = sys.argv[1:]
images = []
for line in Path(lines).read_text(encoding="utf-8").splitlines():
    name, tag, platform, image_id, archive, sha = line.split("\t")
    images.append({
        "name": f"livedock-{name}",
        "tag": tag,
        "platform": platform,
        "image_id": image_id,
        "archive": f"docker/{archive}",
        "sha256": sha,
    })
Path(output).write_text(json.dumps({
    "schema": "livedock.container-images/v1",
    "version": version,
    "commit": commit,
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "images": images,
}, indent=2, sort_keys=True) + "\n", encoding="utf-8")
PY

echo "DOCKER_OUT=$OUT/docker"
echo "IMAGES=$(wc -l < "$TMP/images.tsv" | tr -d ' ')"

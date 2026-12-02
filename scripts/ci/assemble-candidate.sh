#!/usr/bin/env bash
# Assemble the Server, Android and Docker outputs into one unsigned candidate
# release set with a manifest and checksums. Never publishes anything.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

VERSION=""
CHANNEL="alpha-internal"
OUT=""
PROFILE="auto"
ANDROID_DIR=""
SERVER_DIR=""
DOCKER_DIR=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --version) VERSION="$2"; shift 2 ;;
    --channel) CHANNEL="$2"; shift 2 ;;
    --out) OUT="$2"; shift 2 ;;
    --profile) PROFILE="$2"; shift 2 ;;
    --android-dir) ANDROID_DIR="$2"; shift 2 ;;
    --server-dir) SERVER_DIR="$2"; shift 2 ;;
    --docker-dir) DOCKER_DIR="$2"; shift 2 ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac
done
[[ -n "$VERSION" && -n "$OUT" ]] || { echo "usage: $0 --version VERSION --out DIR [--profile auto|native|full]" >&2; exit 2; }
case "$PROFILE" in
  auto|native|full) ;;
  *) echo "ERROR: invalid distribution profile: $PROFILE" >&2; exit 2 ;;
esac
ANDROID_DIR="${ANDROID_DIR:-$OUT/android}"
SERVER_DIR="${SERVER_DIR:-$OUT/server}"
DOCKER_DIR="${DOCKER_DIR:-$OUT/docker}"
[[ -d "$ANDROID_DIR" && -d "$SERVER_DIR" ]] \
  || { echo "ERROR: Android and Server component directories are required" >&2; exit 1; }
if [[ "$PROFILE" == "auto" ]]; then
  if [[ -d "$DOCKER_DIR" ]]; then PROFILE=full; else PROFILE=native; fi
fi
if [[ "$PROFILE" == "full" ]]; then
  [[ -d "$DOCKER_DIR" ]] || { echo "ERROR: full profile requires the Docker component directory" >&2; exit 1; }
else
  if [[ -d "$DOCKER_DIR" && -n "$(find "$DOCKER_DIR" -mindepth 1 -print -quit)" ]]; then
    echo "ERROR: native profile must not contain Docker artifacts in $DOCKER_DIR" >&2
    exit 1
  fi
fi

EVENT="${GITHUB_EVENT_NAME:-local}"
if [[ "$EVENT" == "local" ]]; then
  COMMIT="$(git rev-parse HEAD)"
  REF="refs/heads/$(git symbolic-ref --quiet --short HEAD)" \
    || { echo "ERROR: local candidate assembly requires a named branch, not detached HEAD" >&2; exit 1; }
else
  COMMIT="${GITHUB_SHA:-}"
  REF="${GITHUB_REF:-}"
  [[ "$COMMIT" =~ ^[0-9a-f]{40}$ ]] || { echo "ERROR: CI candidate assembly requires GITHUB_SHA" >&2; exit 1; }
  [[ "$REF" == refs/heads/* ]] || { echo "ERROR: CI candidate assembly requires a branch ref" >&2; exit 1; }
  [[ "$COMMIT" == "$(git rev-parse HEAD)" ]] \
    || { echo "ERROR: GITHUB_SHA does not match the checked-out HEAD" >&2; exit 1; }
fi
REPOSITORY="${GITHUB_REPOSITORY:-your-org/livedock}"
DISTRIBUTION=0
case "$REF" in
  refs/heads/release/candidates/*)
    [[ "$REF" =~ ^refs/heads/release/candidates/[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.-]+)?/attempt-[0-9]{2,}$ ]] \
      || { echo "ERROR: invalid distribution candidate ref: $REF" >&2; exit 1; }
    DISTRIBUTION=1
    if [[ "$REF" =~ ^refs/heads/release/candidates/([^/]+)/attempt-[0-9]{2,}$ ]]; then
      CANDIDATE_VERSION="${BASH_REMATCH[1]}"
    else
      echo "ERROR: cannot parse candidate version from $REF" >&2
      exit 1
    fi
    [[ "$VERSION" == "$CANDIDATE_VERSION" ]] \
      || { echo "ERROR: candidate version $CANDIDATE_VERSION does not match artifact version $VERSION" >&2; exit 1; }
    ;;
  refs/heads/develop|refs/heads/agents/*|refs/heads/feature/*|refs/heads/fix/*) ;;
  *) echo "ERROR: candidate ref is not authorized: $REF" >&2; exit 1 ;;
esac
if [[ "$DISTRIBUTION" == "1" ]]; then
  [[ "$EVENT" == "workflow_dispatch" ]] \
    || { echo "ERROR: official distribution candidates require workflow_dispatch" >&2; exit 1; }
  git show-ref --verify --quiet "$REF" \
    || { echo "ERROR: distribution candidate ref does not exist: $REF" >&2; exit 1; }
  [[ "$(git rev-parse "$REF")" == "$COMMIT" ]] \
    || { echo "ERROR: distribution candidate ref does not resolve to HEAD" >&2; exit 1; }
  PUBLIC_REPOSITORY="${LIVEDOCK_PUBLIC_REPOSITORY:-vitorgfaustino/livedock}"
  PUBLIC_REF="${LIVEDOCK_PUBLIC_REF:-refs/heads/main}"
  BUILD_REF="$REF"
else
  if [[ "$CHANNEL" == "beta" || "$CHANNEL" == "stable" ]]; then
    echo "ERROR: beta/stable candidates must use an immutable release/candidates ref" >&2
    exit 1
  fi
  PUBLIC_REPOSITORY="$REPOSITORY"
  PUBLIC_REF="$REF"
  BUILD_REF="$REF"
fi
SOURCE_DATE_EPOCH="$(git show -s --format=%ct "$COMMIT")"
export SOURCE_DATE_EPOCH
if [[ -n "$(git status --porcelain)" && "${LIVEDOCK_ALLOW_DIRTY:-0}" != "1" ]]; then
  echo "ERROR: candidate assembly requires a clean worktree" >&2
  exit 1
fi

METADATA="$(find "$ANDROID_DIR" -maxdepth 1 -type f -name "*release-unsigned.metadata.json" | head -1)"
[[ -n "$METADATA" ]] || { echo "ERROR: unsigned Android metadata not found" >&2; exit 1; }
python3 - "$METADATA" "$COMMIT" "$VERSION" <<'PY'
import json
import sys
from pathlib import Path

path, commit, version = sys.argv[1:]
data = json.loads(Path(path).read_text(encoding="utf-8"))
if data.get("source", {}).get("commit") != commit:
    raise SystemExit("Android metadata commit mismatch")
if data.get("source", {}).get("worktree_dirty"):
    raise SystemExit("Android metadata reports a dirty worktree")
if data.get("identity", {}).get("version_name") != version:
    raise SystemExit("Android metadata version mismatch")
if data.get("signing", {}).get("status") != "unsigned":
    raise SystemExit("Android candidate must be unsigned")
PY

mkdir -p "$OUT/build-policy" "$OUT/trust/server-release-keys"
for file in ci/tool-versions.env ci/critical-dependencies.json; do
  install -m 0644 "$file" "$OUT/build-policy/"
done
for file in docs/release/android-release-cert.sha256 deploy/trust/revoked-keys.txt \
  deploy/trust/server-release-key.sha256.example deploy/trust/README.md; do
  install -m 0644 "$file" "$OUT/trust/"
done
install -m 0644 deploy/trust/server-release-keys/README.md "$OUT/trust/server-release-keys/"

rm -f "$OUT/release-manifest.json" "$OUT/release-manifest.json.ed25519.sig" "$OUT/SHA256SUMS"
MANIFEST_ARGS=(
  --root "$OUT"
  --version "$VERSION"
  --channel "$CHANNEL"
  --state release-candidate
  --commit "$COMMIT"
  --ref "$PUBLIC_REF"
  --build-ref "$BUILD_REF"
  --repository "$PUBLIC_REPOSITORY"
  --android-metadata "${METADATA#"$OUT/"}"
  --dependencies build-policy/critical-dependencies.json
  --profile "$PROFILE"
)
if [[ "$DISTRIBUTION" == "1" ]]; then
  MANIFEST_ARGS+=(--require-build-ref)
fi
python3 scripts/release/create-manifest.py "${MANIFEST_ARGS[@]}"

SUBSET=all
[[ "$PROFILE" == "native" ]] && SUBSET=native
scripts/release/verify-server-release.sh \
  --manifest "$OUT/release-manifest.json" \
  --root "$OUT" \
  --allow-unsigned \
  --require-state release-candidate \
  --subset "$SUBSET"

echo "EVENT=$EVENT"
echo "CANDIDATE=$OUT"
echo "PROFILE=$PROFILE"
echo "MANIFEST=$OUT/release-manifest.json"
echo "MANIFEST_SHA256=$(python3 -c 'import hashlib,sys;print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$OUT/release-manifest.json")"

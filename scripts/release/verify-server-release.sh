#!/usr/bin/env bash
# Verify a LiveDock Server release manifest, its signature and every artifact.
#
# Usage: scripts/release/verify-server-release.sh --manifest <path> --root <dir> \
#          --trusted-keys-dir <dir> [additional livedock-verify-release flags]
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/livedock-verify.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT
(
  cd "$ROOT/server"
  GOTOOLCHAIN=local go build -trimpath -o "$TMP/livedock-verify-release" ./cmd/livedock-verify-release
)
"$TMP/livedock-verify-release" "$@"

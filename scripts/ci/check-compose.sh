#!/usr/bin/env bash
# Validate the LiveDock Compose profile and container hardening.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
COMPOSE="${1:-deploy/compose.yml}"
DOCKERFILE="${2:-deploy/Dockerfile}"

grep -q 'read_only: true' "$COMPOSE" || { echo "ERROR: Compose services are not read-only" >&2; exit 1; }
grep -q 'cap_drop: \[ALL\]' "$COMPOSE" || { echo "ERROR: Compose does not drop capabilities" >&2; exit 1; }
grep -q 'no-new-privileges:true' "$COMPOSE" || { echo "ERROR: no-new-privileges is missing" >&2; exit 1; }
grep -q 'healthcheck:' "$COMPOSE" || { echo "ERROR: Compose healthchecks are missing" >&2; exit 1; }
grep -q 'pids_limit:' "$COMPOSE" || { echo "ERROR: pids_limit is missing" >&2; exit 1; }
grep -q 'mem_limit:' "$COMPOSE" || { echo "ERROR: mem_limit is missing" >&2; exit 1; }
grep -q 'network_mode: host' "$COMPOSE" || { echo "ERROR: Compose must use Linux host networking" >&2; exit 1; }
if grep -qE '^[[:space:]]+ports:' "$COMPOSE"; then
  echo "ERROR: Compose must not publish ports" >&2
  exit 1
fi
grep -q 'FROM scratch AS server' "$DOCKERFILE" || { echo "ERROR: server image is not FROM scratch" >&2; exit 1; }
grep -q 'USER 10001:10001' "$DOCKERFILE" || { echo "ERROR: server image has no non-root user" >&2; exit 1; }
grep -q 'USER 10002:10002' "$DOCKERFILE" || { echo "ERROR: gateway image has no non-root user" >&2; exit 1; }
if grep -qE 'apt-get|apk add|curl|wget|/bin/sh|RUN ' "$DOCKERFILE"; then
  echo "ERROR: runtime images must not contain a shell or package manager" >&2
  exit 1
fi

if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
  TMP="$(mktemp -d "${TMPDIR:-/tmp}/livedock-compose.XXXXXX")"
  trap 'rm -rf "$TMP"' EXIT
  : > "$TMP/server.env"
  LIVEDOCK_STATE="$TMP" LIVEDOCK_ARCH=amd64 LIVEDOCK_BUNDLE=test \
    docker compose -f "$COMPOSE" config --quiet
  echo "docker compose config: valid"
else
  echo "WARNING: docker compose is unavailable; static hardening checks only" >&2
fi

echo "Compose and container hardening checks passed"

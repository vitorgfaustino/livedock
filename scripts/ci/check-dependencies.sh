#!/usr/bin/env bash
# Dependency and vulnerability audit for the Go server and Android inventory.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
# shellcheck source=/dev/null
source ci/tool-versions.env
# Use the project-pinned Go toolchain when GOTOOLCHAIN is supplied by the
# caller; otherwise keep the previous local-only behavior. CI installs the pin
# explicitly, while a developer may run:
#   GOTOOLCHAIN=go1.26.11 scripts/ci/check-dependencies.sh
export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"

echo "== go module verification =="
(
  cd server
  go mod verify
  go list -m all >/dev/null
  if go mod edit -json | jq -e '(.Replace // []) | length == 0' >/dev/null; then
    echo "no go.mod replace directives"
  else
    echo "ERROR: go.mod contains replace directives" >&2
    exit 1
  fi
)

echo "== govulncheck $GOVULNCHECK_VERSION =="
(
  cd server
  go run golang.org/x/vuln/cmd/govulncheck@"$GOVULNCHECK_VERSION" ./...
)

echo "== Android dependency inventory =="
python3 scripts/ci/check_android_dependencies.py

echo "Dependency audit passed"

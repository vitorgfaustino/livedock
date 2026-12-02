#!/usr/bin/env bash
# Scan the current tree or the full history for leaked credentials without
# installing a global tool. Usage: check-secrets.sh [dir|history]
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
# shellcheck source=/dev/null
source ci/tool-versions.env
export GOTOOLCHAIN=local

MODE="${1:-dir}"
case "$MODE" in
  dir|history) ;;
  *) echo "usage: $0 [dir|history]" >&2; exit 2 ;;
esac

if [[ -n "${GITLEAKS_BIN:-}" && -x "$GITLEAKS_BIN" ]]; then
  runner=("$GITLEAKS_BIN")
else
  runner=(go run "github.com/zricethezav/gitleaks/v8@v$GITLEAKS_VERSION")
fi

if [[ "$MODE" == "history" ]]; then
  "${runner[@]}" git . --log-opts='--all --full-history --diff-merges=separate' --redact=100 --no-banner --exit-code 1
else
  "${runner[@]}" dir . --redact=100 --no-banner --exit-code 1
fi

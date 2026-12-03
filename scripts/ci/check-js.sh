#!/usr/bin/env bash
# Validate first-party JavaScript and the pinned vendor bundles.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

if ! command -v node >/dev/null 2>&1; then
  echo "ERROR: node is required for the JavaScript check" >&2
  exit 1
fi

echo "== node --check =="
while IFS= read -r -d '' file; do
  node --check "$file"
done < <(git ls-files -z '*.js')

echo "== monitor pagination tests =="
node scripts/ci/check-monitor-pagination.js

echo "== monitor selector tests =="
node scripts/ci/check-monitor-selector.js

echo "== monitor lifecycle tests =="
node scripts/ci/check-monitor-lifecycle.js

echo "== monitor order tests =="
node scripts/ci/check-monitor-order.js
node scripts/ci/check-monitor-fit.js

echo "== first-party external URL check =="
for file in server/internal/web/static/*.js; do
  case "$file" in
    *.min.js) continue ;;
  esac
  if grep -nE 'https?://' "$file"; then
    echo "ERROR: first-party JavaScript contains an external URL" >&2
    exit 1
  fi
done

echo "== HTML external asset check =="
# The footer intentionally links to the planned public repository. Only that
# exact navigation URL is allowed; loaded assets and other external URLs remain
# forbidden.
external="$(grep -RInE '(src|href)="https?://' server/internal/web --include='*.html' || true)"
unexpected="$(printf '%s\n' "$external" | grep -vF 'href="https://github.com/vitorgfaustino/livedock"' || true)"
if [[ -n "$unexpected" ]]; then
  printf '%s\n' "$unexpected" >&2
  echo "ERROR: Web templates load an external asset or use an unexpected URL" >&2
  exit 1
fi

echo "== vendor bundle hashes =="
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum -c ci/vendor-assets.sha256
else
  shasum -a 256 -c ci/vendor-assets.sha256
fi

echo "JavaScript and vendor checks passed"

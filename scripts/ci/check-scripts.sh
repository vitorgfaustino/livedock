#!/usr/bin/env bash
# Validate shell, Python and workflow files without installing global tools.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/livedock-scripts.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

echo "== bash -n =="
while IFS= read -r -d '' file; do
  bash -n "$file" || { echo "ERROR: syntax error in $file" >&2; exit 1; }
done < <(git ls-files -z '*.sh' '*.bash')

echo "== python compile =="
export PYTHONPYCACHEPREFIX="$TMP/pycache"
while IFS= read -r -d '' file; do
  python3 -m py_compile "$file" || { echo "ERROR: python error in $file" >&2; exit 1; }
done < <(git ls-files -z '*.py')

echo "== executable bits =="
for file in \
  scripts/ci/*.sh \
  scripts/release/*.sh \
  scripts/build/build-apk.sh \
  scripts/install/install-apk.sh \
  deploy/native.sh \
  deploy/install-release.sh \
  deploy/update-release.sh \
  deploy/rollback-release.sh \
  deploy/uninstall-release.sh; do
  [[ -f "$file" ]] || continue
  [[ -x "$file" ]] || { echo "ERROR: $file is not executable" >&2; exit 1; }
done

if command -v shellcheck >/dev/null 2>&1; then
  echo "== shellcheck =="
  while IFS= read -r -d '' file; do
    shellcheck -S warning "$file" || { echo "ERROR: shellcheck failed for $file" >&2; exit 1; }
  done < <(git ls-files -z '*.sh')
else
  echo "== shellcheck skipped (not installed) =="
fi

if command -v actionlint >/dev/null 2>&1; then
  echo "== actionlint =="
  actionlint
else
  echo "== actionlint skipped (not installed) =="
fi

echo "Script validation passed"

#!/usr/bin/env bash
# Enforce workflow pinning, trigger and publication boundaries.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
# shellcheck source=/dev/null
source ci/action-versions.env

fail() { echo "ERROR: $*" >&2; exit 1; }

workflows=()
while IFS= read -r file; do
  workflows+=("$file")
done < <(git ls-files '.gitea/workflows/*.yml' '.gitea/workflows/*.yaml' '.github/workflows/*.yml' '.github/workflows/*.yaml')
[[ ${#workflows[@]} -gt 0 ]] || fail "no workflow files found"

for workflow in "${workflows[@]}"; do
  echo "== $workflow =="
  grep -qE '^[[:space:]]*permissions:' "$workflow" \
    || fail "$workflow has no explicit permissions block"
  if grep -q 'pull_request_target' "$workflow"; then
    fail "$workflow uses pull_request_target"
  fi
  if grep -qE '^[[:space:]]*uses:[[:space:]]*[^ ]+@(v|main|master|develop|release)' "$workflow"; then
    fail "$workflow uses an action tag or branch instead of a commit SHA"
  fi
  while IFS= read -r line; do
    uses="${line#*uses:}"
    uses="${uses%%#*}"
    uses="$(printf '%s' "$uses" | xargs)"
    case "$uses" in
      ./*) continue ;;
      *@*) ;;
      *) fail "$workflow has an unpinned uses entry: $uses" ;;
    esac
    sha="${uses##*@}"
    [[ "$sha" =~ ^[0-9a-f]{40}$ ]] \
      || fail "$workflow has a non-SHA action pin: $uses"
    grep -q "$sha" ci/action-versions.env \
      || fail "$workflow uses an action SHA unknown to ci/action-versions.env: $uses"
  done < <(grep -E '^[[:space:]]*uses:' "$workflow" || true)

  if grep -q 'actions/checkout@' "$workflow"; then
    grep -A4 'actions/checkout@' "$workflow" | grep -q 'persist-credentials: false' \
      || fail "$workflow checkout does not set persist-credentials: false"
  fi
  if grep -qE 'curl[^|]*\|[[:space:]]*(bash|sh)' "$workflow"; then
    fail "$workflow pipes a download into a shell"
  fi
  if grep -qE 'git[[:space:]]+push|--no-verify|--mirror|--all|--tags' "$workflow"; then
    fail "$workflow contains a forbidden Git publication command"
  fi

  case "$workflow" in
    .gitea/workflows/*)
      if grep -qE '\$\{\{[^}]*secrets\.' "$workflow"; then
        fail "$workflow references secrets in a development workflow"
      fi
      if grep -qE 'docker[[:space:]]+push|gh[[:space:]]+release|ghcr\.io/.*push' "$workflow"; then
        fail "$workflow contains a publication command"
      fi
      if grep -qE 'contents:[[:space:]]*write|packages:[[:space:]]*write' "$workflow"; then
        fail "$workflow requests publication permissions"
      fi
      ;;
    .github/workflows/*)
      grep -q 'workflow_dispatch:' "$workflow" \
        || fail "$workflow is not manual-only"
      if grep -qE '^[[:space:]]*(push|release|pull_request|pull_request_target):' "$workflow"; then
        fail "$workflow has a non-manual trigger"
      fi
      grep -qE '^[[:space:]]*environment:' "$workflow" \
        || fail "$workflow has no protected environment"
      ;;
  esac
done

if grep -rInE "branches:.*\\bbeta\\b|-\\s*['\"]?beta['\"]?\\s*$" .gitea .github 2>/dev/null; then
  fail "workflows must not trigger on beta"
fi
if grep -rInE "branches:.*\\bmain\\b|-\\s*['\"]?main['\"]?\\s*$" .gitea .github 2>/dev/null \
   | grep -v '^\.gitea/workflows/ci.yml:' >/dev/null; then
  fail "only the Gitea CI workflow may trigger on the distribution main"
fi
if grep -rIn 'origin/develop' .github/workflows 2>/dev/null; then
  fail "GitHub publication workflows must not depend on private develop"
fi

echo "Workflow policy checks passed (${#workflows[@]} files)"

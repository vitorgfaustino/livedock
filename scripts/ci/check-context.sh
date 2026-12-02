#!/usr/bin/env bash
# Reject workflows or candidate builds running outside the authorized refs.
set -euo pipefail

MODE="${1:-ci}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

case "$MODE" in
  ci|candidate) ;;
  *) echo "usage: $0 ci|candidate" >&2; exit 2 ;;
esac

event="${GITHUB_EVENT_NAME:-local}"
ref="${GITHUB_REF:-}"
base="${GITHUB_BASE_REF:-}"
repository="${GITHUB_REPOSITORY:-your-org/livedock}"
head_repository="${GITHUB_HEAD_REPOSITORY:-$repository}"
candidate_ref='^refs/heads/release/candidates/[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.-]+)?/attempt-[0-9]{2,}$'

if [[ "$event" == "local" ]]; then
  ref="refs/heads/$(git rev-parse --abbrev-ref HEAD)"
fi

case "$MODE" in
  ci)
    case "$ref" in
      refs/heads/develop|refs/heads/agents/*|refs/heads/feature/*|refs/heads/fix/*|refs/heads/main|refs/heads/release/beta)
        branch="${ref#refs/heads/}"
        ;;
      refs/heads/release/candidates/*)
        [[ "$ref" =~ $candidate_ref ]] \
          || { echo "ERROR: invalid distribution candidate ref: $ref" >&2; exit 1; }
        branch="${ref#refs/heads/}"
        ;;
      refs/pull/*|refs/merge-requests/*)
        branch="pull-request"
        ;;
      refs/tags/*)
        echo "ERROR: CI jobs must not run on a tag" >&2
        exit 1
        ;;
      *)
        echo "ERROR: unauthorized ref: ${ref:-<unset>}" >&2
        exit 1
        ;;
    esac
    ;;
  candidate)
    case "$ref" in
      refs/heads/release/candidates/*)
        [[ "$ref" =~ $candidate_ref ]] \
          || { echo "ERROR: invalid distribution candidate ref: $ref" >&2; exit 1; }
        branch="${ref#refs/heads/}"
        ;;
      refs/heads/develop|refs/heads/agents/*|refs/heads/feature/*|refs/heads/fix/*)
        branch="${ref#refs/heads/}"
        ;;
      refs/pull/*|refs/merge-requests/*)
        echo "ERROR: candidate builds must not run on a pull-request ref" >&2
        exit 1
        ;;
      refs/tags/*)
        echo "ERROR: candidate builds must not run on a tag" >&2
        exit 1
        ;;
      *)
        echo "ERROR: unauthorized candidate ref: ${ref:-<unset>}" >&2
        exit 1
        ;;
    esac
    ;;
esac

if [[ "$event" != "local" && "$ref" == refs/heads/* ]] && git show-ref --verify --quiet "$ref"; then
  [[ "$(git rev-parse "$ref")" == "$(git rev-parse HEAD)" ]] \
    || { echo "ERROR: event ref does not resolve to the checked-out HEAD" >&2; exit 1; }
fi

if [[ "$branch" == "main" || "$branch" == "beta" ]]; then
  if [[ "$MODE" == "candidate" ]]; then
    echo "ERROR: main and beta are distribution branches and are not candidate inputs" >&2
    exit 1
  fi
fi

if [[ "$MODE" == "candidate" ]]; then
  if [[ "$event" != "workflow_dispatch" && "$event" != "local" ]]; then
    echo "ERROR: candidate builds require workflow_dispatch" >&2
    exit 1
  fi
  if [[ "$repository" != "$head_repository" ]]; then
    echo "ERROR: candidate builds require the official repository, not a fork" >&2
    exit 1
  fi
  if [[ -n "${GITHUB_SHA:-}" ]]; then
    actual="$(git rev-parse HEAD)"
    [[ "$actual" == "$GITHUB_SHA" ]] \
      || { echo "ERROR: checkout HEAD does not match the dispatched commit" >&2; exit 1; }
  fi
  if [[ -n "$(git status --porcelain)" ]]; then
    echo "ERROR: candidate build requires a clean working tree" >&2
    git status --short >&2
    exit 1
  fi
fi

if [[ "$event" == "pull_request" && "$base" != "develop" ]]; then
  echo "ERROR: pull requests must target develop (found ${base:-<unset>})" >&2
  exit 1
fi

commit="$(git rev-parse HEAD)"
echo "CONTEXT=$MODE"
echo "EVENT=$event"
echo "REF=$ref"
echo "BRANCH=$branch"
echo "COMMIT=$commit"
if [[ -n "${GITHUB_RUN_ID:-}" ]]; then
  echo "RUN_ID=$GITHUB_RUN_ID"
fi

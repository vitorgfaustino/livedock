#!/usr/bin/env bash
# Version ordering for the native installer. Rollback is the explicit way to
# move backwards; a normal upgrade must be strictly newer.
# shellcheck shell=bash

version_order_ok() {
  local current candidate highest
  current="$(version_key "$1")" || return 1
  candidate="$(version_key "$2")" || return 1
  [[ "$candidate" != "$current" ]] || return 1
  highest="$(printf '%s\n%s\n' "$current" "$candidate" | LC_ALL=C sort -V | tail -1)"
  [[ "$highest" == "$candidate" ]]
}

version_key() {
  local value="$1" base rank sequence
  [[ "$value" =~ ^((0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*))(-(alpha|beta|rc)((\.(0|[1-9][0-9]*))+)(-[a-zA-Z0-9-]+)?)?$ ]] || return 1
  base="${BASH_REMATCH[1]}"
  sequence="${BASH_REMATCH[7]}"
  case "${BASH_REMATCH[6]}" in
    alpha) rank=0 ;;
    beta) rank=1 ;;
    rc) rank=2 ;;
    "") rank=3 ;;
    *) return 1 ;;
  esac
  printf '%s.%s%s\n' "$base" "$rank" "$sequence"
}

#!/usr/bin/env bash
# Maintainer-operated Ed25519 signature for a LiveDock Server release manifest.
#
# Usage:
#   scripts/release/sign-server-release.sh \
#     <manifest> <private-key> <key-id> [output] [--key-pin <pin-file>]
#
# The private key must remain outside this repository, be readable only by the
# maintainer (chmod 600), and never be supplied to CI or a shared runner. The
# key may be an unencrypted PKCS#8 PEM or an encrypted PKCS#8 PEM
# ("ENCRYPTED PRIVATE KEY"). Encrypted keys prompt for the password on the
# terminal; the password is never accepted through arguments, environment
# variables or files, and the decrypted key is kept only in memory.
#
# The expected raw Ed25519 public key SHA-256 is mandatory. It defaults to the
# official pin in deploy/trust/server-release-key.sha256 when present.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

die() { echo "ERROR: $*" >&2; exit 1; }
usage() {
  echo "Usage: $0 <manifest> <private-key> <key-id> [output] [--key-pin <pin-file>]" >&2
  exit 2
}

POSITIONAL=()
KEY_PIN=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --key-pin)
      [[ $# -ge 2 ]] || usage
      KEY_PIN="$2"
      shift 2
      ;;
    --key-pin=*)
      KEY_PIN="${1#*=}"
      shift
      ;;
    -*)
      die "unknown option: $1"
      ;;
    *)
      POSITIONAL+=("$1")
      shift
      ;;
  esac
done
[[ ${#POSITIONAL[@]} -ge 3 && ${#POSITIONAL[@]} -le 4 ]] || usage

MANIFEST="${POSITIONAL[0]}"
KEY="${POSITIONAL[1]}"
KEY_ID="${POSITIONAL[2]}"
OUTPUT="${POSITIONAL[3]:-}"
[[ -f "$MANIFEST" ]] || die "manifest not found: $MANIFEST"
[[ -f "$KEY" ]] || die "private key not found: $KEY"
[[ "$KEY_ID" =~ ^[A-Za-z0-9._-]{1,64}$ ]] || die "invalid key id"
[[ ! -e "$OUTPUT" || -z "$OUTPUT" ]] || die "signature output already exists: $OUTPUT"

if [[ -z "$KEY_PIN" ]]; then
  KEY_PIN="$ROOT/deploy/trust/server-release-key.sha256"
fi
[[ -f "$KEY_PIN" ]] || die "key pin not found: $KEY_PIN (pass --key-pin or register deploy/trust/server-release-key.sha256)"
KEY_PIN_ABS="$(cd "$(dirname "$KEY_PIN")" && pwd -P)/$(basename "$KEY_PIN")"

ROOT_ABS="$(cd "$ROOT" && pwd -P)"
KEY_ABS="$(cd "$(dirname "$KEY")" && pwd -P)/$(basename "$KEY")"
case "$KEY_ABS" in
  "$ROOT_ABS"/*) die "the release signing key must stay outside the Git repository" ;;
esac
if stat -c '%a' "$KEY" >/dev/null 2>&1; then
  PERMS="$(stat -c '%a' "$KEY")"
else
  PERMS="$(stat -f '%Lp' "$KEY")"
fi
[[ "$PERMS" == "600" ]] || die "private key permissions must be 600 (found $PERMS)"

echo "Maintainer-only operation. The private key is not copied or uploaded."
echo "Manifest: $MANIFEST"
echo "Key ID: $KEY_ID"
echo "Key pin: $KEY_PIN_ABS"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/livedock-sign.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT
(
  cd "$ROOT/server"
  GOTOOLCHAIN=local go build -trimpath -o "$TMP/livedock-sign-release" ./cmd/livedock-sign-release
)
ARGS=(-manifest "$MANIFEST" -key "$KEY_ABS" -key-id "$KEY_ID" -key-pin-file "$KEY_PIN_ABS")
if [[ -n "$OUTPUT" ]]; then
  ARGS+=(-out "$OUTPUT")
fi
"$TMP/livedock-sign-release" "${ARGS[@]}"

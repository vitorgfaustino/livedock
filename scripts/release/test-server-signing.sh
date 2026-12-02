#!/usr/bin/env bash
# Exercise Ed25519 manifest signing with disposable keys only.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/livedock-signing-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

cd "$ROOT"

fingerprint_pub() {
  if command -v sha256sum >/dev/null 2>&1; then
    openssl pkey -pubin -in "$1" -outform DER | tail -c 32 | sha256sum | awk '{print $1}'
  else
    openssl pkey -pubin -in "$1" -outform DER | tail -c 32 | shasum -a 256 | awk '{print $1}'
  fi
}

COMMIT="$(git rev-parse HEAD)"
VERSION="0.1.0-alpha.2"
KEY_ID="disposable-test-key"
mkdir -p "$TMP/set/android" "$TMP/set/server" "$TMP/set/build-policy" "$TMP/trust"

printf 'server fixture\n' > "$TMP/set/server/fixture.bin"
printf 'unsigned apk fixture\n' > "$TMP/set/android/livedock-app-$VERSION-release-unsigned.apk"
APK="$TMP/set/android/livedock-app-$VERSION-release-unsigned.apk"
if command -v sha256sum >/dev/null 2>&1; then
  APK_SHA="$(sha256sum "$APK" | awk '{print $1}')"
else
  APK_SHA="$(shasum -a 256 "$APK" | awk '{print $1}')"
fi
APK_SIZE="$(wc -c < "$APK" | tr -d ' ')"
cat > "$TMP/set/android/livedock-app-$VERSION-release-unsigned.metadata.json" <<EOF
{
  "schema": "livedock.android.release-metadata/v1",
  "artifact": {"file": "livedock-app-$VERSION-release-unsigned.apk", "size_bytes": $APK_SIZE, "sha256": "$APK_SHA"},
  "identity": {"application_id": "app.livedock.android", "version_name": "$VERSION", "version_code": 2, "min_sdk": 31, "target_sdk": 34, "compile_sdk": 35},
  "signing": {"status": "unsigned"},
  "source": {"commit": "$COMMIT", "branch": "agents/phase-07f-ci-cd", "worktree_dirty": false}
}
EOF
printf '{"test": "inventory"}\n' > "$TMP/set/build-policy/critical-dependencies.json"

python3 scripts/release/create-manifest.py \
  --root "$TMP/set" \
  --version "$VERSION" \
  --channel alpha-internal \
  --state release-candidate \
  --commit "$COMMIT" \
  --ref refs/heads/agents/phase-07f-ci-cd \
  --android-metadata "android/livedock-app-$VERSION-release-unsigned.metadata.json" >/dev/null

openssl genpkey -algorithm ED25519 -out "$TMP/private.pem" 2>/dev/null
openssl pkey -in "$TMP/private.pem" -pubout -out "$TMP/trust/$KEY_ID.pub" 2>/dev/null
chmod 600 "$TMP/private.pem"
chmod 644 "$TMP/trust/$KEY_ID.pub"
KEY_PIN="$(fingerprint_pub "$TMP/trust/$KEY_ID.pub")"
printf '%s\n' "$KEY_PIN" > "$TMP/trust/$KEY_ID.sha256"
printf '%s\n' "# revoked keys" > "$TMP/revoked.txt"

expect_fail() {
  local label="$1"; shift
  if "$@" >/dev/null 2>&1; then
    echo "ERROR: expected failure: $label" >&2
    exit 1
  fi
  echo "negative: $label"
}

verify() {
  scripts/release/verify-server-release.sh \
    --manifest "$TMP/set/release-manifest.json" \
    --root "$TMP/set" \
    --trusted-keys-dir "$TMP/trust" \
    --revoked-keys "$TMP/revoked.txt" \
    "$@"
}

echo "== candidate without signature =="
expect_fail "unsigned candidate requires --allow-unsigned" verify --require-state release-candidate
verify --require-state release-candidate --allow-unsigned
echo "negative: signed state requires a signature"
expect_fail "signed state requires a signature" verify --require-state signed-artifact

echo "== sign =="
scripts/release/sign-server-release.sh \
  "$TMP/set/release-manifest.json" "$TMP/private.pem" "$KEY_ID" \
  "$TMP/set/release-manifest.json.ed25519.sig" \
  --key-pin "$TMP/trust/$KEY_ID.sha256"
verify --require-state release-candidate --allow-unsigned

echo "== tamper artifact =="
cp "$TMP/set/server/fixture.bin" "$TMP/fixture.original"
printf 'tampered\n' > "$TMP/set/server/fixture.bin"
expect_fail "tampered artifact" verify --require-state release-candidate --allow-unsigned
cp "$TMP/fixture.original" "$TMP/set/server/fixture.bin"

echo "== tamper manifest =="
cp "$TMP/set/release-manifest.json" "$TMP/manifest.original"
printf '\n' >> "$TMP/set/release-manifest.json"
expect_fail "tampered manifest" verify --require-state release-candidate --allow-unsigned
cp "$TMP/manifest.original" "$TMP/set/release-manifest.json"

echo "== wrong key =="
openssl genpkey -algorithm ED25519 -out "$TMP/wrong.pem" 2>/dev/null
openssl pkey -in "$TMP/wrong.pem" -pubout -out "$TMP/trust/$KEY_ID.pub" 2>/dev/null
expect_fail "wrong trusted key" verify --require-state release-candidate --allow-unsigned
openssl pkey -in "$TMP/private.pem" -pubout -out "$TMP/trust/$KEY_ID.pub" 2>/dev/null

echo "== revoked key =="
printf '%s\n' "$KEY_ID" > "$TMP/revoked.txt"
expect_fail "revoked key" verify --require-state release-candidate --allow-unsigned
printf '%s\n' "# revoked keys" > "$TMP/revoked.txt"


echo "== key rotation =="
openssl genpkey -algorithm ED25519 -out "$TMP/rotation.pem" 2>/dev/null
openssl pkey -in "$TMP/rotation.pem" -pubout -out "$TMP/trust/rotation-key.pub" 2>/dev/null
chmod 600 "$TMP/rotation.pem"
ROTATION_PIN="$(fingerprint_pub "$TMP/trust/rotation-key.pub")"
printf '%s\n' "$ROTATION_PIN" > "$TMP/trust/rotation-key.sha256"
rotation_output="$(scripts/release/sign-server-release.sh \
  "$TMP/set/release-manifest.json" "$TMP/rotation.pem" "rotation-key" \
  "$TMP/set/release-manifest.json.ed25519.sig.rotation" \
  --key-pin "$TMP/trust/rotation-key.sha256")"
rotation_sha="$(printf '%s\n' "$rotation_output" | sed -n 's/^KEY_SHA256=//p')"
scripts/release/verify-server-release.sh \
  --manifest "$TMP/set/release-manifest.json" \
  --root "$TMP/set" \
  --signature "$TMP/set/release-manifest.json.ed25519.sig.rotation" \
  --trusted-keys-dir "$TMP/trust" \
  --revoked-keys "$TMP/revoked.txt" \
  --expected-key-sha256 "$rotation_sha" \
  --require-state release-candidate --allow-unsigned >/dev/null
echo "rotation verified"
printf '%s\n' "rotation-key" >> "$TMP/revoked.txt"
expect_fail "revoked rotation key" scripts/release/verify-server-release.sh \
  --manifest "$TMP/set/release-manifest.json" \
  --root "$TMP/set" \
  --signature "$TMP/set/release-manifest.json.ed25519.sig.rotation" \
  --trusted-keys-dir "$TMP/trust" \
  --revoked-keys "$TMP/revoked.txt" \
  --expected-key-sha256 "$rotation_sha" \
  --require-state release-candidate --allow-unsigned
printf '%s\n' "# revoked keys" > "$TMP/revoked.txt"

echo "== missing signature =="
mv "$TMP/set/release-manifest.json.ed25519.sig" "$TMP/signature.saved"
expect_fail "missing signature with signed state" verify --require-state signed-artifact
mv "$TMP/signature.saved" "$TMP/set/release-manifest.json.ed25519.sig"

echo "== encrypted PKCS#8 Ed25519 key =="
ENC_DIR="$TMP/encrypted"
ENC_PASS="disposable-encrypted-password"
mkdir -p "$ENC_DIR/trust"
printf '%s\n' "$ENC_PASS" | openssl genpkey -algorithm ED25519 -aes-256-cbc -pass stdin \
  -out "$ENC_DIR/private.enc.pem" 2>/dev/null
chmod 600 "$ENC_DIR/private.enc.pem"
printf '%s\n' "$ENC_PASS" | openssl pkey -in "$ENC_DIR/private.enc.pem" -passin stdin \
  -pubout -out "$ENC_DIR/trust/$KEY_ID.pub" 2>/dev/null
ENC_PIN="$(fingerprint_pub "$ENC_DIR/trust/$KEY_ID.pub")"
printf '%s\n' "$ENC_PIN" > "$ENC_DIR/trust/pin.sha256"
printf '%s\n' "# revoked keys" > "$ENC_DIR/trust/revoked.txt"
head -1 "$ENC_DIR/private.enc.pem" | grep -q 'BEGIN ENCRYPTED PRIVATE KEY' \
  || { echo "ERROR: encrypted key was not created" >&2; exit 1; }

if command -v expect >/dev/null 2>&1; then
  cat > "$TMP/run-expect.exp" <<'EXP'
set timeout 180
set password [lindex $argv 0]
set cmd [lrange $argv 1 end]
log_user 0
eval spawn $cmd
expect {
    "Private key password: " { send -- "$password\r"; exp_continue }
    eof
}
set result [wait]
exit [lindex $result 3]
EXP
  run_with_password() {
    expect "$TMP/run-expect.exp" "$1" "${@:2}"
  }
elif [[ "$(uname -s)" == "Darwin" ]]; then
  run_with_password() {
    printf '%s\n' "$1" | script -q /dev/null "${@:2}" >/dev/null 2>&1
  }
else
  run_with_password() {
    local password="$1" quoted
    shift
    quoted="$(printf '%q ' "$@")"
    printf '%s\n' "$password" | script -q -e -c "$quoted" /dev/null >/dev/null 2>&1
  }
fi

ENC_SIG="$ENC_DIR/release-manifest.json.ed25519.sig"
run_with_password "$ENC_PASS" scripts/release/sign-server-release.sh \
  "$TMP/set/release-manifest.json" "$ENC_DIR/private.enc.pem" "$KEY_ID" "$ENC_SIG" \
  --key-pin "$ENC_DIR/trust/pin.sha256"
[[ -f "$ENC_SIG" ]] || { echo "ERROR: encrypted signing produced no signature" >&2; exit 1; }
if grep -q "$ENC_PASS" "$ENC_SIG"; then
  echo "ERROR: password was written to the signature" >&2
  exit 1
fi
scripts/release/verify-server-release.sh \
  --manifest "$TMP/set/release-manifest.json" \
  --root "$TMP/set" \
  --signature "$ENC_SIG" \
  --trusted-keys-dir "$ENC_DIR/trust" \
  --revoked-keys "$ENC_DIR/trust/revoked.txt" \
  --expected-key-sha256 "$ENC_PIN" \
  --require-state release-candidate --allow-unsigned >/dev/null
echo "encrypted correct password verified"

ENC_WRONG="$ENC_DIR/wrong.sig"
run_with_password "wrong-password" scripts/release/sign-server-release.sh \
  "$TMP/set/release-manifest.json" "$ENC_DIR/private.enc.pem" "$KEY_ID" "$ENC_WRONG" \
  --key-pin "$ENC_DIR/trust/pin.sha256" || true
[[ ! -e "$ENC_WRONG" ]] || { echo "ERROR: wrong password produced a signature" >&2; exit 1; }
echo "negative: encrypted wrong password"

MISMATCH_PIN="$ENC_DIR/trust/mismatch.sha256"
printf '%s\n' "0000000000000000000000000000000000000000000000000000000000000000" > "$MISMATCH_PIN"
ENC_MISMATCH="$ENC_DIR/mismatch.sig"
run_with_password "$ENC_PASS" scripts/release/sign-server-release.sh \
  "$TMP/set/release-manifest.json" "$ENC_DIR/private.enc.pem" "$KEY_ID" "$ENC_MISMATCH" \
  --key-pin "$MISMATCH_PIN" || true
[[ ! -e "$ENC_MISMATCH" ]] || { echo "ERROR: fingerprint mismatch produced a signature" >&2; exit 1; }
echo "negative: fingerprint mismatch"

if grep -RIl 'BEGIN PRIVATE KEY' "$ENC_DIR" 2>/dev/null | grep -v 'private.enc.pem'; then
  echo "ERROR: decrypted private key material found" >&2
  exit 1
fi
echo "ENCRYPTED_SIGNING_TEST=PASS"

verify --require-state release-candidate --allow-unsigned
echo "SERVER_SIGNING_TEST=PASS"

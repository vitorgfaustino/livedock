# LiveDock Server artifact authenticity

Status: **mechanism implemented and tested with disposable keys. No official
Server release key exists. The trust store is intentionally empty, so official
install and update fail closed until the owner performs the offline ceremony.**

This document covers Server binaries, native bundles, Compose images and release
manifests. The Android certificate authenticates only the APK and is never
reused for these artifacts.

## 1. Why SHA-256 and HTTPS are not enough

A SHA-256 file published next to a binary proves consistency, not authorship.
Anyone able to replace the binary can replace its checksum. HTTPS protects the
transport but not a compromised release account, mirror or local file. The
Android APK certificate is also not valid evidence for a Linux ELF binary.

LiveDock therefore authenticates a **release manifest** with a key independent
from the Android key. The manifest lists every artifact, size, SHA-256, SBOM,
dependency inventory, Android certificate and homologation state.

## 2. Selected mechanism: detached Ed25519

- Algorithm: Ed25519 (RFC 8032), 32-byte public keys.
- Key format: PKCS#8 PEM private key; PKIX PEM public key.
- Payload: the exact bytes of `release-manifest.json`.
- Signature file: `release-manifest.json.ed25519.sig`, a JSON envelope with the
  key id, public-key fingerprint, manifest hash, base64 signature and timestamp.
- Verification: static Go binary `livedock-verify-release`, built for AMD64 and
  ARM64, with no network access and no external service.
- Trust anchor: a public key committed under `deploy/trust/server-release-keys/`
  and a SHA-256 pin in `deploy/trust/server-release-key.sha256`.
- Revocation: `deploy/trust/revoked-keys.txt`, one key id per line.

The public-key fingerprint is the SHA-256 of the **raw 32-byte Ed25519 public
key**, not the SHA-256 of the PEM or SPKI file. The signer prints it as
`KEY_SHA256=`; use that exact value as the pin.

### Alternatives considered

| Option | Strengths | Why not selected now |
|---|---|---|
| Minisign | Small, well-known Ed25519 CLI, simple detached signatures | Adds another external binary and trust format; the Go verifier already covers the same primitive |
| Sigstore/cosign keyless | OIDC identity, transparency log, strong ecosystem | Requires external identity and network services; unsuitable for an offline production host that must update without GitHub or a CA |
| OpenSSL `pkeyutl` | Ubiquitous | JSON and checksum verification in shell is fragile; the static Go verifier is safer and testable |
| GnuPG | Mature | Keyring/trust model complexity and a larger operational footprint |
| Android certificate for Server | No new key | Wrong trust domain; Android keys must never sign Linux artifacts |

Sigstore/cosign can be added later as an additional attestation, but it is not a
prerequisite for an offline self-hosted installation.

## 3. Manifest and signature envelope

The manifest schema and state machine are in
[RELEASE-MANIFEST.md](RELEASE-MANIFEST.md). The signature envelope is:

```json
{
  "schema": "livedock.release-signature/v1",
  "algorithm": "Ed25519",
  "key_id": "livedock-server-release-2026",
  "public_key_sha256": "<64 lowercase hex>",
  "signed_file": "release-manifest.json",
  "signed_file_sha256": "<64 lowercase hex>",
  "signature_base64": "<base64 Ed25519 signature>",
  "signed_at": "2026-11-27T00:00:00Z"
}
```

The verifier rejects:

- a missing or malformed envelope;
- a key id outside the trust store;
- a revoked key id;
- a public-key fingerprint mismatch;
- a manifest hash mismatch;
- an Ed25519 signature that does not verify;
- a manifest state that requires a signature but has none;
- a pinned key fingerprint mismatch;
- any listed artifact with a different size or SHA-256;
- a `SHA256SUMS` line that does not match;
- an Android identity, certificate or homologation mismatch;
- an official manifest that has not passed the Android homologation record.

## 4. Trust store and first-install bootstrap

```text
deploy/trust/
├── README.md
├── revoked-keys.txt
├── server-release-key.sha256
└── server-release-keys/
    ├── README.md
    └── <key-id>.pub
```

### First install: no trust inherited from the release set

The release set is untrusted input. It must not supply the root of trust for its
own verification. `install-release.sh` therefore requires:

```bash
sudo /trusted/location/install-release.sh /path/to/release-set \
  --verifier /trusted/location/livedock-verify-release-linux-amd64 \
  --trusted-key /trusted/location/livedock-server-release-2026.pub \
  --key-id livedock-server-release-2026 \
  --key-pin /trusted/location/livedock-server-release-2026.sha256 \
  --revoked-keys-file /trusted/location/revoked-keys.txt
```

The owner obtains the public key and fingerprint through an independent channel
(for example, a signed offline note or a second device), not from the release
set. Obtain the wrapper and its shared library independently as well. The
script requires root-protected bootstrap files and rejects trust material
located inside the input. It installs the independent trust material under
`/etc/livedock/trust/`; none is taken from the input set.

The release set's own `trust/` directory is ignored for first install. A set
that replaces its manifest, signature, public key and pin together still fails
because the verifier trusts only the independently supplied key.

### Updates and rotation

- Updates use `/etc/livedock/trust/server-release-keys` and
  `/etc/livedock/trust/server-release-key.sha256` by default.
- A new release set cannot introduce a new key silently.
- Rotate the public key/pin offline in the protected store; keep all later
  revocations in the deny list. A key or pin change can make an older retained
  release ineligible. Do not change policy simply to make rollback pass.
- The same signed bytes can be reinstalled. Lower or ambiguous versions
  require explicit rollback to an eligible retained release. This retains
  the active database and watchdog state.
- The privileged installer has no unsigned mode. `--allow-unsigned` remains
  in release tooling for inspecting development candidates; it cannot
  activate a native installation.

The verifier binary must come from a trusted location on first install. The
release set's verifier is never the trust anchor for its own first install.

## 5. Maintainer key ceremony

Run only on the maintainer's offline signing station, never by an agent, CI or
the LiveDock Server. The official key pair has been generated; the commands
below document generation, protection and recovery. The fixed directory is:

```text
$HOME/livedock-signing/Server/     private/public key
$HOME/livedock-signing/Backups/    encrypted backups
```

Do not generate the official key in this repository. The commands below document
generation, protection and recovery; the official public key and fingerprint are
already registered, and the private key remains maintainer-only.

```bash
umask 077
export KEYDIR="$HOME/livedock-signing/Server"
export BACKUPDIR="$HOME/livedock-signing/Backups"
export KEY_ID="livedock-server-release-2026"

mkdir -p "$KEYDIR" "$BACKUPDIR"
chmod 700 "$HOME/livedock-signing" "$KEYDIR" "$BACKUPDIR"

# Private key: encrypted PKCS#8 PEM (AES-256-CBC), mode 600.
# OpenSSL prompts for the private-key password.
openssl genpkey -algorithm ED25519 -aes-256-cbc \
  -out "$KEYDIR/$KEY_ID.pem"
chmod 600 "$KEYDIR/$KEY_ID.pem"
head -1 "$KEYDIR/$KEY_ID.pem" | grep -q 'BEGIN ENCRYPTED PRIVATE KEY'

# Public key: PKIX PEM, mode 644.
# The private-key password is requested again to export the public key.
openssl pkey -in "$KEYDIR/$KEY_ID.pem" -pubout -out "$KEYDIR/$KEY_ID.pub"
chmod 644 "$KEYDIR/$KEY_ID.pub"

# Fingerprint of the raw 32-byte Ed25519 public key.
FPR="$(openssl pkey -pubin -in "$KEYDIR/$KEY_ID.pub" \
  -outform DER | tail -c 32 | shasum -a 256 | awk '{print $1}')"
printf 'KEY_ID=%s\nKEY_SHA256=%s\n' "$KEY_ID" "$FPR"
```

- `KEY_ID` must match `[A-Za-z0-9._-]{1,64}`. It names the trust file
  `<key-id>.pub` and the signature envelope's `key_id`.
- `KEY_SHA256` is the SHA-256 of the **raw 32-byte key**, not the PEM file.
  `sign-server-release.sh` prints the same value; they must match. On Linux,
  replace `shasum -a 256` with `sha256sum`.
- The private key is stored as PKCS#8 `ENCRYPTED PRIVATE KEY` with AES-256-CBC.
  The private-key password is not the backup passphrase. It must remain outside
  Git, mode `600`, and must never be copied to the release set, CI, the LiveDock
  Server, chat or logs.
- The signer prompts for the private-key password on the terminal. It never
  accepts the password through arguments, environment variables or files, does
  not print it, and does not write a decrypted key to disk. Decrypted key
  material exists only in process memory. Encrypted PKCS#8 parsing uses the
  audited, pure-Go `github.com/youmark/pkcs8` library (MIT); no cryptographic
  primitive is implemented by LiveDock.

### Encrypted backup

```bash
ARCHIVE="$BACKUPDIR/Server-$KEY_ID-$(date +%Y%m%d).tar.gz.enc"
tar -C "$HOME/livedock-signing" -czf - Server | \
  openssl enc -aes-256-cbc -salt -pbkdf2 -iter 200000 -out "$ARCHIVE"
shasum -a 256 "$ARCHIVE" | tee "$ARCHIVE.sha256"
```

`openssl enc` prompts for a strong passphrase on the terminal. Store the
passphrase in password manager, separately from the backup. The output is outside
`Server/`, so it is not included in the archive. Copy the encrypted archive and
its checksum to two independent offline media.

### Recovery test

```bash
TESTDIR="$(mktemp -d "${TMPDIR:-/tmp}/livedock-key-recovery.XXXXXX")"
openssl enc -d -aes-256-cbc -pbkdf2 -iter 200000 \
  -in "$ARCHIVE" | tar -xzf - -C "$TESTDIR"

# The comparison must be silent and the fingerprint must equal FPR.
cmp "$TESTDIR/Server/$KEY_ID.pem" "$KEYDIR/$KEY_ID.pem"
openssl pkey -in "$TESTDIR/Server/$KEY_ID.pem" \
  -pubout -outform DER | tail -c 32 | shasum -a 256

# Sign and verify a disposable copy of the native candidate with the recovered key.
# The signer prompts for the private-key password and validates the pin.
printf '%s\n' "$FPR" > "$TESTDIR/Server/$KEY_ID.sha256"
cp -a <native-candidate-dir> "$TESTDIR/set"
scripts/release/sign-server-release.sh \
  "$TESTDIR/set/release-manifest.json" \
  "$TESTDIR/Server/$KEY_ID.pem" "$KEY_ID" \
  --key-pin "$TESTDIR/Server/$KEY_ID.sha256"
scripts/release/verify-server-release.sh \
  --manifest "$TESTDIR/set/release-manifest.json" \
  --root "$TESTDIR/set" \
  --trusted-keys-dir "$TESTDIR/Server" \
  --expected-key-sha256 "$FPR" \
  --require-state release-candidate \
  --subset native
rm -rf "$TESTDIR"
```

The disposable signing must produce the same fingerprint and a valid Ed25519
signature over the copied manifest. Never sign a real release until this test
passes.

### Public trust entry

Commit only the public key and the fingerprint pin, through a reviewed change:

```bash
install -m 0644 "$KEYDIR/$KEY_ID.pub" \
  deploy/trust/server-release-keys/$KEY_ID.pub
printf '%s\n' "$FPR" > deploy/trust/server-release-key.sha256
chmod 0644 deploy/trust/server-release-key.sha256

git add deploy/trust/server-release-keys/$KEY_ID.pub \
  deploy/trust/server-release-key.sha256
git commit -m "feat(trust): add LiveDock Server release public key"
```

Record in password manager, in separate restricted items: private key location,
fingerprint, encrypted backup locations and checksums, backup passphrase,
recovery test date and media locations. Do not commit the private key,
passphrase, backup archive or password manager data.

## 6. Signing a release manifest

The owner places the final manifest outside Git, signs it and copies only the
signature envelope into the release set:

```bash
scripts/release/sign-server-release.sh \
  /path/to/release-set/release-manifest.json \
  "$HOME/livedock-signing/Server/livedock-server-release-2026.pem" \
  livedock-server-release-2026 \
  --key-pin deploy/trust/server-release-key.sha256
```

The script refuses a key inside the Git repository, requires mode `600`, and
does not print key material. For an encrypted key it prompts for the password
on the terminal, decrypts only in memory and validates the raw public-key
fingerprint against the pin **before** signing. Wrong password, invalid key or
fingerprint mismatch leaves no signature. It is not run by CI. The resulting envelope is
verified with:

```bash
scripts/release/verify-server-release.sh \
  --manifest /path/to/release-set/release-manifest.json \
  --root /path/to/release-set \
  --trusted-keys-dir /path/to/release-set/trust/server-release-keys \
  --revoked-keys /path/to/release-set/trust/revoked-keys.txt \
  --expected-key-sha256 "$(cat /path/to/release-set/trust/server-release-key.sha256)" \
  --cert-pin-file docs/release/android-release-cert.sha256 \
  --require-state homologated-artifact \
  --subset native   # use all for a full profile that includes Docker images
```

## 7. Rotation and revocation

1. Generate the new key offline.
2. Add the new public key and pin in a reviewed repository change.
3. Sign the new release with the new key id.
4. Replace the protected trust entry on hosts offline, or through a separately
   reviewed trust update, before installing the first release signed with the
   new key. A release set cannot rotate the installed trust by itself.
5. Keep the old public key for verifying earlier releases.
6. Add the old key id to `revoked-keys.txt` only after the agreed rotation
   window; a revoked key cannot verify new manifests.
7. Never delete a public key that is still needed to verify a deployed release.

## 8. Residual risks

- A compromised owner signing station can sign malicious releases.
- Root on the production host can replace the installed verifier, trust store
  and binaries. The mechanism protects against network/repository substitution,
  not against a fully compromised host.
- The first-install pin comparison is a human control. It must be performed
  independently of the downloaded release set.
- The official public key and fingerprint are registered; the private key is
  maintained offline, encrypted with AES-256-CBC. Losing both the private-key
  password and the encrypted backup prevents signing. The decrypted key exists
  only in process memory; core dumps, swap and a compromised signing station are
  outside the tool's control.
- The verifier covers the manifest and listed artifacts. It does not prove
  runtime behavior, absence of vulnerabilities or functional homologation.

## 9. Tests executed in Phase 07F

```bash
scripts/release/test-server-signing.sh
scripts/release/test-promotion.sh
scripts/release/test-installer-verification.sh
```

The disposable-key tests cover valid signatures, unsigned candidates, required
signatures for promoted states, tampered artifacts, tampered manifests, wrong
keys, revoked keys, key rotation, missing signatures, mismatched homologation
records, unsupported promotion order, independent first-install trust,
simultaneous replacement of the set's manifest/signature/key/pin, verifier
substitution, tampered binaries, downgrade ordering and installer fail-closed
behavior. No official key,
Keystore, Android backup or password manager item was accessed.

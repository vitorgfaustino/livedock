# LiveDock trust and verification

[Português](BOOTSTRAP-TRUST.md)

This document separates three things that are often confused: initial trust in
the official distribution, integrity of the installer, and cryptographic
verification of releases.

## 1. The three layers

| Layer | Question it answers | How it works today |
|---|---|---|
| Initial trust | "Did this package really come from LiveDock?" | Official release on the `vitorgfaustino` account, served over HTTPS. **No independent authentication of the installer itself in BETA.1.** |
| Installer integrity | "Was the file corrupted or replaced during download?" | SHA-256 of the bootstrap `SHA256SUMS`, checked against the value recorded in this document and the [release](https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.1). |
| Release cryptography | "Is the release content authentic and unmodified?" | Ed25519 signature of the manifest, key `livedock-server-release-2026`, fingerprint `531aec84e485c6b7b5642278c094c40d2cf1c37069a27db3e7a9456dfaaa8f83`, verified by the installer with the public key shipped inside the bootstrap. |

**Important:** a checksum obtained from the same channel as the file (the
release page, this repository or GitHub) confirms transport integrity but is not
independent authentication. It does not protect against a compromise of the
account that publishes both.

## 2. Bootstrap integrity references

Release: https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.1

| Architecture | Package | SHA-256 of `SHA256SUMS` | Package SHA-256 (transport) |
|---|---|---|---|
| AMD64 | `livedock-bootstrap-amd64-0.1.0-beta.1.tar.gz` | `f6ce353087affd59c206eefa1a51611cc5626c28b4af94bacb5823bc9e16af81` | `0408eefb342cb686c07317cd85509b7e1a39cf02cb884295981b9391c20fb717` |
| ARM64 | `livedock-bootstrap-arm64-0.1.0-beta.1.tar.gz` | `5202ff020409a5af013a4411b753038b40864b2867f04884174dc1f395d4043c` | `c711cb015b0e10cbb55a3997be87268622704011840546de690657e3aca159e1` |

The reference value is always the SHA-256 of the `SHA256SUMS` file inside the
package. The `.tar.gz` digest only checks transport; after extraction, the
verified `SHA256SUMS` authenticates every binary, script and trust anchor.

## 3. Procedure

```bash
curl -fLO https://github.com/vitorgfaustino/livedock/releases/download/v0.1.0-beta.1/livedock-bootstrap-amd64-0.1.0-beta.1.tar.gz
tar -xzf livedock-bootstrap-amd64-0.1.0-beta.1.tar.gz
cd livedock-bootstrap-amd64-0.1.0-beta.1

export BOOTSTRAP_SHA256="f6ce353087affd59c206eefa1a51611cc5626c28b4af94bacb5823bc9e16af81"
printf '%s  SHA256SUMS\n' "$BOOTSTRAP_SHA256" | sha256sum --check --strict &&
  sha256sum --check --strict SHA256SUMS
```

Both checks must pass. If any line fails, do not run the installer.

After provisioning the bootstrap in `/usr/local/lib/livedock-bootstrap` with root
ownership and no group write, the installer performs the cryptographic release
verification:

```bash
sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
sudo /usr/local/lib/livedock-bootstrap/livedock-install --release 0.1.0-beta.1
```

It checks the manifest Ed25519 signature, the `key_id`, the pinned fingerprint,
the revocation list, every signed hash, the native inventory, the architecture
and the homologation record before staging anything.

## 4. Known BETA.1 limitation

The project does not yet publish an independent public channel for the bootstrap
digest. Until it does, initial trust in the installer depends on the official
account that publishes the release. This document records the values to detect
corruption and divergence, with the explicit caveat that they are read from the
same channel.

## 5. Fix proposal (not implemented)

The minimal solution compatible with the current policy is to sign a bootstrap
manifest with the official Ed25519 key already used for releases:

```text
livedock-bootstrap-<arch>-<version>.tar.gz
bootstrap-manifest.json          # architecture, version, SHA-256 of the package and of SHA256SUMS
bootstrap-manifest.json.ed25519.sig
```

The installer would verify that manifest with the public key it already embeds
before trusting the package, removing the dependency on an externally supplied
digest. It requires:

1. an offline maintainer signing step for every published bootstrap;
2. a change in `livedock-install` to validate the manifest before extraction;
3. an update to this policy and to the security tests.

None of that was implemented in this activity. Until approved, the procedure in
sections 2 and 3 is what is available.

# LiveDock release pipeline

Status: **candidate pipeline implemented; public publication prepared and
disabled**. This document describes the intended open source release flow. It
does not authorize a release.

## 1. Roles

| Role | Responsibility |
|---|---|
| Contributor | code, tests, documentation and pull requests |
| Reviewer | code review, compatibility and security review |
| Maintainer | signing, homologation, release approval and publication |
| CI | tests, builds the unsigned candidate and verifies manifests |
| GitHub Release | public distribution of approved artifacts |

Contributors do not need the Android release key, the Server Ed25519 private key
or access to private artifact storage.

## 2. Branches and candidate sources

- `develop` is the private integration branch.
- `main` is the independent distribution branch, created only when BETA.1 is
  approved. It does not descend from `develop`.
- Official Beta candidates are built from immutable
  `release/candidates/<version>/attempt-NN` refs derived from `main`.
- Alpha internal candidates may still be built from `develop` or an authorized
  `agents/*` branch.
- A candidate artifact is unsigned and untrusted until a maintainer signs and
  homologates it.

## 3. Candidate profiles

| Profile | Workflow | Artifact | Verification |
|---|---|---|---|
| `native` | `candidate-native.yml` | `livedock-candidate-<version>-native` | `--subset native` |
| `full` | `candidate.yml` | `livedock-candidate-<version>` | `--subset all` |

The native profile contains Server AMD64/ARM64 binaries, native bundles, SBOMs,
tools and the unsigned Android APK. It does not contain `docker/` and does not
require a Docker job.

The full profile adds Docker AMD64/ARM64 archives. It fails explicitly when the
Docker daemon is unavailable; it is never reported as a native success.

## 4. Build the candidate

Run the appropriate workflow manually from the selected ref with:

- `version`, for example `0.1.0-beta.1`;
- `channel`, one of `alpha-internal`, `beta`, `stable`.

The ref must be an immutable distribution attempt for a Beta or stable
candidate. The workflow records the actual build ref separately from the
planned public `main` ref.

The workflow:

- rejects tags, `main`/`beta` refs, pull-request merge refs and dirty trees;
- builds Server binaries, bundles, SBOMs and checksums;
- verifies the pinned MediaMTX `1.21.4` checksum;
- builds the debug APK and the unsigned release APK with metadata and SBOM;
- records the commit, dependency inventory and tool versions;
- records `source.repository=vitorgfaustino/livedock`,
  `source.ref=refs/heads/main` and the actual `source.build_ref`;
- assembles `release-manifest.json` in `release-candidate` state with
  `distribution.profile`;
- runs the disposable Ed25519 signing/promotion tests;
- uploads the unsigned candidate artifact.

## 5. Download and verify

```bash
# Native profile example. Use --subset all for a full candidate.
cd livedock-candidate-<version>-native
scripts/release/verify-server-release.sh \
  --manifest release-manifest.json \
  --root . \
  --allow-unsigned \
  --require-state release-candidate \
  --subset native

sha256sum -c SHA256SUMS          # Linux
shasum -a 256 -c SHA256SUMS      # macOS
```

Confirm:

- `distribution.profile` matches the workflow used;
- the manifest commit is the reviewed commit;
- Android metadata reports `worktree_dirty: false`;
- the APK hash matches the metadata;
- no debug or unsigned APK is treated as a distribution artifact.

## 6. Android signing

The maintainer signs the APK offline. The release APK must be:

- package `app.livedock.android`;
- label `LiveDock`;
- the expected versionName/versionCode;
- signed with the official certificate;
- verified with the pinned certificate fingerprint.

```bash
scripts/release/sign-release.sh \
  /path/to/livedock-app-<version>-release-unsigned.apk \
  /path/to/livedock-app-<version>-release.apk

scripts/release/verify-release.sh \
  /path/to/livedock-app-<version>-release.apk
```

`sign-release.sh` prompts for the Keystore passwords in the terminal. Do not put
them in arguments, environment variables, files, CI or chat.

## 7. Promote the manifest

The candidate is built from the attempt ref. After approval, the same commit is
promoted to `main` by initial creation or fast-forward. The final official
manifest is then generated or finalized with the true `main` source ref and
signed. No artifact byte changes.

Copy the signed APK, metadata and SBOM into the candidate `android/` directory,
then:

```bash
python3 scripts/release/promote-release.py \
  --manifest /path/to/release-set/release-manifest.json \
  --root /path/to/release-set \
  --to signed-artifact \
  --signed-apk android/livedock-app-<version>-release.apk \
  --signed-metadata android/livedock-app-<version>-release.metadata.json \
  --signed-sbom android/SBOM-signed.cdx.json
```

The promotion verifies every existing artifact, checks the Android identity and
certificate pin, records the previous manifest hash and removes any stale
signature. The maintainer must sign the resulting manifest again.

## 8. Homologation

Homologation is a separate manual gate. It records:

- device, OS and browser;
- Server, Gateway and Android versions/commits;
- codecs, layouts, audio, reconnect and browser behavior;
- known limitations and caveats;
- the signed APK hash and certificate fingerprint;
- the evidence location.

Create the record and promote to `homologated-artifact`:

```bash
python3 scripts/release/promote-release.py \
  --manifest /path/to/release-set/release-manifest.json \
  --root /path/to/release-set \
  --to homologated-artifact \
  --record homologation/<version>.json
```

## 9. Sign the manifest

The maintainer signs the exact manifest bytes offline:

```bash
scripts/release/sign-server-release.sh \
  /path/to/release-set/release-manifest.json \
  "$HOME/livedock-signing/Server/livedock-server-release-<year>.pem" \
  livedock-server-release-<year> \
  --key-pin deploy/trust/server-release-key.sha256
```

The private key must remain outside the repository, mode `600`, and must never be
provided to CI, a container, the Server or an AI agent. An encrypted PKCS#8 key
prompts for its password on the terminal; the signer decrypts only in memory and
validates the public-key fingerprint against the pin before signing.

## 10. Verify independently

```bash
scripts/release/verify-server-release.sh \
  --manifest /path/to/release-set/release-manifest.json \
  --root /path/to/release-set \
  --trusted-keys-dir /trusted/server-release-keys \
  --revoked-keys /trusted/revoked-keys.txt \
  --expected-key-sha256 "$(cat /trusted/server-release-key.sha256)" \
  --cert-pin-file docs/release/android-release-cert.sha256 \
  --require-state homologated-artifact \
  --subset native
```

Use `--subset all` for a full profile that includes Docker images. The verifier
checks the signature, key fingerprint, revocation list, every artifact hash,
`SHA256SUMS` and the Android homologation record.

## 11. Promote to main

The first `main` creation and every later fast-forward require the release
ledger entry, the boundary gate and human approval. Do not merge `develop` into
`main` and do not create a merge commit.

Public publication is a manual, protected GitHub environment operation:

1. Create a draft GitHub Release at the official tag.
2. Upload the signed release set and `PUBLISHED-SHA256SUMS`.
3. Confirm the tag does not already exist.
4. Require human approval for the environment.
5. Publish the release.
6. Optionally publish the exact container archives to GHCR in a separate
   protected workflow.

The publication workflow never compiles or signs. It only validates and
publishes artifacts already approved in the manifest.

Candidate tags and official tags are distinct. A candidate staging tag must not
collide with the official `v<version>` tag.

## 12. Rollback

- A failed candidate build produces no release; delete the draft artifact only
  with maintainer approval.
- A signed but not published candidate can be superseded by a new manifest; do
  not reuse the same tag.
- A published release is immutable. Withdraw it only with an explicit security
  or release decision, and document the replacement.
- Native rollback re-verifies a retained coordinated slot, with current trust,
  and keeps the live database. Restore a checkpoint only through the separate
  [native operations procedure](../administration/NATIVE-LIFECYCLE.md).
- The native candidate builds both architectures and inspects the archive
  inventory and ELF architecture without running the target binaries. The
  watchdog, Server and pinned MediaMTX travel together. Promotion preserves
  the original native archive and its SHA-256; do not rebuild after
  homologation.

## 13. Current status

- Native Server + Android candidate profile implemented and validated.
- Full Docker profile implemented but not available on every runner.
- BETA.1 `0.1.0-beta.1` (Android VersionCode 4) was signed by the maintainer,
  homologated with recorded caveats and published as a GitHub prerelease.
- The first signed Server release and manifest are published.
- GitHub Release is active; the publication workflow remains optional and was
  not used for the first release. GHCR publication is disabled.
- Distribution export, boundary gate and candidate-ref policy are implemented
  and integrated in `develop`.
- `main` and the annotated tag `v0.1.0-beta.1` exist in the public repository;
  `main` is synchronized only through the Release Manager.
- No GHCR image has been published.

## 14. Related documents

- [Release manifest](RELEASE-MANIFEST.md)
- [Release signing](RELEASE-SIGNING.md)
- [Server artifact authenticity](SERVER-ARTIFACT-AUTHENTICITY.md)
- [CI/CD strategy](CI-CD-STRATEGY.md)
- [GitHub publication](GITHUB-PUBLICATION.md)

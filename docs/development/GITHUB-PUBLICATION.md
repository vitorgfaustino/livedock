# GitHub publication

Status: **active for the first Beta**. The GitHub repository
`vitorgfaustino/livedock` is public and holds the independent distribution
history, the annotated tag and the official prerelease. Releases are published
manually through `publish-release.yml` or an equivalent controlled API step; the
GitHub release workflow remains optional and the Release Manager is the only
mechanism that synchronizes branches.

GitHub is the public source and release distribution point for LiveDock. A
maintainer may use a private staging area for homologation, but the public
release must be reproducible from the public repository and published
artifacts.

## 1. Workflows

| File | Trigger | Purpose |
|---|---|---|
| `.github/workflows/publish-release.yml` | manual only, protected environment | validate and publish an approved GitHub Release |
| `.github/workflows/publish-ghcr.yml` | manual only, protected environment | publish approved container archives to GHCR |

Both require:

- `confirm=PUBLISH`;
- a signed `official-release` manifest;
- a draft intake release;
- the intake tarball SHA-256;
- maintainer approval recorded in the protected environment.

## 2. Publication controls

- No `push`, tag, release or pull-request trigger.
- Manual `workflow_dispatch` only.
- The validation job requires `github.ref` to be `refs/heads/main` and checks out
  `main`, so candidate code cannot be used for the protected publication path.
- Environments must restrict deployment branches to `main`; the repository
  setting is an external control and is not created by this document.
- The trusted boundary gate and policy pin must be taken from the protected
  checkout, not from the candidate.
- `confirm` must be exactly `PUBLISH`.
- Protected GitHub environments with required reviewers.
- Manifest state must be `official-release`.
- Ed25519 signature must verify against the committed public key and pin.
- Every artifact size and SHA-256 must match the manifest.
- The Android APK hash must equal the homologation record hash.
- The APK certificate must equal the official pin.
- The release commit must be on `main`.
- The manifest source repository must equal the public repository.
- The manifest source ref must be `refs/heads/main`; `source.build_ref` records
  the private candidate ref that produced the artifacts.
- The official tag must not already exist.
- The intake release must be a draft.
- The signed APK comes from the intake set; the workflow never compiles or signs.
- Debug and unsigned APKs are excluded from published assets.
- GHCR archives are verified before loading and pushing.

## 3. GitHub setup required before activation

1. Create the public GitHub repository in an authorized release activity.
2. Push the reviewed `main` distribution branch and its official tags. Do not
   push `develop`, agent branches or candidate tags.
3. Enable GitHub Actions.
4. Create protected environments:
   - `github-release-alpha-internal`;
   - `github-release-beta`;
   - `github-release-stable`;
   - `ghcr-alpha-internal`;
   - `ghcr-beta`;
   - `ghcr-stable`.

   Each environment requires at least one human reviewer and should restrict
   deployment branches/tags.
5. Protect `main` and official release tags, block force push and deletion,
   restrict the publication actor and require the release environment reviewer.
   Audit the rules; do not copy a protection model from another forge blindly.
6. Commit the official Server public key and pin under `deploy/trust/`, reviewed
   independently.
7. Confirm token permissions:
   - `contents: read` for validation;
   - `contents: write` only in the protected release job;
   - `packages: write` only in the protected GHCR job.
8. Do not add Android Keystore secrets, Server private keys or password-manager
   credentials to GitHub. They are not needed.
9. Do not create a release-manager automation or a scheduled publication.

## 4. Intake and publication sequence

```text
private release/candidates/<version>/attempt-NN commit
        |
        v
maintainer-signed release set
        |
        v
optional private homologation staging
        |
        v
deterministic livedock-release-set-<version>.tar.gz
        |
        v
draft GitHub release at v<version>-intake
        |
        v
promote the same commit to main (initial creation or fast-forward)
        |
        v
publish-release.yml: validate -> environment approval -> official release
        |
        v
publish-ghcr.yml: validate -> environment approval -> GHCR images + digests
```

The intake release set is built from the private candidate. The public branch is
updated only after approval. The official tag is created at the manifest commit.

The draft intake release is a transfer step. It must not expose a private
candidate ref in the public manifest. If the final manifest is regenerated after
promotion, the artifact hashes must remain unchanged and the manifest must be
signed again. The official tag is created at the manifest commit only after
approval. The intake draft can be deleted after a successful publication; keep
its tarball hash in the release record.

Candidate tags must never collide with official `v<version>` tags. Use a
separate staging namespace if a private homologation store is used.

## 5. Assets

Official GitHub Release assets:

- `livedock-app-<version>-release.apk` (maintainer-signed);
- `livedock-app-<version>-release.metadata.json`;
- `android-SBOM.cdx.json`;
- `livedock-release-cert.pem` (public certificate);
- Server AMD64/ARM64 binaries and native bundles;
- Server SBOMs;
- `release-manifest.json` and `release-manifest.json.ed25519.sig`;
- `SHA256SUMS` and `PUBLISHED-SHA256SUMS`;
- `homologation/<version>.json`;
- `RELEASE-NOTES.md`.

Never attach:

- a debug APK;
- an unsigned release APK;
- a keystore, private key, password or backup;
- an unverified SBOM or metadata file;
- a manifest whose signature predates its last promotion.

## 6. GHCR

The GHCR workflow loads the exact `docker/*.docker.tar` archives recorded in the
signed manifest and pushes architecture-specific tags plus a multi-architecture
manifest. It does not rebuild images.

If the full Docker profile is not part of the release, do not publish GHCR
images for that release. The native profile is the priority.

## 7. What is still missing

- GHCR publication remains disabled; the native profile does not require it.
- GitHub Actions environments for the optional publication workflow are not
  configured; the first release was published through a controlled API step
  from the approved artifact set.
- The protected publication workflow may need adaptation to the final runner
  labels before it is used for a future release.
- The two bootstrap archives were added to the release after the initial
  publication and are authenticated by the out-of-band `SHA256SUMS` digest
  described in `docs/server/BOOTSTRAP-TRUST.md`.

Delivered since the previous revision:

- the public repository, `main`, the annotated tag `v0.1.0-beta.1` and the
  prerelease with 24 assets;
- branch protection on `main` (no force push, no deletion) and a tag ruleset for
  `refs/tags/v*`;
- synchronization of `main` exclusively through the Release Manager.


## 8. Related documents

- [Release pipeline](RELEASE-PIPELINE.md)
- [Release signing](RELEASE-SIGNING.md)
- [Release manifest](RELEASE-MANIFEST.md)
- [CI/CD strategy](CI-CD-STRATEGY.md)

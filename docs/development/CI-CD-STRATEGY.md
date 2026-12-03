# LiveDock CI/CD strategy

Status: **public CI implemented; release publication prepared and disabled**.
No GitHub repository, release, tag, image or secret is created by this document.

## 1. Goals

- Test every pull request without secrets or publication permissions.
- Build an unsigned Android and native Server candidate for homologation.
- Keep the native Server + Android profile independent of Docker.
- Make the Docker-inclusive profile explicit and fail closed when Docker is not
  available.
- Verify release manifests, checksums and signatures offline.
- Require human approval before any public release or container publication.

## 2. Public CI

GitHub Actions is the intended public CI. Until the public GitHub repository is
created, the test and candidate workflows live in `.gitea/workflows/` and run on
the project's self-hosted mirror. They use standard Actions syntax and are
designed to be mirrored to `.github/workflows/` when the public repository is
activated.

| Workflow | Trigger | Purpose |
|---|---|---|
| `ci.yml` | pull request / protected-ref push / manual | PRs targeting `develop`, and pushes to `develop`, `main` and release refs; tests, lint, static analysis, secret scan and Compose validation |
| `candidate-native.yml` | manual | Server + Android candidate from an authorized distribution attempt, without Docker |
| `candidate.yml` | manual | full candidate from an authorized distribution attempt, including Docker images |
| `publish-release.yml` | manual, protected environment | validate and publish an approved GitHub Release |
| `publish-ghcr.yml` | manual, protected environment | publish approved container archives to GHCR |

The `.gitea/` copies are an optional self-hosted mirror. They are not required
for contributors and must not be treated as the public release source.

Temporary branches use PR CI for both the initial submission and subsequent
commits. An on-demand run is available before opening a PR. Documentation-only
changes still pass the same jobs because they are distributed and can affect
release policy, installation and the secret scan. The required check names
and permissions stay the same.

## 3. Security boundaries

- Pull-request workflows use `contents: read` and no secrets.
- Actions are pinned by commit SHA and recorded in `ci/action-versions.env`.
- Tool versions are pinned in `ci/tool-versions.env`.
- Android and Server private keys are never available to CI.
- The host Docker socket is never mounted into shared job containers.
- Candidate artifacts are unsigned and untrusted until a maintainer signs and
  homologates them.
- Workflows must not contain publication commands, registry credentials or
  write permissions in development jobs.
- A failed Docker step is never converted into a native success or a skipped
  success.

## 4. Distribution profiles

Two candidate profiles are supported:

| Profile | Workflow | Contents | Manifest | Verification |
|---|---|---|---|---|
| `native` | `candidate-native.yml` | Server AMD64/ARM64, bundles, tools, SBOMs, Android APK | `distribution.profile=native`, `includes_docker=false` | `--subset native` |
| `full` | `candidate.yml` | native contents plus Docker archives | `distribution.profile=full`, `includes_docker=true` | `--subset all` |

The native profile is the priority for self-hosted Linux installations. The full
profile is optional and requires a Docker-capable runner.

`assemble-candidate.sh` accepts `--profile auto|native|full`. CI passes the
profile explicitly so a missing component is not silently reclassified.

## 5. Candidate pipeline

1. Validate the ref, version, channel, tool versions, workflows and scripts.
2. Build Go binaries and tests.
3. Build the debug APK, the unsigned release APK, metadata and SBOM.
4. Build Server AMD64/ARM64 binaries and native bundles.
5. For the full profile, build local Docker AMD64/ARM64 images and validate
   Compose; do not push.
6. Assemble `release-manifest.json` with the exact commit and distribution
   profile.
7. Verify the manifest and every artifact with the offline verifier.
8. Run the disposable Ed25519 signing/promotion tests.
9. Upload the unsigned candidate artifact with a 14-day retention.

For a native-only release, execute `candidate-native.yml` once per immutable
attempt. Reuse that artifact, its provenance and its SBOMs through offline
signing, promotion and verification. Run the full profile only for an approved
container deliverable.

The candidate artifact is not a release. It must not be installed as an official
package.

## 6. Release flow

```text
reviewed commit
      |
      v
unsigned candidate (native or full)
      |
      v
maintainer signs Android APK and promotes the manifest
      |
      v
homologation record (device, browser, Server, caveats)
      |
      v
maintainer signs the manifest with Ed25519
      |
      v
GitHub Release approval (protected environment)
      |
      v
public Release and optional GHCR images
```

- The Android APK is signed offline with the maintained Keystore.
- The Server manifest is signed offline with the Ed25519 key.
- The public release workflow only validates and publishes; it never compiles or
  signs.
- Candidate tags and official tags are distinct.
- Publication requires an explicit confirmation and a protected environment.

## 7. Docker and GHCR

Native installation is the priority. Docker images are an optional distribution
profile for Linux hosts that need containers.

- Do not expose the host Docker socket to shared CI job containers.
- Do not change the global runner configuration as part of a documentation or
  application change.
- If the full profile is required, use a dedicated Docker-capable runner or an
  approved isolated build environment.
- GHCR publication remains disabled until an authorized release.
- The full profile fails explicitly when Docker is unavailable; it is not
  reported as a successful native build.

## 8. Branch and environment policy

- Pull requests target `develop`.
- `main` and `beta` are created only for approved stable/beta releases.
- Branch protection and required checks must not be bypassed.
- Candidate builds may run from `develop`, an authorized `agents/*` branch or an
  immutable distribution attempt ref.
- `main`, `release/beta` and `release/candidates/**` are valid CI inputs; only
  the attempt ref is a valid official candidate build input.
- Publication runs only from a protected tag or environment with human review.

## 9. Current limitations

- No GitHub repository or release is active yet.
- The public CI workflows may need adaptation to the final GitHub organization
  and runner labels.
- The Docker-inclusive profile is not available on every runner.
- Server Ed25519 key custody/signing and Android release signing remain
  maintainer-only operations.
- GHCR and GitHub Release publication are prepared but disabled.

## 10. Related documents

- [Release pipeline](RELEASE-PIPELINE.md)
- [Release manifest](RELEASE-MANIFEST.md)
- [Release signing](RELEASE-SIGNING.md)
- [Server artifact authenticity](SERVER-ARTIFACT-AUTHENTICITY.md)
- [Environments](ENVIRONMENTS.md)
- [GitHub publication](GITHUB-PUBLICATION.md)

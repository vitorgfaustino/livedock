# LiveDock distribution architecture

**Status:** implemented, integrated and active for the first Beta. The public
`main`, the annotated `v0.1.0-beta.1` tag and the prerelease exist; branch
synchronization goes exclusively through the Release Manager. Release Manager
changes remain out of scope.

This document defines the single-repository distribution boundary approved for
LiveDock. The private development history stays in `develop`. The public
distribution history is independent and starts at BETA.1.

## 1. Ref model

| Ref | Purpose | Visibility | Ancestry |
|---|---|---|---|
| `develop` | integration, Alpha work, agent and feature PRs | private Gitea | existing 230 commits |
| `agents/*`, `feature/*`, `fix/*` | work branches | private Gitea | derived from `develop` |
| `release/beta` | optional human staging pointer | private Gitea | derived from `main` |
| `release/candidates/<version>/attempt-NN` | immutable candidate input | private Gitea | derived from `main` |
| `main` | official distribution | Gitea and future GitHub | independent root, then linear releases |
| `v<semver>` | official release tag | Gitea and future GitHub | points to `main` only |
| `candidate-*` | historical or local candidate tag | private Gitea | never synchronized |

`release/beta` is an operational pointer only. It must not be used as the build
input for an official candidate because it can move. The build input is the
immutable attempt ref.

Candidate names follow this pattern:

```text
release/candidates/0.1.0-beta.1/attempt-01
release/candidates/0.1.0-beta.2/attempt-02
```

Each attempt must be created from the current official `main`, never from a
rejected candidate. A rejected attempt remains in the private repository as
evidence. A new attempt is a new branch and a new commit. Force push is not part
of the retry procedure.

The version segment in the attempt ref must equal the artifact and manifest
version. A nominal `0.1.0-beta.1` ref cannot build a `0.1.0-alpha.3` artifact.
The assembly, manifest creation and boundary gate reject that mismatch.

## 2. Export boundary

The reusable tool is:

```text
scripts/release/export-distribution.py
```

The reviewed policy is:

```text
ci/distribution-policy.json
```

Usage:

```bash
python3 scripts/release/export-distribution.py \
  --source-repo . \
  --source-sha <approved-develop-sha> \
  --policy ci/distribution-policy.json \
  --out /safe/staging/export \
  --report /safe/ledger/export.json \
  --ledger-id LD-REL-YYYY-NNN
```

The exporter:

- reads only the commit object through `git archive`;
- never copies `.git`, remotes, reflogs, stashes, ignored files or local
  artifacts;
- rejects submodules, Git LFS attributes or pointers, symlinks, path traversal,
  duplicate paths, case collisions and unsupported special files;
- can require the source SHA to be reachable from an explicit source ref;
- applies an explicit exclusion and transformation policy;
- preserves executable modes and build resources;
- validates required licences, trust anchors, forbidden paths and suffixes;
- validates relative Markdown links;
- produces a deterministic file inventory and `tree_manifest_sha256`;
- writes the source SHA and mapping only to the external report, never into the
  exported tree.

The policy is part of the distribution tree. The source commit and source
repository are not.

### Current exclusions

The policy excludes:

- `AI-START.md`, because it is internal agent session state;
- five generated or derived illustrations whose model-provider rights are not
  confirmed for external distribution.

The private repository keeps the original assets. The exclusion is provisional.
When written rights confirmation exists, the maintainer may remove the relevant
`excluded_paths` entry and its README omission rule, review the policy diff and
export again. No image is deleted by this activity.

### Documentation policy

The export keeps product documentation, installation and administration guides,
licences, credits, trust anchors and the existing sanitized historical reports.
It does not remove `docs/` as a directory. Internal agent start state is the only
documentation file excluded by the current policy.

`AGENTS.md` remains because it contains contributor and agent rules; it does not
contain credentials or private endpoints. `docs/audits/`, `docs/security/` and
`reports/` remain public historical evidence and are covered by the privacy scan.
The maintainer may add any of them to the deny list after review.

### Count reconciliation

The 39C.1 proof of concept reported:

```text
641 source files - 6 exclusions + 1 synthetic increment = 636 exported files
```

The extra file was `docs/release/BETA-2-POC.md`, created only to simulate the
BETA.2 descendant commit. It is not part of the real export.

The reusable exporter against `31f51d9` produces **635 files**:

```text
641 - 6 = 635
```

When the pipeline files are part of the source commit, the count grows by the
new tracked files. The exporter report, not a fixed count, is authoritative.

## 3. Boundary gate

The gate is:

```text
scripts/release/check-distribution-boundary.py
```

It is intended to run on a filtered publication clone containing only `main` and
the authorized tags. It fails closed.

Checks:

1. refs are exactly `main` plus the authorized tags;
2. working tree is clean;
3. the distribution root equals the pinned BETA.1 root;
4. `main` has no merge commits;
5. `main` descends from the previous official main when supplied;
6. the distribution commit set does not intersect `develop`;
7. the root is not reachable from the private source;
8. every commit in the distribution history is scanned for excluded paths,
   forbidden suffixes, private keys, tokens and absolute home paths;
9. required public paths, licences and trust anchors exist;
10. Gitleaks scans all refs and commits;
11. the export report inventory, modes and SHA-256 values match the tree;
12. the official tag is annotated, uses `v<semver>` and points to `main`;
13. the manifest commit, version, source repository, source ref and build ref
    are consistent;
14. the repository has no unreachable objects and passes `git fsck --strict`.

The policy and root are trusted inputs. The promotion gate must run from a
protected checkout, not from the candidate branch, and should pin the reviewed
policy with `--expected-policy-sha256`. A candidate CI success is not an
authorization.

Example:

```bash
python3 scripts/release/check-distribution-boundary.py \
  --repo /safe/publication-clone \
  --expected-root <beta1-root-sha> \
  --tag v0.1.0-beta.1 \
  --source-repo /path/to/private/livedock \
  --source-ref develop \
  --policy ci/distribution-policy.json \
  --expected-policy-sha256 <reviewed-policy-sha256> \
  --export-report /safe/ledger/export.json \
  --manifest /safe/release-set/release-manifest.json \
  --require-state official-release \
  --expected-version 0.1.0-beta.1 \
  --public-repository vitorgfaustino/livedock \
  --gitleaks-command 'scripts/ci/check-secrets.sh history'
```

The publication gate requires `--require-state official-release`. A
`homologated-artifact` manifest is a valid input for offline installation but is
not publishable, and `--require-state` also makes the gate compare
`publication.tag` with the authorized tag.

The root and previous-main arguments are trusted inputs. They must come from the
release ledger or protected release configuration, not from the candidate.

### Official publication metadata

Promotion to `official-release` requires the authorized public repository and an
explicit channel. The version must be stable `X.Y.Z` or numbered
`X.Y.Z-beta.N`; an experimental Alpha candidate stops at
`homologated-artifact`.

```bash
python3 scripts/release/promote-release.py \
  --manifest /safe/release-set/release-manifest.json \
  --root /safe/release-set \
  --to official-release \
  --tag v0.1.0-beta.1 \
  --release-url https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.1 \
  --public-repository vitorgfaustino/livedock \
  --channel beta \
  --authorized-by <owner> \
  --authorized-at 2026-11-27T00:00:00Z \
  --confirm OFFICIAL
```

`promote-release.py` and the boundary gate apply the same rules as
`server/internal/releaseauth/bootstrap.go`: version, manifest channel,
`publication.channel`, tag, release URL, authorized repository,
`source.repository`, `source.ref`, `source.build_ref` and the RFC 3339
authorization timestamp must agree. A manifest accepted by promotion and the
gate must not be rejected by the installer for predictable metadata divergence.

## 4. Candidate promotion

The only valid promotion paths are:

- first release: create `main` at the approved BETA.1 root;
- later releases: fast-forward `main` to the approved candidate commit.

No merge commit is created. The approved candidate SHA, the commit built by CI,
the commit signed in the manifest and the commit tagged must be identical.

Candidate workflow inputs:

- `release/candidates/<version>/attempt-NN`;
- a clean tree;
- the expected SHA from the approved ledger;
- a candidate version and channel;
- the public destination repository and planned `main` ref.

The manifest distinguishes:

```json
"source": {
  "repository": "vitorgfaustino/livedock",
  "ref": "refs/heads/main",
  "build_ref": "refs/heads/release/candidates/0.1.0-beta.1/attempt-01",
  "dirty": false
}
```

`source.ref` is the intended official ref. `source.build_ref` is the actual
build input. The private repository name is recorded only in the external
ledger. The manifest must not claim that the build ran on `main`.

For distribution candidates, `assemble-candidate.sh` requires a real local
candidate ref, a matching candidate/artifact version, a matching `GITHUB_SHA`
and a clean checkout. A local invocation
derives the ref from the actual checked-out branch instead of trusting
environment variables. `create-manifest.py --require-build-ref` verifies that
the ref resolves to the commit and that the commit is HEAD. A simulated
`build_ref` is rejected.

The final official manifest is generated or finalized after promotion, so its
`source.ref` is true at signing time. Artifact bytes must not change after
homologation. If the manifest changes, it is promoted and signed again.

## 5. BETA.1 procedure

Do not execute without explicit release authorization.

1. Approve the policy, version, Android versionCode and public identity.
2. Freeze the reviewed `develop` commit and create the ledger entry.
3. Run the exporter and inspect its report.
4. Run Gitleaks, the boundary gate and the build checks.
5. Create `release/candidates/0.1.0-beta.1/attempt-01` from the approved tree.
6. Create the root commit with the BETA.1 version. Do not create `main` yet.
7. Build the unsigned candidate from that exact commit.
8. Sign the APK offline, promote the manifest and homologate.
9. Finalize and sign the official manifest.
10. Create `main` at the same commit, without merge or rewrite.
11. Create `v0.1.0-beta.1` as an annotated tag at that commit.
12. Publish only through the protected release process.
13. Synchronize only `main` and the authorized tag.
14. Run the boundary gate and post-sync audit on the public clone.

No Alpha release is published on `main`.

## 6. BETA.2 and later

1. Integrate work through a PR into `develop`.
2. Select a reviewed source tree and ledger entry.
3. Create a new immutable attempt ref from the current `main`.
4. Export and validate the tree.
5. Create one release commit, child of `main`.
6. Build the candidate from that commit.
7. Sign, promote, homologate and sign the manifest.
8. Fast-forward `main` to the approved commit.
9. Create the official tag and release.
10. Synchronize only `main` and the authorized tag.
11. Run the boundary gate and post-sync audit.

A rejected candidate keeps its ref. A retry uses a new attempt ref from `main`.
It never force-updates an attempt, never reuses a tag and never cherry-picks a
private commit.

## 7. Signing and provenance

The release chain is:

```text
distribution commit
  -> build artifacts and SBOMs
  -> signed Android APK
  -> homologation record
  -> official manifest
  -> Ed25519 manifest signature
  -> annotated tag
  -> protected release
```

Rules:

- private Android and Server keys remain offline and outside CI;
- the public Android certificate and pin remain in the tree;
- the Server public key, pin and revocation list remain in `deploy/trust`;
- no artifact is rebuilt after homologation;
- no signed manifest is modified;
- a changed manifest requires a new promotion and signature with the same
  artifact hashes;
- an official tag is immutable and points to the manifest commit.

A Git tag signature is optional and would require a separate key and trust
anchor. The manifest signature remains mandatory.

### Shared object store

The private and distribution histories share the Gitea object database. The
following are distinct:

- candidate ancestry;
- objects reachable from authorized refs;
- objects stored in the private Gitea repository;
- objects transferred to an isolated publication clone.

The gate validates the filtered clone. It does not require the private source
repository to contain no private objects. It verifies that the authorized refs
and their reachable objects do not include private history and that the bundle
sent to the destination contains only the allowed refs.

## 8. Private ledger

The ledger is outside the repository and is never exported. It records:

```text
ledger_id
source_sha
source_tree
export_policy_version
export_policy_sha256
export_report_sha256
distribution_commit
distribution_tree
tree_manifest_sha256
candidate_ref
build_run
homologation_record
manifest_sha256
approver
tag
release_url
```

The ledger is not exported automatically. A public commit may contain only a
non-sensitive trailer such as:

```text
Release-Ledger: LD-REL-2026-001
```

No private URL, path, account, token or source SHA is committed to the public
tree.

## 9. Protection

### Gitea

- `main`: no force push, no deletion, no unreviewed direct push.
- Promotion: initial creation or fast-forward only.
- `release/candidates/*`: private, protected against deletion where practical,
  and never synchronized.
- Official `v*` tags: protected against update and deletion.
- The release operator must use a named team or service account, not recurring
  administrator bypass.
- Required checks: CI, boundary gate and manifest verification.

The existing Gitea protection entries do not yet define approvals or required
checks. They must be reviewed in a later authorized configuration activity.

### GitHub

- protect `main` against force push and deletion;
- restrict who can push;
- require the release environment reviewer;
- protect `v*` tags;
- allow only the explicit main and tag refspec;
- keep candidate branches and tags out of the destination.

### Release Manager

Branch filters alone are not sufficient. The manager must publish only an
explicit branch and explicit tags, and must not copy all releases or objects.
`RELEASE-MANAGER-ACCEPTANCE-39C1.md` remains the acceptance checklist. Until it
passes, publication stays disabled and a controlled refspec remains the fallback.

The release manager must not use:

```text
git push --mirror
git push --all
git push --tags
force push
external ref deletion
```

A Beta release may be a GitHub prerelease. `prerelease` is a display attribute,
not a rejection criterion. The manifest, approval, SHA and tag determine whether
it is official.

If the manager cannot prove an explicit refspec, the controlled fallback is:

```bash
git bundle create publication.bundle refs/heads/main refs/tags/v<version>
git clone --no-hardlinks publication.bundle publication-clone
# remove the bundle remote, run the boundary gate and Gitleaks, then push only:
git push <destination> refs/heads/main:refs/heads/main refs/tags/v<version>:refs/tags/v<version>
```

The destination must reject force updates and deletion. After the push, repeat
the ref, object and secret audit on a fresh clone. Never add `--mirror`, `--all`
or `--tags`.

## 10. Post-sync audit

On a fresh clone of the destination:

```bash
git for-each-ref
git rev-list --max-parents=0 main
git rev-list --merges main
git rev-list --objects --all
git fsck --full --unreachable --no-reflogs
scripts/ci/check-secrets.sh history
python3 scripts/release/check-distribution-boundary.py ...
```

Confirm:

- only `main` and authorized tags exist;
- no private source commit is present;
- no excluded path appears in any commit;
- the tag and release point to the manifest commit;
- asset checksums and signatures are unchanged;
- no extra release or draft was published.

## 11. Current limitations

- The private and distribution histories share the Gitea object store. The
  boundary is by refs and filtered publication, not by physical storage.
- The Release Manager publishes branches only; tags and release assets are
  created through the GitHub API after the branch sync.
- Gitea protection settings were reviewed for the first `main` creation and
  restored to the recorded configuration.
- The current Gitea branch rules protect workflow files on every branch. A
  branch that changes `.gitea/workflows/**` or `.github/workflows/**` needs a
  maintainer-approved integration path; this review does not alter protections.
- Provider rights for the five generated assets remain unconfirmed.
- The six historical Gitleaks detections were classified as documentation
  placeholders; no rotation was required.
- Physical installation, service health checks and physical Android acceptance
  are recorded as homologation caveats and validated with the first production
  installation.
- BETA.1 `0.1.0-beta.1` is published; the annotated tag remains at the release
  commit while `main` may receive later documentation commits.

## 12. Validation executed

Executed on 2026-11-30 on `agents/distribution-boundary`:

| Check | Result |
|---|---|
| Go 1.26.11 tests | PASS |
| Go race tests | PASS |
| Go vet and gofmt | PASS |
| Android JVM tests | PASS |
| Android lint | PASS |
| Android debug APK | PASS, version `0.1.0-alpha.3`, VersionCode 3 |
| Android unsigned release APK | PASS, unsigned, VersionCode 3 |
| Native candidate | PASS, 37 files, profile `native` |
| Candidate manifest | `source.ref=refs/heads/main`; actual `source.build_ref` recorded |
| Candidate provenance | real branch, HEAD and commit match; simulated ref rejected |
| Clean-room sanitized build | PASS; 640 files exported, 37 candidate files, manifest commit belongs to the isolated exported repository |
| Policy tamper | rejected by the trusted policy pin |
| Stale-main candidate | rejected by the previous-main gate |
| Export | 640 files, 6 exclusions, 4 transformations, 548 relative links checked |
| Export determinism | PASS, identical tree inventory hash |
| Boundary gate | PASS |
| Distribution Gitleaks | 0 findings |
| Current source tree Gitleaks | 0 findings |
| Full source history Gitleaks | 6 findings in 4 commits and 2 paths; classification pending |
| Distribution pipeline tests | PASS, including rejected candidate, retry, bundle, merge, tag, content, asset and manifest cases |

The native candidate and the Android APKs are experimental artifacts. They are
not BETA.1, are not signed with the official identity and are not a release.

The 39D proof recorded a build ref that did not exist as a local ref. The 39E
review reproduced that provenance gap and fixed it: distribution assembly now
requires the ref to exist and resolve to HEAD; `create-manifest.py
--require-build-ref` verifies the same; a simulated ref is rejected. The
clean-room build uses the exported repository commit, not the private source
SHA.

The six historical findings remain a release gate. The distribution history is
independent, but the exported tree and the pending literal in
`docs/server/API.md` still require individual human confirmation.

## 13. Related documents

- [Release pipeline](RELEASE-PIPELINE.md)
- [Release manifest](RELEASE-MANIFEST.md)
- [GitHub publication](GITHUB-PUBLICATION.md)
- [CI/CD strategy](CI-CD-STRATEGY.md)
- [Publication privacy audit](PUBLICATION-PRIVACY-AUDIT.md)

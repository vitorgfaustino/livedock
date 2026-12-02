# Phase 00: Migration record

> **Publication note.** This is a historical migration record. Private
> hostnames, addresses, repository URLs, absolute paths and account data have
> been generalized or removed. Commit hashes and historical context are kept
> for traceability. See the
> [publication privacy audit](PUBLICATION-PRIVACY-AUDIT.md).

**Date:** 2026-11-24
**Status:** Phases 00, 00.1 and 00.2 technically approved
**Official development branch:** `develop` in self-hosted Git service
**Foundation commit:** `2587b57514b880d2ec80365327b4ca8c3da202ef`

> Historical record. This document describes the Phase 00 migration from
> HomePanel Lite to CamDeck. The product was renamed to LiveDock in Phase 07B.
> Names and commands below are preserved as historical evidence; current
> instructions are in the README and in
> [LIVEDOCK-MIGRATION.md](LIVEDOCK-MIGRATION.md).

This document records how the existing Android project was centralized in the
CamDeck monorepo, what was preserved, what was excluded and how to roll back.

## Foundation closure

Phase 00.2 established the self-hosted Git service repository as the official source.
The reviewed tree entered `develop` as one foundation commit. The previous
preparatory history remains local, including the
`archive/phase-00-original-history` reference. The Phase 03C evidence retains
its original caveats and review status. No GitHub publication took place.

The Phase 01A preflight refreshed `origin`, verified that remote HEAD points to
`develop` and confirmed that local and remote `develop` match the foundation
commit. The Android audit proceeded on `agents/phase-01a-android-audit`. The
sections below describe earlier plans and observations as historical records.

---

## 1. Initial state

### 1.1 Source project

Source directory: the original `HomePanel-Lite` prototype

| Item | State |
|---|---|
| Git repository | **None.** No `.git` directory existed at the root or in subdirectories. |
| Git history | None to preserve or import. |
| Branch | Not applicable. |
| Commit | Not applicable. |
| Working tree | Plain files on disk, no version control. |
| Stashes / tags / remotes | Not applicable. |
| Nested repositories | None found. |

Because the source had no Git history, there was no risk of importing
credentials, private data or unpublished commits from a previous repository.
There was also no source commit hash to record. Traceability is provided by the
file manifest, the preserved checksums, the original directory and the
historical reports.

### 1.2 Destination repository

Destination directory: the `camdeck` working tree

| Item | State |
|---|---|
| Git repository | Initialized, no commits |
| Branch | `main`, unborn |
| Remote | One remote named `origin` pointing to the self-hosted Git service repository |
| Remote refs | None. `git ls-remote origin` returned no refs. |
| Local branches | None with commits |
| Tags | None |
| Stashes | None |
| Tracked files | None |
| Untracked files | None |
| Existing content | Only the `.git` directory |

The destination was not assumed to be empty; it was inspected before any copy.

### 1.3 Branch decision

The repository had no valid commit or remote branch. The Phase 00 branch was
created as an orphan branch:

```bash
git checkout --orphan agents/phase-00-bootstrap-migration
```

Consequences:

- `main` remains unborn and received no commit.
- No branch protection was touched.
- `develop` does not exist yet.
- The first commit will be created only on the agent branch.

After human approval, `develop` can be created from this branch. That procedure
is described in section 9 and was not executed.

---

## 2. Migration strategy

The strategy was a reviewed file import, not a history import and not a
refactor.

1. Inspect both directories and the Git state.
2. Audit the Android project, dependencies, scripts, reports and local files.
3. Classify content into migratable, private, local-only and generated.
4. Copy only reviewed source, documentation and sanitized evidence.
5. Exclude caches, builds, local configuration, APKs and private captures.
6. Apply the minimum identity changes required for CamDeck APP.
7. Validate the build from the new location.
8. Compare the migrated source with the original.
9. Scan staged files for secrets.
10. Create a local commit on the temporary branch only.

No subtree merge, submodule, filter-branch or history rewrite was used.

---

## 3. Path mapping

| Original | New | Treatment |
|---|---|---|
| `app/` | `android/` | Gradle root moved; build files preserved |
| `app/homepanel/` | `android/app/` | Module directory renamed for monorepo convention |
| `app/gradle/`, `gradlew`, `gradlew.bat` | `android/` | Preserved |
| `app/homepanel/src/` | `android/app/src/` | Preserved, identity edits only |
| `app/README.md` | `android/README.md` | Rewritten for CamDeck |
| `app/README.md` | `docs/history/homepanel-lite/APP-README.md` | Original preserved |
| `docs/audits/*.md` | `docs/audits/*.md` | Paths preserved |
| `docs/HARDWARE.md` | `docs/history/homepanel-lite/HARDWARE.md` | Historical copy |
| `docs/ARCHITECTURE.md` | `docs/history/homepanel-lite/ARCHITECTURE.md` | Historical copy |
| `docs/ROADMAP.md` | `docs/history/homepanel-lite/ROADMAP.md` | Historical copy |
| `CHANGELOG.md` | `docs/history/homepanel-lite/CHANGELOG.md` | Historical copy |
| `reports/phase03/RELATORIO-FINAL.md` | `reports/phase03/RELATORIO-FINAL.md` | Path preserved |
| `reports/phase03/benchmarks/summary.csv` | `reports/phase03/benchmarks/summary.csv` | Preserved |
| `reports/phase03/artifacts/SHA256SUMS` | `reports/phase03/artifacts/SHA256SUMS` | Preserved without APK |
| `scripts/audit/` | `scripts/audit/` | Preserved |
| `scripts/optimization/` | `scripts/optimization/` | Preserved |
| `scripts/rollback/` | `scripts/rollback/` | Preserved |
| `scripts/build/build-apk.sh` | `scripts/build/build-apk.sh` | Adapted to monorepo paths and environment variables |
| `scripts/build/install-apk.sh` | `scripts/install/install-apk.sh` | Adapted; requires an explicit APK argument |

---

## 4. Files migrated

### 4.1 Android

- Gradle Wrapper 8.7, scripts and properties.
- Root `build.gradle.kts` and `settings.gradle.kts`.
- Application module `android/app/` with all Kotlin sources, manifest, layouts,
  strings, colors, themes and launcher vector.
- `proguard-rules.pro`.
- `android/README.md` rewritten.

Changed files in the application:

| File | Change |
|---|---|
| `settings.gradle.kts` | Root project renamed to `CamDeckApp`; module renamed to `:app` |
| `res/values/strings.xml` | `app_name` changed to `CamDeck APP` |
| `res/values/themes.xml` | Theme names changed to `Theme.CamDeckApp*` |
| `AndroidManifest.xml` | Theme references updated |
| `MainActivity.kt` | Log tag and startup banner changed; legacy preferences name kept |
| `MultiActivity.kt` | Log tag changed |
| `CredentialStore.kt` | Comment added; legacy preference and Keystore alias kept |

No business logic, watchdog constant, player configuration, encryption routine,
layout or dependency version was changed.

A recursive diff between the original `app/homepanel/src` and the migrated
`android/app/src` shows only the changes above.

### 4.2 Documentation

New or rewritten:

- `README.md`, `README.pt-BR.md`;
- `CHANGELOG.md`, `ROADMAP.md`, `SECURITY.md`, `CONTRIBUTING.md`;
- `AGENTS.md`, `AI-START.md`;
- `docs/architecture/PROJECT-SPECIFICATION.md`;
- `docs/android/CURRENT-STATUS.md`;
- `docs/development/BUILD-ANDROID.md`;
- `docs/development/PHASE-00-MIGRATION.md`;
- `docs/security/PHASE-00-SECURITY-REVIEW.md`;
- indexes for audits, history and reports.

Preserved historical reports:

- all `FASE-*.md` files under `docs/audits/`;
- `RELATORIO-FINAL.md`, benchmark summaries and `STREAMS-BLOCKED.md` under
  `reports/`;
- the pre-monorepo architecture, hardware, roadmap and app README under
  `docs/history/homepanel-lite/`.

### 4.3 Scripts

- `scripts/build/build-apk.sh`: uses `android/`, `:app:assemble*`, environment
  JDK/SDK discovery, outputs to `artifacts/` and prints size and SHA-256.
- `scripts/install/install-apk.sh`: requires an explicit APK path and never
  selects one automatically.
- Historical audit, optimization and rollback scripts preserved with a warning
  that they target the reference Android tablet and require authorization.

### 4.4 Reports and evidence

Versioned, sanitized:

- baseline summaries and sanitization procedure;
- Phase 02 change record and benchmark summary;
- Phase 03C final report, benchmark summary, blocker record and artifact hash.

### 4.5 License and notices

- `LICENSE`: Apache License 2.0 full text.
- `NOTICE`: third-party component list and pending legal items.

---

## 5. Files excluded

| Path or pattern | Category | Reason |
|---|---|---|
| `app/.gradle/` | Generated cache | Machine-specific, reproducible |
| `app/homepanel/build/` | Build output | Generated, large, contains APKs and intermediates |
| `app/local.properties` | Local configuration | Machine-specific SDK path |
| `reports/baseline/raw/` | Private evidence | Raw device dumps; may contain device-specific data and package details |
| `reports/phase02/logs/` | Private evidence | Build/device logs |
| `reports/phase02/pre-state/` | Private evidence | Device snapshot before changes |
| `reports/phase02/tests/` | Private evidence | Post-change device snapshots |
| `reports/phase03/logs/` | Private evidence | Build and soak logs |
| `reports/phase03/screens/` | Private evidence | Camera imagery and app screenshots |
| `reports/phase03/benchmarks/<scenario>/` | Raw evidence | Large per-sample captures; the summary is versioned |
| `reports/**/artifacts/*.apk` | Generated artifact | Binary build output; must not enter Git |
| `reports/phase03/endpoints.local` | Local secret | May contain real RTSP endpoints |
| `*.jks`, `*.keystore`, `*.p12` | Secret | Signing material |
| `.env`, `private/` | Secret | Local configuration and private evidence |

All excluded content remains in the original project directory or, for APKs, in
the local `artifacts/` directory. Nothing was deleted.

---

## 6. Identity changes

| Item | Before | After | Changed? |
|---|---|---|---|
| Visible name | HomePanel Lite | CamDeck APP | Yes |
| applicationId | `net.homepanellite.app` | `net.homepanellite.app` | No |
| namespace | `net.homepanellite.app` | `net.homepanellite.app` | No |
| versionName | `0.1.0-alpha.2` | `0.1.0-alpha.2` | No |
| versionCode | 2 | 2 | No |
| Signing | Android debug key | Android debug key | No |
| Theme names | `Theme.HomePanelLite*` | `Theme.CamDeckApp*` | Yes, internal only |
| Log tag | `HomePanelLite` | `CamDeckApp` | Yes, internal only |
| Preferences | `homepanel`, `homepanel_credentials` | Unchanged | No |
| Keystore alias | `homepanel_rtsp_credentials` | Unchanged | No |
| Launcher icon | Generic play icon | Unchanged | No |
| Module directory | `homepanel` | `app` | Yes, build path only |
| Gradle root name | `HomePanelLite` | `CamDeckApp` | Yes, build identity only |

The version found in the project was `0.1.0-alpha.2`, not `0.1.0-alpha.1` as
stated in the activity brief. The project value was treated as authoritative.

A definitive applicationId, signing key and brand icon require owner approval.
No new key was generated and no identifier was changed.

---

## 7. Build and verification

Environment:

- macOS 26.6.2, arm64;
- OpenJDK 17.0.21.1;
- Android SDK Platform 34 and Build-Tools 34.0.0;
- Gradle Wrapper 8.7;
- Android Gradle Plugin 8.5.2;
- Kotlin 1.9.24.

| Check | Command | Result |
|---|---|---|
| Debug build | `scripts/build/build-apk.sh debug` | Success |
| Release-test build | `scripts/build/build-apk.sh release` | Success |
| Lint | `./gradlew :app:lintDebug` | Success, 0 errors, 74 warnings |
| Unit tests | `./gradlew :app:testDebugUnitTest` | `NO-SOURCE`; no tests exist |
| Wrapper | `./gradlew --version` | Gradle 8.7, JVM 17.0.21.1 |
| Manifest identity | `aapt dump badging` | Package and version preserved; label CamDeck APP |
| Signature | `apksigner verify --print-certs` | Same Android Debug certificate as historical APK |
| Source diff | `diff -ru` | Only the seven intended identity edits |

New artifacts:

| Variant | Bytes | SHA-256 |
|---|---:|---|
| debug | 13,045,968 | `ba6705b97a66fe41116c13be4307b7d0ceb70ebf2da4da883ed4aa27f47d2979` |
| release-test | 1,576,121 | `510c6acdf1a4767c76088e8aeeded0bbdbc59f020ef68254e0ccf2d9b33577c6` |

Historical release-test was 1,576,133 bytes. The new one is 12 bytes smaller.
The checksum differs, as expected after changing the build root, module name and
label. No binary equality was required.

No APK was installed, no device was modified and no benchmark was run.

---

## 8. Traceability

- Source history: none.
- Source branch: none.
- Source commit: none.
- Source state: the original prototype files were preserved.
- Historical APK hashes and signatures: recorded in
  `docs/android/CURRENT-STATUS.md`.
- Source file hashes: `docs/development/phase-00-source-manifest.sha256`,
  computed after migration from the untouched original directory.
- Migrated file hashes: `docs/development/phase-00-manifest.sha256`.
- Historical reports: `docs/audits/` and `reports/`.
- Identity diff: section 4.1 and this document's commit.

The project did not have a Git history to preserve. The original directory
remains the authoritative recovery copy until the migration is approved.

---

## 9. Publishing the branch and establishing `develop`

This section records the original proposal. Phase 00.2 used the reviewed
single-commit foundation described above.

### 9.1 Preconditions

1. Phase 00.1 reviewed and approved.
2. Decision recorded on the public author identity. The existing commits currently
   use the identity configured in the global Git configuration, with a corporate
   e-mail address. If that address must not be public, rewrite the author and
   committer metadata before the first push, with explicit authorization.
3. Confirm that the remote still has no refs:

   ```bash
   git ls-remote --heads origin
   ```

4. Confirm a clean working tree and the approved HEAD:

   ```bash
   git status --short --branch
   git rev-parse HEAD
   ```

5. Confirm that the remote default branch is still unresolved. In the current
   empty repository, `git remote show origin` reports `HEAD branch: (unknown)`
   and `git ls-remote --symref origin HEAD` returns nothing. The local
   `init.defaultBranch=main` setting does not configure the Gitea repository.

#### 9.1.1 Public author identity

All existing commits use the identity from the global Git configuration,
including a corporate e-mail address. For an open source history, prefer:

- a project-owned address on a controlled domain, for example
  `CamDeck Maintainers <maintainers@<project-domain>>`; or
- a GitHub noreply address associated with the maintainer account.

Do not use a corporate or personal address unless the owner intentionally wants
it published. Configure the chosen identity only in this repository:

```bash
git config --local user.name "CamDeck Maintainers"
git config --local user.email "<public-address>"
```

This changes future commits only. The existing commits retain the old
metadata. If that metadata must not be public, choose one of these paths with
explicit authorization:

- **Clean single-commit branch, recommended for a foundation branch:** create an
  orphan branch from the approved tree, commit once with the public identity and
  keep the old branch locally as evidence.

  ```bash
  git switch --orphan agents/phase-00-bootstrap-migration-public
  git add -A
  git commit -m "chore: bootstrap CamDeck monorepo and migrate Android prototype"
  git diff --stat agents/phase-00-bootstrap-migration..HEAD
  git status --short --branch
  ```

  The diff must be empty; only the history metadata changes. Use the new branch
  name in the push command.

- **Preserve the commit sequence:** use an authorized history rewrite tool to
  replace author and committer name and e-mail while preserving dates and
  content. `git-filter-repo` is not installed on this machine; installing it
  requires authorization. Do not rewrite without a verified bundle and owner
  approval.

Do not change the global Git configuration. Do not delete the old branch.

### 9.2 Publish the temporary branch

```bash
git push -u origin agents/phase-00-bootstrap-migration
```

Then verify what the server received:

```bash
git ls-remote --heads origin
git branch -vv
```

If the push is rejected, stop. Do not force push, do not switch to `main`, and
do not change branch protection. The possible causes are missing write
permission, a server-side hook, or an organization policy. They require owner
action.

A first push to a branch other than `main` is valid in Git and normally accepted
by Gitea when the user has write permission. This cannot be proven without an
actual push, because the remote has no refs to inspect and write permission is
not exposed by `git ls-remote`.

### 9.3 Create `develop` from the approved commit

Only after the temporary branch is published and verified:

```bash
git branch develop agents/phase-00-bootstrap-migration
git switch develop
git push -u origin develop
git branch -vv
```

`develop` must point to the same reviewed commit. Do not create it from an
unreviewed local change.

### 9.4 Gitea settings, performed by a human

- Set the repository default branch to `develop` while `main` has no commit.
  This is a repository setting, not a Git command. Do not change it from an
  agent session.
- Protect `main` and `beta` when those branches are created.
- Leave `agents/*` usable for temporary work.
- Do not create `main` artificially and do not commit directly to `main` or
  `beta`.

### 9.5 Blockers

- Unknown write permission on the Gitea remote.
- Unknown server-side push rules for a repository without any branch.
- Pending decision on the public author identity.

None of these blockers was bypassed. No push was attempted.

---

## 10. Rollback

### 10.1 Corrected premise

The earlier version of this procedure assumed that `git switch main` could
return the repository to its initial state. That premise is false: `main` is an
unborn branch with no commit, so `git switch main` fails. The repository cannot
be rolled back by switching to a non-existent branch.

No destructive Git command is required for rollback. The original project is
preserved and the temporary branch is local.

### 10.2 Create and verify a backup bundle

```bash
git bundle create ~/camdeck-phase-00-backup.bundle --all
git bundle verify ~/camdeck-phase-00-backup.bundle
```

The bundle must report a complete history and the expected refs. In the Phase
00.1 validation it contained two refs:

```text
refs/heads/agents/phase-00-bootstrap-migration
HEAD
```

### 10.3 Validate recovery in an independent directory

```bash
git clone ~/camdeck-phase-00-backup.bundle ~/camdeck-phase-00-recovery
cd ~/camdeck-phase-00-recovery
git log --oneline
git status --short --branch
git rev-parse HEAD
git rev-parse HEAD^{tree}
```

The recovered HEAD must match the approved HEAD and the tree hash must match the
source repository. In the Phase 00.1 validation:

- `git bundle verify`: okay;
- the bundle reported a complete history and the expected branch ref;
- the recovered HEAD and tree hash matched the source repository at the time of
  the validation;
- all commits in the validated branch were present;
- the fresh clone had no unreachable objects and a clean working tree.

The exact HEAD changes whenever a new commit is added. Re-run the commands above
after any additional commit and compare the values at that moment.

The original repository was not modified by this validation.

### 10.4 Abandon the migration before publication

There is no need to delete files, run `git clean` or reset the branch. The
remote is still empty and the original project is intact. Either keep the branch
as a local record or work from the recovery clone.

If an empty repository is required at the official path, create a separate
clone rather than deleting the current directory:

```bash
git clone "$CAMDECK_ORIGIN" "$CAMDECK_RECOVERY_DIR"
```

The remote has no refs, so this clone is empty. Do not overwrite or delete the
existing directory unless the owner explicitly approves a filesystem-level
operation after verifying the bundle.

### 10.5 Revert a committed change

After `develop` exists:

```bash
git log --oneline
git revert <commit>
```

Use `git revert`, never `git reset` or force push on a shared branch.

### 10.6 Restore the Android project

The original `HomePanel-Lite` directory is the recovery copy for the
application.

### 10.7 Restore the previous app build

The historical release-test APK remains in the original prototype's
`reports/phase03/artifacts/` directory with SHA-256
`8feabf110fa6c67c28fd242e5d9d423eb24c8f0c155cf99983c97797cb0e7e71`.
It was not altered.

---

## 11. Decisions and pending items

Decisions made in Phase 00:

- reviewed copy instead of history import, because no history existed;
- module directory renamed to `app`, with build validation;
- visible name changed, technical installation identity preserved;
- legacy preference names and Keystore alias preserved;
- no APK, build output or private evidence versioned;
- no server, web or deployment placeholders created.

Pending approval:

- applicationId migration;
- production signing key;
- final brand icon;
- Privacy Mode specification;
- M3U format and authentication;
- public publication strategy, including author and committer identity policy.

---

## 12. Phase 00.1 review

**Date:** 2026-11-24
**Scope:** final review of the five local commits, rollback correction,
documentation scope and integration preparation.
**Publication:** none.

### 12.1 History audit

All commits in the branch, including the five original Phase 00 commits and the
Phase 00.1 follow-up commits, and every reachable blob were inspected, not only
the current index. The audit covered credentials, tokens, private keys, real RTSP
URLs, private IPv4 addresses, private domains, device identifiers, absolute
machine paths, personal data, binary files and private evidence.

Results:

- no credential, token, private key or keystore;
- no real RTSP URL with embedded credentials;
- no private IPv4 address, MAC address or device serial;
- no private domain or local hostname;
- no path containing the developer's user directory in any commit;
- the only absolute toolchain path is the common Homebrew location
  `/opt/homebrew`, not a personal path;
- the only binary file is the Gradle Wrapper JAR, identical to the source
  project;
- no APK, raw dump, log, screenshot or endpoint file in any commit;
- no personal data in commit messages;
- no GPG signature, tag or note.

The author and committer of all commits use the identity configured in the
global Git configuration, including a corporate e-mail address. This is the only
personal metadata found. It remains pending because history rewriting requires
explicit authorization.

Twelve dangling blobs exist in the local object database from files that were
edited before the first commit. They are unreachable, are not transferred by a
push or a normal clone, and are not part of the published history. They were not
pruned. A targeted `git gc --prune=now` may be approved later if local hygiene is
required.

### 12.2 Fresh-clone integrity

A fresh clone initially showed `android/gradlew.bat` as modified because the
committed blob contained CRLF while `.gitattributes` requested CRLF
normalization. The blob was renormalized to LF in the index while the working
tree remains CRLF. A second clone was clean. This change is recorded in a
dedicated commit and does not alter the file content or the app behavior.

### 12.3 Rollback validation

The revised rollback procedure was validated with a Git bundle, a
`git bundle verify` check and a recovery clone in an independent directory. The
recovered HEAD and tree matched the source repository. No destructive command
was executed.

### 12.4 Documentation review

The master specification was checked against the MVP scope. Docker and native
installation, GHCR, GitHub Releases, M3U, Android TV, Privacy Mode, managed and
standalone modes, security and privacy are recorded. Missing distribution
details were added. The absence of unit tests is registered as technical debt
for Phase 01.

### 12.5 Status at the end of Phase 00.1

Phase 00.1 completed the documentation and repository corrections. The decision
on the integration method was deferred to Phase 00.2, which subsequently
established the single-commit foundation in self-hosted Git service.

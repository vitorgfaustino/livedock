# Phase 00 security review

**Scope:** files staged for the CamDeck monorepo foundation
**Date:** 2026-11-24
**Method:** local pattern inspection with `git grep --cached`; no external
scanner, service or upload
**Result:** no credentials, private keys, keystores, private IPs, private
domains, MAC addresses or device serial numbers were found in the staged files

This is a targeted pre-publication review, not a complete security audit.

---

## 1. Files in scope

The review covered every file staged for the first commit on the
`agents/phase-00-bootstrap-migration` branch:

- Android source, resources, Gradle configuration and wrapper;
- repository documentation;
- historical audit reports;
- sanitized reports and benchmark CSV files;
- build, audit, optimization and rollback scripts.

Only one binary file is tracked: `android/gradle/wrapper/gradle-wrapper.jar`
(43,453 bytes, SHA-256
`cb0da6751c2b753a16ac168bb354870ebb1e162e9083f116729cec9c781156b8`).
It is the standard Gradle 8.7 wrapper JAR preserved from the original project.

---

## 2. Patterns searched

| Category | Pattern |
|---|---|
| Private IPv4 | `10.0.0.0/8`, `192.168.0.0/16`, `172.16.0.0/12` |
| RTSP credentials in URL | URL containing a userinfo component with a password |
| Private keys | `BEGIN RSA/OPENSSH/EC/PGP PRIVATE KEY` |
| Cloud tokens | AWS access key, GitHub token, GitLab token patterns |
| MAC addresses | six hexadecimal octets |
| Device serials | `serial=`, `serialno`, `ro.serialno` |
| E-mail addresses | generic address pattern |
| Private domains and suffixes | self-hosted Git service domain, `.local`, `.lan` |
| Local machine paths | user home path and hostname |
| Credential assignments | `password=`, `senha=`, `secret=`, `token=`, `api_key=` |

Commands were run against the Git index, not only the working tree.

---

## 3. Results

### 3.1 No findings

- No camera URL with userinfo.
- No private IPv4 address.
- No private key or keystore.
- No cloud or repository token.
- No MAC address.
- No device serial number.
- No private domain or hostname.
- No e-mail address.
- No `.env` file.
- No APK or AAB in the index.
- No `local.properties` in the index.
- No build or Gradle cache directory in the index.

The only RTSP URLs in the repository are:

- `rtsp://servidor:8554/stream`, a placeholder in a string resource;
- `rtsp://127.0.0.1:8554/...`, a loopback example in historical reports;
- `rtsp://HOST:8554/CAMERA_*`, placeholders in `endpoints.example`.

### 3.2 Findings corrected during the review

Absolute paths containing the developer's home directory appeared in
`AGENTS.md`, `AI-START.md` and `reports/README.md`. They were replaced with
`$HOME/livedock-legacy`, `$HOME/src/livedock-legacy` or a relative path. No
credential was involved; the change avoids publishing machine-specific
information.

The generic e-mail pattern produced one false positive:
`this@MainActivity` in Kotlin code.

### 3.3 Files excluded from versioning

The following were intentionally left in the original project directory:

- `app/local.properties`;
- `app/.gradle/`;
- `app/homepanel/build/` and all build outputs;
- APKs and checksum sidecars for compiled APKs;
- `reports/baseline/raw/`;
- `reports/phase02/logs/`, `pre-state/` and `tests/`;
- `reports/phase03/logs/`, `screens/` and full benchmark directories;
- `reports/phase03/endpoints.local` if present.

Reasons include machine-specific data, private device snapshots, camera
imagery, credentials, large generated artifacts and reproducibility.

### 3.4 Repository rules

`.gitignore` covers:

- `local.properties`, `.env` files, keystores, private keys;
- APKs, AABs, dex files, build directories and Gradle caches;
- IDE and macOS files;
- private evidence directories, raw captures, logs, screenshots, pre-state and
  tests;
- backup and dump files;
- the `artifacts/` output directory.

Ignore rules do not remove content from Git history. The repository has no
history before this Phase 00 commit, so no historical purge is required.

---

## 4. Remaining risks

| Risk | Severity | Note |
|---|---|---|
| Release-test APK signed with the Android debug key | High for distribution | Acceptable only for local testing; production signing is pending |
| RTSP cleartext traffic enabled | Medium | Local network only; RTSPS not homologated |
| No authentication validation end to end | Medium | Real RTSP authentication was not exercised |
| Vendor firmware without security updates | Medium | Device limitation; outside repository control |
| Lint warnings | Low | 0 errors, 74 warnings; mostly internationalization and text sizing |
| Dependencies not CVE-audited | Medium | Versions are pinned; no CVE review performed |
| Author and committer e-mail in commit metadata | Medium for public release | Corporate address is not exposed remotely yet; rewrite requires approval |
| Dangling local blobs with pre-fix documents | Low | Unreachable, not transferred by push or clone; not pruned |
| Camera evidence remains outside the repo | Low | Stored locally; must not be published accidentally |

The app requests only `INTERNET` and `ACCESS_NETWORK_STATE` (the latter added by
Media3). It does not request camera, microphone, location, contacts or external
storage.

---

## 5. History audit (Phase 00.1)

The Phase 00.1 review inspected all commits in the branch, including the five
original Phase 00 commits and the Phase 00.1 follow-up commits, not only the
current index. Every reachable tree was scanned for credentials, tokens, private
keys, real RTSP URLs, private IPv4 addresses, private domains, MAC addresses,
device serials, absolute machine paths, personal data and private evidence.

Results:

- no credential, token, private key or keystore;
- no real RTSP URL with embedded credentials;
- no private IPv4 address, MAC address or device serial;
- no private domain or local hostname;
- no path containing the developer's user directory in any commit;
- no APK, raw dump, log, screenshot or endpoint file in any commit;
- no personal data in commit messages;
- no GPG signature, tag or note;
- the only binary is the Gradle Wrapper JAR, identical to the source project;
- the only absolute toolchain path is `/opt/homebrew`, which is a common
  Homebrew location and not a personal path.

The author and committer of all commits use the identity configured in the
global Git configuration, including a corporate e-mail address. This is the only
personal metadata found. It was not changed and the history was not rewritten,
because that requires explicit authorization.

Twelve dangling blobs remain in the local object database from documents edited
before the first commit. They are unreachable and are not transferred by a push
or a normal clone. They were not pruned.

A fresh clone initially showed `android/gradlew.bat` as modified because the
committed blob contained CRLF while `.gitattributes` requested CRLF
normalization. The blob was renormalized to LF in the index while the working
tree remains CRLF. A second clone was clean. The file content and application
behavior were not changed.

No push was executed.

---

## 6. Dependency license check

The Gradle module metadata checked locally declares Apache License 2.0 for:

- AndroidX Media3 1.4.1 (`media3-exoplayer`, `media3-exoplayer-rtsp` and their
  Media3 modules);
- AndroidX Core KTX 1.13.1 and AndroidX Core 1.13.1;
- Kotlin standard library 1.9.24.

AndroidX AppCompat 1.7.0 and the Gradle Wrapper 8.7 use the same license. No
third-party source code was imported into the migrated Android source. The
launcher icon provenance still requires confirmation.

This check used dependency metadata and project inspection. It is not a legal
license audit and does not replace review before public distribution.

---

## 7. Recommendation

Before any public release:

1. Generate a production signing key in a controlled environment.
2. Re-run a secret scan on the complete Git history, not only the index.
3. Perform a dependency vulnerability review.
4. Validate RTSP authentication and RTSPS.
5. Review every screenshot and report manually before publication.
6. Confirm the copyright holder and trademark position.
7. Add CI checks for secret scanning and dependency review when the CI phase is
   authorized.

No external scanner was installed or used during Phase 00.

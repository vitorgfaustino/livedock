# AGENTS.md: mandatory rules for contributors and AI agents

This document applies to every human or AI agent working on LiveDock. Phase,
security and Git rules take precedence over style or productivity preferences.

LiveDock is an open source project. Do not assume access to the maintainer's
private infrastructure, accounts, cameras, signing keys, CI runners or artifact
storage. The public repository must remain buildable, testable and
understandable with the documented tools alone.

## 1. Scope of work

1. Work only in the LiveDock repository and its documented build paths. Do not
   develop in archived copies or historic checkouts.
2. Do not advance a phase or implement future functionality without explicit
   maintainer approval. The public roadmap is not an implementation
   authorization.
3. Do not create fictional backend, frontend, Dockerfile, workflow or
   placeholder component to fill a directory.
4. Preserve the product and technical identity: Go module, binary names,
   systemd unit names, account, directories, `LIVEDOCK_*` variables, cookies,
   API header, `livedock-*` gateway paths, Android `applicationId`/namespace
   `app.livedock.android`, database, preferences, Keystore aliases and Android
   AAD strings. Do not rename them without an approved migration.
5. The historical package `net.homepanellite.app` and its data are isolated
   compatibility boundaries. Do not import, decrypt or migrate its local data.
   Legacy read-only Server AAD, historical cookie names in log sanitization and
   the old snapshot-key cleanup remain documented compatibility exceptions.
6. Do not reintroduce `homepanel` or `camdeck` identifiers into the active
   Android app. Historic names may appear only in historical evidence and
   documented compatibility boundaries.

## 2. Git workflow

Permanent branches:

- `main`: stable releases.
- `beta`: experimental releases.
- `develop`: integration branch and default.

`main` and `beta` are created only when a stable or beta release is approved.
Temporary branches:

- `feature/*`: features.
- `fix/*`: fixes.
- `docs/*`: documentation.
- `agents/*`: agent-assisted work.

Flow:

```text
temporary branch -> review -> develop -> release approval -> beta/main -> publication
```

`main` is an independent distribution history. It does not descend from
`develop`. Official Beta candidates use immutable
`release/candidates/<version>/attempt-NN` refs derived from `main`; the approved
commit is promoted by initial creation or fast-forward. Never merge `develop`
into `main`, never cherry-pick private history into it and never force-push a
candidate or tag. The full procedure is in
`docs/development/DISTRIBUTION-ARCHITECTURE.md`.

Rules:

1. Never commit or push directly to `main` or `beta`.
2. Never merge into `develop` without human review.
3. Never alter or disable branch protection.
4. Never force push, reset shared history, destructively clean a worktree or
   rebase shared history.
5. Never delete branches without approval.
6. Never change remotes without approval.
7. Never merge automatically.
8. Never publish to GitHub, create a release or push a container image without
   explicit release authorization.
9. Local commits on a temporary branch are allowed after validation.
10. Before changing anything, inspect repository state, remotes, branches,
    tracked and untracked changes, stashes, unpushed commits, tags, ignored
    files and the destination content. Do not assume a destination is empty.

## 3. Security and secrets

1. Treat every versioned file as potentially public.
2. Never expose credentials, tokens, private keys, keystores, passwords, serial
   numbers, MAC addresses, Wi-Fi SSIDs, private IP addresses, private domains,
   camera names or personal data.
3. Never version `local.properties`, real `.env` files, keystores, APKs, dumps,
   private logs or environment-specific evidence.
4. If a secret is found: do not display the value, do not add it to Git,
   preserve the original for the maintainer, record the file and risk, and stop
   any import of compromised history.
5. Do not install global tools without approval.
6. Do not send project content to external scanners or services without
   approval.
7. Configuration examples use placeholders and reserved documentation domains
   such as `example.com`.
8. `.gitignore` does not remove content already present in Git history.
9. Use synthetic fixtures for camera URLs, credentials and device data.

## 4. Architecture and dependencies

1. LiveDock Server is the control plane. MediaMTX is the video plane.
2. Do not fork MediaMTX. Do not implement a video engine, NVR, recording,
   transcoding, object detection or facial recognition.
3. Keep dependencies minimal. Justify every new dependency in writing and
   update the dependency inventory.
4. Prefer libraries already present and preserve the Gradle Wrapper and pinned
   versions unless a validated correction requires a change.
5. Do not introduce FFmpeg, software decoding or transcoding without an
   approved architecture decision.
6. Do not reimplement watchdog, reconnection, encryption or release
   verification without evidence of a regression.
7. Record relevant architectural decisions in `docs/architecture/`.
8. Preserve rollback capability in every change.

## 5. Build and tests

1. Use JDK 17 and the repository Gradle Wrapper for Android.
2. Use Go `1.26.11` for the Server and the pinned tool versions in
   `ci/tool-versions.env`.
3. Validate the build path after any structural change.
4. Run the existing tests, `go vet`, `gofmt`, Android lint and the debug build.
5. Do not install an APK on a device, run hardware benchmarks or change a test
   device without authorization for that activity.
6. Do not use production credentials in builds or tests.
7. If a release key is unavailable, record the limitation. Do not generate a
   new signing identity automatically.
8. Do not add compiled artifacts to Git.
9. Do not interpret a checksum difference as a regression without comparing
   functionality, configuration, dependencies, identity and size.

## 6. Documentation and honesty

1. Do not invent results, measurements, releases, homologation or security
   audits.
2. Do not hide failed tests, caveats or blockers.
3. Distinguish historical evidence from results executed in the current
   activity.
4. Preserve units and original values. Changes require justification.
5. Record migrated, removed and excluded files and the reason.
6. Update `CHANGELOG.md`, `ROADMAP.md` and the technical status when a phase
   requires it.
7. Use `.env.example` or placeholders in public documentation.
8. English is the primary language for public technical documentation. Keep
   the Portuguese README and the fundamental security, installation and
   recovery documents in sync.
9. Do not put site-specific runbooks, private hostnames, addresses or
   credentials in this repository.

## 7. Release and signing boundaries

1. Release signing is an offline maintainer operation. Do not access private
   keys, keystores, password managers or backups unless the maintainer
   explicitly authorizes that exact action.
2. Contributors do not need the official Android key or Server Ed25519 key to
   build, test or fork the project.
3. Candidate artifacts are untrusted until the maintainer signs and
   homologates them.
4. Do not publish debug or unsigned APKs as official artifacts.
5. Do not create tags, GitHub Releases, GHCR images or package registry entries
   without explicit authorization.
6. Do not mask a failed Docker or signing step as success. Distinguish native
   and Docker-inclusive manifests.

## 8. Prohibited infrastructure changes

Do not modify, without specific authorization:

- third-party cameras, NVRs, Frigate, go2rtc or MediaMTX installations;
- firewalls, network segments, DNS, reverse proxies or VPNs;
- virtualization hosts, containers or production servers;
- CI runners, branch protections or repository settings;
- the maintainer's signing station, password manager or backups.

The public project must not require any specific home-lab product, service or
topology. `livedock-dev` and `livedock` are documentation examples, not
mandatory installation names.

## 9. Activity closure

Every activity ends with:

- final Git state: branch, HEAD, commits, modified, staged and untracked files;
- tests executed, with command, result and evidence;
- risks, pending items and decisions requiring approval;
- rollback procedure;
- explicit final state: complete, complete with caveats or blocked.

Do not push, open a merge or start the next phase without authorization.

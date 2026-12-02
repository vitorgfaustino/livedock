# Alpha.3E.2: native lifecycle validation

## Baseline and disposition

Physical validation of Alpha.3E.2 on AMD64 DEV is complete. The final review
closed the restore-recovery gap, repeated the affected restore scenarios and
submitted the branch for pull-request CI; the merge awaits explicit human
authorization. BETA.1 remains unapproved. The physical closure focused on
divergent restore and published APK preservation; it did not repeat A–W.

The base is `f10bc90cf6130cb6bf828a0abc6d504db2839b82`, PR #10. After
`git fetch --prune`, local `develop` and `origin/develop` were identical and
the worktree was clean. The maintainer confirmed that post-merge CI run 168
passed 6/6 jobs and waived an authenticated query. That is maintainer-provided
evidence, not an independent CI observation.

The authorized AMD64 DEV instance ran `0.1.0-alpha.3.13-alpha3e1`. The
effective Server unit used a direct link to that executable; it did not use
`current`, which still pointed to `0.1.0-alpha.3.10-alpha3d1`. The installed
Server, watchdog and MediaMTX matched the Alpha.3E.1 hashes. The SQLite
baseline was schema 9, with integrity `ok`, no foreign-key errors, one user,
five devices, two cameras, no published APK references and no pending
revocations.

Before correcting `current`, the operator stopped writers and verified a
root-only checkpoint containing a SQLite Backup API copy, the master key,
configuration, APK storage, watchdog state, effective units, links and live
binaries. The 84,193,280-byte allocated checkpoint stayed on DEV. Only the
stale pointer changed before signed adoption. The legacy `.13` was unsigned
and remains outside the signed rollback chain.

DEV state at the end of the first physical round: `.26` active, `.25`
retained as the signed rollback target,
and no deployment or restore-review hold. The running Server, watchdog and
MediaMTX executables matched the signed inventory. All four service/path
units were active. After removing the three viewer fixtures, the original
users, camera permissions, camera and origin rows, device enrollment and
revocation fields, and APK history matched the legacy checkpoint. SQLite
integrity and foreign keys passed; pending revocations and APK references
were both zero. The temporary staging and fixtures were removed; the
verified checkpoints and the public DEV trust stayed on the host.

Final DEV state after review: `.32` active and `.31` retained under the
current DEV trust as the signed rollback target. The legitimate master key,
Server and MediaMTX configuration, authorization records and APK history
matched the initial checkpoint. SQLite schema 9 passed integrity and
foreign-key checks, Server and supervision were active, and the watchdog
was clear with zero pending revocations. The authorized reader received RTP
and the revoked reader got 401 after the legitimate data set returned. The
test identities, private keys, APK data, namespace, failing injection and
staging were removed; no journal or restore hold remained. The final verified
checkpoint is `checkpoint.ZgMPBQ3h`.

## Design and changes

| Before | Alpha.3E.2 |
|---|---|
| Native bundle omitted the watchdog. | Both architectures include Server, the watchdog, pinned MediaMTX 1.21.4, service accounts, units, fixed helper, apply path, guards, tmpfiles, logrotate, documentation, licenses and SBOM. |
| The wrapper re-opened the original archive after verification. | A trusted bootstrap creates private staging. The verifier authenticates the manifest before copying the selected payload with signed limits, validates its SHA-256 and size, then extracts the staged copy. The exact inventory is checked, including file modes and ELF target. No unsigned activation. |
| Rollback copied a previous database and configuration. | Rollback re-verifies the prior signed slot using current trust and keeps the current database and watchdog state. Data restore is a separate operation with a persistent offline review gate when continuity is uncertain. |
| Health was based on service activity. | Activation checks configuration, Server, SQLite/schema/foreign keys, encrypted sources, APK references, fresh watchdog status for the current PID, apply path and, if clear, a loopback-only authenticated Control API. |
| SQLite and APK files were copied as separate concerns. | The checkpoint stops writers, consolidates WAL via SQLite and jointly verifies database, APKs, keys, config, retained release reference, permissions and watchdog files. |
| A restore could leave no native recovery path if interrupted before its checkpoint. | Every restore records a verified safety checkpoint and its manifest hash before the journal or any data swap. `verified` and `offline-review` journals both recover to that checkpoint. |

The root gate for interrupted deployment is evaluated at systemd startup. An
explicit recovery retries a retained signed target or its compatible prior
release; it never restores an old database. For older checkpoints, prior
data stays on the host and Server plus media stay blocked until offline
review. The artifact trust store is outside backup/restore. No migrations
from existing schemas other than 9 are attempted.

The local interface is `livedock-update check|install|rollback|recover` and
`livedock-backup create|verify|restore|apk-diagnose|apk-quarantine`. First
install starts from independently obtained `install-release.sh`, its sibling
library and the verifier. See [operations](../administration/NATIVE-LIFECYCLE.md)
([Português](../administration/NATIVE-LIFECYCLE.pt-BR.md)).

## Evidence categories

- Automated: schema and checkpoint tests use synthetic keys, cameras and
  roles. No credentials, backups or data came from DEV.
- Linux integration: Debian 13 systemd in an isolated network namespace on a
  local container, with synthetic artifact promotion records and disposable
  Ed25519 keys. This is not official promotion, Android testing or physical
  ARM64 homologation. In the initial AMD64 emulated runtime the watchdog
  process terminated with signal 5; the deployment kept the media gate shut.
- Physical DEV: the existing AMD64 installation, tested with disposable
  Ed25519 trust, the real camera catalog and locally created, temporary
  viewer identities. Synthetic Android promotion records exercised the
  verification path; no APK payload was deployed from those records.
  The review round installed signed `.31` and `.32`, repeated safe, verified,
  divergent and reboot-hold restores, and preserved the earlier `.30` APK
  evidence. The Control API rejected an unauthenticated loopback request
  with 401.

### Physical regressions and fixes

| Observation on DEV | Change |
|---|---|
| uutils `mv -Tf` did not replace `current` when the staged relative symlink was dangling before rename. | `dfeddf6`: use the admin tool to rename the symlink itself atomically, preserving the protected-path checks. |
| The first signed `.21` install failed while copying a systemd drop-in directory with uutils `cp --parents`. The journal remained and MediaMTX stayed stopped. `recover` completed signed adoption. | `fb56305`: construct the checkpoint destination and copy into it explicitly. The `.23` update created and verified a checkpoint on the same host. |
| An injected Server start failure kept media stopped. `recover` activated `.24`, but rollback refused `.23` because the recovered install did not record its predecessor. | `cf006ba`: preserve the original operation and signed version pair through recovery so the recovered target records its original predecessor. |
| `.26` could hold a divergent restore but offered no native return to the newer state. | `a55a7ed`: before applying divergent data, verify and record a pre-restore checkpoint. Recovery accepts only that checkpoint and its recorded manifest checksum. |
| `.28` stopped partway through applying a restore because the DEV `mv` rejected a directory passed as the destination with `-T`. The gate stayed closed. | `6590da2`: use exact destination paths in both directions. The independently verified `.29` recovery script reapplied `.28`'s recorded checkpoint under the native lock. The retained `.28` release and checkpoint were verified; no gate was removed manually. |

### Final review findings

| ID | Severity | Finding | Resolution |
|---|---|---|---|
| F-1 | Medium | A verified restore wrote its journal before any recoverable checkpoint. An interruption while the safety checkpoint was created, or after a successful swap but before startup completed, left a restore journal with no native recovery. Updates and media stayed blocked, and manual journal deletion was the only escape. | `ce5f359`: every restore creates and verifies a pre-restore checkpoint before writing the journal. The journal records `verified` or `offline-review`; recovery accepts both and re-verifies the recorded manifest hash. Physically reproduced with `checkpoint.blYVAQGy`, a failing Server start, the recorded `checkpoint.MVjk6lWy` and a successful recovery in 4.430 s. |
| F-2 | Medium | `deploy/README.md` claimed the installer restores a checkpoint automatically and documented `native.sh rollback checkpoint.XXXXXXXX`. The implementation retains the journal and offers rollback by signed version, not checkpoint. | Documentation now describes journal retry/recovery, explicit `livedock-update rollback <version>` with current data, and data restore through `livedock-backup`. The uninstall text now matches the code. |
| F-3 | Low | The rotation procedure said an authenticated update installs new trust, but the installer only writes trust on a fresh host. | Documentation now states rotation is an offline protected-store operation. `--trusted-key` on an update verifies one set but does not replace installed trust. |
| F-4 | Low | `native.sh check` did not report the recorded restore recovery checkpoint. | `ce5f359`: reports `RESTORE_RECOVERY_CHECKPOINT` and `RESTORE_REVIEW` during a restore journal. Physically checked during the `.32` hold. |
| F-5 | Low | Restore recovery used `sha256sum` without an explicit dependency check. | `ce5f359`: a small helper fails with a clear message when it is unavailable. Coreutils is already a documented requirement. |
| F-6 | Low | Direct read-only SQLite inspection created WAL/SHM sidecars in a checkpoint and invalidated its inventory. | Runbooks now require a read-only copy or SQLite immutable mode. During validation the probe sidecars were isolated after confirming an empty WAL and an unchanged database hash; no checkpoint data was altered. |
| F-7 | Info | Equivalence is row-exact, so a checkpoint can be classified divergent after unrelated Server writes such as path or session state. | Intentional conservative behavior. A physical attempt to reuse a checkpoint after a Server restart was correctly classified divergent; `verified` means the stopped live rows match. |
| F-8 | Info | Interruption while creating the pre-restore checkpoint leaves services stopped with no journal and no data change. | Documented: boot starts normally; no gate is needed because no data was applied. |
| F-9 | Info | No Android or APK component changed in this review round. | The `.30` physical APK evidence remains valid. The `.32` review diff does not touch APK storage, verification, publication, VersionCode history or Android. The 147 Android tests remain evidence. |

The review confirmed that release verification still uses the existing
Ed25519 manifest, an independent key pin and trust directory, the current
revocation list and the `homologated-artifact` state. It refuses unsigned
staging, unknown or revoked keys, changed manifests, wrong architecture and
component mismatch. The verifier authenticates the manifest before copying
the selected members and extracts only regular files with the exact signed
inventory, modes, sizes and hashes. No received script or binary is executed
before that verification. Trust installation remains first-install only;
key rotation is offline. The DEV trust store contains disposable public
test keys only; the official anchors under `deploy/trust` were not changed.


## Scenario matrix

`Linux` denotes the disposable Debian 13 systemd fixture, not installation on
the existing DEV workload. `Test` denotes automated synthetic fixtures.

| ID | Scenario | Result or remaining gate |
|---|---|---|
| A | First native installation | Linux ARM64: clean signed install without a development toolchain. Emulated AMD64 activation did not complete. Physical DEV: signed adoption of reconciled `.13` completed through `.21` recovery, not first-pass activation. |
| B | Idempotent rerun | Linux: same signed slot reinstalled and services validated. |
| C | Invalid signature | Test: refused before extraction; also covered wrong/unknown key, missing signature, revocation, changed manifest and unpromoted state. |
| D | Modified file | Test: modified archive refused; missing inventory and watchdog unit refused. |
| E | Wrong architecture | Test: wrong target refused. Real AMD64 and ARM64 builds inspected; only AMD64 was activated on physical DEV. |
| F | Insufficient space | Linux: 8 MiB backup mount rejected before services stopped. |
| G | Invalid config | Linux: invalid Server environment refused before services stopped. |
| H | Non-executable member | Test: signed archive with incorrect binary mode rejected. |
| I | Coordinated update | Linux: signed `.16` to `.17`. Physical DEV: `.21` to `.23` created an automatic checkpoint and passed service, schema and authenticated Control API checks. |
| J | Service activation failure | Linux and physical DEV: an injected failed Server start retained the deployment journal and stopped media. |
| K | Compatible rollback | Linux: `.17` to `.16`. Physical DEV: after recovering the interrupted `.26` update, `.25` was recorded as its predecessor and `livedock-update rollback` reverified and activated it without restoring data. |
| L | Incompatible schema | Test: schema 10 refused by the lifecycle data check. |
| M | Full restore | Linux and physical DEV: verified checkpoints restored. On `.32`, a safe restore and a verified interrupted restore both recovered to the recorded safety checkpoint; the original DEV catalog was preserved. The `.30` isolated data set also restored published and archived APKs. |
| N | Update while contained | Linux: rollback `.18` to `.16` and update back to `.18` preserved containment. Physical DEV: a fixture request exercised the fixed root helper; the `.25` to `.26` update left both root marker hashes unchanged, MediaMTX stopped and its media/Control API ports closed. |
| O | Later revocation preserved | Test: a pre-device-revocation checkpoint failed live database equivalence. Physical DEV: denial survived rollback, the `.30` divergent restore and the `.32` divergent restore. `.32` also blocked after a reboot; only the journal-bound checkpoint recovered service, and the revoked reader stayed at 401. |
| P | Deployment interruption | Linux: recovered to the previous signed version. Physical DEV: repaired the injected Server start failure and recovered to the signed target `.26`; `.32` recovered a verified restore interruption from its recorded safety checkpoint. Hard power-cut matrix not run. |
| Q | Concurrent operations | Linux: held lock caused the second command to exit without changes. |
| R | Orphan cleanup | Linux quarantine and synthetic tests passed. On physical DEV `.30`, diagnosis found one orphan, one abandoned upload and one recent part. The Server startup sweep removed the old part, quarantine moved the orphan, and the recent part stayed in place. |
| S | Published artifact preservation | Test: published, withdrawn and archived references protected. On physical DEV `.30`, the published APK returned identical bytes after restore; the published and archived references and files survived cleanup. Another APK with the same VersionCode returned 409. |
| T | No compiler or Git | Linux: installed with no `go`, `git` or `gcc` present. |
| U | Boot after install/update | Linux and physical DEV: restarted the container while contained. On DEV, PID 1's start time changed, Server and supervision returned, both marker hashes matched, and a manual media start still yielded no PID or listener. The underlying virtualization host was not rebooted. In the `.32` review, the LXC was rebooted during a divergent restore hold; PID 1 changed, the journal/hold hashes matched, Server and MediaMTX had no PID or listener, authentication was unreachable, and recovery still required the recorded checkpoint. |
| V | Unexpected archive path/member | Test: unexpected, absolute and escaping paths plus symlinks and hardlinks refused by the same extractor used by installation. |
| W | Supervision after administrative resume | Linux and physical DEV: explicit local `resume --confirm` restored media and supervision. On DEV the first immediate RTSP probe returned 400; the playback recheck returned RTP for the allowed viewer and 401 for the revoked viewer. |

### Observed figures

In the earlier AMD64 DEV staging-only trial, verification plus bounded
extraction took 1.222 s. The staged source and expanded payload occupied
45,203,456 and 96,387,072 allocated bytes, respectively.

On physical DEV, `.21` check took 2.138 s; the initial install stopped after
5.437 s and recovery took 10.917 s. Independent `.23` verification and
extraction took 1.223 s, and `.21` to `.23` activation took 8.979 s. Backup
creation took 2.745 s, occupied 692,224 allocated bytes and reported
`CHECKPOINT_VERIFIED=yes` (root:root, mode 0700). Restore took 5.702 s.
The active RTSP test reader observed EOF 2.738 s after recording its first
RTP sample; that interval includes the poll and permission change. It is
not a general revocation bound. Recovery of `.26` took 10.300 s, signed
rollback to `.25` took 10.279 s, the contained update took 10.840 s and manual
resume took 0.674 s. These are wall times for the commands, not measured video
interruptions. A fresh Server or watchdog health result did not guarantee
that MediaMTX had republished all dynamic paths yet.
On DEV, the final `.26` slot occupied 96,391,168 allocated bytes and its
retained signed source occupied 45,207,552 allocated bytes.

The first round's final pair was built from
`cf006ba270435ee6a921716647177b921468a467` with Go `1.26.11` and MediaMTX
`1.21.4`. The compressed archive lengths and SHA-256 digests are:

| DEV version suffix | Architecture | Bytes | SHA-256 |
|---|---|---:|---|
| `.25` | AMD64 | 45,160,255 | `78a7e025a92aceda522b63f4408c2a3b950d6df502712a6efa005e6b4b5901a1` |
| `.25` | ARM64 | 45,900,905 | `b1afcf65f4d0025f7ed7ca27c59ecdc2c6a6a6c0e42aa1c41ad5d3e3c41a9b5b` |
| `.26` | AMD64 | 45,160,336 | `da0595b27a192cc86de46fae488b7f4d5d8067fe66366a715d9868ebf9135e66` |
| `.26` | ARM64 | 45,900,929 | `a71ef9f536c3fd53a92dca76cca31aae0df72da3dc3473b729b96fffcd7f4868` |

The respective signed manifest digests were
`6fc93c46341ba5a787119b1912496effab08f6d091113de05eb5164458c77e2a`
and `c9c520da846223176d5ee6cfa9b3aa3597938fc8bb97921b1c2b6ad09c256054`.

The closure pair `.29`/`.30` was built with the same pinned tools from
`6590da2d7673b90f3618ce35c85f3d636cfeb181`. Only the AMD64 payloads were
activated on DEV; ARM64 builds passed structural inspection only.

| DEV version suffix | Architecture | Bytes | SHA-256 |
|---|---|---:|---|
| `.29` | AMD64 | 45,161,001 | `41e63ad7f6bff24d07b998ac39ef5522ff1f9e0f658727995a06d9b31555b4de` |
| `.29` | ARM64 | 45,901,570 | `019409811d5ac53cb8c1f0689d5a6aa347dae2b3e7e3096f9ac464712f5ef7ab` |
| `.30` | AMD64 | 45,160,940 | `8d8e6094bc0fa1002b18d42b9cd4fe79e8e07514f6f995e294faa984702b08fd` |
| `.30` | ARM64 | 45,901,557 | `1b520f20781ac95a4ca79ca7140a62ed9952eea9c8e2279990e1ebecc8992a95` |

The signed manifest digests were
`542623666b3c761110564e0c10066ea2cf9c3ba14edb8b422bb23bd9d67cfc23`
and `c0670800116930ed687344e19e43f48eda4acdf2bd0d2f2c0f259bad5174d783`,
respectively.

The review pair `.31`/`.32` was built from
`ce5f3592b757bce0b317b1a64eb4eb9b7fc7a423`. Only the AMD64 payloads were
activated on DEV; ARM64 builds passed structural inspection only.

| DEV version suffix | Architecture | Bytes | SHA-256 |
|---|---|---:|---|
| `.31` | AMD64 | 45,161,681 | `3943550a7a53387179320d571083aef83a37087121ef9c48bbeadca9435d1747` |
| `.31` | ARM64 | 45,901,713 | `5b73c72d3b3e19cc1f254a8e818791020afa222a7ec7f07fb1bdf9ab5ac7bcc7` |
| `.32` | AMD64 | 45,161,686 | `3d9ee23ad3143c54988fbe7a620111cc806ab707f4376ad9f429f7425bf8e831` |
| `.32` | ARM64 | 45,901,749 | `154081ac09faa427b9b956869e6307947774317781fe944a051595f8bbe6e348` |

The signed manifest digests were
`253d6017eb6d5c70acd6f1ebbd7713043f22fd670807ad60f8a76a3c4821d789`
and `76b720a0b0ef063d341331962be790201683a784dbba05ab66fee8a0d8f5eec9`.

### Verified restore, divergent restore and reboot on `.32`

The review round created `checkpoint.blYVAQGy` on the running `.32`, injected
a failing Server start and restored that checkpoint. The tool created the
pre-restore checkpoint `checkpoint.MVjk6lWy`, recorded phase `verified`,
applied the requested data and stopped for review when startup failed
(4.903 s). `livedock-update recover` and a different checkpoint were refused.
`livedock-backup restore checkpoint.MVjk6lWy` restored the recorded state
and all services in 4.430 s; the authorized reader received RTP.

A separate divergent run created `checkpoint.7IjOgrM7`, revoked a viewer,
confirmed 401, waited for zero pending scopes, created
`checkpoint.Oc0FuZtw`, and restored the older checkpoint. The restore
returned 2 in 4.533 s, wrote phase `offline-review` with
`checkpoint.HLZdPzM3`, and left Server, media, authentication and the media
ports blocked. `livedock-update check` reported `RESTORE_REVIEW=required`
and the recorded recovery checkpoint. `livedock-update recover` and a second
restore of the old checkpoint were refused; both gate hashes stayed
unchanged. Recovery with `checkpoint.HLZdPzM3` took 4.641 s; the control
reader received RTP and the revoked reader got 401.

A second divergent hold (`checkpoint.mqoIRAa5`) was rebooted. PID 1 changed,
the journal and hold hashes matched, Server and MediaMTX had no PID, no
media or Control API listener existed, authentication was unreachable, and
`livedock-update recover` remained refused. Recovery took 6.551 s and the
authorized/revoked playback checks passed. The final checkpoint was
`checkpoint.ZgMPBQ3h`.

The APK evidence belongs to `.30`; the review changes affect restore
journaling, not APK storage, publication, VersionCode handling or Android.
The earlier published-APK restoration, 8,617-byte/hash comparison, 409
VersionCode conflict, orphan quarantine and startup sweep therefore remain
the physical evidence for those components. No new Android build or device
installation was performed.

### Divergent physical restore and offline recovery

On `.30`, a disposable viewer received RTSP/RTP before revocation and
received 401 afterward. The operator created and verified checkpoints on
both sides of the change. The native restore applied the pre-revocation
snapshot on disk, detected logical divergence, and returned 2 in 5.090 s.
It created and verified a separate checkpoint of the current state. The
Server, media listeners and authentication endpoint stayed unavailable
even after a direct systemd start attempt. `livedock-update recover` and
`livedock-backup restore` with the older checkpoint refused; both persistent
gate hashes stayed unchanged. Offline inspection found the old permission
only in the held database. The retained live database matched the automatic
recovery checkpoint, and the explicit post-revocation checkpoint agreed on
the tested permissions.

Direct SQLite inspection in read-only mode created sidecars that the verifier
rejected. The operator isolated the probe-generated files after confirming
empty WALs and unchanged DB checksums. The original manifests, journal and
gate were unchanged. `livedock-backup restore` re-verified and recovered the
journal-bound checkpoint in 4.451 s. All four service/path units returned;
the control viewer received 4,552 bytes of RTP and the revoked viewer still
received 401. The temporary viewers were then removed.

| Closure checkpoint | Purpose |
|---|---|
| `checkpoint.yWvOWbR8` | Verified `.26` baseline before the closure work. |
| `checkpoint.Lxbi0au9`, `checkpoint.kQm2Mtcd` | Automatic checkpoints on the signed updates to `.27` and `.28`. |
| `checkpoint.qAxgSCBr`, `checkpoint.4ZuG1L1x`, `checkpoint.0dfEpUid` | `.28` before revocation, after revocation, and the automatic checkpoint used to recover the interrupted swap. |
| `checkpoint.ScHf9u4G`, `checkpoint.8AyGcpLW` | Automatic checkpoints on the signed updates to `.29` and `.30`. |
| `checkpoint.AJZQqrbr`, `checkpoint.aJeOZqCa`, `checkpoint.gzmKqVUf` | `.30` before revocation, after revocation, and the verified checkpoint bound to offline recovery. |
| `checkpoint.3nTsEmyl` | Verified `.30` APK fixture checkpoint. Restored in 5.158 s and removed after the isolated test. |
| `checkpoint.JQFw1kma` | Verified final `.30` checkpoint of the legitimate data, retained on DEV. |
| `checkpoint.DTfWVZtW`, `checkpoint.bIUD8t32` | Automatic checkpoints on the signed review updates to `.31` and `.32`. |
| `checkpoint.DwlI4d7s`, `checkpoint.TSbHOUaX` | `.32` safe-restore request and its verified pre-restore safety checkpoint. |
| `checkpoint.blYVAQGy`, `checkpoint.MVjk6lWy` | `.32` verified-restore request and the safety checkpoint recovered after the injected start failure. |
| `checkpoint.ifl4ZqZW` | Safety checkpoint of a later, correctly divergent restore attempt (checkpoint reuse after Server writes). |
| `checkpoint.7IjOgrM7`, `checkpoint.Oc0FuZtw`, `checkpoint.HLZdPzM3`, `checkpoint.TacJnEa7` | `.32` before revocation, after revocation, the offline-review recovery checkpoint and the final checkpoint before the reboot test. |
| `checkpoint.YgciRCYd`, `checkpoint.DCQIVJOW`, `checkpoint.mqoIRAa5`, `checkpoint.ZgMPBQ3h` | Reboot-hold before/after revocation, the recovery checkpoint, and the final verified checkpoint. |

### Published APK on physical DEV

The operator stopped the managed services and set aside the legitimate DB,
APK tree, Server environment, master key and watchdog state. The same
installed `.30` binaries and native tools ran on the same AMD64 DEV with
disposable replacement data. The fixture Server was reachable only inside a
loopback-only network namespace. The normal namespace had no Server
listener, and the MediaMTX service stayed stopped. No real device could
reach the fixture. The legitimate paths were put back at the end.

The fixture used an SDK-built and separately signature-verified
`app.livedock.test` APK and a disposable Android key. The Server accepted it
through its normal authenticated upload and publication API, without changing
validation. The authenticated device client downloaded the 8,617-byte APK
before and after native backup verification and restore. Both downloads,
the uploaded bytes and checkpoint file matched:

`4132d069e35457ed7286fee8bf33c5a47a3bfe20f539379ddeb5f07bd5186866`

The catalog, published ID, `dev-published` VersionName, VersionCode 101,
size, metadata, SQLite records and audit history matched across restore.
Anonymous download returned 401. A different signed APK with VersionCode
101 returned 409 after restore. A previously published VersionCode 100 was
archived and remained referenced. Diagnosis counted one orphan, one abandoned
upload and one unknown entry (the recent upload), totaling 8,635 eligible
bytes. The startup sweep removed the abandoned part during diagnosis
restart; quarantine then moved only the 8,617-byte orphan. The recent upload,
published APK, archived APK and SQLite publication history remained intact.
The legitimate APK history was never used for fixture publication.

Local ARM64/systemd fixture, with a nearly empty SQLite DB and no live
camera traffic: install 3.135 s, check 1.099 s, reinstall 2.937 s, backup
1.004 s, restore 1.897 s, update 2.564 s, rollback 2.554 s, explicit recovery
2.509 s. One
verified checkpoint occupied 339,968 bytes. A single install slot and
retained source used 103,899,136 and 45,936,640 allocated bytes respectively.
The update wrapper used 1.074 s user CPU and 0.396 s system CPU; that does
not include the orchestrated services. The `.18` compressed archives were
45,159,798 bytes (AMD64) and 45,900,773 bytes (ARM64). A single container
sample reported 73.52 MiB RAM and 0.50% CPU. Real media interruption and
DEV operation resource peaks were not measured.

## Local checks

- At `cf006ba`, Go `1.26.11`: `go -C server test ./...`,
  `go -C server test -race ./...`, `go -C server vet ./...` and no output from
  `gofmt -l server`.
- `check-js`, `check-context ci`, `check-secrets` (Gitleaks), `check-scripts`,
  `check-workflows`, `check-tool-versions`, `check-release-policy`,
  `check-compose` and `GOTOOLCHAIN=go1.26.11 scripts/ci/check-dependencies.sh`
  passed. ShellCheck `0.10.0`, actionlint `1.7.7` and Linux
  `systemd-analyze verify` checked the deployment scripts/workflows/units.
- The existing installer, release promotion and Ed25519 signing fixture
  scripts passed. Cross-build plus `--inspect-native-build` passed for both
  Linux targets. The signed integration inputs were local fixtures built
  from the worktree, not candidates published from the base commit.
- With JDK 17 and the existing local SDK selected, `./gradlew --offline
  --no-daemon :app:testDebugUnitTest :app:lintDebug :app:assembleDebug`
  succeeded with 147 tests and zero failures. The initial invocation lacked
  an SDK path. SDK XML, AGP
  compileSdk and Kotlin warnings did not fail the configured run. The
  debug APK passed `apksigner verify` and `aapt dump badging` reported
  `app.livedock.android.debug`, VersionCode 3. The mandatory Android CI job
  remains unchanged; no APK was installed.
- At `6590da2`, Go tests, race tests, vet, formatting, local CI policy,
  Gitleaks, dependency checks, installer verification, promotion and
  Ed25519 signing fixtures passed. The installer fixture checks recovery
  journal parsing, including rejection of a different checkpoint/version,
  a truncated record and extra fields. ShellCheck and actionlint passed.
  Android tests were not rerun in this closure round.
- At `ce5f359`, the final review HEAD, the same Go, race, vet, formatting,
  policy, Gitleaks, dependency, installer, promotion and Ed25519 signing
  checks passed. The installer fixture also accepts `verified` and
  `offline-review` recovery phases and rejects a truncated or extra-field
  record. ShellCheck `0.10.0`, actionlint `1.7.7` and DEV
  `systemd-analyze verify` passed. Android was not rebuilt because no Android
  file changed; the 147 earlier JVM tests remain the Android evidence.

## Residual limits and rollback

- No critical or high blocker was found in the scoped physical closure or the
  final review. It does not qualify production, physical ARM64, forge transport
  or official Android update distribution. The APK data and Android key were
  disposable. DEV used disposable public homologation trust; the official
  private key was never accessed.
- Only the pre-restore checkpoint recorded by the journal is accepted by
  native recovery. If no valid recovery checkpoint was recorded, keep both
  services stopped and escalate; do not clear either gate. A restore journal
  from an older release with a `stopped` phase is refused by this tool.
- Equivalence is row-exact. Unrelated Server writes such as path or session
  state can force offline review for an otherwise plausible restore. This is
  deliberate; do not weaken the comparison to make a restore pass.
- Interruption while the pre-restore checkpoint is being created leaves
  services stopped but applies no data and writes no journal. Boot starts the
  normal services; investigate the reported failure.
- The residual Alpha.3E.1 risks R-1 (device self-revocation during an API outage
  can cause a global stop), R-2 (no validated watchdog syscall filter) and
  R-3 (a stopped watchdog or failed root helper cannot create a new
  containment) still apply. The 30-second tolerance and two-second evaluation
  were not changed. There was no maintainer acceptance of those risks in this
  activity.
- DEV checkpoints stayed on DEV. For a failed activation, retain the journal,
  checkpoint, current SQLite and watchdog state. Retry the signed target or
  the signed predecessor through the operations runbook; do not copy an
  older database or clear the containment file. For source rollback, leave
  the agent branch unintegrated or revert the reviewed change on that branch.
  Do not rewrite a shared branch.
- BETA.1, production installation and physical ARM64 remain unapproved. The
  final review authorizes only the branch push and pull request; merge waits
  for explicit human authorization.

The physical evidence did not create a release, tag or official artifact. The
branch push and pull request are separate integration actions; merge and
publication remain unauthorized.

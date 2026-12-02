# Alpha.3E.1: operational security and media watchdog

## 1. Scope and baseline

This report covers the initial Alpha.3E.1 delivery and the authorized watchdog
follow-up. The starting checkout was clean at
`cef710ada54c9d9a73f7c1f25e359a74baaaabe0`; `git fetch --prune` confirmed
local and remote `develop` at that merge (PR #9). Work stayed local on
`agents/alpha-03e1-operational-security`. No push, PR, merge, remote CI, tag,
release, signing or production change occurred.

The first delivery added durable revocation tracking and administrator
visibility. The follow-up implements the 30-second local containment policy
authorized by the maintainer. It does not make 30 seconds a universal
delivery bound: the measured margin, transport behavior and residual exposure
are stated below.

## 2. Original diagnosis

The previous implementation retained failed closures only in a 256-item Go
channel for two minutes. A full queue, process exit or expiry discarded the
request. The periodic session audit compared surviving sessions with current
authorization, so a revocation followed by restored access could make an old
session indistinguishable from a new one. The initial DEV fault kept a revoked
RTSP session receiving media for about 20 seconds until Control API recovery;
a later run measured 130.68 seconds. That behavior is not fail-closed.

| Change | Durable scope |
|---|---|
| Device revoke | Device playback identity; revoked credentials remain denied. |
| User password/role change, disable, deletion | Account identity and affected devices; a role downgrade records only paths no longer authorized. |
| Removed camera permission | Exact removed paths for the account, applicable devices and Web grants. Unchanged permissions remain untouched. |
| Camera disable/delete, source or stream credential change | The affected path; MAIN/SUB routing changes include both possible paths. |
| Browser logout, expiry, credential rotation | Routine Web grant or device-credential closure. These are tracked but do not trigger a global stop. |

Admin access changes, camera changes and device **revocations** are critical.
Routine scopes are recorded separately. This distinction prevents a viewer
logout or a routine device credential renewal from stopping all media.

## 3. Watchdog architecture

The watchdog is a second Go binary, `livedock-watchdog`, from the same module.
It is not a subcommand of the Server and does not depend on Server HTTP
availability. It is split into two short-lived/long-lived roles:

- `livedock-watchdog run` executes as the dedicated
  `livedock-watchdog` account. It reads the SQLite database through a
  read-only connection, evaluates pending critical scopes and writes only its
  own informational state and `/run` status files.
- `livedock-watchdog-apply.service` is a root, one-shot helper triggered by a
  systemd path unit. It accepts only a fixed `stop` request for
  `mediamtx.service`. It writes the root-owned containment marker/lock and
  has no shell, arbitrary unit, arbitrary command or network exposure.

The watchdog never holds the master key, camera plaintext, MediaMTX API
password, access tokens or RTSP credentials. The database contains encrypted
source blobs and token/session hashes; the watchdog does not import the master
key. The `livedock-db` group grants only read/traverse access to the database
and its WAL/SHM files. `server.env` and the master key are not readable by the
watchdog account.

The worker runs every two seconds. Its informational state is in
`/var/lib/livedock-watchdog`; the root helper owns the authoritative
`containment` marker and `containment-state.json`. The sanitized status is
published in `/run/livedock-watchdog/status.json`. The status contains counts,
state, timestamps and error codes, never identities, paths, tokens or stream
URLs. The status is display data, not an authorization source.

## 4. Persistence and schema 9

Schema 9 adds the `severity` column to `media_revocations`, separates
`device` revocation from `device_credential` rotation, updates the Web grant
trigger and gives critical and routine scopes independent queue caps. Existing
schema 8 rows are retained; known Web scopes are reclassified as routine.
Historical schema 8 device scopes cannot be distinguished by origin and remain
critical conservatively. Critical capacity cannot be consumed by routine Web
or credential scopes. A compromised credential has an explicit critical path:
the administrator revokes the device or removes the account/camera access.

The confirmation rule from the first delivery is preserved. A kick response
is not proof. The worker lists sessions through the official MediaMTX session
endpoints, kicks only matching old sessions, and removes a scope only after
two clean inventories spanning the settling interval. The 15-second settling
window is retained; it is not shortened for the watchdog. A scope is never
cleared because `/v3/info` answered. A session created after the cutoff is
spared unless current authorization denies it.

The watchdog checks the schema version and `PRAGMA quick_check` at startup.
It does not migrate the database. A schema 8 database, missing state or an
unreadable database makes it enter a fail-safe containment path; an operator
must inspect and recover explicitly. No database file was damaged during DEV
testing.

## 5. Units and start blocking

Reference files:

- `server/systemd/livedock-watchdog.service`
- `server/systemd/livedock-watchdog-apply.service`
- `server/systemd/livedock-watchdog-apply.path`
- `server/systemd/mediamtx-watchdog.conf`
- `server/systemd/livedock-server-db.conf`
- `server/systemd/livedock-watchdog.tmpfiles.conf`
- `server/scripts/install-watchdog.sh`

The MediaMTX drop-in contains:

```
ConditionPathExists=!/var/lib/livedock-watchdog/containment
ExecStartPre=+/opt/livedock/livedock-watchdog guard-start
```

A confirmed marker makes systemd skip MediaMTX, including boot. The root guard
also rejects missing, corrupt, contained or wrong-host state. `Restart=`,
manual start and service dependencies cannot bypass this check. The manual
resume is the only supported way to clear the marker.

The Server unit remains unprivileged and uses `ReadWritePaths=/var/lib/livedock`
instead of a systemd `StateDirectory` so the setgid database directory can
carry the read-only watchdog group. The optional drop-in adds
`SupplementaryGroups=mediamtx livedock-db` and `UMask=0027`. The watchdog and
apply units use `NoNewPrivileges`, an empty capability set, `ProtectSystem=strict`,
`ProtectProc=invisible`, no home, no devices, a read-only database, and
`RestrictAddressFamilies=AF_UNIX AF_NETLINK`. `systemctl` requires
`AF_NETLINK`; the initial `AF_UNIX`-only sandbox caused no functional
containment despite a valid request. The system-call filter was removed because
`systemctl` failed under `@system-service`; the remaining filesystem,
capability, address-family and task limits are the actual privilege boundary.
This is documented as a residual hardening item, not a claim of syscall
confinement.

## 6. Policy and state

| Condition | Behavior |
|---|---|
| No pending critical scope | Media is preserved. A Control API failure alone does not stop it. Existing Gateway alerts remain. |
| Critical scope inside 30 s | Selective reconciliation continues. Health changes do not reset the age. |
| Critical scope at/above tolerance | Re-read the current database; if still pending, persist containment intent, create the marker, request the fixed stop, and confirm MediaMTX is inactive. |
| Only routine scopes | Track and report them; never trigger a global stop. |
| Confirmation race | A second read before containment; if the scope disappeared, no stop. |
| Contained | Root marker/lock remain; no automatic resume, even if Control API returns. |
| Watchdog restart | State and cutoff remain in SQLite; the oldest age is not extended. |
| Host reboot | The marker persists; MediaMTX is skipped or guard-blocked. |
| Corrupt/missing state | The root guard blocks start unless the installed marker and clear watchdog state are valid. The root lock, not the unprivileged status, is authoritative for a confirmed containment. First install is distinguished by the root-owned `installed` marker. |
| Database unreadable | The last known pending age is retained; an already-known critical scope can contain. With no prior critical evidence, the watchdog reports unknown rather than inventing a stop or claiming safety. |
| Disk full/state write failure | The helper attempts the fixed stop and reports the lock write failure. Without the root marker there is no confirmed persistent block; the panel reports failure and the operator must contain manually. |
| Watchdog unavailable | The panel refuses to claim current supervision; the persistent marker still blocks a previously contained unit. An uncontained failure has no automatic guarantee and is an operational escalation. |

The effective age starts from the oldest critical scope. It advances with the
monotonic clock after the first observation and persists a maximum age. A
wall-clock step backward cannot make a running containment look younger. A
forward step before the first observation can trigger earlier, which is the
safe direction. This is a mitigation, not a trusted-time guarantee.

## 7. Denial-of-service analysis

Routine Web grants are created by logout and session expiry; they are
reclassified as routine and cannot trigger global containment. Routine device
credential rotation is also separated from device revocation. A viewer who
logs out or whose session expires during an outage cannot stop everyone.

A device holder can still use its own `disconnect`/revoke operation, which is
a critical device revocation, to force containment during an already existing
Control API outage. The device is then revoked; repeating requires
re-registration with the account password and another outage. This is a
deliberate tradeoff: a lost-device revocation must not be silently ignored.
Administrators can disable the account. No other non-admin path creates a
critical camera, permission or account scope. Multiple admin changes are
deduplicated by scope; the 8,192 critical and 8,192 routine caps reject new
mutations instead of evicting old scopes. A saturated critical queue remains a
containment condition and requires operator action.

## 8. Manual resume

The only supported resume is a local root operation:

```
sudo systemctl stop livedock-watchdog.service
sudo /opt/livedock/livedock-watchdog resume --confirm --reason "<incident>"
sudo systemctl start livedock-watchdog-apply.path
```

The command verifies the installation marker, host identity, state, SQLite
schema/integrity, Server service and `/healthz`, and that MediaMTX is stopped.
It refuses without `--confirm`, refuses another host, refuses while the
watchdog is active, and refuses if the root lock/state pair is unusable. It
writes clear state, removes the root lock/marker, starts MediaMTX, waits for
the Control API port, then waits up to 60 seconds for pending scopes to clear.
It starts and verifies `livedock-watchdog.service` and
`livedock-watchdog-apply.path` before returning. On any failure it stops
MediaMTX, rewrites the root lock/marker and state, and does not start a restart
loop. The documented `systemctl start livedock-watchdog-apply.path` is
idempotent; it does not start the supervisor by itself.

A stopped MediaMTX is the evidence that no pre-containment transport survived.
Pending scopes do not block resume in that condition; every new read is
checked against the current database, and the Server confirms the old scopes
after the gateway returns. The operator still verifies authorized playback and
refusal of a revoked identity. Missing/corrupt state requires `--recover` only
after the same manual verification; it never becomes an automatic action.

## 9. Administrative panel

The existing Gateway/Cameras panel gained a compact watchdog section:

- watchdog state and recent-check time;
- configured tolerance;
- critical/routine pending counts and oldest critical age;
- containment start, last trigger and stop confirmation;
- manual resume requirement and command;
- explicit distinction between Control API failure, security containment and
  unavailable/unknown watchdog supervision.

A stale or malformed status is not shown as operational. The panel never
executes the resume command. The manager/administrator check remains server
side; viewers receive 403. Mobile layout preserves the existing panel, wraps
the command text and keeps the refresh target at 44 px height. A contained
DEV panel measured no horizontal overflow at 390 px.

## 10. DEV deployment, checkpoint and rollback

Authorized DEV only: the dedicated development LXC, start `0.1.0-alpha.3.11-alpha3e1`, schema 8,
integrity `ok`. The pre-change checkpoint contains the consistent schema 8
database, `updates/`, master key, configurations, active binaries, units and
ownership/modes. Its checksum manifest was verified. A post-change schema 9
checkpoint recorded the pre-review `.12` state, and a final `.13` checkpoint
records the root-controlled lock, the watchdog state/installed marker (clear),
the same protected data and the final binaries/units. They are recovery aids,
not a license to restore an older authorization database. All remain on DEV;
no database or master key was copied to the Mac.

Final DEV build after the security review: `0.1.0-alpha.3.13-alpha3e1`.

- Server SHA-256 `554d1b030dd9d81d907d9183bd206fac7912567d8077356c904a4548dbfa602e`
- Watchdog SHA-256 `6f08bdc437eb585dd23aeca2166474b858291ee1f7269fac50e2ec790e93409a`
- Schema 9, integrity `ok`, no test accounts, clear lock/marker, zero pending
- SQLite schema 9, integrity `ok`, no test accounts, no pending scopes

Rollback must preserve later revocations, containment state and data. A `.12`
binary and the final `.13` watchdog status are not a supported mixed-version
pair because the status schema gained lock fields; coordinate both binaries or
keep the instance contained. Stop the Server and keep the watchdog contained if
it is contained. Do not restore the schema 8 database and resume media blindly. Preserve the current database,
state directory, marker, `updates/` and audit history; restore the prior
binary/units only with the current authorization data, then reconcile and
verify refusals before clearing containment. Remove the watchdog units,
drop-ins, group permissions and account only after an explicit decision; a
database rollback that predates a revocation is not an acceptable recovery.
The signed installer/update integration is Alpha.3E.2 work.

## 11. Controlled DEV scenarios

The previous proxy/RTSP harness was absent; the maintainer authorized
equivalent temporary loopback fixtures. RTSP used literal `dev#<id>` Basic
auth without FFmpeg. The harness counted new RTP frames, not buffer display.
WHEP used Chrome over normally verified HTTPS. Temporary proxy, accounts,
devices and test files were removed after the run; camera, NVR, Frigate,
network and the reserved production LXC were not changed.

| Scenario | Result |
|---|---|
| A: outage, no revocation | Clear after 36 s. Authorized RTP increased from 16,346 to 23,611,616 bytes. MediaMTX stayed active; no containment. |
| B: short outage, permission removed | RTSP closed **6.96 s** after revocation after API recovery. No containment; new connections were denied. |
| C: prolonged outage, one camera revoked | Scope persisted in **0.002 s**. Containment request observed **31.39 s** after revocation; RTSP last RTP **31.12 s**, socket close **31.14 s**. New HLS segment requests were denied about **1.0 s** after revocation. Pending scopes remained until recovery. |
| D: `/v3/info` available, inventories failing | Containment **30.85 s** after revocation. `/healthz` stayed 200; RTSP closed. This proves `/v3/info` is not the trigger. |
| E: Server stopped, media still up | Containment **31.71 s** after revocation. Server and MediaMTX inactive; persistent state survived. |
| F: watchdog restarted with pending scope | Age before restart **9.37 s**, after restart **11.48 s** (not reset). Containment **32.01 s** after original revocation. |
| G: host reboot after containment | MediaMTX did not start; marker and contained status survived. A manual start was refused. |
| H: manual resume | Revoked RTSP returned **401**; an authorized path replayed after resume; panel returned to clear. |
| I: corrupt and missing state | Both blocked MediaMTX start; restoring state allowed start; watchdog returned clear; SQLite integrity remained `ok`. |
| WHEP | New WHEP returned **403** immediately after revocation. Containment **32.36 s**; a 1.25 s no-new-bytes sample completed **1.75 s** after containment. RTP counter ended at zero after the transport stopped. |
| Review root-lock recheck | Containment confirmed in **31.29 s** and **32.12 s** in two runs. `containment` and `containment-state.json` were root-owned and not writable/removable by `livedock-watchdog`; a manual `mediamtx` start was refused. Resume started and verified the watchdog service, apply path, media and revoked denial. |
| Routine logout | One routine Web scope remained during a Control API outage for more than the tolerance; critical count zero, no containment, MediaMTX active. |

Worst observed containment observation was **32.36 s** (WHEP), with a 2.36 s
margin over the 30 s policy. The measured conditions include a two-second
watchdog loop, SQLite read/check, the privileged request/path unit, and stop
confirmation. It is not a universal upper bound for all transports, hosts,
scheduling, already-buffered media, or a failed supervisor. RTSP socket close
was 31.14 s in the representative C run; the previous phase's 9 ms result was
a manual stop after the operator initiated it, not the automatic policy bound.

## 12. Resource measurements

Linux `/proc` deltas over 10 seconds, CPU as percent of one core:

| State | Watchdog | Server | MediaMTX |
|---|---|---|---|
| Clear, idle | 0.10% CPU; RSS 10,304 → 10,376 KiB; 7 threads; 8 FDs | 0.00%; RSS 40,172 → 40,404 KiB; 8 threads; 10 FDs | 0.80%; RSS 43,960 → 43,996 KiB; 7 threads; 16 FDs |
| Contained | 0.10%; RSS 11,532 → 11,576 KiB; 7 threads; 8 FDs | 0.00%; RSS 79,692 → 60,188 KiB; 8 threads; 10 FDs | not running |

No monotonic growth was observed. The watchdog performs one fixed loop, no
per-camera/per-scope goroutine, one current summary and one status read cycle
per two seconds, and persistent age writes at a bounded interval. The
database is read-only and the query plan uses the pending-scope index. These
are point samples, not a long soak or proof of no leak.

## 13. Automated tests

Added coverage includes:

- tolerance parsing and unsafe values;
- no pending, oldest critical age and confirmation-before-containment;
- containment persistence, idempotent stop and routine-scope isolation;
- read failure retaining last known age;
- state symlink/trailing-data rejection and stop-request unit whitelist;
- manual resume success, post-start failure and re-containment without loops;
- schema 9 migration, critical/routine separation, independent queue caps and
  transactional deduplication;
- admin-only panel/API, stale/corrupt status and no viewer access;
- Server health remaining a Server/SQLite check.

At the final local code state, `go test ./...`, `go test -race ./...`,
`go vet ./...` and the gofmt check passed with Go 1.26.11. `check-context`,
`check-tool-versions`, `check-workflows`, `check-release-policy`,
`check-compose`, `check-js` (including its three monitor harnesses),
`check-scripts` with ShellCheck 0.10.0 and actionlint 1.7.7, `check-secrets`
(Gitleaks working tree) and `GOTOOLCHAIN=go1.26.11
scripts/ci/check-dependencies.sh` (govulncheck v1.1.4) passed locally. These are
not an independent audit or remote CI.

Gradle's offline `:app:testDebugUnitTest :app:lintDebug :app:assembleDebug`
attempt with JDK 17 still cannot resolve an Android SDK 35 in the available
checkout. The previous block was reproduced; no global SDK dependency was
installed. The Gradle checks remain required in later remote CI. No Android
source, APK, VersionCode or installed application changed.

### Security review findings

| ID | Severity | Finding | Disposition |
|---|---|---|---|
| H-1 | High, corrected | The unprivileged watchdog owned the containment marker/state, so a compromised supervisor could clear a confirmed lock. | The root helper now writes a root-owned `containment` marker and `containment-state.json`; the watchdog writes only informational state. The review fixture confirmed that the watchdog account cannot remove or modify the lock. |
| M-1 | Medium, corrected | The resume procedure started the apply path but did not prove that the supervisor and path were both active; starting a path unit alone does not start the service. | `resume` now starts and verifies both `livedock-watchdog.service` and `livedock-watchdog-apply.path`, and re-contains if either fails. DEV recheck passed. |
| M-2 | Medium, corrected | Resume could return after starting the units without a recent clear watchdog status. | Resume now requires a fresh clear status after the service and path are active; otherwise it re-contains. The status writer and test cover the condition. |
| L-1 | Low, corrected | The strict Server status decoder did not know the watchdog PID/host/lock fields and showed a valid status as corrupt. | Fields were added; final `.13` panel decodes the lock-bearing status and retains admin-only behavior. |
| R-1 | Medium residual | A device holder can force one global stop during an existing Control API outage by revoking its own device. | Deliberate lost-device tradeoff. Requires account password to re-register and respects device limits; admin can disable the account. Explicit maintainer decision remains required. |
| R-2 | Low residual | No validated syscall filter is applied because the tested `@system-service` filter blocked `systemctl`. | No filter reintroduced; filesystem, capabilities, address-family and task boundaries remain, and the limitation is documented. |
| R-3 | Low residual | A stopped watchdog or failed root helper cannot provide new containment; an already confirmed root lock still blocks startup. | Panel reports unavailable/unconfirmed. No automatic availability changes were introduced. |

The helper accepts only schema 1, action `stop`, unit `mediamtx.service` and a
32-hex request ID. It validates request ownership, uses the fixed
`/usr/bin/systemctl` path, has no shell or arbitrary unit/path, and writes only
to its fixed runtime/state locations. No unprivileged account can modify the
root-owned systemd units, drop-ins, guard executable or lock.

## 14. Residual risks

1. The 30-second policy is not a universal delivery bound. The watchdog
   contains on the oldest **unconfirmed critical** scope; already-buffered
   media and scheduling remain outside it.
2. A device holder can force one global stop during an existing Control API
   outage by revoking its own device. This is a deliberate security/availability
   tradeoff; account disable and device limits are the current mitigations.
3. If the watchdog unit itself is stopped or cannot write state, supervision is
   absent. A previously confirmed marker still blocks starts, but an
   uncontained outage has no automatic guarantee. The panel must say unknown,
   not operational.
4. The root apply helper and the root guard are fixed, root-owned binaries.
   The watchdog service has no syscall filter because `systemctl` failed under
   the tested filter; filesystem, capability and address-family limits remain.
5. The system depends on a reliable host clock for the initial age and SQLite
   timestamps. Monotonic deltas and persisted maximum age mitigate, but do not
   eliminate, clock and storage faults.
6. Docker/Compose stop/start and signed installer integration are not
   homologated. Do not mount the Docker socket into LiveDock.

## 15. Disposition

The watchdog is implemented and qualified on DEV, including automatic
containment, persistent blocking, host reboot, selective-preservation and
manual resume. The first `main` publication remains BETA.1 and is not approved
by this report. Production approval requires review of this evidence, an
explicit decision on the residual DoS/availability tradeoff and completion of
the Alpha.3E.2 signed installation/update integration, including watchdog
state preservation and recovery tests.

Local final state after review: branch
`agents/alpha-03e1-operational-security`, base `cef710a`, original code commit
`ef912db` plus the review correction commit, clean worktree. Two checkpoints remain on DEV: the verified pre-change schema 8
checkpoint and the verified final schema 9 checkpoint. No push, PR, merge,
remote CI, tag, release or production change occurred.

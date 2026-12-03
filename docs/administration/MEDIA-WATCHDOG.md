# Operational media watchdog

The watchdog is a native, local safety component. It is not a video server, a
second control plane or a replacement for selective MediaMTX reconciliation.
It contains the **global** fallback: if a critical authorization change cannot
be confirmed within the tolerance, media distribution is stopped and requires
an administrator to resume it.

## What it does and does not do

- It reads pending revocation scopes directly from LiveDock SQLite in
  read-only mode. It does not need the LiveDock Server process or its HTTP API.
- It stops only `mediamtx.service`, through a fixed root helper. It does not
  execute shell commands, arbitrary units or user-provided paths.
- It does not stop media merely because the Control API is down. It does not
  stop media for browser logout, session expiry or routine device credential
  renewal.
- It does not restart MediaMTX after containment. A restart loop is never a
  security policy.
- It does not claim a universal 30-second delivery bound. Buffered media and a
  failed watchdog remain outside the measured behavior.

## States

| State | Meaning |
|---|---|
| Clear | No critical pending scope. Normal playback. |
| Pending | A critical scope is being reconciled inside the tolerance. |
| Contained | A critical scope exceeded the tolerance; media was stopped and the persistent marker blocks restart. |
| Containment unconfirmed | The stop request was issued but systemd did not confirm MediaMTX inactive. Treat as an incident. |
| Unavailable/unknown | No recent watchdog status. Do not treat supervision as working. |
| Invalid state | Missing/corrupt/foreign state; MediaMTX start is blocked by the guard. |

Administrative revocation, camera permission removal and permanent managed
disconnect retire access and can create critical scopes. Web logout or expiry,
Web grant cleanup and managed playback credential rotation create routine
scopes. Pagination and MAIN/SUB changes act on player sessions.

The Control API probe runs every five seconds. The reconciler requires two
clean scans and a minimum 15-second settling interval before removing a pending
scope. A reachable Control API and a critical pending scope can coexist during
this interval. Pending scopes retain their age across an outage. The watchdog
uses the configured tolerance, 30 seconds by default, and requires manual
resume after confirmed containment.

## Configuration

The installed unit sets these values:

| Variable | Default | Bounds |
|---|---|---|
| `LIVEDOCK_WATCHDOG_DB` | `/var/lib/livedock/livedock.db` | absolute existing SQLite path |
| `LIVEDOCK_WATCHDOG_STATE_DIR` | `/var/lib/livedock-watchdog` | absolute path |
| `LIVEDOCK_WATCHDOG_RUNTIME_DIR` | `/run/livedock-watchdog` | absolute path |
| `LIVEDOCK_WATCHDOG_TOLERANCE` | `30s` | 15s–10m; invalid values fail startup |
| `LIVEDOCK_WATCHDOG_API_ADDR` | `127.0.0.1:9997` | host:port used only by manual resume |

The evaluation interval is fixed at two seconds. Changing the tolerance does
not silently change the confirmation interval. A configuration that cannot
enforce containment is not accepted as “disabled”; a failed unit is reported
as unavailable, and the MediaMTX guard still enforces an installed contained
state.

## Privileges and files

- `livedock-watchdog` service account: no shell, no home, no root, no master
  key, no API password, no camera plaintext.
- `livedock-db` group: read/traverse only for the SQLite database and WAL/SHM.
- `/var/lib/livedock-watchdog`: sticky, root:livedock-watchdog. The install
  marker and the authoritative containment marker/lock are root-owned; the
  unprivileged watchdog cannot remove or rewrite them. Its own state is
  separate.
- `/run/livedock-watchdog`: status and fixed stop request/result files, no
  secrets.
- `livedock-watchdog-apply.service`: root, one-shot, only the fixed MediaMTX
  stop and the root containment lock; triggered by a path unit.
- MediaMTX drop-in: `ConditionPathExists=!` plus a root guard that rejects
  missing, corrupt, foreign or contained state.

The watchdog service is sandboxed with `NoNewPrivileges`, an empty capability
set, strict read-only filesystem, no devices, no home, and only Unix/Netlink
sockets. It has no syscall filter because the tested systemd client needs
calls that the filter blocked; this is a documented residual hardening item.

## Install or update

The [coordinated native lifecycle](NATIVE-LIFECYCLE.md) installs the watchdog
and helper from the same signed bundle as Server and MediaMTX. MediaMTX only
starts once the Server, apply path and current watchdog are ready. Install,
update and binary rollback never clear an existing containment. Keep the
component-only `server/scripts/install-watchdog.sh` for legacy development
hosts. Compose is not homologated for automatic containment.

## Manual resume

```sh
sudo systemctl stop livedock-watchdog.service
sudo /opt/livedock/livedock-watchdog resume --confirm --reason "<incident>"
sudo systemctl start livedock-watchdog-apply.path
```

Before the command, verify the incident and current authorization data. The
command checks host identity, state validity, SQLite schema/integrity, Server
health and that MediaMTX is stopped. It clears the marker, starts MediaMTX,
waits for the Control API and up to 60 seconds for pending scopes. Any failure
re-contains without a restart loop. After success, verify authorized playback
and refusal of the revoked credential.

Resume refuses to run during native maintenance or when a deployment or
offline restore review is pending. Resolve the journal first; do not remove
containment files to bypass review.

For missing/corrupt state, `--recover` is required only after manual
verification. It is not an automatic response to a Control API recovery.

## Failure behavior

- **No pending:** playback continues during a Control API outage.
- **Routine pending:** tracked and shown, but no global stop.
- **Critical pending:** containment after tolerance; first re-read prevents a
  confirmed scope from stopping everyone.
- **Database read failure:** last known age is retained; a known critical
  scope can still contain. With no known critical scope the state is unknown,
  not “safe”.
- **State write/disk failure:** stop is still attempted; marker and guard are
  defense in depth. Inspect the host.
- **Watchdog stopped/crashed:** status becomes stale; a previously confirmed
  marker still blocks MediaMTX, but uncontained supervision has no guarantee.
  Restore the unit manually and investigate before resuming.
- **Clock change:** monotonic deltas and persisted maximum age reduce the
  effect; initial wall time and SQLite timestamps still matter.
- **Queue saturation:** separate critical/routine caps reject new mutations;
  no automatic eviction. Treat as an operator incident.

## Residual risks

A device holder can force a global stop during an existing Control API outage
by revoking its own device; this is a deliberate lost-device tradeoff. All
automatic containment is intentionally disruptive to every viewer. The
watchdog can fail, the host clock can be wrong, the root helper is a fixed
privileged component, and the 30-second policy is not a universal delivery
bound. Production approval requires review of this evidence and an explicit
decision on these tradeoffs.

[Português](MEDIA-WATCHDOG.pt-BR.md)

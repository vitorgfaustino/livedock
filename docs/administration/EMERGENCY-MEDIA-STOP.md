# Emergency media stop

This is a local administrator operation. It stops new media delivery for **all**
viewers served by this MediaMTX instance. The LiveDock Server, its SQLite state,
and the camera origins remain untouched. Use it if selective closure is not
confirmed and residual exposure is unacceptable. Do not use a restart loop.

## Automatic containment

The native watchdog can perform the same global stop automatically when an
**unconfirmed critical revocation** is older than the configured tolerance
(default 30 seconds). It does not stop media merely because the Control API is
unavailable, and browser logout or routine device credential renewal does not
count as critical. A confirmed containment writes a persistent marker and
MediaMTX cannot start, including after boot, until an administrator resumes it.
See [the watchdog procedure](MEDIA-WATCHDOG.md). Automatic containment is not
a universal delivery bound; already-buffered media and a failed supervisor
remain outside it.

## Native installation

1. Confirm the host and the intended `mediamtx.service` instance. If possible,
   confirm that the access change committed and note the oldest pending age in
   **Gateway**. If the Server is down, do not delay emergency containment just
   to reach the panel.
2. From an authorized administrative terminal, record the action and stop only
   the gateway:

   ```sh
   sudo logger -t livedock-operator 'Emergency media stop requested'
   sudo systemctl stop mediamtx.service
   sudo systemctl show mediamtx.service -p ActiveState -p SubState -p MainPID
   ```

3. Check that the unit is inactive and `MainPID=0`. On the reference installation
   check the TCP listeners for RTSP, HLS and WHEP, and the UDP listener for ICE.
   Use the actual configured ports and confirm that there is no alternate gateway
   delivering this traffic. None of these checks needs the Control API.

   ```sh
   sudo ss -lnt '( sport = :8554 or sport = :8888 or sport = :8889 )'
   sudo ss -lnu '( sport = :8189 )'
   ```

4. Verify that an existing RTSP reader receives no more interleaved RTP, an
   established WebRTC peer stops increasing its inbound RTP byte count, and a
   fresh HLS segment request cannot obtain new upstream data. Try reconnecting
   with an otherwise authorized test identity. Count new transport bytes, not
   video displayed from client or proxy buffers. Record time of last new data
   and the refused reconnect separately.

Do not grant `sudo` to the `livedock` service account. The Web application does
not run these commands. Keep the manual action in the local operator journal;
do not copy logs containing identities, addresses or media URLs into reports.

## Controlled return after automatic containment

Do not start MediaMTX with `systemctl start` while the watchdog marker exists;
systemd will refuse it. Use the local administrator procedure:

```sh
sudo systemctl stop livedock-watchdog.service
sudo /opt/livedock/livedock-watchdog resume --confirm --reason "<incident>"
sudo systemctl start livedock-watchdog-apply.path
```

The command verifies host identity, root lock, SQLite integrity, the Server and
a stopped MediaMTX before clearing the marker, then waits for pending scopes to
close. It starts and verifies the watchdog service and the apply path. If any
post-start check fails it re-contains. A missing or corrupt state requires
`--recover` only after manual verification. Do not use `--recover` merely
because the Control API returned.

## Controlled return after a manual stop

- While media is stopped, verify the committed authorization changes in
  LiveDock and correct the Control API fault without exposing its listener.
  If the Server is down, bring it up and verify its database first. Do not
  restore a pre-revocation database merely to clear the alert.
- When the incident owner approves, run `sudo systemctl start mediamtx.service`
  only when the watchdog reports clear and no containment marker exists.
  Wait for the authenticated Control API check, path reconciliation and pending
  closure confirmation. Dynamic paths are republished from SQLite. Validate
  playback with an authorized test reader and denial with the revoked reader.
- Record the confirmed stop and approved return with `sudo logger -t
  livedock-operator`. A failed verification is a reason to keep media stopped
  or escalate to the administrator, not to restart repeatedly.

With the reference Compose profile, the equivalent administrative operation is
to stop only the `mediamtx` service with `docker compose stop mediamtx`, verify
the container state and transport, then explicitly `docker compose start
mediamtx`. Use the actual Compose project and its arguments. Do not grant the
Server access to the container engine socket. This phase does not qualify a
Docker stop/recovery.

[Português](EMERGENCY-MEDIA-STOP.pt-BR.md)

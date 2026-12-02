# LiveDock administrator recovery

This guide covers local recovery of an administrator account on a self-hosted
LiveDock Server. It applies to native Linux installations and to the supported
Docker Compose profile. It does not cover camera credentials, device tokens or
remote account recovery.

A Portuguese version is available at
[ADMIN-RECOVERY.pt-BR.md](ADMIN-RECOVERY.pt-BR.md).

> Use only on a host you administer. The commands stop the Server, read the
> SQLite database and replace an Argon2id password hash. They do not print the
> password or write it to a log. Never paste a password into chat, an issue, a
> shell variable or a command argument.

## 1. Identify the installation

### Native

Default paths:

```text
/opt/livedock/current/bin/livedock-admin
/etc/livedock/server.env
/etc/livedock/master.key
/var/lib/livedock/livedock.db
/var/lib/livedock/livedock.db-wal
/var/lib/livedock/livedock.db-shm
/var/log/livedock/
/var/backups/livedock/
```

Confirm the database path in `/etc/livedock/server.env` (`LIVEDOCK_DB`) and the
service name:

```bash
systemctl status livedock-server
grep '^LIVEDOCK_DB=' /etc/livedock/server.env
```

### Docker Compose

The Compose profile mounts the database under the state directory configured by
`LIVEDOCK_STATE`:

```text
${LIVEDOCK_STATE}/database/livedock.db
${LIVEDOCK_STATE}/master.key
${LIVEDOCK_STATE}/server.env
```

Confirm the mount and the service name:

```bash
docker compose -f deploy/compose.yml config
docker compose -f deploy/compose.yml ps
```

The container image is `scratch` and contains only the Server binary. It does
**not** include `livedock-admin`. Use the static binary from the matching
release bundle on the host, against the bind-mounted database, as described in
section 7.

## 2. Access requirements

- Root or an account allowed to stop/start the service and read/write the
  database and master key.
- A local interactive terminal. Do not run the password prompts through a
  pipeline, CI job, remote automation or an AI agent.
- The `livedock-admin` binary for the host architecture (AMD64 or ARM64).
- Enough free space for a consistent database backup.

## 3. Back up before recovery

Stop the service so the database is not written while it is copied:

```bash
sudo systemctl stop livedock-server
```

Create a root-only backup directory and copy the database, master key and
environment file:

```bash
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
BACKUP="/var/backups/livedock/manual/$STAMP"
sudo install -d -o root -g root -m 0700 "$BACKUP"
sudo cp -a /var/lib/livedock/livedock.db "$BACKUP/livedock.db"
sudo cp -a /etc/livedock/master.key "$BACKUP/master.key"
sudo cp -a /etc/livedock/server.env "$BACKUP/server.env"
sudo chmod 0600 "$BACKUP"/*
sudo chown root:root "$BACKUP"/*
```

If `sqlite3` is available, prefer the online backup API before stopping or use
it on the copy:

```bash
sqlite3 "$BACKUP/livedock.db" 'PRAGMA integrity_check;'
```

Record checksums:

```bash
sudo sh -c "cd '$BACKUP' && sha256sum livedock.db master.key server.env > SHA256SUMS"
sudo chmod 0600 "$BACKUP/SHA256SUMS"
```

Do not commit the backup, master key or environment file. Store the backup on
encrypted, access-controlled media.

## 4. Verify the current password

Run as root (or the service owner) on the host:

```bash
sudo /opt/livedock/current/bin/livedock-admin \
  -db /var/lib/livedock/livedock.db \
  -username <administrator> \
  -verify
```

The tool reads the password from the terminal without echo and prints only:

```text
PASSWORD_MATCH=yes
```

or

```text
PASSWORD_MATCH=no
```

If it matches, restart the service and investigate the client, saved
credentials, Unicode normalization or autofill. Do not reset unnecessarily.

## 5. Reset the password

Reset only after confirming the account and with the service stopped:

```bash
sudo /opt/livedock/current/bin/livedock-admin \
  -db /var/lib/livedock/livedock.db \
  -username <administrator> \
  -reset
```

The tool:

1. asks you to type `RESET`;
2. reads the new password and confirmation without echo;
3. validates the 12–128 character policy;
4. writes a new Argon2id hash;
5. revokes the user's Web sessions in the same transaction;
6. does not change cameras, permissions, devices or other users.

There is no Web password-reset endpoint and no automatic reset. The password is
not logged.

## 6. Restart and validate

```bash
sudo systemctl start livedock-server
sudo systemctl status livedock-server
curl -fsS http://127.0.0.1:8080/healthz
```

Then:

1. Open the HTTPS reverse proxy and sign in with the new password.
2. Confirm that cameras, permissions and other users are unchanged.
3. Open `/devices` and review paired devices.
4. Confirm that old Web sessions are no longer valid.

## 7. Docker Compose (not homologated)

This release does **not** provide a tested in-container recovery path. The
Server image is `scratch` and does not contain `livedock-admin`; do not try to
`docker exec` into it. The host-side fallback below is guidance for an isolated
staging environment, not a supported production procedure. Validate it before
relying on it.

1. Stop the Server container so SQLite is not being written:

   ```bash
   docker compose -f deploy/compose.yml stop server
   ```

2. Use the `livedock-admin` binary from the matching release bundle for the
   host architecture. The binary is static and does not need the container
   runtime:

   ```bash
   sudo ./bin/livedock-admin-linux-amd64 \
     -db "${LIVEDOCK_STATE}/database/livedock.db" \
     -username <administrator> \
     -verify
   ```

3. Back up the database, master key and environment file from
   `${LIVEDOCK_STATE}` before a reset, as in section 3.
4. Run `-reset` with the same database path.
5. Restore ownership if the host-side tool changed it. The Server container
   runs as UID/GID `10001:10001`; the database must remain readable and writable
   by that user. Do not recursively change the ownership of the whole state
   directory without checking the Compose documentation.
6. Start the container:

   ```bash
   docker compose -f deploy/compose.yml start server
   docker compose -f deploy/compose.yml ps
   ```

7. Validate health and login through the HTTPS reverse proxy.

The host-side Compose fallback has not been homologated for production. The
native installation is the supported recovery path in this release. Validate
the Compose fallback in an isolated staging environment before using it.

## 8. Impact of a password reset

| Access | After reset |
|---|---|
| Web sessions of the user | **revoked** in the same transaction |
| Password hash | replaced with a new Argon2id hash |
| Cameras | preserved |
| Camera permissions | preserved |
| Other users | preserved |
| Managed devices | preserved |
| Device Access Tokens | **remain valid** until expiry or explicit revocation |
| Refresh Tokens | **remain valid** until expiry or rotation |
| RTSP credentials | **remain valid** until expiry or explicit revocation |
| Master key and `server.env` | not changed |
| Web sessions of other users | not changed |

A password reset does **not** revoke paired devices or previously issued
tokens. If the account may be compromised, after signing in:

1. open `/devices`;
2. revoke every device that is not explicitly trusted;
3. confirm that the corresponding RTSP/HLS/WebRTC sessions were revoked;
4. rotate any camera credential that may have been exposed;
5. review Server logs for unexpected access;
6. consider rotating the master key only with a documented migration and
   backup, because it re-encrypts stored secrets.

## 9. Rollback

If the reset causes an unexpected problem, stop the service and restore the
database backup:

```bash
sudo systemctl stop livedock-server
sudo install -o livedock -g livedock -m 0600 \
  /var/backups/livedock/manual/<timestamp>/livedock.db \
  /var/lib/livedock/livedock.db
sudo rm -f /var/lib/livedock/livedock.db-wal /var/lib/livedock/livedock.db-shm
sudo systemctl start livedock-server
```

For Compose, stop the Server container, restore the database under
`${LIVEDOCK_STATE}/database/`, preserve UID/GID `10001:10001`, and start the
container again.

Restoring the database also discards writes made after the backup. The
`master.key` and `server.env` backups are only needed if configuration changed;
restoring them unnecessarily can make existing encrypted data unreadable.

## 10. Limitations

- The original password cannot be recovered; it can only be verified or
  replaced.
- The tool does not revoke Access Tokens, Refresh Tokens or RTSP credentials by
  default.
- The tool does not provide remote recovery, e-mail reset or security questions.
- The cause of a credential mismatch is environment-specific and must be
  investigated separately.
- Do not use real administrator names, passwords, hashes or backup paths in
  documentation, issues or examples.

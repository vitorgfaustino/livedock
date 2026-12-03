# Native LiveDock operations

[Português](NATIVE-LIFECYCLE.pt-BR.md) · [First install](../server/INSTALLATION.md)

## Check, update and roll back

```sh
sudo livedock-update check /path/to/release-set
sudo livedock-update install /path/to/release-set
sudo livedock-update rollback
sudo livedock-update rollback <version>
```

`check` verifies the local native input and reports the installed and available
versions, source commit, promotion, key ID, architecture, supported schema and
watchdog status. It does not activate a release. Optionally put one absolute
local release-set path in root-owned `/etc/livedock/release-source`; no URLs,
tokens or shell syntax. The directory can be supplied by a separate read-only
download process. Direct Gitea/GitHub transport is not implemented or
homologated. There is no automatic update.

`install` verifies the set, asks for `YES`, checks schema and available space,
then stops MediaMTX before the other components. It takes a checkpoint before
switching the binary slot, units and drop-ins. Existing data/configuration is
not replaced. A same-version reinstall requires identical signed input.
Existing installations must already use schema 9 and the expected watchdog
layout. Other schemas do not migrate automatically.

### First BETA.1 → BETA.2 update

After release approval, use the native signed BETA.2 set for the host
architecture. Confirm the running BETA.1 version, save and verify a checkpoint,
and run `livedock-update check` before the maintenance window. Install the
verified set with `livedock-update install` and confirm `/healthz`, gateway and
watchdog health and authorized playback. Verify persisted configuration, camera
permissions, Android updates and pending revocations against the pre-update
inventory. Retain the signed BETA.1 set and its verified checkpoint. On failure,
follow the rollback and containment procedures on this page.

For Android, inspect the published APK metadata for `app.livedock.android`,
VersionCode 5 and the same signer as the installed BETA.1 (code 4). Upload and
publish the approved APK on the configured Server channel. The app downloads
the authenticated artifact and opens the Android installer for user confirmation.
Verify that the managed session, Standalone catalog, Keystore and preferences
are retained. A lower VersionCode cannot replace the installed APK in place.

### Existing installations

Before adopting a legacy host, identify the running Server from `/healthz`
and the effective systemd executable, including drop-ins. Compare both with
the installed executable's `--version` and the `current` slot. If they
disagree, stop and verify a private offline checkpoint of the actual
installation before reconciling metadata. Do not guess from a directory name
or treat an unsigned legacy slot as a rollback target.

Rollback lists the retained prior coordinated release. Activation rechecks
that release using the **current** trusted key, pin and revocation list.
Rollback keeps the current database, including access changes, pending
revocations and VersionCode history. It also keeps current configuration and
watchdog state. It cannot activate an unsigned legacy slot or an incompatible
schema. Manage trust offline; never restore an older `trust/` directory.

After a successful activation, verify authorized playback and denial of a
revoked test identity. Server readiness and authenticated loopback Control API
checks are not proof that a particular stream can play. If an immediate
RTSP probe returns 400 during path reconciliation, recheck actual playback;
do not count that response as denial of a revoked identity. If the host is
contained, expect the API to be offline. Use the
[watchdog procedure](MEDIA-WATCHDOG.md) only after review.

## Recover an interrupted deployment

`/opt/livedock/.deployment` records the operation and old/target versions.
While it exists, the MediaMTX boot gate stays closed. A volatile permit is used
only for the supervised health trial; it does not survive reboot. Do not delete
the journal to force activation.

- Before the journal and slot switch, input verification/preflight errors do
  not change the running services or authorization data. An inactive slot may
  have been retained; leave it in place until you investigate.
- After the journal, fix the reported configuration or service issue, then run
  `sudo livedock-update recover` to retry the recorded signed target. Supply
  the previous version explicitly to recover with that signed, schema-
  compatible release. A recovered update to the target still records its
  original signed predecessor for rollback. Recovery never copies an older
  database.
- For an incomplete first install with no installed command yet, use the
  independent `update-release.sh recover` bootstrap with its trusted verifier
  and trust options if the trust store has not yet been installed. An
  incomplete first installation without a retained signed source, an
  incompatible schema or legacy rollback needs offline assistance. For a
  restore journal, use the restore procedure below.

The same maintenance lock covers install, backup, rollback, recovery, APK
quarantine and administrative resume. The root containment helper remains
available to stop media.

## Checkpoint and restore

```sh
sudo livedock-backup create
sudo livedock-backup verify checkpoint.XXXXXXXX
sudo livedock-backup restore checkpoint.XXXXXXXX
```

`create` stops the services to exclude concurrent uploads and state changes,
consolidates the WAL through SQLite, verifies integrity and foreign keys,
checks if the master key decrypts origin records, and checks the name, size
and hash of each APK referenced by SQLite, including archived records. A
successful checkpoint under `/var/backups/livedock` includes the DB, `updates/`,
master key, Server/MediaMTX configuration, watchdog state and markers, systemd
files and release references. The manifest records host identity, versions,
schema, containment, file checksums, modes and ownership. It is **not signed**;
root-only storage is the checkpoint trust boundary. The corresponding release
is verified separately with Ed25519. Do not copy backups to a development
machine or into Git.

Restore requires the signed release corresponding to the checkpoint, on the
same installation identity. Before changing data, it creates and verifies a
safety checkpoint of the current state and records it, with its manifest
checksum, in the deployment journal. It retains the previous directories
locally and does not replace current trust, current watchdog state or root
containment markers. The checkpoint includes watchdog state and unit copies
for offline inspection and recovery; they are not blindly applied to the
live host.

SQLite page/header differences alone do not imply a change in authorization.
If the stopped DB's schema or rows, or the current configuration, cannot be
proven equal to the requested checkpoint, the requested data is restored on
disk, but both Server and MediaMTX remain blocked under `.restore-review`;
exit status 2 means offline review is required.

While blocked, review later revocations, access changes, VersionCode history
and security configuration against the retained directories. When inspecting
a sealed checkpoint database directly, use a read-only copy or SQLite
immutable mode. A normal SQLite read-only connection can add WAL sidecar
files to the checkpoint and invalidate its inventory. To discard the held
state and reinstate the data that was current just before the restore:

```sh
sudo livedock-backup verify checkpoint.XXXXXXXX
sudo livedock-backup restore checkpoint.XXXXXXXX
```

Use only the checkpoint named in the `Restore recovery` message. The tool
verifies the same signed release, checkpoint and journal binding. After
`YES`, it restores that checkpoint and runs the startup checks. It respects
current containment and the prior media state. It does not approve the older
snapshot for use. `livedock-update recover` does not handle restore journals.

If a restore is interrupted, run the same command with the recorded
checkpoint. A `verified` journal means equivalence was proven and only restart
verification remains; an `offline-review` journal requires the review above.
An interruption while the safety checkpoint is being created leaves no journal
and no data change; the services stay stopped but start normally at boot.
A journal from an older release with an unreported or `stopped` restore phase
is refused by the native tool. Keep both services stopped and escalate; do not
delete the journal or the hold. Cross-host restore is not supported.

Keep the active release and its signed source, the latest eligible previous
release, a verified recovery checkpoint and any incident/operator-protected
checkpoints. The tooling does not delete old releases or checkpoints.

## APK storage

`sudo livedock-backup apk-diagnose` reports counts, reasons and eligible bytes.
`sudo livedock-backup apk-quarantine` repeats the scan while the Server is
stopped and asks for separate confirmation before moving eligible files into
a private directory on the same filesystem. Only a content-addressed APK
whose name matches its hash and has no DB reference, or an old Server-generated
upload part confirmed inactive by the stopped service, is eligible. Unknown
files and all referenced versions are left alone. Quarantine does not free
space until an administrator reviews and removes its contents separately.
Diagnosis also stops the services; schedule it as maintenance even if you
do not intend to quarantine anything.

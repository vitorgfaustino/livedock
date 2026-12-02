# Native release lifecycle decision

## Decision

Ship one coordinated slot per native architecture. Keep the existing Ed25519
release manifest as the only release signature. The native verifier selects
the host archive and signed inventory, copies and bounds the bytes before it
checks their hash, and extracts without running archive members. Keep the
original signed native source so a later rollback can be evaluated against
current trust without a forge connection.

Use stopped SQLite checkpoints rather than copying a live WAL or introducing
a backup daemon. Keep all authorization writes and APK versions with the
current SQLite database during binary rollback. Treat data restore as a
distinct recovery action that does not imply authorization to open either
the Server or MediaMTX. Preserve watchdog state and trust outside the binary
slot. Every restore records a verified safety checkpoint before the journal;
reconciliation of divergent security data is administrative and offline.

## Ordering and failure boundaries

The maintenance lock serializes operations on one host. A persistent journal
blocks MediaMTX at boot while a deployment is incomplete. Health tests use a
volatile marker plus the normal watchdog start guard; a reboot drops the
volatile permit. systemd finishes the Server's readiness step before the
watchdog opens the database. Starting MediaMTX still requires current
watchdog status and an active apply path. Root-owned files and a protected
release path are the boundary for privileged systemd actions.

Schema 9 is the only supported existing schema in this phase. Future schema
transitions need a declared compatibility range and evidence that the
candidate does not undo authorization changes. It is safer to refuse an
unknown schema or installation identity than to fall back to an old database.

## Dependencies

No new Go modules or production daemons are required. Use the existing SQLite
driver and operating-system tools, including coreutils, OpenSSL, systemd,
util-linux and iproute2. Git, Go and Python are build/assembly dependencies
only. Local source is the supported distribution path; remote provider
authentication is outside the target installer.

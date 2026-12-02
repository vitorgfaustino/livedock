# Android updates through the LiveDock Server

Status: Alpha.3C was integrated in `8f217415` (PR #7). See the
[Alpha.3D.1 report](../audits/ALPHA-03D1-SECURITY-STABILITY.md) for validation.
The official Android release key remains offline.

Portuguese version: [ANDROID-UPDATES.pt-BR.md](ANDROID-UPDATES.pt-BR.md).

## 1. Decision and responsibility

The LiveDock Server is a private update distributor administered by the owner of
the installation. It is **not** an application certification authority.

The administrator is responsible for publishing APKs from a trusted origin. The
Server checks ZIP structure, the declared Android manifest metadata and the
file's SHA-256. It does **not** verify the APK signature, does not extract or
authenticate a signing certificate, and does not certify that an APK is official
or safe.

The definitive cryptographic validation of the signature remains with the native
Android installer, complemented by the LiveDock APP's independent identity and
integrity checks. The APP does not implement its own APK signature parser.

This decision replaces the previous requirement to implement and audit a custom
v2/v3 parser in the Server. The historical Alpha.3C commits are preserved, but
the simplified Server does not ship that verifier.

## 2. Trust model

| Component | Trusted for | Not trusted for |
|---|---|---|
| Administrator | Choosing the APK origin and publishing deliberately | Proof that an APK is official or malware-free |
| LiveDock Server | Structure/metadata checks, SHA-256, authorization, storage | Signature verification, certificate authenticity, malware analysis |
| Android APP | Independent identity match, hash/size/package/version checks | Replacing the platform installer's final signature check |
| Android package installer | Final cryptographic signature verification and install policy | Choosing the correct release policy |
| Device telemetry | Declared installed version | Cryptographic proof of the installed APK |

SHA-256 proves correspondence between the bytes served by the Server and the
reference the administrator uploaded. It does not prove who signed the APK or
that its origin is trustworthy. Signature identity is checked on Android against
the installed application; the installer performs the final acceptance.

## 3. Server validation policy

The Server keeps these checks:

- ZIP structure, entry names, duplicate entries, unsupported compression and
  encrypted entries;
- single-disk ZIP, at most 65,534 entries and a 16 MiB central directory.
  Records, offsets and lengths are checked before allocating ZIP entries.
  ZIP64 and ambiguous directory layouts are rejected;
- uncompressed sizes and a zip-bomb compression-ratio check;
- decompressed `AndroidManifest.xml` of at most 2 MiB, with bounds on chunk and
  attribute counts, string-pool offsets and lengths, and expanded XML size
  before invoking `androidbinary`;
- package exact match against `LIVEDOCK_ANDROID_PACKAGE` (default
  `app.livedock.android`);
- VersionName, VersionCode, minSdk and targetSdk;
- debuggable and testOnly rejection;
- AAB and split APK rejection;
- per-file size limit, streamed SHA-256 and size consistency;
- downgrade prevention at publication and reuse of the same VersionCode with
  different content;
- temporary file cleanup and private atomic storage.

The Server does **not**:

- parse the APK Signing Block or v1/v2/v3/v4 signatures;
- verify RSA/ECDSA signatures or Android content digests;
- require the original LiveDock certificate;
- extract a certificate for display or policy decisions;
- claim that an APK is authenticated, official or cryptographically safe.

The manifest parser is `github.com/shogo82148/androidbinary` v1.0.6 (MIT). It is
used only for binary AndroidManifest.xml decoding. No Java/JDK, `apksigner` or
external crypto verifier is added to the production Server.

## 4. Storage and limits

Native default:

```text
/var/lib/livedock/updates/        mode 0700, owned by livedock
  <sha256>.apk                    mode 0600, server-generated name
  .upload/upload-*.part           temporary uploads, mode 0600
```

`LIVEDOCK_UPDATES_DIR` changes the path. Compose receives it inside the
persistent `/var/lib/livedock` volume; no separate infrastructure is required.
The directory is never a static Web root.

- upload is streamed; the APK is never loaded entirely into memory;
- `LIVEDOCK_UPDATE_MAX_BYTES` defaults to 128 MiB;
- `LIVEDOCK_UPDATES_MAX_TOTAL_BYTES` defaults to 2 GiB and covers stored APKs,
  abandoned partials and in-flight reservations until commit or cleanup;
- free-space margin is checked with `Statfs` and accounts for the unwritten
  portion of other reservations in this Server process. It cannot reserve
  disk space against unrelated writers;
- SHA-256 is computed while receiving and rechecked on disk;
- final name is the server-generated SHA-256;
- publication rechecks file existence, size, hash, structure and metadata;
- temporary files older than 24 hours are removed at startup;
- upload and publication share validation slots
  (`LIVEDOCK_UPDATE_CONCURRENCY`, default 2); uploads take a slot before
  streaming the APK;
- SQLite stores metadata only, never APK BLOBs;
- path traversal, symlinks and non-regular files are rejected.

## 5. Data model

Migration 6 introduced the update tables. Migration 7 removes the obsolete
`cert_fingerprint` column, replaces the old validation text with a precise
`metadata_summary`, and preserves existing rows. This gives explicit
compatibility for local/test databases created before the simplification.

Final fields include:

- channel, package, VersionName, VersionCode, SHA-256, size, minSdk, targetSdk;
- server file name, release notes, status, metadata summary;
- uploader and timestamps; one recommendation per channel; audit records;
- declared device version/Android/SDK/update state.

States are `draft`, `published`, `withdrawn` and `archived`. Publishing a newer
version withdraws the previous recommendation in one transaction. A lower or
equal VersionCode cannot replace it. Unique constraints prevent a different
artifact with the same VersionCode and duplicate SHA-256 uploads. Deletion is
restricted to drafts that were never published; published/withdrawn versions can
be archived, preserving their VersionCode and audit history. Withdrawal does not
uninstall the app; it removes availability for new downloads.

Users referenced by an upload or update audit event cannot be deleted.
Disable the account to retain the historical actor. A refused deletion does
not revoke the account's sessions or devices. No schema change is required.

## 6. API and authorization

Device routes:

- `GET /api/v1/devices/updates`
- `GET /api/v1/devices/updates/{id}/download`
- `POST /api/v1/devices/update-status`

They require the existing Managed Bearer token and recheck token expiry,
revocation, user state and publication on every request. `Range` is supported and
every range request is authorized separately. The Server rehashes the whole
APK before serving any bytes, including on `HEAD` and Range. Tokens are never accepted in query
strings or logged.

The metadata contains package, version, SHA-256, size, minSdk/targetSdk and notes.
It deliberately does not contain a certificate fingerprint or a
“Server-verified signature” claim.

Administrative routes require an administrator session and CSRF. In the HTML
multipart form, CSRF, origin confirmation and optional notes must precede the
file. The API uses the `X-CSRF-Token` header and accepts confirmation in the
`X-LiveDock-Trust-Confirmed: true` header or a field before the file. Prelude
reads are bounded to 64 KiB. Authorization, origin confirmation, capacity and
concurrency are checked before opening a temporary file.
Without a declared request length, the full configured file limit is reserved.
A declared length is only a conservative reservation ceiling; the actual
streamed file size is always enforced. A buffering reverse proxy may already
have received or spooled the body. Publication, withdrawal, archive, note
editing and draft deletion remain manual and audited.

## 7. Android flow

1. The APP checks for updates in the foreground, with a 24-hour minimum interval
   and backoff; there is no permanent service or aggressive polling.
2. The check uses the encrypted Managed session. A 404 from an older Server is
   reported as “updates not supported”, not as an invalid session.
3. A discreet indicator appears on the update icon/menu. No dialog, overlay or
   playback interruption is created.
4. The update screen shows the installed version, available version, size, notes
   and progress, with **Baixar e atualizar**, **Cancelar download** and
   **Agora não**.
5. Download is HTTPS-only, validates the TLS certificate normally, follows no
   redirect, enforces the declared size and SHA-256, checks free space and writes
   to private app storage.
6. Before installation the APP checks SHA-256, size, package, VersionCode,
   VersionName, minSdk and the signature identity reported by the Android
   package APIs against the installed application.
7. A read-only `FileProvider` URI for a verified APK opens the Android installer. The
   installer performs the final cryptographic verification and asks for explicit
   user confirmation.
8. A completed download is not shown as a completed installation. The app
   confirms the installed version in a later execution.

Cache and operations are scoped to the Managed server, account and device, not
the rotating token. Partial files lie outside the shared directory. A verified
APK survives retryable revalidation errors and is not overwritten by another
download while the installer may read it. After process death, partial
downloads are not resumed.

### PackageManager limitation

`PackageManager.getPackageArchiveInfo`/`signingInfo` provide the current signer
identity used for comparison and are part of the official Android API. This
query is not presented as a complete independent proof that the Server's copy was
cryptographically verified; the platform installer remains the definitive check.
The APP never trusts a Server-provided certificate or changes its trust anchor
based on a Server response.

## 8. Forks and debug builds

- The official LiveDock certificate and pin remain part of the release process
  (`docs/release/`, release scripts and maintainer signing), not a Server upload
  requirement.
- A fork can run its own Server with `LIVEDOCK_ANDROID_PACKAGE` set to its
  package and publish APKs signed with its own key.
- The APP compares the downloaded APK's package and signer identity with the
  installed app. A Server cannot remotely substitute another identity.
- The debug package remains isolated and cannot receive an APK for the official
  release package.
- Signing-key rotation is not implemented in this phase.

## 9. Revocation and withdrawal

- A withdrawn or replaced update is not offered to new requests.
- A revoked device, disabled user, expired token or removed session is rejected
  on the next request, including a new Range request.
- A download already streaming when withdrawal happens may finish; new requests
  are refused. The client revalidates before opening the installer.
- An APK already obtained can remain outside the Server's control. Withdrawal is
  not certificate revocation and does not uninstall anything. No remote deletion
  is promised.

## 10. Backup and restore

`/var/lib/livedock/updates/` is part of the Server state backup together with
SQLite and the master key. The Android signing key is never included. The Server
never serves a file merely because a database row exists: it checks the file
name, size and SHA-256 before download and also rechecks structure before
publication. A database restored without the
APKs leaves the affected versions unavailable and blocks publication instead of
serving inconsistent bytes. Alpha.3E must preserve this directory in its
update/rollback design.

## 11. Threat model

| Threat | Mitigation | Residual risk |
|---|---|---|
| Administrator publishes an untrusted or malicious APK | Permanent warning, explicit confirmation, audit trail | Administrator can still publish a bad APK; signature checks do not prove safety |
| Server storage is modified later | Content-addressed names, size/SHA-256 recheck, client hash check | Root on the Server can replace bytes; Android signature/installer checks fail closed |
| Third-party APK | Package/version/SDK/debug/split policy; Android identity comparison | Server metadata alone does not prove origin |
| Downgrade/replay | Strictly higher VersionCode in publish/client/installer; one recommendation | An already installed older APK cannot be remotely removed |
| Token theft or public link | Bearer authorization per request, no permanent public URL, revocation | A stolen valid token has normal token authority until revoked/expired |
| Path traversal/symlink | Server-generated names, private directory, regular-file checks | Local root compromise is outside the model |
| Upload/disk exhaustion | Per-file and aggregate limits, free-space check, bounded concurrency | Repeated authorized uploads can consume the configured quota |
| Backup mismatch | File/hash/structure revalidation; fail closed | Missing files block the affected versions |
| Client trusts Server metadata | Independent package/hash/version/signature-identity checks and installer | Platform/OS compromise is outside the model |
| Malicious Server changes trust anchor | APP compares to the installed app; no Server-provided pin | Signing-key rotation requires a reviewed future policy |

Not in scope: a compromised offline signing station, a compromised Android OS or
installer, malicious administrators with legitimate access, and key rotation.

## 12. Tests and resources

Automated coverage includes valid basic APKs, malformed/non-APK/truncated files,
invalid manifest, wrong package, debug, split/AAB layout, oversize policy,
duplicate VersionCode, downgrade, missing trust confirmation, corrupt stored
file, withdrawal, revoked device, expired token, CSRF, unauthorized upload,
path traversal, aggregate storage limit and Range downloads. Signed/unsigned
fixtures are used to confirm that the Server only checks structure/metadata and
does not claim signature verification.

Android JVM tests cover VersionCode comparison, compatibility and metadata
rejection. The instrumentation build covers JSON parsing, installed signer
identity reading and SHA-256; physical installation remains a maintainer
homologation activity.

## 13. Limitations and future work

- No official update was physically homologated in this phase.
- Server-side cryptographic verification and certificate pins were deliberately
  removed; this is a documented architectural decision, not a security claim.
- The Server cannot detect a malicious APK signed by an unknown key; Android's
  installer and the installed-app identity are the effective boundary.
- v3.1, signing lineage, key rotation, A/B updates, silent install, Kiosk and
  forced updates are out of scope.
- Telemetry is declared and not proof of device integrity.
- Alpha.3D remains responsible for its previously recorded Web/audio/
  reproducibility items. Alpha.3E must preserve this storage in rollback.

## 14. Related documents

- [Server API](../server/API.md)
- [Server installation and backup](../server/INSTALLATION.md)
- [Android distribution](../development/ANDROID-DISTRIBUTION.md)
- [Release signing](../development/RELEASE-SIGNING.md)
- [Alpha.3C report](../audits/ALPHA-03C-APP-UPDATES.md)

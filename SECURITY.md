# Security Policy

LiveDock is experimental, self-hosted software. No version has completed an
independent security audit and no version is recommended for direct exposure to
untrusted networks.

A Portuguese summary is available at [SECURITY.pt-BR.md](SECURITY.pt-BR.md).

## Reporting a vulnerability

Do not open a public issue for a suspected vulnerability.

Use the repository's **GitHub Security Advisories** page:

1. Open the repository on GitHub.
2. Select **Security** → **Advisories**.
3. Choose **Report a vulnerability**.
4. Provide the details listed below.

If private advisories are not enabled, contact the maintainers through the
private security contact listed in the repository profile. Do not send secrets
or camera credentials in the first message.

Include:

- affected component and version or commit;
- a description of the issue and its impact;
- reproduction steps or a minimal proof of concept;
- whether camera credentials, device credentials, sessions or private streams
  may be exposed;
- any suggested mitigation;
- whether you want public credit.

Do not include real camera URLs, credentials, private IP addresses, hostnames or
personal data. Use placeholders or a minimal synthetic test case.

A public disclosure timeline and a dedicated security mailbox have not been
established. The maintainers will coordinate disclosure after a report is
received. This document does not invent a channel that does not exist.

## Supported versions

There are no supported production releases yet. The repository contains the
experimental Android app, LiveDock Server, LiveDock Web and MediaMTX integration.
Fixes are applied to the active development branch. Older commits, forks and
unreleased artifacts are not supported.

## Security principles

- **Privacy by default.** Privacy Mode is a product requirement and is enabled
  by default. Its detailed behavior is still being specified.
- **No mandatory telemetry, advertising, analytics or cloud service.**
- **Credential isolation.** Camera credentials are scoped to an authorized RTSP
  endpoint and encrypted at rest with AES-GCM and an Android Keystore key. The
  active LiveDock Android package uses its own database, preferences, aliases
  and AAD. Credentials from the historical package are not imported.
- **Managed mode.** Sessions and catalogs are encrypted with a separate Android
  Keystore key. The account password is used once and is not persisted. Managed
  mode requires HTTPS with normal certificate validation.
- **Offline release signing.** Android release signing and Server manifest
  signing are maintainer-operated offline procedures. Private keys are never
  provided to CI, containers, the Server or AI agents. There is no debug-key
  fallback for an official release.
- **Independent Server authenticity.** Server binaries, native bundles,
  container archives and release manifests are authenticated by a detached
  Ed25519 signature. The verifier runs offline, checks the pinned public key,
  every SHA-256 and the Android homologation record. SHA-256 alone is not
  authenticity.
- **No publication credentials in CI.** Pull-request workflows use read-only
  permissions, no secrets and pinned actions. Candidate artifacts are untrusted
  until a maintainer signs and homologates them.
- **Local administration only.** `livedock-admin` is interactive, reads
  passwords from a terminal without echo, never accepts them in arguments,
  environment variables or files, and revokes Web sessions in the same
  transaction. There is no Web password-reset endpoint.
- **Input and URL hygiene.** Camera URLs are sanitized before storage; userinfo,
  query and fragment are not persisted as part of the camera URL. Logs must not
  contain credentials, tokens, full private URLs or persistent device
  identifiers.
- **Authorization separation.** Access to cameras is authorized per user and per
  device. Device API tokens and RTSP credentials are different secrets and are
  not interchangeable.
- **Standalone operation remains possible without a server.**
- **Versioned files are treated as potentially public.**

These principles do not replace authentication, authorization, transport
security, network isolation or backups.

## Known limitations

- The [native lifecycle](docs/administration/NATIVE-LIFECYCLE.md) requires an
  independently obtained bootstrap, revocation list and pinned Ed25519 public
  key. A signed package cannot replace its own trust anchor. Local checkpoints
  are sensitive and trust root, not an Ed25519 release signature. A checkpoint
  that cannot be proven to retain current access policy stays offline.

- **No stable release or independent audit.** The first official Beta,
  `0.1.0-beta.1`, is published. The Android app, Server, Web and Gateway have
  automated tests and manual homologation records, but no independent security
  audit.
- **Android signing.** The official `0.1.0-beta.1` APK is signed and published.
  The preserved Alpha artifacts keep their historical signatures. There is no
  unsigned distribution artifact. The debug package is signed with the Android
  debug key, labelled `LiveDock Dev`, and is not a distribution artifact.
- **Android developer verification.** The project does not register a Google
  developer account, pay Google fees, use Google Play or register the package.
  Distribution is by direct signed APK. On devices that enforce verification,
  installation may require the Android advanced flow. This is a device/OS
  limitation, not a project release blocker; LiveDock does not bypass device
  policy. An independent audit remains the gate before a stable release.
- **RTSP is cleartext.** Basic credentials can be observed on the network.
  Digest does not encrypt media. Use a trusted LAN or VPN. The current player
  blocks RTSPS before opening a connection.
- **Android test coverage.** Managed session restoration after process restart
  is covered by JVM tests and a compiled Android Keystore instrumentation suite.
  Physical reboot, real Wi-Fi/VPN interruption and reinstall/reopen on every
  device are not universally homologated.
- **MediaMTX.** The project pins the official MediaMTX `1.21.4` release and does
  not fork it. Upstream advisories apply; review the MediaMTX security notes and
  the project's Gateway security guide before exposing it.
- **Existing media during Control API failure.** New connections remain
  subject to authorization. An already-open transport can keep delivering
  media until selective closure, expiration, natural disconnection or an
  operator stop. The native watchdog contains automatically when a critical
  revocation is unconfirmed beyond the tolerance (30 s default), but this is
  not a universal delivery bound. See the
  [watchdog limitations](docs/administration/MEDIA-WATCHDOG.md).
- **Web and Gateway exposure.** The administrative listener and the MediaMTX
  Control API are designed for loopback or a trusted reverse proxy. Do not
  expose them directly. HTTPS, WebRTC ICE/UDP, Safari/H.265, NAT and
  long-duration loads are not fully homologated.
- **Server release key.** The official Server Ed25519 key pair exists; the public
  key and fingerprint pin are registered under `deploy/trust/`. The private key
  is offline and encrypted with AES-256-CBC. No official signed Server release
  has been published, so unsigned official installation/update fails closed. First install still
  requires an independently supplied public key, key id and fingerprint, plus a
  verifier from outside the release set.
- **Container publication.** GHCR publication and Docker image automation are
  prepared but disabled. The native Server + Android profile is the priority.
  The shared CI runner does not expose a Docker daemon and the host socket must
  not be mounted into job containers.
- **Administrative recovery in Docker.** The Docker image does not include
  `livedock-admin`. Compose recovery is not homologated in this release; the
  native installation is the supported recovery path. See
  [Administrator recovery](docs/administration/ADMIN-RECOVERY.md).
- **Google Play and cloud features.** The project does not provide recording,
  object detection, facial recognition, cloud relay or transcoding.

## Handling secrets

If a secret is found in the repository:

1. Do not reproduce the value in issues, chat, logs or documentation.
2. Treat the secret as compromised and rotate it at its source.
3. Remove it from versioned files and from the working tree.
4. Remember that removing a file does not remove it from Git history.
5. Rewrite history only with explicit maintainer approval and a tested backup.
6. Review CI logs, release assets and issue attachments for the same value.

## Scope exclusions

Reports about recording, object detection, facial recognition, cloud relay,
transcoding or bypassing Android/Google device policy are out of scope for the
current Alpha. Reports about authentication, authorization, credential
isolation, SSRF, session handling, release verification and administrative
recovery are in scope.

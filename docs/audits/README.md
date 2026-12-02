# Audits and phase reports

This directory preserves the technical reports produced during the independent
HomePanel Lite development and the reports of the centralized project phases.
Historical evidence is not current product documentation.

> **Publication note.** Private hostnames, addresses, repository URLs, absolute
> paths and account data have been generalized or removed. Commit hashes and
> historical PR numbers are retained for traceability. See the
> [publication privacy audit](../development/PUBLICATION-PRIVACY-AUDIT.md)
> before reusing any historical value.

The product was renamed from CamDeck to LiveDock in Phase 07B and its technical
identity migrated in Phase 07C. Phase 07E migrated the Android package and local
storage identity. Individual reports below preserve the name, asset names, paths,
hashes and screenshots in effect at the time. Their technical evidence was not
rewritten. Current product documentation uses LiveDock.

## Reports

| File | Subject | Status |
|---|---|---|
| `FASE-01-BASELINE.md` | Read-only device audit and baseline | Historical, completed |
| `FASE-02-PROPOSTA.md` | Controlled package optimization proposal | Historical, proposal |
| `FASE-02-EXECUCAO.md` | Optimization execution record | Historical, executed; manual homologation pending |
| `FASE-02-BENCHMARK.md` | Post-optimization benchmark | Historical, completed |
| `FASE-03-PROPOSTA.md` | Google independence proposal | Historical, not authorized |
| `FASE-03-PROTOTIPO.md` | Native RTSP prototype | Historical, completed |
| `FASE-03-BENCHMARK.md` | Media benchmark | Historical, completed; 1440p soak degraded |
| `FASE-03C-ESTABILIDADE.md` | Watchdog, credentials and multistream | Historical, awaiting review |
| `FASE-03C-BENCHMARK.md` | Multistream and soak benchmark | Historical, awaiting review |
| `FASE-04-PROPOSTA.md` | Google independence proposal | Historical, not started |
| `PHASE-01A-ANDROID-AUDIT.md` | Android audit, tests and build | Approved with caveats; merged into `develop` |
| `PHASE-01B-PLAYBACK-RECOVERY.md` | Watchdog, recovery and operational stability | Approved with caveats; merged into `develop` in PR #2 |
| `PHASE-01D-PERFORMANCE.md` | Performance, stream capacity, H.265 and compatibility | Approved with caveats; merged into `develop` in PR #4 |
| `PHASE-01E-FINAL-VALIDATION.md` | Prolonged stability, individual playback, lifecycle and consolidated engine validation | Approved with caveats; merged into `develop` in PR #5 |
| [`PHASE-02A-DATA-ARCHITECTURE.md`](PHASE-02A-DATA-ARCHITECTURE.md) | Standalone data architecture, SQLite, Keystore and isolated Android validation | Approved with caveats; merged into `develop` in PR #6 |
| [`PHASE-02B-STANDALONE-CORE.md`](PHASE-02B-STANDALONE-CORE.md) | Persistent camera registration, edit/delete, grid selection and player integration | Approved and merged into `develop` in PR #7 |
| [`PHASE-03-MEDIAMTX-GATEWAY.md`](PHASE-03-MEDIAMTX-GATEWAY.md) | MediaMTX 1.21.4 gateway, authentication, RTSP/HLS/WebRTC, Linux deployment and device validation | Approved with caveats; merged in PR #8 and deployed to the development container; real origins pending |
| [`PHASE-04-SERVER-CORE.md`](PHASE-04-SERVER-CORE.md) | LiveDock Server, SQLite, API, admin UI, permissions, encrypted origins and MediaMTX integration | Approved with caveats; merged into `develop` in PR #10; real cameras pending |
| [`PHASE-05-WEB-MONITORING.md`](PHASE-05-WEB-MONITORING.md) | LiveDock Web monitoring, WebRTC/HLS, playback authorization, revocation, privacy mode and brand identity | Approved with caveats; merged into `develop` in PR #11; deployed to the development container |
| [`PHASE-06-MANAGED-APP.md`](PHASE-06-MANAGED-APP.md) | Managed LiveDock APP, device registration, device API, RTSP credentials, catalog sync, revocation, new identity, portrait support and Privacy Mode | Approved with caveats; merged into `develop` in PR #12 |
| [`PHASE-06B-STREAM-PROFILES.md`](PHASE-06B-STREAM-PROFILES.md) | MAIN/SUB stream profiles, audio and codec homologation, Web PiP, admin logs, one-click logout, protocol fallback, camera list/grid without images and launcher icon | Merged into `develop` in PR #14 (`f8cb362`) |
| [`PHASE-06A-HTTPS-VALIDATION.md`](PHASE-06A-HTTPS-VALIDATION.md) | HTTPS/reverse proxy homologation, WHEP origin fix, fMP4 HLS, Android Media3 1.8.0 H265 AP support and release APK validation with real cameras | Merged into `develop` in PR #13 (`9313e02`) |
| [`PHASE-07A-ALPHA-READINESS.md`](PHASE-07A-ALPHA-READINESS.md) | Alpha security fixes, native installer, Docker Compose, AMD64/ARM64 bundles, SBOM, Android identity plan and residual risks | Approved with caveats; merged into `develop` in PR #15 (`88e6cd0`) |
| [`PHASE-07B-LIVEDOCK-REBRAND.md`](PHASE-07B-LIVEDOCK-REBRAND.md) | LiveDock name, identity, neutral palette, Web and Android homologation, development deployment and technical identity migration plan | Homologated with caveats; merged into `develop` in PR #16 (`16712c3`) |
| [`PHASE-07C-TECHNICAL-IDENTITY.md`](PHASE-07C-TECHNICAL-IDENTITY.md) | LiveDock module, binary, unit, account, paths, environment, cookies, API header, gateway paths, Web state, installation, Compose, bundles, real migration and APP homologation | Homologated and merged into `develop` by PR #17 (`4b7159c`) |
| [`PHASE-07D-REPOSITORY-MIGRATION.md`](PHASE-07D-REPOSITORY-MIGRATION.md) | Official LiveDock repository transfer, full-history audit, Git Bundle backup, branch protections, definitive checkout and documentation | Validated; merged into `develop` by PR #1 (`f4ab95e`) |
| [`PHASE-07E-ANDROID-IDENTITY.md`](PHASE-07E-ANDROID-IDENTITY.md) | Definitive Android package `app.livedock.android`, LiveDock storage identifiers, managed session persistence, official certificate pin, unsigned release, external signing pipeline and distribution policy | Signed/homologated with caveats; merged into `develop` by PR #2 (`9433ce1`) |
| [`PHASE-07F-CI-CD.md`](PHASE-07F-CI-CD.md) | CI/CD, release manifest, Ed25519 Server authenticity, Android alpha.2 icon/version corrections, login layout fix, admin login investigation, Web deployment, sign-and-upload and GitHub/GHCR preparation | CI 6/6 PASS; candidate Android/Server PASS; Runner Docker blocked; awaiting official signatures |
| [`ALPHA-03A-PLAYBACK.md`](ALPHA-03A-PLAYBACK.md) | Alpha.3A playback profile policy, MAIN/SUB, audio, bounded recovery, callback tokens, foreground resume, H.265 diagnostics and architecture decision | Integrated in `develop` by merge `071d639` (PR #5); Managed physical and full cooldown expiry pending |
| [`ALPHA-03B-ANDROID-UX.md`](ALPHA-03B-ANDROID-UX.md) | Alpha.3B Android interface, configurable layouts, six-player limit and pagination, immersive fullscreen, grid preferences, optional statistics, Web player and `/logs` refinements, Standalone form, About and Kiosk readiness | Approved; integrated in `develop` by merge `301af61` (PR #6) |
| [`ALPHA-03C-APP-UPDATES.md`](ALPHA-03C-APP-UPDATES.md) | Alpha.3C Server-side APK verification/distribution, private storage, SQLite metadata, authenticated API, admin panel, device inventory, Android download/validation/install flow and threat model | Implemented locally; automated tests executed; review and DEV homologation pending |

## Status rule

The historical status **FASE 03C — AGUARDANDO REVISÃO** is preserved. Do not
promote it to approved without a new human review and new evidence.

## Sanitization

The preserved reports do not contain device serial numbers, accounts, e-mail
addresses, SSIDs, private IPs, MAC addresses or camera credentials. Real RTSP
hosts and paths were omitted or replaced with placeholders in the original
documents.

Raw device captures and private evidence are not versioned. They remain in the
original project directory and are listed in
`docs/development/PHASE-00-MIGRATION.md`.

## Current status

For the consolidated current state, read
[`docs/android/CURRENT-STATUS.md`](../android/CURRENT-STATUS.md). For the
centralized roadmap, read [`ROADMAP.md`](../../ROADMAP.md). For the rebranding
boundary, read
[`docs/development/LIVEDOCK-MIGRATION.md`](../development/LIVEDOCK-MIGRATION.md).

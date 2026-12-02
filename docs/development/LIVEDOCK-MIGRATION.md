# LiveDock repository and technical identity migration

> **Publication note.** This is a historical migration record. Private
> hostnames, addresses, repository URLs, absolute paths and account data have
> been generalized or removed. Commit hashes and historical context are kept
> for traceability. See the
> [publication privacy audit](PUBLICATION-PRIVACY-AUDIT.md).

This record separates the Phase 07B visual rebranding, the Phase 07C technical
identity migration, the Phase 07D repository migration and the Phase 07E Android
package and storage identity. The final technical identity is LiveDock. The
official Android signing key exists under owner custody and the public
certificate is pinned; the APK still awaits signature. Signing is not a rename
boundary.

## Status

| Phase | Scope | State |
|---|---|---|
| 07B | Product name, interface, assets and current documentation | Integrated in `develop` by PR #16 (`16712c3`) |
| 07C | Server, Gateway, Web, deployment, Docker and active documentation identity | Homologated and integrated by PR #17 (`4b7159c`) |
| 07D | Repository transfer, history audit, backup, protections and definitive checkout | Executed and merged by PR #1 (`f4ab95e`); `your-org/livedock` is the official source |
| 07E | Definitive Android package and local storage identity | Identidade implementada na branch `agents/phase-07e-android-release-identity`; certificado oficial validado e fixado; assinatura manual do APK pendente |

The Go module `github.com/livedock/livedock/server` is provisional. It records the
intended public identity without creating or publishing a GitHub repository. The
GitHub owner and repository do not exist yet.

## Phase 07C executed identity

| Component | Previous active value | LiveDock value |
|---|---|---|
| Go module | `github.com/camdeck/camdeck/server` | `github.com/livedock/livedock/server` |
| Server entry point | `server/cmd/camdeck-server` | `server/cmd/livedock-server` |
| Server binary | `camdeck-server` | `livedock-server` |
| systemd unit | `camdeck-server.service` | `livedock-server.service` |
| Service account and group | `camdeck` | `livedock` |
| Install directory | `/opt/camdeck` | `/opt/livedock` |
| Configuration | `/etc/camdeck` | `/etc/livedock` |
| Data | `/var/lib/camdeck` | `/var/lib/livedock` |
| Database file | `camdeck.db` | `livedock.db` |
| Logs | `/var/log/camdeck` | `/var/log/livedock` |
| Backups | `/var/backups/camdeck` | `/var/backups/livedock` |
| Environment variables | `CAMDECK_*` | `LIVEDOCK_*` |
| Session cookie | `camdeck_session` | `livedock_session` |
| CSRF cookie | `camdeck_csrf` | `livedock_csrf` |
| Device API header | `X-CamDeck-API-Version` | `X-LiveDock-API-Version` |
| Managed RTSP MAIN path | `camdeck-<id>` | `livedock-<id>` |
| Managed RTSP SUB path | `camdeck-<id>-sub` | `livedock-<id>-sub` |
| Web storage keys | `camdeck.monitor.*`, `camdeck.cameras.*` | `livedock.monitor.*`, `livedock.cameras.*` |
| Web event | `camdeck:view-change` | `livedock:view-change` |
| Web global object | `window.__camdeck` | `window.__livedock` |
| Docker images | `camdeck-server`, `camdeck-mediamtx` | `livedock-server`, `livedock-mediamtx` |
| Docker environment | `CAMDECK_*` | `LIVEDOCK_*` |
| Release bundles | `camdeck-linux-*` | `livedock-linux-*` |
| Logrotate profile | `/etc/logrotate.d/camdeck` | `/etc/logrotate.d/livedock` |

The API routes, JSON field names, status codes, permission model, database
schema, cookie attributes, request limits and media proxy behaviour were
preserved. The device API header name changed, but the managed APP reads
`api_version` from the response body, so the functional contract is unchanged.

## Compatibility boundaries still using CamDeck names

These are deliberate and must not be renamed by a global substitution.

| Boundary | Value | Why it remains | Owner |
|---|---|---|---|
| Server legacy source AAD | `camdeck:v1:source:` | Read-only fallback for ciphertext written before 07C; new writes use `livedock:v1:source:` | Future server re-encryption, separate activity |
| Web snapshot cleanup | `camdeck.cameras.snapshots.` | Required removal of images stored by an old build; Privacy Mode forbids new snapshots | Keep |
| Log sanitizer | `camdeck_session`, `camdeck_csrf` | Historical logs may still contain those values; they must be redacted | Keep |
| Migration tooling | `deploy/migrate-legacy.sh` and the one-time CLI command | Operates on the previous installed names by definition | Keep |
| Historical Android package | `net.homepanellite.app` | Installed historical app remains intact for audit and rollback; new development uses `app.livedock.android` | Keep, no new development |
| Historical evidence | audits, CHANGELOG entries, screenshots, old hashes and credits | Evidence must not be rewritten | Keep |
| Historical Gitea repository and remote | `camdeck` | Preserved for audit and PR history; no new development | Keep |

The active Android application no longer uses `camdeck` or `homepanel`
identifiers. Its database, preferences, Keystore aliases, AAD strings and source
hash use `livedock`. The old package remains installed and isolated by the
Android sandbox; it is not migrated, renamed, uninstalled or read by the new
application.

Historical phase reports, old screenshots, old hashes, old CHANGELOG entries and
third-party credits are evidence. Preserve legitimate CamDeck references there.
Do not rewrite Git history to remove the old name.

## Migration from a CamDeck-era development installation

The bundle includes `deploy/migrate-legacy.sh`. The procedure is explicit and
non-destructive:

1. Verify the new bundle with `sha256sum --check --strict SHA256SUMS`.
2. Run `sudo ./migrate-legacy.sh migrate`.
3. The script stops `camdeck-server.service`, disables it and writes a complete
   checkpoint under `/var/backups/livedock/camdeck-migration.XXXXXXXX`.
4. It creates the `livedock` account, copies `/var/lib/camdeck` and
   `/etc/camdeck`, renames the database and updates the environment file.
5. It installs the new release, unit and logrotate profile without starting the
   service.
6. `livedock-server --config /etc/livedock/server.env --migrate-legacy-identity`
   verifies the SQLite integrity, decrypts every stored RTSP URL, username and
   password, rewrites camera paths from `camdeck-` to `livedock-`, verifies the
   database again and removes only the recorded old managed gateway paths.
7. The script starts `livedock-server.service` and requires the local health
   check to pass. On failure it stops the new unit and restarts the old one.
8. The old state, configuration, unit and binary remain available.

The migration preserves the SQLite database, master key, encrypted RTSP origins
and credentials, users, permissions, devices, settings, logs and old
checkpoints. Web sessions are not migrated because the cookie name changed;
users sign in again. Managed device tokens and playback credentials remain
valid, and the APP refreshes the catalog with the new paths.

### Homologation executed

The authorized migration was executed on the development installation on
26/11/2026:

- pre-migration backup:
  `/var/backups/camdeck/phase-07c-pre-20261126T201232Z`, with a consistent
  SQLite backup, master key, configuration, logs, unit, binary and verified
  `SHA256SUMS`;
- migration checkpoint:
  `/var/backups/livedock/camdeck-migration.<checkpoint>`;
- bundle AMD64 SHA-256
  `13aa98d6c2b8c21b9f7f08e1d8b89612a85fc316fe5503a1819cf71e4d9b200a`;
- baseline preserved: 1 user, 2 cameras, 0 permissions, 4 streams, 1 device,
  1 session, 4 gateway paths and 5 schema migrations;
- SQLite `ok`, 4 stream credentials decrypted, 4 `livedock-*` gateway paths,
  0 `camdeck-*`;
- Web/HTTPS/API, HLS MAIN/SUB, WebRTC, RTSP MAIN/SUB, device revocation, logs
  and rotation validated;
- the APP was installed in place and validated with real cameras (MAIN, SUB,
  audio MAIN, mute, return to SUB and MAIN release);
- the temporary homologation account, device and sessions were removed and the
  counts returned to baseline;
- old state, configuration, binary and unit remain available for rollback.

Rollback:

```bash
sudo ./migrate-legacy.sh rollback camdeck-migration.XXXXXXXX
```

The rollback restores the old unit and binary and starts the old service. Old
data was never modified. Remove any remaining `livedock-*` gateway paths
manually. Writes made after the migration checkpoint are not copied back.

## Phase 07E Android identity

Fase 07E executed the definitive Android identity. The new package is
`app.livedock.android`; the historical package `net.homepanellite.app` remains
installed and untouched.

| Item | Historical package | LiveDock package |
|---|---|---|
| applicationId / namespace | `net.homepanellite.app` | `app.livedock.android` |
| versionName / versionCode | `0.1.0-alpha.2` / 2 | `0.1.0-alpha.1` / 1 |
| Standalone database | `camdeck_standalone.db` | `livedock_standalone.db` |
| Manual preferences | `homepanel` | `livedock` |
| Credential preferences | `homepanel_credentials`, `homepanel_credentials_by_source_v1` | `livedock_credentials`, `livedock_credentials_by_source_v1` |
| Managed preferences | `camdeck_managed_v1`, `camdeck_managed_selection_v1` | `livedock_managed_v1`, `livedock_managed_selection_v1` |
| Playback Keystore alias | `homepanel_rtsp_credentials_by_source_v1` | `livedock_rtsp_credentials_by_source_v1` |
| Standalone catalog Keystore alias | `camdeck_standalone_catalog_v1` | `livedock_standalone_catalog_v1` |
| Managed Keystore alias | `camdeck_managed_v1` | `livedock_managed_v1` |
| AAD | `camdeck:standalone:*`, `camdeck:managed:*` | `livedock:standalone:*`, `livedock:managed:*` |
| Source hash domain | `camdeck:standalone:rtsp:v1` | `livedock:standalone:rtsp:v1` |
| Debug package | same as release | `app.livedock.android.debug` |
| Release signing | Android debug key | Gradle unsigned; owner key exists; certificate pinned; APK awaiting signature |

The new package is an independent Android installation. Android does not allow
an in-place update across applicationIds, and the project does not attempt to
read the old package's private data or Keystore keys. Therefore:

- Standalone cameras must be registered again in the new package;
- the managed mode requires a new Server login and a new device registration;
- the old device registration remains on the Server until the owner revokes it;
- the old application is not uninstalled by Phase 07E;
- no export/import between packages was implemented;
- the Server API, database schema and permission model were not changed.

The official release key parameters and the manual key-generation, backup and
recovery procedures are in
[RELEASE-SIGNING.md](RELEASE-SIGNING.md). No key was generated and no signed APK
was published. The release build is intentionally unsigned and has no debug
fallback.

The Server keeps the read-only `camdeck:v1:source:` AAD fallback for migrated
server ciphertext. That boundary is independent from the Android package rename
and was not changed by Phase 07E.

## Phase 07D repository migration

The official repository is now the self-hosted Git service project `your-org/livedock`.
`develop` is the default and integration branch. The historical
`your-org/livedock-legacy` repository remains intact for audit and PR history.

Migration executed on 26/11/2026:

- source `origin/develop`: `4b7159cda24de801ff07a471eb7395344c950a82`,
  tree `bf3546316ddab7374a6368990a30dced7af56978`, 85 commits;
- destination `develop`: same SHA and tree, 85 commits;
- only `refs/heads/develop` was published; no `main`, `beta`, `agents/*`
  histories or archive branch;
- `archive/phase-00-original-history` is not reachable from `develop` and
  remains local/private;
- Git Bundle backups were created outside the repositories, verified and
  recovery-tested;
- Gitleaks and path/content audits found only three documentation placeholders;
- branch protections were reproduced from CamDeck and compared field by field;
- the new checkout has `origin` pointing only to `your-org/livedock`, local
  `develop` tracking `origin/develop`, `origin/HEAD -> origin/develop`, no local
  `main`, no archive refs and a clean `git fsck`;
- the Phase 07D branch was merged into `develop` by PR #1 (`f4ab95e`).

The CamDeck remote was not modified or deleted. The definitive migration does
not rewrite Git history.
## What Phase 07C did not execute (historical)

- No Gitea repository or remote rename.
- No merge into `develop` during that phase.
- No modification of the new `livedock` repository during that phase.
- No official Android Keystore, applicationId or namespace change.
- No Android database, preference, alias or AAD migration.
- No reverse proxy, DNS, firewall, VPN, virtualization host, Frigate, go2rtc or camera change.
- No MediaMTX upstream modification.
- No `main` or `beta` branch.
- No GitHub or GHCR publication.
- No Phase 07D work during that phase.

## What Phase 07D did not execute

- No merge of the documentation PR.
- No `main` or `beta` branch.
- No deletion or remote archival of CamDeck.
- No publication of `archive/phase-00-original-history`.
- No Android identity, signing or data migration.
- No Server or APP installation change.
- No infrastructure or GitHub/GHCR change.
- No Phase 07E work during Phase 07D.

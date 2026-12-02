# Phase 07B: LiveDock rebranding homologation

**Date:** 2026-11-26
**Branch:** `agents/phase-07b-livedock-rebrand`
**Base:** `origin/develop` at `88e6cd0`
**Status:** homologated with caveats; branch published and PR opened to `develop`; no merge

## 1. Scope

Phase 07B applied the LiveDock name, identity, palette and copy without changing
the product behavior or the installed technical identity. This report records
the visual homologation in the development environment and on the reference
tablet, the regression checks and the remaining caveats.

The technical identity migration was not executed. The target identity is now
recorded in
[`docs/development/LIVEDOCK-MIGRATION.md`](../development/LIVEDOCK-MIGRATION.md)
as a gate before the official Alpha.

## 2. Server deployment

The Server was deployed to the development host with a binary-only replacement.
The existing service unit, environment file, database, master key, cookies,
gateway paths and package identity were preserved.

| Item | Value |
|---|---|
| Binary version | `0.1.0-alpha.2-07b.1` |
| Binary SHA-256 | `ed322671d2e6de6baf8fbc961818d8b0e012404de888a3b0d28d74612e15d74c` |
| Previous binary backup | `/opt/camdeck/camdeck-server.pre-07b` |
| Checkpoint | `/var/backups/camdeck/phase-07b-<timestamp>/` |
| Service | `camdeck-server.service` active |
| Local health check | `200` |
| HTTPS login | `200` |
| HTTPS health | `200` |
| HTTPS static assets | `200` |
| Certificate verification | `0` (valid chain and hostname) |
| HTTP to HTTPS | `301` |
| Unauthenticated `/monitor` | `303` to login |

The Web login page served over HTTPS contains LiveDock, does not contain the old
CamDeck name and no longer contains the SSH tunnel guidance. SSH guidance remains
in the operational documentation.

## 3. Web homologation

A temporary administrator account was created only for this homologation,
removed after the checks and verified absent. The database returned to one user
and one device, matching the pre-homologation state.

Validated pages and elements:

- login, logo, form labels, footer and HTTPS transport;
- header, navigation and session area;
- monitor layout, protocol selector and empty stage;
- cameras list, Gateway status, MAIN/SUB indicators and actions;
- logs filter and sanitized log surface;
- devices page and managed-device table structure;
- green usage: action buttons, active state and status badges only; no green
  page backgrounds or green-tinted panels.

The cameras page reported four desired paths and four paths in MediaMTX. The
Gateway was operational. Camera names and the temporary username were redacted
from the committed screenshots.

## 4. Tablet homologation

The release APK was installed in place with `adb install -r`.

| Item | Before | After |
|---|---|---|
| Package | `net.homepanellite.app` | `net.homepanellite.app` |
| Version | `0.1.0-alpha.2` (versionCode 2) | `0.1.0-alpha.2` (versionCode 2) |
| Signature | Android Debug, certificate `88fe1128...` | Same certificate |
| firstInstallTime | 2026-11-24 18:04:52 | Preserved |
| Label | LiveDock | LiveDock |
| APK SHA-256 | `ae0ac64b...` | `ae0ac64b...` |
| APK size | 1.822.583 bytes | 1.822.583 bytes |

The installed APK pulled from the tablet is byte-identical to
`artifacts/livedock-app-0.1.0-alpha.2-release.apk`.

### Standalone

- The Standalone list opens with the LiveDock header and mark.
- The empty state shows `Nenhuma câmera cadastrada` and the LiveDock Server hint.
- `Adicionar`, `Abrir grade` and `Servidor` remain functional.
- The Standalone catalog was preserved across the in-place install.

### Managed

- The managed login shows the LiveDock mark, name and `RTSP • HLS • WebRTC`
  tagline.
- A temporary test administrator authenticated through HTTPS and the catalog
  synchronized two authorized cameras.
- Selecting one camera changed the grid count to `1/2` and enabled
  `Abrir grade gerenciada`.
- Disconnecting removed the managed local data, preserved the Standalone
  catalog and returned to the Standalone mode.
- The temporary user, device and sessions were removed. The database returned to
  one user and one device.

Managed login and managed list use `FLAG_SECURE`. `screencap` and `screenrecord`
therefore cannot capture those screens. They were validated through the
accessibility tree and UI state, not through screenshots.

### Launcher and splash

The LiveDock launcher icon is visible in the tablet app drawer and was captured
in `assets/phase-07b-app-launcher.png`.

The cold-start log records a window named
`Splash Screen net.homepanellite.app`. Both `screencap` and `screenrecord`
captured only the dark starting window, without the icon. A temporary change of
the splash animated icon to the launcher icon produced the same capture result,
so the theme was restored to the designed `livedock_splash` asset. The splash
asset and theme were verified in the installed APK, but the icon could not be
confirmed visually by capture on this OEM. This remains a visual verification
caveat.

## 5. Regression checks

| Check | Result |
|---|---|
| `go test ./...` | Passed |
| `go test -race ./...` | Passed |
| `go vet ./...` | Passed |
| `gofmt -l .` | Empty |
| `./gradlew :app:testDebugUnitTest` | 57 tests, 0 failures, 0 errors |
| `./gradlew :app:lintDebug` | 0 errors, 109 warnings |
| `./gradlew :app:assembleRelease` | Passed |
| `python3 scripts/audit/check-color-tokens.py` | 18 mappings, 20 WCAG AA pairs passed |
| JavaScript syntax checks | Passed |
| `git diff --check` | Passed |
| HTTPS endpoint checks | Login, health and assets 200; HTTP 301 |
| Web login copy | LiveDock present, CamDeck absent, SSH guidance absent |

Android lint warnings are unchanged in nature: dependency updates, target SDK,
`SharedPreferences.commit`, fixed orientation and similar existing items. No
error was introduced.

## 6. Sanitized screenshots

Camera names and the temporary username were removed from the Web captures.
Camera rows use the generic labels `Câmera 1` and `Câmera 2`. Log rows were
omitted from the logs capture. Managed screens are not captured because of
`FLAG_SECURE`.

![Web login](assets/phase-07b-web-login.png)

![Web monitor stage](assets/phase-07b-web-monitor.png)

![Web cameras](assets/phase-07b-web-cameras.png)

![Web logs filter](assets/phase-07b-web-logs.png)

![Web devices](assets/phase-07b-web-devices.png)

![Android Standalone](assets/phase-07b-app-standalone.png)

![LiveDock launcher](assets/phase-07b-app-launcher.png)

## 7. Technical identity migration

The migration plan now states that the final technical identity is LiveDock and
that the migration is a gate before the official Alpha. It records target names
for the repository, Go module, server binary, service, account, directories,
environment variables, cookies, API header, MediaMTX paths, Docker, Android
package, local storage and release artifacts.

Historical reports, old screenshots, old hashes, old CHANGELOG entries and
third-party credits remain historical evidence. Git history was not rewritten.
No technical rename was executed in this phase.

## 8. Remaining caveats

- Splash icon visibility on the reference Android tablet was not confirmed by capture. The splash
  window exists and the APK contains the asset and theme attributes.
- Managed screens are protected by `FLAG_SECURE`; they were validated by UI state
  and accessibility, not by screenshots.
- Managed camera playback and the managed grid were not opened in this phase.
  The previous managed playback evidence remains historical.
- Safari/native HLS and long-duration playback were not revalidated.
- The release-test APK remains signed with the Android debug key.
- No official Keystore was generated.
- Lint has 109 warnings and no errors.
- The new technical identity migration remains pending before the official
  Alpha.

## 9. Rollback

The Server deployment kept
`/opt/camdeck/camdeck-server.pre-07b` and a checkpoint under
`/var/backups/camdeck/phase-07b-<timestamp>/`. To roll back the Server:

1. Stop `camdeck-server.service`.
2. Restore the backup binary to `/opt/camdeck/camdeck-server`.
3. Start the service and check `/healthz`.

The Android APK uses the same package and signature; rollback requires the
previous APK and an in-place install. The database schema and camera records were
not changed. The temporary homologation user and device were removed.

The branch can be reverted by the final commit or by a reviewed revert if it is
merged. Do not rewrite shared history.

## 10. Explicitly not performed

- No merge into `develop`.
- No new Gitea repository.
- No official Keystore or production signing key.
- No reverse proxy, DNS, firewall, VPN or virtualization host change.
- No camera configuration change.
- No database schema change or camera migration.
- No `main` or `beta` branch.
- No Phase 07C work.

## 11. Final state

Phase 07B is homologated with the caveats above. The branch is published and the
Pull Request is open to `develop`. Merge remains a human decision.

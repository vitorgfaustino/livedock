# LiveDock Server

LiveDock Server is the control plane for the LiveDock internal Alpha. It manages
users, cameras, RTSP origins, per-camera read permissions, sessions and the
MediaMTX gateway configuration.

It is deliberately small: Go standard library, SQLite, server-rendered HTML,
vendor-pinned HTMX and HLS.js, a same-origin media proxy and a loopback-only
MediaMTX integration.

## Stack and dependencies

| Item | Choice | License | Reason |
|---|---|---|---|
| Language | Go 1.26 | BSD-3-Clause | Static binary, small runtime, standard HTTP stack |
| SQLite driver | `modernc.org/sqlite` | BSD-3-Clause | Pure Go, no CGO, cross-compiles to Linux AMD64/ARM64 |
| Password hashing | `golang.org/x/crypto/argon2` | BSD-3-Clause | Argon2id; no custom cryptography |
| Origin encryption | AES-256-GCM (standard library) | BSD-3-Clause | Authenticated encryption with a separate master key |
| UI | `html/template` + local HTMX 2.0.4 | Go BSD-3-Clause / HTMX Zero-Clause BSD | No Node.js, no CDN, no frontend build |
| HLS | Local HLS.js 1.7.4 | Apache-2.0 | Browser playback without a CDN; native HLS fallback |
| Branding | LiveDock geometry, optimized WebP and PNG | Project assets | Sources, token set and generated assets under `assets/branding/` |
| Router | `net/http` ServeMux | BSD-3-Clause | Method/path patterns available in the standard library |

Direct dependencies are pinned in `go.mod` and `go.sum`. HTMX is pinned at
2.0.4 under the Zero-Clause BSD license in
`internal/web/static/HTMX-LICENSE.txt`. The module licenses were inspected
locally: `modernc.org/sqlite` and `golang.org/x/crypto` use BSD-3-Clause.
Indirect modules retain their own permissive licenses; no copyleft dependency
is introduced by this phase.

## Layout

```text
server/
├── cmd/livedock-server/       process entry point
├── internal/config/          environment configuration
├── internal/database/        SQLite migrations and store
├── internal/gateway/         MediaMTX Control API client and reconciler
├── internal/model/           domain structs
├── internal/security/        Argon2id, AES-GCM, tokens and origin validation
├── internal/web/             HTML, API, sessions, CSRF and templates
├── systemd/                  hardened service unit
├── scripts/                  build, install and uninstall helpers
└── go.mod / go.sum
```

## Build

```bash
cd server
./scripts/build.sh amd64 0.1.0-alpha.3
./scripts/build.sh arm64 0.1.0-alpha.3
```

The default version is the planned official one (`0.1.0-alpha.3`). Intermediate
development deployments append a numeric revision (`0.1.0-alpha.3.1`,
`0.1.0-alpha.3.2`, ...); those identifiers are not official releases and must
not be used for a production bundle.

The output is `dist/livedock-server-linux-<arch>` plus its SHA-256 file. The
same command also builds the static `livedock-verify-release` and
`livedock-admin` tools for the target architecture. The build is CGO-free and
can be cross-compiled from macOS or Linux.

## Install

```bash
sudo ./scripts/install.sh --binary ./dist/livedock-server-linux-amd64 --start
```

See [INSTALLATION.md](../docs/server/INSTALLATION.md) for MediaMTX integration,
first-run setup, backups, updates and rollback.

## Tests

```bash
go test ./...
go test -race ./...
go vet ./...
```

The tests cover password hashing, AES-GCM, origin validation, migrations,
store permissions, MediaMTX Control API calls, reconciliation, setup, login,
CSRF, session expiry, logout, camera lifecycle, per-camera authorization,
disabled users, playback grants, HLS/WHEP proxy constraints, playlist rewriting,
revocation, trusted proxies, gateway auth denial, managed device registration,
token rotation/expiry, device catalog privacy, device RTSP credentials,
credential separation, isolated device revocation, user-disable cascade,
permission/camera revocation, legacy AAD read compatibility and camera path
migration.

## Security

The administrative listener is loopback-only by default. The Server has no
default credentials; the first administrator is created with a one-time token
read from `/var/lib/livedock/setup-token`. Camera credentials are encrypted with
AES-256-GCM using a key outside the database. See
[SECURITY.md](../docs/server/SECURITY.md).

**Status:** `0.1.0-alpha.2`, Phases 05, 06, 06A, 06B, 07A, 07B and 07C
integrated. Phase 07F adds the offline Ed25519 release verifier, local
administrative recovery tool, CI/CD workflows and signed release-set pipeline.
RTSP remains cleartext. Experimental; no independent security audit. The Go
module host path is provisional until the public GitHub owner is decided. See
[installation](../docs/server/INSTALLATION.md),
[Phase 07F report](../docs/audits/PHASE-07F-CI-CD.md),
[release authenticity](../docs/development/SERVER-ARTIFACT-AUTHENTICITY.md),
[migration](../docs/development/LIVEDOCK-MIGRATION.md) and
[security](../docs/server/SECURITY.md).

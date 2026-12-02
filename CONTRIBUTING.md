# Contributing to LiveDock

LiveDock is an early-stage open source project. Contributions that match the
project scope and the public roadmap are welcome. Read [AGENTS.md](AGENTS.md)
first; its security, Git and architecture rules apply to human contributors and
AI agents.

## Before you start

- Check [ROADMAP.md](ROADMAP.md) for completed, in-development and planned work.
- Open an issue or discussion before a large change, a new dependency or an
  architectural decision.
- Keep changes focused. Do not mix refactoring, migration and behavior changes in
  one pull request when they can be separated.
- Do not include real camera URLs, credentials, private IP addresses, hostnames,
  keystores, logs, screenshots of private environments or personal data.
- Security reports must follow [SECURITY.md](SECURITY.md), never a public issue.

## Development environment

### Server

- Go `1.26.11` (see `server/go.mod` and `ci/tool-versions.env`).
- SQLite is embedded through the Go module; no external database is required.
- `gofmt`, `go vet` and the full Go test suite are expected.

```bash
cd server
go test ./...
go test -race ./...
go vet ./...
gofmt -l .
go build ./cmd/livedock-server
go build ./cmd/livedock-admin
go build ./cmd/livedock-verify-release
go build ./cmd/livedock-sign-release
```

### Android

- JDK 17.
- Android SDK Platform 35 and Build-Tools 35.0.0.
- Use the repository Gradle Wrapper; do not replace it with a global Gradle.

```bash
cd android
./gradlew :app:testDebugUnitTest
./gradlew :app:lintDebug
./gradlew :app:assembleDebug
./gradlew :app:assembleRelease
```

The release APK is unsigned by design. Debug builds use
`app.livedock.android.debug` and the visible label `LiveDock Dev`. Do not change
the application ID, namespace, signing identity, database name, preference
names or Keystore aliases without an approved migration plan.

### Repository checks

```bash
scripts/ci/check-context.sh ci
scripts/ci/check-tool-versions.sh
scripts/ci/check-workflows.sh
scripts/ci/check-scripts.sh
scripts/ci/check-release-policy.sh
```

`actionlint`, `shellcheck`, `gitleaks`, `govulncheck` and the Go/Android test
suites run in CI. Install them locally only if you need to reproduce a failure;
do not add global tool requirements to the project.

## Branch and pull request flow

1. Fork the repository and create a branch from `develop`:
   - `feature/<short-name>` for features;
   - `fix/<short-name>` for fixes;
   - `docs/<short-name>` for documentation;
   - `agents/<short-name>` for agent-assisted work.
2. Make focused commits with clear messages.
3. Run the applicable checks.
4. Update documentation and `CHANGELOG.md` when behavior or public interfaces
   change.
5. Open a pull request against `develop`. Explain the problem, the change, the
   tests and any remaining limitation.
6. Request review. Do not merge your own pull request.

Never commit directly to `main` or `beta`, never force push, and never disable
or bypass branch protection. `main` and `beta` are release branches; `develop`
is the integration branch.

## Commit messages

Use a short imperative subject, preferably in Conventional Commits form:

```text
feat(server): add playback grant expiry
fix(android): release players on activity recreation
docs(admin): clarify password recovery impact
test(web): cover invalid login response
```

Explain the reason in the body when it is not obvious. Keep one logical change
per commit. Do not claim a measurement, homologation or release result without
evidence.

## Code style

- Match the surrounding structure, naming and error handling.
- Keep functions focused and comments meaningful.
- Prefer the standard library and dependencies already present.
- Justify every new dependency in the pull request and update the dependency
  inventory when required.
- Do not add telemetry, advertising SDKs, analytics or unnecessary network
  calls.
- Do not commit generated files, build output, APKs, keystores or local
  configuration.
- Preserve backward compatibility with existing databases and Android
  installations unless an approved migration says otherwise.

## Documentation

- English is the primary language for public technical documentation. Keep the
  Portuguese README and the fundamental security, installation and recovery
  documents in sync when they change.
- Use placeholders and reserved documentation domains such as `example.com`.
- Do not paste private hostnames, IP addresses, usernames, camera names or
  backup paths.
- Record architectural decisions in `docs/architecture/`.
- Record release and signing procedures in `docs/development/`.
- Historical audit reports are evidence, not installation instructions.

## Security reports

Do not open a public issue for a suspected vulnerability. Follow
[SECURITY.md](SECURITY.md). Include the affected component, version or commit,
impact, reproduction steps and any suggested mitigation. Do not include real
camera credentials or personal data.

## Release and signing

Official releases are maintainer-operated and separate from code contribution.
Contributors do not need the Android release key, the Server Ed25519 private key
or access to the maintainer's artifact storage to build, test or fork the
project. See [Release pipeline](docs/development/RELEASE-PIPELINE.md) and
[Release signing](docs/development/RELEASE-SIGNING.md).

## License

By contributing, you agree that your contribution is provided under the Apache
License 2.0, unless a file states otherwise. Do not submit code you cannot
license under those terms. Third-party code must retain its original license and
attribution. There is currently no separate contributor license agreement.

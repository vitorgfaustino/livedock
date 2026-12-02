# LiveDock documentation

English is the primary language for public technical documentation. The
Portuguese README and the fundamental security, installation and administrator
recovery documents are maintained alongside the English versions.

## Start here

- [Project README](../README.md) / [README em português](../README.pt-BR.md)
- [System requirements, compatibility and sizing](REQUIREMENTS.md) /
  [Requisitos, compatibilidade e dimensionamento](REQUIREMENTS.pt-BR.md)
- [Roadmap](../ROADMAP.md)
- [Contributing](../CONTRIBUTING.md)
- [Security policy](../SECURITY.md) / [Segurança em português](../SECURITY.pt-BR.md)
- [Mandatory rules for contributors and AI agents](../AGENTS.md)

## Install and operate

- [Server installation, update and rollback](server/INSTALLATION.md) /
  [Instalação em português](server/INSTALLATION.pt-BR.md)
- [Administrator recovery](administration/ADMIN-RECOVERY.md) /
  [Recuperação em português](administration/ADMIN-RECOVERY.pt-BR.md)
- [HTTPS and reverse proxy](web/REVERSE-PROXY.md)
- [Web usage](web/USAGE.md)
- [Web security](web/SECURITY.md)
- [Server architecture](server/ARCHITECTURE.md)
- [Server API](server/API.md)
- [Server security](server/SECURITY.md)
- [MediaMTX gateway installation](gateway/INSTALLATION.md)
- [MediaMTX gateway configuration](gateway/CONFIGURATION.md)
- [MediaMTX gateway security](gateway/SECURITY.md)

## Android

- [Current Android status](android/CURRENT-STATUS.md)
- [Usage](android/USAGE.md)
- [Managed mode](android/MANAGED-MODE.md)
- [Persistence and credentials](android/PERSISTENCE.md)
- [Credentials and Keystore](android/CREDENTIALS.md)
- [Playback recovery](android/PLAYBACK-RECOVERY.md)
- [Grid layouts and preferences](android/GRID-PREFERENCES.md)
- [RTSP compatibility](android/RTSP-COMPATIBILITY.md)
- [Testing](android/TESTING.md)
- [Performance](android/PERFORMANCE.md)
- [Device compatibility](compatibility/DEVICES.md)
- [Android distribution policy](development/ANDROID-DISTRIBUTION.md)

## Development and release

- [Build Android](development/BUILD-ANDROID.md)
- [Environments](development/ENVIRONMENTS.md)
- [Distribution architecture](development/DISTRIBUTION-ARCHITECTURE.md)
- [CI/CD strategy](development/CI-CD-STRATEGY.md)
- [Release pipeline](development/RELEASE-PIPELINE.md)
- [Release manifest](development/RELEASE-MANIFEST.md)
- [Release signing](development/RELEASE-SIGNING.md)
- [Server artifact authenticity](development/SERVER-ARTIFACT-AUTHENTICITY.md)
- [GitHub publication](development/GITHUB-PUBLICATION.md)
- [Publication privacy audit](development/PUBLICATION-PRIVACY-AUDIT.md)

## Architecture and design

- [Project specification](architecture/PROJECT-SPECIFICATION.md)
- [Standalone architecture](architecture/STANDALONE-ARCHITECTURE.md)
- [Android updates](architecture/ANDROID-UPDATES.md) /
  [Atualizações Android em português](architecture/ANDROID-UPDATES.pt-BR.md)
- [Data model](architecture/DATA-MODEL.md)
- [Architecture decisions](architecture/decisions/)
- [Brand identity](design/BRAND-IDENTITY.md)
- [Color tokens](design/COLOR-TOKENS.md)
- [Visual assets and provenance](assets/README.md)

## Historical evidence

- [Historical phase reports](audits/README.md)
- [Alpha.3C Android update report](audits/ALPHA-03C-APP-UPDATES.md)
- [Security review records](security/README.md)
- [Pre-monorepo history](history/homepanel-lite/)
- [Sanitized benchmark reports](../reports/README.md)

Historical documents preserve development evidence. They are not installation
instructions and may mention generalized names, commits or test environments.
See the [publication privacy audit](development/PUBLICATION-PRIVACY-AUDIT.md)
before reusing any historical value.

## Documentation rules

- Use placeholders and reserved domains such as `example.com`.
- Never include real camera URLs, credentials, private IPs, private hostnames,
  personal paths, backup locations or account names.
- Keep commands copy-pasteable and distinguish tested behavior from planned
  behavior.
- Record known limitations and caveats.
- Do not claim homologation, measurements or audit results without evidence.

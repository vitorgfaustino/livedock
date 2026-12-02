# Documentação do LiveDock

O português brasileiro é o idioma principal da documentação pública. O inglês é
mantido como alternativa para os guias principais. Documentos históricos de fase
e relatórios de auditoria permanecem no idioma original, como evidência
congelada.

> **English:** Brazilian Portuguese is the primary language for public
> documentation. English remains available as an alternative for the main
> guides. Historical phase records and audit reports stay in their original
> language as frozen evidence.

## Comece por aqui

- [README do projeto](../README.md) / [README in English](../README.en.md)
- [Requisitos, compatibilidade e dimensionamento](REQUIREMENTS.pt-BR.md) /
  [System requirements](REQUIREMENTS.md)
- [Roadmap](../ROADMAP.md)
- [Como contribuir](../CONTRIBUTING.md)
- [Política de segurança](../SECURITY.pt-BR.md) / [Security policy](../SECURITY.md)
- [Regras obrigatórias para contribuidores e agentes de IA](../AGENTS.md)

## Instalar e operar

- [Instalação, atualização e rollback do Server](server/INSTALLATION.pt-BR.md) /
  [Server installation](server/INSTALLATION.md)
- [Instalação nativa e bootstrap](server/NATIVE-BOOTSTRAP.pt-BR.md) /
  [Native installation](server/NATIVE-BOOTSTRAP.md)
- [Confiança e verificação do bootstrap](server/BOOTSTRAP-TRUST.md) /
  [Trust and verification](server/BOOTSTRAP-TRUST.en.md)
- [Recuperação do administrador](administration/ADMIN-RECOVERY.pt-BR.md) /
  [Administrator recovery](administration/ADMIN-RECOVERY.md)
- [HTTPS e proxy reverso](web/REVERSE-PROXY.md)
- [Uso da interface Web](web/USAGE.md)
- [Segurança da Web](web/SECURITY.md)
- [Arquitetura do Server](server/ARCHITECTURE.md)
- [API do Server](server/API.md)
- [Segurança do Server](server/SECURITY.md)
- [Instalação do gateway MediaMTX](gateway/INSTALLATION.md)
- [Configuração do gateway MediaMTX](gateway/CONFIGURATION.md)
- [Segurança do gateway MediaMTX](gateway/SECURITY.md)

## Android

- [Estado atual do Android](android/CURRENT-STATUS.md)
- [Uso](android/USAGE.md)
- [Modo gerenciado](android/MANAGED-MODE.md)
- [Persistência e credenciais](android/PERSISTENCE.md)
- [Credenciais e Keystore](android/CREDENTIALS.md)
- [Recuperação de reprodução](android/PLAYBACK-RECOVERY.md)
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

# LiveDock environments

This document describes development, homologation and production environments
generically. `livedock-dev` and `livedock` are examples of reference names, not
mandatory installation names. The software must run on independent
infrastructure without Gitea, a specific virtualization platform, a specific
reverse proxy, Frigate, go2rtc or any other home-lab service.

## 1. Development

| Item | Definition |
|---|---|
| Purpose | local implementation, automated tests and integration |
| Data | synthetic fixtures; never production credentials or camera data |
| Database | local SQLite file or an isolated development database |
| Configuration | local `.env`/`server.env`, loopback listeners and test credentials |
| Update source | the developer's checkout or pull request branch |
| Promotion | manual; a development database is not copied to production |
| CI | pull-request checks and an unsigned candidate build |

A development environment may use a container, virtual machine or bare-metal
Linux host. Docker Desktop is not a supported target for the Compose profile
because it does not provide Linux host-networking semantics for WebRTC ICE.

## 2. Homologation / staging

| Item | Definition |
|---|---|
| Purpose | validate a candidate against real devices, browsers and camera sources |
| Data | isolated test data authorized by the owner of the environment |
| Database | independent from development and production |
| Configuration | production-like HTTPS, reverse proxy, firewall and backup |
| Update source | a signed candidate or an explicitly authorized development build |
| Promotion | manual after evidence, review and approval |
| Evidence | sanitized test records, checksums and known limitations |

Homologation is the gate between a signed candidate and a production release.
It does not require a specific home lab, but it must exercise the documented
installation method, TLS, backup, update and rollback.

## 3. Production

| Item | Definition |
|---|---|
| Purpose | stable operation for real users and cameras |
| Status | planned; no production environment is created by this repository |
| Data | own database, master key, credentials and configuration |
| Update source | signed GitHub Releases or a signed artifact mirror |
| Host dependencies | no Git, Go, Gradle, Gitea or build toolchain |
| Authentication | every install/update requires administrator authorization |
| Integrity | Ed25519 manifest signature, SHA-256, SBOM and Android certificate pin |
| Operation | consistent backup, healthcheck, monitoring and rollback |
| Channels | Stable and Beta are planned, not implemented |
| Silent updates | prohibited |

The production environment must be independent of the maintainer's development
infrastructure. Do not copy a development database, master key, credentials or
backup to production, or the reverse.

## 4. Isolation rules

- Never reuse camera, user, device or certificate credentials between
  environments.
- Promote a published and verified artifact, not a direct development checkout.
- A production rollback restores the last consistent checkpoint and does not
  depend on the development Git remote.
- Separate environments logically and, when possible, with network policy,
  operating-system permissions, backups and audit.
- Site-specific hostnames, addresses, backup paths and runbooks belong in a
  private operations vault, not in this repository.

## 5. CI/CD

- GitHub Actions is the public CI. A self-hosted runner is optional.
- Pull requests run tests, lint, static analysis, secret scanning and dependency
  checks with read-only permissions.
- The native candidate profile builds Server + Android without Docker.
- The full profile includes Docker images and fails explicitly when a Docker
  daemon is unavailable; it is never converted into a native success.
- Candidate artifacts are unsigned and untrusted until a maintainer signs and
  homologates them.
- GitHub Releases and GHCR publication are manual, protected and disabled until
  an authorized release.

## 6. Production update activity

The production update mechanism is not implemented. It will cover:

- signed GitHub Releases or an equivalent signed artifact store;
- HTTPS download and offline authenticity/integrity verification;
- Stable and Beta channels;
- administrator authorization, backup, healthcheck and rollback;
- version and artifact inventory;
- no silent or forced update.

Do not create a production host, DNS entry, proxy, firewall rule, database or
credential as part of documentation work.

## 7. Resumo em português

- **Desenvolvimento:** dados sintéticos, banco local e configuração isolada.
- **Homologação:** candidato assinado, dispositivos e redes autorizados,
  evidências sanitizadas e aprovação manual.
- **Produção:** ambiente independente, banco e chave próprios, atualização por
  release assinada, backup, healthcheck e rollback.
- `livedock-dev` e `livedock` são apenas exemplos de nomes.
- O projeto não exige Gitea, plataforma de virtualização específica, proxy
  específico, Frigate, go2rtc ou qualquer serviço de home lab.

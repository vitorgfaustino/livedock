# Fase 07C — Identidade técnica LiveDock

**Data:** 26/11/2026
**Branch:** `agents/phase-07c-technical-identity`
**Base:** `origin/develop` `16712c3` (merge do PR #16, Fase 07B)
**Status:** homologada no ambiente de desenvolvimento; integrada posteriormente
pelo PR #17 (merge `4b7159c`)
**Distribuição pública:** bloqueada até assinatura oficial, verificação de
desenvolvedor e auditoria independente.

A branch foi publicada no Gitea CamDeck e o Pull Request #17 foi aberto para
`develop`; não houve merge. O Server foi migrado no `livedock-dev` com backup e
checkpoint. Não houve release, publicação no GitHub/GHCR, criação de
`main`/`beta` ou início da Fase 07D.

**Fechamento:** o PR #17 foi integrado em `develop` pelo merge `4b7159c`.
**Nota de numeração:** a identidade Android então prevista para a Fase 07D foi
renumerada para a Fase 07E; a Fase 07D passou a ser a migração do repositório.

## 1. Escopo e restrições

A Fase 07C consolidou a identidade técnica ativa do LiveDock antes da Alpha
oficial. Foram migrados o módulo Go, binário, unidade, conta, diretórios,
variáveis, cookies, cabeçalho da API, caminhos gerenciados do MediaMTX, Web,
Docker, bundles e documentação ativa.

Foram preservados:

- o contrato funcional da API (rotas, JSON, códigos, permissões, CSRF, limites e
  proxy de mídia);
- o schema do SQLite e os dados de usuários, câmeras, permissões, dispositivos,
  sessões e configurações;
- a chave-mestra e a capacidade de descriptografar credenciais RTSP antigas;
- o hardening do systemd, do Dockerfile e do Compose;
- applicationId, namespace, versão, assinatura debug, banco, preferências,
  aliases do Keystore e AAD Android;
- a identidade visual aprovada na Fase 07B.

Não foram alterados tablet, firmware, Frigate, go2rtc, câmeras, firewall, reverse proxy,
DNS, VPN, virtualization host, mediaMTX upstream ou o repositório Gitea.

## 2. Estado Git

| Item | Valor |
|---|---|
| Branch | `agents/phase-07c-technical-identity` |
| Base | `origin/develop` `16712c3` |
| PR #16 / 07B | integrado; ancestralidade confirmada |
| Stashes | nenhum |
| Tags | nenhuma nova |
| Push | realizado; branch publicada no remoto CamDeck |
| Pull Request | aberto para `develop`; sem merge |
| Commit de código e documentação | `c5752fc` |
| Commit de homologação | `0b3b1bb` |
| SHA remoto na abertura do PR | `0b3b1bb537e76cdc14375b00439b3ffeb25413eb` |
| Pull Request | #17, aberto para `develop`; sem merge; URL privada omitida do relatório |

O histórico Git não foi reescrito. `archive/phase-00-original-history`
permanece intocado. `main` e `beta` não existem.

## 3. Inventário dos identificadores

| Componente | Valor anterior | Valor definitivo |
|---|---|---|
| Módulo Go | `github.com/camdeck/camdeck/server` | `github.com/livedock/livedock/server` |
| Entry point | `server/cmd/camdeck-server` | `server/cmd/livedock-server` |
| Binário | `camdeck-server` | `livedock-server` |
| Unidade systemd | `camdeck-server.service` | `livedock-server.service` |
| Usuário/grupo | `camdeck` | `livedock` |
| Instalação | `/opt/camdeck` | `/opt/livedock` |
| Configuração | `/etc/camdeck` | `/etc/livedock` |
| Dados | `/var/lib/camdeck` | `/var/lib/livedock` |
| Banco | `camdeck.db` | `livedock.db` |
| Logs | `/var/log/camdeck` | `/var/log/livedock` |
| Backups | `/var/backups/camdeck` | `/var/backups/livedock` |
| Variáveis | `CAMDECK_*` | `LIVEDOCK_*` |
| Cookie de sessão | `camdeck_session` | `livedock_session` |
| Cookie CSRF | `camdeck_csrf` | `livedock_csrf` |
| Cabeçalho da API | `X-CamDeck-API-Version` | `X-LiveDock-API-Version` |
| Caminho MAIN | `camdeck-<id>` | `livedock-<id>` |
| Caminho SUB | `camdeck-<id>-sub` | `livedock-<id>-sub` |
| AAD de origem (novo) | `camdeck:v1:source:` | `livedock:v1:source:` |
| Local storage Web | `camdeck.monitor.*`, `camdeck.cameras.*` | `livedock.monitor.*`, `livedock.cameras.*` |
| Evento Web | `camdeck:view-change` | `livedock:view-change` |
| Global Web | `window.__camdeck` | `window.__livedock` |
| Imagens Docker | `camdeck-server`, `camdeck-mediamtx` | `livedock-server`, `livedock-mediamtx` |
| Ambiente Docker | `CAMDECK_*` | `LIVEDOCK_*` |
| Bundles | `camdeck-linux-*` | `livedock-linux-*` |
| Logrotate | `/etc/logrotate.d/camdeck` | `/etc/logrotate.d/livedock` |
| Lock de manutenção | `/run/lock/camdeck-alpha.lock` | `/run/lock/livedock-alpha.lock` |

O módulo `github.com/livedock/livedock/server` é provisório quanto ao titular
GitHub. Nenhum repositório externo foi criado ou publicado.

## 4. Referências legadas remanescentes

| Referência | Classificação | Justificativa |
|---|---|---|
| `net.homepanellite.app` | Compatibilidade Android | Identidade instalada e assinatura; Fase 07D |
| `camdeck_standalone.db` | Compatibilidade Android | Catálogo e origens cifradas existentes |
| `camdeck_managed_v1` | Compatibilidade Android | Sessão gerenciada e alias do Keystore |
| `camdeck_managed_selection_v1` | Compatibilidade Android | Seleção de grade existente |
| `camdeck_standalone_catalog_v1` | Segurança Android | Alias da chave do catálogo |
| `camdeck:standalone:*`, `camdeck:managed:*` | Segurança Android | AAD do ciphertext existente; trocar torna os dados ilegíveis |
| `camdeck:v1:source:` | Segurança/compatibilidade Server | Fallback somente leitura; novas gravações usam `livedock:v1:source:` |
| `camdeck.cameras.snapshots.` | Segurança/privacidade | Limpeza obrigatória de imagens antigas; nenhuma imagem nova é armazenada |
| `camdeck_session`, `camdeck_csrf` no sanitizador | Segurança | Logs históricos podem conter esses valores e precisam ser redigidos |
| `deploy/migrate-legacy.sh` | Migração | O script opera sobre a instalação anterior por definição |
| Relatórios de fases, CHANGELOG antigo, capturas, hashes e créditos | Histórico | Evidência; não deve ser reescrita |
| Repositório e remote `camdeck` | Pendência planejada | Renomeação do Gitea exige operação autorizada separada |

O inventário completo e os critérios estão em
[LIVEDOCK-MIGRATION.md](../development/LIVEDOCK-MIGRATION.md).

## 5. Mudanças por componente

### 5.1 Server e API

- `go.mod` e todos os imports internos usam o módulo LiveDock.
- `cmd/livedock-server` substitui `cmd/camdeck-server`.
- `config.Load` lê `LIVEDOCK_*` e usa os caminhos LiveDock por padrão.
- O binário aceita:
  - `--healthcheck-server` e `--healthcheck-gateway` (inalterados);
  - `--version`;
  - `--config PATH --migrate-legacy-identity [--skip-gateway-cleanup]`.
- Cookies, cabeçalho da API e prefixo de caminhos foram renomeados.
- O sanitizador de logs reconhece cookies novos e antigos.
- AAD novo e fallback legado foram adicionados em `security.Cipher.OpenSource`.
- `database.Store.MigrateCameraPaths` reescreve os caminhos em transação e
  `IntegrityCheck` executa `PRAGMA integrity_check`.
- Nenhuma rota, campo JSON, código HTTP ou regra de autorização mudou.

### 5.2 Gateway MediaMTX

- Caminhos novos: `livedock-<id>` e `livedock-<id>-sub`.
- A reconciliação só remove caminhos com prefixo `livedock-` que não estejam no
  conjunto desejado; caminhos manuais continuam intocados.
- Autenticação, autorização, revogação, auditoria de sessões, MAIN/SUB, RTSP,
  HLS e WebRTC reutilizam os mesmos fluxos.
- O MediaMTX upstream não foi alterado.
- O MediaMTX é parado antes da reescrita do banco; os caminhos dinâmicos antigos
  desaparecem com o reinício, enquanto o YAML estático e origens não gerenciadas
  permanecem.

### 5.3 Web

- `livedock_session`, `livedock_csrf`, `X-LiveDock-API-Version`.
- `livedock.monitor.v1.*`, `livedock.cameras.view.v1.*`,
  `livedock:view-change`, `window.__livedock`.
- Sessões Web antigas são invalidadas pela troca do cookie; o usuário faz novo
  login. A preferência visual antiga não é importada.
- A limpeza global de `camdeck.cameras.snapshots.` foi mantida.
- Nenhum armazenamento de imagens foi reintroduzido; Privacy Mode permanece.

### 5.4 Android

- Fixtures de teste foram atualizadas para caminhos e hosts LiveDock.
- O cliente gerenciado continua lendo `api_version` do corpo da resposta; o
  cabeçalho renomeado não quebra a negociação.
- applicationId, namespace, versão, assinatura, banco, preferências, aliases do
  Keystore e AAD não foram alterados.

### 5.5 Instalação nativa

- `native.sh`, `install.sh`, `uninstall.sh`, unidades, logrotate, healthchecks e
  symlinks usam LiveDock.
- Instalação limpa não cria conta, serviço, unidade ou diretório ativo com nome
  CamDeck.
- `native.sh upgrade` mantém checkpoint completo; `rollback` restaura banco,
  configuração, chave e release anterior; `uninstall` preserva dados.
- `migrate-legacy.sh` cobre a instalação anterior e oferece rollback.

### 5.6 Docker Compose e bundles

- Imagens, containers, volumes, variáveis, serviços e documentação usam
  LiveDock.
- `read_only`, `cap_drop`, `no-new-privileges`, `pids_limit`, `mem_limit`,
  usuários não-root, healthchecks e persistência foram preservados.
- Cada bundle inclui `SBOM.cdx.json` CycloneDX 1.5 e `SHA256SUMS`.
- Nenhuma imagem foi publicada no GHCR.

## 6. Migração de uma instalação CamDeck

Procedimento:

```bash
sha256sum --check --strict SHA256SUMS
sudo ./migrate-legacy.sh migrate
```

O script:

1. verifica o bundle e o lock de manutenção;
2. para e desabilita `camdeck-server.service`;
3. para o `mediamtx.service` para descartar caminhos dinâmicos antigos;
4. grava checkpoint em
   `/var/backups/livedock/camdeck-migration.XXXXXXXX` com estado, configuração,
   unidade, logrotate, binário antigo e marcador `complete`;
5. cria a conta `livedock`, copia estado e configuração, renomeia
   `camdeck.db` para `livedock.db` e ajusta proprietários e modos;
6. traduz `CAMDECK_*` para `LIVEDOCK_*` e os caminhos conhecidos;
7. instala release, unidade e logrotate LiveDock sem iniciar;
8. executa a verificação de integridade, descriptografia de todos os streams,
   reescrita de caminhos e nova verificação de integridade;
9. inicia MediaMTX e LiveDock Server e exige o healthcheck local;
10. em falha, remove a unidade nova e reinicia o serviço antigo.

O banco, a chave-mestra, as origens e credenciais cifradas, usuários,
permissões, dispositivos, configurações, logs e checkpoints antigos são
preservados. A sessão Web antiga não é migrada. Tokens de dispositivo continuam
válidos; o APP atualiza o catálogo no próximo sync.

Rollback:

```bash
sudo ./migrate-legacy.sh rollback camdeck-migration.XXXXXXXX
```

O rollback para o serviço antigo, restaura a unidade e o binário do checkpoint e
reinicia o MediaMTX e o Server antigos. Escritas posteriores ao checkpoint não
são mescladas. Caminhos `livedock-*` remanescentes devem ser removidos
manualmente se o MediaMTX não for reiniciado.

### 6.1 Homologação real no livedock-dev

A migração autorizada foi executada na instalação de desenvolvimento existente,
sem alterar hostname, IP, reverse proxy, DNS, firewall, VPN, Frigate, go2rtc ou câmeras.

**Backup anterior à migração**

- Diretório: `/var/backups/camdeck/phase-07c-pre-20261126T201232Z` (`0700`).
- Backup consistente do SQLite via API de backup, com `PRAGMA integrity_check`
  = `ok`.
- Cópia da chave-mestra, `server.env`, unidade systemd, logrotate, binário,
  diretório `/opt/camdeck` e logs.
- `SHA256SUMS` verificado para banco, chave, configuração, binário, unidade e
  logrotate.
- Inventário registrado: 1 usuário, 2 câmeras, 0 permissões, 4 streams, 1
  dispositivo, 1 sessão, 4 caminhos gerenciados, 0 settings e 5 migrações de
  schema.

**Bundle e migração**

- Bundle AMD64 verificado com SHA-256
  `13aa98d6c2b8c21b9f7f08e1d8b89612a85fc316fe5503a1819cf71e4d9b200a`.
- `sha256sum -c SHA256SUMS` aprovado; binário LiveDock `0.1.0-alpha.2-07c.1`.
- Checkpoint da migração:
  `/var/backups/livedock/camdeck-migration.<checkpoint>`.
- Saída da migração: 2 câmeras, 4 streams descriptografados, 2 caminhos
  reescritos, integridade `ok` antes e depois, 0 erros de limpeza do Gateway.
- O MediaMTX foi parado durante a troca; os caminhos dinâmicos antigos
  desapareceram e foram recriados com prefixo LiveDock.

**Estado após a migração**

| Item | Resultado |
|---|---|
| `livedock-server.service` | ativo e habilitado |
| `mediamtx.service` | ativo e habilitado |
| `camdeck-server.service` | inativo; unidade removida do systemd |
| Conta/grupo | `livedock` (UID/GID de sistema) |
| `/opt/livedock` | `root:root 755` |
| `/etc/livedock` | `root:livedock 750` |
| `/var/lib/livedock` | `livedock:livedock 700` |
| `/var/log/livedock` | `livedock:livedock 750` |
| `/etc/livedock/master.key` | `livedock:livedock 400` |
| `/etc/livedock/server.env` | `root:livedock 640` |
| `livedock.db` | `livedock:livedock 600` |
| Log | `livedock:livedock 640` |
| SQLite | `integrity_check=ok`; `foreign_key_check` vazio |
| Contagens | 1 usuário, 2 câmeras, 0 permissões, 4 streams, 1 dispositivo, 1 sessão, 4 gateway paths, 0 settings, 5 migrações |
| Caminhos no banco | 2 câmeras com prefixo `livedock-` |
| Caminhos no MediaMTX | 4 `livedock-*`, 0 `camdeck-*` |
| Credenciais | 4 streams verificados; reexecução idempotente com `streams_verified=4` e `paths_rewritten=0` |
| Estado antigo | `/var/lib/camdeck`, `/etc/camdeck`, `/opt/camdeck` e checkpoint preservados |

A conta temporária de homologação foi removida ao final. As contagens retornaram
exatamente ao baseline e não restou usuário, sessão ou dispositivo temporário.

**Autenticação Web, HTTPS e mídia**

- Endpoint HTTPS do host de desenvolvimento: `/login` = `200`; `/healthz` = `200`;
  HTTP = `301`.
- Login Web e API validados com a conta temporária; cookies
  `livedock_session`/`livedock_csrf`; o cookie antigo não é emitido.
- `/monitor`, `/api/v1/cameras`, `/api/v1/monitor/cameras`, `/api/v1/me` = `200`.
- Cabeçalho `X-LiveDock-API-Version: 1` validado no registro de dispositivo.
- Catálogo de dispositivo: 2 câmeras, 2 caminhos `livedock-*`, MAIN e SUB
  presentes.
- Revogação de dispositivo: `204`; token revogado retornou `401` em `/me` e
  `/catalog`.
- HLS MAIN e SUB: playlists `200`; variante, áudio e segmento fMP4 `200`.
- RTSP MAIN: H.264 2560x1440 + AAC; decodificação de 4 s com exit `0`.
- RTSP SUB: H.264 1280x720; decodificação de 4 s com exit `0` (aviso benigno de
  DTS no muxer nulo).
- WebRTC: WHEP `POST` para `livedock-...-sub`; vídeo 1280x720,
  `readyState=4`, faixa de vídeo `live`, UI `WEBRTC` e `1 de 1 ao vivo`.
- Logout Web revogou a sessão WHEP; a lista do MediaMTX caiu para 0.
- `/logs` = `200`, sem marcadores de senha ou Bearer; rotação forçada criou
  `livedock-server.log.1`, manteve o serviço ativo e o health `200`.

**Teste de áudio no APP**

- A validação do APP exigiu um harness temporário e reversível porque o tablet
  estava sem rede Wi-Fi ativa: proxy HTTPS local via `adb reverse`, proxy TCP
  RTSP local e `LIVEDOCK_PUBLIC_RTSP_BASE` temporário em loopback.
- O valor anterior do RTSP público foi restaurado ao final e o serviço foi
  reiniciado; o proxy, o `adb reverse` e o `http_proxy` global foram removidos.
- Nenhuma alteração permanente de DNS, VPN, firewall, reverse proxy ou IP foi feita.
- O tablet validou MAIN individual, grade SUB, ativação de áudio AAC em MAIN,
  mute e retorno ao SUB com liberação da conexão MAIN. Detalhes na seção 7.1.

## 7. Validação

| Verificação | Comando/ambiente | Resultado |
|---|---|---|
| Testes Go | `go test ./...` | PASS |
| Testes Go com race | `go test -race ./...` | PASS |
| Vet | `go vet ./...` | PASS |
| Formatação | `gofmt -l .` | vazio |
| Diff whitespace | `git diff --check` | PASS |
| Testes JVM Android | `./gradlew :app:testDebugUnitTest` | 57 testes, 0 falhas, 0 erros |
| Lint Android | `./gradlew :app:lintDebug` | 0 erros, 109 avisos |
| Release Android | `./gradlew :app:assembleRelease` | PASS |
| Pacote/versão/assinatura | `aapt` e `apksigner` | `net.homepanellite.app`, `2`, `0.1.0-alpha.2`, debug `88fe1128...` |
| JavaScript | `node --check` em `web-init.js`, `cameras.js`, `monitor.js`, `logs.js` | PASS |
| Tokens de cor | `python3 scripts/audit/check-color-tokens.py` | 18 mappings, 20 pares WCAG AA |
| Gitleaks | `gitleaks dir .` | 0 achados na árvore atual |
| Instalação limpa AMD64 | Debian 13, bundle AMD64 | PASS; serviços ativos, health 200, sem nomes CamDeck |
| Instalação limpa ARM64 | Debian 13, bundle ARM64 | PASS; serviços ativos, health 200, sem nomes CamDeck |
| Upgrade | Debian 13 ARM64, bundle 07c.2 sintético | PASS; checkpoint criado, release ativada |
| Rollback | Debian 13 ARM64 | PASS; release e banco anteriores restaurados |
| Uninstall | Debian 13 ARM64 | PASS; unidades removidas, dados preservados |
| Migração | Clone Debian 13 AMD64 de instalação 07A real | PASS; 1 câmera, 2 streams descriptografados, SQLite `ok`, caminhos `livedock-*`, estado antigo preservado |
| Rollback da migração | Mesmo clone | PASS; 07A.3 ativo, health 200, caminhos `camdeck-*` recriados, unidade nova removida |
| Docker Compose | Host Linux AMD64, bundle final | PASS; ambos containers healthy, health 200, nomes LiveDock |

A migração com dados reais foi executada no `livedock-dev` nesta atividade. A
validação em clone descartável da VM 07A permanece como ensaio anterior. A
reprodução RTSP/HLS/WebRTC com câmeras reais e o APP no reference Android tablet foram
executados após a migração.

Ainda não executados:

- suíte de instrumentação Android completa;
- Safari/H.265 nativo, 12 streams e soaks longos;
- auditoria independente e teste de penetração;
- homologação de produção.

### 7.1 Homologação Android no reference Android tablet

- APK instalado in-place: `adb install -r` retornou `Success`.
- `firstInstallTime` preservado (`2026-11-24 18:04:52`).
- `versionCode=2`, `versionName=0.1.0-alpha.2`, package
  `net.homepanellite.app`.
- Assinatura Android Debug preservada:
  `88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620`.
- APK instalado idêntico ao artefato
  `af1beef543dd8ddbcaf06598ced1ea8d7dc84f480f394b90cdb59f6db1084eb6`;
  o APK anterior era `ae0ac64b...`.
- Standalone preservado; a lista permaneceu vazia como antes, sem limpeza de
  dados.
- Login gerenciado, catálogo, autenticação e caminhos `livedock-*` validados
  com conta temporária. O tablet não tinha rede Wi-Fi ativa; a conexão HTTPS e
  RTSP foi feita por um harness reversível de `adb reverse` + proxy local. O
  `http_proxy`, os reverses e os proxies foram removidos ao final.
- Reprodução individual: MAIN, sessão RTSP `dev#` em caminho `livedock-*`,
  Media3 `Reproduzindo`, primeiro frame e decoder de hardware.
- Grade: 2 sessões SUB, decoders H.264/H.265, frames contínuos.
- Áudio: C2 alternou para MAIN (AAC, 8 kHz, mono), sessão MAIN ativa.
- Mute na grade: retornou às 2 sessões SUB e liberou a conexão MAIN. A pendência
  de áudio MAIN/mute/retorno ao SUB foi concluída no tablet físico.
- `FLAG_SECURE` não foi alterado.
- Ao final, o APP foi desconectado do servidor e voltou ao modo Standalone. A
  conta, o dispositivo e as sessões temporárias foram removidos; as contagens
  do banco retornaram ao baseline.

## 8. Artefatos e checksums

| Artefato | Tamanho | SHA-256 |
|---|---:|---|
| `livedock-server-linux-amd64` | 15.040.674 bytes | `6e6963abf2464dbec17c8cb7dc7b19fbf885d6662f75fc833fbf3d53debbd453` |
| `livedock-server-linux-arm64` | 14.155.938 bytes | `46035df92d9778c48b2a924652bad54db75ab0bf05076c15fca23cde670554dc` |
| Bundle AMD64 `.tar.gz` | 34.855.842 bytes | `13aa98d6c2b8c21b9f7f08e1d8b89612a85fc316fe5503a1819cf71e4d9b200a` |
| Bundle ARM64 `.tar.gz` | 36.472.590 bytes | `c7ba4f89a49161b6434e07b91b0418318bd988dbe0ad96861b584abddf8a9737` |
| `SHA256SUMS` AMD64 | — | `3b26dafae4dca23011b2377fb0df055f30a139b345b908ebfc425d3e8cd1667f` |
| `SHA256SUMS` ARM64 | — | `f9efc2c69066b245e350254090644177be113d4c53b9a0cada4668d837e2b8fc` |
| `SBOM.cdx.json` AMD64 | — | `7f9d2409f358154e9d3f072b570f4fa9646adb788639cebf08b33f4d23e1b585` |
| `SBOM.cdx.json` ARM64 | — | `d2c1e42f380676bf5022196a9a4f600eed7ac20c55cf8e880d0df5b6f56ef258` |
| `livedock-app-0.1.0-alpha.2-release.apk` | 1.822.583 bytes | `af1beef543dd8ddbcaf06598ced1ea8d7dc84f480f394b90cdb59f6db1084eb6` |

Os artefatos estão fora do Git em `artifacts/`. Os bundles incluem binários
LiveDock, MediaMTX oficial 1.21.4, unidades, logrotate, Compose, instalador,
migração, licenças, SBOM e manifesto. O APK mantém o tamanho da Fase 07B; o hash
muda por metadados de build e não por identidade, assinatura ou versão.

## 9. Docker Compose

O smoke foi executado em host Linux AMD64 com Docker Compose v2, usando o bundle
final:

- `init-compose.sh` criou o estado com UIDs 10001/10002;
- imagens `livedock-server` e `livedock-mediamtx` foram construídas;
- containers `livedock-linux-amd64-server-1` e
  `livedock-linux-amd64-mediamtx-1` ficaram `healthy`;
- `/healthz` respondeu `200`;
- o Control API aceitou as credenciais do Server;
- o catálogo reconciliou caminhos LiveDock;
- nenhum container, imagem ou volume ativo usou nome CamDeck;
- nenhuma imagem foi publicada no GHCR.

O primeiro reconcile pode falhar com `401` enquanto o MediaMTX inicia depois do
Server; o retry de 30 s corrige o estado. Esse comportamento é anterior à 07C e
não bloqueia o healthcheck do Server.

## 10. Riscos residuais

- A migração depende de parar os serviços e de uma janela de manutenção. O
  rollback não mescla escritas posteriores ao checkpoint.
- A sessão Web antiga é invalidada; usuários precisam autenticar novamente.
- O APP gerenciado mantém o catálogo antigo até o próximo sync; a reprodução
  pode falhar nesse intervalo.
- O AAD legado do Server permanece legível até uma re-cifragem futura. Novas
  gravações já usam o AAD LiveDock.
- O caminho do módulo Go é provisório e não há repositório GitHub.
- O primeiro reconcile após a subida do Compose pode registrar `401` transitório.
- O tablet não tinha rede Wi-Fi ativa; a validação do APP usou um harness
  reversível de `adb reverse` e proxy local. O caminho direto pela LAN/VPN
  permanece sem revalidação nesta atividade. O `http_proxy`, os reverses, o
  proxy e o `LIVEDOCK_PUBLIC_RTSP_BASE` temporário foram removidos/restaurados.
- A sessão gerenciada temporária do APP foi removida no disconnect. O catálogo
  Standalone e as preferências gerais foram preservados; o usuário precisará
  conectar novamente ao servidor.
- O novo repositório `livedock` está vazio. A branch padrão e as proteções não
  puderam ser inspecionadas sem autenticação de proprietário; a API anônima
  retornou `404` por ser privado.
- O Pull Request está aberto e depende de revisão humana; não há merge.
- RTSP continua em texto claro e restrito a LAN/VPN.
- O APK usa a chave debug; a assinatura oficial não existe.
- A auditoria independente e a homologação de produção continuam pendentes.

## 11. Pendências para assinatura Android

- Decidir o domínio e o applicationId definitivos.
- Gerar a chave de produção offline e o alias `livedock-release`.
- Registrar o package e a verificação de desenvolvedor.
- Planejar exportação/importação do catálogo Standalone, credenciais cifradas,
  sessão gerenciada, banco, preferências e aliases do Keystore.
- Definir a re-cifragem de AAD `camdeck:*` para `livedock:*`.
- Documentar que a troca de package não permite atualização in-place.
- A pendência de mute/retorno ao SUB foi concluída no reference Android tablet nesta atividade;
  revalidar após a assinatura oficial e a migração de dados da Fase 07D.

## 12. Preparação para o novo repositório Gitea

A Fase 07C não criou nem renomeou o repositório. Antes da operação autorizada:

1. confirmar o nome `livedock` e o proprietário no Gitea;
2. planejar redirect do nome antigo e atualização de remotes, worktrees, deploy
   keys e runners;
3. verificar o módulo Go provisório contra o host público escolhido;
4. atualizar links, badges, documentação e instruções de clone;
5. executar Gitleaks no histórico e revisar permissões do repositório;
6. preservar `archive/phase-00-original-history` e não reescrever o histórico;
7. publicar somente após aprovação humana, com a branch revisada.

### 12.1 Inspeção não destrutiva do novo repositório

O clone local informado foi inspecionado sem alterações:

| Item | Resultado |
|---|---|
| Caminho | `<workspace>/livedock` |
| Remote | Gitea privado `your-org/livedock` |
| Branch local | `main` (unborn, sem commits) |
| Commits | nenhum (`git log` falha por ausência de commits) |
| Refs | `.git/refs` vazio |
| Arquivos rastreados | nenhum |
| Arquivos não versionados | nenhum |
| Refs remotas | `git ls-remote origin` vazio |
| API Gitea anônima | `404` para repositório privado |
| Proteção de branches | não inspecionável sem autenticação de proprietário |

Estratégia de transferência do histórico sanitizado, para a fase de migração
definitiva:

1. Não modificar o repositório novo nesta fase.
2. Após o merge da 07C, criar uma cópia de trabalho a partir do `develop` do
   CamDeck com o histórico sanitizado. Não transferir
   `archive/phase-00-original-history`.
3. Executar Gitleaks no histórico completo e revisar URLs privadas, credenciais,
   artefatos, logs e capturas.
4. Publicar `develop` no novo repositório, definir `develop` como branch padrão e
   proteger `main`, `beta` e `develop` conforme a política aprovada.
5. Criar `main` e `beta` somente quando houver versões homologadas.
6. Atualizar o módulo Go, remotes, worktrees, deploy keys, runners, links e
   documentação em uma fase autorizada.
7. Manter o nome antigo reservado/redirecionado durante a transição e não
   reescrever o histórico compartilhado.

## 13. Rollback

### Rollback da branch

Reverter os commits da branch ou restaurar os arquivos a partir de `develop`.
Não reescrever histórico compartilhado. Como não há merge, `develop` permanece
no commit `16712c3`.

### Rollback de uma instalação LiveDock

```bash
sudo ./native.sh rollback checkpoint.XXXXXXXX
```

Restaura banco, chave, configuração e release do checkpoint. Escritas
posteriores não são mescladas.

### Rollback de uma migração CamDeck

```bash
sudo ./migrate-legacy.sh rollback camdeck-migration.XXXXXXXX
```

Restaura a unidade e o binário antigos e reinicia o serviço antigo. O estado
antigo nunca foi modificado. O estado LiveDock permanece para inspeção.

## 14. Não executado

- Merge em `develop`.
- Criação de `main` ou `beta`.
- Renomeação do repositório ou do remote Gitea.
- Geração de Keystore oficial ou alteração de applicationId/namespace.
- Migração de banco, preferências, aliases ou AAD Android.
- Alteração de reverse proxy, DNS, firewall, VPN, virtualization host, Frigate, go2rtc ou câmeras.
- Fork ou alteração do MediaMTX upstream.
- Publicação no GitHub ou GHCR.
- Início da Fase 07D.

## 15. Estado final

FASE 07C — IDENTIDADE TÉCNICA LIVEDOCK HOMOLOGADA, AGUARDANDO MERGE.

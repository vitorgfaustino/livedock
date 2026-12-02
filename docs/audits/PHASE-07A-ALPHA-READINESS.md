# Fase 07A — Alpha interna: homologação, segurança e empacotamento

Data: 26/11/2026
Branch: `agents/phase-07a-alpha-readiness`
Base: `origin/develop` `f8cb3627ad7f7f8cb3516e4c5ee7e7b76783410f`
(merge do PR #14, Fase 06B)
Status: **concluída com ressalvas, aguardando revisão humana**
Distribuição pública: **bloqueada** até assinatura oficial, verificação de
desenvolvedor e auditoria independente.

Nenhum push, merge, release, publicação no GitHub/GHCR, criação de `main`/`beta`,
container de produção ou início da Fase 07B foi realizado.

## 1. Escopo e restrições

A Fase 07A preparou a Alpha interna para instalação, atualização, rollback e
auditoria sem adicionar funcionalidades de produto. Foram preservados:

- 57 testes JVM Android;
- Media3 1.8.0 e MediaMTX 1.21.4;
- APP Standalone e Gerenciado;
- MAIN/SUB, WebRTC, HLS fMP4, áudio, PiP Web, Privacy Mode e logs;
- autenticação, revogação de dispositivos e identidade visual CamDeck Dark;
- applicationId, namespace, versionCode, versionName e assinatura provisória.

Não foram alterados tablet, firmware, Frigate, go2rtc, câmeras, firewall, reverse proxy,
DNS, VPN, network controller, virtualization host ou container de produção. A validação nativa e o Compose
ocorreram em VMs Debian 13 descartáveis e em containers locais.

## 2. Estado Git

| Item | Valor |
|---|---|
| Branch | `agents/phase-07a-alpha-readiness` |
| Base | `origin/develop` `f8cb362` |
| PR #14 / 06B | integrado; ancestralidade confirmada |
| Stashes | nenhum |
| Tags | nenhuma nova |
| Push | branch `agents/phase-07a-alpha-readiness` publicada no remoto autorizado |
| Pull Request | #15 para `develop`; merge não realizado |
| Commit de código final | `707d4a2`; commits posteriores registram a revisão e a publicação |

Arquivos rastreados modificados: código do Server, `MultiActivity.kt`,
`monitor.js`, unidades systemd e logrotate. Arquivos novos: `deploy/` e
`server/internal/gateway/revocation.go`. Artefatos compilados permanecem fora do
Git em `artifacts/`.

## 3. Baseline preservado

| Item | Baseline | Resultado |
|---|---|---|
| Testes JVM | 57 | 57 aprovados, 0 falhas/erros |
| APK release-test | 1.863.927 bytes | 1.864.199 bytes; versão e assinatura debug preservadas |
| Media3 | 1.8.0 | 1.8.0 |
| MediaMTX | 1.21.4 | 1.21.4 oficial, SHA-256 upstream verificado |
| Server AMD64 | 15.016.098 bytes | 15.077.538 bytes |
| applicationId/namespace | `net.homepanellite.app` | inalterados |
| versionCode/versionName | 2 / `0.1.0-alpha.2` | inalterados |

A diferença de tamanho do APK decorre das correções de mute/retorno ao SUB e do
build R8, não de mudança de identidade ou assinatura. O certificado debug
continua `88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620`.

## 4. Homologação funcional

### 4.1 Server e API

Testes Go executados na árvore final:

```text
go test ./...        PASS
go test -race ./...  PASS
go vet ./...         PASS
gofmt -l             vazio
git diff --check     PASS
```

Cobertura relevante adicionada ou exercitada:

- revogação MAIN/SUB e preservação de sessões novas no retry;
- auditoria periódica de sessões sem autorização atual, independente do
  `cutoff` da revogação;
- isolamento de sessão WHEP por hash de sessão web;
- pinagem de DNS, rejeição de respostas mistas e CIDRs de negação;
- rejeição de `rtsp+ws`, `rtsps`, userinfo e esquemas não RTSP;
- sanitização de userinfo/query em logs;
- setup, login, CSRF, permissões, câmeras, dispositivos, HLS/WHEP, revogação e
  trusted proxies existentes.

### 4.2 Instalação nativa AMD64

VM Debian 13 AMD64 isolada, sem Go/Gradle no host de destino. O bundle oficial
foi verificado com `sha256sum --check --strict SHA256SUMS` e o MediaMTX com
`--validate-conf`.

Resultados da fixture sintética:

- PASS bootstrap, criação/edição de câmera, registro de dispositivo, catálogo e
  acesso autorizado a logs;
- PASS RTSP e HLS fMP4 para MAIN e SUB, com origem compartilhada por perfil;
- PASS interrupção real do Control API, revogação persistida, retry de MAIN/SUB
  e auditoria de sessões após a recuperação;
- PASS rotação forçada de logs, continuidade de escrita, compressão, permissões
  e busca de segredos sintéticos antes/depois da rotação;
- PASS reinício nativo com usuário, sessão, câmera e chave-mestra preservados;
- PASS soak de 30 minutos com dois perfis (detalhes na seção 9);
- a liberação após logout exigiu espera de 90 s por causa do muxer HLS do
  MediaMTX e passou no teste curto final `07a.3`.

A primeira execução da fixture falhou por permissão do arquivo de configuração
da origem sintética e por ausência de `python3` na VM. A fixture foi corrigida e
a execução válida repetida; não foi um defeito do produto.

### 4.3 Retorno ao SUB ao silenciar

A correção foi aplicada no controlador Web e no APP. O controlador Web foi
exercitado com o `monitor.js` real em harness de navegador, com um player de
teste e os caminhos MAIN/SUB:

```text
tentar áudio: role=main, path=camdeck-1, audioHLS=true, preferred=sub
silenciar:    role=sub,  path=camdeck-1-sub, audioHLS=false, audioWanted=false
```

Isso comprova a restauração do papel preferido e a saída do transporte HLS
temporário no controlador. No APP, a mesma regra foi implementada em
`MultiActivity.kt` (`startMainForAudio`/`mute`/`audioReturnSession`) e o build
release foi concluído.

O APK final foi validado e instalado in-place no reference Android tablet:
`versionCode=2`, `versionName=0.1.0-alpha.2`, `firstInstallTime` preservado e
certificado debug `88fe1128…` idêntico ao APK anterior. applicationId,
namespace, assinatura e dados existentes não foram alterados.

A tentativa de homologação da interação de áudio com duas câmeras sintéticas
foi bloqueada pela fixture de rede: o cliente RTSP do tablet recebeu
`DESCRIBE 400` antes de abrir os streams, tanto pelo caminho ADB reverse quanto
pelo relay no servidor de desenvolvimento. As câmeras de teste foram removidas
do APP. Portanto, a reprodução SUB, a ativação MAIN, o mute, o retorno ao SUB e
a liberação MAIN **não foram comprovados no tablet nesta atividade**. A
homologação sonora audível anterior é da Fase 06B; esta interação permanece
pendente em dispositivo físico. O controlador Web foi validado no harness e o
build Android passou.

### 4.4 Web, HLS e sessões

Os testes históricos da 06A/06B para HLS fMP4, WHEP, PiP, Safari e codecs não
foram repetidos integralmente. Foram reexecutados os fluxos de Server,
autorização, HLS/RTSP sintéticos, revogação e logs. A sessão WHEP agora exige o
mesmo hash de sessão web em `PATCH`/`DELETE`.

No livedock-dev, após a atualização, duas câmeras reais autorizadas entregaram
playlists HLS MAIN e SUB com HTTP 200 via HTTPS/reverse proxy. A página `/logs` respondeu
200, o logout respondeu 204 e as quatro sessões HLS foram encerradas. Em um
segundo teste, uma sessão HLS foi criada e a sessão web correspondente foi
removida diretamente do banco, sem logout ou kick. A auditoria periódica do
Server encerrou a sessão HLS em menos de 40 s, comprovando a recuperação segura
após uma revogação perdida. A sessão de teste foi removida e o banco permaneceu
com 1 usuário, 2 câmeras, 1 dispositivo e 1 sessão real.

## 5. Segurança

A revisão completa, com achados por severidade e análise de alcançabilidade,
está em
[PHASE-07A-SECURITY-REVIEW.md](../security/PHASE-07A-SECURITY-REVIEW.md).

Resumo:

| Severidade | Quantidade | Situação |
|---|---:|---|
| Crítica | 0 | — |
| Alta | 5 | 4 corrigidas; 1 não alcançável no uso atual (Guava) |
| Média | 3 | 2 corrigidas; 1 não alcançável no uso atual (Kotlin build) |
| Baixa | 6 | corrigidas ou operacionais |
| Residual | 8 | ver seção 13 |

O Server Go não apresentou vulnerabilidades no `govulncheck` final. O Web
(HLS.js/HTMX) não apresentou avisos no OSV. O APK contém Guava 33.3.1-android e
o build usa Kotlin Gradle Plugin 1.9.24; ambos permanecem na faixa afetada, sem
caminho de exploração demonstrado no uso atual e sem atualização nesta fase.

## 6. MediaMTX e GO-2026-6278

Fontes oficiais consultadas: Go Vulnerability Database
(https://pkg.go.dev/vuln/GO-2026-6278 e `vuln.go.dev/ID/GO-2026-6278.json`),
GitHub Advisory Database (https://github.com/advisories/GHSA-w67g-5rqw-f597),
código e releases oficiais do `gorilla/websocket` e `go.mod`/releases oficiais do
MediaMTX.

| Item | Registro |
|---|---|
| Versão afetada | `github.com/gorilla/websocket` v1.5.3, fixada pelo MediaMTX 1.21.4 |
| Faixa do Go DB | introduzida em 1.5.3; corrigida em `1.5.4-0.20240701034025-d67f41855da4` |
| Correção | commit `d67f41855da42d7bccd9ef050c49f7e54e783b95` (troca `math/rand` por `crypto/rand`) |
| Release corrigida | não há tag oficial; a última tag é v1.5.3 e ainda usa `math/rand` |
| MediaMTX mais recente | v1.21.4, de 15/11/2026, ainda fixa v1.5.3 |
| Severidade | Medium no GitHub Advisory; o Go DB não publica score |

O GitHub Advisory declara faixa `< 1.5.3` com correção em 1.5.3, mas o código
da tag v1.5.3 ainda usa `rand.Uint32()` e o Go DB marca a reintrodução em 1.5.3.
Para o binário Go, prevalecem o Go DB e o código verificado: **v1.5.3 é afetada
e não há release oficial corrigida**.

Caminho vulnerável: máscara de frames de **cliente** WebSocket. A exploração
exige que o produto atue como cliente WS contra um par controlado/observável.
No MediaMTX, isso ocorre apenas em origens `rtsp+ws://`/`rtsps+ws://`, via
`gortsplib/client_tunnel_websocket.go` e `Source.Run`. O caminho de servidor WS
(`Upgrader.Upgrade`) não gera máscara de cliente.

Justificativa de inacessibilidade: o Server aceita apenas `rtsp://`, força
`rtspTransport: tcp`, rejeita `rtsp+ws`/`rtsps+ws`, o bundle tem `paths: {}` e o
Control API é loopback/autenticado. O risco residual é uma origem WS adicionada
manualmente ou uma mudança futura do MediaMTX. Não houve atualização nesta fase
porque não existe release oficial corrigida do MediaMTX nem do
`gorilla/websocket`; um pseudo-build quebraria o baseline homologado.

Evidências locais: `govulncheck -mode binary` (1 aviso),
`govulncheck -mode source` (traço de cliente WS) e inspeção do código/config.

## 7. Instalação nativa e ciclo de vida

O bundle `native.sh` implementa:

- `install`: contas de serviço, diretórios, chave-mestra, segredo interno,
  unidades, logrotate, validação de configuração e start;
- `upgrade`: validação, novo slot, unidades atualizadas, checkpoint com banco
  WAL/SHM, chave, configurações e release anterior, ativação e rollback
  automático em falha;
- `rollback <checkpoint>`: confirmação explícita, restauração integral do estado
  e da release anterior;
- `uninstall`: para/desabilita serviços e remove unidades/links, preservando
  dados, configurações, logs e releases.

Validação executada na VM Debian 13 AMD64:

| Operação | Resultado |
|---|---|
| Instalação limpa `07a.2` | serviços ativos; hashes, arquitetura e configuração validados |
| Upgrade `07a.2` → `07a.3` | checkpoint `checkpoint.aGH4ctSN`; release `07a.3` ativa; usuário, câmera, banco, chave e dois caminhos preservados |
| Rollback `07a.3` → `07a.2` | confirmação explícita; release `07a.2` ativa; dois caminhos e dados preservados |
| Upgrade novamente para `07a.3` | checkpoint `checkpoint.V6trxk3c`; release final ativa |
| Uninstall | serviços inativos; banco, chave-mestra e `server.env` preservados |
| Reinstall `07a.3` | serviços ativos; release final e dois caminhos preservados |

O rollback restaura banco, chave, configuração do Server, configuração do
MediaMTX, binários e unidades do checkpoint. Escritas posteriores ao checkpoint
não são mescladas.

### 7.1 Implantação no livedock-dev

| Item | Antes | Depois |
|---|---|---|
| Versão do Server | `0.1.0-alpha.2` | `0.1.0-alpha.2-07a.3` |
| SHA-256 do binário | `0aa10773…` | `f90d00b5…` |
| Usuários | 1 | 1 |
| Câmeras | 2 | 2 |
| Dispositivos | 1 | 1 |
| Sessões | 1 | 1 |
| Caminhos no MediaMTX | 4 | 4 |
| Integridade SQLite | ok | ok |

Backup consistente antes da atualização:
`/var/backups/camdeck/phase-07a-20261126-175234`, com banco, WAL/SHM,
chave-mestra, `server.env`, binário anterior, unidade anterior e configuração do
MediaMTX. A integridade do banco copiado foi verificada.

A atualização usou o instalador oficial do Server
(`server/scripts/install.sh --binary … --start`), preservando banco, chave,
usuários, câmeras, dispositivos e `server.env`. A unidade passou a conter
`AF_NETLINK`; a chave foi ajustada para `0400` e `server.env` para `0600`.

Validação via HTTPS/reverse proxy:

- `/healthz`: `200`, versão `0.1.0-alpha.2-07a.3`;
- `/login`, `/monitor`, `/cameras`, `/logs`: `200`;
- HLS MAIN/SUB das duas câmeras: `200`;
- logout: `204`; sessões HLS: `0`;
- auditoria de sessão removida sem kick: HLS `1 → 0` em menos de 40 s.

reverse proxy, firewall, DNS, VPN, Frigate, go2rtc e câmeras não foram modificados. A
validação interativa do APP Gerenciado no tablet não foi concluída porque a
sessão gerenciada e as credenciais de conta não estavam disponíveis; a API de
dispositivos foi coberta pelos testes Go e pela fixture nativa.

## 8. Docker Compose

O perfil `deploy/compose.yml` usa:

- Linux host networking, necessário para RTSP e ICE previsíveis;
- containers `read_only`, `cap_drop: [ALL]`, `no-new-privileges`, `init`,
  `pids_limit: 128`, `mem_limit: 512m` e rotação de log;
- Server `10001:10001` e MediaMTX `10002:10002`, sem root;
- estado persistente com banco, chave-mestra, `server.env`, configuração e logs;
- healthchecks do Server e do Control API;
- `depends_on` com condição `service_healthy`.

Validação:

- ARM64: stack final `07a.3` saudável; setup, câmera, logs e autenticação
  interna Server→MediaMTX passaram; os dois caminhos MAIN/SUB permaneceram após
  restart e após update/rollback de imagem;
- AMD64: imagens construídas e stack completa iniciada sob emulação;
  healthchecks do Server e do MediaMTX passaram;
- a primeira reconciliação pode receber `401` antes de o MediaMTX aceitar o
  Control API; o Server repete a cada 30 s e recupera sem reinício. O cliente
  não reutiliza conexões keep-alive de uma instância anterior;
- Docker Desktop não é suportado para este perfil; a validação de execução
  completa foi em Docker Linux/OrbStack.

## 9. Desempenho e estabilidade

Soak nativo de 30 minutos, dois perfis MAIN/SUB, HLS contínuo, VM Debian 13
AMD64 com 2 vCPU e 2 GiB. O bundle em teste era o candidato `07a.2`; o código é
idêntico ao `07a.3`, exceto a string de versão e o `DisableKeepAlives` do
Control API. O teste final curto do `07a.3` está registrado abaixo.

Resultado: **PASS**, `elapsed_s=1809` (30 min 09 s), 179 ciclos, dois perfis.

| Métrica | Mínimo | Máximo | Média |
|---|---:|---:|---:|
| Server RSS (amostras estáveis) | 53.576 KiB | 54.980 KiB | 54.258 KiB |
| MediaMTX RSS (amostras estáveis) | 73.532 KiB | 76.388 KiB | 74.875 KiB |
| Threads do Server | 13 | 13 | 13 |
| Threads do MediaMTX | 13 | 14 | 13,9 |
| FDs do Server | 13 | 13 | 13 |
| FDs do MediaMTX | 17 | 17 | 17 |

O primeiro teste pós-soak usava espera de 45 s para a liberação do stream após
logout. O MediaMTX mantém o muxer HLS por até 60 s após a última requisição
(`hlsMuxerCloseAfter` padrão) e os caminhos ainda estavam `ready` nesse prazo,
sem leitores. A liberação foi confirmada após cerca de 80 s. O teste foi
corrigido para esperar 90 s e passou no build final `07a.3`, junto com um teste
curto de 65 s, RTSP/HLS, revogação, rotação, restart e logout. A falha de 45 s é
um limite de teste, não uma sessão residual com leitor ativo.

O teste curto final `07a.3` também passou:

```text
PASS bootstrap, camera create/edit, device register/catalog, authorized logs
PASS RTSP and HLS fMP4 for both profiles, shared origin per profile
PASS real Control API interruption, persisted revocation and retry of MAIN/SUB
PASS forced log rotation, write continuity, compression, modes and synthetic secret check
PASS native restart with persistent user, session, camera and master key
PASS soak elapsed_s=65 cycles=6 two profiles
PASS logout and automatic upstream release after last viewer
```

Não se declara estabilidade 24/7, capacidade para 12 streams ou dimensionamento
de produção. Os valores são de uma VM de laboratório.

## 10. Artefatos, hashes e SBOM

Bundle final: `0.1.0-alpha.2-07a.3`, em
`artifacts/phase-07a-alpha.2-07a.3/` (fora do Git).

| Artefato | Tamanho | SHA-256 |
|---|---:|---|
| Server Linux AMD64 | 15.077.538 | `f90d00b51b38266bc741bd69e44425c716e7f69723b3ec14c856cade0ebf23bb` |
| Server Linux ARM64 | 14.155.938 | `6d3533c8beae642f149ead7cdcbfbe4f32dccc6272347b0caa117825351c8fcf` |
| APK release-test | 1.864.199 | `70fe8d0c405a9576ea97a3088454d600bb770a86f8d82da6aa203d0636adf689` |
| MediaMTX AMD64 | 56.853.466 | `e64868f1cfedc3d4d3d009021216c8d1b5d4dcac94562e07ce1665a04f76c72c` |
| MediaMTX ARM64 | 66.542.822 | `b8dfe611821ed897683bfb4f6513ece014c7416e847625f8a84f248d9fd50c55` |
| Manifesto AMD64 | — | `b843fca8dbb298604d95a1784039f72ad3618b3ff3f618a665475e01e46400e3` |
| Manifesto ARM64 | — | `1b773850f76efc5f776ff652146f683397bbda15cd8f3adaf0efe4e3124d6bcc` |
| SBOM Server | — | `7d945d474dd6c40ad4c44160fb354da4cf6e259f2832936b3ff6f371d52e2daa` |
| SBOM APP | — | `4b7de36bdeba58d1b8c7bf113be8f724046235c2520713021d0a7f822dc97c86` |
| SBOM MediaMTX | — | `3a34ea1f2c68d3c5e4e06a09e93a62c55c98c74adc1f703b38f088ecb9dbfd4d` |
| SBOM Android build | — | `faa5492d6aac33a17825205393f711b0f23f5e972c9e27bb821291385b504668` |

O APK foi verificado com `apksigner`: assinatura v2 válida, um signatário,
certificado debug. Package `net.homepanellite.app`, versionCode 2, versionName
`0.1.0-alpha.2`, minSdk 31, targetSdk 34, compileSdk 35.

Reprodutibilidade: duas compilações consecutivas do Server `07a.3` com o mesmo
código, Go 1.26.11, `-trimpath`, `-buildvcs=false` e `CGO_ENABLED=0` produziram
hashes idênticos. A diferença entre `07a.1`, `07a.2` e `07a.3` decorre de
correções e da string de versão, não de empacotamento não determinístico.

SBOMs CycloneDX 1.5 incluem os componentes Go, Android, Maven, npm e MediaMTX,
com purls. Licenças e avisos estão em `licenses/` no bundle. A revisão de
licenças não é uma auditoria legal completa.

## 11. Android: identidade e assinatura

O plano está em
[ANDROID-IDENTITY-PLAN.md](../android/ANDROID-IDENTITY-PLAN.md). Resumo:

- applicationId proposto `net.camdeck.app`, sujeito à posse do domínio reverso e
  à aprovação do proprietário;
- chave RSA 4096, alias `camdeck-release`, validade mínima de 25 anos, gerada
  offline e guardada fora do repositório;
- dois backups criptografados independentes, restauração testada;
- assinatura e verificação locais com `apksigner`;
- a mudança de applicationId cria um novo app, sem update in-place; exige
  exportação/importação do Standalone e re-registro de dispositivos;
- a chave oficial não foi gerada e não foi entregue a agente, Runner ou Server.

A documentação oficial de verificação de desenvolvedor foi consultada. A partir
de 30/09/2026, o Brasil participa da primeira fase em lojas e dispositivos
certificados; instalações ADB continuam permitidas. Distribuição ampla fora da
Play Store exige identidade verificada e registro do package name; há
distribuição limitada para até 20 dispositivos e fluxo avançado para apps não
registrados. Essas decisões são do proprietário e não foram executadas.

## 12. Privacidade, logs e permissões

Confirmado:

- sem snapshots, thumbnails, gravação ou imagens persistidas pelo Server;
- limpeza global das chaves legadas `camdeck.cameras.snapshots.*` no Web;
- lista administrativa sem abrir vídeo e sem miniaturas;
- `FLAG_SECURE` nas telas Android de login, lista, reprodução e configuração;
- PiP Web restrito à câmera selecionada, encerrando as demais conexões;
- Privacy Mode habilitado por padrão, sem novos controles fictícios;
- logs com `0600`/`0640`, sanitização de credenciais, userinfo e query;
- chave-mestra `0400`, estado `0700`, `server.env` `0600`;
- systemd com `ProtectSystem=strict`, `NoNewPrivileges`, capabilities vazias e
  `AF_NETLINK` somente para validação de interfaces/ICE;
- containers read-only, non-root e sem capabilities.

Gitleaks encontrou três falsos positivos documentais, todos placeholders
(`viewer-a:<password>` e uma senha de exemplo na API). Nenhum segredo real foi
encontrado e nenhum valor foi reproduzido no relatório.

## 13. Matriz de portas e firewall

| Porta | Serviço | Exposição |
|---:|---|---|
| 443/tcp | HTTPS do proxy reverso | LAN/VPN conforme política |
| 8080/tcp | CamDeck Server | loopback; proxy/túnel |
| 8554/tcp | RTSP do MediaMTX | LAN/VPN autorizada |
| 8888/tcp | HLS do MediaMTX | loopback; via Server |
| 8889/tcp | WHEP do MediaMTX | loopback; via Server |
| 8189/udp | ICE/WebRTC | LAN/VPN autorizada |
| 9997/tcp | Control API | loopback; Server |

Firewall, reverse proxy, DNS, VPN, network controller e virtualization host não foram alterados. A matriz é
documental; a restrição efetiva depende da política do host. RTSP continua sem
criptografia e não deve ser publicado na internet.

## 14. Documentação atualizada

- `AI-START.md`, `ROADMAP.md`, `CHANGELOG.md`, `README.md`, `README.pt-BR.md`,
  `SECURITY.md`;
- `docs/android/CURRENT-STATUS.md`, `docs/android/DEPENDENCIES.md` e novo
  `docs/android/ANDROID-IDENTITY-PLAN.md`;
- `docs/server/INSTALLATION.md`, `docs/server/ARCHITECTURE.md`,
  `docs/server/SECURITY.md`;
- `docs/web/SECURITY.md`, `docs/gateway/INSTALLATION.md`,
  `docs/audits/README.md`;
- novo `docs/audits/PHASE-07A-ALPHA-READINESS.md`;
- novo `docs/security/PHASE-07A-SECURITY-REVIEW.md`;
- `deploy/README.md` e `deploy/RELEASE-NOTES.md`.

## 15. Riscos residuais e bloqueadores

### Bloqueadores de distribuição pública

1. **Assinatura oficial ausente**: o APK usa a chave debug. A chave oficial, o
   keystore e o backup não foram gerados.
2. **Verificação de desenvolvedor Android**: identidade verificada, D-U-N-S (se
   organização) e registro do package name com a chave oficial são decisões do
   proprietário.
3. **Auditoria independente**: não realizada. A revisão da 07A é interna.
4. **Identidade definitiva**: applicationId/namespace ainda provisórios; a
   migração de dados e dispositivos não foi implementada.

### Bloqueadores ou pendências da Alpha interna

5. **Mute no tablet**: o APK foi instalado in-place e o app foi aberto, mas a
   fixture RTSP retornou `DESCRIBE 400`; a reprodução SUB, ativação MAIN, mute,
   retorno ao SUB e liberação MAIN não foram comprovados no dispositivo. As
   câmeras de teste foram removidas.
6. **Safari/HLS nativo, 12 streams e capacidade**: sem homologação nova.
7. **MediaMTX GO-2026-6278**: não alcançável na configuração suportada;
   permanece se uma origem `rtsp+ws`/`rtsps+ws` for adicionada manualmente.
8. **Revogação durante indisponibilidade do Control API**: retry rápido
   limitado a dois minutos e auditoria de sessões a cada 30 s depois da
   recuperação. Se o Control API nunca voltar, a sessão pode permanecer;
   reiniciar o MediaMTX ou bloquear a mídia na rede é a contenção de
   infraestrutura. O tempo residual após a recuperação é de até 30 s para
   RTSP, HLS e WebRTC.
9. **RTSP em texto claro**: LAN/VPN obrigatória.
10. **Docker Desktop**: não suportado; o perfil exige Linux.

## 16. Rollback

Git: o rollback deve incluir **todos** os commits da Fase 07A, não apenas o
último. Liste a faixa e reverta em uma única alteração:

```bash
git switch agents/phase-07a-alpha-readiness
git log --oneline f8cb362..HEAD
git revert --no-commit f8cb362..HEAD
git commit -m "revert: fase 07a"
```

O intervalo parte da base `f8cb362` e inclui os commits `35c6c3e`, `aaf0323`,
`8c98132` e `707d4a2`. O rollback deve reverter a faixa inteira, não apenas o
último commit. Não execute rollback sem aprovação.

Instalação nativa:

```bash
sudo ./native.sh rollback checkpoint.XXXXXXXX
```

O checkpoint inclui banco com WAL/SHM, chave-mestra, `server.env`,
configuração do MediaMTX e release anterior. Escritas posteriores ao checkpoint
não são mescladas; faça backup antes.

Docker Compose:

```bash
export CAMDECK_BUNDLE=0.1.0-alpha.2-07a.2
docker compose -f compose.yml up -d --no-build --wait
```

Preserve `CAMDECK_STATE`; o rollback de imagem reutiliza o estado. Faça backup do
diretório antes.

APK: o release-test foi instalado in-place no reference Android tablet nesta fase, com a mesma
assinatura debug e `firstInstallTime` preservado. O rollback é a reinstalação do
APK anterior com a mesma assinatura debug; os dados existentes são preservados.
As câmeras sintéticas de teste foram removidas. A chave oficial futura não
poderá atualizar a instalação debug.

## 17. Estado final

**FASE 07A — APROVADA COM RESSALVAS, AGUARDANDO MERGE EM DEVELOP.**

A Alpha interna está implantada no livedock-dev e o branch está pronto para
revisão e Pull Request. A distribuição pública continua condicionada a
assinatura oficial, verificação de desenvolvedor Android e auditoria
independente. A validação física da interação de mute no tablet permanece
pendente. Não houve merge, release ou publicação.

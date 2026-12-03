# LiveDock roadmap

LiveDock is an open source, self-hosted platform for live camera streaming. The
goal is a small, auditable control plane and a native Android client that work
on owner-controlled hardware without mandatory cloud services, advertising or
telemetry.

This roadmap describes the product, not a private home-lab task list. It does
not promise release dates. Items are implemented only after explicit
maintainer approval.

> **Português:** o roadmap público acima está em inglês; o histórico de fases
> abaixo preserva o português e serve apenas para rastreabilidade.

## Status legend

| Status | Meaning |
|---|---|
| Complete | Code and documentation exist and the relevant tests pass. |
| In development | Implementation or homologation is active. |
| Planned | Specified, not implemented. |
| Known limitation | Accepted constraint or missing evidence. |

A successful build is not functional homologation.

## Product status

### Complete

- Standalone Android mode with local camera registration, playback, watchdog
  and reconnection.
- Managed Android mode with device-scoped credentials, catalog sync, revocation
  and disconnect.
- LiveDock Server control plane: users, cameras, permissions, sessions,
  playback authorization, device API and MediaMTX integration.
- LiveDock Web: HLS/WebRTC playback, MAIN/SUB, audio, PiP, fallback, logout and
  basic Privacy Mode.
- MediaMTX `1.21.4` gateway integration with pinned official binary, systemd,
  loopback Control API and HLS/WHEP proxying.
- Native Linux AMD64/ARM64 bundle with systemd, backup, update, rollback and
  uninstall.
- Linux Docker Compose profile with host networking, read-only containers and
  documented limitations.
- Android identity `app.livedock.android`; Alpha artifacts preserved.
- Release manifest, native and Docker-inclusive profiles, Ed25519 Server
  authenticity, Android signing procedure and offline verification.
- Native Server + Android CI profile that does not require a Docker job.
- Public administrator recovery documentation for native and Compose
  installations.
- Bilingual commercial README and concise requirements and sizing guide.

### BETA.1 scope (frozen)

Alpha is closed. BETA.1 is version `0.1.0-beta.1` with Android VersionCode 4 and
the native distribution profile. The remaining sequence is fixed:

1. **41** — documentation integration and essential Web/Android validation.
2. **42** — BETA.1 release preparation and publication.
3. **43** — first production installation in the HomeLab.

No new feature, benchmark, optional homologation or intermediate phase is part
of BETA.1. Observations outside this scope go to the backlog and are not
release gates.

### BETA.2 (integration complete, publication pending)

- Configurable Web and Android playback capacity, automatic page rotation,
  installable Web monitor, and Android Wallmount with basic PIN protection.
- Direct position swaps for Web/PWA drag-and-drop, image-fit modes, clearer
  settings tabs, dedicated Help/About pages and device version presentation
  without VersionCode outside technical details.
- Device update presentation, revocation status and release workflow review.
- Candidate version `0.1.0-beta.2`, Android VersionCode 5. DEV, physical
  device and release qualification determine the supported matrix.
- Publication gates still open: standalone PWA installation, revocation of a
  disposable DEV device, and Kiosk PIN/recovery with the owner. Image-fit
  validation with 4:3, 16:9, 9:16 and 704x480 anamorphic sources is complete.
  Physical screenshots blocked by `FLAG_SECURE` require the maintainer.

### BETA.3 priorities

- Pre-connection and adaptive preloading of the next rotation page, decoder
  reuse, faster page transitions and evaluation of temporarily retained
  MediaMTX connections. BETA.2 does not preload cameras: player reuse,
  playback buffers and first-frame waiting are not preloading.
- Adaptive grid for partially filled pages. The BETA.2 layout engine remains
  unchanged.
- Advanced kiosk and dedicated device management (Device Owner, DPC or a
  dedicated launcher) remain out of BETA.2. Screen pinning is optional and uses
  only Android's native confirmation flow.

### Backlog BETA.3+

RTSPS, RTSP tunneling e TURN aguardam evidência de benefício em cenários não
cobertos por HLS/HTTPS, RTSP/TCP ou WebRTC direto.

Candidate work, not mandatory conditions for BETA.1 or BETA.2:

- extensive Server benchmarks by active path, bitrate, viewer count and
  protocol;
- physical ARM64 servers and Raspberry Pi 4/5;
- a dedicated Ubuntu 24.04 VM;
- Safari and Firefox;
- Android TV/Google TV, Fire TV, Vega OS, TV boxes and a dedicated launcher;
- Android 9–11, advanced managed kiosk/Device Owner, and a native iOS app;
- automatic APK import, push notifications and offline playback;
- NVR/recording, object detection/AI, transcoding, mosaics, external relay and M3U export;
- GHCR publication and independent external security audit;
- real H.265 cameras and Main 10;
- multi-hour and multi-day tests;
- commercial Android screenshots;
- optional UX improvements;
- automated recovery from a partially completed first installation;
- Release Manager automation;
- additional public CI.

### Known limitations

- The official Beta `0.1.0-beta.1` is published on GitHub. There is no stable
  release and no independent security audit.
- Alpha artifacts are preserved. BETA.1 is built from the independent
  distribution commit and only the maintainer signs it offline; unsigned build
  output is never distributed.
- BETA.1 limits playback to six active players. BETA.2 retains six as the
  default and adds explicit 9/12 profiles subject to device and codec capacity.
- The production installation, service health checks and physical Android
  acceptance are validated with the first installation, not before it. The
  homologation record lists them as caveats.
- The official Server Ed25519 key pair exists and the public key/pin are
  registered; the private key is offline and encrypted. The first official
  signed Server release is published.
- RTSP is cleartext and must run on a trusted LAN or VPN.
- The Docker image does not include `livedock-admin`; Compose recovery uses the
  static host binary against the bind-mounted database.
- Docker Desktop does not provide the Linux host-networking semantics required
  by the Compose profile.
- Android devices that enforce developer verification may require the advanced
  installation flow. LiveDock does not bypass device policy.
- GitHub Releases is active for the official Beta. GHCR publication remains
  disabled.

### Stability criteria

A release is considered stable only when:

- the Server, Web, Gateway and Android test suites pass on the release commit;
- the signed Android APK and the signed Server manifest verify against the
  published trust anchors;
- install, update, rollback and backup are executed on a clean supported host;
- the supported compatibility matrix has evidence for the claimed codecs,
  layouts and browsers;
- known limitations are documented and accepted;
- no unresolved critical or high security finding is open;
- the release manifest, SBOMs and checksums are complete.

### Distribution

- GitHub is the public source and release distribution point.
- Android is distributed as a signed APK. Google Play is not required.
- Server artifacts are distributed as signed native bundles and optional
  container images.
- Private homologation staging is allowed, but the public release must be
  reproducible from the public repository and published artifacts.
- No release date is promised.

### Security

- Private vulnerability reporting through GitHub Security Advisories.
- Offline Android and Server signing; no private keys in CI, containers or the
  Server.
- Pinned tool and action versions.
- No telemetry, advertising or mandatory cloud dependency.
- HTTPS at the Web/API edge; RTSP restricted to a trusted network.
- Independent audit before a public stable release.

### Compatibility

- Linux AMD64/ARM64 with systemd.
- Linux Docker host with Compose v2 and host networking.
- Android 12+ (API 31); exact device coverage is recorded in
  [DEVICES.md](docs/compatibility/DEVICES.md).
- Modern browsers with HLS and WebRTC support; Safari and H.265 WebRTC remain
  limited.
- Standard RTSP sources, including NVR/DVR channels and servers such as
  Frigate, go2rtc or another MediaMTX instance.

### Documentation

- English is the primary language for public technical documentation.
- Portuguese README, security, installation and administrator recovery
  documents are maintained alongside the English versions.
- Installation, recovery, security and limitations must be accessible without
  access to a private home lab.
- Historical phase records are preserved for traceability but are not
  installation requirements.

## Branches and environments

`develop` is the integration branch and the default while no stable release
exists. `main` and `beta` are created only when a stable or beta release is
approved. Do not create them in advance.

`livedock-dev` and `livedock` are documentation examples for development and
production environments; they are not mandatory installation names. The
software must run on independent infrastructure without Gitea, a specific
virtualization platform, a specific reverse proxy, Frigate, go2rtc or any other
home-lab service.

## Development history

The sections below are historical phase records preserved for traceability.
They are written in Portuguese, may mention the original private development
environment, and are **not** installation requirements or public commitments.
Private hostnames, addresses, paths and account data have been generalized or
removed. See [the publication privacy audit](docs/development/PUBLICATION-PRIVACY-AUDIT.md)
before reusing any historical value.

## Fase 00: Fundação e migração

Estado **aprovado tecnicamente nas fases 00, 00.1 e 00.2**.

Entregas:

- monorepo LiveDock criado no repositório oficial;
- aplicativo Android migrado para `android/` com build independente;
- identidade visível alterada para LiveDock APP;
- application ID, namespace, versão e assinatura preservados;
- documentação histórica e evidências sanitizadas incorporadas;
- AGENTS.md, AI-START.md e documento mestre criados;
- `.gitignore` revisado e inspeção de segredos executada;
- build debug e release-test validados localmente;
- centralização no serviço Git privado e estabelecimento de `develop` como base e
  branch padrão, a partir do commit único `2587b57514b880d2ec80365327b4ca8c3da202ef`;
- preservação local do histórico preparatório e ausência de publicação no GitHub.

Ressalvas:

- o projeto de origem não possuía histórico Git;
- a assinatura de release-test continua sendo a chave debug;
- a homologação funcional em dispositivo não foi repetida nesta fase;

Revisão 00.1:

- os commits existentes foram auditados quanto a segredos, dados pessoais e caminhos
  da máquina;
- o rollback foi corrigido e validado com Git bundle e clone independente;
- um problema de fim de linha em `gradlew.bat` foi corrigido para que clones
  novos permaneçam limpos;
- a documentação mestre recebeu os detalhes de instalação Docker e nativa,
  GHCR, GitHub Releases e a dívida de testes unitários da Fase 01;
- a revisão da identidade pública dos autores antecedeu a consolidação do
  commit único na Fase 00.2.

## Fase 01: Consolidação e homologação do LiveDock APP

### Fase 01A — Auditoria e consolidação técnica

Estado **aprovada tecnicamente com ressalvas e integrada em `develop`** pelo
merge commit `a7b345cf052b403f833d0044ffc0c628bf878d11` (PR #1). A atividade
adicionou testes JVM para URLs, backoff, limiares do watchdog e layouts e
registrou o build, o lint e os riscos remanescentes. Seguem pendentes o
isolamento de credenciais por origem e a investigação dos avisos em Gradle,
Kotlin Gradle Plugin e Guava. O encerramento não altera bibliotecas. Consultar
[o relatório da Fase 01A](docs/audits/PHASE-01A-ANDROID-AUDIT.md).

### Fase 01B — Watchdog e recuperação de conexão

Estado **aprovada com ressalvas e integrada em `develop`** pelo PR #2
(`b36c4b6`). A aprovação
cobre os commits `1b9bc25` (correção Android) e `f2b09e5` (documentação e
homologação), sobre a base `a7b345cf052b403f833d0044ffc0c628bf878d11`.

A fase homologou em hardware o watchdog, o backoff 2/4/8/16/30 s, a recuperação
após interrupção, a independência entre slots, cinco ciclos de
falha/recuperação, dez ciclos de maximização/restauração, o ciclo de vida básico
e um soak de 10 minutos com duas câmeras. Uma correção removeu
`FLAG_KEEP_SCREEN_ON` após parar a grade.

Resultados registrados:

- 11 testes funcionais aprovados (T01–T11), 1 parcial (T12) e 1 bloqueado (T13);
- 23 testes unitários aprovados, sem falhas ou ignorados;
- cinco ciclos de recuperação automática concluídos;
- dez ciclos de maximização/restauração concluídos;
- soak de 10 minutos sem interação, erros ou reconexões, com 0 frame descartado
  em C1 e 2 frames descartados em C2;
- APK final instalado com SHA-256
  `6a00f53a8d5bfd998bf6745a0efdece63026480882957c28d3470ff2b93cb47b`;
- nenhuma alteração de infraestrutura.

Ressalvas:

- a tela individual não foi exercitada com stream em dispositivo para preservar
  a URL/credenciais locais;
- a recriação por mudança de configuração não foi executada;
- a perda isolada de conectividade do cliente não teve método seguro;
- falhas permanentes continuam tentando no teto de 30 s;
- o soak de 30 minutos intocado e a homologação de 4/6 streams continuam
  pendentes.

Consultar [o relatório da Fase 01B](docs/audits/PHASE-01B-PLAYBACK-RECOVERY.md)
e [o documento de recuperação](docs/android/PLAYBACK-RECOVERY.md).

Objetivos originais:

- revisar a implementação herdada e os resultados da antiga Fase 03C;
- consolidar watchdog e reconexão sem reimplementar o que já funciona;
- validar estabilidade em soak de 30 minutos sem interação;
- avaliar desempenho térmico e consumo em execução prolongada;
- validar autenticação RTSP real e RTSPS;
- investigar H.265 com evidência suficiente;
- homologar múltiplos streams H.264;
- corrigir apenas regressões comprovadas.

Critérios de saída: relatório de homologação com dispositivo, build, cenários,
medições e ressalvas. Nenhuma funcionalidade nova entra nesta fase sem
autorização.

As etapas instrumentadas de ciclo de vida, grade e Keystore continuam
pendentes. Os cenários de capacidade e protocolo da Fase 01 dependem de
escopo e autorização específicos.

### Fase 01C — Isolamento de credenciais RTSP

Estado **aprovada com ressalvas e integrada em `develop` pelo PR #3
(`9f7fa6f`)**.

- Credenciais isoladas por endpoint completo na reprodução individual e na grade.
- Basic, Digest e reconexão autenticada homologados no reference Android tablet.
- 33 testes JVM e 17 cenários em dispositivo aprovados. Dois cenários TLS
  ficaram bloqueados pela stack atual.
- RTSPS rejeitado antes da conexão e sem downgrade. Media3 1.4.1 mantido
  naquela fase; a Fase 06A atualizou para 1.8.0 por suporte a H265 AP.
- TEE confirmado para a chave gerada pelo runner isolado. A chave do APK
  principal não teve seu nível medido.

Consultar [o relatório da Fase 01C](docs/security/PHASE-01C-RTSP-SECURITY.md)
para o SHA-256 do APK, os riscos de rollback e a revisão de dependências.

### Fase 01D — Desempenho, dimensionamento e compatibilidade

Estado **aprovada com ressalvas e integrada em `develop` pelo PR #4
(`a78e885`)**. Executada em 25/11/2026 na branch
`agents/phase-01d-performance`, sem alteração de código de produção,
dependências, identidade ou assinatura. Resultados em
[PERFORMANCE.md](docs/android/PERFORMANCE.md),
[DEVICES.md](docs/compatibility/DEVICES.md) e
[PHASE-01D-PERFORMANCE.md](docs/audits/PHASE-01D-PERFORMANCE.md).

Resumo: 33 testes JVM aprovados; lint com 0 erros e 74 avisos; 4 câmeras 720p6
validadas em teste curto e soak de 10 min; 6 câmeras 720p6 como máximo observado
e testado, FUNCTIONAL, não limite físico comprovado; 6 câmeras 360p6 são
candidatas a recomendação após soak de 30 min. 2 câmeras atenderam à meta
herdada de CPU e 3/4/6 ficaram acima dela. H.265 Main 8 bits funcionou nas
fixtures via RTSP, inclusive em grade mista; a câmera histórica não foi
revalidada. A restauração da grade foi medida e não alterada. Nenhuma alteração
funcional do aplicativo ou de infraestrutura; riscos residuais de dependências
preservados. Os soaks de 30 min foram executados na Fase 01E.

Objetivos técnicos:

- comparação controlada de desempenho apenas quando o método histórico for
  confirmável; caso contrário, referência separada;
- múltiplos streams H.264;
- investigação de H.265 com evidência suficiente;
- avaliação do escalonamento durante a restauração de grades;
- revisão da capacidade de decodificação por dispositivo.

Documentação oficial obrigatória, a ser criada nesta fase e não antes:

- `docs/android/PERFORMANCE.md`;
- `docs/compatibility/DEVICES.md`.

`PERFORMANCE.md` deve:

- consolidar benchmarks históricos e atuais;
- identificar hardware, SoC, GPU, RAM, versão do Android e decoder utilizado;
- registrar resolução, codec, FPS e bitrate das origens;
- registrar a quantidade de câmeras cadastradas e a quantidade reproduzida
  simultaneamente;
- medir CPU média, CPU de pico, PSS, temperatura, frames descartados,
  reconexões e tempo até o primeiro frame;
- diferenciar decodificação por hardware e por software;
- avaliar limites de decoders simultâneos;
- comparar apenas cenários equivalentes;
- documentar o consumo estimado de largura de banda;
- estabelecer uma metodologia reproduzível de benchmark, incluindo condições
  do dispositivo, build, origem, duração e amostragem;
- distinguir claramente resultados medidos, estimativas, metas e cenários não
  homologados.

`DEVICES.md` deve:

- preparar uma matriz de compatibilidade extensível pela comunidade;
- registrar, por dispositivo e combinação de cenário, os campos medidos e as
  limitações conhecidas;
- usar apenas dados sanitizados, sem informações particulares do development environment.

Restrições de conclusão:

- não extrapolar os resultados do reference Android tablet como requisitos universais do
  LiveDock APP;
- não declarar capacidade para quatro, seis, nove ou doze streams sem
  evidência;
- não estabelecer requisitos mínimos universais de CPU ou RAM com base em um
  único dispositivo;
- não declarar regressão de desempenho sem testes equivalentes.

**Decisão de arquitetura da 01D:** o LiveDock Server não implementará composição
de mosaicos, transcodificação ou geração de Birdseye no MVP. O usuário poderá
cadastrar uma origem de vídeo externa que já contenha um mosaico, quando
compatível. Frigate Birdseye poderá ser uma origem externa opcional, não uma
dependência obrigatória. Nove e doze câmeras locais permanecem sem evidência.

**Requisito da Fase 02:** avaliar seleção configurável de stream por contexto
de visualização. Mainstream é preferencial em tela cheia; substream é
preferencial em grades com múltiplas câmeras. A seleção deve manter associação
independente de credenciais por origem, permitir escolha manual, não usar
transcodificação interna, não manter conexão ativa desnecessária para câmeras
não exibidas e respeitar os limites de decoders e recursos. O recurso não foi
implementado na 01D.

### Fase 01E — Homologação final e estabilidade prolongada

Estado **aprovada com ressalvas em 25/11/2026 e integrada em `develop`**
pelo PR #5 (`60c1f4b`). A integração encerrou a Fase 01.

Resultados:

- E01 2x720p6, 30 min: VALIDATED; 32,42% CPU, 4 drops/22.265, 0 erros/reconexões,
  53,8 °C.
- E02 4x720p6, 30 min: VALIDATED com ressalva de memória; 51,84% CPU, 5
  drops/44.600, 0 erros/reconexões, 66,1 °C, PSS pico 43,3 MiB.
- E03 6x360p6, 30 min: FUNCTIONAL; 60,31% CPU, 16 drops/66.861, 0
  erros/reconexões, 67,3 °C, PSS até 51,7 MiB; não recomendado contínuo.
- E04/E05: reprodução individual e recriação de Activity passaram em pacote
  isolado; sem retomada automática.
- E06 BLOCKED (sem caminho Wi-Fi bidirecional isolado); E07 NOT TESTED (sem
  origem H.265 real autorizada).
- E09 liberação de recursos passou; E10 2x/4x passou, 6x não executado.
- 33 testes JVM; 0 erros e 74 avisos de lint; build final `b1a790ec...`.

Escopo mínimo original:

- soak de pelo menos 30 minutos com 2x 720p6;
- soak de pelo menos 30 minutos com 4x 720p6;
- soak de pelo menos 30 minutos com 6x 360p6, se houver condições seguras;
- avaliação da tendência de PSS em operação prolongada;
- monitoramento térmico durante os soaks;
- reprodução individual na tela única;
- recriação de Activity por mudança de configuração;
- queda isolada da conectividade do cliente;
- H.265 com câmera real autorizada, se disponível;
- preservação dos controles de segurança da Fase 01C.

Não realizar soak de 6x 720p6 apenas para comprovar capacidade máxima.
Priorizar configurações candidatas a operação contínua.

## Fase 02: LiveDock APP Standalone

A Fase 02A foi aprovada com ressalvas e integrada em `develop` pelo PR #6
(`0ba83af`). A Fase 02B foi aprovada e integrada em `develop` pelo PR #7
(`d05bd05`). O motor de reprodução está homologado com ressalvas.

| Subfase | Escopo | Estado |
|---|---|---|
| 02A | Arquitetura e persistência | Aprovada com ressalvas; integrada em `develop` pelo PR #6 |
| 02B | Cadastro básico persistente e integração com o player | Aprovada e integrada em `develop` pelo PR #7 (`d05bd05`) |
| 02C | Mainstream, substream e seleção de qualidade | Backlog incremental |
| 02D | Painéis, layouts e rotação | Backlog incremental |
| 02E | Retomada automática e políticas de recuperação | Backlog incremental |
| 02F | Interface, experiência de uso, logo e identidade visual | Backlog incremental, com logo elegível antes da Alpha |
| 02G | Homologação integrada do Standalone | Backlog incremental |

A 02A entrega esquema SQLite v1, UUIDs estáveis, CRUD local, painéis
ordenados e proteção de endpoints e credenciais com Android Keystore.
A 02B adiciona a lista de câmeras, cadastro, edição e exclusão, seleção
persistente da grade e abertura individual ou em grade no player existente.
[Arquitetura Standalone](docs/architecture/STANDALONE-ARCHITECTURE.md) ·
[Relatório 02A](docs/audits/PHASE-02A-DATA-ARCHITECTURE.md) ·
[Relatório 02B](docs/audits/PHASE-02B-STANDALONE-CORE.md) ·
[Guia de uso](docs/android/USAGE.md).

### Escopo da Fase 02B

- Listar, cadastrar, editar e excluir câmeras RTSP com nome, endpoint e
  credenciais opcionais isoladas por origem.
- Persistir o cadastro usando o esquema e o repositório SQLite da 02A.
- Selecionar câmeras cadastradas para a reprodução individual ou a grade
  existente e reutilizar a maximização já disponível.

O escopo usa o motor de reprodução homologado. Administração avançada,
cadastro avançado de painéis, rotação, grupos e seleção automática de
qualidade ficam nas entregas incrementais.

Decisões registradas para a fase:

- retomada automática de reprodução em primeiro plano;
- política de reconexão prolongada;
- avaliação de jitter;
- diferenciação entre falhas transitórias e erros permanentes;
- seleção configurável de mainstream/substream por contexto, com escolha
  manual, credenciais independentes por origem, sem transcodificação interna,
  sem conexão ativa desnecessária e dentro dos limites de decoders.

A recuperação automática indefinida para indisponibilidades transitórias é
princípio de produto e deve ser preservada. Nenhuma alteração dessa política foi
implementada nesta execução. Os avisos de segurança de Gradle, Kotlin Gradle
Plugin e Guava permanecem pendentes de tratamento.

Já existe no protótipo:

- cadastro manual de URLs RTSP;
- conexão individual e grade de 1/2/3/4/6 slots;
- maximização e restauração por toque;
- credenciais cifradas com AES-GCM e Android Keystore;
- watchdog e reconexão por slot;
- preferências locais.

Requisitos preservados para a Fase 02:

- cadastro individual de câmeras e origens independentes;
- credenciais isoladas por endpoint completo;
- mainstream/substream configurável, com escolha manual;
- layouts, rotação de câmeras e maximização;
- layouts planejados, inclusive 9 e 12 câmeras quando suportados pelo cliente;
  suportar o layout não significa homologar a reprodução simultânea local;
- retomada automática configurável em primeiro plano;
- reconexão indefinida para falhas transitórias e tratamento diferenciado de
  erros permanentes;
- avaliação de jitter;
- operação independente do LiveDock Server;
- nenhuma transcodificação ou composição de mosaicos no servidor.

Requisitos oficiais do MVP preservados fora da Fase 02, nas fases já previstas:
Privacy Mode habilitado por padrão e exportação M3U recebem especificação
funcional nas fases correspondentes; Android TV, Launcher e Kiosk pertencem à
Fase 07. A conclusão da Fase 01 não remove nem antecipa esses requisitos.

Pendente:

- auditoria funcional completa;
- revalidar 3, 4 e 6 câmeras com origens reais em atividade própria;
- grids personalizados;
- rotação automática;
- tela cheia e maximização consolidadas;
- launcher opcional;
- investigação da memória de 6x360p6 antes de recomendação contínua;
- layouts de 9 e 12 câmeras planejados, condicionados ao suporte do cliente.

## Fase 03: MediaMTX Gateway

Estado: **aprovada com ressalvas, integrada em `develop` pelo PR #8
(`d4ef83c`) e implantada na container de desenvolvimento; origens reais pendentes**.

A entrega operacional da Alpha usa MediaMTX com RTSP para o APP e HLS e/ou
WebRTC para o navegador. A homologação do Gateway antecede a integração
ponta a ponta da autenticação e da autorização nas Fases 04–06.

Entregue na Fase 03:

- MediaMTX **1.21.4** oficial e fixo, licença MIT, checksums Linux AMD64/ARM64
  verificados e advisories revisados;
- configuração segura de referência, perfil de teste loopback, unidade systemd,
  scripts de instalação/remoção e Compose opcional com imagem oficial;
- RTSP/TCP com Basic, HLS e WebRTC, permissões somente de leitura por caminho,
  sem usuário anônimo e sem publicação por clientes;
- origens autenticadas com `sourceOnDemand`, compartilhamento upstream entre
  leitores do mesmo caminho e liberação após o timeout;
- matriz G01–G16 executada com origens sintéticas, incluindo APP instalado,
  grade de duas câmeras, HLS e WebRTC em Chromium;
- credenciais upstream ausentes dos logs e dos clientes.

Implantação Linux validada em 25/11/2026 na container de desenvolvimento:

- instalador oficial e MediaMTX **1.21.4** em Ubuntu 26.10, container, systemd 261 e
  AMD64; SHA-256 do arquivo oficial conferido e binário
  `e64868f1...` identificado como `v1.21.4`;
- serviço habilitado e ativo, usuário dedicado `mediamtx`, configuração
  `root:mediamtx 0640`, ambiente `0600`, estado e runtime `0700`;
- RTSP/TCP `8554` acessível na LAN/VPN; HLS, WebRTC e ICE no loopback; RTMP,
  SRT, MoQ, Control API, métricas, pprof, gravação e hooks desabilitados;
- Argon2id com `m=19456,t=2,p=1`; acesso anônimo, senha errada e publicação
  com usuário de leitura retornaram `401`; credencial válida retornou `200`;
- origem sintética H.264 1280x720 a 6 fps reproduzida por leitor RTSP e pelo
  LiveDock APP com decoder de hardware; primeiro frame em 1,691 s, 6 fps e zero
  drops;
- unidade corrigida com `StateDirectoryMode=0700` e
  `RuntimeDirectoryMode=0700`; o instalador foi repetido preservando a
  configuração;
- nenhuma câmera real, firewall, network segment, DNS, VPN, virtualization host, Frigate, go2rtc ou
  serviço de produção foi alterado.

Ressalvas: Debian 13 não foi executado; a container de 1 vCPU/512 MiB está abaixo da
recomendação e não representa dimensionamento de produção; o Compose foi apenas
validado sintaticamente; a sessão RTSP existente não retoma transparentemente
após queda da origem; TLS, NAT/VPN, firewall e câmeras reais ainda não foram
homologados. Ver o [relatório 03](docs/audits/PHASE-03-MEDIAMTX-GATEWAY.md) e a
[documentação do Gateway](docs/gateway/INSTALLATION.md).

Pendências da implantação com origens reais:

- cadastrar a primeira câmera real com credenciais próprias fornecidas pelo
  proprietário;
- aprovar e aplicar as regras de firewall/VPN para RTSP e, quando homologado,
  ICE;
- publicar HLS e sinalização WebRTC por HTTPS;
- validar a recuperação do APP após interrupção upstream com câmera real;
- validar segmentos HLS e sinalização WebRTC através do proxy reverso;
- manter Control API desabilitado ou restrito ao loopback;
- verificar revogação de sessões na futura integração com o Server.

O MediaMTX não será bifurcado. Conversão de protocolo não é transcodificação.

## Fase 04: LiveDock Server

Estado: **aprovada com ressalvas e integrada pelo PR #10 (`156eee9`)**. O Server
está implementado e instalado na container de desenvolvimento. A Fase 06A validou o
Server com câmeras reais e corrigiu o WHEP atrás de proxy.

Entregue:

- Go, SQLite puro Go, migrações versionadas, FKs e transações;
- API REST `/api/v1` e interface administrativa HTML/HTMX incorporada;
- bootstrap de administrador com token de uso único;
- login/logout, Argon2id, sessões, CSRF, rate limiting e autorização;
- usuários administradores e visualizadores, com permissões por câmera;
- cadastro, edição, ativação/desativação e exclusão de câmeras e origens RTSP;
- cifragem AES-256-GCM das origens com chave-mestra fora do banco;
- integração com MediaMTX por autenticação HTTP externa e Control API em
  loopback;
- reconciliação de caminhos `camdeck-*`, incluindo recuperação após reinício
  do MediaMTX e falha parcial;
- revogação de sessões existentes por `kick` quando permissões mudam;
- validação de SSRF para origens, sem bloquear redes privadas de câmeras;
- logs sanitizados e testes Go/race.

Adiado para fases seguintes: gerenciamento de dispositivos, perfis, painéis,
grades, rotação, configuração remota do APP, exportação M3U e Privacy Mode
completo. O servidor não implementa motor de vídeo.

Ressalvas: câmeras reais, HTTPS/proxy, firewall/VPN, H.265, NAT/ICE e
homologação de dimensionamento permanecem pendentes. O hostname da container diverge
do pretendido e não foi alterado.

Pendências obrigatórias preservadas após o merge:

- HTTPS e reverse proxy;
- refinamento do firewall;
- homologação com câmeras reais;
- validação do APP com autenticação do Server;
- revogação de acessos HLS e sessões WebRTC;
- proteção adicional contra SSRF e DNS rebinding;
- verificação da divergência de hostname;
- instalação Docker e homologação ARM64;
- auditoria de segurança antes da distribuição pública.

A revogação RTSP existente foi validada; não há evidência para declarar
revogação integral de HLS e WebRTC.

Ver [relatório 04](docs/audits/PHASE-04-SERVER-CORE.md) e
[documentação do Server](docs/server/INSTALLATION.md).

## Fase 05: LiveDock Web

Estado: **aprovada com ressalvas e integrada pelo PR #11 (`7f7cf00`)**.
Versão do Server `0.1.0-alpha.2`.

Entrega essencial da Alpha: acesso autenticado às origens autorizadas em
navegador e reprodução por HLS e/ou WebRTC, com assets locais.

Entregue:

- área `/monitor` separada da administração;
- listagem e seleção de câmeras autorizadas;
- layouts 1, 2, 4, 6, 9 e 12;
- maximização individual, restauração da grade, tela cheia e modo imersivo;
- WebRTC por WHEP e HLS por HLS.js 1.7.4 local, com fallback controlado;
- reconexão automática e indicadores de carregamento/indisponibilidade;
- credenciais efêmeras de reprodução e proxy na mesma origem;
- revogação por permissão, logout, expiração, usuário e câmera;
- Privacy Mode básico sem gravação, miniaturas ou persistência de imagens;
- persistência local de seleção, layout, protocolo e estatísticas por usuário;
- estatísticas de resolução, FPS, taxa, perdas/descartes e RTT;
- identidade visual LiveDock no Web e no APP;
- documentação de uso, segurança e proxy reverso.

Pendências e decisões:

- homologar com câmeras reais, Safari e H.265 real;
- validar 12 streams simultâneos, NAT/VPN e muitos espectadores;
- decidir a navegação para mais de 12 câmeras. A avaliação recomendada é
  paginação por grupos de 12, iniciando somente as câmeras visíveis, em vez de
  layouts maiores sem evidência de desempenho;
- configurar reverse proxy, firewall e ICE/UDP conforme
  [docs/web/REVERSE-PROXY.md](docs/web/REVERSE-PROXY.md);
- rotação automática, painéis avançados e Android TV permanecem fora desta
  fase;
- assets locais, sem CDN externa.

### Backlog registrado após a Fase 05

Não implementar sem nova autorização:

- paginação de câmeras conforme a capacidade do layout;
- navegação manual entre páginas;
- rotação opcional de páginas;
- reprodução exclusiva da página visível;
- painéis personalizados;
- Android TV.

## Fase 06: LiveDock APP Gerenciado

Estado: **aprovada com ressalvas e integrada pelo PR #12 (`5ebde47`)**.
A homologação do APK release pela rede real continua na Fase 06A.

Entrega essencial da Alpha: acesso autenticado ao ambiente gerenciado,
seleção das origens autorizadas e reprodução RTSP pelo Gateway, com
credenciais de acesso próprias e sem acesso às credenciais originais.

Entregue:

- registro de dispositivos com identificador próprio e tokens revogáveis;
- credencial RTSP individual separada da API;
- API `/api/v1/devices/*` versionada;
- recebimento do catálogo autorizado, sem credenciais upstream;
- sincronização imediata, ao abrir/retornar, manual e periódica de 60 s;
- revogação isolada, cascata por usuário e encerramento por caminho;
- tela administrativa `/devices`;
- modo Standalone preservado e isolado;
- `FLAG_SECURE` nas telas de conexão e monitoramento;
- novo símbolo de quatro blocos aplicado ao Web, APP, favicons, launcher e
  splash, com wordmark preservado e ícone separado do texto onde necessário;
- layout de conexão com logo horizontal compacto;
- suporte a retrato e paisagem em todas as telas.

Ressalvas e pendências:

- na entrega original, reverse proxy/DNS/firewall/VPN não foram alterados e o APK
  release ainda não havia conectado por HTTPS válido; a Fase 06A validou esse
  caminho;
- o callback RTSP do dispositivo foi validado em testes Go na entrega; a Fase
  06A confirmou o fluxo com MediaMTX real e câmeras reais;
- a revogação de sessão em andamento depende do `kick` do MediaMTX;
- RTSP continua em texto claro;
- um servidor gerenciado por vez;
- sem MFA, multi-tenancy, M3U, Android TV ou telemetria.

Relatório: [PHASE-06-MANAGED-APP.md](docs/audits/PHASE-06-MANAGED-APP.md).

## Fase 06A: Homologação HTTPS e câmeras reais

Estado: **em homologação** na branch `agents/phase-06a-https-validation`, a
partir do `develop` pós-PR #12. reverse proxy, firewall, DNS, VPN, Frigate, go2rtc e
câmeras não foram modificados.

Entregue:

- correção da validação de `Origin`/esquema do WHEP: TLS direto ou
  `X-Forwarded-Proto`/`X-Forwarded-Scheme` de proxy confiável, com túnel
  loopback em HTTP e normalização de `:443`/`:80`;
- HLS com `hlsVariant: fmp4`, cobrindo H264 e H265 sem transcodificação;
- Media3 1.8.0 e `compileSdk` 35 para suportar Aggregation Packet de H265 no
  RTSP, preservando `targetSdk` 34, versão e assinatura;
- validação Web por HTTPS/reverse proxy com H264 WebRTC e H264/H265 HLS;
- validação do APK release com H264 e H265 individuais e em grade, incluindo
  sincronização após reinício do Server e revogação real de dispositivo.

Limitações:

- H265 WebRTC não é suportado pelo Chromium; HLS é o caminho compatível. A
  alternância automática H265 de WebRTC para HLS não foi homologada;
- Safari/HLS nativo, soak longo e 12 streams simultâneos não foram testados
  nesta fase;
- RTSP continua em texto claro;
- a revogação de sessão em andamento depende do `kick` do MediaMTX.

Relatório:
[PHASE-06A-HTTPS-VALIDATION.md](docs/audits/PHASE-06A-HTTPS-VALIDATION.md).

### Fase 06B: MAIN/SUB, áudio, PiP Web e melhorias administrativas

Estado: **integrada em `develop` pelo PR #14 (`f8cb362`)** a partir do
`develop` pós-PR #13. reverse proxy, DNS, firewall, VPN, virtualization host, network controller, Frigate, go2rtc
e câmeras físicas não foram modificados.

Entregue:

- cadastro de MAIN e SUB por câmera, com URLs e credenciais independentes,
  migração aditiva e preservação do caminho `camdeck-<id>`;
- caminhos `camdeck-<id>` e `camdeck-<id>-sub` no MediaMTX com
  `sourceOnDemand` e as mesmas permissões da câmera;
- grade no SUB, reprodução individual no MAIN, maximização para MAIN e retorno
  ao SUB no Web e no APP, com fallback para o stream disponível;
- catálogo gerenciado com `main` e `sub`, mantendo `path`/`endpoint` legados;
- áudio desativado por padrão, ativação individual, somente uma câmera ativa,
  volume persistido e indicação de stream sem áudio no Web e no APP; fallback
  Web para HLS quando o WebRTC não transporta AAC e troca para MAIN no APP
  quando o SUB não tem áudio;
- Picture-in-Picture Web com aba oculta, encerramento ao fechar o PiP, retorno
  à grade, logout/expiração e preferência por SUB;
- fallback automático WebRTC→HLS sem fallback em erros de autorização;
- menu administrativo `/logs` restrito a administradores, com filtros,
  sanitização e arquivos dedicados do Server e do MediaMTX;
- correção do logout Web para invalidar a sessão, revogar mídia, limpar cookies
  e redirecionar em um único clique;
- ícone do APP com o símbolo reduzido para a zona segura do ícone adaptativo;
- listagem `/cameras` com visões Lista e Grade e cartões compactos, sem imagens
  ou miniaturas.

Limitações:

- não havia stream real com áudio disponível; o estado “sem áudio” foi
  validado, mas a reprodução audível depende de codec/fonte compatível;
- Safari/HLS nativo, soak longo e 12 streams simultâneos continuam pendentes;
- RTSP permanece em texto claro;
- a revogação de sessão em andamento depende do `kick` do MediaMTX.

Relatório:
[PHASE-06B-STREAM-PROFILES.md](docs/audits/PHASE-06B-STREAM-PROFILES.md).

## Fase 07A: preparação da Alpha interna

Estado: **aprovada com ressalvas e integrada em `develop` pelo PR #15**
(merge `88e6cd0`, a partir de `origin/develop` e do PR #14). Não houve
publicação, criação de `main`/`beta`, nova container de produção ou início da Fase
07B durante a 07A.

Entregue:

- correção da revogação MAIN/SUB, retry limitado do Control API por dois
  minutos sem encerrar sessões criadas depois do pedido e auditoria periódica
  de sessões RTSP/HLS/WebRTC sem autorização atual;
- vínculo da sessão WHEP ao hash da sessão web e revogação Web pelo mesmo
  caminho do Server;
- validação de origem com resolução DNS única, pinagem numérica, rejeição de
  respostas mistas, bloqueio de endereços locais e CIDRs de negação explícita;
- rejeição de `rtsp+ws`, `rtsps`, userinfo e esquemas não RTSP;
- correção da autorização do caminho `-sub`, sanitização de userinfo/query em
  logs e log por padrão de rota;
- retorno ao SUB e liberação do MAIN temporário ao silenciar áudio no Web e no
  APP;
- instalador nativo com instalação limpa, upgrade com checkpoint, rollback e
  desinstalação sem apagar dados;
- perfil Docker Compose Linux com host networking, containers read-only,
  capabilities removidas, healthchecks, estado persistente e rotação de logs;
- bundles offline AMD64/ARM64, APK release-test, SHA-256, SBOM CycloneDX,
  licenças e release notes;
- relatório de segurança com achados por severidade, análise do aviso
  GO-2026-6278 do MediaMTX e riscos residuais;
- plano documental de identidade Android, sem gerar chave ou alterar
  applicationId/namespace/assinatura.

Limitações e bloqueadores:

- o APK release-test usa a chave debug; a identidade e a chave oficiais não
  foram geradas;
- a verificação de desenvolvedor Android e o registro de package name são
  decisões do proprietário;
- a interação de mute/retorno ao SUB não foi revalidada no tablet físico nesta
  fase; a homologação sonora anterior é da 06B;
- Safari/HLS nativo, 12 streams e capacidade de produção não foram
  homologados;
- RTSP permanece em texto claro;
- o MediaMTX 1.21.4 contém GO-2026-6278 em `gorilla/websocket`; o caminho
  vulnerável exige origem `rtsp+ws`/`rtsps+ws`, rejeitada pelo LiveDock;
- após dois minutos de falha do Control API, a auditoria de sessões a cada 30 s
  encerra sessões não autorizadas quando a API volta; se ela nunca voltar, a
  sessão pode persistir e exige contenção de infraestrutura;
- auditoria independente e homologação de produção continuam pendentes.

Relatórios:
[PHASE-07A-ALPHA-READINESS.md](docs/audits/PHASE-07A-ALPHA-READINESS.md) ·
[PHASE-07A-SECURITY-REVIEW.md](docs/security/PHASE-07A-SECURITY-REVIEW.md) ·
[plano de identidade Android](docs/android/ANDROID-IDENTITY-PLAN.md).

## Fase 07B: rebranding LiveDock

Estado: **homologada com ressalvas na branch
`agents/phase-07b-livedock-rebrand`**, criada a partir de `origin/develop`
(`88e6cd0`). A branch foi publicada e o Pull Request está aberto para `develop`.
Não há merge.

Entregue:

- nome exibido LiveDock no APP, Web, documentação e assets;
- novo símbolo de dock com bloco de reprodução, wordmark, lockup, favicons,
  ícone adaptativo, launcher e splash;
- paleta dark de grafite neutro com verde reservado para acento;
- tokens centralizados em `assets/branding/color-tokens.json`, sincronizados
  entre Web e Android e validados por contraste WCAG AA;
- login, cabeçalho, monitoramento, câmeras, logs, dispositivos, configuração
  inicial e rodapé Web atualizados;
- documentação de marca, tokens, README e plano de migração do repositório;
- remoção das orientações de túnel SSH da interface de login, preservadas na
  documentação operacional;
- preservação de applicationId, namespace, assinatura, banco, cookies, aliases
  do Keystore e caminhos `camdeck-*`.

Homologação:

- Server `0.1.0-alpha.2-07b.1` implantado no ambiente de desenvolvimento com
  backup do binário e checkpoint do banco;
- HTTPS validado com login, health e assets em `200`, redirecionamento HTTP
  `301` e certificado válido;
- login, cabeçalho, monitoramento, câmeras, logs e dispositivos verificados com
  conta temporária, removida ao final;
- APK release instalado in-place no reference Android tablet, com package, versão, assinatura e
  `firstInstallTime` preservados; modo Standalone e login/catálogo gerenciado
  validados;
- 57 testes JVM, lint com 0 erros e 109 avisos, release APK de 1.822.583 bytes
  (`ae0ac64b...`), 18 tokens sincronizados e 20 pares de contraste WCAG AA;
- ícone do launcher verificado no tablet. A janela de splash é criada, mas o
  ícone não foi confirmado por captura no reference Android tablet; a pendência está registrada
  no relatório.

O plano de migração estabelece que a identidade técnica definitiva LiveDock deve
ser concluída antes da Alpha oficial.

Fora de escopo nesta fase:

- renomear o repositório Git ou o remote;
- alterar o módulo Go, o pacote Android ou a identidade de assinatura;
- migrar banco, cookies, caminhos do MediaMTX ou variáveis de ambiente;
- alterar reverse proxy, DNS, firewall, VPN, virtualization host ou câmeras;
- criar `main`/`beta`, publicar release ou fazer merge.

Plano:
[LIVEDOCK-MIGRATION.md](docs/development/LIVEDOCK-MIGRATION.md).

## Fase 07C: identidade técnica LiveDock

Estado: **homologada e integrada em `develop` pelo PR #17** (merge `4b7159c`,
commit de homologação `ea7da2c`). O relatório está em
[PHASE-07C-TECHNICAL-IDENTITY.md](docs/audits/PHASE-07C-TECHNICAL-IDENTITY.md).
O repositório oficial passou a ser `your-org/livedock` na Fase 07D.

Entregue:

- módulo Go `github.com/livedock/livedock/server` (titular GitHub provisório);
- binário `livedock-server`, unidade `livedock-server.service`, conta e grupo
  `livedock`, diretórios `/opt/livedock`, `/etc/livedock`,
  `/var/lib/livedock`, `/var/log/livedock` e `/var/backups/livedock`;
- variáveis `LIVEDOCK_*`, cookies `livedock_session`/`livedock_csrf`, cabeçalho
  `X-LiveDock-API-Version` e caminhos `livedock-<id>`/`livedock-<id>-sub`;
- AAD de origem `livedock:v1:source:` para novas gravações, com leitura do AAD
  legado para o ciphertext migrado;
- chaves locais Web `livedock.monitor.*` e `livedock.cameras.*`, evento
  `livedock:view-change` e global `window.__livedock`;
- bundles, instalador nativo, uninstall, upgrade, rollback, logrotate,
  healthchecks, Dockerfile, Compose, imagens, containers, volumes, SBOM e
  release notes LiveDock;
- migração controlada de instalação anterior com checkpoint, reescrita do banco,
  verificação de integridade e descriptografia de credenciais;
- documentação ativa e inventário de referências legadas.

Preservado na época para a Fase 07E (histórico):

- applicationId e namespace `net.homepanellite.app`;
- assinatura debug e certificado `88fe1128...`;
- banco `camdeck_standalone.db`, preferências `camdeck_managed_v1` e
  `camdeck_managed_selection_v1`;
- aliases do Keystore e AAD Android `camdeck:*`;
- limpeza de snapshots antigos e sanitização de cookies legados em logs.

A Fase 07E substituiu os valores Android ativos no novo pacote
`app.livedock.android`; o pacote antigo e a evidência histórica permanecem
intactos. A limpeza de snapshots e a sanitização de cookies continuam como
limites legados do Web e dos logs.

Validação:

- `go test ./...`, `go test -race ./...`, `go vet ./...` e `gofmt -l .` passaram;
- 57 testes JVM, 0 falhas/erros; lint Android com 0 erros e 109 avisos; release
  APK `af1beef5...` com 1.822.583 bytes, pacote, versão e assinatura preservados;
- instalação nativa limpa em Debian 13 AMD64 e ARM64; upgrade, rollback e
  uninstall com checkpoints;
- migração real do `livedock-dev`: 1 usuário, 2 câmeras, 4 streams, 1
  dispositivo e 1 sessão preservados; SQLite `ok`, 4 streams descriptografados,
  4 caminhos `livedock-*` e 0 `camdeck-*`; checkpoint e backup anterior
  verificados;
- reprodução real no reference Android tablet: MAIN individual, grade SUB, áudio AAC em MAIN,
  mute com retorno ao SUB e liberação da conexão MAIN; APK in-place com
  `firstInstallTime`, package, versão e assinatura debug preservados;
- HTTPS/login/monitor/API, HLS MAIN/SUB, WebRTC/WHEP, revogação de sessão e
  dispositivo, logs e rotação validados;
- smoke Docker Compose em host Linux: containers saudáveis, health `200`,
  nomenclatura LiveDock e nenhuma publicação no GHCR;
- JavaScript, 18 tokens de cor, 20 pares WCAG AA e Gitleaks sem achados.

Ressalvas:

- o tablet estava sem rede Wi-Fi ativa; a validação do APP usou um harness
  reversível de `adb reverse` e proxy local, removido ao final;
- a sessão gerenciada temporária do APP foi removida no disconnect; o catálogo
  Standalone e as preferências gerais foram preservados;
- a sessão Web antiga é invalidada pela troca de cookie;
- o caminho do módulo Go é provisório até a decisão do titular GitHub;
- a Fase 07E sucedeu esta fase e adotou package, armazenamento e pipeline de
  assinatura Android; na época, a chave oficial ficou pendente.

Fora de escopo nesta fase:

- renomear o repositório Git ou o remote;
- fazer merge ou criar `main`/`beta`;
- gerar Keystore oficial ou alterar applicationId/namespace;
- alterar reverse proxy, DNS, firewall, VPN, virtualization host, Frigate, go2rtc ou câmeras;
- publicar imagens no GHCR ou releases no GitHub.

## Fase 07D: migração do repositório LiveDock

Estado: **migração validada e integrada em `develop` pelo PR #1 (`f4ab95e`)**.
O repositório oficial passou a ser o projeto privado `your-org/livedock`.

Entregue:

- transferência exclusiva da `develop` consolidada, com 85 commits e tree
  `bf354631...`, sem `main`, `beta`, branches `agents/*` antigas, tags ou
  `archive/phase-00-original-history`;
- SHA de origem e destino `4b7159cda24de801ff07a471eb7395344c950a82`, com tree
  idêntica;
- backups Git Bundle fora dos repositórios, com SHA-256 e recuperação testada;
- auditoria Gitleaks do histórico completo: 3 falsos positivos documentais,
  nenhuma credencial real, chave privada, IP privado, SSID, MAC, artefato de
  build ou arquivo de assinatura;
- proteções de branch equivalentes ao CamDeck, incluindo `main`, `beta`,
  `develop`, `agents/**`, `feature/**` e `fix/**`, force push desabilitado,
  arquivos de workflow protegidos e whitelists de aprovação/merge;
- `develop` como branch padrão e `origin/HEAD`;
- checkout definitivo com `origin` exclusivo do LiveDock, `develop` rastreando
  `origin/develop`, sem `main` local e sem refs de archive;
- documentação ativa atualizada; a identidade Android antes prevista para 07D
  foi renumerada para a Fase 07E.

Validação no novo checkout:

- `git fsck --full --no-dangling` e `git diff --check` passaram;
- `go test ./...`, `go test -race ./...`, `go vet ./...` e `go build ./...`
  passaram;
- 57 testes JVM, 0 falhas/erros; build debug Android aprovado;
- 18 tokens de cor e 20 pares WCAG AA; Gitleaks sem achados na árvore nova.

Ressalvas:

- a proteção de `develop` foi removida temporariamente para o primeiro push no
  repositório vazio e recriada imediatamente com os mesmos campos; a comparação
  final tem 0 diferenças em relação ao CamDeck;
- 3 falsos positivos históricos de Gitleaks permanecem na documentação antiga;
- links históricos para o serviço Git privado e um caminho pessoal em commits antigos
  permanecem no histórico; os arquivos ativos foram sanitizados e não houve
  reescrita de histórico;
- o repositório novo é privado; a futura distribuição pública ainda exige
  revisão de links, créditos e histórico;
- o caminho GitHub do módulo Go continua provisório;
- a integração do PR documental foi concluída após revisão humana.

O CamDeck permanece intacto, com histórico, PRs #1–#17 e documentação. Não foi
excluído nem arquivado remotamente, e a branch archive continua exclusivamente
local. Relatório:
[PHASE-07D-REPOSITORY-MIGRATION.md](docs/audits/PHASE-07D-REPOSITORY-MIGRATION.md).

Fora de escopo nesta fase:

- criar `main` ou `beta`;
- excluir ou arquivar o CamDeck;
- publicar a branch archive;
- alterar aplicativo, assinatura, dados Android ou instalações;
- alterar virtualization host, reverse proxy, DNS, firewall, VPN, câmeras, Frigate ou go2rtc;
- publicar no GitHub/GHCR;
- implementar a Fase 07E.

## Fase 07E: identidade Android definitiva

Estado: **concluída com ressalvas; integrada em `develop` pelo PR #2
(`9433ce1`)**. Relatório:
[PHASE-07E-ANDROID-IDENTITY.md](docs/audits/PHASE-07E-ANDROID-IDENTITY.md).

Entregue:

- applicationId e namespace `app.livedock.android`;
- nome `LiveDock`, versionName `0.1.0-alpha.1`, versionCode `1`;
- pacote debug separado `app.livedock.android.debug`, com chave debug e sem
  distribuição;
- release Gradle minificada e não assinada, sem fallback para a chave debug;
- banco `livedock_standalone.db`, preferências, aliases do Keystore, AAD e hash
  de origem com identidade LiveDock;
- remoção dos identificadores ativos `net.homepanellite.app`, `homepanel` e
  `camdeck` do novo aplicativo;
- documentação da instalação independente e da necessidade de novo login no
  Server e novo cadastro Standalone;
- pipeline manual de assinatura com `zipalign`, `apksigner`, verificação de
  package/versão/assinatura, SBOM CycloneDX, metadados e `SHA256SUMS`;
- certificado público oficial versionado em
  `docs/release/livedock-release-cert.pem`, com fingerprint
  `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b` fixado em
  `docs/release/android-release-cert.sha256`;
- exigência de fingerprint oficial, rejeição de certificado debug/divergente,
  validação de RSA 4096, validade, `zipalign` e assinatura APK v2/v3;
- procedimento de geração da chave, exportação do certificado, fingerprint,
  backup criptografado, teste de recuperação e password manager;
- documentação de distribuição independente, sem Google Play, com limitações da
  verificação de desenvolvedor Android;
- requisitos documentados para atualização consentida futura via Server;
- APK oficial `0.1.0-alpha.1` assinado, v3, com SHA-256
  `5ec0454005c20c25c6f748c85072afdb11c3dd30e6e79b37d1214d9eae9fd87d`,
  instalado byte-idêntico e homologado no reference Android tablet;
- estratégia de CI/CD documentada em
  [CI-CD-STRATEGY.md](docs/development/CI-CD-STRATEGY.md).

Validação:

- 70 testes JVM, 0 falhas, 0 erros e 0 ignorados;
- 13 testes novos de persistência gerenciada: restauração da sessão, renovação e
  rotação de tokens, cache offline, falhas temporárias sem logout, revogação,
  desconexão, seleção e classificação de falhas recuperáveis;
- instrumentação do store gerenciado real executada no build debug separado:
  `result=PASS`, com ciphertext, MAIN/SUB e seleção preservados;
- lint Android com 0 erros e 105 avisos;
- build debug e build release não assinado aprovados;
- APK oficial com package `app.livedock.android`, versão `0.1.0-alpha.1`
  (versionCode 1), label `LiveDock`, assinatura v3, sem `debuggable`, SHA-256
  `5ec04540...`;
- instalação byte-idêntica no reference Android tablet; persistência, renovação de token,
  revogação, desconexão, MAIN/SUB, áudio/mute, FLAG_SECURE e isolamento
  Standalone/gerenciado homologados; H.265 individual, áudio individual, splash
  e portrait/landscape ficaram parciais;
- testes Go, 18 tokens de cor, 20 pares WCAG AA e `git diff --check` aprovados;
- Gitleaks v8.30.1 executado via `go run`, sem instalação global: 0 achados na
  árvore; arquivos acima de 5 MB, incluindo APK, DEX e mapping R8, foram
  ignorados pelo limite de tamanho e revisados manualmente.

Pendente:

- repetir H.265 individual, áudio individual, splash e portrait/landscape em
  atividade de homologação complementar (backlog da próxima Alpha);
- testar backup e recuperação do Keystore em atividade autorizada;
- publicar uma release somente após autorização;
- distribuir APK assinado diretamente, sem conta Google, taxa ou Play Store; a
  verificação de desenvolvedor não é bloqueador do projeto, mas o dispositivo
  pode exigir o fluxo avançado do Android. A auditoria independente é o gate
  anterior à distribuição pública.

Fora de escopo nesta fase:

- publicar APK, release ou imagem;
- publicar no GitHub/GHCR;
- desinstalar o aplicativo antigo;
- modificar o Server instalado, câmeras ou infraestrutura;
- implementar atualização automática, M3U, Privacy Mode completo ou Android TV;
- iniciar a fase seguinte sem autorização.

## Fase 07: Launcher, Kiosk e Android TV

Estado: **planejada**.

Escopo:

- launcher dedicado;
- modo kiosk e controle de tela;
- Android TV;
- navegação por D-pad e controle remoto;
- gerenciamento de foco;
- interface para televisores;
- orientação horizontal e tela cheia;
- compatibilidade sem GMS/GSF;
- manifesto e distribuição para TV.

## Fase 07F: CI/CD e pipeline de release

Estado: **homologada; perfil nativo de distribuição implementado; PR #3 aberto,
aguardando assinaturas oficiais e homologação física do Alpha.2**. Relatório:
[PHASE-07F-CI-CD.md](docs/audits/PHASE-07F-CI-CD.md).

Entregue:

- workflows de CI para pull request, pushes em branches autorizadas e builds
  candidatos manuais;
- `go test`, `go test -race`, `go vet`, gofmt, testes JVM, lint Android, builds
  debug/release, checagem JavaScript, tokens de cor, safe zone dos ícones,
  Gitleaks, govulncheck, auditoria de dependências, actionlint e shellcheck;
- versões de Go, Java, Gradle, AGP, Kotlin, Node, Python, MediaMTX, Gitleaks,
  govulncheck, actionlint, Pillow e actions fixadas e verificadas;
- builds Server AMD64/ARM64, bundles nativos com instaladores de instalação,
  update, rollback e uninstall, MediaMTX 1.21.4 verificado, SBOM CycloneDX,
  licenças e checksums;
- APK debug, APK release não assinado, SBOM e metadados Android;
- builds Docker AMD64/ARM64 locais, validação Compose, healthchecks e hardening,
  sem publicação;
- manifesto de release com commit, versão, arquitetura, tamanho, SHA-256,
  dependências críticas, identidade Android, SBOMs e estados de homologação;
- mecanismo de autenticidade do Server por assinatura Ed25519 destacada,
  verificação offline por binário Go estático, chave pública fixada, rotação e
  revogação; testado apenas com chaves descartáveis;
- procedimento manual de assinatura Android, transferência controlada, intake em
  draft e publicação GitHub/GHCR preparada, não ativada;
- separação `livedock-dev`/`livedock` preservada; atualização de produção
  transferida para a Fase 07G;
- correção do layout do alerta de login dentro do cartão;
- correção dos ícones adaptativos, ícones legados, monochrome e splash;
- label `LiveDock Dev` para builds debug e versão Android `0.1.0-alpha.2`
  (versionCode 2) não assinada;
- perfil de distribuição `native` (Server + Android, sem Docker) em
  `candidate-native.yml`, com `distribution.profile` no manifesto e verificação
  `--subset native`; o perfil `full` mantém o job Docker e falha explicitamente
  quando o daemon não está disponível;
- conjunto nativo preservado `artifacts/runner-candidate-native/` com 31
  arquivos, APK do run 107 `2757f12f...`, commit `7aecb49` e manifesto
  `32b0ae12...`;
- run 111 reexecutado no job Android (`run_attempt=2`) com 6/6 PASS; a falha
  anterior foi um crash transitório do daemon Gradle.

Pendente:

- revisar o PR #3 e integrar em `develop` sem merge automático;
- manter a automação Docker/GHCR como pendência futura, sem liberar o socket
  Docker do host para containers de job nem alterar a configuração global do
  `act_runner`; usar runner dedicado ou atividade administrativa aprovada se o
  perfil `full` for necessário;
- assinar manualmente o APK `0.1.0-alpha.2` do Runner, fazer upload à release
  privada de homologação e homologá-lo;
- concluir a primeira release assinada do Server e validar o trust store;
- ativar GitHub Actions/GHCR somente em fase autorizada;
- testar a instalação nativa verificada em Linux e a recuperação de trust store;
- implementar o backlog de otimização do CI/CD registrado na issue #4
  (`https://github.com/your-org/livedock/issues/4`), sem alterar as
  validações de segurança nesta fase.

Fora de escopo nesta fase: publicar no GitHub/GHCR, criar repositório GitHub,
tags ou releases, gerar nova chave oficial do Server, acessar Keystore/backups,
alterar o APK oficial `0.1.0-alpha.1`, criar a container de produção ou iniciar a Fase
07G.

## Alpha.3: reprodução, interface, atualização e homologação

Estado: **encerrada.** Alpha.3A foi integrada em `develop` pelo merge
`071d639` (PR #5); Alpha.3B pelo merge `301af61` (PR #6); Alpha.3C pelo merge
`8f217415` (PR #7). Alpha.3D.2, Alpha.3E e Alpha.3F foram executadas e
registradas. Alpha.3D.3/.4, ARM64 físico e os testes prolongados estão no
backlog BETA.2+. A validação final essencial é a etapa 41 do escopo BETA.1.
Relatórios da Alpha.3A, Alpha.3B e Alpha.3C:
[ALPHA-03A-PLAYBACK.md](docs/audits/ALPHA-03A-PLAYBACK.md) ·
[ALPHA-03B-ANDROID-UX.md](docs/audits/ALPHA-03B-ANDROID-UX.md) ·
[ALPHA-03C-APP-UPDATES.md](docs/audits/ALPHA-03C-APP-UPDATES.md).

### Alpha.3A: reprodução, recuperação, MAIN/SUB e áudio

Estado: **homologada com ressalvas e integrada em `develop` pelo merge
`071d639` (PR #5)**.

Entregue:

- política explícita de perfil desejado, perfil efetivo, fallback temporário e
  estado de áudio, compartilhada pela tela individual e por cada slot da grade;
- individual prioriza MAIN e usa SUB em falha; grade prioriza SUB e usa MAIN
  quando necessário;
- retorno automático ao perfil do modo após 30 s estáveis, com cooldown
  exponencial de 5/10/20/30 min para evitar oscilação;
- backoff 2/4/8/16/30 s preservado, com spread de até 1,5 s por slot na grade;
- autenticação, revogação, codec e decoder separados de falhas de transporte;
- áudio desativado por padrão, exclusivo por slot, com retorno ao SUB ao mutar
  quando a troca foi motivada por áudio;
- liberação de players em segundo plano e retomada controlada no primeiro
  plano, sem reprodução oculta;
- tokens de callback por player para ignorar callbacks antigos;
- H.265 identificado, decoder de software registrado e fallback compatível;
- versão `0.1.0-alpha.3` (versionCode 3);
- 103 testes JVM, lint 0 erros, builds debug e release não assinado;
- homologação física em tablet autorizado com fontes sintéticas: H.264/H.265,
  MAIN/SUB, áudio, fallback, recuperação, maximizar/restaurar, segundo plano,
  liberação e FLAG_SECURE;
- medições iniciais de CPU, PSS, RSS, threads, conexões e drops com 1, 2 e 4
  câmeras.

Pendente:

- Managed físico com login manual autorizado;
- câmera H.265 real, Main10, relay e decoder de software;
- progressão dos cooldowns 10/20/30 min e soaks prolongados (o ciclo de 5 min foi confirmado).

### Alpha.3B: interface Android

Estado: **aprovada e integrada em `develop` pelo merge `301af61` (PR #6)**.

Entregue:

- abertura direta na seção Servidor quando existe sessão gerenciada, sem novo
  login e com catálogo em cache;
- lista Standalone redesenhada, seleção de até 12 câmeras e ação **Abrir grade**
  em destaque;
- tela de Servidor com estado de conexão, sincronização, modo offline, catálogo
  hierarquizado e ação principal **Abrir grade**;
- grade com barra superior compacta, menu de ações, layouts de 1/2/4/6/9/12,
  paginação de até 6 players ativos, posições vazias explícitas e sem terminal
  de diagnóstico permanente;
- fullscreen imersivo com revelação temporária dos controles e saída explícita,
  distinto da maximização de uma câmera;
- layouts horizontal e vertical independentes, orientação automática/vertical/
  horizontal e proporção preservada por padrão, com recorte explícito opcional;
- preferências persistentes de grade reutilizáveis pelo futuro Kiosk Mode;
- estatísticas opcionais desativadas por padrão, sem URLs ou credenciais;
- controles de áudio por ícone, preservando integralmente a política Alpha.3A;
- restauração da câmera maximizada após segundo plano, respeitando sessão,
  autorização e parada explícita;
- formulário Standalone em cartões, com validação, ajuda e exibição explícita de
  senha;
- opção **Sobre** com resumo, versão, autor e link do repositório GitHub;
- preparação de preferências e extras para Kiosk, sem launcher, receiver,
  Device Admin ou Lock Task nesta etapa.

Pendente (transferido para Alpha.3D):

- homologação física Managed;
- câmera H.265 real, Main10, relay e decoder de software;
- soaks de 6 câmeras, avaliação dos layouts 9/12 com paginação, térmica e foco
  de áudio Android (Alpha.3D);
- validação da splash por captura e do recorte visual em hardware;
- publicação do repositório GitHub e atualização do link do **Sobre**.

### Alpha.3C: atualização de APKs pelo Server

Estado: **integrada em `develop` pelo merge `8f217415` (PR #7)**. A revisão
`0.1.0-alpha.3.8-alpha3c` foi homologada no DEV (schema 7) com atualização
física descartável v1→v2. O merge incluiu correções posteriores àquela
implantação; a homologação da atualização oficial assinada continua pendente.

Entregue:

- verificação de estrutura ZIP, manifesto, package, versões, SDK, flags debug/
  testOnly e SHA-256 no Server; a assinatura e o certificado não são validados
  pelo Server;
- aviso de responsabilidade do administrador e confirmação obrigatória de origem
  confiável no upload;
- armazenamento privado de APKs com nome derivado do SHA-256, limites por arquivo
  e agregado, escrita temporária, movimentação atômica e proteção contra path
  traversal;
- migração SQLite com canais, metadados, recomendação única por canal, auditoria,
  remoção do campo de certificado e telemetria declarada dos dispositivos;
- estados draft/published/withdrawn/archived, publicação sem downgrade e retirada
  sem desinstalação remota;
- API de consulta, status e download autenticado com Range e revalidação por
  requisição;
- painel `/updates`, inventário de versões em `/devices` e auditoria;
- tela Android de atualizações, checagem em primeiro plano com intervalo de 24 h,
  download privado, verificação independente e instalação apenas pelo instalador
  oficial;
- comportamento Standalone explícito e compatibilidade com Server antigo (404
  não encerra a sessão);
- documentação bilíngue, testes de assinatura com chaves descartáveis e
  relatório em `docs/audits/ALPHA-03C-APP-UPDATES.md`;
- refinamento Web Mobile: menu offcanvas compartilhado, controles compactos de
  44 px, popover de volume, seletor de câmeras com busca/rolagem/contador,
  limites independentes, páginas administrativas responsivas e rodapé
  “Operação local · sem telemetria externa”;
- harness isolado com catálogos de 2, 12, 16, 30, 50 e 100 câmeras, validação de
  320–1920 px, retrato/paisagem, swipe, seleção de todo o catálogo e limite de 6
  players ativos;
- DEV atualizado com checkpoint, schema 7 preservado, reprodução real WebRTC
  durante os offcanvas e `/devices` com separadores contínuos;
- seletor simplificado para nome/checkbox/seleção, configurações avançadas
  recolhidas, seleção em massa (todas, exibidas e limpar), remoção do limite fixo
  de 12 seleções na Web e pílula Câmeras distinta do menu;
- catálogos de 2/12/16/30/50/100 câmeras validados; com 100 selecionadas, no
  máximo 6 players ativos e nenhuma sessão de página oculta;
- limpeza visual final do monitor Mobile: pílula Câmeras de 36 px visuais/44 px
  interativos, status sr-only, ícones de 23 px e badges de protocolo/estado
  ocultos no Mobile sem alterar a bolinha de conexão nem o desktop.

Pendente:

- instalar e homologar uma atualização realmente assinada pelo mantenedor;
- homologar as correções do PR #7 no DEV e em Android descartável (Alpha.3D.1);
- homologar Safari/iOS e teclado virtual físico, não cobertos pelo harness (Alpha.3D.3);
- rotação de chave/signing lineage e v3.1 (fase futura);
- preparar a integração com Kiosk Mode na Alpha.4A sem instalação silenciosa.
- GitHub/GHCR continuam fora desta etapa.

### Alpha.3D: desempenho, estabilidade e homologação final

Prioridade definida pelo mantenedor:

1. Alpha.3D.2: desempenho, fluidez e capacidade.
2. Alpha.3E: instalação, atualização e rollback do Server.
3. README comercial e ilustrações.
4. Auditoria integral de privacidade do histórico Git.
5. Alpha.3F: preparação final da primeira Beta (encerrada; escopo BETA.1 no topo).
6. BETA.1: primeira publicação na `main` e primeira produção interna, com
   homologação real DEV → PROD, GitHub inicialmente privado e artefatos
   assinados.
7. BETA.2/BETA.3: continuidade pós-BETA.1.
8. Alpha.3D.3 e Alpha.3D.4, preservados como compatibilidade e soaks.

A primeira publicação na `main` será **BETA.1**, nunca Alpha. Versão proposta
`0.1.0-beta.1`, sujeita à confirmação do mantenedor. Após BETA.1 não se iniciam
novas fases Alpha; pendências migram para versões Beta. Referências, branches e
tags Alpha históricas permanecem preservadas.

A publicação pública permanece adiada até Stable. Nenhuma `main`, beta, tag ou
configuração GitHub foi criada nesta atividade.

| Etapa | Escopo |
|---|---|
| **Alpha.3D.1** | Segurança, limites de upload/validação de APK, integridade, histórico administrativo, revogação, correções residuais e regressões Web/Android. [Relatório](docs/audits/ALPHA-03D1-SECURITY-STABILITY.md). |
| **Alpha.3D.2** | Diagnóstico integrado pelo PR #9 (`cef710a`), com as ressalvas do [relatório](docs/audits/ALPHA-03D2-PERFORMANCE.md). |
| **Alpha.3D.3** | H.265 real, Main10, relay, decoder de software, Safari/iOS, matriz de dispositivos e audio focus/ducking. |
| **Alpha.3D.4** | Soaks de 24–72 h, recuperação contínua e progressão dos cooldowns 10/20/30 min. |

Alpha.3D.3 e Alpha.3D.4 não foram iniciadas. A decisão de release permanece separada.

### Alpha.3E: instalação, atualização e rollback do Server

**Alpha.3E.1:** monitoração da Control API, pendências persistentes, watchdog
nativo com tolerância padrão de 30 s, contenção persistente após reboot,
helper root restrito e retomada manual. Homologado no DEV; revisão e decisão
sobre o trade-off disponibilidade/DoS pendentes. 30 s não é um limite
universal de entrega. [Relatório](docs/audits/ALPHA-03E1-OPERATIONAL-SECURITY.md).

**Alpha.3E.2 (revisão final concluída; PR aguardando autorização de merge):**
pacote assinado coordenado para Server, watchdog e MediaMTX; staging protegido,
checkpoint consistente, restauração separada do rollback, journal de ativação
e preservação de revogações e contenção. O DEV AMD64 passou por adoção
assinada, atualização, recuperação, rollback e restauração de um checkpoint
equivalente. A contenção persistiu após a atualização e o reboot do contêiner,
até a retomada manual. A restauração divergente bloqueou Server e mídia; a
recuperação offline preservou a revogação, inclusive após novo reboot. No
mesmo DEV, dados descartáveis e isolados comprovaram a preservação do APK
publicado e do histórico de VersionCode. A revisão corrigiu a ordem do
checkpoint de segurança em toda restauração. O transporte por artefato local
é a base. Consulta direta a Releases privadas continua pendente. Consulte o
[relatório da fase](docs/audits/ALPHA-03E2-NATIVE-LIFECYCLE.md) para a matriz e
as limitações. Os riscos R-1, R-2 e R-3 da Alpha.3E.1 não foram aceitos
formalmente.

Sequência posterior ao merge autorizado: README comercial bilíngue,
ilustrações, auditoria integral de privacidade Git, Alpha.3F, teste Web
multicâmera contínuo de dez minutos, preparação e assinatura oficial dos
artefatos, BETA.1 como primeira publicação na `main`, GitHub privado, produção
interna no ambiente reservado, BETA.2 como primeira atualização oficial,
evoluções Beta e, por fim, Stable. Nenhuma versão Alpha deve ser publicada na
`main`; após BETA.1, nenhuma nova fase Alpha deve ser iniciada. Não há
autorização de merge ou publicação nesta atividade.

### Alpha.3F: homologação final e produção interna

Estado: **encerrada.** A amostra Linux AMD64, o bootstrap nativo, a documentação
de requisitos e as evidências de ciclo de vida foram registrados. A validação
final de Web e Android e a produção interna passam às etapas 41 e 43 do escopo
BETA.1 congelado acima.

O `livedock-install` prepara o host e delega a ativação, verificações e
manutenção ao instalador nativo.
[Guia de instalação nativa](docs/server/NATIVE-BOOTSTRAP.pt-BR.md) ·
[Requisitos e dimensionamento](docs/REQUIREMENTS.pt-BR.md)

Resultados preservados:

- instalação nativa e amostra de runtime em Ubuntu 26.10 AMD64 (LXC, 2 vCPU,
  2 GB, 7,8 GB);
- documentação pública de requisitos, compatibilidade e dimensionamento;
- evidências de backup, atualização, rollback e recuperação nas fases Alpha.3E;
- ARM64 físico, Raspberry Pi e Ubuntu 24.04 em VM dedicada no backlog BETA.2+.

## Alpha.4A: Kiosk / Launcher Mode

Estado: **backlog BETA.2+; não implementada**.

Escopo previsto:

- launcher Android opcional;
- modo Kiosk básico e dedicado;
- inicialização automática quando permitida pelo Android;
- abertura automática de grade configurada;
- proteção contra saída acidental;
- PIN para configurações e saída;
- Lock Task Mode e avaliação de Device Owner;
- tela sempre ligada configurável;
- recuperação automática de reprodução;
- compatibilidade Standalone e Managed;
- ausência de dependência de Google Play Services;
- funcionamento sem root.

## Alpha.4B: dispositivos de baixo desempenho

Estado: **backlog BETA.2+; não implementada**.

Escopo previsto:

- otimização para tablets antigos e monitores de parede;
- avaliação de versões Android anteriores à API 31;
- redução do consumo de CPU, memória e energia;
- avaliação de estabilidade prolongada.

Fora de escopo da Alpha.3B: iniciar Alpha.3C/D/E/F ou Alpha.4A/4B, criar
releases, ativar GitHub/GHCR, alterar infraestrutura, câmeras, DNS, firewall,
VPN, Runner, Keystore ou artefatos oficiais. As Fases 07G e 07H permanecem não
iniciadas.

## Fase 07G: ambiente de produção e atualização

Estado: **planejada; não iniciada**.

Escopo:

- implantar o ambiente exclusivo de produção `livedock`;
- atualizar somente a partir de GitHub Releases autorizados Stable/Beta;
- não depender de Git, Go ou Gradle no host de produção;
- validar assinatura Ed25519 do manifesto, fingerprint Android e SHA-256;
- exigir autorização do administrador para instalar ou atualizar;
- executar backup consistente, healthcheck e rollback;
- manter inventário de versões implantadas;
- proibir instalação silenciosa ou forçada;
- consumir o pipeline e os artefatos homologados da Fase 07F;
- testar a recuperação do trust store e a rotação de chaves.

Fora de escopo nesta fase: criar a infraestrutura de produção antes da
autorização específica, publicar releases ou iniciar a Fase 08.

## Fase 08: Empacotamento e distribuição

Estado: **planejada**. A Fase 07A preparou bundles locais, instalador nativo,
perfil Compose, SHA-256 e SBOM; a Fase 08 cobre publicação autorizada,
versionamento público, canais e distribuição.

Escopo:

- publicação oficial de imagens Docker e do perfil Docker Compose;
- publicação de binários Linux AMD64 e ARM64;
- APK assinado com chave definitiva;
- canais Stable e Beta;
- atualização consensual do APP via LiveDock Server;
- verificação de integridade/versão pelo APP e assinatura definitiva pelo
  instalador Android;
- inventário de versões dos dispositivos;
- nenhuma atualização silenciosa ou forçada;
- unidades systemd;
- backup, atualização e rollback;
- versionamento semântico.

## Módulos futuros opcionais

- **LiveDock Virtual Streams:** módulo opcional futuro para origens virtuais. Não
  deve tornar FFmpeg uma dependência obrigatória do LiveDock.
- **APP nativo iOS:** planejado, fora do MVP Android.
- **Android TV, Launcher e Kiosk:** Fase 07.
- **Paginação e rotação de grades, M3U e Privacy Mode completo:** backlog
  registrado, sem implementação nesta fase.

## Fase 09: Auditoria e homologação

Estado: **planejada**.

Escopo:

- auditoria de segurança;
- desempenho;
- privacidade;
- testes prolongados;
- compatibilidade;
- homologação do MVP completo.

## Fronteira de distribuição 39D

Estado: **implementada localmente; revisão pendente**.

Escopo executado:

- política versionada de exportação em `ci/distribution-policy.json`;
- exportador determinístico e relatório de inventário;
- gate de fronteira com raiz fixada, ancestralidade, tags, histórico e Gitleaks;
- referências imutáveis `release/candidates/<version>/attempt-NN`;
- adaptação de contexto, montagem de candidato, manifesto e workflows;
- testes locais de raiz, fast-forward, candidato rejeitado, bundle e casos
  negativos.

Fora do escopo desta fase: criar `main`, tags, releases, publicar no GitHub,
alterar proteções reais, alterar o Release Manager, assinar artefatos oficiais ou
executar a BETA.1. Ver
[DISTRIBUTION-ARCHITECTURE.md](docs/development/DISTRIBUTION-ARCHITECTURE.md).

## Fase 10: Beta pública

Estado: **planejada**.

Escopo:

- histórico `main` independente e protegido;
- referência candidata imutável para homologação;
- repositório público no GitHub;
- GitHub Releases;
- GHCR;
- APK assinado;
- documentação de instalação e operação;
- SBOM;
- checksums;
- release notes.

Nenhuma publicação, runner ou credencial será configurada antes da autorização
da fase correspondente.

## Requisitos transversais do MVP

| Requisito | Estado | Observação |
|---|---|---|
| Exportação M3U | Planejado, bloqueado por especificação | Deve respeitar permissões por câmera, proteger credenciais, permitir revogação e funcionar no modelo gerenciado. Formato, autenticação e duração das credenciais serão definidos depois. |
| Privacy Mode | Planejado, habilitado por padrão | Comportamento funcional ainda não definido pelo proprietário. Não implementar controles fictícios nem políticas irreversíveis. |

O Privacy Mode não substitui os controles fundamentais: ausência de telemetria
obrigatória, ausência de publicidade, ausência de nuvem obrigatória, proteção de
credenciais, autorização de acesso e operação local.

## Encerramento da Fase 01

A Fase 01 (motor de reprodução) foi **homologada com ressalvas**. As fases
01A–01E foram integradas em `develop`, com o PR #5 encerrando a 01E. O MVP
Standalone segue em desenvolvimento e depende de homologação integrada antes
de uma publicação autorizada.

## Fora de escopo

- NVR próprio;
- gravação de vídeo;
- detecção de objetos;
- reconhecimento facial;
- IA aplicada às câmeras;
- Home Assistant;
- automação residencial;
- aplicativo iOS nativo;
- relay externo;
- transcodificação própria;
- composição de mosaicos no servidor;
- marketplace;
- assinaturas comerciais;
- dependência obrigatória de SaaS.

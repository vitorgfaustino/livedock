# LiveDock: Especificação Mestre do Projeto

**Versão do documento:** encerramento da Fase 02A
**Estado:** Alpha interna planejada, requisitos do MVP público vigentes
**Licença:** Apache License 2.0
**Modelo:** open source, self-hosted, operação local

Este documento consolida os requisitos oficiais do MVP LiveDock. Ele é a
referência para as fases seguintes e não declara que qualquer requisito esteja
implementado. O estado real de cada item está no
[ROADMAP](../../ROADMAP.md) e no [CURRENT-STATUS](../android/CURRENT-STATUS.md).

---

## 1. Identidade

Nome oficial do ecossistema: **LiveDock**.

| Componente | Nome oficial |
|---|---|
| Backend e plano de controle | LiveDock Server |
| Interface administrativa e de visualização | LiveDock Web |
| Aplicativo Android nativo | LiveDock APP |
| Motor externo de distribuição de vídeo | MediaMTX |

Os nomes **HomePanel Lite** e **CamDeck** foram descontinuados como identidade
de produto. Eles permanecem apenas em documentação histórica e em
identificadores técnicos preservados por compatibilidade de instalação.

O applicationId definitivo do aplicativo é `app.livedock.android`, adotado na
Fase 07E com namespace de mesmo nome. O pacote histórico
`net.homepanellite.app` permanece instalado e isolado; não há atualização
in-place entre os dois.

A troca de applicationId criou uma nova identidade de instalação. Credenciais
cifradas no Android Keystore e preferências locais do pacote antigo não são
transferidas automaticamente. O novo aplicativo exige novo login no Server e
novo cadastro de câmeras Standalone. Um export/import entre packages não faz
parte da Fase 07E. A chave de release oficial foi gerada manualmente pelo
proprietário e o certificado público foi fixado; o APK ainda não foi assinado.
Consulte [RELEASE-SIGNING.md](../development/RELEASE-SIGNING.md) e
[ANDROID-DISTRIBUTION.md](../development/ANDROID-DISTRIBUTION.md).

---

## 2. Objetivo do produto

Oferecer uma plataforma self-hosted para:

- cadastrar câmeras e origens RTSP;
- autorizar usuários e dispositivos por câmera;
- distribuir vídeo por RTSP, HLS e WebRTC por meio do MediaMTX;
- montar painéis e grades personalizados;
- exibir streams em navegador, Android e Android TV;
- operar localmente, sem nuvem obrigatória;
- exportar playlists M3U para players externos, respeitando permissões;
- aplicar Privacy Mode habilitado por padrão.

O produto não é um NVR, não grava vídeo e não implementa motor próprio de
transcodificação.

### 2.1 Alpha interna operacional

O primeiro marco de uso interno no development environment entrega APP, MediaMTX Gateway,
Server e Web. A Fase 02B entregou o cadastro persistente básico integrado ao
player existente. A Fase 03 entregou o Gateway MediaMTX funcional em ambiente
controlado, com implantação permanente ainda pendente. A sequência prioriza
Server essencial (04), Web funcional (05) e APP gerenciado essencial (06),
seguidos de homologação ponta a ponta e implantação interna.

- Operação em LAN e acesso remoto pela VPN existente, sem exposição
  pública por padrão.
- MediaMTX distribui RTSP ao APP e pelo menos um dos protocolos HLS e
  WebRTC ao navegador, com instalação self-hosted, baixo consumo e sem
  dependência de nuvem.
- Gerenciamento básico de origens, autenticação e autorização por origem.
  Os clientes gerenciados recebem autorização de reprodução com escopo
  próprio, sem receber as credenciais originais das câmeras.
- Produto sem transcodificação nem geração de mosaicos. Os controles
  fundamentais de segurança se aplicam desde a Alpha.

O escopo essencial da Alpha permite avançar para o Gateway após a 02B.
Recursos avançados do Standalone seguem no backlog incremental. Todos os
requisitos do MVP público continuam vigentes, incluindo Android TV,
exportação M3U e Privacy Mode habilitado por padrão. O hardening das
dependências precede distribuição pública ou CI compartilhado sem isolamento
adequado. A identidade LiveDock foi aplicada na Fase 07B. O Gateway tem
cronograma independente do redesign.

[Sequência e backlog da Alpha interna](../../ROADMAP.md#prioridade-operacional-alpha-interna).

---

## 3. Princípios obrigatórios

1. **Privacidade por padrão.** O Privacy Mode é habilitado por padrão.
2. **Operação local.** O sistema deve funcionar em rede local sem SaaS.
3. **Sem telemetria obrigatória.** Nenhuma telemetria, publicidade ou conta em
   nuvem pode ser exigida para o funcionamento.
4. **Transparência.** Toda conexão externa deve ser conhecida e justificável.
5. **Autorização granular.** Acesso a câmeras é concedido por usuário e por
   dispositivo.
6. **Proteção de credenciais.** Credenciais de câmeras e de dispositivos não
   podem ser expostas em logs, URLs públicas ou arquivos versionados.
7. **Simplicidade.** Dependências mínimas, justificadas e fixadas.
8. **Reversibilidade.** Toda mudança operacional deve ter rollback.
9. **Evidência.** Nenhum resultado de teste ou homologação pode ser inventado.
10. **Compatibilidade.** O modo Standalone não depende do servidor.

---

## 4. Arquitetura

### 4.1 Planos

O LiveDock separa controle e vídeo:

```text
┌──────────────────────────────────────────────────────────────┐
│ LiveDock Web                    LiveDock APP                   │
│ (administração e visualização) (Android / Android TV)         │
└───────────────┬───────────────────────────┬──────────────────┘
                │ HTTPS / API REST          │ API de dispositivo
                v                           v
┌──────────────────────────────────────────────────────────────┐
│ LiveDock Server (plano de controle)                           │
│ autenticação, usuários, dispositivos, câmeras, permissões,   │
│ painéis, perfis, rotação, configuração remota, M3U,          │
│ Privacy Mode, integração com MediaMTX                         │
└───────────────────────────────┬──────────────────────────────┘
                                │ configuração e autorização
                                v
┌──────────────────────────────────────────────────────────────┐
│ MediaMTX (plano de vídeo)                                     │
│ RTSP, HLS, WebRTC, autenticação, on-demand, compartilhamento  │
└───────────────────────────────┬──────────────────────────────┘
                                │ origens RTSP
                                v
                         Câmeras / restream
```

O LiveDock Server é o plano de controle. O MediaMTX é o plano de vídeo. O servidor
não decodifica, não transcodifica, não compõe mosaicos e não grava streams.

### 4.2 Fluxos principais

- **Cadastro:** administrador cadastra câmera, origem RTSP e permissões.
- **Visualização web:** usuário autenticado recebe um painel autorizado e URLs de
  reprodução emitidas pelo servidor ou pelo MediaMTX.
- **Visualização Android gerenciada:** dispositivo registrado recebe sua
  credencial, câmeras autorizadas e configuração de painel.
- **Visualização Android standalone:** usuário cadastra câmeras localmente, sem
  servidor.
- **Exportação M3U:** usuário autorizado recebe uma playlist que não expõe
  credenciais das origens e pode ser revogada.
- **Privacy Mode:** política aplicada pelo servidor e respeitada pelos clientes,
  com comportamento detalhado ainda pendente de especificação.

---

## 5. LiveDock Server

### 5.1 Stack

- Go.
- SQLite.
- Migrações versionadas.
- API REST versionada.
- Interface web incorporada com `go:embed`.
- Dependências mínimas e justificadas.

### 5.2 Responsabilidades

- autenticação;
- gerenciamento de usuários;
- gerenciamento de dispositivos;
- cadastro de câmeras;
- cadastro de origens RTSP;
- permissões individuais por câmera;
- perfis de visualização;
- painéis e grids personalizados;
- rotação automática;
- configuração remota de dispositivos;
- integração com MediaMTX;
- API REST versionada;
- exportação M3U;
- Privacy Mode.

### 5.3 Limites

- Não implementar motor próprio de vídeo.
- Não implementar gravação.
- Não implementar transcodificação.
- Não compor mosaicos no servidor.
- Não gerar Birdseye no servidor.
- Permitir o cadastro de uma origem externa que já forneça um mosaico, quando
  compatível. Frigate Birdseye pode ser uma origem externa opcional, não uma
  dependência do LiveDock.
- Não depender de SaaS.
- Não armazenar credenciais de câmeras em texto claro.
- Não expor segredos em logs ou respostas de erro.

### 5.4 Modelo de domínio conceitual

Entidades previstas, sem schema definitivo nesta fase:

- usuário;
- dispositivo;
- câmera;
- origem RTSP;
- permissão de câmera;
- perfil de visualização;
- painel;
- grid;
- sessão de reprodução;
- credencial de dispositivo;
- token de exportação M3U.

O schema, as chaves e as migrações serão definidos na Fase 04.

---

## 6. LiveDock Web

### 6.1 Stack

- HTML.
- HTMX.
- CSS ou Tailwind CSS compilado.
- JavaScript mínimo.
- HLS.
- HLS.js quando necessário.
- WebRTC.
- Assets hospedados localmente, sem CDN externa.

### 6.2 Funcionalidades

- administração;
- gerenciamento de câmeras;
- gerenciamento de usuários;
- gerenciamento de dispositivos;
- grids;
- rotação;
- tela cheia;
- maximização;
- navegação por teclado;
- compatibilidade progressiva com televisores.

### 6.3 Requisitos de interface

- estados de carregamento, vazio e erro;
- foco visível e navegação por teclado;
- contraste acessível;
- funcionamento em telas pequenas e grandes;
- nenhum link ou botão sem destino ou ação real;
- nenhuma telemetria de terceiros;
- assets locais.

### 6.4 PWA e capacidade de reprodução na BETA.2

O manifesto público da mesma origem instala `/monitor` em modo standalone.
O HTML, catálogo e mídia passam pelos mesmos endpoints autenticados e pelas
políticas HTTP de cache do Server. A instalação usa os assets de marca locais
e dispensa Service Worker. O usuário pode ativar Screen Wake Lock no monitor
quando houver suporte do navegador.

A capacidade de decodificação é definida pelo perfil escolhido no cliente,
com seis players por padrão. Layout, seleção e paginação são independentes.
O Android continua usando o player RTSP nativo para Wallmount e Kiosk básico.
O PIN local protege ações do operador. A autorização do servidor continua
vinculada à credencial do dispositivo e ao catálogo autorizado.

---

### 6.5 Política de protocolos e mídia gerenciada

O administrador configura HLS, RTSP e WebRTC no Gateway. A política deixa ao
menos um transporte para cada cliente. Ao desativar um protocolo, o Server
bloqueia novas autorizações e registra uma revogação crítica persistente no
mesmo commit SQLite. A reconciliação encerra somente sessões gerenciadas do
protocolo afetado. A reativação aguarda confirmação de encerramento.

O Android HLS envia o bearer do dispositivo pela mesma origem HTTPS do
catálogo. O Server revalida dispositivo, câmera, stream e política em cada
requisição, incluindo quando a sessão upstream ainda existe no MediaMTX. A
sessão HLS do MediaMTX usa credencial derivada e cookies mantidos no Server,
isolados por dispositivo, credencial e path. A fonte Media3 aceita somente
arquivos autorizados do mesmo path HTTPS e recusa redirecionamentos.

---

## 7. LiveDock APP

### 7.1 Stack

- Kotlin nativo.
- Android Views/XML.
- AndroidX Media3.
- MediaCodec.
- SurfaceView.
- Gradle Wrapper.
- Decodificação por hardware como prioridade.

O aplicativo é a evolução do protótipo existente. Não é um novo aplicativo
criado do zero.

### 7.2 Modo Standalone

Requisitos:

- não depende do LiveDock Server;
- cadastro manual de câmeras RTSP;
- credenciais protegidas com AES-GCM e chave no Android Keystore;
- organização local de câmeras;
- grids personalizados;
- rotação automática;
- tela cheia;
- maximização;
- configurações persistentes;
- operação local;
- launcher opcional.

O modo Standalone deve continuar funcional mesmo que o usuário nunca configure
um servidor.

A Fase 01C vincula a credencial Standalone ao endpoint autorizado e à
versão do registro cifrado. Identidade de dispositivo, tokens de sessão
gerenciada e segredos das câmeras pertencem a âmbitos independentes.
A política de retenção e a fronteira do plano de vídeo estão descritas no
[modelo de credenciais do app](../android/CREDENTIALS.md).

Na Fase 02A, o catálogo separa câmeras, origens e painéis em SQLite e
protege endpoints e credenciais por origem. As subfases do Standalone
constam do [roadmap](../../ROADMAP.md). Consulte a
[arquitetura do Standalone](STANDALONE-ARCHITECTURE.md).

A Fase 02B usa esse catálogo para listar, criar, editar e excluir câmeras
RTSP com nome, endpoint e credenciais opcionais isoladas.
A seleção de câmeras reusa reprodução individual, grade e maximização do
player homologado. Painéis avançados, rotação, grupos e seleção automática
de qualidade seguem no backlog.

**Requisito da Fase 02C:** avaliar seleção configurável de stream por
contexto de visualização. Mainstream é preferencial em tela cheia; substream é
preferencial em grades. A seleção deve manter credenciais independentes por
origem, permitir escolha manual, não usar transcodificação interna, não manter
conexão ativa desnecessária para câmeras não exibidas e respeitar os limites de
decoders e recursos.

### 7.3 Modo Gerenciado

Requisitos:

- conexão ao LiveDock Server;
- credencial individual do dispositivo;
- recebimento das câmeras autorizadas;
- recebimento das configurações de painel;
- configuração remota;
- sincronização de configurações;
- revogação de dispositivos;
- tolerância a falhas de comunicação, respeitando a política de segurança;
- separação clara entre dados locais e dados fornecidos pelo servidor.

A indisponibilidade do servidor não pode destruir a configuração local nem
impedir o modo Standalone.

### 7.4 Android TV

O suporte a Android TV integra oficialmente o MVP e será implementado em fase
própria. Requisitos futuros:

- navegação por D-pad;
- controle remoto;
- gerenciamento de foco;
- interface adequada para televisores;
- orientação horizontal;
- tela cheia;
- compatibilidade com decodificação de hardware;
- compatibilidade de Manifest e distribuição;
- operação sem GMS/GSF.

Não implementar nesta fase.

### 7.5 Estado herdado

O protótipo possui:

- conexão RTSP individual;
- grade experimental de 1/2/3/4/6 slots;
- players e watchdogs independentes;
- watchdog de progresso com timeouts de 2 s, 10 s, 15 s e 30 s;
- backoff de 2, 4, 8, 16 e 30 segundos;
- reset do backoff somente após 30 segundos estável;
- credenciais cifradas;
- maximização e restauração por toque;
- inicialização escalonada de 700 ms;
- áudio desativado.

Limitações herdadas estão em [CURRENT-STATUS](../android/CURRENT-STATUS.md). Elas
não podem ser declaradas resolvidas sem nova evidência.

### 7.6 MAIN/SUB, áudio, PiP e logs

- Cada câmera pode ter MAIN e SUB independentes, com credenciais e caminhos
  próprios; pelo menos um stream é obrigatório.
- A grade usa SUB, a reprodução individual e a maximização usam MAIN, com
  fallback para o stream disponível e liberação da sessão anterior. Desde a
  Alpha.3A, desejo, perfil efetivo e fallback são estados distintos; o fallback
  não é promovido a preferência e o perfil do modo é retentado após
  estabilidade, com cooldown.
- O caminho primário é `livedock-<id>`; o SUB usa `-sub` quando ambos existem.
  A Fase 07C migrou o prefixo anterior `camdeck-<id>` no banco e no Gateway.
- Áudio é desativado por padrão, individual por câmera, com volume persistido e
  somente uma câmera ativa por vez. Na grade, SUB é mantido quando expõe áudio;
  MAIN pode ser usado temporariamente para disponibilizar áudio e o mute
  retorna ao SUB. A câmera individual não abandona MAIN apenas por áudio. Não há
  microfone, áudio bidirecional ou transcodificação.
- PiP Web usa a API nativa, mantém apenas o player escolhido com a aba oculta e
  encerra em logout, expiração, revogação ou fechamento do PiP.
- Logs administrativos leem apenas arquivos dedicados do Server e do MediaMTX,
  com filtros, limites, sanitização e escape; não há shell, journald irrestrito
  ou caminhos arbitrários.
- O fallback WebRTC→HLS não contorna erros de autorização e não mantém conexões
  duplicadas.
- No APP, 401 e 403 são terminais e nunca justificam fallback MAIN/SUB. Um 401
  gerenciado pode renovar o catálogo uma vez; revogação de dispositivo/usuário
  ou remoção de permissão encerra a reprodução imediatamente. Falhas 5xx e
  timeout continuam sendo falhas de transporte.

---

## 8. MediaMTX

### 8.1 Regras

- usar versões oficiais fixadas e homologadas;
- não criar fork próprio;
- não confundir conversão de protocolos com transcodificação;
- não instalar durante a Fase 00;
- não alterar instalações existentes de Frigate ou go2rtc.

### 8.2 Responsabilidades

- recepção de streams;
- redistribuição RTSP;
- HLS;
- WebRTC;
- autenticação integrada;
- controle de acesso;
- conexões sob demanda;
- compartilhamento de origens entre consumidores.

### 8.3 Integração

O servidor configura origens, permissões e URLs de reprodução. O MediaMTX
executa o transporte e a entrega de mídia. Credenciais de origem não devem ser
expostas ao cliente final.

A Fase 03 fixou a versão 1.21.4, entregou a configuração de referência, o
perfil de teste, a unidade systemd e os scripts de instalação. A implantação
no development environment e a integração automática pertencem à etapa de implantação e à
Fase 04.

---

## 9. Requisitos transversais do MVP

### 9.1 Exportação M3U

Requisito obrigatório do MVP. A implementação será detalhada em fase própria,
após definição técnica.

Deve considerar:

- permissões por câmera;
- segurança das URLs exportadas;
- proteção das credenciais das origens;
- revogação de acesso;
- compatibilidade com o modelo gerenciado;
- expiração e escopo das credenciais de exportação.

Formato, autenticação, duração das credenciais e demais detalhes permanecem
pendentes de aprovação. Nenhuma URL real de câmera pode ser gravada no
repositório.

### 9.2 Privacy Mode

Requisito obrigatório do MVP, habilitado por padrão, seguindo Privacy by Default.

O comportamento funcional detalhado ainda não foi definido pelo proprietário do
projeto. Até a especificação:

- não presumir funcionalidades;
- não criar controles fictícios;
- não implementar políticas irreversíveis;
- não declarar o recurso homologado.

Independentemente do Privacy Mode, continuam obrigatórios:

- ausência de telemetria obrigatória;
- ausência de publicidade;
- ausência de serviços de nuvem obrigatórios;
- proteção de credenciais;
- autorização de acesso às câmeras;
- operação local;
- transparência sobre conexões externas.

O Privacy Mode não substitui os controles fundamentais de segurança.

---

## 10. Segurança

### 10.1 Requisitos

- autenticação de usuários;
- credencial individual por dispositivo;
- autorização por câmera;
- revogação de usuário e dispositivo;
- proteção de credenciais em repouso;
- URLs sanitizadas;
- logs sem userinfo, tokens ou caminhos privados;
- transporte seguro quando exposto fora da rede local;
- princípio do menor privilégio;
- validação de entrada na API;
- migrações de banco versionadas e reversíveis quando possível;
- segredos fora do repositório.

### 10.2 Riscos conhecidos

- RTSP em texto claro na rede local.
- O LiveDock APP usa Media3 1.8.0 (Fase 06A) e rejeita RTSPS antes de conectar,
  sem conversão automática para RTSP. RTSPS está indisponível, com revisão
  futura separada. A limitação não bloqueia o MVP enquanto esses controles
  forem preservados. RTSP convencional é em claro. Uma VPN existente pode
  proteger o trecho encaminhado pelo túnel.
  [Política de compatibilidade](../android/RTSP-COMPATIBILITY.md#rtsps).
- Autenticação RTSP real não validada ponta a ponta.
- APK de teste assinado com chave debug.
- Firmware do tablet sem atualização de segurança.
- H.265 instável no dispositivo de referência.

### 10.3 Reporte

O canal de reporte responsável está descrito em [SECURITY.md](../../SECURITY.md).
Não há endereço público de segurança nem programa de bug bounty.

---

## 11. Distribuição

### 11.1 Modelo

- desenvolvimento no repositório público do GitHub;
- CI em GitHub Actions, com runner self-hosted opcional;
- homologação em ambiente isolado, quando autorizada;
- releases e imagens somente após uma fase de publicação autorizada.

### 11.2 Artefatos futuros

- binários Linux AMD64 e ARM64;
- imagens Docker multiarch;
- Docker Compose;
- APK Android assinado;
- unidades systemd;
- SHA256SUMS;
- SBOM;
- licenças de dependências;
- notas de release.

### 11.3 Canais de distribuição

- **GitHub Releases:** binários Linux AMD64 e ARM64, APK assinado, SHA256SUMS,
  SBOM e notas de release.
- **GHCR:** imagens Docker multiarch do LiveDock Server.
- **Repositório GitHub:** código-fonte, documentação e histórico de releases.
- Nenhum canal será ativado antes da fase de publicação autorizada.

### 11.4 Instalação

**Docker:** instalação prevista com Docker Compose, incluindo LiveDock Server e
MediaMTX, volumes persistentes para configuração e banco, e atualização explícita
com rollback documentado.

**Nativa:** instalação prevista com binário Linux AMD64 ou ARM64, unidade
systemd, diretório de configuração protegido e MediaMTX externo em versão
fixada.

As duas formas devem operar sem dependência obrigatória de nuvem, telemetria ou
serviço SaaS.

### 11.5 Versionamento

- Semantic Versioning;
- canais Alpha, Beta e Stable;
- atualização consensual do APP pelo LiveDock Server;
- verificação de assinatura, integridade e versão dos APKs;
- inventário de versões dos dispositivos;
- nenhuma atualização silenciosa ou forçada;
- rollback documentado.

Nenhuma credencial de publicação, runner, GitHub App, release ou imagem será
configurada antes da fase correspondente.

---

## 12. Licenciamento

- Código próprio: Apache License 2.0.
- Dependências mantêm suas licenças.
- Código de terceiros não será relicenciado indevidamente.
- Recursos gráficos de terceiros exigem verificação.
- LICENSE e NOTICE foram preparados na Fase 00.
- Uma auditoria jurídica completa não foi realizada.
- O nome LiveDock e o applicationId definitivo exigem verificação antes da
  publicação.

Pendências:

- confirmar a titularidade legal para o aviso de copyright;
- revisar licenças de cada dependência adicionada;
- verificar conflito de marca e de nome de pacote.

---

## 13. Requisitos não funcionais

### 13.1 Desempenho

Metas herdadas do protótipo, válidas para o tablet de referência:

| Cenário | Meta | Evidência histórica |
|---|---|---|
| 1 câmera 720p | CPU abaixo de 20% | 17,6% médio, atendida |
| 2 câmeras H.264 | CPU abaixo de 35% | 29,4% médio, atendida |
| 3 câmeras H.264 | CPU abaixo de 35% | 46,3% médio, não atendida |
| 4 câmeras | CPU abaixo de 35%, sem crash | não homologado |
| 6 câmeras | a definir | não testado |
| Soak 30 min, 2 câmeras | estabilidade sem interação | pendente de repetição |

A Fase 01E mediu soaks de 30 min no reference Android tablet. Duas câmeras 720p6 foram validadas
(32,42% de um núcleo; 53,8 °C). Quatro câmeras 720p6 foram validadas com
ressalva de memória (51,84%; 66,1 °C; PSS pico 43,3 MiB), acima da meta herdada
de 35%. Seis câmeras 360p6 foram FUNCTIONAL, não recomendadas para operação
contínua (60,31%; 67,3 °C; PSS pico 51,7 MiB). Seis câmeras 720p6 permanecem o
máximo observado em 10 min, sem soak de 30 min. A meta não foi redefinida. A
CPU é normalizada por núcleo; 100% de um núcleo equivale a 25% da capacidade
agregada nominal de quatro núcleos, sem representar disponibilidade real.
Layouts de 9 e 12 câmeras continuam planejados para clientes que os suportem;
isso não declara capacidade de reprodução local simultânea. Consulte
[PERFORMANCE.md](../android/PERFORMANCE.md) para a capacidade observada, a
recomendação operacional e as ressalvas. As metas não podem ser aplicadas a
hardware diferente sem nova medição.

### 13.2 Compatibilidade

- Android mínimo: API 31 no protótipo atual.
- Android TV: requisito do MVP, fase futura.
- Navegadores: a definir com a implementação web.
- MediaMTX: versão oficial fixada por fase.

### 13.3 Operação

- funcionamento local;
- reconexão automática;
- rollback documentado;
- backup de configuração;
- logs sem dados sensíveis;
- nenhuma dependência obrigatória de GMS para funções principais.

---

## 14. Fora de escopo

- NVR próprio;
- gravação de vídeo;
- detecção de objetos;
- reconhecimento facial;
- inteligência artificial aplicada às câmeras;
- Home Assistant;
- automação residencial;
- aplicativo iOS nativo;
- relay externo;
- transcodificação própria;
- composição de mosaicos no servidor;
- marketplace;
- assinaturas comerciais;
- dependência obrigatória de serviços SaaS.

---

## 15. Critérios de homologação

### 15.1 LiveDock APP

- build reproduzível com JDK 17 e Gradle Wrapper;
- instalação e atualização sobre a versão anterior sem perda de configuração;
- modo Standalone funcional sem servidor;
- watchdog e reconexão validados;
- credenciais protegidas e ausentes dos logs;
- autenticação RTSP real validada;
- RTSPS avaliado;
- 1 e 2 câmeras H.264 dentro das metas;
- 4 e 6 câmeras homologados ou formalmente rebaixados de escopo;
- H.265 com causa identificada ou limitação documentada;
- soak de 30 minutos sem interação;
- operação prolongada sem crash, ANR ou vazamento;
- Android TV validado na fase correspondente.

### 15.2 LiveDock Server

- API versionada e autenticada;
- migrações versionadas;
- permissões por câmera testadas;
- revogação de dispositivo testada;
- integração com MediaMTX sem expor credenciais;
- exportação M3U com escopo e revogação;
- Privacy Mode especificado e aplicado;
- testes de integração e segurança.

### 15.3 LiveDock Web

- administração completa dos recursos autorizados;
- grids, rotação, tela cheia e maximização;
- navegação por teclado;
- estados de erro, vazio e carregamento;
- HLS e WebRTC homologados;
- assets locais;
- compatibilidade progressiva com TV.

### 15.4 Release

- licenças revisadas;
- SBOM e checksums;
- assinatura de produção definida;
- documentação de instalação, atualização e rollback;
- nenhuma credencial ou dado privado no repositório ou nos artefatos.

---

## 16. Decisões pendentes de aprovação humana

| Decisão | Impacto |
|---|---|
| applicationId definitivo | migração de instalações, Keystore, preferências e distribuição |
| chave de assinatura definitiva | atualização de instalações e publicação |
| aprovação final da identidade LiveDock | ícone, nome e materiais públicos; proposta aplicada na Fase 07B |
| comportamento do Privacy Mode | requisito de produto e arquitetura |
| formato e autenticação do M3U | segurança e compatibilidade com players |
| escopo de 4 e 6 câmeras no tablet | desempenho e promessa de produto |
| versão do MediaMTX | compatibilidade e homologação |
| modelo de autenticação do servidor | segurança e operação |
| estratégia de licenciamento e titularidade | publicação pública |

Nenhuma dessas decisões pode ser tomada por um agente sem autorização.

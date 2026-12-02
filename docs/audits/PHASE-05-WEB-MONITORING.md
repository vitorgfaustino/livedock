# Fase 05 - CamDeck Web: monitoramento operacional

**FASE 05 - APROVADA COM RESSALVAS, AGUARDANDO MERGE EM DEVELOP.**

25/11/2026

## Aprovação

O proprietário aprovou a Fase 05 com ressalvas, condicionada ao esclarecimento
da contagem de testes Android. A revisão confirmou 50 testes JVM, sem regressão:
a contagem anterior de 33 era um erro documental herdado da Fase 01E. O
relatório foi corrigido. A publicação da branch e a abertura do Pull Request
para `develop` foram autorizadas; o merge permanece humano e não automático.

## 1. Escopo e resultado

Foi implementada a interface de monitoramento Web do CamDeck sobre o CamDeck
Server e o MediaMTX existentes. Não foi criado backend, frontend ou serviço Web
independente. O Server incorpora HTML, CSS, JavaScript, HTMX, HLS.js, marca e
os proxies de mídia no mesmo binário.

Resultados principais:

- `/monitor` separado da administração, com câmeras autorizadas, layouts
  1/2/4/6/9/12, maximização, restauração, tela cheia e modo imersivo.
- WebRTC por WHEP e HLS com HLS.js 1.7.4 local; seleção Automático, WebRTC e
  HLS, fallback único e reconexão automática.
- Estatísticas por câmera: resolução, FPS, taxa, perdas/descartes, protocolo e
  RTT em WebRTC.
- Credenciais efêmeras de reprodução vinculadas a usuário, sessão, câmera e
  caminho; o navegador não recebe segredos upstream.
- Revogação de HLS, WebRTC e RTSP, logout, expiração, usuário desativado e
  câmera desativada.
- Privacy Mode básico e política de cache/no-referrer.
- Identidade visual CamDeck no Web e no APP.
- Documentação de uso, segurança e proxy reverso.

O monitoramento foi validado com origens H.264 sintéticas e navegador Chromium.
Câmeras reais do proprietário existem no ambiente, mas não foram usadas como
fixture nem alteradas. Safari, H.265 real, 12 streams simultâneos, NAT/VPN e
muitos espectadores não foram homologados.

## 2. Ambiente

| Item | Resultado |
|---|---|
| Host | container de desenvolvimento; hostname confirmado, valor não versionado |
| Sistema | Ubuntu 26.10, systemd 261, kernel da container |
| CPU/RAM | 2 vCPU, 2 GiB + 1 GiB swap |
| MediaMTX | 1.21.4, ativo e habilitado |
| CamDeck Server | `0.1.0-alpha.2`, ativo e habilitado |
| Banco | SQLite em `/var/lib/camdeck/camdeck.db` |
| Origens de teste | RTSP sintético H.264 1280x720 6 fps, via túnel SSH reverso |
| Navegador | Chromium fornecido pelo ambiente OpenCode |
| Safari | não automatizado; `Allow remote automation` desabilitado |

O hostname efetivo foi confirmado e corresponde ao esperado; o valor não é
versionado. Nenhuma câmera real, Frigate, go2rtc, firewall, network segment, DNS, reverse proxy ou
VPN foi modificada.

## 3. Git

- Branch: `agents/phase-05-web-monitoring`.
- Base: `origin/develop` em `156eee9`, contendo o merge do PR #10 e o HEAD
  aprovado da Fase 04 `168be85`.
- HEAD funcional validado: `a27b4c3` (implementação e documentação da Fase 05).
- A branch foi publicada como `origin/agents/phase-05-web-monitoring`, com
  upstream configurado.
- Pull Request #11 aberto para `develop`, sem merge automático. A URL é
  fornecida no relatório de encerramento e não é versionada.
- O SHA remoto final e o HEAD local correspondente são registrados no relatório
  de encerramento da atividade.
- Nenhum merge, release, imagem ou publicação no GitHub foi realizado.
- Arquivos privados, banco, chave, configuração efetiva, binários e capturas
  com dados reais não foram versionados.

## 4. Funcionalidades entregues

### Monitoramento

- Lista lateral com somente câmeras autorizadas e estado ativo/inativo.
- Layouts 1, 2, 4, 6, 9 e 12; a capacidade limita a seleção.
- Seleção, layout, protocolo e estatísticas persistidos por usuário no
  `localStorage`; nenhuma imagem é persistida.
- Início apenas das câmeras selecionadas e visíveis; em telas pequenas, a
  grade rola e o `IntersectionObserver` inicia os blocos ao aparecerem.
- Maximização individual libera as demais conexões; restaurar recria a grade.
- Fullscreen API com fallback imersivo quando o navegador nega a permissão.
- Indicadores de carregamento, ao vivo e indisponível; reconexão com espera
  exponencial e limite de 30 s entre tentativas.
- Identificação da câmera, protocolo e controles discretos.
- Rodapé com versão, licença Apache-2.0, autor e link do repositório.
- Largura de conteúdo administrativo ampliada para 1366 px, com layout
  responsivo preservado.

### Reprodução

- WebRTC por WHEP com `RTCPeerConnection`, oferta SDP, ICE não trickle e
  reconexão.
- HLS.js 1.7.4 local; HLS nativo somente quando MSE/HLS.js não está disponível.
- Fallback Automático de WebRTC para HLS uma única vez; sem ciclos entre
  protocolos e sem duas conexões no mesmo bloco.
- Estatísticas:
  - resolução real do vídeo;
  - FPS calculado por `requestVideoFrameCallback` ou `getStats`;
  - taxa calculada por bytes de segmentos HLS ou `bytesReceived` WebRTC;
  - quadros descartados e perdas de pacotes;
  - RTT por candidato WebRTC.
- `object-fit: contain` preserva a proporção da origem; barras pretas são
  esperadas quando a câmera difere da célula.

### Identidade visual

- Arquivos originais preservados em `assets/branding/original/`.
- Versões otimizadas para Web, favicon, Apple touch icon, APP e splash.
- Paleta e tipografia centralizadas em CSS e `colors.xml`.
- Logo completa composta por isotipo + wordmark no login, com alturas iguais
  (64 px no desktop, 52 px no mobile).
- Login sem header/menu, card centralizado e subtítulo centralizado.
- Rodapé centralizado no mobile.
- Ícone adaptativo Android, ícones legados, splash e logo interna.
- APK `0.1.0-alpha.2`, versionCode 2, assinatura e applicationId preservados.

## 5. Autenticação e autorização

Fluxo Web:

1. O Server autentica a sessão CamDeck e valida a permissão da câmera.
2. O Server cria uma credencial aleatória `pb_*` com TTL de 2 min, vinculada a
   usuário, hash de sessão, câmera e caminho.
3. O proxy injeta a credencial no MediaMTX por Basic Auth.
4. O callback HTTP do MediaMTX valida segredo, caminho, sessão, usuário e
   permissão.
5. O navegador recebe somente URLs relativas `/media/hls/...` e
   `/media/whep/...`.

O navegador não recebe origem RTSP, usuário/senha upstream, chave-mestra,
senha administrativa do MediaMTX, senha do usuário ou token permanente.

Validações:

- playlist, variante e segmento HLS;
- sinalização WHEP, PATCH e DELETE;
- CSRF no WHEP;
- mesma origem nas escritas;
- caminho de câmera existente e ativo;
- câmera desativada negada;
- acesso cruzado entre câmeras negado.

O cookie HLS do MediaMTX é mantido no servidor e não é exposto ao navegador.
O identificador de sessão WebRTC do MediaMTX é substituído por um identificador
opaco do proxy.

## 6. Revogação por protocolo

| Cenário | Resultado observado |
|---|---|
| Revogação de permissão durante HLS | Playlist/variante/segmento passaram a responder `401`; sessões HLS do MediaMTX encerradas; página voltou ao login. |
| Revogação de permissão durante WebRTC | Sessões WebRTC sintéticas encerradas por `kick`; página voltou ao login; novas sinalizações negadas. |
| Logout durante HLS | Sessões HLS sintéticas encerradas; `kick` executado; requisições seguintes sem sessão. |
| Expiração de sessão durante WebRTC | Sessões WebRTC sintéticas encerradas; página redirecionada para `/login?expired=1`. |
| Câmera desativada durante HLS | Câmera afetada exibiu indisponível e parou; a outra câmera continuou ao vivo; novas requisições da câmera desativada negadas. |
| Usuário desativado | Login negado, sessões apagadas e credenciais de reprodução revogadas; teste unitário de `kick` aprovado. |
| Server parado | Nova autenticação HLS direta no MediaMTX retornou `401`; após reiniciar, voltou a `200`. O shutdown gracioso encerrou as sessões ativas antes de sair. |
| Revogação RTSP | Sessão RTSP criada pelo VLC foi encerrada após remoção de permissão; `rtspsessions` caiu de 1 para 0. |

Limitações:

- mídia já entregue, buffers do navegador e pacotes em voo não podem ser
  recuperados;
- após queda abrupta do Server, uma sessão WebRTC já estabelecida pode
  continuar até `expireAt`, limitado por `CAMDECK_PLAYBACK_SESSION_TTL`
  (5 min). O cliente encerra os players após duas falhas de consulta;
- não se declara revogação imediata integral;
- RTSP foi corrigido para os endpoints oficiais `rtspconns` e `rtspsessions`.

## 7. Privacy Mode

Implementado:

- nenhuma gravação, thumbnail ou persistência intencional de imagens;
- nenhum poster ou frame armazenado;
- `Cache-Control: no-store` em página, API e mídia;
- `Referrer-Policy: no-referrer`;
- players encerrados ao ocultar a aba, sair da página ou fazer logout;
- câmeras não selecionadas não iniciam;
- maximização libera as demais conexões;
- CSP com mídia/worker locais e sem script inline.

Limitações: um navegador não impede screenshots, gravação de tela, extensões
maliciosas, DevTools ou captura pelo sistema operacional. Mídia já entregue e
buffers locais podem permanecer por curto intervalo. DRM não é implementado.

## 8. Testes executados

### Go

| Comando | Resultado |
|---|---|
| `gofmt -w ./cmd ./internal` | sem diferenças pendentes |
| `go vet ./...` | sem achados |
| `go test ./...` | todos os pacotes aprovados |
| `go test -race ./...` | todos os pacotes aprovados |
| `./scripts/build.sh amd64 0.1.0-alpha.2` | build reproduzível |
| `./scripts/build.sh arm64 0.1.0-alpha.2` | build cruzado aprovado |

Cobertura adicionada: credenciais efêmeras, expiração, CSRF WHEP, proxy HLS,
cookie de sessão HLS, reescrita de playlist, bloqueio de caminho, revogação,
usuário desativado, trusted proxies, endpoints de sessão do MediaMTX e
autorização do monitor.

### Navegador

| Teste | Resultado |
|---|---|
| Login, logout e sessão | aprovado |
| Acesso anônimo a `/monitor` | `303` para `/login` |
| Visualizador sem permissão | câmera não acessível e API negada |
| WebRTC 1 câmera | aprovado, H.264 1280x720, estatísticas e RTT |
| HLS 1 câmera | aprovado via HLS.js local |
| Fallback Automático WebRTC -> HLS | aprovado, sem duplicar conexão |
| Grade de 2 câmeras | aprovada |
| Maximizar/restaurar | aprovado; conexões extras liberadas |
| Tela cheia | API negada pelo navegador incorporado; fallback imersivo aprovado |
| Estatísticas | aprovadas em HLS e WebRTC |
| Revogação HLS/WebRTC/RTSP | aprovada no escopo sintético |
| Expiração de sessão | aprovada |
| Câmera desativada | aprovada |
| Server indisponível | `401` para nova autenticação; recuperação após reinício |
| Recursos externos | nenhum CDN ou URL externa de mídia/script |
| Credenciais | nenhuma origem, chave ou senha no HTML, JS ou URL do navegador |

O navegador incorporado negou `requestFullscreen` com
`TypeError: Permissions check failed`; o fallback imersivo foi exercitado e
aprovado. Safari não foi automatizado. A reprodução do APP Android não foi
repetida; o motor não foi alterado.

### Android: divergência da contagem de testes

A primeira versão deste relatório informou 33 testes JVM. A contagem estava
incorreta: 33 é o número histórico da Fase 01E, não o total da suíte após as
Fases 02A e 02B. Não houve regressão.

Verificação executada:

- `1d24add`, `0b48413`, `d05bd05` e `5962b67` são ancestrais de `5be1eb9`.
- Os seis arquivos de teste da Fase 02B continuam presentes e sem alteração
  desde `5962b67`.
- O código Java/Kotlin, o catálogo SQLite, o cadastro, a interface de câmeras e
  o motor de reprodução não tiveram alteração funcional desde `5962b67`.
- A única mudança Android desde a 02B é visual: ícones, splash, cores, tema e
  o `ImageView` do cabeçalho.
- O APK instalado foi conferido no dispositivo: 2.138.331 bytes e SHA-256
  `a72e951529d73b3196188c8337aec47c45d1332896a824cc497e3a5e7d6ef360`.
- Não houve reinstalação nesta revisão. Um build limpo de verificação gerou
  outro APK do mesmo tamanho, mas com SHA-256 diferente
  (`8e07646b...`), comportamento de empacotamento não determinístico do
  Android. O APK instalado e validado continua sendo `a72e9515...`; nenhuma
  mudança funcional foi feita.

Comando executado:

```bash
./gradlew clean :app:testDebugUnitTest --offline --rerun-tasks
```

Resultado dos XML recém-gerados:

| Classe | Testes | Falhas | Erros | Ignorados |
|---|---:|---:|---:|---:|
| `MultiGridLayoutTest` | 3 | 0 | 0 | 0 |
| `PlaybackRecoveryTest` | 11 | 0 | 0 | 0 |
| `RtspSecurityTest` | 10 | 0 | 0 | 0 |
| `RtspUrlTest` | 9 | 0 | 0 | 0 |
| `CameraFormPolicyTest` | 11 | 0 | 0 | 0 |
| `StandaloneModelTest` | 6 | 0 | 0 | 0 |
| **Total** | **50** | **0** | **0** | **0** |

A composição confirma a expectativa: 33 testes anteriores, 6 da Fase 02A e 11
da Fase 02B. Os 50 nós `testcase` foram contados diretamente nos arquivos XML.
A divergência era documental e foi corrigida.

## 9. Build e SHA-256

| Artefato | Tamanho | SHA-256 |
|---|---:|---|
| Server Linux AMD64 | 14.925.986 bytes | `712895cb9040248138fff26cdadc8c36f3fcedace1016e0f08da34699f01691d` |
| Server Linux ARM64 | 14.090.402 bytes | `0978d56c802e6e11820f1f3b9cebfb6d576a2235babef6fceaf5a34a60f06d24` |
| APK release-test | 2.138.331 bytes | `a72e951529d73b3196188c8337aec47c45d1332896a824cc497e3a5e7d6ef360` |

O build AMD64 foi repetido e produziu o mesmo SHA-256. O binário anterior da
Fase 04 tinha 13.897.890 bytes; o incremento é de aproximadamente 1,0 MiB,
principalmente HLS.js (623.915 bytes) e recursos de marca.

## 10. Instalação e estado

- `camdeck-server.service`: ativo e habilitado.
- `mediamtx.service`: ativo e habilitado.
- Server em `127.0.0.1:8080`; Control API em `127.0.0.1:9997`.
- HLS em `127.0.0.1:8888`; WHEP em `127.0.0.1:8889`.
- ICE em `:8189/udp`, com `webrtcAdditionalHosts` da LAN.
- RTSP em `*:8554`.
- MediaMTX com `authMethod: http`, `authInternalUsers: []` e systemd com
  `AF_NETLINK`.
- Banco final: 1 administrador, 2 câmeras reais do proprietário, nenhuma
  câmera sintética e nenhum usuário sintético.
- Fixtures temporárias removidas; token de setup ausente.
- O binário e o banco anteriores foram preservados em
  `/var/backups/camdeck/phase-05/` com permissões restritas.
- Firewall, reverse proxy, DNS, VPN e câmeras reais não foram alterados.

## 11. Consumo observado

Medição curta após a limpeza, sem carga real:

| Processo | Memória atual | Tarefas | CPU acumulada |
|---|---:|---:|---:|
| `camdeck-server` | 23,8 MiB (`MemoryCurrent`); RSS 36,9 MiB | 7 | 0,12 s |
| `mediamtx` | 25,2 MiB (`MemoryCurrent`); RSS 61,1 MiB | 8 | 44,8 s desde o reinício |

O CPU acumulado do MediaMTX inclui os testes de HLS/WebRTC. A medição não
representa 12 espectadores, 4K, H.265, VPN ou produção.

## 12. Mais de 12 câmeras

Estado atual: a lista mostra todas as câmeras autorizadas, mas a grade aceita
no máximo 12 posições. Para exibir uma 13ª câmera, o usuário precisa
desmarcar outra. Não há paginação, decks, rotação automática ou botão de
próxima página.

Avaliação:

- **Paginação por grupos de 12** é a opção recomendada. Mantém a legibilidade
  e o limite de decodificação, inicia somente as câmeras da página visível e
  exige apenas estado de página por usuário. Pode ser implementada na Fase 06
  ou 07 com `localStorage` ou preferência no banco.
- **Layouts de 16/25** não são recomendados sem evidência de desempenho no container
  de 2 vCPU/2 GiB. A carga de decodificação, banda e legibilidade pioram.
- **Painéis/decks independentes** são adequados para Android TV, quiosque ou
  múltiplos monitores, mas pertencem a uma fase posterior.

Não foi implementada paginação nesta fase para preservar o escopo.

Backlog registrado para versões futuras, sem implementação nesta atividade:

- paginação de câmeras conforme a capacidade do layout;
- navegação manual entre páginas;
- rotação opcional de páginas;
- reprodução exclusiva da página visível;
- painéis personalizados;
- Android TV.

## 13. HTTPS, reverse proxy e firewall

Configuração preparada em
[docs/web/REVERSE-PROXY.md](../web/REVERSE-PROXY.md):

- uma única origem HTTPS;
- `CAMDECK_SECURE_COOKIES=true`;
- `CAMDECK_TRUSTED_PROXIES` restrito ao reverse proxy;
- MediaMTX HTTP em loopback;
- headers, timeout, buffering e CSP;
- portas TCP e ICE/UDP;
- limitações de NAT e VPN.

reverse proxy, DNS, firewall e VPN não foram modificados. A homologação HTTPS e a
liberação de portas dependem de aprovação e de uma janela de manutenção.

## 14. Rollback

- **Server:** restaurar `/var/backups/camdeck/phase-05/camdeck-server-pre-final`
  ou o binário da Fase 04, parar o serviço, restaurar o banco e a chave do
  backup e reiniciar. A migração `users.disabled` é aditiva; um binário antigo
  ignora a coluna, mas o rollback deve usar o banco correspondente.
- **MediaMTX:** restaurar `mediamtx.yml.pre-phase05` e a unidade systemd
  anterior; validar e reiniciar. O backup pré-Fase 04 também foi preservado.
- **Configuração:** restaurar `server.env` do backup e reiniciar.
- **APP:** reinstalar o APK anterior se necessário; os dados do app foram
  preservados por `adb install -r`.
- **Web:** remover os arquivos novos do binário exige rollback do Server; não há
  migração destrutiva.
- **Rede:** nenhuma alteração de reverse proxy, DNS, firewall ou VPN foi feita, portanto
  não há rollback de rede nesta atividade.

## 15. Bloqueadores e pendências

Bloqueadores para produção:

- HTTPS/reverse proxy, cookies `Secure`, HSTS e trusted proxies não homologados.
- Câmeras reais, Safari, H.265 real, NAT/VPN, 12 streams e muitos espectadores
  não homologados.
- Auditoria de segurança independente não realizada.
- Revogação de mídia já entregue e buffers locais é limitada por natureza.
- A sessão WebRTC ativa pode sobreviver a uma queda abrupta do Server por até
  `CAMDECK_PLAYBACK_SESSION_TTL` (5 min); o shutdown gracioso revoga, e o
  cliente encerra após duas falhas de consulta.

Pendências não bloqueadoras:

- decidir paginação de mais de 12 câmeras;
- validar Safari e H.265;
- medir 12 câmeras e o consumo do container;
- configurar reverse proxy e firewall;
- manter a licença e a marca;
- Fase 06 (APP gerenciado) não iniciada.

## 15.1 Complemento Alpha.3B (2026-11-28)

O monitor Web recebeu um controle temporário MAIN/SUB nos tiles de layout 1 e
maximizado. Ele usa o `streamRole`/`preferredRole` já existente, exibe o perfil
efetivamente reproduzido (`MAIN ⇄`/`SUB ⇄`), fica oculto no mosaico com várias
câmeras e não é persistido em `localStorage` nem no servidor. A troca reutiliza o
mesmo player/protocolo; WHEP/WebRTC continua preferencial, HLS permanece como
fallback, e as permissões e tokens de reprodução não mudaram. Se o áudio exigir
MAIN temporariamente, o mute retorna ao perfil manual. As estatísticas do tile
foram movidas para o canto superior, sem sobrepor os controles inferiores.

Validação: `node --check monitor.js`, harness local com o CSS/JS reais (layout 1,
layout 2 e maximizado), Go tests/vet/gofmt. Não houve sessão autenticada de
produção nem alteração de backend.

### Paginação, fullscreen e controles (2026-11-28)

O monitor passou a preservar toda a seleção (até 12) e paginar a grade em vez de
truncá-la. `monitor-pagination.js` calcula tamanho de página, quantidade, página
parcial e reposicionamento após mudança de layout; o limite ativo Web é seis
câmeras, inclusive nos layouts 9/12, sem declarar doze reproduções simultâneas.
As setas de 56 px, o indicador `N de M`, o swipe horizontal e as setas de teclado
focadas usam o mesmo modelo. Apenas a página atual mantém players; a troca
encerra WHEP/HLS/vídeo, listeners, timers e áudio anteriores, e o PiP bloqueia
mudanças até terminar. O fullscreen revela a barra, os controles dos tiles e a
paginação por 4 s e os oculta; a bolinha de conexão permanece. A preferência de
indicadores é persistida; página e MAIN/SUB manual não são. Testes de paginação e
swipe rodam em `scripts/ci/check-monitor-pagination.js`.

Não houve homologação integrada autenticada nesta rodada. O harness local cobriu
4 câmeras nos layouts 1/2, páginas parciais, MAIN/SUB, estatísticas e larguras de
360 a 1920 px sem overflow horizontal.

### Homologação integrada no ambiente dev (2026-11-28)

O Server atualizado foi implantado no ambiente de desenvolvimento autorizado e
homologado com sessão autenticada do mantenedor, sem leitura de cookies ou
credenciais pelo agente. WebRTC e HLS, áudio, SUB/MAIN, maximizar/restaurar,
paginação 1↔2, estatísticas, PiP e a página `/logs` (filtros e auto-refresh)
funcionaram. O teste revelou que o probe de áudio ficava preso quando as
estatísticas estavam desligadas; a dependência foi removida com um timer
one-shot e o hotfix `0.1.0-alpha.3.1` foi implantado. Fullscreen API e swipe touch
real não puderam ser acionados pelo navegador de automação e seguem para
confirmação visual manual.

Nos ajustes finais, os chevrons tipográficos foram substituídos por SVG 24x24
centralizados em botões de 56 px com margens de 14 px; o duplo clique no vídeo
foi restaurado (o listener não existia) com duplo toque e guarda de duplicação;
e o checkbox/botão de `/logs` foi agrupado e alinhado em 44 px com rótulo de
13,6 px. O build final `0.1.0-alpha.3.3` foi implantado no ambiente dev.

O review final da Alpha.3B não encontrou bloqueador crítico, alto ou médio no
player Web. Dois itens baixos permanecem registrados: o poll de câmeras trata
`401` como terminal, mas um `403` apenas encerra os players após duas falhas e
continua tentando (sem liberar mídia); e o probe de áudio reavalia a faixa em um
evento `playing` repetido, comportamento anterior a esta branch. O limite de
seis players Web (`WEB_ACTIVE_LIMIT`) é independente do limite Android e as
layouts 9/12 paginam.

## 16. Capturas

Capturas sanitizadas em `artifacts/phase-05/screens/` (diretório ignorado pelo
Git):

- `login-mobile.jpeg`: login sem header, card centralizado, logo e rodapé.
- `monitor-grid-2-mobile.jpeg`: grade sintética de duas câmeras, sem dados
  reais.
- `app-camera-list.png`: APP com ícone, cores e estado vazio.

Nenhuma captura com câmera real, IP privado, domínio interno ou credencial foi
versionada.

## 17. Próxima etapa

A Fase 06 é a integração gerenciada essencial do APP. Não foi iniciada. Com a
aprovação com ressalvas, permanecem para as próximas atividades:

- paginação para mais de 12 câmeras;
- janela para reverse proxy/HTTPS e firewall;
- homologação com câmeras reais e Safari/H.265;
- merge humano do PR da Fase 05 em `develop`;
- início da Fase 06 somente após autorização.

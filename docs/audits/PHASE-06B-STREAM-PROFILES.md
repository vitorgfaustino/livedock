# Fase 06B — MAIN/SUB, áudio, PiP Web e melhorias administrativas

**Data:** 26/11/2026
**Branch:** `agents/phase-06b-stream-profiles`
**Base:** `origin/develop` em `9313e02` (merge do PR #13)
**Ambiente:** container de desenvolvimento, HTTPS/reverse proxy existente, reference Android tablet
**Estado:** funcionalidades essenciais implementadas e validadas; aguardando
revisão. reverse proxy, DNS, firewall, VPN, virtualization host, network controller, Frigate, go2rtc e câmeras
físicas não foram modificados.

## 1. Entregas

### Server e MediaMTX

- Migração aditiva 5 criou `camera_streams` e copiou cada linha legada de
  `sources` para `MAIN`, preservando o caminho `camdeck-<id>`.
- MAIN e SUB têm URL, usuário, senha e estado independentes, cifrados com
  AES-256-GCM e AAD por campo. Pelo menos um stream é obrigatório.
- O reconciler publica `camdeck-<id>` para o stream primário e
  `camdeck-<id>-sub` quando MAIN e SUB coexistem. Ambos usam
  `sourceOnDemand`, `RTSPTransport: tcp` e as mesmas permissões da câmera.
- O callback RTSP, o proxy HLS/WHEP e a API resolvem `-sub` para a mesma
  câmera; credenciais efêmeras, cookies HLS e sessões WHEP são separados por
  caminho. Revogação por câmera atinge os dois.
- O catálogo gerenciado passa a expor `main`/`sub` com caminho e endpoint,
  mantendo `path`/`endpoint` de nível superior para clientes anteriores.
- A API administrativa aceita `main`/`sub` e mantém a forma legada
  `url`/`username`/`password` como alias de MAIN.
- Logout Web limpa sessão e cookie CSRF, revoga a reprodução e redireciona em
  um clique.
- `/logs` é exclusivo de administradores e lê apenas
  `/var/log/camdeck/camdeck-server.log` e
  `/var/log/mediamtx/mediamtx.log`. Filtros: serviço, severidade, período,
  texto e limite; atualização manual e automática. A leitura é limitada a
  4 MiB/5.000 linhas por fonte e 1.000 registros exibidos. Senhas, tokens,
  cookies, chaves, `Authorization: Bearer` e userinfo de URLs são removidos;
  o template escapa o conteúdo.
- O serviço do Server grava seu log com `0600`; o MediaMTX grava com `0640` e
  o serviço do Server recebe o grupo suplementar somente para leitura. O
  logrotate mantém 7 rotações de até 10 MiB por serviço.

### Web

- A grade usa SUB, a maximização usa MAIN e a restauração volta ao SUB; a troca
  libera a conexão anterior.
- Áudio começa mudo, tem botão individual, somente uma câmera ativa por vez,
  volume persistido e indicação `Sem áudio`. Se o WebRTC não entregar áudio
  (AAC) ou o SUB não tiver faixa, o botão oferece `Áudio via HLS` e o player
  troca para o MAIN em HLS, sem transcodificação.
- Picture-in-Picture usa a API nativa. Com a aba oculta sem PiP, os players são
  encerrados; com PiP, somente ele continua. Fechar o PiP encerra a reprodução,
  voltar à aba restaura a grade, e logout/expiração/revogação fecham o PiP.
- O fallback automático WebRTC→HLS agora distingue erro de rede/codec de erro de
  autorização. `401`, `403` e `404` não acionam HLS. O elemento de mídia é
  reiniciado entre protocolos para evitar conexões duplicadas e manifestos
  repetidos.
- O logout foi validado no reverse proxy com um único clique: a sessão e os cookies são
  removidos, a mídia é revogada e `/login` é exibido.

### APP Standalone e gerenciado

- O formulário Standalone cadastra MAIN e SUB independentes, permite remover um
  stream e mantém pelo menos um. A gravação é transacional.
- Câmeras antigas com `SINGLE` continuam funcionando como MAIN.
- Individual usa MAIN; grade usa SUB; maximizar alterna para MAIN; restaurar
  volta ao SUB; câmera com um único stream usa o disponível.
- O APP gerenciado consome `main`/`sub` do catálogo e mantém o campo legado.
- Áudio desativado por padrão, botão por câmera/slot, volume persistido,
  apenas um slot com áudio e indicação `Sem áudio`. Se o SUB não tiver áudio,
  o botão `Áudio MAIN` reinicia o slot no MAIN e ativa o AAC.
- Ícone: o símbolo do foreground adaptativo foi reduzido para cerca de 55% do
  canvas de 108 dp, dentro da zona segura de 66 dp; o ícone legado usa cerca de
  74% sobre o fundo escuro arredondado. Todos os mdpi–xxxhdpi foram regerados.
- `/cameras` ganhou visões Lista e Grade. A Lista tem quatro colunas compactas
  (Câmera, Streams, Estado, Ações), ícone, nome, quantidade de streams e
  indicadores MAIN/SUB de cadastro e disponibilidade. A disponibilidade usa
  somente a Control API, sem abrir conexões. Endpoints MAIN/SUB abrem um diálogo
  com cópia individual, sem credenciais. O menu contextual permite
  Ativar/Desativar e Excluir com confirmação, usa a Popover API, abre sobre a
  interface sem alterar a altura da tabela ou criar scroll interno e ajusta a
  direção conforme a viewport. A Grade usa cartões compactos sem imagens ou
  miniaturas. A Lista é a visualização padrão; a Grade só é usada quando
  selecionada e a escolha persiste após recarregar.
- A funcionalidade de snapshots foi removida integralmente: não há captura,
  botões, armazenamento, imagens, miniaturas ou referências. A limpeza de
  chaves legadas `camdeck.cameras.snapshots.` foi movida para
  `web-init.js`, carregado em todas as páginas Web antes dos componentes.
- A página de logs, o formulário de câmera e a barra de volume receberam ajustes
  de espaçamento, alinhamento inline dos checkboxes no desktop e trilha de
  volume que ocupa toda a largura disponível.

## 2. Migrações e compatibilidade

| Item | Resultado |
|---|---|
| SQLite do Server | Migração 5 aditiva; banco anterior preservado em backup autocontido |
| `sources` legado | Mantido e espelhado a partir do MAIN; rollback para binário anterior continua possível |
| Caminho `camdeck-<id>` | Preservado; MAIN quando existe, SUB quando é o único stream |
| API antiga de câmera | `url`/`username`/`password` continuam aceitos como MAIN |
| Catálogo antigo | `path`/`endpoint` continuam presentes |
| APP Standalone | Schema v1 preservado; `SINGLE` continua legível |
| Credenciais/Keystore | Nomes, aliases, applicationId, namespace, versão e assinatura preservados |

## 3. Testes executados

| Escopo | Comando | Resultado |
|---|---|---|
| Server | `go test ./...` | aprovado |
| Server | `go test -race ./...` | aprovado |
| Server | `go vet ./...` | aprovado |
| Android | `./gradlew testDebugUnitTest` | 57 testes, 0 falhas, 0 erros |
| Android | `./gradlew lintDebug` | 0 erros, 104 avisos |
| Android | `./gradlew assembleRelease` | aprovado |
| Build | `server/scripts/build.sh amd64/arm64` | AMD64 e ARM64 gerados |

Testes novos cobrem migração legada→MAIN, criação MAIN+SUB, caminho `-sub`,
reconciliação e remoção do SUB, autorização de reprodução nos dois caminhos,
revogação por permissão, catálogo de dispositivo com `main`/`sub`, sanitização
de logs, bloqueio de logs para visualizador, logout com limpeza de cookies e a
presença das visões Lista/Grade sem imagens, do diálogo de endpoints e do menu
contextual na página de câmeras.

### Web/reverse proxy

- H264: grade em `camdeck-...-sub`, maximização em `camdeck-...`, retorno ao
  `-sub`; `readyState=4` e `currentTime` avançando.
- H265: HLS fMP4 e WebRTC HEVC com GPU; `readyState=4`.
- Fallback: WHEP bloqueado no navegador; o player abriu HLS, permaneceu ao vivo
  e não repetiu o manifesto em ciclo.
- PiP: entrou, manteve-se com aba oculta simulada, encerrou ao fechar, restaurou
  a grade e fechou no logout.
- Logs: página administrativa com registros dos dois serviços; visualizador
  recebeu `403`; segredos de teste não apareceram.
- Logout: um clique, `/login`, cookies de sessão/CSRF ausentes.
- Áudio Web:
  - HLS AAC sintético: RMS 0,18 no `AnalyserNode`, `readyState=4`.
  - Câmera real 1, MAIN AAC 16 kHz: após `Áudio via HLS`, RMS 0,026 e
    `webkitAudioDecodedByteCount` crescendo.
  - WebRTC PCMU sintético: `inbound-rtp` de áudio com 54.240 bytes, 339 pacotes
    e `totalAudioEnergy` 0,07 após ativar o som.
  - Câmera real 2: faixa AAC reconhecida, mas sem sinal mensurável no teste;
    possivelmente microfone silencioso na origem.
- Vídeo Web: H264/H265 HLS e WebRTC HEVC com GPU; MAIN/SUB e volume no fim da
  trilha (100% = fim exato do controle).
- Lista administrativa: cabeçalhos Câmera/Streams/Estado/Ações; linhas de
  ~51 px no desktop e ~95 px no mobile empilhado; nenhum UUID/caminho completo
  no nome; MAIN/SUB com estados de disponibilidade.
- Endpoints: diálogo com MAIN/SUB, cópia individual confirmada e ausência de
  `@`/credenciais nas URLs.
- Menu contextual: Desativar/Excluir presentes, itens de 34 px alinhados à
  esquerda, padding de 10 px, largura total clicável e Excluir em `--danger`;
  exclusão aponta para a página de confirmação existente.
- Menu na primeira e na última linha: abre sem corte, sem scroll interno e sem
  alterar a altura da tabela; direção ajustada perto das bordas da viewport.
  Testado para baixo na primeira linha e para cima na última, em desktop e
  mobile.
- Teclado: Enter/Espaço abrem; setas, Home e End percorrem os itens; Escape
  fecha e devolve o foco ao gatilho; Tab para fora fecha o menu.
- Larguras: sem overflow horizontal em 1280, 800 e 390 px; o cabeçalho quebra a
  navegação em duas linhas no mobile.
- Visualização: Lista por padrão; Grade apenas após seleção; preferência
  preservada após recarregar e fallback para Lista sem preferência válida.
- Limpeza global: chave legada removida diretamente na página de login, com
  preferências de layout, volume e seleção preservadas.
- Responsividade: tabela mobile sem overflow horizontal (356 px em contêiner de
  358 px), cartões de grade em uma coluna, viewport de layout em 390 px e
  documento sem largura excedente.

### APP release no reference Android tablet

- Catálogo gerenciado sincronizou 2 câmeras.
- Individual usou MAIN; grade usou SUB na câmera com dois streams; maximização
  alternou para MAIN e a restauração voltou ao SUB.
- Standalone foi cadastrado com MAIN+SUB no novo formulário e repetiu os mesmos
  caminhos e transições.
- H264 1280x720 e H265 704x480 tocaram com decoders de hardware, zero drops na
  janela curta.
- Áudio individual: AAC-LC 16 kHz com `c2.android.aac.decoder` e AudioTrack
  ativo em -3,1 dB.
- Áudio na grade: SUB video-only -> `Áudio MAIN` -> AAC 16 kHz; troca de áudio
  entre dois slots silenciou o anterior. G711 μ-law 8 kHz também inicializou
  decoder e AudioTrack.
- Volume: 70% em -3,1 dB; 100% em aproximadamente 0 dB.
- Revogação real encerrou a grade gerenciada e retornou ao estado desconectado.
- Streams sem faixa de áudio exibiram `Sem áudio` desativado; a câmera real 2
  reconheceu AAC, mas não apresentou sinal mensurável no microfone.
- APK instalado in-place; hash do APK instalado confere com o artefato.

## 4. Builds

| Artefato | Tamanho | SHA-256 |
|---|---:|---|
| `camdeck-server-linux-amd64` | 15.016.098 bytes | `0aa1077317985978706782e44167156fe686188874286e050a4060297cbf393b` |
| `camdeck-server-linux-arm64` | 14.155.938 bytes | `c9a789643c037722516ad4e3ca5be574191deef0ae8b8eb044f932809b34e3a1` |
| `app-release.apk` | 1.863.927 bytes | `c794c0e3beb7afd8cb4176cfffc5148e64899346b705f1abb7859f5dddfce29b` |

O APK release-test está abaixo de 5 MiB e preserva a assinatura de teste.

## 5. Implantação e consumo

- Server AMD64 final em `/opt/camdeck/camdeck-server`, hash
  `0aa10773...`; serviços `camdeck-server` e `mediamtx` ativos.
- Banco migrado para a versão 5; usuários e câmeras reais preservados.
- MediaMTX com `hlsVariant: fmp4`, caminhos MAIN/SUB e log em arquivo.
- Diretórios de log com `LogsDirectory`, permissões restritas e logrotate
  validado em modo debug.
- Consumo observado no container (sem soak): Server ~23 MiB RSS e 7 tarefas; MediaMTX
  ~21 MiB RSS e 8 tarefas. Pico do MediaMTX registrado pelo systemd ~41 MiB.
- APK final instalado no reference Android tablet; catálogo Standalone vazio e modo gerenciado
  desconectado ao final da homologação, sem dados temporários.

## 6. Segurança e revogação

- MAIN e SUB não ampliam permissões: ambos resolvem para a câmera e usam a
  mesma checagem de usuário/dispositivo/câmera.
- Logs não aceitam caminho, comando ou argumento do navegador; somente os dois
  arquivos configurados. Conteúdo é sanitizado e escapado.
- O logout invalida a sessão no banco, revoga grants HLS/WHEP e limpa cookies.
- PiP não contorna autenticação: logout, sessão expirada e revogação encerram.
- Fallback não contorna autorização.
- O ícone reduzido evita recorte por máscaras de launcher.
- Nomes reais de câmeras e identificadores abreviados no documento de estado
  Android foram substituídos por `Câmera 1`, `Câmera 2` e `camdeck-<id>` antes
  deste commit.

## 7. Limitações

- WebRTC não transporta AAC; para as câmeras reais, o áudio Web funciona via
  HLS depois do botão `Áudio via HLS`. WebRTC audível foi homologado com PCMU
  sintético. Não há transcodificação.
- A câmera real 2 apresentou faixa AAC sem sinal mensurável; o áudio pode estar
  silencioso na origem. Isso não é um defeito do player.
- A migração do Server foi validada no banco real. Não havia câmera Standalone
  antiga com `role=SINGLE` no reference Android tablet para uma reprodução de regressão dedicada;
  o schema v1 e o caminho de seleção preservam esse valor por inspeção de código
  e pelos testes de modelo.
- Safari/HLS nativo e PiP Safari não foram automatizados.
- A listagem administrativa não possui snapshots, thumbnails ou miniaturas. A
  limpeza de chaves legadas ocorre globalmente em qualquer página Web e preserva
  preferências legítimas. O diálogo de endpoints não inclui credenciais.
- H265 WebRTC depende de GPU/plataforma; sem GPU o navegador pode recusar o
  codec e usar HLS.
- Sem soak prolongado, benchmark de hardware ou 12 streams simultâneos.
- RTSP continua em texto claro; usar LAN/VPN.
- A revogação de sessão em andamento depende do `kick` do MediaMTX.
- O logrotate depende do pacote do sistema; os arquivos de configuração foram
  instalados, mas a rotação real não foi forçada nesta janela curta.

## 8. Rollback

Backups criados antes da 06B:

- `/opt/camdeck/camdeck-server.pre-06b`
- `/var/lib/camdeck/camdeck.db.pre-06b`
- `/etc/mediamtx/mediamtx.yml.pre-06b`
- `/etc/systemd/system/camdeck-server.service.pre-06b`
- `/etc/systemd/system/mediamtx.service.pre-06b`

Procedimento:

```bash
sudo systemctl stop camdeck-server
sudo install -m 0755 /opt/camdeck/camdeck-server.pre-06b /opt/camdeck/camdeck-server
sudo install -m 0644 /etc/systemd/system/camdeck-server.service.pre-06b /etc/systemd/system/camdeck-server.service
sudo install -m 0644 /etc/systemd/system/mediamtx.service.pre-06b /etc/systemd/system/mediamtx.service
sudo install -m 0640 -o root -g mediamtx /etc/mediamtx/mediamtx.yml.pre-06b /etc/mediamtx/mediamtx.yml
sudo systemctl daemon-reload
sudo systemctl restart mediamtx camdeck-server
```

O rollback do banco deve seguir o procedimento WAL/SHM de
`docs/server/INSTALLATION.md`. A migração 5 é aditiva e o binário anterior
continua lendo `sources`; câmeras só com SUB não são reproduzíveis pelo binário
anterior e exigem rollback do banco ou reconfiguração para MAIN.

## 9. Estado Git

Branch `agents/phase-06b-stream-profiles`, a partir de `9313e02`. O commit
final desta atividade está no HEAD da branch. Nenhum merge, push para
`main`/`beta`, GitHub ou GHCR foi realizado.

## 10. Capturas sanitizadas

Nomes de câmeras, identificadores e endpoints reais foram substituídos por
rótulos genéricos antes das capturas. Nenhuma imagem de câmera é exibida.

### Lista desktop

![Lista de câmeras em desktop](assets/phase-06b-cameras-list-desktop.png)

### Grade desktop

![Grade de câmeras em desktop](assets/phase-06b-cameras-grid-desktop.png)

### Diálogo de endpoints

![Diálogo de endpoints RTSP](assets/phase-06b-cameras-endpoints-desktop.png)

### Menu contextual — primeira linha

![Menu de ações aberto abaixo da primeira linha](assets/phase-06b-cameras-menu-desktop.png)

### Menu contextual — última linha

![Menu de ações aberto acima da última linha](assets/phase-06b-cameras-menu-desktop-last.png)

### Menu contextual na grade

![Menu de ações em cartão da grade](assets/phase-06b-cameras-menu-grid-desktop.png)

### Menu contextual mobile

![Menu de ações em mobile](assets/phase-06b-cameras-menu-mobile.png)

### Lista mobile

![Lista de câmeras em mobile](assets/phase-06b-cameras-list-mobile.png)

### Grade mobile

![Grade de câmeras em mobile](assets/phase-06b-cameras-grid-mobile.png)

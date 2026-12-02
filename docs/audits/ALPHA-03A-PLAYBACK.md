# Alpha.3A — reprodução, perfis MAIN/SUB, áudio e recuperação

**Data:** 27/11/2026
**Branch:** `agents/alpha-03a-playback`
**Base:** `develop` `f8f1581` (merge do PR #3 da Fase 07F)
**Status:** **ALPHA.3A — REPRODUÇÃO E RECUPERAÇÃO HOMOLOGADAS, AGUARDANDO
INTEGRAÇÃO** (Standalone físico com fixtures sintéticas; Managed físico e
progressão 10/20/30 min pendentes)

## 1. Escopo executado

Esta atividade implementou exclusivamente a etapa Alpha.3A:

- diagnóstico do comportamento Standalone, Managed, grade, câmera individual,
  MAIN, SUB, áudio, recuperação e ciclo de vida;
- política explícita de perfil desejado, perfil efetivo, fallback temporário e
  áudio;
- recuperação automática por câmera com backoff, limite de frequência,
  retorno ao perfil do modo e cooldown de recuperação;
- classificação de falhas de transporte, autenticação/autorização e
  codec/decoder;
- controles de áudio previsíveis, exclusivos por câmera e com retorno ao
  perfil de vídeo;
- proteção contra callbacks de players antigos;
- retomada controlada após segundo plano, sem reprodução oculta;
- detecção de H.265, aviso de decoder de software e fallback compatível;
- versionamento `0.1.0-alpha.3` / versionCode 3;
- documentação e testes automatizados.

Não foram implementados Alpha.3B (interface, fullscreen, layouts, orientação,
splash e formulários), Alpha.3C (atualização de APKs pelo Server), Alpha.3D
(homologação final) nem qualquer item da Fase 07G/07H.

Restrições preservadas: nenhuma assinatura oficial, nenhum acesso a chaves,
nenhum push, merge, tag ou release, nenhuma alteração de infraestrutura,
câmeras, DNS, firewall, VPN, Runner global, Obsidian ou artefatos oficiais.

## 2. Diagnóstico inicial

### 2.1 Câmera individual

- `MainActivity` recebia uma única origem do catálogo. A lista passava a origem
  "preferida" (MAIN quando habilitada, senão SUB), mas a tela não tinha estado
  de perfil desejado nem fallback em tempo de execução.
- No modo gerenciado, a câmera era resolvida sempre por `mainStream()`, que cai
  silenciosamente para SUB ou para o caminho legado. Não havia como distinguir
  "MAIN desejado" de "SUB efetivamente reproduzido".
- Uma falha de MAIN era retentada indefinidamente no mesmo perfil. MAIN não
  retornava de forma controlada porque não havia fallback nem recuperação.
- `onStop` executava `stopPlayback(userInitiated = true)`, descartando a sessão.
  O retorno ao primeiro plano exigia abrir a câmera novamente.
- O áudio era um único booleano (`audioOn`) misturado ao estado do player. Uma
  troca de perfil ou reconexão podia perder a intenção de áudio sem uma
  mensagem clara.

### 2.2 Grade

- A grade escolhia SUB no início, mas `scheduleReconnect` mutava
  permanentemente `source.session` para o perfil alternativo. Depois de uma
  falha, MAIN podia permanecer para sempre mesmo com SUB novamente disponível.
- O fallback de perfil chamava `start(...)`, que resetava o backoff. Uma falha
  de MAIN seguida de falha de SUB podia reiniciar a progressão em 2 s e abrir
  conexões com frequência maior que a pretendida.
- `audioReturnSession` era limpo por `start()`/`stop()`. Uma reconexão de um
  slot com áudio chamava `mute()` e voltava para SUB, perdendo o áudio; em
  outros caminhos o áudio podia ficar pendente no perfil errado.
- Maximizar/restaurar recriava o player selecionado sem necessidade, zerava
  métricas e podia perder o estado de áudio. A restauração não tinha
  escalonamento, o que concentrava a abertura de 4/6 players.
- `onStop` executava `stopAll()`, que limpava `activeSources`; a grade não
  retomava ao voltar ao primeiro plano.
- O botão `Áudio MAIN` expunha um detalhe técnico de perfil na interface.
- Não havia classificação de falha de codec: erros de decoder e de transporte
  compartilhavam o mesmo caminho de retry.

### 2.3 Causas-raiz

1. **Estado implícito**: o perfil era representado por uma única `RtspSession`
   mutável, sem separar desejo, efetivo e fallback.
2. **Fallback destrutivo**: a troca de perfil sobrescrevia a sessão original;
   não existia marcador de fallback nem condição de retorno.
3. **Ciclo de vida destrutivo**: parar para segundo plano era tratado como
   parada do usuário.
4. **Áudio acoplado ao player**: a intenção de áudio não sobrevivia a uma troca
   de perfil e não distinguia "áudio pedido" de "áudio confirmado".
5. **Falta de token de geração**: callbacks poderiam chegar após a troca de
   player; a identidade do player era verificada apenas em alguns caminhos.
6. **Falhas homogêneas**: autenticação, codec e transporte usavam o mesmo
   retry, contrariando a política de segurança.

## 3. Alterações realizadas

### 3.1 `PlaybackProfilePolicy.kt` (novo)

Máquina de estados pura, sem Android, usada pela tela individual e por cada
slot da grade. Recebe o tempo do chamador e devolve uma `PlaybackDecision`
(`START`, `RESTART`, `FALLBACK`, `KEEP`, `RETRY`, `STOP`) com o perfil alvo, o
estado de áudio, o motivo e uma mensagem para o usuário/log.

Estados explícitos:

| Estado | Significado |
|---|---|
| `preferred` | Perfil do modo atual (MAIN individual, SUB grade) |
| `effective` | Perfil do player atual |
| `fallback` | Perfil não preferido usado temporariamente |
| `audioRequested` | Intenção declarada pelo usuário |
| `audioProfile` | Perfil que confirmou uma faixa de áudio |
| `audioFallback` | Perfil trocado exclusivamente para obter áudio |
| `authFailed`/`unsupported` | Perfis que não devem ser retentados como transporte |

Regras principais:

- grade inicia em SUB; individual inicia em MAIN;
- primeira falha de transporte pode trocar uma vez para o alternativo;
- falhas seguintes usam o backoff existente, alternando perfis quando ambos
  estão indisponíveis;
- após 30 s estáveis em fallback, tenta o perfil preferido;
- se a recuperação falhar, volta imediatamente ao perfil conhecido e bloqueia
  nova tentativa por 5/10/20/30 min;
- autenticação/autorização (401/403), revogação, challenge incompatível e
  bloqueio de destino são terminais: não usam o perfil alternativo como
  fallback. Apenas um 401 gerenciado tenta uma renovação de catálogo; o codec
  ainda pode tentar o alternativo uma vez antes de encerrar;
- áudio na grade: SUB quando tem áudio; MAIN somente quando necessário;
- áudio individual não abandona MAIN apenas por falta de áudio;
- mutar retorna ao perfil preferido somente quando a troca foi feita por áudio;
- um fallback de transporte não é descartado por mute e é recuperado após
  estabilidade;
- a recuperação de perfil não interrompe áudio ativo: ela ocorre após o áudio
  ser desativado, falhar ou o player ser encerrado.

### 3.2 `PlaybackDiagnostics.kt` (novo)

- `CallbackGate`: token por instância de player. Um callback de player antigo é
  ignorado depois de release, troca de perfil ou nova conexão.
- `playbackFailureKind`: separa falhas de decoder/formato (`UNSUPPORTED`) de
  falhas de rede/IO (`TRANSIENT`).
- `isHevcCodec`: identifica `hvc1`, `hev1` e `hvc3`.
- `hasCodecException`: procura `MediaCodec.CodecException` na cadeia de causas.
- `reconnectSlotSpreadMs`: espalha tentativas da grade em 0–1.500 ms por slot.

### 3.3 `MainActivity.kt`

- Resolve MAIN e SUB do catálogo Standalone e do catálogo gerenciado; remove a
  dependência de `mainStream()` para decidir o perfil.
- Deduplica MAIN/SUB quando apontam para o mesmo endpoint e credencial.
- Usa `PlaybackProfilePolicy` em modo `INDIVIDUAL`.
- Trata `onTracksChanged`, `onPlayerError`, `ENDED` e watchdog pela política.
- Diferencia autenticação de transporte e codec.
- Uma falha RTSP de credencial gerenciada dispara **uma** sincronização do
  catálogo para renovar a credencial; a próxima falha encerra com mensagem.
- `onStop` libera o decoder e mantém a intenção de reprodução; `onResume`
  recarrega catálogo/credenciais e retoma. Nada reproduz em segundo plano.
- O carregamento inicial de catálogo/Managed define `userStopped=false` antes da
  primeira leitura, para que o guard de revogação não descarte a abertura
  legítima. Esse defeito foi encontrado e corrigido durante o teste físico.
- Botões de áudio usam texto compreensível e `contentDescription`
  "Habilitar áudio"/"Desabilitar áudio"; "Sem áudio" quando não há faixa.
- Logs incluem perfil, causa, decoder, codec e primeiro frame.
- `APP_VERSION` atualizado para `0.1.0-alpha.3`.

### 3.4 `MultiActivity.kt`

- Cada slot tem sua própria `PlaybackProfilePolicy`, mantendo independência
  entre câmeras.
- `GridSource` guarda MAIN e SUB imutáveis; a sessão efetiva pertence à
  política, não ao objeto compartilhado.
- Áudio exclusivo por slot; o botão técnico "Áudio MAIN" foi removido da UI.
- Maximizar muda o slot para `INDIVIDUAL`; restaurar volta para `GRID`.
- Liberação de players em segundo plano preserva `desiredSources`; retorno
  recarrega catálogo/credenciais e recompõe a grade.
- Restauração usa o mesmo escalonamento de 700 ms da abertura inicial.
- Token por player em listeners e analytics; callbacks antigos não iniciam
  players nem alteram áudio.
- Revogação/remoção removem somente o slot afetado; sessão gerenciada perdida
  encerra a grade.
- Falha RTSP gerenciada tenta uma renovação de catálogo antes de encerrar.
- Overlay mostra perfil (`MAIN`/`SUB`), estado, decoder, resolução, FPS e
  reconexões.

### 3.5 `PlaybackRecovery.kt`

- Mantém 2/4/8/16/30 s e o reset após 30 s estáveis.
- Adiciona spread determinístico por slot (até 1.500 ms) para a grade.
- Nenhuma mudança nos limites de watchdog (2 s, 10 s, 15 s, 30 s).

### 3.6 `RtspSession.kt`

- `sameSource()` para não tratar MAIN e SUB idênticos como perfis distintos.

### 3.7 Versionamento

- `versionName = 0.1.0-alpha.3`
- `versionCode = 3`
- `applicationId = app.livedock.android`
- debug `app.livedock.android.debug`, label `LiveDock Dev`
- `ManagedRepository.APP_VERSION = 0.1.0-alpha.3`
- `ci/critical-dependencies.json` atualizado

## 4. Política MAIN/SUB final

| Situação | Perfil desejado | Fallback permitido | Retorno |
|---|---|---|---|
| Individual, MAIN disponível | MAIN | SUB em falha de transporte/codec | MAIN após 30 s estável, com cooldown |
| Individual, somente SUB | SUB | nenhum | — |
| Grade, SUB disponível | SUB | MAIN em falha de transporte/codec | SUB após 30 s estável, com cooldown |
| Grade, somente MAIN | MAIN | nenhum | — |
| Grade com áudio e SUB com faixa | SUB | — | — |
| Grade com áudio e SUB sem faixa | MAIN temporário | áudio é a justificativa | SUB ao mutar |
| Falha de autenticação (401) | não retenta o mesmo perfil | nenhum; 401 gerenciado renova o catálogo uma vez | encerra com mensagem se persistir |
| Autorização (403), challenge ou destino bloqueado | não retenta | nenhum | encerra com mensagem |
| Revogação/usuário desativado/permissão removida | não confirma nova sessão | nenhum | encerra e bloqueia recargas |
| Codec/decoder incompatível | não retenta o mesmo perfil | alternativo uma vez | encerra com mensagem |

O perfil desejado nunca é substituído permanentemente por um fallback. O retorno
é automático após estabilidade e é limitado por cooldown para não criar oscilação.

### 4.1 Autenticação e autorização

A revisão separa explicitamente:

| Situação | Tratamento no cliente |
|---|---|
| Credencial expirada (401 gerenciado) | uma sincronização de catálogo para renovar a credencial; nova tentativa; se persistir, terminal |
| Credencial rejeitada (401 standalone) | terminal; nenhuma troca para o perfil alternativo |
| Autorização específica do stream (403) | terminal; nenhuma troca de perfil e nenhuma renovação de catálogo |
| Desafio RTSP incompatível | terminal de autenticação; sem fallback |
| Destino/resposta bloqueados pela política | terminal de autorização; sem fallback |
| Revogação do dispositivo (`device_revoked`) | sessão limpa e reprodução encerrada imediatamente; recargas bloqueadas |
| Revogação/desativação do usuário (`user_disabled`, `unauthorized`) | sessão limpa e reprodução encerrada; sem fallback |
| Remoção de permissão/desativação da câmera | catálogo deixa de autorizar; slot/câmera encerrado; sem fallback |
| Falha temporária de autenticação (timeout/5xx do serviço) | classificada como transporte, não como 401/403; usa backoff |

Um 401/403 nunca é convertido em fallback MAIN/SUB. A única renovação
automática é a de credencial gerenciada legítima, limitada a uma tentativa por
período estável. Revogação confirmada pelo servidor marca a sessão como
encerrada; cargas em voo são descartadas por geração/`userStopped`, e nenhum
watchdog ou callback antigo pode reiniciar um player.

## 5. Recuperação

| Evento | Comportamento |
|---|---|
| Queda de Wi-Fi/VPN | cada slot falha isoladamente; backoff 2/4/8/16/30 s; callbacks pendentes cancelados |
| Server indisponível temporariamente | sessão RTSP autorizada continua; catálogo usa cache; sem logout por erro transitório |
| RTSP interrompido | release imediato, overlay de reconexão, retry no perfil do modo |
| MediaMTX reiniciado | nova sessão no perfil desejado; fallback temporário se necessário |
| Câmera indisponível | um slot não interrompe os demais; câmeras saudáveis não reconectam |
| Retorno ao primeiro plano | players foram liberados; catálogo/credenciais recarregados; grade recomposta com stagger |
| Maximizar/restaurar | perfil do modo muda; players não selecionados são liberados e recriados com stagger |
| Autenticação (401)/autorização (403)/revogação | sem retry de transporte e sem fallback MAIN/SUB; 401 gerenciado renova uma vez; revogação confirmada bloqueia recargas |
| Codec/decoder | alternativo uma vez; mensagem clara; sem loop |

Frequência: no máximo uma reconexão pendente por slot; backoff máximo de 30 s;
spread de até 1.5 s na grade; recuperação de perfil após 30 s estáveis e cooldown
de 5 min (dobrando até 30 min).

## 6. Áudio

- Desativado por padrão em toda nova sessão.
- Um único slot com áudio ativo por vez; habilitar outro silencia o anterior.
- Grade: permanece em SUB quando há faixa; troca para MAIN somente quando
  necessário; mute retorna a SUB quando a troca foi por áudio.
- Individual: MAIN é preservado; se MAIN não tem áudio, o botão indica
  "Sem áudio" em vez de trocar o vídeo para SUB.
- Falha temporária do perfil de áudio: até 2 tentativas no perfil de áudio;
  depois silencia e retorna ao perfil de vídeo.
- Parar, sair da grade, ir para segundo plano, maximizar outro slot ou revogar
  libera o player e não deixa áudio residual.
- Descrições acessíveis: "Habilitar áudio", "Desabilitar áudio" e "Este stream
  não expõe áudio compatível".

## 7. H.265

O motor continua em Media3 1.8.0. A limitação histórica de H.265 individual
foi causada pelo tratamento de RTP Aggregation Packets no Media3 1.4.1 e foi
corrigida na atualização para 1.8.0 (Fase 06A). Esta atividade:

- identifica o codec pelo `Format.codecs` (`hvc1`/`hev1`/`hvc3`);
- registra a inicialização do decoder, o primeiro frame e o perfil;
- detecta decoder de software e emite aviso, sem bloquear silenciosamente;
- classifica falhas de `DECODER_INIT_FAILED`, formato não suportado e codec
  exception como `UNSUPPORTED`;
- tenta o perfil alternativo uma vez; sem alternativa, encerra com mensagem
  compreensível;
- libera o decoder ao trocar de perfil, maximizar/restaurar, parar ou sair;
- preserva os testes H.264 existentes.

Não foi adicionada decodificação por software própria, FFmpeg ou
transcodificação. Não há promessa de suporte universal a H.265: Main10,
câmeras reais e relays continuam dependentes de evidência física.

## 8. Testes executados

Ambiente: macOS, JDK 17.0.21.1 (Homebrew), Gradle Wrapper 8.7, Android SDK
Platform 35 e Build-Tools 35.0.0.

### 8.1 JVM

```bash
cd android
./gradlew :app:testDebugUnitTest --offline
```

Resultado: **103 testes, 0 falhas, 0 erros, 0 ignorados**.

Suítes relevantes:

| Suíte | Casos | Cobertura |
|---|---:|---|
| `PlaybackProfilePolicyTest` | 26 | MAIN/SUB, fallback, recuperação, cooldown, áudio, autenticação, codec, modo, concorrência e isolamento entre slots |
| `PlaybackDiagnosticsTest` | 6 | token de callbacks, classificação de falhas, H.265, spread de reconexão |
| `RtspSecurityTest` | 11 | 401/403 distintos, autenticação/autorização terminal, destino bloqueado e credenciais |

Casos específicos incluem: SUB→MAIN por áudio; MAIN→SUB ao mutar; fallback de
SUB; recuperação de SUB; individual priorizando MAIN; reconexão preservando o
perfil desejado; alternância grade/individual; áudio concorrente com
recuperação; callbacks antigos; falha isolada de um slot; sessão autenticada
terminal; ausência de perfil disponível.

### 8.2 Lint e builds

```bash
./gradlew :app:lintDebug --offline
./gradlew :app:assembleDebug --offline
./gradlew :app:assembleRelease --offline
```

| Item | Resultado |
|---|---|
| Lint | 0 erros, 102 avisos |
| Debug | sucesso |
| Release não assinado | sucesso |
| Identidade | `check-android-identity.sh` OK |

Artefatos locais (não versionados, não oficiais):

| Artefato | Bytes | SHA-256 |
|---|---:|---|
| debug `app-debug.apk` | 14.551.746 | `10d6c1b03138961caf999de63d5e1a46c902cb18d8638c4bed65e66c8f879eb3` |
| release não assinado | 1.843.724 | `1c53f1926647d35dd0a14de40ec11f03315c7a99b557fdd5cae29f57cb8aca98` |

O release é **não assinado** por desenho. Nenhuma chave, Keystore ou assinatura
oficial foi acessada. Os artefatos oficiais Alpha.1 e Alpha.2 não foram
alterados.

### 8.3 Servidor, Go e repositório

| Verificação | Resultado |
|---|---|
| `GOTOOLCHAIN=go1.26.11 go test ./...` | PASS |
| `GOTOOLCHAIN=go1.26.11 go vet ./...` | PASS |
| `gofmt -l .` | sem saída |
| `GOTOOLCHAIN=go1.26.11 scripts/ci/check-dependencies.sh` | PASS; `No vulnerabilities found` |
| `scripts/ci/check-context.sh ci` | PASS |
| `scripts/ci/check-scripts.sh` | PASS (shellcheck/actionlint ausentes) |
| `scripts/ci/check-workflows.sh` | PASS (5 arquivos) |
| `scripts/ci/check-release-policy.sh` | PASS; Alpha.1 e pin preservados |
| `scripts/ci/check-tool-versions.sh` | PASS |
| Gitleaks 8.30.1 | 0 vazamentos |
| `check-android-identity.sh` | PASS; versão 3, labels corretos, release unsigned |

**Divergência do Go local.** O `go` do Homebrew era 1.26.3, enquanto
`ci/tool-versions.env` fixa 1.26.11. O script `check-dependencies.sh` forçava
`GOTOOLCHAIN=local`, então o govulncheck usava a instalação desatualizada e
relatava 23 avisos de stdlib. O pin do projeto não foi alterado. O script passou
a respeitar um `GOTOOLCHAIN` fornecido pelo chamador; a execução correta foi:

```bash
GOTOOLCHAIN=go1.26.11 scripts/ci/check-dependencies.sh
```

O Go baixou o toolchain fixado para o cache de módulos, sem instalação global e
sem alterar o macOS. Resultado: `No vulnerabilities found`.

### 8.4 Testes físicos

Autorização: o mantenedor autorizou instalar e executar o APK debug no tablet
`P80T_EEA` (Android 12), package `app.livedock.android.debug`. O package oficial
`app.livedock.android` (Alpha.2, versionCode 2) não foi desinstalado, atualizado,
limpo ou teve dados acessados. A verificação antes/depois manteve
`versionCode=2`, `versionName=0.1.0-alpha.2`, `firstInstallTime` e
`lastUpdateTime` originais.

Ambiente: fontes sintéticas locais e reversíveis. MediaMTX 1.21.4 (imagem armazenada
do projeto) em loopback, publicação FFmpeg no container `camdeck-audio-ffmpeg`
(6.1.2), fixture HEVC Annex B do próprio projeto e `adb reverse` com portas de
dispositivo/host distintas. Nenhuma câmera real, configuração de câmera,
produção, DNS, firewall, VPN ou serviço compartilhado foi alterado. O
`livedock` de produção não foi acessado; o `livedock-dev` não foi modificado.

| Cenário | Resultado | Evidência |
|---|---|---|
| H.264 individual MAIN | PASS | `c2.allwinner.avc.decoder`, 640x360, primeiro frame 1.900 ms, 0 drops, AAC 48 kHz mono |
| H.264 grade SUB (1 câmera) | PASS | `c2.allwinner.avc.decoder`, primeiro frame 1.346 ms, 0 drops |
| H.264 grade SUB (2 câmeras) | PASS | primeiros frames 1.770/2.435 ms, 0 drops |
| Grade 4 câmeras (3x H.264 + 1x H.265) | PASS | primeiros frames 1.260/1.365/1.805/2.866 ms, 0 drops em ~60 s |
| H.265 individual MAIN | PASS com fixture do projeto | Annex B 1280x720, `c2.allwinner.hevc.decoder`, primeiro frame 927 ms, 0 drops |
| H.265 grade SUB | PASS com fixture do projeto | Annex B 1280x720, primeiro frame 852 ms, 0 drops |
| H.265 via relay MediaMTX | NÃO USADO PARA JULGAR O APP | o decoder FFmpeg do host perdeu referências POC no relay x265; a fixture Annex B do projeto foi usada, como na Fase 01D |
| Áudio individual | PASS | AAC-LC 48 kHz mono, AudioTrack ativo a -3,1 dB; mute para -inf |
| Áudio exclusivo na grade | PASS | ao ativar C2, C1 ficou em -inf; somente um AudioTrack audible |
| SUB com áudio compatível | PASS | áudio ativo no SUB sem trocar para MAIN |
| SUB→MAIN por áudio | PASS | SUB video-only → MAIN H.264+AAC, primeiro frame 1.710 ms |
| MAIN→SUB ao desativar áudio | PASS | retorno ao SUB, primeiro frame 1.010 ms |
| Maximizar/restaurar | PASS | MAIN H.264 ↔ SUB H.265; primeiros frames 2.251/860 ms |
| Perda e recuperação (H.265) | PASS | fixture parada/religada; reconexão e primeiro frame 873 ms |
| Queda de MAIN, fallback SUB | PASS | MAIN encerrado; fallback SUB em ~2 s, primeiro frame 558–1.818 ms |
| Recuperação ao perfil preferencial | PASS | após 30 s estável em MAIN, retorno ao SUB em 1.404 ms |
| Cooldown 5 min | PASS | tentativa de recuperação falhou; `mantendo SUB por 5 min`; nova tentativa ocorreu exatamente após 5 min e recuperou MAIN em 1.118 ms |
| Autenticação 401 (senha errada) | PASS | mensagem "Credencial rejeitada ou expirada"; nenhuma tentativa de SUB, nenhum retry após 25 s |
| Autorização 403 (servidor RTSP de teste) | PASS | mensagem "Acesso negado a este stream"; nenhuma troca de perfil, nenhuma renovação |
| Falha isolada de câmera | PASS | C1 continuou renderizando enquanto C2 falhou e voltou |
| Segundo plano e retorno | PASS | players/decoders liberados; grade recarregada com primeiros frames 852/1.383 ms |
| Fechar a grade | PASS | `Todos os players foram liberados`; nenhum AudioTrack restante |
| Privacy Mode / FLAG_SECURE | PASS | janela com `fl=... SECURE`; `screencap` retornou 0 bytes |
| Managed mode físico | BLOQUEADO | login manual do mantenedor não foi realizado; dados do app oficial não foram acessados |

Observações:

- O relay H.265 do MediaMTX produziu erro de referência no decoder FFmpeg
  independente do host; a limitação é da fixture/relay, não foi atribuída ao
  app. O fixture Annex B do projeto (VPS/SPS/PPS no SDP e em banda) foi validado
  antes e reproduziu H.265 em hardware.
- O cooldown de 5 min foi confirmado até a expiração: o retorno ao MAIN ocorreu
  após o bloqueio e o primeiro frame levou 1.118 ms. A progressão 10/20/30 min
  não foi aguardada e fica para a Alpha.3D.
- O 401 físico foi produzido com credencial errada no MediaMTX; o app recebeu
  dois DESCRIBE 401 na mesma sessão RTSP, exibiu a mensagem terminal e não tentou
  o SUB. O 403 físico foi produzido por um servidor RTSP local que responde
  403 ao DESCRIBE; o app exibiu a mensagem de acesso negado e não trocou de
  perfil nem renovou o catálogo.
- O managed mode depende de autenticação; a sessão do app oficial não foi lida
  nem reutilizada. O teste físico dessa parte ficou bloqueado.

Classificação: cenários Standalone executados com fixtures sintéticas;
H.264/H.265/áudio/recuperação/lifecycle/Privacy com evidência de dispositivo;
Managed físico e a progressão de cooldown 10/20/30 min permanecem pendentes.

## 9. Recursos

Medições iniciais em janelas curtas (debug, fontes sintéticas, 6 FPS, tela
1280x800, sem soak térmico). Cada amostra é uma leitura de `top`, `dumpsys
meminfo`, `ps -T` e `ss`; PSS inclui as Activities do processo debug.

| Cenário | CPU (1 núcleo) | PSS | RSS | Threads | Conexões | Drops | 1º frame |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1 câmera grade SUB H.264 | 13,7–21,4% | 53,1–55,3 MiB | 160,4–162,5 MiB | 37 | 1 | 0 | 1.346 ms |
| 2 câmeras grade SUB H.264 | 61,2–71,4% | 57,1–57,9 MiB | 165,8–166,7 MiB | 52 | 2 | 0 | 1.770/2.435 ms |
| 4 câmeras grade (3x H.264 + 1x H.265) | 89,6–106% | 61,8–64,4 MiB | 170,9–173,9 MiB | 70 | 4 | 0 | 1.260/1.365/1.805/2.866 ms |
| 1 câmera individual H.264 | 13,7–14,2% | 59,2–60,2 MiB | 166,7 MiB | 41 | 1 | 0 | 1.900 ms |
| H.265 individual fixture | não amostrado em separado | — | — | — | — | 0 | 927 ms |
| H.265 grade SUB fixture | incluído no cenário de 4 câmeras | — | — | — | — | 0 | 852 ms |

Os valores de CPU da grade de 4 câmeras incluem H.265 720p e são de uma janela
curta; não são comparáveis diretamente aos 51,84% históricos de 4x720p6 H.264
em soak de 30 min. A memória cresce com Activities, buffers e decoders; não
houve platô nem soak. Não foram medidas temperatura, bateria ou throttling nesta
rodada.

Linha de base histórica para Alpha.3D em
[PERFORMANCE.md](../android/PERFORMANCE.md) e
[PLAYBACK-VALIDATION.md](../android/PLAYBACK-VALIDATION.md):

| Cenário histórico | CPU média (1 núcleo) | PSS | Temp. máx. | Resultado |
|---|---:|---:|---:|---|
| 1x 720p6 | 18,53% | 24,2 MiB | 47,8 °C | funcional |
| 2x 720p6 | 27,17% | 25,0 MiB | 48,9 °C | validado |
| 4x 720p6 | 51,84% (30 min) | 30,9→36,1 MiB | 66,1 °C | validado com ressalva |
| 6x 360p6 | 60,31% (30 min) | 31,1→44,5 MiB | 67,3 °C | funcional, não contínuo |

Propriedades estáticas verificáveis no código:

- no máximo 1 player e 1 decoder de vídeo por slot;
- grade limitada a 6 slots; 1 player na tela individual;
- troca de perfil sempre libera o player anterior antes de criar o próximo;
- maximizar libera todos os players não selecionados;
- segundo plano, Parar, Voltar e `onDestroy` liberam players e callbacks;
- não há serviço, reprodução oculta, analytics ou telemetria;
- o spread de reconexão reduz a abertura simultânea de sessões RTSP.

Comparação de tamanho do release não assinado: o candidato Alpha.2 preservado
tem 1.827.332 bytes e o build Alpha.3 tem 1.843.724 bytes (+16.392 bytes,
+0,90%). A diferença inclui a nova máquina de estados, diagnósticos e textos; não
é evidência de consumo em execução e não foi usada para declarar regressão.

## 10. Riscos e limitações residuais

- **Managed mode físico:** bloqueado pela ausência de login manual autorizado;
  a política de revogação foi coberta por JVM e pelo código de sessão, mas não
  por uma sessão real no `livedock-dev`.
- **H.265:** validado com o fixture Annex B do projeto. O relay MediaMTX de um
  x265 sintético produziu perda de referências no decoder independente do host;
  câmera real, Main10 e relay continuam sem homologação. O decoder de software
  é apenas registrado, não bloqueado.
- **Cooldown:** o ciclo de 5 min foi confirmado até a recuperação; a progressão
  10/20/30 min fica para a Alpha.3D.
- A recuperação de perfil após 30 s estáveis pode causar uma breve interrupção
  quando o perfil preferido ainda está indisponível; o cooldown limita a
  frequência.
- Áudio AAC/G.711 depende do decoder da plataforma; não há transcodificação.
  Foco de áudio do Android não foi homologado nesta rodada.
- A grade retorna ao mosaico completo após segundo plano; o estado maximizado
  não é restaurado nesta etapa (Alpha.3B).
- RTSP continua em claro; RTSPS permanece bloqueado.
- Quatro câmeras foram medidas em janela curta; soaks, 6 câmeras, temperatura,
  bateria e throttling pertencem à Alpha.3D.
- Não há testes instrumentados de ciclo de vida, superfície ou codec; a
  evidência física é de fixtures sintéticas.

## 11. Arquivos modificados

- `android/app/build.gradle.kts`
- `android/app/src/main/java/app/livedock/android/MainActivity.kt`
- `android/app/src/main/java/app/livedock/android/MultiActivity.kt`
- `android/app/src/main/java/app/livedock/android/PlaybackRecovery.kt`
- `android/app/src/main/java/app/livedock/android/RtspSession.kt`
- `android/app/src/main/java/app/livedock/android/PlaybackProfilePolicy.kt` (novo)
- `android/app/src/main/java/app/livedock/android/PlaybackDiagnostics.kt` (novo)
- `android/app/src/main/java/app/livedock/android/managed/ManagedRepository.kt`
- `android/app/src/main/java/app/livedock/android/managed/ManagedModels.kt`
- `android/app/src/main/java/app/livedock/android/managed/ManagedAuthPolicy.kt`
- `android/app/src/main/res/values/strings.xml`
- `android/app/src/test/java/app/livedock/android/PlaybackProfilePolicyTest.kt` (novo)
- `android/app/src/test/java/app/livedock/android/PlaybackDiagnosticsTest.kt` (novo)
- `android/app/src/test/java/app/livedock/android/RtspSecurityTest.kt`
- `android/app/src/test/java/app/livedock/android/managed/ManagedAuthPolicyTest.kt`
- `ci/critical-dependencies.json`
- `scripts/ci/check-dependencies.sh`
- `CHANGELOG.md`, `ROADMAP.md`, `AI-START.md`
- `README.md`, `README.pt-BR.md`
- `docs/android/CURRENT-STATUS.md`, `PLAYBACK-RECOVERY.md`,
  `PLAYBACK-VALIDATION.md`, `TESTING.md`, `USAGE.md`
- `docs/architecture/decisions/ADR-0002-PLAYBACK-PROFILE-POLICY.md` (novo)
- `docs/audits/ALPHA-03A-PLAYBACK.md` (este relatório)

## 12. Rollback

1. `git switch agents/alpha-03a-playback`
2. Reverter os commits locais, preservando histórico:
   `git revert <review-commit> 5527d0f d4b39ba` (do mais recente para o mais
   antigo) ou, antes de qualquer commit, `git restore` dos arquivos.
3. Reexecutar `:app:testDebugUnitTest`, `:app:lintDebug` e
   `:app:assembleDebug`.
4. Reinstalar o APK anterior somente com autorização; o APK oficial Alpha.2
   instalado no tablet não foi alterado. O package debug pode ser removido ou
   ter os dados limpos sem afetar o package oficial.
5. Nenhum dado de câmera, credencial, Keystore, banco ou infraestrutura de
   produção foi migrado; os fixtures, containers e `adb reverse` desta
   homologação eram locais e reversíveis. Não há rollback de dados.

## 13. Próximas etapas Alpha.3

- **Alpha.3B:** interface Android, fullscreen, layouts, orientação, splash e
  formulários; restaurar o estado maximizado após segundo plano, se aprovado;
  revisar a apresentação visual da grade e dos controles de áudio.
- **Alpha.3C:** atualização de APKs pelo LiveDock Server, com manifesto,
  verificação de assinatura, backup, healthcheck e rollback; não iniciada.
- **Alpha.3D:** desempenho, estabilidade, regressão e homologação final;
  repetir H.264/H.265, MAIN/SUB, áudio, ciclo de vida, Wi-Fi/VPN, MediaMTX,
  revogação e soaks; medir CPU, PSS, threads, conexões, decoders e retries.
- **Alpha.3E:** instalação, atualização e rollback do Server, com arquivo local,
  Gitea Releases autenticado e futura compatibilidade com GitHub Releases.
- **Alpha.3F:** homologação final e produção interna.
- Fases 07G/07H permanecem não iniciadas.

## 14. Estado final

- Branch local: `agents/alpha-03a-playback`
- Base: `f8f1581`
- Commit de implementação: `d4b39ba`
- Commit documental inicial: `5527d0f`
- Revisão de segurança/homologação física: commit imediatamente posterior a
  `5527d0f`; consulte `git log -1` para o hash exato do HEAD
- Push/merge/tag/release: não realizados
- Artefatos oficiais: preservados
- Testes JVM: 103/103
- Lint: 0 erros
- Builds: debug e release não assinado
- Go 1.26.11: testes, vet e govulncheck sem vulnerabilidades
- Testes físicos: executados no package debug autorizado com fixtures sintéticas
- Managed físico: bloqueado; progressão de cooldown 10/20/30 min: pendente
- Status: **ALPHA.3A — REPRODUÇÃO E RECUPERAÇÃO HOMOLOGADAS, AGUARDANDO
  INTEGRAÇÃO**

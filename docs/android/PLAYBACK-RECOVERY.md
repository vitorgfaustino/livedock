# LiveDock APP: Watchdog e recuperação de reprodução

**Última verificação:** Alpha.3A, 27/11/2026; regras de watchdog preservadas da
Fase 01B/01D e Media3 1.8.0.
**Artefato de referência:** árvore `0.1.0-alpha.3`, versionCode 3 (candidato de
desenvolvimento não assinado; APK não publicado).
**Estado:** Alpha.3A implementada, aguardando revisão e homologação física.
**Escopo:** reprodução RTSP H.264/H.265 pelo AndroidX Media3 1.8.0, tela
individual e grade, modos Standalone e Managed.

Este documento descreve o comportamento implementado. Ele não substitui a
homologação de desempenho nem a homologação física. Medições históricas de uma
sessão não são garantia de comportamento em todas as redes e câmeras.

## Alpha.3A: política de perfis e recuperação limitada

A Alpha.3A substituiu a sessão única mutável por uma máquina de estados pura
(`PlaybackProfilePolicy`) compartilhada pela tela individual e por cada slot da
grade. O estado agora distingue:

- perfil desejado pelo modo (MAIN individual, SUB grade);
- perfil manual temporário da visualização atual;
- perfil efetivamente reproduzido;
- fallback temporário;
- intenção de áudio e perfil que confirmou áudio.

Regras efetivas:

| Evento | Comportamento |
|---|---|
| Falha de transporte no perfil desejado | troca imediata para o alternativo uma vez; depois backoff 2/4/8/16/30 s |
| Falha dos dois perfis | tentativas alternadas com backoff; nenhuma sessão simultânea |
| 30 s estáveis em fallback | tenta o perfil do modo |
| Falha da recuperação | volta imediatamente ao fallback conhecido; bloqueia nova tentativa por 5/10/20/30 min |
| Autenticação (401)/autorização (403) | não retenta como transporte e não usa o perfil alternativo; 401 gerenciado renova o catálogo uma vez; 403 é terminal |
| Revogação/usuário desativado/permissão removida | encerra imediatamente; recargas em voo são descartadas; sem fallback |
| Codec/decoder incompatível | alternativo uma vez; encerra com mensagem |
| Áudio na grade | permanece em SUB com faixa; MAIN somente se necessário; mute retorna a SUB quando a troca foi por áudio |
| Áudio individual | não troca MAIN por SUB apenas por áudio |
| Segundo plano | libera players/decoders; retoma ao voltar, mediante recarga do catálogo/credenciais |
| Maximizar | seleciona modo individual (MAIN); libera os demais players |
| Restaurar | volta ao modo grade (SUB); recria os demais com stagger de 700 ms |
| MAIN/SUB manual | temporário na visualização de uma câmera; efetivo é exibido; nova câmera/página, maximizar/restaurar ou sair limpa a escolha |
| Áudio com SUB manual | se o SUB não tiver faixa, MAIN pode ser temporário; ao silenciar, retorna ao SUB manual |

A grade adiciona um spread determinístico de até 1.500 ms por slot sobre o
backoff. A tela individual mantém a progressão exata de 2/4/8/16/30 s.

Cada player recebe um token de callback. Ao liberar o player ou iniciar outro,
o token é invalidado; callbacks atrasados são ignorados. Isso cobre erros,
`onTracksChanged`, `onPlaybackStateChanged` e analytics de players antigos.

---

## 1. Componentes

| Componente | Responsabilidade |
|---|---|
| `MainActivity` | Uma câmera, um `ExoPlayer`, uma `SurfaceView`, watchdog e política de perfis individuais. |
| `MultiActivity` | Grade de layouts 1/2/4/6/9/12, até 6 players ativos e paginação; um `ExoPlayer`, uma superfície, um watchdog e uma política por slot. |
| `MultiActivity.Slot` | Estado, métricas, áudio, backoff e agendamento de reconexão de um slot. |
| `PlaybackProfilePolicy.kt` | Perfil desejado/efetivo, fallback, áudio, classificação de falha e cooldown. |
| `PlaybackDiagnostics.kt` | Token de callback, classificação de codec e spread de reconexão. |
| `PlaybackRecovery.kt` | Limites, decisão de recuperação, backoff e estabilidade em lógica pura. |
| `CredentialStore` | Credenciais cifradas; não participa do watchdog. |

Os dois modos usam as mesmas regras de tempo e a mesma política de backoff. Cada
slot tem uma instância independente de `ReconnectBackoff` e de
`PlaybackProfilePolicy`.

---

## 2. Relógio e amostragem

- O watchdog usa `SystemClock.elapsedRealtime()`, monotônico.
- O horário de parede é usado somente para rotular logs.
- A verificação ocorre a cada **2.000 ms**.
- Os limites usam comparação `>`, portanto a ação acontece no primeiro tick
  elegível, não no milissegundo exato do limite.
- Os limites não foram alterados na Fase 01B. Os valores efetivos no código são
  os mesmos documentados na Fase 01A.

---

## 3. Limites efetivos

| Situação | Limite | Origem |
|---|---:|---|
| Intervalo de verificação | 2 s | `WATCHDOG_INTERVAL_MS` |
| Sem primeiro frame (conexão inicial ou tentativa de reconexão) | 30 s | `CONNECT_TIMEOUT_MS` |
| Buffering durante reprodução, após o primeiro frame | 15 s | `PLAYBACK_BUFFERING_TIMEOUT_MS` |
| Ausência de novos frames, após o primeiro frame | 10 s | `NO_FRAME_TIMEOUT_MS` |
| Estabilidade para resetar o backoff | 30 s | `STABLE_PLAYBACK_MS` |

### Precedência

1. Se existe buffering em andamento, o limite de buffering é avaliado primeiro.
   Antes do primeiro frame ele usa 30 s; depois do primeiro frame, 15 s.
2. Sem primeiro frame, vence o limite de conexão de 30 s.
3. Depois do primeiro frame, sem buffering vencido, vence a ausência de novos
   frames em 10 s.

Consequências observadas:

- Uma conexão que aceita TCP mas não entrega RTSP/RTP é encerrada pelo limite de
  **30 s**.
- Um stream que já entregou o primeiro frame e para de renderizar é detectado em
  aproximadamente **10 s a 12 s**, dependendo da fase do tick.
- Se o player entrar em `STATE_BUFFERING`, o limite de 15 s pode ter precedência
  sobre os 10 s de ausência de frames. Isso é intencional e está coberto por
  teste JVM.

---

## 4. Progresso de frames e estabilidade

O progresso é medido por `DecoderCounters.renderedOutputBufferCount`:

- `onVideoEnabled` registra o contador inicial.
- A cada tick, um aumento do contador atualiza `lastFrameAt`.
- O contador de frames descartados é apenas diagnóstico; ele não decide a
  recuperação.
- `firstFrameMs` é definido em `onRenderedFirstFrame` e usado para distinguir
  conexão inicial de reprodução já estabelecida.
- A estabilidade exige `STATE_READY`, histórico de frames renderizados e 30 s
  contínuos desde o primeiro instante estável observado.
- O backoff só é resetado depois de 30 s estáveis. Um reconnect curto não reseta
  a progressão.

A leitura de `DecoderCounters` sem `ensureUpdated()` continua sendo uma
observação da auditoria 01A. Nos testes desta fase os contadores avançaram de
forma coerente em hardware; não foi reproduzida falha de visibilidade. O ponto
permanece como risco de baixa probabilidade.

---

## 5. Backoff e agendamento

A progressão por slot é:

```text
2 s -> 4 s -> 8 s -> 16 s -> 30 s -> 30 s -> ...
```

Regras:

- Cada tentativa consome um atraso programado do backoff.
- O tempo total até a próxima reprodução inclui o atraso **mais** o tempo gasto
  pela tentativa de conexão. Em um endpoint que aceita TCP e fica mudo, cada
  tentativa pode consumir 30 s adicionais.
- A grade adiciona um spread de 0–1.500 ms conforme o índice do slot; a tela
  individual não usa spread. O spread evita que seis slots abram RTSP no mesmo
  tick após uma perda comum de rede.
- Há no máximo um `Runnable` de reconexão pendente por slot.
- `stop()`, `stopAll()`, `onStop()` e `onDestroy()` removem o `Runnable`.
- O callback verifica token do player, `active`, visibilidade, `userStopped` e o
  perfil efetivo antes de criar um novo player.
- A grade usa `generation` para invalidar inícios escalonados antigos.
- Erros, fim de stream e watchdog compartilham o mesmo caminho de política;
  não há dois agendamentos concorrentes para o mesmo slot.

Sequência observada em dispositivo, em cinco ciclos controlados:

| Ciclo | Atraso programado | Primeiro frame após reconexão |
|---:|---:|---:|
| 1 | 2 s | 376 ms |
| 2 | 4 s | 385 ms |
| 3 | 8 s | 421 ms |
| 4 | 16 s | 382 ms |
| 5 | 30 s | 394 ms |

O reset após 30 s estáveis foi observado nas duas telas.

---

## 6. Estratégia de reconexão

1. O player é liberado imediatamente ao detectar erro, fim de stream ou watchdog.
2. O slot permanece ativo e visível, com overlay de reconexão.
3. O atraso é calculado pelo backoff do slot.
4. Ao executar, o slot cria um novo `ExoPlayer`, reassocia a `SurfaceView`,
   prepara a mesma URL e volta a reproduzir.
5. A tentativa seguinte mantém o mesmo backoff; ele só reinicia após 30 s
   estáveis.
6. Falhas transitórias continuam tentando indefinidamente no teto de 30 s. Não
   existe estado terminal genérico para falha de transporte.
7. Autenticação (401) e autorização (403) têm estado terminal sem tentar o
   perfil alternativo; um 401 gerenciado pode renovar o catálogo uma vez.
   Revogação confirmada encerra a sessão e bloqueia recargas. Codec e decoder
   tentam o alternativo uma vez e então encerram.
8. Um fallback temporário não é promovido a preferência. Após 30 s estáveis, o
   perfil do modo é tentado novamente, com cooldown exponencial em caso de nova
   falha.

Tipos de interrupção observados:

- **Conexão encerrada:** o Media3 pode reportar `STATE_ENDED` ou erro de I/O;
  a recuperação foi agendada em 2 s.
- **TCP aberto sem dados:** o limite de 30 s encerra a conexão inicial; depois do
  primeiro frame, a ausência de frames é detectada em cerca de 10–12 s.
- **RTSP estabelecido e fluxo pausado:** em uma execução o Media3 encerrou a
  sessão após cerca de 7–8 s (`ended`); em outra, o watchdog detectou
  `no-new-frames` após cerca de 11 s. Os dois caminhos são válidos, mas não são
  equivalentes: o primeiro é timeout do cliente RTSP; o segundo é o watchdog da
  aplicação.

---

## 7. Ciclo de vida e liberação de recursos

### Tela individual

- `onStop` libera o player e o decoder em transições ordinárias.
- `isChangingConfigurations` evita a parada durante uma mudança de configuração
  tratada pelo Manifest.
- `onDestroy` remove todos os callbacks do `Handler` e libera o player.
- A intenção de reprodução é preservada. Ao retornar do segundo plano,
  `onResume` recarrega o catálogo/credenciais e reconecta no perfil do modo.
  Nada reproduz oculto enquanto a tela está em segundo plano.
- Parar, Voltar ou falha terminal limpam a intenção; o retorno não reinicia.

### Grade

- `onStop` libera todos os players, decoders e callbacks, mas preserva
  `desiredSources`.
- `stopAll()` (ação do usuário) cancela reconexões, libera players, limpa
  `desiredSources`, incrementa `generation` e remove `FLAG_KEEP_SCREEN_ON`.
- `onResume` recarrega o catálogo/credenciais (Managed/Standalone) ou reutiliza
  as URLs legadas e recompõe a grade com stagger de 700 ms.
- `onDestroy` remove todos os callbacks e repete a parada dos slots.
- Maximizar mantém o player selecionado, muda o slot para o modo individual e
  libera os demais.
- Restaurar muda o slot selecionado para grade e recria os slots liberados com
  stagger de 700 ms.

### Liberação por player

Antes de descartar uma instância:

1. `removeListener`
2. `removeAnalyticsListener`
3. `clearVideoSurfaceView`
4. `release`

O `SurfaceView` pertence à hierarquia de views e é destruído com a Activity; não
há retenção estática de players, callbacks ou superfícies.

### Correção da Fase 01B

`MultiActivity.stopAll()` passou a remover `FLAG_KEEP_SCREEN_ON`. Antes, após
“Parar grade”, a janela continuava marcada com a flag mesmo sem player ativo. A
verificação foi feita com `dumpsys window windows`: a flag aparecia depois da
parada e deixou de aparecer após a correção. O valor de timeout de tela do
dispositivo de teste está no máximo, então o efeito de consumo não é observável
nele; a correção é preventiva para dispositivos com timeout normal.

---

## 8. Estado visual

- Overlay por slot mostra índice, perfil (`MAIN`/`SUB`), estado (`buf`, `ok`,
  `fim`, `idle`, `off`), decoder, resolução, FPS médio e contador de
  reconexões.
- Ao parar, o overlay mantém o último decoder e a última resolução como
  diagnóstico, mas o estado passa a `off`.
- A tela não exibe a URL nem credenciais.
- O estado global da grade é limitado; erros por slot aparecem no log e no
  overlay, não em um diálogo bloqueante.
- O áudio usa "Ativar áudio"/"Silenciar áudio" e descrições acessíveis
  "Habilitar áudio"/"Desabilitar áudio"; "Sem áudio" desabilita o controle.

---

## 9. Limitações conhecidas

- Falhas transitórias não têm estado terminal; continuam em 30 s. Falhas de
  autenticação e codec têm estado terminal.
- O spread da grade é determinístico por slot; não há jitter aleatório.
- O RTSP continua em claro; RTSPS não é suportado.
- A recuperação do perfil preferido após 30 s estáveis pode causar uma breve
  interrupção quando ele ainda está indisponível; o cooldown limita a
  frequência.
- A grade retorna à página atual e restaura a câmera maximizada após segundo
  plano quando a sessão e a autorização continuam válidas e não houve parada
  explícita. Uma revogação ou parada explícita não reinicia a reprodução.
- Áudio AAC/G.711 depende do decoder da plataforma; não há transcodificação.
- A reprodução individual e a grade não garantem restauração após morte de
  processo; o usuário reabre a câmera/grade quando o estado salvo não é
  suficiente.
- Não há testes instrumentados de ciclo de vida, superfície ou codec; a
  evidência física da Alpha.3A é de fixtures sintéticas no tablet autorizado.
- Quatro e seis streams, H.265 real, Main10, relay e 1440p permanecem
  dependentes de nova homologação física; 1, 2 e 4 câmeras foram medidas em
  janela curta.
- A evidência de dispositivo abaixo é histórica (Fases 01B–01E) e não substitui
  a matriz Alpha.3A.

---

## 10. Evidência resumida da Fase 01B

- 23 testes JVM aprovados, 0 falhas, 0 ignorados.
- Lint: 0 erros, 73 avisos no modo online.
- H.264 720p com decoder `c2.allwinner.avc.decoder` (hardware).
- Primeiro frame entre 328 ms e 571 ms nas execuções registradas.
- Backoff completo 2/4/8/16/30 s observado em dispositivo.
- Independência entre slots confirmada em falhas e ciclos de maximização.
- 5 ciclos de interrupção/recuperação e 10 ciclos de maximizar/restaurar sem
  crash, ANR, player duplicado ou crescimento contínuo de PSS.
- Soak de 10 minutos com duas câmeras 720p a 6 FPS: 0 reconexões, 0 erros,
  0 frames descartados no slot 1 e 2 no slot 2.
- O relatório completo está em
  [PHASE-01B-PLAYBACK-RECOVERY](../audits/PHASE-01B-PLAYBACK-RECOVERY.md).

## Credenciais e falhas conclusivas na 01C

O watchdog continua por slot. Cada reconexão usa a sessão e a associação de
credencial presentes quando aquele slot foi iniciado. Maximizar conserva a
sessão selecionada. Restaurar reinicia os slots liberados com suas próprias
associações e conserva o estado terminal dos slots com falha de segurança.

Uma falha transitória de I/O mantém o backoff de 2, 4, 8, 16 e 30 segundos.
O 401 conclusivo, o desafio de autenticação recusado pelo Media3 ou a
violação da política de destino suspende a sessão afetada. O usuário pode
corrigir a credencial, revisar o destino e iniciar outra sessão.
[Credenciais](CREDENTIALS.md) · [Validação da 01C](../security/PHASE-01C-RTSP-SECURITY.md).

## Capacidade e restauração na 01D (aprovada com ressalvas)

A Fase 01D manteve o watchdog, o backoff e o ciclo de vida sem alteração. A
grade de 1, 2, 3, 4 e 6 slots H.264 720p6 foi executada no reference Android tablet. Quatro e
seis streams permaneceram ativos com zero reconexões no teste curto; no soak de
10 min, quatro câmeras tiveram 2 frames descartados e seis câmeras tiveram 13,
sempre com zero erros. O soak de 6 câmeras foi classificado como FUNCTIONAL
(máximo observado e testado, não limite físico), com 70,1 °C e PSS em elevação
não comprovada como vazamento; não é a recomendação de operação contínua.
6 câmeras 360p6 são candidatas a recomendação após homologação prolongada.
O áudio continuou desativado.

A restauração após maximizar recria os slots liberados sem o escalonamento de
700 ms da inicialização. Foram medidos três ciclos com 4 câmeras e dois com 6
câmeras. Todos os slots voltaram a renderizar, sem erro de alocação, crash ou
ANR. O pico de CPU na restauração de 6 câmeras chegou a 126,79% de um núcleo
(31,7% da capacidade dos quatro núcleos), mas não houve falha. **Nenhuma
alteração de escalonamento foi feita**; a decisão e a evidência estão em
[PERFORMANCE.md](PERFORMANCE.md#9-restauração-da-grade).

H.265 Main 8 bits foi reproduzido nas fixtures via RTSP/TCP com
`c2.allwinner.hevc.decoder` em 480p e 720p, e em uma grade de 3x H.264 + 1x
HEVC, sem reconexões. Isso não homologa universalmente H.265. A falha histórica
de uma câmera H.265 real não foi reproduzida e continua sem causa provada. Detalhes em [PERFORMANCE.md](PERFORMANCE.md#7-h265--hevc).

O soak de 30 minutos intocado continua pendente e pertence à Fase 01E.

## Homologação prolongada na 01E

A Fase 01E manteve watchdog, backoff, ciclo de vida e segurança sem alteração
de código de produção. Foram executados três soaks de 30 min intocados:

| Configuração | CPU média | Drops / frames | Erros / reconexões | Temp. máx. | Classificação |
|---|---:|---:|---:|---:|---|
| 2x720p6 | 32,42% | 4 / 22.265 (0,018%) | 0 / 0 | 53,8 °C | VALIDATED |
| 4x720p6 | 51,84% | 5 / 44.600 (0,011%) | 0 / 0 | 66,1 °C | VALIDATED com ressalva de memória |
| 6x360p6 | 60,31% | 16 / 66.861 (0,024%) | 0 / 0 | 67,3 °C | FUNCTIONAL; não recomendado contínuo |

O PSS de 6x360p6 subiu de 31,1 para 44,5 MiB, com pico de 51,7 MiB; após parar,
caiu para 31,9 MiB e, 30 s depois, 29,3 MiB. Não foi comprovado vazamento, mas
também não houve platô durante a operação. A liberação final (E09) caiu de 28,1
para 23,9 MiB em 30 s, com `KEEP_SCREEN_ON` ausente.

A reprodução individual foi homologada em pacote debug isolado: Basic,
primeiro frame em 1.577 ms, interrupção controlada e recuperação após 2 s e 4 s
de backoff, sem drops/erros e sem exposição de credenciais. A recriação de
Activity liberou os players e não criou duplicatas; a grade não retoma
automaticamente (requisito da Fase 02).

E06 permanece BLOCKED: não havia caminho Wi-Fi bidirecional isolado entre o
tablet e a estação; `adb reverse` é USB/loopback. E07 (H.265 real) permanece NOT
TESTED por falta de origem autorizada. Não houve alteração de infraestrutura.

## Alpha.3A (2026-11-27)

A Alpha.3A alterou o caminho de decisão de reprodução e adicionou a política de
perfis, com homologação física parcial em fontes sintéticas. O motor continua em
Media3 1.8.0.

- 103 testes JVM, 0 falhas/erros; lint 0 erros e 102 avisos; builds debug e
  release não assinado.
- No tablet `P80T_EEA`, o APK debug autorizado executou H.264 individual/grade,
  H.265 individual/grade via fixture Annex B, áudio individual/exclusivo, SUB
  com áudio, alternância por áudio, maximizar/restaurar, falha isolada,
  fallback, recuperação preferencial, segundo plano, FLAG_SECURE e 401/403
  terminais sem fallback.
- O relay H.265 do MediaMTX não foi usado para julgar o app: o decoder FFmpeg
  independente do host também perdeu referências POC. Câmera real, Main10,
  decoder de software e Wi-Fi/VPN real permanecem sem homologação.
- Managed físico e a expiração completa do cooldown de 5 min ficaram bloqueados
  ou pendentes; o bloqueio de 5 min foi observado.
- O package oficial Alpha.2 permaneceu intocado; o release é não assinado.
- O relatório completo está em
  [ALPHA-03A-PLAYBACK](../audits/ALPHA-03A-PLAYBACK.md).

## Alpha.3B (2026-11-27)

A Alpha.3B não alterou a máquina de estados de perfil, áudio ou autorização. A
interface passou a expor o estado existente com menos texto técnico e manteve as
mesmas transições.

- A grade usa layouts de 1/2/4/6/9/12 com no máximo 6 players ativos; layouts
  maiores usam páginas de 6 e liberam os players da página não visível.
- A câmera maximizada é identificada por chave estável, não por índice. Após
  segundo plano, a página e a maximização são restauradas se a câmera continuar
  autorizada e a reprodução não tiver sido parada explicitamente.
- Rotação e mudança de layout preservam os players ativos; a grade não reinicia
  a sessão apenas para reorganizar as células.
- Parada explícita, revogação de dispositivo/permissão e remoção da câmera
  continuam impedindo qualquer retomada automática.
- Preferências de layout, orientação, nomes, indicadores, estatísticas,
  fullscreen e proporção são persistentes e não incluem credenciais.
- Ver [ALPHA-03B-ANDROID-UX](../audits/ALPHA-03B-ANDROID-UX.md) e
  [GRID-PREFERENCES](GRID-PREFERENCES.md).

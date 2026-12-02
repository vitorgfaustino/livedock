# Fase 01B — Watchdog, recuperação de conexão e estabilidade operacional

**Data:** 25/11/2026
**Dispositivo:** reference Android tablet (referência), Android 12/API 31
**Aplicativo:** CamDeck APP `0.1.0-alpha.2` (versionCode 2)
**Artefato homologado:** release-test, 1.577.569 bytes,
SHA-256 `6a00f53a8d5bfd998bf6745a0efdece63026480882957c28d3470ff2b93cb47b`
**Estado:** FASE 01B — APROVADA COM RESSALVAS, AGUARDANDO MERGE EM DEVELOP.

A aprovação técnica cobre os commits `1b9bc25` (correção Android) e
`f2b09e5` (documentação e homologação), sobre a base
`a7b345cf052b403f833d0044ffc0c628bf878d11`. A integração em `develop`
permanece pendente de aprovação e execução humana no Gitea.

---

## 1. Resumo executivo

A Fase 01B foi executada sobre a Fase 01A já integrada em `develop`. O PR #1
foi confirmado como merge commit `a7b345c`, e a branch
`agents/phase-01b-playback-recovery` foi criada a partir de `origin/develop`.

Foram executados build, testes JVM, lint, instalação in-place no tablet,
testes funcionais T01–T13 com origens RTSP sintéticas em loopback, ciclos de
interrupção e recuperação, maximização/restauração, ciclo de vida, medições
curtas e um soak de 10 minutos com duas câmeras 720p.

Resultados principais:

- 23 testes JVM aprovados, 0 falhas, 0 ignorados.
- Lint com 0 erros e 73 avisos no modo online.
- Backoff completo 2/4/8/16/30 s observado em dispositivo.
- Detecção de ausência de frames após o primeiro frame em cerca de 10–12 s.
- Detecção de conexão inicial muda em 30 s.
- Independência entre slots confirmada.
- Cinco ciclos de interrupção/recuperação e dez ciclos de maximização sem
  crash, ANR, player duplicado ou crescimento contínuo de memória.
- Nenhuma reconexão tardia após encerrar a tela durante o backoff.
- Uma correção comprovada: remoção de `FLAG_KEEP_SCREEN_ON` ao parar a grade.
- Soak de 10 minutos com duas câmeras: 0 reconexões, 0 erros, 0 frames
  descartados no slot 1 e 2 no slot 2.

Classificação final da matriz: **11 testes aprovados (T01–T11), 1 parcial
(T12) e 1 bloqueado (T13)**. A aprovação técnica com ressalvas foi concedida
em 25/11/2026; a integração em `develop` depende de ação humana no Gitea.

Riscos e ressalvas:

- A tela individual (`MainActivity`) não foi exercitada com stream em
  dispositivo para não sobrescrever a URL/credenciais locais existentes. A
  lógica de watchdog é compartilhada, mas o caminho de UI individual permanece
  sem homologação de dispositivo nesta fase.
- A recriação de Activity por mudança de configuração não foi executada para
  não alterar configurações sistêmicas. Foram testados encerramento, retorno,
  morte de processo e reabertura.
- T13 (perda de conectividade do cliente) não teve método isolado seguro: o
  tablet e a estação de teste estão em sub-redes distintas, e o caminho de
  teste usa `adb reverse` sobre USB, insensível ao Wi-Fi.
- Falhas permanentes continuam tentando indefinidamente no teto de 30 s.
- RTSP em claro e credenciais compartilhadas entre origens continuam pendentes
  para a Fase 01C.

Não foi identificado bloqueador para revisão. Não houve push, merge ou
alteração de infraestrutura.

---

## 2. Estado Git

| Item | Valor |
|---|---|
| Repositório | `camdeck` no Gitea privado |
| Branch base | `develop` |
| Default remota | `develop` (`git ls-remote --symref origin HEAD`) |
| Merge do PR #1 | `a7b345c` (`Merge pull request ... (#1)`) |
| Commits da 01A em `develop` | `e1dbda8`, `68c9509`, `1c840f3` confirmados por ancestralidade |
| Branch de trabalho | `agents/phase-01b-playback-recovery` |
| HEAD inicial | `a7b345cf052b403f833d0044ffc0c628bf878d11` |
| Commit de código | `1b9bc25` — `fix(android): clear keep-screen flag when grid stops` |
| Commit documental | commit seguinte desta atividade |
| Upstream da branch temporária | removido para evitar push acidental em `develop` |
| Working tree inicial e final | limpo antes do commit; somente a correção e a documentação desta fase foram adicionadas |
| Stashes e tags | nenhum |
| Push | não realizado |

A branch temporária foi criada localmente a partir de `origin/develop`. Nenhum
commit foi feito em `develop`, `main` ou `beta`.

---

## 3. Ambiente de testes

### Hardware

| Item | Valor |
|---|---|
| Modelo | reference Android tablet, revisão de referência |
| SoC | Allwinner A133, Cortex-A53 quad-core, ARM64 |
| RAM | 4 GB nominais |
| GPU | PowerVR GE8300 |
| Tela | 1280 × 800, densidade 180 dpi |
| Android | 12 / API 31 |
| Kernel | Linux 5.4.161 |
| SELinux | Enforcing |
| Bootloader | bloqueado |
| Bateria no início/fim do soak | 34,0% / 34,2% |
| Timeout de tela | máximo (tela permanece ligada) |

O sistema operacional não foi alterado. GMS/GSF, firmware, bootloader e SELinux
permaneceram intactos.

### Artefatos

| Item | Valor |
|---|---|
| APK instalado antes da fase | release-test histórico, 1.576.133 bytes, SHA-256 `8feabf110fa6c67c28fd242e5d9d423eb24c8f0c155cf99983c97797cb0e7e71` |
| APK da fase | release-test, 1.577.569 bytes, SHA-256 `6a00f53a8d5bfd998bf6745a0efdece63026480882957c28d3470ff2b93cb47b` |
| Certificado | Android Debug, SHA-256 `88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620` |
| Instalação | `adb install -r`, in-place |
| `firstInstallTime` | preservado em 2026-11-24 18:04:52 |
| Hash do APK instalado | idêntico ao artefato da fase |
| ApplicationId / namespace | `net.homepanellite.app` |
| Versão | `0.1.0-alpha.2`, versionCode 2 |

O APK anterior foi extraído do dispositivo e preservado em diretório privado
ignorado pelo Git para rollback.

### Origens de teste

Foram usados servidores RTSP sintéticos temporários, restritos a loopback na
estação de trabalho e acessíveis ao tablet por `adb reverse` sobre USB:

- fluxo H.264 1280×720 e 640×360, com e sem movimento;
- listener TCP mudo, que aceita a conexão e não responde;
- porta sem listener para simular conexão recusada;
- interrupção por encerramento do processo servidor;
- pausa de RTP mantendo o TCP aberto.

Nenhuma câmera de produção, credencial real, Frigate, go2rtc, firewall, network segment ou
serviço do development environment foi alterado. Os listeners foram encerrados ao final.

---

## 4. Matriz de testes

| ID | Cenário | Resultado | Evidência | Limitação |
|---|---|---|---|---|
| T01 | Inicialização normal, 1 câmera H.264 | **PASS** | Primeiro frame 328–571 ms; decoder `c2.allwinner.avc.decoder` HW; sem crash; grade responsiva | Caminho da tela individual não exercitado com stream |
| T02 | Duas origens H.264 simultâneas | **PASS** | Primeiros frames 410/515 ms e 498/490 ms; players e watchdogs independentes | Apenas duas origens sintéticas |
| T03 | Endpoint indisponível desde a inicialização | **PASS** | `ConnectException`; backoff 2/4/8/16 s; slot preto com overlay e contador; UI responsiva | Neste caminho a recusa é rápida; o limite de 30 s foi validado no T04 |
| T04 | Listener TCP mudo | **PASS** | TCP aceito, sem RTSP; `buffering-30s` em 31,5 s; reconexão agendada; nenhum primeiro frame falso | Uma origem por vez |
| T05 | Interrupção de stream previamente funcional | **PASS** | Fechamento: `ended`, reconexão em 2 s, primeiro frame 376–421 ms. Pausa com TCP aberto: `no-new-frames` em ~11 s; recuperação após retomada | Em uma execução o Media3 encerrou a sessão em ~7–8 s em vez de o watchdog agir; ambos os caminhos estão documentados |
| T06 | Independência dos watchdogs | **PASS** | C2 permaneceu reproduzindo com `reconnects=0` durante falhas e cinco ciclos de C1 | Em uma execução inicial com padrão sintético estático, C2 acionou `no-new-frames` após ~75 s e recuperou em 2 s; não reproduzido com conteúdo em movimento |
| T07 | Backoff progressivo | **PASS** | 2/4/8/16/30 s observados; reset somente após 30 s estáveis; um agendamento por slot | Tempo total inclui até 30 s de tentativa |
| T08 | Cinco ciclos de falha e recuperação | **PASS** | 5/5 recuperações; PSS 31.630 → 28.746 → 28.299 → 27.281 → 28.261 kB; sem crash ou player duplicado | Uma origem interrompida |
| T09 | Dez ciclos de maximizar/restaurar | **PASS** | C1 não reiniciou (`reconnects` inalterado); C2 recriou com primeiro frame 318–438 ms; PSS 30.204 → 30.011 kB | Dois slots |
| T10 | Ciclo de vida da Activity | **PASS** | Segundo plano e Voltar liberam players; sem reconexão automática ao retornar; sem crash | Retorno exige reconexão manual; tela individual não exercitada com stream |
| T11 | Encerramento durante reconexão | **PASS** | Saída durante backoff de 2 s; `stopAll` cancelou o callback; nenhum player recriado após o encerramento | Backoff curto; o mesmo cancelamento é usado para atrasos maiores |
| T12 | Recriação da interface | **PARTIAL** | Morte de processo e reabertura preservaram a URL; nenhum player antigo; sem crash | Recriação por configuração não executada; as Activities tratam orientação/tamanho e alterar uiMode/fonte exigiria configuração sistêmica |
| T13 | Falha de conectividade do cliente | **NOT TESTED / BLOCKED** | — | Tablet e estação em sub-redes distintas; `adb reverse` usa USB; não havia método isolado sem alterar firewall/network segment |

### Observações de classificação

- T03 não foi tratado como perda de frames de um stream funcional; o endpoint
  nunca entregou vídeo.
- T04 não foi tratado como interrupção de stream funcional; o listener nunca
  entregou RTSP.
- T05 distingue encerramento de conexão, ausência de dados e ausência de novos
  frames.
- O soak de 10 minutos não substitui o soak de 30 minutos nem a homologação
  prolongada da Fase 01E.

---

## 5. Watchdog e reconexão

### Valores efetivos confirmados no código

| Parâmetro | Valor |
|---|---:|
| Intervalo de verificação | 2.000 ms |
| Ausência de novos frames após o primeiro | 10.000 ms |
| Buffering durante reprodução | 15.000 ms |
| Conexão inicial / sem primeiro frame | 30.000 ms |
| Estabilidade para reset | 30.000 ms |
| Backoff | 2, 4, 8, 16, 30, 30… s |

Nenhum tempo foi alterado.

### Tempos observados

- **Sem primeiro frame, TCP mudo:** 31,5 s até `buffering-30s` (30 s + tick).
- **Stream funcional pausado sem novos frames:** ~10,9–11,7 s até
  `no-new-frames`.
- **Conexão encerrada:** `ended` ou erro de I/O; reconexão programada em 2 s no
  primeiro ciclo.
- **Recuperação após reconexão:** primeiro frame entre 342 ms e 517 ms nos
  ciclos registrados.
- **Backoff:** 2, 4, 8, 16 e 30 s observados em dispositivo.
- **Reset:** registrado após 30 s de reprodução estável em C1 e C2.

### Independência e concorrência

- Cada slot tem seu próprio `ReconnectBackoff`, `Handler` de reconexão,
  player, superfície e contadores.
- C2 manteve `reconnects=0` e o contador de frames crescente durante cinco
  ciclos de falha de C1.
- Não foi observado mais de um agendamento por slot.
- `stop()` remove o `Runnable` pendente e anula a referência.
- `generation` invalidou inícios escalonados antigos após parar ou maximizar.
- Saída durante backoff não recriou player.

### Problemas encontrados

Não foi comprovado watchdog duplicado, reconexão concorrente, reconexão após
encerramento, reset prematuro ou backoff incorreto. A progressão e o reset
corresponderam ao código.

Observação de fonte sintética: na primeira execução de dois slots, um dos
fluxos usava padrão estático (`smptebars`). Após cerca de 75 s o contador de
frames parou, o watchdog acionou `no-new-frames` e o slot recuperou em cerca de
2 s. O fluxo foi substituído por conteúdo em movimento e o evento não se
repetiu nos testes seguintes, incluindo o soak de 10 minutos. Não há evidência
suficiente para atribuir o evento ao aplicativo; ele fica registrado como
observação do estímulo de teste, não como regressão comprovada.

---

## 6. Ciclo de vida e recursos

### Players e decoders

- Um `ExoPlayer` por slot; no máximo um por slot em qualquer momento.
- Todos os ciclos usaram `c2.allwinner.avc.decoder` como decoder de hardware.
- Cada reconexão criou uma nova instância e liberou a anterior.
- Não foi observado player antigo assumindo a sessão nova ou duplicação de
  decoders.
- Após “Parar grade”, os contadores de vídeo pararam e a memória caiu de
  28.503 kB para 26.972 kB em cinco segundos.

### SurfaceView

- A superfície é associada no início de cada tentativa.
- `clearVideoSurfaceView` é chamado antes de `release`.
- A superfície pertence à hierarquia de views e é destruída com a Activity.
- Não foi observada tela preta permanente após recuperação; o primeiro frame
  voltou em todas as recuperações registradas.

### Listeners e callbacks

- `Player.Listener` e `AnalyticsListener` são removidos antes do release.
- `Handler` de watchdog, UI e reconexão é limpo em `onDestroy`.
- `stop()` e `stopAll()` removem reconexões pendentes.
- O callback de erro da tela individual verifica a instância antes de agendar.
- O callback de reconexão da grade verifica `active`, visibilidade e URL.

### Maximização e restauração

- Dez ciclos foram executados.
- O player maximizado não foi reiniciado.
- Os demais foram liberados e recriados na restauração.
- O primeiro frame dos recriados ficou entre 318 ms e 438 ms.
- PSS não cresceu: 30.204 → 30.011 kB.
- A restauração inicia os slots liberados sem o escalonamento de 700 ms. Com
  dois slots não houve problema; o pico com 4/6 slots permanece para a fase de
  capacidade.

### Memória

- Estado ocioso em primeiro plano: ~1,27% de CPU.
- Em segundo plano, sem players: ~0,27% de CPU em 60 s.
- Um slot 720p 6 FPS: PSS 21.867 → 24.881 kB em 120 s.
- Dois slots 720p 6 FPS: PSS 26.525 → 28.503 kB em 600 s, com flutuações
  (primeiros 120 s +885 kB, trecho intermediário −417 kB, trecho final +426 kB).
- Não há evidência de crescimento contínuo. A memória foi devolvida ao parar.

---

## 7. Correções executadas

### Correção 1 — `FLAG_KEEP_SCREEN_ON` após parar a grade

| Item | Descrição |
|---|---|
| Problema | Após “Parar grade”, a janela continuava marcada com `KEEP_SCREEN_ON` sem player ativo. |
| Evidência | `dumpsys window windows` mostrava `fl=KEEP_SCREEN_ON ...` depois da parada. O achado PLAY-03 da Fase 01A já registrava o risco. |
| Causa | A flag era adicionada em `onIsPlayingChanged`, mas `stopAll()` não a removia. |
| Arquivo | `android/app/src/main/java/net/homepanellite/app/MultiActivity.kt` |
| Alteração | Uma linha em `stopAll()`: `window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)`. |
| Teste | Reprodução de um slot, “Parar grade” e inspeção de `dumpsys window windows`. Após a correção, `KEEP_SCREEN_ON` não aparece. |
| Resultado | Corrigido no APK final instalado. |
| Risco | Muito baixo; afeta apenas a flag de manter tela ligada. |
| Rollback | Reverter a linha e reconstruir. |

Não foi possível adicionar teste JVM para essa correção: a flag pertence à janela
Android e exige instrumentação. O teste de regressão é o comando de dispositivo
descrito acima.

Nenhuma outra correção funcional foi necessária. Os demais achados da Fase 01A
permanecem como riscos documentados ou pertencem à Fase 01C.

---

## 8. Desempenho

As medições usam o processo do aplicativo, amostras de CPU por `/proc/<pid>/stat`
(a cada ~2 s), PSS por `dumpsys meminfo` (a cada 10 s) e temperaturas do HAL
térmico (a cada 5 s). O método não é idêntico ao das medições históricas; a
comparação é indicativa, não homologação.

### Uma câmera H.264 720p, 6 FPS, 120 s

| Métrica | Fase 01B | Histórico 03C |
|---|---:|---:|
| CPU média | 23,38% | 17,6% |
| CPU pico | 38,78% | 17,8% |
| PSS inicial → final | 21.867 → 24.881 kB | 21,0 MiB |
| CPU / GPU inicial | 49,3 / 49,7 °C | 57,0 / 54,8 °C |
| CPU / GPU máxima | 51,0 / 50,5 °C | 57,0 / 54,8 °C |
| Frames renderizados / descartados | 734 / 0 | 0 drops |
| Primeiro frame | 530 ms | — |
| Decoder | `c2.allwinner.avc.decoder` HW | HW |

### Duas câmeras H.264 720p, 6 FPS, 120 s

| Métrica | Fase 01B | Histórico 03C |
|---|---:|---:|
| CPU média | 35,33% | 29,4% |
| CPU pico | 47,14% | 29,7% |
| PSS inicial → final | 26.525 → 27.410 kB | 24,2 MiB |
| CPU / GPU inicial | 50,4 / 51,3 °C | 59,2 / 55,3 °C |
| CPU / GPU máxima | 52,2 / 51,9 °C | 59,2 / 55,3 °C |

### Soak de duas câmeras, 10 minutos

| Métrica | Valor |
|---|---:|
| Duração efetiva | 600 s |
| CPU média / pico | 33,62% / 47,14% |
| PSS inicial / final / máximo | 26.525 / 28.503 / 29.528 kB |
| CPU inicial → final / máxima | 50,4 → 52,0 / 53,4 °C |
| GPU inicial → final / máxima | 51,3 → 51,4 / 51,9 °C |
| Frames C1 / descartados | 3.721 / 0 |
| Frames C2 / descartados | 3.716 / 2 |
| Reconexões / erros | 0 / 0 |
| Interação externa ou phantom touch | nenhuma observada |

A CPU média ficou acima do histórico nos cenários equivalentes aproximados,
enquanto as temperaturas ficaram abaixo. As condições não são idênticas:
as origens desta fase são sintéticas, com 6 FPS e 720p, e o método de medição
foi explicitado acima. Não se declara regressão de desempenho nesta fase; a
Fase 01D fará a comparação específica com método controlado. O soak de 10
minutos não substitui o soak de 30 minutos.

---

## 9. Testes automatizados

| Item | Valor |
|---|---:|
| Testes iniciais | 23 |
| Novos testes JVM | 0 |
| Total | 23 |
| Aprovados | 23 |
| Falhas | 0 |
| Erros | 0 |
| Ignorados | 0 |

A correção da Fase 01B altera apenas uma flag de janela e não introduziu lógica
pura nova que justifique teste JVM. Os testes existentes cobrem backoff, limites,
precedência, reset, estabilidade, URL e geometria. A validação da correção foi
feita em dispositivo.

Limitação: não há testes instrumentados de ciclo de vida, janela ou MediaCodec.
Testes JVM não substituem a homologação física.

---

## 10. Build e artefatos

| Item | Debug | Release-test |
|---|---:|---:|
| Build | sucesso | sucesso |
| Bytes | 13.134.311 | 1.577.569 |
| SHA-256 | `8360e8267217e1340455fdfc9d61332407a3e556b5eecef94900cb7b22d616ba` | `6a00f53a8d5bfd998bf6745a0efdece63026480882957c28d3470ff2b93cb47b` |
| ApplicationId | `net.homepanellite.app` | `net.homepanellite.app` |
| Label | CamDeck APP | CamDeck APP |
| VersionName / Code | `0.1.0-alpha.2` / 2 | `0.1.0-alpha.2` / 2 |
| minSdk / targetSdk | 31 / 34 | 31 / 34 |
| Certificado | Android Debug | Android Debug |

- Lint: **0 erros, 73 avisos** no modo online. No modo offline da Fase 01A eram
  69; os quatro avisos adicionais são `GradleDependency`, que dependem da
  resolução online.
- O APK release-test cresceu 20 bytes em relação ao da Fase 01A, compatível com
  a alteração de uma linha e o respectivo DEX.
- O APK final instalado no tablet é o release-test com SHA-256 `6a00f53a...`.
- A instalação foi in-place; `firstInstallTime` foi preservado.
- O hash do `base.apk` extraído do dispositivo é idêntico ao artefato.

---

## 11. Segurança

- Os logs do aplicativo continuam omitindo URL, host, porta e credenciais.
- Nenhuma credencial real foi usada nas origens sintéticas.
- Nenhuma câmera de produção foi acessada.
- A URL sanitizada existente no dispositivo não foi sobrescrita: os testes de
  reprodução usaram a grade, que não persiste a URL digitada.
- Evidências brutas, capturas e hashes locais ficam em `private/phase-01b/`,
  ignorado pelo Git.
- Nenhuma telemetria externa foi introduzida.
- Nenhum listener temporário foi exposto à internet; o acesso do tablet foi
  feito por `adb reverse` sobre USB.
- Nenhuma alteração em Frigate, go2rtc, câmeras, firewall, network segments, virtualization host,
  DNS, proxy, VPN, Gitea ou proteções de branch.
- A Fase 01C continua responsável pelo isolamento de credenciais RTSP por
  origem. A vulnerabilidade não foi corrigida nem declarada corrigida nesta
  fase.
- Permanecem pendentes: autenticação RTSP real, RTSPS, validação completa do
  Keystore, avisos de Gradle/Kotlin/Guvava, applicationId definitivo,
  assinatura de produção, Privacy Mode, Android TV e exportação M3U.

---

## 12. Documentação

Arquivos criados:

- `docs/audits/PHASE-01B-PLAYBACK-RECOVERY.md` (este relatório)
- `docs/android/PLAYBACK-RECOVERY.md`

Arquivos atualizados:

- `AGENTS.md` — decisão sobre `main`/`beta` e `develop`
- `AI-START.md` — estado da 01A/01B e decisão de branches
- `ROADMAP.md` — estado da 01A/01B e decisão de branches
- `CHANGELOG.md` — entrada da Fase 01B
- `docs/android/CURRENT-STATUS.md` — snapshot e resultados da 01B
- `docs/android/TESTING.md` — execução, cobertura e limitações

As evidências brutas não foram versionadas.

---

## 13. Rollback

### Git

A branch `agents/phase-01b-playback-recovery` contém apenas os commits locais
desta fase. Para desfazer sem reescrever histórico compartilhado:

```bash
git switch agents/phase-01b-playback-recovery
git revert <commit-de-codigo>
git revert <commit-de-documentacao>
```

Também é possível retornar a `develop` (`a7b345c`) com a árvore limpa e
abandonar a branch temporária, sem excluí-la.

### APK

O APK instalado antes da fase foi preservado em
`private/phase-01b/artifacts/installed-before-01b.apk` (SHA-256
`8feabf110fa6c67c28fd242e5d9d423eb24c8f0c155cf99983c97797cb0e7e71`).
O retorno é feito com:

```bash
adb install -r private/phase-01b/artifacts/installed-before-01b.apk
```

A assinatura, o applicationId e o versionCode são compatíveis; a atualização
in-place preserva os dados. O rollback não foi executado porque não houve
regressão que o exigisse.

### Limitação de dados

O retorno ao APK anterior mantém SharedPreferences, Keystore e credenciais,
porque não há desinstalação. Nenhum `pm clear`, remoção de dados ou exclusão de
arquivos históricos foi executado.

---

## 14. Pendências

### Bloqueadores

Nenhum para revisão da Fase 01B.

### Riscos

- Falhas permanentes continuam tentando indefinidamente em 30 s.
- Credenciais RTSP ainda são compartilhadas entre origens (Fase 01C).
- RTSP em claro.
- Restauração da grade inicia slots sem escalonamento; pico com 4/6 slots não
  medido.
- `DecoderCounters` sem `ensureUpdated()` permanece como risco teórico.
- Reprodução individual não foi homologada em dispositivo nesta fase.
- Avisos de Gradle, Kotlin Gradle Plugin e Guava continuam sem investigação.

### Testes não executados

- T12 por mudança de configuração.
- T13 por perda de conectividade do cliente.
- Soak de 30 minutos intocado.
- Quatro e seis streams.
- H.265 e 1440p.
- Autenticação RTSP real e RTSPS.
- Rollback de APK em dispositivo.

### Melhorias futuras

- Política de falha permanente e estado terminal.
- Jitter no backoff para muitos slots.
- Escalonamento na restauração da grade.
- Testes instrumentados de ciclo de vida, superfície e codec.
- Medição de pico com 4/6 slots.

### Decisões humanas

- A Fase 01B foi aprovada com ressalvas; o merge em `develop` permanece
  pendente de execução humana.
- Definir o tratamento das credenciais legadas na Fase 01C.
- Manter `main` e `beta` inexistentes até haver versões homologadas.

### Decisões aprovadas para as próximas fases

**Fase 01C:**

- isolamento obrigatório de credenciais por origem;
- tratamento seguro das credenciais legadas;
- autenticação RTSP;
- validação do Android Keystore em dispositivo;
- avaliação real da compatibilidade com RTSPS;
- proibição de compartilhamento automático de credenciais entre destinos.

**Fase 01D:**

- comparação controlada de desempenho;
- múltiplos streams H.264;
- investigação de H.265;
- avaliação do escalonamento durante a restauração de grades;
- revisão da capacidade de decodificação.

**Fase 01E:**

- soak de 30 minutos completamente intocado;
- reprodução na tela individual;
- recriação de Activity por configuração;
- queda integral da conectividade do cliente;
- homologação complementar das pendências.

**Fase 02:**

- retomada automática de reprodução em primeiro plano;
- política de reconexão prolongada;
- avaliação de jitter;
- diferenciação entre falhas transitórias e erros permanentes.

A recuperação automática indefinida para indisponibilidades transitórias
permanece princípio de produto. Nenhuma dessas decisões foi implementada nesta
execução. Os avisos de Gradle, Kotlin Gradle Plugin e Guava continuam pendentes.

---

## 15. Próxima etapa recomendada

Fase 01C — isolamento de credenciais RTSP por origem, autenticação e RTSPS.
Não iniciada. Depende de aprovação humana.

---

## 16. Estado final

**FASE 01B — APROVADA COM RESSALVAS, AGUARDANDO MERGE EM DEVELOP.**

Nenhum push, merge ou publicação foi realizado durante a execução técnica.
A publicação da branch temporária e a preparação do Pull Request foram
autorizadas em etapa posterior. Nenhuma infraestrutura foi alterada. Os
listeners e proxies temporários foram encerrados.

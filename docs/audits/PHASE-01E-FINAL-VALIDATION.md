# Fase 01E — Homologação final do motor de reprodução e estabilidade prolongada

**Status:** FASE 01E — APROVADA COM RESSALVAS, AGUARDANDO MERGE EM DEVELOP.
**Data:** 25/11/2026.
**Branch:** `agents/phase-01e-final-validation`.
**Base:** `origin/develop` em `a78e885`, merge do PR #4 da Fase 01D.
**Dispositivo:** reference Android tablet (referência), Android 12/API 31.
**APK:** release-test `0.1.0-alpha.2`, 1.602.189 bytes, SHA-256
`b1a790ecdf2278b3dba55e3280b486bbce405a20e22c39730a23a642171444ed`.

---

## 1. Objetivo e escopo

Concluir a homologação do motor de reprodução do CamDeck APP, consolidar as
Fases 01A–01D e estabelecer a base técnica para a revisão da Fase 02. Não foram
implementadas funcionalidades de produto.

Cenários:

- E01 — 2x H.264 720p6, soak de 30 min.
- E02 — 4x H.264 720p6, soak de 30 min.
- E03 — 6x H.264 360p6, soak de 30 min, se seguro.
- E04 — reprodução individual.
- E05 — recriação de Activity.
- E06 — perda de conectividade do cliente.
- E07 — H.265 com origem real, se disponível.
- E08 — regressão de segurança.
- E09 — liberação final de recursos.
- E10 — maximização e restauração.

---

## 2. Git e base

- `origin/HEAD` aponta para `develop`.
- PR #4 integrado pelo merge `a78e885`, com `cb76305` e os commits da 01D.
- A fundação `2587b57` é ancestral de `origin/develop`.
- A branch de trabalho é `agents/phase-01e-final-validation`, criada sem
  upstream a partir de `origin/develop`.
- Nenhum push, merge, force push ou reset destrutivo foi executado durante a
  execução.
- HEAD inicial: `a78e885584f001f88fb55071e498a0a170f35e6f`.
- HEAD final: commit documental desta atividade (registrado no relatório
  final); árvore limpa.
- Commits finais: registrados no encerramento.

---

## 3. Ambiente e preparação

| Item | Valor |
|---|---|
| Modelo / revisão | reference Android tablet / referência |
| SoC / CPU / GPU | Allwinner A133 / 4x Cortex-A53 / PowerVR GE8300 |
| RAM | 4 GB nominal |
| Tela | 1280x800, 180 dpi |
| Android / kernel | 12 / API 31 / Linux 5.4.161 |
| Firmware / bootloader | original / bloqueado |
| SELinux | Enforcing |
| APK inicial | release-test 01D, SHA-256 `b1a790ec...` |
| Certificado | Android Debug, `88fe1128...` |
| Decoder AVC | `c2.allwinner.avc.decoder` |
| Decoder HEVC | `c2.allwinner.hevc.decoder` |
| Pacotes 01C | `net.homepanellite.app.phase01c` e `.test` presentes e inativos |
| Bateria inicial | 28% após preparação; USB não fornecia corrente líquida |
| Brilho | 255 (máximo) |

A bateria iniciou a fase em 27% e o USB reportou `USB powered` sem corrente
líquida (`Max charging current: 0`, contador estável). A execução foi autorizada
com risco e monitoramento; cenários seriam interrompidos antes de depleção
insegura. Nenhuma política de carga, brilho ou térmica foi alterada.

---

## 4. Metodologia

- Fixtures H.264 Main 8 bits da Fase 01D, `testsrc2`, 60 s em loop, 6 FPS,
  1280x720 ou 640x360, sem áudio, GOP de 2 s.
- MediaMTX 1.21.4 em `127.0.0.1:8554`, uma conexão por path, RTP intercalado em
  TCP e `adb reverse` USB.
- Soaks: aquecimento de 60 s e medição contínua de 1800 s; nenhuma interação
  intencional durante a janela.
- CPU de `/proc/<pid>/stat`, uma amostra por segundo, normalizada para um
  núcleo. O reference Android tablet tem quatro núcleos; 100% de um núcleo equivale a 25% da
  capacidade agregada nominal, sem representar disponibilidade real.
- PSS a cada 10 s; temperatura do HAL a cada 5 s; frames, primeiro frame,
  drops e reconexões pelo Media3.
- Recuperação térmica entre cenários; condições iniciais e efetivas registradas.
- Logs brutos, APKs e capturas permanecem fora do Git.

---

## 5. Critérios de classificação

Os critérios foram definidos antes da interpretação:

- **VALIDATED — SOAK 30 MIN:** duração efetiva ≥1800 s, cenário intocado,
  streams operacionais, sem crash/ANR, sem erro persistente, sem reconexão
  inesperada relevante, drops dentro do limite justificado, estado térmico
  aceitável, memória sem crescimento persistente preocupante e interface
  responsiva.
- **FUNCTIONAL:** funcionou, mas sem evidência suficiente para homologação
  prolongada.
- **DEGRADED:** funcionou com limitação relevante de desempenho, estabilidade,
  temperatura ou qualidade.
- **UNSUPPORTED:** incompatibilidade demonstrada no cenário.
- **BLOCKED:** ambiente ou segurança impediram a execução adequada.
- **NOT TESTED:** não executado.

Tolerância de drops: será registrada em quantidade absoluta e percentual. Não
se exige zero drops; bursts persistentes ou perda de continuidade invalidam a
classificação. Nenhuma margem será aplicada retroativamente.

---

## 6. Matriz de testes

| ID | Cenário | Resultado | Evidência | Limitação |
|---|---|---|---|---|
| E01 | 2x720p6, 30 min | VALIDATED | 1.799,3 s; 4 drops/22.265 acumulados; 0 erros/reconexões; 53,8 °C | PSS +3,7 MiB com desaceleração; CPU 32,42% |
| E02 | 4x720p6, 30 min | VALIDATED com ressalva de memória | 1.801,0 s; 5 drops/44.600 acumulados; 0 erros/reconexões; 66,1 °C | PSS 30,9→36,1 MiB, pico 43,3; pós-parada não isolado |
| E03 | 6x360p6, 30 min | FUNCTIONAL | 1.799,6 s; 16 drops/66.861 acumulados; 0 erros/reconexões; 67,3 °C | PSS 31,1→44,5 MiB, pico 51,7; não recomendado contínuo |
| E04 | Reprodução individual | PASS | Pacote isolado; Basic; primeiro frame 1.577 ms; recuperação 2/4 s; KEEP limpo | Pacote debug isolado; não é o APK principal |
| E05 | Recriação de Activity | PASS com limitação | `font_scale` 1.15→1.10→1.15; players liberados; sem duplicatas | Grade não retoma automaticamente; requisito da Fase 02 |
| E06 | Perda de Wi-Fi do cliente | BLOCKED | Rota on-link /24 sem rota padrão; tablet↔host não bidirecional; adb reverse USB | Sem caminho isolado seguro |
| E07 | H.265 real | NOT TESTED | Nenhuma origem real autorizada | Fixture 01D permanece; sem homologação universal |
| E08 | Segurança | PASS direcionado | 33 testes JVM; Basic aceito; logs sem credenciais; controles 01C | Sem repetição integral S01–S19 |
| E09 | Liberação de recursos | PASS | PSS 28,1→23,9 MiB em 30 s; KEEP_SCREEN_ON ausente | Processo Android permanece em cache |
| E10 | Maximizar/restaurar | PASS em 2 e 4 câmeras | 0 drops/erros; picos 48,9–52,9% e 66,5–69,8% | 6 câmeras não executado (bateria/E03) |

---

## 7. Soaks prolongados

| Configuração | Duração | CPU média / p95 / pico | PSS início / fim / máximo | Temp. CPU máx. | Frames | Drops | Reconex. | Erros | Status térmico | Interações | Classificação |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|---|
| 2x720p6 (E01) | 1.799 s | 32,42% / 50,86% / 59,45% | 24,0 / 27,7 / 28,1 MiB | 53,8 °C | 22.265* | 4 (0,018%)* | 0 | 0 | 0 | nenhuma | VALIDATED |
| 4x720p6 (E02) | 1.801 s | 51,84% / 67,72% / 83,56% | 30,9 / 36,1 / 43,3 MiB | 66,1 °C | 44.600* | 5 (0,011%)* | 0 | 0 | 0 | nenhuma | VALIDATED com ressalva |
| 6x360p6 (E03) | 1.800 s | 60,31% / 72,29% / 108,06% | 31,1 / 44,5 / 51,7 MiB | 67,3 °C | 66.861* | 16 (0,024%)* | 0 | 0 | 0 | nenhuma | FUNCTIONAL |

A CPU é normalizada por núcleo. Os três soaks foram intocados: os únicos
eventos registrados foram as conexões iniciais; não houve maximização,
restauração, navegação, reconexão manual, mudança de origem ou reinício.

**Nota:** os contadores de frames são cumulativos desde a criação do player e incluem
a conexão inicial, os 60 s de aquecimento e a janela de 1800 s. Eles não são
uma contagem isolada dos 30 min. A captura do log ocorre antes do Parar, portanto
o evento posterior ao soak não entra. A taxa de drops é `drops / rendered`
sobre esse acumulado. A duração efetiva de 1.799–1.801 s tem tolerância de ±1 s em
relação aos 1800 s planejados; o valor medido é preservado.

A bateria caiu de 28% para 25% (E01), 25% para 19% (E02) e 19% para 14% (E03).
O USB não forneceu corrente líquida; a execução foi autorizada com 27% e
monitorada. Não houve desligamento, throttling térmico ou falha de decoder.

---

## 8. Análise de memória

- E01: médias de janela de 5 min 25,1 → 26,0 → 26,6 → 27,2 → 27,5 → 27,7 MiB;
  máximo 28,1 MiB; o crescimento desacelerou. Não houve pós-parada isolado.
- E02: 30,9 → 32,4 → 33,0 → 33,6 → 34,8 → 35,1 MiB; pico isolado de 43,3 MiB.
  O pós-parada do E02 não foi medido isoladamente porque o E03 iniciou depois.
- E03: 30,5 → 33,6 → 36,2 → 38,8 → 40,1 → 41,3 MiB; pico 51,7 MiB. Após
  parar, 31,9 MiB; após 30 s, 29,3 MiB. A maior parte foi liberada, mas não
  houve platô durante a operação.
- E09: após a parada final, 28,1 → 23,9 MiB em 30 s; `KEEP_SCREEN_ON` ausente;
  processo Android permaneceu em cache.

Não foi comprovado vazamento. PSS não representa toda a memória de vídeo,
drivers ou GPU. O crescimento de E03 foi considerado limitação relevante e
impediu recomendação contínua. Nenhum valor foi usado para declarar ausência
absoluta de vazamento em operação de 24 h.

---

## 9. Análise térmica e energética

- Temperaturas máximas do HAL: E01 53,8 °C; E02 66,1 °C; E03 67,3 °C (CPU), e
  51,1 / 59,5 / 60,9 °C (GPU).
- Status térmico 0 em todas as amostras; nenhum throttling relatado pelo
  Android, nenhum crash nativo, nenhuma falha de decoder.
- A temperatura não foi tratada como “segura universal”; os limites do HAL
  reportados são 75 °C e 85 °C para CPU. A margem em E03 foi de cerca de 8 °C
  até 75 °C, mas a operação contínua não foi recomendada.
- Bateria: 28% → 14% ao longo da campanha; 1% / 6% / 5% nos três soaks; sem
  desligamento. O USB não manteve a carga. Brilho permaneceu em 255.
- Não foi alterada política de carga, frequência, thermal throttling ou brilho
  durante os cenários.

---

## 10. Reprodução individual e ciclo de vida

**E04 — reprodução individual.** Foi usado um pacote debug isolado
`net.homepanellite.app.phase01e` (13.093.139 bytes, SHA-256 `dcf51b849...`),
construído a partir do mesmo código e assinado com a chave debug. O pacote
principal e seus dados não foram tocados. A fixture sintética usou Basic com
credenciais fictícias.

- Primeiro frame: 1.577 ms; decoder `c2.allwinner.avc.decoder` (HW/vendor);
  0 drops observados.
- Interrupção da origem: o app registrou fim do stream, reconectou em 2 s e,
  com a origem ainda ausente, aguardou o limite de 30 s e reconectou em 4 s.
  Após reiniciar a fixture, o primeiro frame voltou em 834 ms.
- `KEEP_SCREEN_ON` estava presente durante a reprodução e ausente após Parar.
- Nenhum usuário, senha, URL autenticada ou URI apareceu nos logs filtrados.
- PSS do pacote debug ficou em torno de 49 MiB; não é comparável ao PSS do APK
  release.

Duas tentativas iniciais foram descartadas: uma usou fixture ainda ocupada por
sessão anterior e outra gerou URL concatenada no campo. Apenas a execução
limpa foi registrada.

**E05 — recriação de Activity.** Foi usada a grade do pacote isolado com duas
câmeras. A escala de fonte do sistema foi alterada temporariamente de 1,15 para
1,10 e restaurada para 1,15; a mudança é uma configuração real e foi revertida.

- A grade liberou os dois players (`Todos os players foram liberados`).
- A Activity recriada abriu vazia, sem players duplicados ou callbacks
  obsoletos.
- A grade não retoma a reprodução automaticamente; esse comportamento é
  requisito da Fase 02, não um defeito desta homologação.
- O valor original de `font_scale` foi confirmado após o teste.
- A tela individual também libera o player em `onDestroy`; não há retomada
  automática após recriação.

---

## 11. Perda de conectividade

**E06 — BLOCKED.** O tablet tinha apenas rota on-link para a sua sub-rede
`/24`, sem rota padrão. A estação de teste estava em outra sub-rede: o host
alcançava o tablet por roteamento, mas o tablet não alcançava o host. O caminho
de reprodução usava `adb reverse` sobre USB/loopback, que não é afetado pelo
Wi-Fi. Não havia um caminho bidirecional isolado que permitisse desligar o
Wi-Fi real do cliente sem alterar firewall, network segment, roteador ou proxy.

Por isso, não foi executado um falso teste de “queda de Wi-Fi” usando remoção
do `adb reverse`. A interrupção de origem do E04 é um evento diferente e não
foi contabilizada como E06. Nenhuma infraestrutura foi alterada.

---

## 12. H.265

**E07 — NOT TESTED.** Nenhuma origem H.265 real previamente autorizada foi
disponibilizada nesta atividade. Não foi acessada câmera de produção, URL
armazenada, credencial real ou NVR.

O resultado da Fase 01D permanece: H.265 Main 8 bits funcionou nas fixtures via
RTSP/TCP, em 480p/720p e no misto 3x H.264 + 1x HEVC. Isso não homologa uma
câmera real, Main10 ou perfis acima do declarado. A falha histórica continua sem
causa comprovada.

---

## 13. Segurança

- Nenhum código de produção foi alterado.
- 33 testes JVM aprovados; 0 falhas, 0 erros, 0 ignorados.
- O E04 usou Basic com credenciais sintéticas; a fixture registrou desafio e
  aceitação, sem imprimir o cabeçalho de autorização.
- Os logs filtrados do app não continham usuário, senha, URL autenticada ou URI
  de origem.
- Controles da 01C preservados: credencial por endpoint, sem fallback global,
  AES-256-GCM com AAD, suspensão após 401 conclusivo, RTSPS bloqueado antes do
  socket e sem downgrade.
- A matriz S01–S19 não foi repetida integralmente porque não houve alteração de
  código. O E04 cobre o caminho Basic e a recuperação autenticada.
- Riscos residuais de Gradle, Kotlin Gradle Plugin e Guava permanecem
  registrados; nenhuma dependência foi atualizada.

---

## 14. Correções realizadas

Nenhuma correção de código de produção foi necessária.

- O comportamento de recriação da grade (parar e não retomar) foi registrado
  como limitação de produto, não como defeito desta fase.
- A elevação de PSS em E02/E03 foi registrada e analisada; a liberação após a
  parada não sustenta a declaração de vazamento comprovado. Não foi feita
  alteração especulativa de buffers ou intervalos.
- O pacote isolado phase01e, a escala de fonte temporária e as fixtures são
  instrumentos de teste, não alterações do produto.

---

## 15. Testes automatizados e build

| Item | Resultado |
|---|---|
| Testes iniciais / novos / total | 33 / 0 / 33 |
| `./gradlew --offline :app:testDebugUnitTest` | 33 aprovados, 0 falhas, 0 erros, 0 ignorados |
| `./gradlew --offline :app:lintDebug` | 0 erros, 74 avisos |
| `./gradlew --offline :app:assembleDebug` | Sucesso; APK debug 13.178.647 bytes, SHA-256 `61bd00d3...` |
| `OFFLINE=1 scripts/build/build-apk.sh release` | Sucesso; release-test 1.602.189 bytes, SHA-256 `b1a790ecdf2278b3dba55e3280b486bbce405a20e22c39730a23a642171444ed` |
| Certificado | Android Debug; SHA-256 `88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620` |
| Package / namespace | `net.homepanellite.app` |
| Versão | `0.1.0-alpha.2` / versionCode 2 |
| APK instalado | `b1a790ec...`; nenhuma reinstalação necessária |
| Meta de tamanho | 1.602.189 bytes, abaixo de 5 MiB |
| Pacote isolado E04/E05 | `net.homepanellite.app.phase01e`; debug 13.093.139 bytes, SHA-256 `dcf51b849...` |

O build final coincide com o APK já instalado; não houve alteração funcional.
Nenhum teste novo foi criado; a cobertura existente foi preservada.

---

## 16. Classificação final

| Cenário | Classificação | Base |
|---|---|---|
| 2x720p6, 30 min | VALIDATED | 4 drops/22.265 acumulados; 0 erros/reconexões; 53,8 °C |
| 4x720p6, 30 min | VALIDATED com ressalva de memória | 5 drops/44.600 acumulados; 0 erros/reconexões; 66,1 °C; PSS pico 43,3 MiB |
| 6x360p6, 30 min | FUNCTIONAL | 16 drops/66.861 acumulados; 0 erros/reconexões; 67,3 °C; PSS pico 51,7 MiB; não recomendado contínuo |
| 6x720p6, 10 min | FUNCTIONAL / máximo observado | Sem soak de 30 min; não recomendado contínuo |
| Reprodução individual | PASS com ressalva | Pacote isolado; Basic; recuperação 2/4 s; sem exposição de credenciais |
| Recriação de Activity | PASS com limitação | Players liberados; sem duplicatas; sem retomada automática |
| Perda de Wi-Fi do cliente | BLOCKED | Sem caminho bidirecional isolado |
| H.265 real | NOT TESTED | Nenhuma origem autorizada |
| Segurança | PASS direcionado | 33 testes; Basic; logs; controles 01C |
| Liberação de recursos | PASS | PSS 28,1→23,9 MiB; KEEP_SCREEN_ON ausente |
| Maximizar/restaurar 2x/4x | PASS | 0 drops/erros; picos 48,9–52,9% e 66,5–69,8% |

**Perfil operacional recomendado no reference Android tablet:** 2x720p6. **4x720p6** é o limite
validado com monitoramento e ressalva de memória. **6x360p6** é funcional, mas
não recomendado para operação contínua. **6x720p6** não foi homologado em 30
min. **Não** se declara capacidade para 9 ou 12 streams.

---

## 17. Consolidação da Fase 01

| Fase | Estado | Evidência principal |
|---|---|---|
| 01A | Aprovada e integrada | Auditoria, testes e correções iniciais |
| 01B | Aprovada com ressalvas e integrada | Watchdog, backoff, ciclo de vida; T12 parcial, T13 bloqueado |
| 01C | Aprovada com ressalvas e integrada | 33 testes; Basic/Digest; credenciais por origem; RTSPS bloqueado |
| 01D | Aprovada com ressalvas e integrada | Capacidade, resolução/FPS, H.265 sintético, restauração |
| 01E | Aprovada com ressalvas, aguardando merge em `develop` | Soaks de 30 min; individual; Activity; E06 bloqueado; H.265 real não testado |

O motor de reprodução está homologado **com ressalvas** para o reference Android tablet. O MVP
CamDeck APP Standalone **não** está completo: cadastro, persistência de layouts,
rotação, Privacy Mode, M3U, Android TV e seleção de mainstream/substream são da
Fase 02. A Fase 02 não foi iniciada.

---

## 18. Documentação e evidências

Criados:

- `docs/audits/PHASE-01E-FINAL-VALIDATION.md`;
- `docs/android/PLAYBACK-VALIDATION.md`;
- `reports/phase01e/` com README, CSVs sanitizados e séries temporais;
- análise de soaks em `private/phase-01e/` (não versionada).

Atualizados: `AI-START.md`, `ROADMAP.md`, `CHANGELOG.md`,
`docs/android/CURRENT-STATUS.md`, `TESTING.md`, `PERFORMANCE.md`,
`PLAYBACK-RECOVERY.md`, `RTSP-COMPATIBILITY.md`, `DEVICES.md`,
`docs/audits/README.md`, `reports/README.md` e `README`/`README.pt-BR` quando
aplicável.

Evidências versionadas: resumos e séries temporais sanitizadas. Logs brutos,
APKs, capturas e dados de dispositivo permanecem fora do Git.

---

## 19. Rollback

- Git: `git revert` dos commits documentais desta fase, em ordem inversa.
- APK seguro da 01C: `private/phase-01d/artifacts/camdeck-01c-safe.apk`,
  SHA-256 `281f27cc...`.
- APK homologado da 01D/01E: `b1a790ec...`, instalado in-place; preferir este
  artefato para rollback operacional recente.
- O APK 01B não é rollback operacional porque pode reintroduzir credenciais
  globais.
- Dados, preferências, aliases do Keystore e registros cifrados não foram
  alterados.
- O pacote de teste phase01e foi removido ao final, sem afetar o app principal
  ou o pacote phase01c.

---

## 20. Pendências e próxima etapa

**Bloqueadores:** nenhum bloqueador crítico para revisão. E06 e E07 são
limitações externas concretas.

**Pendências:** E06 real, E07 real, investigação da memória de 6x360p6,
4x/6x 1080p, 8/9/12 streams, 30 FPS em grade, RTSPS, advisories de dependências
e retomada automática de reprodução.

**Próxima etapa:** recomendar exclusivamente a **Fase 02 — CamDeck APP
Standalone**, após revisão humana e merge. Não iniciar a Fase 02 nesta
atividade. A Fase 02 deve preservar: cadastro individual de câmeras, origens
independentes, credenciais isoladas por endpoint, seleção configurável de
mainstream/substream por contexto, escolha manual de stream, layouts, rotação
de câmeras, maximização, retomada automática configurável em primeiro plano,
reconexão indefinida para falhas transitórias, tratamento diferenciado de erros
permanentes, avaliação de jitter e operação independente do CamDeck Server.
Layouts de 9 e 12 câmeras permanecem planejados para clientes que os suportem;
suportar o layout não homologa a reprodução local simultânea.

Privacy Mode e exportação M3U permanecem requisitos oficiais do MVP e recebem
especificação nas fases correspondentes. Android TV, Launcher e Kiosk pertencem
à Fase 07. A conclusão da Fase 01 não desloca todos os requisitos do MVP para a
Fase 02.

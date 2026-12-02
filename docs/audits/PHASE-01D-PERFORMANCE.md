# Fase 01D — Desempenho, dimensionamento e compatibilidade de hardware

**Status:** FASE 01D — APROVADA COM RESSALVAS, AGUARDANDO MERGE EM DEVELOP.
**Data:** 25/11/2026.
**Branch:** `agents/phase-01d-performance`.
**Base:** `origin/develop` em `9f7fa6f`, merge do PR #3 da Fase 01C.
**APK medido (matriz):** release-test 1.602.189 bytes, SHA-256
`281f27cc4760511e08eabb422df957127ea8f4bd6cb44876c00d4d6663bb0fb6`.
**APK final instalado:** release-test 1.602.189 bytes, SHA-256
`b1a790ecdf2278b3dba55e3280b486bbce405a20e22c39730a23a642171444ed`.
**Hardware:** reference Android tablet (referência), Allwinner A133, 4 GB, Android 12/API 31.

Este relatório registra a execução e a aprovação da Fase 01D. Ele não promove
os resultados a requisito universal, não homologa a operação de 30 minutos e
não inicia a Fase 01E.

**Registro de aprovação:** 33 testes JVM aprovados; 0 erros e 74 avisos de
lint; 4 câmeras 720p6 validadas em teste curto e soak de 10 min; 6 câmeras como
máximo observado; H.265 funcional nas fixtures Main 8 bits; documentação de
desempenho e compatibilidade entregue; nenhuma alteração funcional do
aplicativo; nenhuma alteração de infraestrutura; riscos residuais de
dependências preservados.

---

## 1. Escopo executado

- Baseline controlado de 0, 1, 2, 3, 4 e 6 streams H.264.
- Comparação de resolução (360p, 480p, 720p, 1080p) e FPS (6, 10, 15, 25).
- Levantamento de decoders e teste H.265 via RTSP.
- Comparação de mainstream e substream.
- Ciclos de maximizar/restaurar com 4 e 6 câmeras.
- Soak curto de 10 minutos para 4 e 6 câmeras.
- Documentação `PERFORMANCE.md`, `DEVICES.md`, scripts e CSVs sanitizados.

Não foi implementada funcionalidade de produto, não houve atualização de
dependências, não houve alteração de identidade, assinatura, versão, firmware,
SELinux, GMS/GSF, Frigate, go2rtc, câmeras, firewall, network segment, DNS, VPN, virtualization host,
Gitea ou reverse proxy.

---

## 2. Git e base

Verificações executadas antes da implementação:

```text
git status --short --branch        working tree limpo
git fetch origin                   origin atualizado
git branch -avv                    develop e branches de fase presentes
git ls-remote --symref origin HEAD refs/heads/develop
git log --oneline -15 origin/develop
```

- `origin/HEAD` aponta para `develop`.
- O PR #3 foi integrado em `develop` pelo merge `9f7fa6f`.
- O HEAD aprovado da 01C (`b3aeaf8`) é ancestral de `origin/develop`.
- A fundação `2587b57` é ancestral de `origin/develop`.
- O requisito documental complementar da 01D veio pelo commit `80bfb7d`,
  integrado pelo PR #2.
- Não havia alterações inesperadas, stash ou commits locais não publicados.
- A branch de trabalho foi criada com
  `git switch --no-track -c agents/phase-01d-performance origin/develop`.
- Nenhum upstream foi apontado para `develop`.

- Commit de evidências e documentação: `392b38d`
  (`docs(phase-01d): record performance and compatibility results`).
- Commits de encerramento: `22b9d0a` (estado final), `78596bf` (equivalência das
  entradas do APK final) e `7d24dc9` (lista de encerramento).
- Antes desta consolidação, nenhum push havia sido executado.
- Consolidação da aprovação: commit final desta atividade, HEAD da branch
  publicado com refspec explícito e PR aberto para `develop`. O SHA remoto, o
  número e a URL do PR são registrados no relatório final.

O commit de evidências contém 60 arquivos: documentos, CSVs sanitizados,
scripts de medição e a opção offline do build. Nenhum arquivo em `android/app/src`
foi alterado.

---

## 3. Ambiente e preparação

| Item | Valor |
|---|---|
| Dispositivo | reference Android tablet, revisão de referência |
| SoC / CPU / GPU | Allwinner A133 / 4x Cortex-A53 / PowerVR GE8300 |
| RAM visível | 3.879.688 kB |
| Android / kernel | 12 / API 31 / Linux 5.4.161 |
| Tela | 1280x800, 180 dpi |
| Brilho | 255 (máximo) |
| Energia | USB conectado; bateria 49% → ~40% |
| Status térmico inicial | 0 |
| App instalado | `0.1.0-alpha.2` (versionCode 2) |
| APK medido | 1.602.189 bytes, SHA-256 `281f27cc...` |
| APK final instalado | 1.602.189 bytes, SHA-256 `b1a790ec...` |
| Certificado | Android Debug, SHA-256 `88fe1128...` |
| Pacotes 01C | `net.homepanellite.app.phase01c` e `.test` instalados e inativos |
| Decoder AVC | `c2.allwinner.avc.decoder` (HW/vendor, 16 instâncias declaradas) |
| Decoder HEVC | `c2.allwinner.hevc.decoder` (HW/vendor, 16 instâncias declaradas) |

O APK da 01C foi preservado antes de qualquer atualização. Não houve `pm clear`,
`adb uninstall` do app principal, remoção de dados, exclusão de alias do
Keystore ou alteração de preferências. `am force-stop` foi usado entre cenários
para obter processo e campo de URL limpos, preservando os dados.

Os pacotes de instrumentação da 01C não executaram processos durante os testes.
Nenhuma interferência mensurável foi atribuída a eles. O sistema mantinha os
serviços normais de mídia (`media.codec`, `media.swcodec`,
`android.hardware.media.aw.c2@1.0-service`) e cerca de 309 tarefas; GMS/GSF e
serviços do fabricante estavam ativos e não foram alterados.

---

## 4. Metodologia

Detalhes completos em [PERFORMANCE.md](../android/PERFORMANCE.md) e
[reports/phase01d](../../reports/phase01d/README.md). Resumo:

- H.264: fixtures `testsrc2` 60 s, Main 8 bits, sem áudio, GOP 2 s, RTP/TCP,
  MediaMTX 1.21.4 em loopback, uma origem por path.
- H.265: fixture Annex B local, Main 8 bits, com VPS/SPS/PPS no SDP e em banda,
  início em IDR, validada por FFmpeg no host.
- 60 s de aquecimento e 120 s de medição nos cenários principais; 600 s nos
  soaks; H.265 com 20 s de aquecimento e 90 s de medição.
- CPU de `/proc/<pid>/stat`, 1 amostra/s, normalizada para um núcleo
  (100% = um núcleo). O reference Android tablet tem quatro núcleos; 100% de um núcleo equivale
  matematicamente a 25% da capacidade agregada nominal. Essa conversão não
  representa disponibilidade real de CPU nem consumo total do sistema;
  decoders, drivers, frequência e temperatura podem limitar a capacidade.
- Benchmarks históricos com normalização não confirmada não são comparados
  diretamente. A seção 11 de `PERFORMANCE.md` trata os valores apenas como
  referência.
- PSS/RSS de `dumpsys meminfo`; temperatura do HAL a cada 5 s; frames e
  primeiro frame pelo Media3.
- 2 câmeras: três repetições; demais: uma execução, salvo os soaks.
- Entre cenários, recuperação térmica até a faixa de 46–50 °C quando possível.

Limitações: fixture sintética, um dispositivo, sem captura de pacotes, sem
áudio, sem UDP, sem câmera real e sem soak de 30 min.

---

## 5. H.264 — resultados

Perfil: 1280x720, 6 FPS, ~798 kbps, H.264 Main, `c2.allwinner.avc.decoder`.

| Streams | CPU média | CPU p95 | CPU pico | PSS médio | Temp. CPU máx. | 1º frame máx. | Drops | Reconex. | Classificação |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 0 (foreground) | 3,80% | 9,17% | 10,20% | 18,4 MiB | 46,3 °C | — | 0 | 0 | FUNCTIONAL |
| 0 (background) | 0,87% | 5,32% | 7,07% | 18,2 MiB | 45,4 °C | — | 0 | 0 | FUNCTIONAL |
| 1 | 18,53% | 32,50% | 34,45% | 24,2 MiB | 47,8 °C | 1.507 ms | 0 | 0 | FUNCTIONAL |
| 2 (r1) | 27,17% | 35,03% | 36,39% | 25,0 MiB | 48,9 °C | 2.443 ms | 0 | 0 | VALIDATED |
| 2 (r2) | 35,89% | 54,19% | 58,24% | 25,3 MiB | 51,3 °C | 2.057 ms | 0 | 0 | VALIDATED (variação) |
| 2 (r3) | 27,34% | 35,90% | 39,09% | 25,1 MiB | 49,7 °C | 2.282 ms | 0 | 0 | VALIDATED |
| 3 | 53,02% | 68,79% | 73,89% | 28,3 MiB | 55,8 °C | 2.099 ms | 0 | 0 | FUNCTIONAL |
| 4 | 59,13% | 73,86% | 82,49% | 31,1 MiB | 58,2 °C | 2.572 ms | 0 | 0 | VALIDATED |
| 6 | 84,41% | 98,11% | 104,85% | 32,1 MiB | 66,3 °C | 2.802 ms | 0 | 0 | FUNCTIONAL |

Observações:

- A r2 de duas câmeras foi a execução de maior consumo (média 35,89%, picos de
  54–58%), sem drop, erro ou reconexão. A causa não foi isolada; houve também
  maior carga de sistema registrada, mas a correlação não prova a origem. A
  execução não foi excluída. As três execuções e a mediana (27,34%) estão no
  CSV.
- A meta herdada de CPU abaixo de 35% de um núcleo foi atendida por 2 câmeras.
  3, 4 e 6 câmeras ficaram acima dela.
- 4 e 6 câmeras funcionaram com o decoder de hardware, zero drops e zero
  reconexões **no teste curto de 120 s**. No soak de 10 min, 4 câmeras tiveram
  2 drops e 6 câmeras tiveram 13 drops; em ambos, zero erros e zero
  reconexões.
- 6 câmeras 720p6 usaram cerca de 84% de um núcleo em média, com picos acima de
  100%. A margem para o sistema é pequena. Esse é o **máximo observado e
  testado**, não um limite físico comprovado, e não é a recomendação para
  operação contínua. A elevação de PSS no soak não é vazamento comprovado.
  6 câmeras 360p6 são funcionais em teste curto e candidatas a recomendação
  após homologação prolongada. Nove e doze câmeras não foram testadas.

---

## 6. Resolução e FPS

Uma câmera, H.264 Main, 6 FPS salvo indicação:

| Cenário | CPU média | CPU pico | PSS médio | Temp. CPU máx. | Drops |
|---|---:|---:|---:|---:|---:|
| 640x360, 6 FPS, 237 kbps | 17,00% | 32,76% | 22,5 MiB | 49,6 °C | 0 |
| 1280x720, 6 FPS, 798 kbps | 18,53% | 34,45% | 24,2 MiB | 47,8 °C | 0 |
| 1920x1080, 6 FPS, 1.138 kbps | 19,94% | 36,30% | 22,4 MiB | 49,8 °C | 0 |
| 1280x720, 15 FPS, 1.206 kbps | 24,93% | 41,01% | 23,0 MiB | 49,5 °C | 1 |
| 1280x720, 25 FPS, 1.509 kbps | 30,87% | 45,92% | 23,9 MiB | 52,1 °C | 0 |

- Resolução teve impacto modesto a 6 FPS (cerca de 3 p.p. entre 360p e 1080p).
- FPS teve impacto maior (cerca de 12 p.p. entre 6 e 25 FPS em 720p).
- O PSS não variou de forma monotônica com a resolução.
- 4x/6x 1080p, 4x/6x 15/25 FPS e 10 FPS em 720p não foram executados; ficam
  como NOT TESTED.

---

## 7. H.265

O inventário e o teste estão detalhados em
[PERFORMANCE.md](../android/PERFORMANCE.md#7-h265--hevc). Resumo:

- `c2.allwinner.hevc.decoder`: HW/vendor, Main 5.2, 16 instâncias declaradas.
- Fixture HEVC Main 8 bits, 480p6 e 720p6, VPS/SPS/PPS no SDP e em banda.
- 480p6: primeiro frame 950 ms, 0 drops, 0 erros, CPU 18,12%, 49,9 °C.
- 720p6: primeiro frame 829 ms, 3 drops, 0 erros, CPU 18,60%, 50,2 °C.
- 3x H.264 720p6 + 1x HEVC 720p6: 120 s, 0 drops, 0 erros, 0 reconexões,
  CPU 58,50%, 60,5 °C.

A falha histórica com H.265 704x480 de uma câmera real não foi reproduzida e
não teve causa provada. O teste demonstra a stack **nas fixtures Main 8 bits
utilizadas**; não homologa universalmente H.265, outras câmeras, Main10,
parâmetros somente fora de banda ou relays.
O relay HEVC por MediaMTX a partir de MP4 em loop foi descartado porque o FFmpeg
do host perdeu referências; não é evidência contra o app ou o hardware.

---

## 8. Soaks de 10 minutos

### 8.1 Quatro câmeras H.264 720p6

600 s após 60 s de aquecimento:

| Métrica | Valor |
|---|---:|
| CPU média / p95 / pico | 55,84% / 71,37% / 80,21% |
| PSS início / fim / máximo | 28,3 / 30,1 / 33,7 MiB |
| Temperatura CPU máxima | 62,7 °C |
| Temperatura GPU máxima | 58,3 °C |
| Frames descartados | 2 |
| Reconexões / erros | 0 / 0 |
| Status térmico | 0 |
| Crash / ANR | nenhum |

A memória não cresceu de forma contínua. O cenário sustenta a classificação
VALIDATED para 4 câmeras em teste de 10 min.

### 8.2 Seis câmeras H.264 720p6

600 s após 60 s de aquecimento:

| Métrica | Valor |
|---|---:|
| CPU média / p95 / pico | 81,79% / 95,49% / 102,63% |
| PSS início / fim / máximo | 31,4 / 37,5 / 38,7 MiB |
| Temperatura CPU máxima | 70,1 °C |
| Temperatura GPU máxima | 65,1 °C |
| Frames renderizados | 23.721 |
| Frames descartados | 13 (0,05%) |
| Reconexões / erros | 0 / 0 |
| Status térmico | 0 |
| Crash / ANR | nenhum |

O PSS subiu 6,1 MiB em 10 min, sem platô demonstrado. A elevação **não constitui
vazamento comprovado**. A temperatura máxima ficou cerca de 5 °C abaixo do
limiar de 75 °C do HAL. O cenário é **FUNCTIONAL (máximo observado e testado)**,
não um limite físico comprovado e não a recomendação operacional; um soak de
30 min é necessário para separar alocação inicial de crescimento contínuo.
6 câmeras 360p6 são funcionais em teste curto e candidatas a recomendação
operacional somente após esse soak.

---

## 9. Mainstream e substream

| Cenário | CPU média | CPU pico | PSS médio | Temp. CPU máx. | Drops |
|---|---:|---:|---:|---:|---:|
| 4x 640x360, 6 FPS | 49,86% | 69,14% | 29,3 MiB | 55,2 °C | 0 |
| 4x 1280x720, 6 FPS | 59,13% | 82,49% | 31,1 MiB | 58,2 °C | 0 |
| 6x 640x360, 6 FPS | 63,76% | 78,40% | 29,6 MiB | 60,2 °C | 2 |
| 6x 1280x720, 6 FPS | 84,41% | 104,85% | 32,1 MiB | 66,3 °C | 0 |

O substream 360p reduziu a CPU em cerca de 9 p.p. com 4 câmeras e 20 p.p. com
6 câmeras. Em uma célula de 426x400, 640x360 é adequado; 720p é reduzido e
consome mais sem ganho proporcional. A recomendação é mainstream em tela cheia
e grades de 1–4, substream em grades de 6 e em aparelhos com pouca margem.
6x 360p6 é funcional em teste curto e candidato a recomendação operacional após
soak de 30 min. A seleção automática não foi implementada; ela é requisito da
Fase 02, com escolha manual e sem transcodificação.

A tela tem 1280x800. Decodificar 1080p para uma área menor não eliminou o custo:
19,94% contra 18,53% com 720p e 6 FPS. A diferença foi pequena nessa faixa, mas
não foi testada em grade.

---

## 10. Restauração da grade

### 10.1 Quatro câmeras

| Ciclo | Pico na restauração (15 s) | PSS máx. | Temp. CPU máx. | 1º frame dos slots | Erros | Reconex. |
|---:|---:|---:|---:|---|---:|---:|
| 1 | 71,09% | 28,5 MiB | 58,7 °C | 878–1.499 ms | 0 | 0 |
| 2 | 86,33% | 30,7 MiB | 58,3 °C | 859–1.471 ms | 0 | 0 |
| 3 | 73,77% | 31,0 MiB | 57,0 °C | 857–2.551 ms | 0 | 0 |

### 10.2 Seis câmeras

| Ciclo | Pico na restauração (15 s) | PSS máx. | Temp. CPU máx. | 1º frame dos slots | Erros | Reconex. |
|---:|---:|---:|---:|---|---:|---:|
| 1 | 104,20% | 33,4 MiB | 65,8 °C | 861–2.392 ms | 0 | 0 |
| 2 | 126,79% | 32,0 MiB | 64,3 °C | 866–2.512 ms | 0 | 0 |

A restauração recria os slots liberados sem o escalonamento de 700 ms da
inicialização. Todos os slots voltaram, sem falha de alocação, crash ou ANR.
O pico de 6 câmeras corresponde a 31,7% da capacidade dos quatro núcleos. No
APK final instalado, um ciclo adicional mediu pico de 83,45%, sem erro ou
reconexão; a dispersão entre ciclos é registrada.

**Decisão:** nenhuma alteração de código foi feita. O pico de 4 câmeras
(86,33%) ficou na faixa do pico operacional; o de 6 câmeras (126,79%) não causou
falha e a restauração é mais rápida que a inicialização. Alterar o escalonamento
exigiria novo artefato e nova validação sem um defeito demonstrado. A decisão
pode ser revista em outra fase ou em outro dispositivo.

---

## 11. Consumo incremental e limites

- 0→1: +14,73 p.p. de CPU e +5,8 MiB de PSS.
- 1→2: +8,64 p.p. e +0,8 MiB.
- 2→3: +25,85 p.p. e +3,3 MiB.
- 3→4: +6,11 p.p. e +2,8 MiB.
- 4→6: +25,28 p.p. e +1,0 MiB para duas câmeras adicionais.

O crescimento não é linear e não foi extrapolado para 9 ou 12. O limite
observado foi de CPU/temperatura, não de instâncias declaradas: o Android
declara 16 instâncias AVC/HEVC, mas 6 já consomem a maior parte de um núcleo.
Não há evidência para 9 ou 12 decoders locais no reference Android tablet. O CamDeck Server não
comporá mosaicos, não transcodificará e não gerará Birdseye no MVP. Uma origem
externa que já forneça um mosaico pode ser cadastrada quando compatível;
Frigate Birdseye é uma origem externa opcional, não uma dependência obrigatória.
Nove e doze câmeras permanecem não testadas.

---

## 12. Otimizações e código

Nenhuma alteração funcional foi feita nesta fase.

Avaliações:

1. **Restauração escalonada:** medida e não adotada; ver seção 10.
2. **`DecoderCounters`:** na Media3 1.4.1, `ensureUpdated()` existe, mas o
   bytecode é um método sincronizado vazio; os campos são inteiros públicos. A
   leitura sem chamada não perde atualização por uma API intermediária. Não
   houve inconsistência observada nos contadores em dispositivo. Nenhuma
   alteração foi feita.
3. **Logs e callbacks:** `MSTATS` a cada 5 s e overlay a cada 1 s. O app ocioso
   em primeiro plano usou 3,80% de um núcleo e 18,4 MiB; não foi identificado
   desperdício que justificasse mudança.
4. **Players inativos:** `onStop`, `stopAll` e a troca de slots liberam players,
   superfícies e callbacks. Não foi observado player órfão, decoder preso ou
   crescimento contínuo de PSS.

Não foram alterados buffers, timeouts do watchdog, intervalos de 700 ms,
credenciais, criptografia, assinatura ou dependências de produção.

---

## 13. Segurança

- Nenhum arquivo de código de produção foi alterado.
- Os 33 testes JVM existentes passaram, incluindo isolamento de credenciais,
  URL, AES-GCM, enquadramento RTSP e classificação de falhas.
- Os controles da 01C permanecem no APK: credencial por origem, sem fallback
  global, Basic/Digest, suspensão após 401 conclusivo, bloqueio de RTSPS e
  ausência de downgrade.
- Os cenários de dispositivo desta fase usaram origens anônimas em loopback.
  Não foram usadas credenciais reais.
- A grade exercitou criação, liberação, maximização, restauração, segundo plano
  e parada sem erro de sessão, reconexão indevida ou log com URL/credencial.
- Nenhum log desta fase foi publicado; os CSVs contêm apenas métricas.
- Nenhuma dependência foi atualizada. Permanecem os riscos residuais de Gradle,
  Kotlin Gradle Plugin e Guava registrados em `DEPENDENCIES.md`.
- Não houve regressão de segurança identificada nos cenários afetados.

Riscos residuais: RTSP em claro, RTSPS bloqueado, H.265 de câmera real não
homologado e o próprio limite de um dispositivo de teste.

---

## 14. Testes automatizados

| Item | Resultado |
|---|---|
| Testes JVM iniciais | 33 |
| Testes novos | 0 |
| Total | 33 |
| Aprovados | 33 |
| Falhas / erros / ignorados | 0 / 0 / 0 |
| Comando | `./gradlew --offline :app:testDebugUnitTest` |

Os XML em `android/app/build/test-results/testDebugUnitTest/` foram lidos no
encerramento. Nenhum teste foi removido ou desabilitado.

Testes de dispositivo desta fase: cenários de grade, H.265, maximização,
restauração, segundo plano, parada e soaks. Eles não substituem a matriz de
segurança da 01C.

---

## 15. Build e artefatos

| Item | Resultado |
|---|---|
| `./gradlew --offline :app:testDebugUnitTest` | 33 aprovados, 0 falhas, 0 erros, 0 ignorados |
| `./gradlew --offline :app:lintDebug` | 0 erros, 74 avisos |
| `./gradlew --offline :app:assembleDebug` | Sucesso; APK debug 13.178.647 bytes, SHA-256 `61bd00d35d6d4c537fdda8a54eb41ac1515b136ef445c9da57cb93093d3f8d11` |
| `OFFLINE=1 scripts/build/build-apk.sh release` | Sucesso; release-test 1.602.189 bytes, SHA-256 `b1a790ecdf2278b3dba55e3280b486bbce405a20e22c39730a23a642171444ed` |
| Certificado | Android Debug; SHA-256 `88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620` |
| Package / namespace | `net.homepanellite.app` |
| Versão | `0.1.0-alpha.2` / versionCode 2 |
| APK usado na matriz | `281f27cc...` |
| APK final instalado | `b1a790ec...`; `firstInstallTime` preservado, atualização in-place em 25/11/2026 |
| Equivalência | 357 entradas idênticas; **não binariamente idênticos**; diferença no bloco de assinatura/empacotamento |
| Cenários repetidos no APK final | 4x720p6 120 s, 6x720p6 120 s e um ciclo de restauração de 6 câmeras |
| Meta de tamanho | 1.602.189 bytes, abaixo de 5 MiB |

O APK de 01C e o reconstruído têm o mesmo tamanho e as 357 entradas
idênticas; o SHA-256 difere apenas pelo bloco de assinatura/metadados de
empacotamento. O APK final foi instalado e confirmou 4 e 6 câmeras
e a restauração. O script de build recebeu a opção opcional `OFFLINE=1`, sem
alterar o comportamento padrão.

---

## 16. Documentação criada e atualizada

Criados:

- `docs/android/PERFORMANCE.md`;
- `docs/compatibility/DEVICES.md`;
- `docs/audits/PHASE-01D-PERFORMANCE.md`;
- `reports/phase01d/` com CSVs, scripts e instruções.

Atualizados: `AI-START.md`, `ROADMAP.md`, `CHANGELOG.md`,
`docs/android/CURRENT-STATUS.md`, `docs/android/TESTING.md`,
`docs/android/PLAYBACK-RECOVERY.md`, `docs/android/RTSP-COMPATIBILITY.md`,
`docs/audits/README.md` e a seção de desempenho da especificação, quando
aplicável.

---

## 17. Classificação final

| Cenário | Classificação | Base |
|---|---|---|
| 1x H.264 720p6 | FUNCTIONAL | Uma execução de 120 s; histórico corrobora |
| 2x H.264 720p6 | VALIDATED | Três execuções de 120 s; 0 drops/erros/reconexões |
| 3x H.264 720p6 | FUNCTIONAL | Uma execução de 120 s; acima da meta de CPU |
| 4x H.264 720p6 | VALIDATED | 120 s + soak de 10 min |
| 6x H.264 720p6 | FUNCTIONAL | 120 s + soak de 10 min; máximo observado e testado, não limite físico; PSS 31,4→37,5 MiB e 70,1 °C |
| 4x H.264 360p6 | FUNCTIONAL | Uma execução de 120 s |
| 6x H.264 360p6 | FUNCTIONAL | Uma execução de 120 s; candidato a recomendação após soak de 30 min |
| 1x 1080p6 | FUNCTIONAL | Uma execução de 120 s |
| 1x 720p15/25 | FUNCTIONAL | Uma execução de 120 s cada |
| 1x HEVC 480p6 / 720p6 | FUNCTIONAL | 90 s cada, fixture local |
| 3x H.264 + 1x HEVC 720p6 | FUNCTIONAL | Uma execução de 120 s |
| Restauração 4/6 | FUNCTIONAL | 3 e 2 ciclos; sem falha, mas pico de CPU |
| H.265 de câmera real | NOT TESTED | Origem histórica não disponível |
| 4x/6x 1080p, 8/9/12 streams, 30 FPS em grade | NOT TESTED | Fora da matriz executada |

Capacidade máxima observada e testada: **6 streams H.264 720p6** (funcional em
120 s e soak de 10 min), **não um limite físico comprovado**, e **4 streams
mistos (3x H.264 + 1x HEVC)**. Capacidade operacional recomendada: **2 streams
720p6** para a meta herdada; **4 streams 720p6** como limite validado com
ressalva; **6 streams 360p6** como candidato para grade de 6, após homologação
prolongada. Nove e doze streams locais permanecem não testados.

---

## 18. Rollback

Git:

```bash
git revert <commit-documental> <commit-de-evidencias>
```

Como não houve alteração de código de produção, o rollback documental não
restaura comportamento anterior. O APK seguro da 01C permanece em
`private/phase-01d/artifacts/camdeck-01c-safe.apk`, SHA-256
`281f27cc...`, e pode ser instalado in-place com `adb install -r` se uma
atualização futura for autorizada. O APK 01B não é rollback operacional porque
reintroduz credenciais globais.

Os dados do app, preferências, aliases e registros cifrados não foram alterados.
A compatibilidade de dados entre 01C, 01D e builds futuros do mesmo
applicationId/assinatura é preservada.

---

## 19. Pendências e riscos

- Soak de 30 min intocado: Fase 01E.
- Tendência de PSS em operação prolongada: Fase 01E.
- H.265 de câmera real, Main10 e relays: sem homologação.
- 4x/6x 1080p, 8/9/12 streams, 30 FPS em grade: não testados.
- O pico de restauração com 6 câmeras pode justificar escalonamento futuro em
  hardware mais fraco.
- RTSP em claro e RTSPS bloqueado permanecem riscos de segurança documentados.
- Dependências com advisories permanecem fixadas; atualização exige fase e
  regressão próprias.
- Um dispositivo não define requisito universal.

## 20. Próxima etapa

Recomenda-se exclusivamente a **Fase 01E — Homologação final e estabilidade
prolongada**, sem iniciar sua execução:

- soak de pelo menos 30 min com 2x 720p6;
- soak de pelo menos 30 min com 4x 720p6;
- soak de pelo menos 30 min com 6x 360p6, se houver condições seguras;
- avaliação da tendência de PSS;
- monitoramento térmico durante os soaks;
- reprodução individual;
- recriação da Activity;
- perda isolada de conectividade do cliente;
- H.265 com câmera real autorizada, se disponível;
- preservação dos controles de segurança da Fase 01C.

Não realizar soak de 6x 720p6 apenas para comprovar capacidade máxima.
Priorizar configurações candidatas a operação contínua. Não iniciar a Fase 02,
o CamDeck Server, o CamDeck Web ou Android TV.

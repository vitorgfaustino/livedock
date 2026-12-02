# LiveDock APP: desempenho, dimensionamento e compatibilidade

**Fase:** 01D — Desempenho, dimensionamento e compatibilidade de hardware
**Data das medições:** 25/11/2026
**Aplicativo medido:** LiveDock APP `0.1.0-alpha.2` (versionCode 2)
**Pacote e namespace medidos:** `net.homepanellite.app` (histórico; a identidade
atual é `app.livedock.android`, Fase 07E)
**Nota de identidade:** as medições desta fase foram executadas antes da troca
de pacote. Não foram repetidas no pacote `app.livedock.android`.
**Dispositivo de referência:** reference Android tablet, revisão de referência
**APK release-test medido (matriz):** 1.602.189 bytes, SHA-256
`281f27cc4760511e08eabb422df957127ea8f4bd6cb44876c00d4d6663bb0fb6`
**APK release-test final instalado:** 1.602.189 bytes, SHA-256
`b1a790ecdf2278b3dba55e3280b486bbce405a20e22c39730a23a642171444ed`.
Os APKs **não são binariamente idênticos**. As 357 entradas são idênticas; o
SHA-256 difere pelo bloco de assinatura/metadados de empacotamento. A matriz
foi executada no APK `281f27cc...`; o APK final foi instalado e repetiu 4x720p6,
6x720p6 e um ciclo de restauração de 6 câmeras (seção 5.2).
**Status:** Fase 01D aprovada com ressalvas; **Fase 01E aprovada com ressalvas
em 25/11/2026 e integrada em `develop` pelo PR #5**. Os soaks prolongados estão
registrados na seção 12; a Fase 02 não foi iniciada.
**Nota:** medições históricas do motor Media3 1.4.1. A Fase 06A atualizou para
Media3 1.8.0 e `compileSdk` 35; os números não foram remedidos nessa versão.
A Alpha.3A (27/11/2026) alterou a política de perfis, áudio e recuperação, mas
não executou novas medições de CPU, PSS, threads ou conexões. Os valores deste
documento permanecem como linha de base para a comparação da Alpha.3D; ver
[ALPHA-03A-PLAYBACK.md](../audits/ALPHA-03A-PLAYBACK.md).

A Alpha.3B (27/11/2026) modernizou a interface e limitou a grade a 6 players
ativos, com paginação nos layouts 9/12. Uma amostra curta no APK debug, com 6
streams H.264 640x360@6 e estatísticas desativadas, mediu CPU de
aproximadamente 106% de um núcleo (`top`, amostra única) e PSS de 73,5 MiB /
RSS de 185,6 MiB. A amostra de 63,3 °C veio de
`/sys/class/thermal/thermal_zone0` (`cpu_thermal_zone`), não da bateria ou GPU.
A amostra não é soak, não mediu temperatura de forma contínua e não deve ser
comparada como regressão com os soaks históricos de 30 minutos. Ver
[ALPHA-03B-ANDROID-UX.md](../audits/ALPHA-03B-ANDROID-UX.md).

**Aprovação:** 33 testes JVM aprovados, 0 erros e 74 avisos de lint; 2 câmeras
720p6 validadas em 30 min; 4 câmeras 720p6 validadas em 30 min com ressalva de
memória; 6 câmeras 360p6 FUNCTIONAL, não recomendadas para operação contínua;
6 câmeras 720p6 como máximo observado em 10 min; H.265 funcional nas fixtures
Main 8 bits; documentação de desempenho e compatibilidade entregue; nenhuma
alteração funcional do aplicativo nem de infraestrutura; riscos residuais de
dependências preservados.

Este documento descreve o que foi medido no dispositivo de referência. Ele não
estabelece requisito universal de CPU, RAM, rede ou quantidade de câmeras para
outros aparelhos. Desempenho depende da quantidade de streams simultâneos, do
codec, da resolução, do FPS, do bitrate, do decoder disponível, da tela e das
condições térmicas.

Os números marcados como **históricos** vieram de artefatos e métodos
anteriores. Eles são apresentados separadamente e não foram reclassificados como
resultado desta fase.

---

## 1. Classificação usada

As classificações abaixo foram definidas antes da interpretação dos resultados.

| Classificação | Critério |
|---|---|
| **VALIDATED** | Cenário aprovado em teste controlado de pelo menos 120 s, sem reconexões, sem erro de decoder, sem crash/ANR e com status térmico 0; quando indicado, confirmado por soak de 10 min. |
| **FUNCTIONAL** | Reproduziu no teste curto, mas não tem repetição, duração ou cobertura suficiente para homologação. |
| **DEGRADED** | Reproduziu com frames descartados relevantes, reconexões, buffering, aquecimento fora do padrão observado ou outra limitação mensurável. |
| **UNSUPPORTED** | Incompatibilidade reproduzida e atribuída ao cenário testado. |
| **BLOCKED** | O ambiente ou a fixture impediu uma conclusão válida. |
| **NOT TESTED** | Não executado nesta fase. |

Separações obrigatórias:

- **capacidade máxima observada:** maior combinação que reproduziu no teste;
- **capacidade operacional recomendada:** combinação que preserva margem de CPU,
  memória e temperatura para uso contínuo;
- **homologação em teste curto:** 120 s a 10 min, neste documento;
- **homologação em operação prolongada:** 30 min ou mais, reservada à Fase 01E.

Sucesso momentâneo não é homologação prolongada. Um cenário funcional pode ser
classificado como **FUNCTIONAL** mesmo com 0 frames descartados.

---

## 2. Hardware de referência

| Item | Valor |
|---|---|
| Fabricante / modelo | reference Android tablet / reference Android tablet |
| Revisão de hardware | referência |
| SoC | Allwinner A133 |
| CPU | 4x ARM Cortex-A53, ARM64 |
| GPU | Imagination PowerVR GE8300 |
| RAM | 4 GB nominal, 3.879.688 kB visíveis em `/proc/meminfo` |
| Armazenamento | 64 GB nominal; `/data` em F2FS |
| Tela | 1280 x 800, densidade 180 dpi |
| Android | 12 / API 31 |
| Kernel | Linux 5.4.161 |
| Firmware | V1.04_20230703 |
| Bootloader | bloqueado; Verified Boot green |
| SELinux | Enforcing |
| Root | não |
| Assinatura do app | Android Debug (somente teste) |

Condições registradas: tablet em modo paisagem, brilho no máximo (255), tela
ligada, USB conectado, bateria entre 49% e 35% durante a campanha, temperatura
ambiente não controlada, status térmico 0 no início da maioria dos cenários.
O sistema tinha cerca de 309 tarefas, com GMS/GSF e serviços do fabricante
ativos; eles não foram alterados nem “debloatados”. A carga total do sistema
foi registrada em `/proc/stat` e está nos CSVs. Nenhuma frequência de CPU/GPU,
firmware, SELinux, GMS/GSF ou configuração de segurança foi alterada.

### 2.1 Decoders declarados pelo Android

Inventário obtido por `MediaCodecList` no aplicativo e conferido em
`dumpsys media.player`:

| Codec | Decoder | Natureza | Instâncias declaradas | Faixa declarada |
|---|---|---|---:|---|
| H.264/AVC | `c2.allwinner.avc.decoder` | hardware/vendor | 16 | 320x240 a 2048x2048 |
| H.265/HEVC | `c2.allwinner.hevc.decoder` | hardware/vendor | 16 | 192x160 a 1920x1072; Main 5.2 |
| H.264/AVC | `c2.android.avc.decoder` | software | 16 | 2x2 a 2048x2048 |
| H.265/HEVC | `c2.android.hevc.decoder` | software | 16 | 2x2 a 2048x2048 |

A capacidade declarada não é homologação. O aplicativo não habilita fallback
permanente para software; os cenários abaixo usaram o decoder de hardware
`c2.allwinner.avc.decoder` ou `c2.allwinner.hevc.decoder`.

### 2.2 Sensores de temperatura

`dumpsys thermalservice` identifica os nomes `cpu_thermal_zone` e
`gpu_thermal_zone` no HAL. Os valores são registrados com esses nomes. O
firmware é a fonte dos rótulos; esta fase não provou a posição física de cada
sensor. A bateria foi lida separadamente em `dumpsys battery`.

---

## 3. Metodologia

### 3.1 Artefato e preservação

- O APK instalado foi extraído por `pm path` e conferido por SHA-256 antes da
  campanha.
- `adb shell am force-stop` foi usado entre cenários para garantir campo de URL
  vazio, processo novo e nenhum player remanescente. Não houve `pm clear`, nem
  remoção de dados, preferências, aliases ou chaves.
- Os pacotes de instrumentação `net.homepanellite.app.phase01c` e
  `net.homepanellite.app.phase01c.test` permaneceram instalados e inativos.
  Nenhum processo desses pacotes foi observado durante os benchmarks.
- O APK seguro da Fase 01C foi preservado fora do Git com o mesmo SHA-256.

### 3.2 Fixtures

As fontes foram sintéticas, locais e independentes, sem câmera de produção:

- H.264 e H.265 gerados com FFmpeg 9.0.1 externo a partir de `testsrc2`, com
  movimento contínuo, 8 bits, 4:2:0, sem áudio, perfil Main e GOP de 2 s.
- H.264 publicado por MediaMTX 1.21.4 em `127.0.0.1:8554`, uma origem por path,
  com RTP intercalado em TCP. As múltiplas câmeras de um mesmo cenário usaram o
  mesmo arquivo de fixture em paths independentes: são conexões, players e
  decoders independentes, mas não quatro conteúdos visualmente distintos.
- H.265 servido por fixture RTSP local que inicia no primeiro access unit,
  inclui VPS/SPS/PPS no SDP e em banda e usa um pacote intercalado por NAL.
  Antes do teste no tablet, a fixture foi decodificada por FFmpeg no host.
- Acesso do tablet por `adb reverse` em portas de teste. Nenhum endereço de
  produção foi usado.

Parâmetros efetivos:

| Fixture | Codec/perfil | Resolução | FPS | Bitrate médio medido | GOP |
|---|---|---|---:|---:|---:|
| `h264_360p6` | H.264 Main, level 3.0 | 640x360 | 6 | 237 kbps | 12 |
| `h264_480p6` | H.264 Main, level 3.1 | 854x480 | 6 | 390 kbps | 12 |
| `h264_720p6` | H.264 Main, level 3.1 | 1280x720 | 6 | 798 kbps | 12 |
| `h264_720p10` | H.264 Main, level 3.1 | 1280x720 | 10 | 1.002 kbps | 20 |
| `h264_720p15` | H.264 Main, level 3.2 | 1280x720 | 15 | 1.206 kbps | 30 |
| `h264_720p25` | H.264 Main, level 3.2 | 1280x720 | 25 | 1.509 kbps | 50 |
| `h264_1080p6` | H.264 Main, level 4.0 | 1920x1080 | 6 | 1.138 kbps | 12 |
| `hevc_480p6` | HEVC Main | 854x480 | 6 | 300 kbps | 12 |
| `hevc_720p6` | HEVC Main | 1280x720 | 6 | 600 kbps | 12 |

Bitrate médio é tamanho do arquivo x 8 / 60 s. Não é captura de tráfego do
tablet. O bitrate instantâneo varia em torno da média.

### 3.3 Aquecimento, duração e repetição

- Cenários principais: 60 s de aquecimento, 120 s de medição.
- 1 câmera: uma execução válida de 120 s (sem repetição).
- 2 câmeras: três execuções de 120 s.
- 3, 4 e 6 câmeras: uma execução de 120 s por configuração principal.
- H.265: 20 s de aquecimento e 90 s de medição por stream; misto com 60/120 s.
- Soak curto: 60 s de aquecimento e 600 s de medição.
- Entre cenários, o tablet descansou até a temperatura cair, em geral para
  46–50 °C. O valor inicial de cada execução está no CSV.
- Não houve interação durante as janelas de medição; o teclado foi ocultado
  antes do aquecimento.

### 3.4 CPU

- Fonte: `/proc/<pid>/stat`, campos `utime + stime`.
- Amostragem: uma leitura por segundo, por meio de uma shell ADB.
- Normalização: **100% = um núcleo saturado**.
- O reference Android tablet tem **quatro núcleos**. Matematicamente, 100% de um núcleo
  equivale a 25% da capacidade agregada nominal de quatro núcleos; 80% de um
  núcleo equivale a 20%.
- Essa conversão é apenas aritmética. Ela **não representa disponibilidade real
  de CPU nem o consumo total do sistema**. Decoders, drivers, frequências,
  temperatura e outros processos podem limitar a capacidade
  independentemente desse percentual.
- A fórmula de 100% por núcleo é a mesma atribuída à Fase 01B. Ainda assim,
  artefato, fixture e janela de amostragem diferem; os valores históricos não
  são tratados como comparação direta.
- Não são comparados diretamente benchmarks históricos cuja normalização não
  possa ser confirmada. Eles aparecem apenas como referência na seção 11.
- São apresentados média, mediana, p95 e pico das amostras de 1 s.
- A carga total do sistema foi lida de `/proc/stat` e é apresentada apenas como
  contexto; ela inclui GMS e demais processos.
- O processo `mediacodec` do HAL é separado do processo do aplicativo. O CPU do
  app não representa todo o custo de decodificação do sistema.

### 3.5 Memória

- PSS, RSS, heap Java, heap nativo e gráficos: `dumpsys meminfo`.
- PSS amostrado a cada 10 s; os valores da tabela são média e máximo da janela.
- `MemAvailable`, swap e zram: `/proc/meminfo` e `dumpsys meminfo`.
- O PSS do aplicativo não inclui todo o consumo do serviço `media.codec`, dos
  buffers do driver, da GPU ou do sistema. Ele não é requisito mínimo de RAM do
  aparelho.
- `dumpsys meminfo` reportou `Graphics: 0` em todos os cenários. A memória
  gráfica real não é exposta de forma confiável por essa API neste firmware;
  não foi inferida.

### 3.6 Temperatura e throttling

- `cpu_thermal_zone` e `gpu_thermal_zone`: HAL térmico.
- Bateria: `dumpsys battery`.
- Status térmico: `dumpsys thermalservice` (`Thermal Status`).
- As tabelas resumem a temperatura máxima. Os CSVs guardam início, média e fim
  de cada janela; o soak tem a tabela completa.
- Não foi adotada uma temperatura máxima como “segura” universal. O limite de
  interrupção foi o bom senso operacional e o status térmico do Android.

### 3.7 Frames, primeiro frame e reconexões

- `DecoderCounters` do Media3 via `AnalyticsListener`: frames renderizados e
  descartados por slot.
- Primeiro frame: evento `onRenderedFirstFrame`.
- Reconexões: linhas `watchdog/erro`, `C<n> connect` e contadores dos logs.
- Os contadores de frames são cumulativos desde a criação do player: incluem a
  conexão inicial, o aquecimento de 60 s e a janela de medição. Eles **não**
  representam apenas os 1800 s. A captura é feita antes do Parar, portanto
  eventos posteriores ao soak não entram. A taxa de drops apresentada usa
  `drops / rendered` sobre esse acumulado; não é uma taxa isolada da janela.
- O contador renderizado inclui o aquecimento. A taxa efetiva é a média
  reportada pelo aplicativo, não uma contagem independente de rede.

### 3.8 Limitações do método

- Fixtures sintéticas não substituem câmeras reais, seus perfis, seus keyframes,
  seu ruído e suas falhas de rede.
- O host que publica as fixtures e o tablet compartilham USB; o host não estava
  sob carga de build durante as medições.
- A amostragem de PSS a cada 10 s e de temperatura a cada 5 s pode perder picos
  entre amostras.
- O status térmico 0 não prova ausência de throttling por firmware; ele é o
  sinal exposto pelo Android.
- As fixtures de 60 s foram repetidas em loop pelo publicador. O tablet
  atravessou vários ciclos; eventuais descontinuidades de timestamp pertencem à
  fixture, não a uma câmera real. Nenhuma reconexão do app foi observada por
  causa disso.
- Os testes de H.265 usaram uma fixture conformante local. Isso demonstra a
  stack, não homologa uma câmera H.265 específica.
- Os resultados valem para o reference Android tablet com o APK identificado. Não foram
  generalizados para outros aparelhos.

---

## 4. Aplicativo ocioso

Medição de 120 s. Nenhum player ou decoder ativo.

| Cenário | CPU média (1 núcleo) | CPU mediana | CPU p95 | PSS médio | Temp. CPU máx. | Temp. GPU máx. | Status térmico |
|---|---:|---:|---:|---:|---:|---:|---:|
| Primeiro plano, grade aberta, sem stream | 3,80% | 3,12% | 9,17% | 18,4 MiB | 46,3 °C | 46,3 °C | 0 |
| Segundo plano, sem stream | 0,87% | 0,00% | 5,32% | 18,2 MiB | 45,4 °C | 46,0 °C | 0 |

O primeiro plano mantém o loop de UI de 1 s e o watchdog de 2 s ativos. O custo
observado é baixo e não justificou alteração nesta fase. Em segundo plano, o
`onStop` libera os players; o processo permaneceu com PSS próximo de 18 MiB.

---

## 5. H.264 — quantidade de streams

Perfil fixo: H.264 Main, 1280x720, 6 FPS, cerca de 798 kbps por stream, sem
áudio, RTP/TCP, decoder `c2.allwinner.avc.decoder`.

| Streams | CPU média (1 núcleo) | CPU mediana | CPU p95 | CPU pico | CPU do SoC (média) | PSS médio | Temp. CPU máx. | Temp. GPU máx. | 1º frame máx. | Drops | Reconex. | Classificação |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 0 | 3,80% | 3,12% | 9,17% | 10,20% | 0,95% | 18,4 MiB | 46,3 °C | 46,3 °C | — | 0 | 0 | FUNCTIONAL (ocioso) |
| 1 | 18,53% | 15,04% | 32,50% | 34,45% | 4,63% | 24,2 MiB | 47,8 °C | 47,1 °C | 1.507 ms | 0 | 0 | FUNCTIONAL (1 execução) |
| 2 (r1) | 27,17% | 25,59% | 35,03% | 36,39% | 6,79% | 25,0 MiB | 48,9 °C | 48,2 °C | 2.443 ms | 0 | 0 | VALIDATED (3x120 s) |
| 3 | 53,02% | 55,09% | 68,79% | 73,89% | 13,26% | 28,3 MiB | 55,8 °C | 53,7 °C | 2.099 ms | 0 | 0 | FUNCTIONAL |
| 4 | 59,13% | 58,28% | 73,86% | 82,49% | 14,78% | 31,1 MiB | 58,2 °C | 55,2 °C | 2.572 ms | 0 | 0 | VALIDATED (120 s + soak) |
| 6 | 84,41% | 84,79% | 98,11% | 104,85% | 21,10% | 32,1 MiB | 66,3 °C | 61,9 °C | 2.802 ms | 0 | 0 | FUNCTIONAL (máximo observado) |

Repetições de duas câmeras:

| Execução | CPU média | CPU pico | PSS médio | Temp. CPU máx. | Drops | Reconex. |
|---|---:|---:|---:|---:|---:|---:|
| r1 | 27,17% | 36,39% | 25,0 MiB | 48,9 °C | 0 | 0 |
| r2 | 35,89% | 58,24% | 25,3 MiB | 51,3 °C | 0 | 0 |
| r3 | 27,34% | 39,09% | 25,1 MiB | 49,7 °C | 0 | 0 |

A r2 foi a execução de maior consumo, com picos de 54–58% em amostras
isoladas, sem erro, drop ou reconexão. A causa não foi isolada: houve também
maior carga de sistema registrada, mas isso é correlação, não prova. A execução
não foi excluída. A mediana das três execuções (27,34%) é mais representativa
que a média simples (30,13%). Não houve mudança de configuração entre elas.

Observações:

- 2 câmeras atenderam à meta herdada de CPU abaixo de 35% de um núcleo.
- 3 câmeras funcionaram com 53,02% de um núcleo, acima da meta herdada de 35%.
- 4 câmeras funcionaram sem drops e sem reconexões no teste curto de 120 s e
  com 2 frames descartados no soak de 10 min. O CPU medido ficou acima da meta
  herdada de 35%; a meta não foi redefinida nesta fase.
- 6 câmeras 720p6 funcionaram em 120 s e no soak de 10 min com o decoder de
  hardware. O CPU ficou próximo de um núcleo saturado em média, com picos acima
  de 100% de um núcleo. A temperatura chegou a 70,1 °C e o PSS subiu de 32,1
  para 37,5 MiB no soak. A elevação de PSS **não é vazamento comprovado**; falta
  um soak mais longo para separar alocação inicial de crescimento contínuo.
  O cenário é o **máximo observado e testado**, não um limite físico comprovado
  e não a recomendação para operação contínua.
- A memória disponível caiu de cerca de 2,14 GiB (1 câmera) para 1,88 GiB
  (6 câmeras na janela de 120 s). O PSS do app ficou abaixo de 35 MiB nas
  janelas curtas; no soak de 6 câmeras chegou a 38,7 MiB. A diferença principal
  está fora do processo, nos buffers e no sistema.

### 5.1 Consumo incremental

Usando as execuções representativas (r1 para 1 e 2 câmeras):

| Transição | Δ CPU média | Δ PSS médio | Δ temp. CPU máx. | Δ largura de banda de vídeo |
|---|---:|---:|---:|---:|
| 0 → 1 | +14,73 p.p. | +5,8 MiB | +1,5 °C | +0,80 Mbps |
| 1 → 2 | +8,64 p.p. | +0,8 MiB | +1,1 °C | +0,80 Mbps |
| 2 → 3 | +25,85 p.p. | +3,3 MiB | +6,9 °C | +0,80 Mbps |
| 3 → 4 | +6,11 p.p. | +2,8 MiB | +2,4 °C | +0,80 Mbps |
| 4 → 6 | +25,28 p.p. (2 câmeras) | +1,0 MiB | +8,1 °C | +1,60 Mbps |

O crescimento não é linear por câmera. Alocação de decoders, escalonamento de
threads, composição de superfícies e carga de sistema variam com o número de
streams. Não se deve extrapolar esta tabela para 9 ou 12 câmeras.

### 5.2 Confirmação no APK final

O release-test reconstruído tem o mesmo tamanho e as 357 entradas idênticas do
APK medido, mas **não é binariamente idêntico**: o SHA-256 difere pelo bloco de
assinatura/metadados de empacotamento (`b1a790ec...`). Ele foi instalado
in-place e testado nos cenários abaixo. A matriz completa de resolução, FPS e
H.265 não foi repetida no APK final.

| Cenário | CPU média / pico | PSS médio | Temp. CPU máx. | 1º frame máx. | Drops | Reconex. |
|---|---:|---:|---:|---:|---:|---:|
| 4x H.264 720p6 | 59,01% / 83,66% | 29,6 MiB | 61,1 °C | 1.813 ms | 1 | 0 |
| 6x H.264 720p6 | 76,82% / 100,96% | 31,8 MiB | 66,8 °C | 2.838 ms | 2 | 0 |
| 6x, um ciclo de maximizar/restaurar | pico de 83,45% na restauração | 32,1 MiB | 65,3 °C | 1.211–2.579 ms | 0 | 0 |

O artefato final confirmou o comportamento de 4 e 6 câmeras e a restauração,
sem erro, reconexão, crash ou ANR. A matriz completa de resolução/FPS/H.265 foi
executada no APK medido (01C), cujas 357 entradas são idênticas às do APK final;
os APKs não são binariamente idênticos.

---

## 6. Resolução e FPS

Comparações controladas com uma câmera, 6 FPS e o mesmo decoder. A tela é
1280x800; um stream 1080p é reduzido para a área exibida.

| Cenário | CPU média | CPU pico | PSS médio | Temp. CPU máx. | Drops | Classificação |
|---|---:|---:|---:|---:|---:|---|
| 1x 640x360, 6 FPS, 237 kbps | 17,00% | 32,76% | 22,5 MiB | 49,6 °C | 0 | FUNCTIONAL |
| 1x 1280x720, 6 FPS, 798 kbps | 18,53% | 34,45% | 24,2 MiB | 47,8 °C | 0 | FUNCTIONAL |
| 1x 1920x1080, 6 FPS, 1.138 kbps | 19,94% | 36,30% | 22,4 MiB | 49,8 °C | 0 | FUNCTIONAL |
| 1x 1280x720, 15 FPS, 1.206 kbps | 24,93% | 41,01% | 23,0 MiB | 49,5 °C | 1 | FUNCTIONAL |
| 1x 1280x720, 25 FPS, 1.509 kbps | 30,87% | 45,92% | 23,9 MiB | 52,1 °C | 0 | FUNCTIONAL |

Conclusões:

- Com 6 FPS, subir de 360p para 1080p aumentou a média em cerca de 3 p.p. de um
  núcleo. O custo por stream e por frame domina sobre a área decodificada nessa
  faixa.
- Com 720p, subir de 6 para 25 FPS aumentou a média em cerca de 12 p.p. O FPS
  teve impacto maior que a resolução nas condições testadas.
- O PSS não acompanhou a resolução de forma monotônica; buffers e realocação
  têm variação maior que a diferença entre 360p e 1080p nesse intervalo.
- A taxa efetiva de frames acompanhou a fonte: 5,9 FPS para 6 FPS; a taxa de
  15/25 FPS não foi medida por um contador independente, apenas pelo
  `fpsAvg` do app e pelos contadores do decoder.

O teste não prova que 1080p seja gratuito. Em grades com várias câmeras, a
banda, a memória dos buffers e a taxa de composição podem pesar mais. A matriz
4x1080p e 6x1080p não foi executada.

---

## 7. H.265 / HEVC

### 7.1 Capacidade declarada

O Android declara `c2.allwinner.hevc.decoder` como hardware/vendor, Main 5.2,
até 1920x1072 e 16 instâncias concorrentes. O decoder de software
`c2.android.hevc.decoder` também está presente. O aplicativo não faz fallback
permanente para software.

### 7.2 Histórico

Na fase histórica 03C, a quarta origem era H.265 704x480. O decoder
`c2.allwinner.hevc.decoder` inicializou, mas a reprodução falhou antes do
primeiro frame com `ERROR_CODE_IO_UNSPECIFIED`. Tentativas anteriores
registraram SIGSEGV no HAL de mídia do vendor
(`android.hardware.media.aw.c2@1.0-service`, `libcodec2_hw_common.so`,
`VdecComponent::ensureDecoderState`). As três câmeras H.264 continuaram
funcionando.

Essa evidência não provou a causa. H.265 no hardware, H.265 via RTSP,
parâmetros do stream e bug do HAL ficaram confundidos.

### 7.3 Resultado da Fase 01D

A fixture H.265 da fase usa HEVC Main 8 bits, 6 FPS, com VPS/SPS/PPS no SDP e
em banda, começando em um IDR. Um cliente FFmpeg independente decodificou a
mesma fixture antes do teste.

| Cenário | Decoder | CPU média | CPU pico | PSS médio | Temp. CPU máx. | 1º frame | Drops | Reconex. | Classificação |
|---|---|---:|---:|---:|---:|---:|---:|---:|---|
| 1x HEVC 854x480, 6 FPS, 300 kbps | `c2.allwinner.hevc.decoder` (HW) | 18,12% | 33,08% | 22,4 MiB | 49,9 °C | 950 ms | 0 | 0 | FUNCTIONAL |
| 1x HEVC 1280x720, 6 FPS, 600 kbps | `c2.allwinner.hevc.decoder` (HW) | 18,60% | 35,44% | 23,2 MiB | 50,2 °C | 829 ms | 3 | 0 | FUNCTIONAL |
| 3x H.264 720p6 + 1x HEVC 720p6 | AVC HW + HEVC HW | 58,50% | 77,84% | 29,8 MiB | 60,5 °C | 928–2.586 ms | 0 | 0 | FUNCTIONAL |

O cenário misto reproduziu a combinação histórica de três H.264 com uma quarta
câmera H.265. Nesta fixture, os quatro streams permaneceram ativos por 120 s,
com 0 drops, 0 erros e 0 reconexões. O HEVC foi decodificado pelo hardware.

### 7.4 Interpretação e limites

- **Demonstrado:** o reference Android tablet, o Android 12 e o Media3 1.4.1 conseguem reproduzir
  HEVC Main 8 bits via RTSP/TCP com essa fixture, inclusive como quarto stream
  ao lado de três H.264.
- **Não demonstrado:** compatibilidade com todas as câmeras H.265, com Main10,
  com perfis/levels acima dos declarados, com fontes que enviam parâmetros
  apenas fora de banda ou com streams cujo primeiro IDR não é acessível.
- A falha histórica não foi reproduzida. As hipóteses que permanecem são:
  stream fora do perfil suportado, parâmetros SPS/PPS/VPS ausentes ou
  incompatíveis no caminho RTSP, comportamento do relay/origem, ou falha do HAL
  do vendor. Nenhuma foi provada.
- Uma tentativa de relay HEVC por MediaMTX a partir de um MP4 em loop produziu
  referências perdidas até em FFmpeg no host. Essa fixture foi descartada e não
  foi usada para julgar o aplicativo. Isso mostra que o caminho de publicação e
  relay importa e que “H.265 no hardware” não é o mesmo que “H.265 via RTSP”.
- Não foi habilitado fallback de software, não foi incorporado FFmpeg e não foi
  implementado decoder próprio.

---

## 8. Mainstream e substream

Comparação com a mesma quantidade de streams, codec e FPS:

| Cenário | CPU média | CPU pico | PSS médio | Temp. CPU máx. | Drops | Classificação |
|---|---:|---:|---:|---:|---:|---|
| 4x 640x360, 6 FPS | 49,86% | 69,14% | 29,3 MiB | 55,2 °C | 0 | FUNCTIONAL |
| 4x 1280x720, 6 FPS | 59,13% | 82,49% | 31,1 MiB | 58,2 °C | 0 | VALIDATED |
| 6x 640x360, 6 FPS | 63,76% | 78,40% | 29,6 MiB | 60,2 °C | 2 | FUNCTIONAL |
| 6x 1280x720, 6 FPS | 84,41% | 104,85% | 32,1 MiB | 66,3 °C | 0 | FUNCTIONAL |

- Em 4 câmeras, o substream 360p reduziu a CPU média em cerca de 9 p.p. e a
  temperatura máxima em cerca de 3 °C.
- Em 6 câmeras, o substream 360p reduziu a CPU média em cerca de 20 p.p. e a
  temperatura máxima em cerca de 6 °C. É a diferença mais relevante.
- Em uma célula de 1280x800 dividida em 3x2, cada célula tem cerca de 426x400.
  Um stream 640x360 é adequado para esse tamanho. Um 1280x720 é reduzido e
  consome mais sem ganho proporcional na célula.
- Em tela cheia, 1280x720 e 1920x1080 fazem sentido; o custo de decodificar
  1080p para exibir em 1280x800 não desaparece, mas a diferença medida com
  6 FPS foi pequena (19,94% contra 18,53%).
- Recomendação: usar mainstream em tela cheia ou grades de 1–4 câmeras; usar
  substream em grades de 6 câmeras e em dispositivos com pouca margem de CPU.
  A seleção automática de qualidade não foi implementada nesta fase.

**Requisito para a Fase 02:** avaliar seleção configurável de stream por
contexto de visualização, com mainstream preferencial em tela cheia, substream
preferencial em grades, associação independente de credenciais por origem,
escolha manual, ausência de transcodificação interna, ausência de conexão ativa
desnecessária para câmeras não exibidas e respeito aos limites de decoders e
recursos. Nada disso foi implementado na 01D.

---

## 9. Restauração da grade

A inicialização da grade usa 700 ms entre slots. A restauração após maximizar
recria os slots liberados sem esse intervalo; a Fase 01B registrou essa
assimetria. Os testes abaixo mediram o efeito.

### 9.1 Quatro câmeras

Steady state: 4x H.264 720p6, cerca de 59% de um núcleo. Três ciclos de
maximizar C1 e restaurar:

| Ciclo | Pico de CPU na restauração (15 s) | PSS máx. | Temp. CPU máx. | 1º frame dos slots restaurados | Erros | Reconex. |
|---:|---:|---:|---:|---|---:|---:|
| 1 | 71,09% | 28,5 MiB | 58,7 °C | 878–1.499 ms | 0 | 0 |
| 2 | 86,33% | 30,7 MiB | 58,3 °C | 859–1.471 ms | 0 | 0 |
| 3 | 73,77% | 31,0 MiB | 57,0 °C | 857–2.551 ms | 0 | 0 |

Os três slots restaurados iniciaram em uma janela de cerca de 30–40 ms. Todos
voltaram a renderizar, sem erro ou reconexão. O pico ficou próximo do pico já
observado em operação normal de 4 câmeras (82,49%).

### 9.2 Seis câmeras

Steady state: 6x H.264 720p6, cerca de 84% de um núcleo. Dois ciclos:

| Ciclo | Pico de CPU na restauração (15 s) | PSS máx. | Temp. CPU máx. | 1º frame dos slots restaurados | Erros | Reconex. |
|---:|---:|---:|---:|---|---:|---:|
| 1 | 104,20% | 33,4 MiB | 65,8 °C | 861–2.392 ms | 0 | 0 |
| 2 | 126,79% | 32,0 MiB | 64,3 °C | 866–2.512 ms | 0 | 0 |

Cinco slots foram recriados quase simultaneamente. Todos alocaram decoder,
renderizaram e permaneceram ativos. Houve 1–2 frames descartados no total, sem
erro, reconexão, crash ou ANR. O pico de 126,79% de um núcleo corresponde a
31,7% da capacidade dos quatro núcleos.

No APK final instalado, um ciclo adicional de 6 câmeras mediu pico de 83,45%
na restauração, sem erro ou reconexão. A dispersão entre ciclos é relevante,
mas não altera a decisão: não houve falha de alocação nem instabilidade.

### 9.3 Decisão

Não foi alterado o escalonamento nesta fase.

Justificativa:

- na configuração recomendada de 4 câmeras, o pico de restauração (86,33%) ficou
  dentro da faixa de pico da operação normal e não houve falha;
- na configuração máxima de 6 câmeras, o pico foi maior (126,79%), mas todos os
  slots restauraram, sem erro de alocação, crash ou instabilidade;
- a restauração é mais rápida que a inicialização escalonada (todos os slots
  voltam em até cerca de 2,6 s), o que tem valor operacional;
- introduzir atraso adicional reduziria o pico, mas mudaria o tempo de retorno e
  exigiria novo artefato, nova bateria de testes e nova validação de segurança;
- não houve evidência de defeito funcional que justifique a mudança.

A restauração escalonada continua candidata a uma fase futura, especialmente se
sensores de baixo custo apresentarem falha de alocação com 6 ou mais streams.
A decisão pode ser revistada com evidência de outro dispositivo.

### 9.4 Cancelamento e ciclo de vida

Os testes de parada, segundo plano e reinício forçado entre cenários liberaram
os players e não deixaram reconexões pendentes. O `stopAll()` incrementa a
geração, remove callbacks, libera os players e limpa `FLAG_KEEP_SCREEN_ON`. Não
foi observado player órfão, decoder preso ou crescimento contínuo de PSS.

---

## 10. Largura de banda

A conta básica para o plano de vídeo é:

```text
largura de banda de vídeo ≈
quantidade de streams simultaneamente ativos × bitrate médio por stream
```

Exemplos teóricos, apenas para dimensionamento de rede:

| Streams ativos | Bitrate por stream | Consumo de vídeo |
|---:|---:|---:|
| 1 | 512 Kbps | 0,512 Mbps |
| 2 | 512 Kbps | 1,024 Mbps |
| 4 | 512 Kbps | 2,048 Mbps |
| 6 | 512 Kbps | 3,072 Mbps |
| 9 | 512 Kbps | 4,608 Mbps |
| 12 | 512 Kbps | 6,144 Mbps |

Fatores que aumentam o consumo real:

- cabeçalhos RTSP/RTP/TCP e retransmissões;
- áudio, quando habilitado no futuro (esta fase usa vídeo sem áudio);
- bitrate variável, com picos acima da média;
- keyframes e recuperação após perda;
- reconexões e repetição de SPS/PPS;
- pré-carregamento ou múltiplos clientes;
- tráfego do LiveDock Server em modo gerenciado, que não foi medido nesta fase.

O consumo de rede não é o mesmo que capacidade de decodificação. Uma rede de
1 Gbps pode transportar 12 streams de 512 kbps; o reference Android tablet não tem evidência de
12 decoders simultâneos. Câmeras cadastradas não são câmeras reproduzidas ao
mesmo tempo. Em LAN, o limite prático tende a ser o Wi-Fi, o switch e o servidor;
em conexão remota, o uplink e a VPN passam a dominar.

Bitrates médios das fixtures desta fase: 237 kbps (360p6), 390 kbps (480p6),
798 kbps (720p6), 1.138 kbps (1080p6), 1.206 kbps (720p15), 1.509 kbps
(720p25), 300 kbps (HEVC 480p6) e 600 kbps (HEVC 720p6). Esses valores não são
medições de tráfego do tablet.

---

## 11. Referência histórica — não comparação direta

Os números desta seção são preservados para rastreabilidade, não para comparar
desempenho. O histórico 03C é o release-test de 1.576.133 bytes, SHA-256
`8feabf11...`; o histórico 01B é o release-test de 1.577.569 bytes, SHA-256
`6a00f53a...`. O APK atual é o de 1.602.189 bytes, SHA-256 `281f27cc...`.

A normalização de CPU da Fase 03C não pôde ser confirmada com segurança. A Fase
01B registrou uma fórmula por núcleo, mas usou outra fixture, outro artefato e
outra janela. Por isso, **nenhuma coluna histórica é comparada diretamente** com
a Fase 01D, e não se declara regressão ou melhoria. Os resultados atuais estão
nas seções 5 a 8 e 12; eles não são colocados lado a lado com os históricos.

| Fase | Cenário | CPU média / pico | PSS | Método ou observação |
|---|---|---|---:|---|
| 03C | 1 câmera 720p6 | 17,6% / 17,8% | 21,0 MiB | Janelas de `top`; normalização não confirmada; fixture real |
| 03C | 2 câmeras 720p6 | 29,4% / 29,7% | 24,2 MiB | Normalização não confirmada; resoluções mistas |
| 03C | 3 câmeras 720p6 | 46,3% / 47,1% | 24,6 MiB | Normalização não confirmada; resoluções mistas |
| 01B | 1 câmera 720p6 | 23,38% / 38,78% | 21,9→24,9 MiB | Fórmula por núcleo; outro artefato e fixture |
| 01B | 2 câmeras 720p6 | 35,33% / 47,14% | 26,5→27,4 MiB | Outro artefato e fixture |
| 01B | Soak 2 câmeras 10 min | 33,62% / 47,14% | 26,5→28,5 MiB | Outro artefato e fixture |

O PSS histórico de 21,0–24,6 MiB não é comparado ao atual: o APK e as
bibliotecas mudaram. Nenhuma diferença foi atribuída a vazamento.

---

## 12. Soaks de 10 e 30 minutos

### 12.1 Quatro câmeras H.264 720p6

600 s de medição após 60 s de aquecimento, sem interação intencional.

| Métrica | Valor |
|---|---:|
| CPU média / mediana / p95 / pico (1 núcleo) | 55,84% / 56,72% / 71,37% / 80,21% |
| CPU do SoC média / pico | 13,96% / 20,05% |
| PSS início / fim / média / máximo | 28,3 / 30,1 / 30,7 / 33,7 MiB |
| RSS final | 141,8 MiB |
| Temperatura CPU início / média / máxima / final | 58,1 / 58,9 / 62,7 / 60,0 °C |
| Temperatura GPU início / média / máxima / final | 55,6 / 56,9 / 58,3 / 57,2 °C |
| Bateria início / fim | 32,5 / 32,7 °C (nível 37% → 35%) |
| MemAvailable início / fim | 1,96 / 1,95 GiB |
| FPS efetivo por slot | 6,0 |
| Frames renderizados (total, inclui aquecimento) | 15.776 |
| Frames descartados | 2 no total (1 em C1, 1 em C3) |
| Reconexões / erros | 0 / 0 |
| Primeiro frame máximo | 2.708 ms |
| Status térmico | 0 em todas as amostras |
| Crash / ANR | nenhum |

O PSS variou +1,88 MiB entre o início e o fim, com máximo de 33,7 MiB e
flutuações nos dois sentidos. Não há evidência de vazamento contínuo em 10 min.
A temperatura máxima ficou 2,5 °C acima do teste curto de 4 câmeras; o status
térmico permaneceu 0.

### 12.2 Seis câmeras H.264 720p6 — 10 min

600 s de medição após 60 s de aquecimento, sem interação intencional.

| Métrica | Valor |
|---|---:|
| CPU média / mediana / p95 / pico (1 núcleo) | 81,79% / 81,76% / 95,49% / 102,63% |
| CPU do SoC média / pico | 20,45% / 25,66% |
| PSS início / fim / média / máximo | 31,4 / 37,5 / 34,6 / 38,7 MiB |
| RSS final | 150,3 MiB |
| Temperatura CPU início / média / máxima / final | 64,0 / 67,4 / 70,1 / 68,3 °C |
| Temperatura GPU início / média / máxima / final | 60,7 / 63,1 / 65,1 / 64,7 °C |
| Bateria início / fim | 32,8 / 33,4 °C (nível 35% → 31%) |
| MemAvailable início / fim | 1,86 / 1,83 GiB |
| FPS efetivo por slot | 6,0 |
| Frames renderizados (total, inclui aquecimento) | 23.721 |
| Frames descartados | 13 no total em seis slots (0,05%) |
| Reconexões / erros | 0 / 0 |
| Primeiro frame máximo | 2.777 ms |
| Status térmico | 0 em todas as amostras |
| Crash / ANR | nenhum |

O PSS subiu de 31,4 para 37,5 MiB ao longo de 10 min, com máxima de 38,7 MiB e
alguma flutuação. Não foi provado vazamento; também não foi provado platô. Um
soak de 30 min é necessário para separar alocação inicial de crescimento
contínuo. A temperatura máxima de 70,1 °C ficou 5 °C abaixo do limiar de 75 °C
reportado pelo HAL, mas a margem é pequena e o CPU médio ficou em 81,79% de um
núcleo.

**Classificação: FUNCTIONAL (máximo observado).** Seis câmeras 720p6 são o
**maior cenário efetivamente observado e testado**, não um limite físico
comprovado do reference Android tablet. O cenário não é a recomendação para operação contínua,
especialmente em ambiente quente. Seis câmeras 360p6 são funcionais em teste
curto e candidatas a recomendação operacional **somente após homologação
prolongada** na Fase 01E. Nove e doze câmeras não foram testadas.

### 12.3 Duas câmeras H.264 720p6 — 30 min (E01)

1800 s de medição após 60 s de aquecimento, sem interação intencional. A
duração efetiva pode variar ±1 s por amostragem; o valor medido é preservado.

| Métrica | Valor |
|---|---:|
| Duração efetiva | 1.799,3 s |
| CPU média / mediana / p95 / pico (1 núcleo) | 32,42% / 30,47% / 50,86% / 59,45% |
| CPU do SoC média / pico | 8,10% / 14,86% |
| PSS início / fim / média / máximo | 24,0 / 27,7 / 26,7 / 28,1 MiB |
| Temperatura CPU início / média / máxima / final | 49,1 / 49,9 / 53,8 / 51,2 °C |
| Temperatura GPU início / média / máxima / final | 47,3 / 49,5 / 51,1 / 50,3 °C |
| Bateria início / fim | 28% → 25%; 30,6 → 31,6 °C |
| Frames renderizados (acumulado, inclui aquecimento) | 22.265 |
| Frames descartados | 4 (0,018%) |
| Reconexões / erros | 0 / 0 |
| Primeiro frame | C1 2.168 ms; C2 1.466 ms |
| Status térmico | 0 |
| Interações | nenhuma; apenas as conexões iniciais |
| Crash / ANR | nenhum |

O PSS subiu 3,7 MiB (24,0→27,7 MiB), com médias de janela de 5 min de 25,1 →
26,0 → 26,6 → 27,2 → 27,5 → 27,7 MiB e máximo de 28,1 MiB. O crescimento
desacelerou, mas um soak mais longo é necessário para provar platô. Não foi
declarado vazamento. A CPU média ficou acima da
mediana da Fase 01D (27,34%) e dentro da faixa de variação já observada; não há
comparação direta de método.

**Classificação: VALIDATED — SOAK 30 MIN**, com a ressalva de memória acima.

### 12.4 Quatro câmeras H.264 720p6 — 30 min (E02)

1800 s de medição após 60 s de aquecimento, sem interação intencional. A
duração efetiva pode variar ±1 s por amostragem; o valor medido é preservado.

| Métrica | Valor |
|---|---:|
| Duração efetiva | 1.801,0 s |
| CPU média / mediana / p95 / pico (1 núcleo) | 51,84% / 51,72% / 67,72% / 83,56% |
| CPU do SoC média / pico | 12,96% / 20,89% |
| PSS início / fim / média / máximo | 30,9 / 36,1 / 33,3 / 43,3 MiB |
| Temperatura CPU início / média / máxima / final | 55,5 / 57,8 / 66,1 / 56,8 °C |
| Temperatura GPU início / média / máxima / final | 53,6 / 56,1 / 59,5 / 56,6 °C |
| Bateria início / fim | 25% → 19%; 31,6 → 32,9 °C |
| Frames renderizados (acumulado, inclui aquecimento) | 44.600 |
| Frames descartados | 5 (0,011%) |
| Reconexões / erros | 0 / 0 |
| Primeiro frame | 1.072–2.501 ms |
| Status térmico | 0 |
| Interações | nenhuma; apenas as conexões iniciais |
| Crash / ANR | nenhum |

O PSS médio por janela de 5 min foi 30,9 → 32,4 → 33,0 → 33,6 → 34,8 → 35,1
MiB, com um pico isolado de 43,3 MiB e queda posterior. Não foi provado
vazamento; o crescimento desacelerou, mas não houve platô comprovado. O
pós-parada isolado do E02 não foi medido; a liberação geral foi verificada em
E09. A CPU média ficou abaixo da medição curta da Fase 01D, enquanto a
temperatura inicial era mais alta.

**Classificação: VALIDATED — SOAK 30 MIN, com ressalva de memória.**

### 12.5 Seis câmeras H.264 360p6 — 30 min (E03)

1800 s de medição após 60 s de aquecimento, sem interação intencional. A
duração efetiva pode variar ±1 s por amostragem; o valor medido é preservado.

| Métrica | Valor |
|---|---:|
| Duração efetiva | 1.799,6 s |
| CPU média / mediana / p95 / pico (1 núcleo) | 60,31% / 61,04% / 72,29% / 108,06% |
| CPU do SoC média / pico | 15,08% / 27,02% |
| PSS início / fim / média / máximo | 31,1 / 44,5 / 36,8 / 51,7 MiB |
| Temperatura CPU início / média / máxima / final | 56,5 / 60,7 / 67,3 / 63,1 °C |
| Temperatura GPU início / média / máxima / final | 55,5 / 58,0 / 60,9 / 58,9 °C |
| Bateria início / fim | 19% → 14%; 33,1 → 33,3 °C |
| Frames renderizados (acumulado, inclui aquecimento) | 66.861 |
| Frames descartados | 16 (0,024%) |
| Reconexões / erros | 0 / 0 |
| Primeiro frame | 878–2.321 ms |
| Status térmico | 0 |
| Interações | nenhuma; apenas as conexões iniciais |
| Crash / ANR | nenhum |

O PSS médio por janela de 5 min foi 30,5 → 33,6 → 36,2 → 38,8 → 40,1 → 41,3
MiB, com máximo de 51,7 MiB. Após parar a grade, caiu para 31,9 MiB e, 30 s
depois, 29,3 MiB. Isso indica liberação de grande parte da alocação, mas **não
há platô comprovado** durante a operação. Não foi declarado vazamento. A
temperatura máxima foi 67,3 °C, com status térmico 0.

**Classificação: FUNCTIONAL — não recomendado para operação contínua.** O
crescimento de PSS e a temperatura impedem promoção a VALIDATED; seis câmeras
360p6 permanecem candidatas apenas após investigação e soak mais longo. A CPU
pico de 108,06% de um núcleo também reduz a margem.

---

## 13. Recomendações operacionais

Para o reference Android tablet com este APK:

1. **Uma câmera em tela cheia:** 720p ou 1080p com 6–15 FPS. É o cenário de
   menor carga e maior margem térmica.
2. **Duas câmeras:** 720p6 é a configuração operacional de referência. O soak
   de 30 min (E01) mediu 32,42% de um núcleo, 28,1 MiB de PSS máximo, 53,8 °C
   e 4 drops em 22.265 frames acumulados (0,018%; inclui aquecimento), com zero
   erros/reconexões. Atende à
   meta herdada de 35% na média.
3. **Quatro câmeras:** 720p6 foi validado por 30 min (E02) com 51,84% de um
   núcleo, 66,1 °C, 5 drops em 44.600 frames acumulados (0,011%; inclui
   aquecimento) e zero erros/reconexões.
   Há ressalva de memória (PSS 30,9 → 36,1 MiB, pico 43,3 MiB; liberação após
   parar). É o limite validado com ressalva, não uma recomendação sem
   monitoramento.
4. **Seis câmeras:** 6x360p6 (E03) foi FUNCTIONAL, mas **não recomendado para
   operação contínua**: 60,31% de um núcleo, pico 108,06%, 67,3 °C e PSS
   31,1 → 44,5 MiB (pico 51,7 MiB). 6x720p6 permanece máximo observado, sem
   soak de 30 min nesta fase e sem recomendação contínua.
5. **H.265:** usar apenas quando a câmera e o perfil forem conhecidos e
   validados. A fixture Main 8 bits funcionou, mas uma câmera real não foi
   homologada na 01E.
6. **Hardware:** exigir decoder de hardware para H.264 e H.265. Não usar
   decodificação por software como plano principal em dispositivo de baixo
   custo.
7. **Temperatura:** monitorar `cpu_thermal_zone`, `gpu_thermal_zone` e o status
   térmico. O status 0 não garante que o firmware não esteja reduzindo
   frequência.
8. **Rede:** dimensionar pela soma dos bitrates dos streams simultâneos, com
   margem para picos. Câmeras cadastradas não consomem rede até serem
   reproduzidas.

Não foi estabelecido requisito universal de CPU ou RAM. Um aparelho com outro
SoC, outro decoder ou outra tela precisa de nova medição.

---

## 14. Cenários não homologados

| Cenário | Estado |
|---|---|
| 4x 1080p6, 6x 1080p6 | NOT TESTED |
| 4x 720p15/25, 6x 720p15/25 | NOT TESTED |
| 8, 9, 12 streams locais | NOT TESTED; não extrapolados |
| H.265 Main10, outros perfis/levels | NOT TESTED |
| H.265 de câmera real, inclusive a origem histórica | NOT TESTED após a 01D |
| HEVC por MediaMTX relay | BLOCKED pela fixture; host não decodificou |
| Áudio | NOT TESTED; áudio desativado |
| UDP | NOT TESTED; fase usa RTP/TCP |
| Wi-Fi real, VPN e conexão remota | NOT TESTED |
| 6x 720p6 como operação contínua | Não recomendado; máximo observado |
| 6x 360p6 como operação contínua | FUNCTIONAL em 30 min; não recomendado até nova investigação de PSS/temperatura |
| 9 e 12 câmeras locais | NOT TESTED; não extrapolados |
| 2x720p6, 4x720p6 e 6x360p6 em 30 min | Medido na 01E; 2x/4x validados com ressalva, 6x360 FUNCTIONAL |
| Tendência de PSS em operação prolongada | Medida na 01E; sem vazamento comprovado |
| Reprodução individual | PASS em pacote isolado na 01E; Basic, HW, recuperação 2/4 s |
| Recriação de Activity | Testada na 01E com pacote isolado; sem retomada automática |
| Perda isolada de conectividade do cliente | BLOCKED na 01E; sem caminho Wi-Fi bidirecional isolado |
| H.265 com câmera real autorizada | NOT TESTED; nenhuma origem autorizada disponível |
| Android TV e outros aparelhos | Fase futura |

### 14.1 Decisão de arquitetura para escalas maiores

O LiveDock Server **não** implementará composição de mosaicos, transcodificação
ou geração de Birdseye no MVP. Uma origem de vídeo externa que já contenha um
mosaico pode ser cadastrada quando compatível. Frigate Birdseye pode ser uma
origem externa opcional, não uma dependência obrigatória do LiveDock. Nove e
doze câmeras locais permanecem sem evidência e não são requisito do MVP.

---

## 15. Evidências

- `reports/phase01e/benchmarks/soaks.csv`: soaks de 30 min E01–E03.
- `reports/phase01e/benchmarks/E01-*.csv`, `E02-*.csv`, `E03-*.csv`: séries
  temporais de 1 s.
- `reports/phase01e/benchmarks/restore.csv`: E10.
- `reports/phase01d/benchmarks/summary.csv`: consolidado dos cenários.
- `reports/phase01d/benchmarks/timeseries/`: amostras de 1 s, sem dados
  privados.
- `reports/phase01d/benchmarks/restore/`: ciclos de maximizar/restaurar.
- `reports/phase01d/scripts/`: gerador de fixtures, amostrador, executor de
  grade, teste de restauração e fixture HEVC.
- `docs/audits/PHASE-01D-PERFORMANCE.md`: relatório da fase.
- `docs/compatibility/DEVICES.md`: matriz de dispositivos.

Os logs brutos, capturas de tela e APKs de teste ficam fora do Git. O APK
release-test usado nas medições está identificado no topo deste documento.

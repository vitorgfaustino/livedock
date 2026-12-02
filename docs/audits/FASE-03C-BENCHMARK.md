# Fase 03C — Benchmark de estabilidade e multistream

**Status:** 1, 2 e 3 câmeras H.264 medidos; 4ª câmera H.265 falhou; soak de
30 min executado (com interação de UI e uma tentativa anterior afetada por queda
externa).
**App:** `0.1.0-alpha.2`
**APK:** 1.576.133 bytes, SHA-256
`8feabf110fa6c67c28fd242e5d9d423eb24c8f0c155cf99983c97797cb0e7e71`

O APK instalado no tablet foi extraído via `pm path` e o SHA-256 conferido:
idêntico ao artefato release-test acima. Os benchmarks rodaram nesse build.

## 1. Endpoints

Host e paths omitidos. RTSP/TCP 8554, sem credenciais.

| Rótulo | Codec/resolução codificada | Uso |
|---|---|---|
| C1 | H.264 1280×720 | 1/2/3 câmeras, soak |
| C2 | H.264 640×360 | 2/3 câmeras |
| C3 | H.264 1280×720 | 3 câmeras |
| C4 | H.265 704×480 | 4ª câmera — falhou |
| C5 | H.265 704×480 | reserva — não testado |

Não foi possível montar quatro câmeras H.264 distintas; C4/C5 são H.265 e não
reproduziram.

## 2. Uma câmera 720p — 120 s

| Métrica | Valor |
|---|---:|
| CPU (6 janelas) | 17,7 / 17,6 / 17,8 / 17,5 / 17,4 / 17,5% |
| CPU média / pico | **17,6% / 17,8%** |
| PSS do app | **21.496 kB (21,0 MiB)** |
| MemAvailable | **2.530.812 kB (2,41 GiB)** |
| Swap / zRAM | 173.056 / 18.888 kB |
| CPU/GPU/bateria | 57,0 / 54,8 / 34,5 °C |
| Decoder | `c2.allwinner.avc.decoder` HW/vendor |
| FPS efetivo | **6,0** |
| Frames descartados | **0** |
| Primeiro frame / pronto | 1.095 / 2.720 ms |
| Buffering | 1 evento / 2,69 s |

Repetição de confirmação no build final (`stream-720p-sub-final`, 120 s, app já
em execução desde o soak anterior): CPU **17,4% média / 17,7% pico**, PSS
28.488 kB, MemAvailable 2.377.524 kB, 59,1/56,1/34,7 °C. O PSS maior reflete o
processo acumulado dos testes anteriores, não vazamento (o soak ficou estável em
~28 MB).

## 3. Duas câmeras — 120 s

C1 1280×720 + C2 640×360, ambos H.264 hardware.

| Métrica | Valor |
|---|---:|
| CPU (6 janelas) | 29,6 / 29,7 / 29,0 / 29,7 / 29,7 / 28,7% |
| CPU média / pico | **29,4% / 29,7%** |
| PSS do app | **24.803 kB (24,2 MiB)** |
| MemAvailable | **2.451.456 kB (2,34 GiB)** |
| Swap / zRAM | 172.032 / 18.556 kB |
| CPU/GPU/bateria | 59,2 / 55,3 / 34,4 °C |
| FPS efetivo | **5,9** por câmera |
| Frames descartados | 0 em ambas |
| Primeiro frame | C1 944 ms; C2 782 ms |
| Crash/ANR | nenhum |

**Dentro da meta de CPU <35%.** É o melhor cenário multistream homologado.

## 4. Três câmeras — 120 s

C1 1280×720 + C2 640×360 + C3 1280×720, todos H.264 hardware.

| Métrica | Valor |
|---|---:|
| CPU (6 janelas) | 46,7 / 47,1 / 46,2 / 46,8 / 45,3 / 45,7% |
| CPU média / pico | **46,3% / 47,1%** |
| PSS do app | **25.155 kB (24,6 MiB)** |
| MemAvailable | **2.349.680 kB (2,24 GiB)** |
| Swap / zRAM | 172.032 / 18.548 kB |
| CPU/GPU/bateria | 65,2 / 61,1 / 34,5 °C |
| FPS efetivo | **5,9** por câmera |
| Frames descartados | 0 nas três |
| Crash/ANR | nenhum |

Funcional, porém **acima da meta de CPU <35%**. Não é o cenário recomendado
para quatro câmeras.

## 5. Quatro câmeras — não homologado

A 4ª câmera disponível (C4) é **H.265 704×480**. O decoder de hardware
`c2.allwinner.hevc.decoder` inicializou como HW/vendor, mas a reprodução
retornou `ERROR_CODE_IO_UNSPECIFIED` antes do primeiro frame e entrou em
reconexão. O mesmo ocorreu com C5 (H.265). Em tentativas anteriores de H.265, o
HAL de mídia do vendor (`android.hardware.media.aw.c2@1.0-service`) sofreu
**SIGSEGV** em `libcodec2_hw_common.so` (`VdecComponent::ensureDecoderState`),
sem crash do app.

O backoff após a correção foi observado em 2 → 4 → 8 → 16 s
(`C4 watchdog/erro ... -> 2s`, nova falha, `-> 4s`, `-> 8s`, `-> 16s`), sem
reconexões concorrentes e sem derrubar as três câmeras H.264. O próximo passo
seria 30 s.

- 3 H.264 funcionam simultaneamente.
- 4 H.264 não puderam ser testados (não há um quarto endpoint H.264 distinto).
- 4 com H.265 não é viável neste protótipo/stream.
- 6 câmeras não foram testadas (faltam endpoints e 4 não foi homologado).

## 6. Soak de 30 minutos — 2 câmeras

### 6.1 Primeira tentativa — não contínua

O primeiro soak foi executado por 1.800 s, mas **não foi contínuo**: houve uma
indisponibilidade externa de ~9 min em ambas as câmeras (`ConnectException`
simultâneo), seguida de recuperação.

| Métrica | Resultado |
|---|---:|
| CPU média / pico | 22,4% / 32,1% |
| PSS do app (início/fim) | 28.711 / 28.035 kB |
| MemAvailable | 2.360.476 kB (2,25 GiB) |
| CPU/GPU/bateria (início) | 61,2 / 57,4 / 34,5 °C |
| Frames por câmera | 7.829 (somando sessões) |
| Tempo de vídeo | ~1.305 s a 6 fps = **72,5%** |
| Erros / reconexões | 20 / 20 por câmera, backoff 30 s |
| Maior interrupção | **9 min 5 s** (21:36:49–21:45:54) |
| Crash/ANR | nenhum |

Depois da recuperação, as duas câmeras ficaram estáveis por ~13 min, a 6 fps e
com 0/3 drops. O log registrou `backoff resetado após 30s estável` em C1 e C2.
A causa provável é rede/servidor (as duas caíram ao mesmo tempo com
`ConnectException`); não foi alterada infraestrutura para simular a falha.

### 6.2 Retry — 30 min com interação de UI

O retry foi executado por 1.800 s (91 amostras, 90 janelas). A cerca de 18,7 min
do início (22:31 no relógio do app, ~22:41 no host), houve uma sequência de
**maximizar/restaurar** (quatro eventos), compatível com toque externo/phantom
touch no tablet. Os
players foram liberados e recriados; não houve erro, reconexão, crash ou ANR, e
os dois streams voltaram a 6 FPS em ~1 s. Não houve erro, reconexão ou drop em
nenhum dos segmentos; o soak é válido para estabilidade sob interação, mas
**não como 30 min intocado**.

| Métrica | Resultado |
|---|---:|
| Janelas de CPU | 91 (90 janelas de 20 s) |
| CPU média / pico | **29,1% / 33,9%** |
| CPU durante reprodução | ~28–30% |
| PSS do app (início/fim) | 28.881 / **30.989 kB**; 27.377 kB após Parar |
| MemAvailable (início / após parar) | 2.365.812 / 2.426.832 kB |
| Swap / zRAM | 178.944 / 18.824 kB |
| CPU/GPU/bateria | 58,3–65,7 / 55,5–60,5 / 34,6 °C |
| Throttling | nenhum (`Thermal Status: 0`) |
| FPS efetivo | 6,0 por câmera |
| Frames descartados | 0 em C1 e C2 na janela |
| Erros / reconexões | 0 / 0 em C1 e C2 na janela |
| Segmentos | ~18,7 min antes do evento; ~11,1 min dentro do soak depois |
| Crash/ANR | nenhum |

O segmento anterior ao evento acumulou 6.773 frames em C1 e 6.747 em C2; o
posterior acumulou 6.208/6.232 até 22:49 (além do fim do soak). A taxa ficou em
6,0 FPS nos dois segmentos. A memória não cresceu de forma sustentada (30,989 MB
antes de parar, 27,377 MB após liberar os players). O evento de UI não foi
tratado como falha do app: ele exercitou justamente a liberação/recriação dos
slots, que voltaram sem erro.

Para homologar um soak **sem interação**, é necessário repetir com o tablet
isolado (sem toques/IME) e sem indisponibilidade de rede.

## 7. Comparação e metas

| Cenário | CPU média | PSS app | MemAvailable | Temp. CPU/GPU | Meta 4 cams |
|---|---:|---:|---:|---:|---|
| 1 câmera 720p | 17,6% | 21,0 MiB | 2,41 GiB | 57,0/54,8 °C | — |
| 2 câmeras | 29,4% | 24,2 MiB | 2,34 GiB | 59,2/55,3 °C | CPU <35%: **OK** |
| 3 câmeras | 46,3% | 24,6 MiB | 2,24 GiB | 65,2/61,1 °C | CPU <35%: **falha** |
| 4 câmeras | — | — | — | — | **não homologado** |
| Soak 2 cams 30 min (retry) | 29,1% | 30,2 MiB | 2,26 GiB | 65,7/60,5 °C | **OK com ressalva de interação** |

Todas as câmeras H.264 usaram hardware, 0 frames descartados e ~6 FPS (a fonte
entrega ~6 FPS). Nenhum throttling (`Thermal Status: 0`) foi observado até 3
câmeras; a temperatura máxima observada foi 65,7 °C, abaixo do limite de 75 °C.

Na primeira tentativa do soak, o watchdog detectou a indisponibilidade
(`no-new-frames` e `buffering-15s`), reconectou com backoff 30 s e recuperou
sozinho, sem crash/ANR.
No teste de quatro câmeras, as três H.264 continuaram funcionando enquanto o
slot H.265 falhava e reiniciava.

## 8. Conclusão

- **1 câmera 720p:** homologada dentro das metas.
- **2 câmeras H.264:** homologadas dentro da meta de CPU <35%.
- **3 câmeras H.264:** funcional, mas fora da meta de CPU.
- **4 câmeras:** não homologado; 4º endpoint é H.265 e falha.
- **6 câmeras:** não testado.
- **Soak de 30 min em 2 câmeras:** executado. A primeira tentativa foi afetada
  por indisponibilidade externa de ~9 min; o retry ficou em 29,1% de CPU, com
  0 erros/reconexões em C1/C2, mas teve uma sequência de maximizar/restaurar por
  toque externo. **Homologado com ressalva de interação; falta repetir sem
  toques para um soak intocado.**
- A arquitetura local de 12 decoders não é suportada pela evidência. Para essa
  escala, uma origem externa que já forneça um mosaico pode ser usada quando
  compatível; o CamDeck Server não compõe mosaicos no MVP, e Frigate Birdseye é
  uma origem externa opcional. A conclusão histórica sobre 12 decoders locais
  permanece válida.

# Fase 03 — Benchmark do protótipo

**Status:** repouso, app aberto e **um stream H.264 2560×1440** medidos. O soak
de 30 min degradou e **não foi homologado**. 720p puro, 1080p, Birdseye, H.265/
MJPEG e 2/4/6 streams permanecem bloqueados.
**Data:** 2026-11-24
**APK principal:** release-test 1.551.197 bytes (1,48 MiB), SHA-256
`0aca16999d5630d3d31c21efa63ab165064b940413c5782598d2fec58b7ef795`.

> **Atualização 03C (app 0.1.0-alpha.2):** o substream 720p real foi medido
> (17,6% CPU), 2 câmeras ficaram em 29,4% e 3 em 46,3% (fora da meta); a 4ª
> câmera é H.265 e falhou. Ver `FASE-03C-BENCHMARK.md`. O soak de 03C não foi
> contínuo por queda externa.

## 1. Método

- Cada cenário: 120 s, 7 amostras de `/proc/stat` a cada 20 s (6 janelas).
- Soak com stream: 1.800 s, 91 amostras (90 janelas de 20 s).
- CPU calculada por delta de `/proc/stat` (4 núcleos = 400 ticks/s).
- Memória: `dumpsys meminfo`, `/proc/meminfo`, PSS do app.
- Térmica: `dumpsys thermalservice`, bateria.
- Nenhum número de stream foi inventado; cenários sem endpoint estão marcados
  como bloqueados.
- O tablet permaneceu em carga USB e tela ligada.
- O app usado nos cenários foi o release minificado instalado.

## 2. Cenários

| Cenário | Status | Observação |
|---|---|---|
| Android em repouso | **medido** | app force-stopped, home |
| App aberto sem reprodução | **medido** | release, tela cheia, sem stream |
| H.264 baixa resolução | **bloqueado** | sem endpoint separado |
| H.264 720p | **bloqueado** | o endpoint fornecido é 2560×1440, não 720p |
| H.264 1080p | **bloqueado** | sem endpoint |
| H.264 2560×1440 (endpoint único) | **medido** | saída 1280×720; formato codificado 2560×1440 |
| Birdseye | **bloqueado** | sem endpoint/restream |
| Dois streams | **bloqueado** | só um endpoint fornecido |
| Quatro streams | **bloqueado** | só um endpoint fornecido |
| Seis streams | **bloqueado** | só um endpoint fornecido |
| H.265 / MJPEG | **bloqueado** | sem endpoint |
| Soak 30 min com stream | **medido com degradação** | um stream H.264 2560×1440; 90 janelas |

## 3. Android em repouso

| Métrica | Valor |
|---|---:|
| CPU (6 janelas) | 6,0 / 6,1 / 6,2 / 6,0 / 6,0 / 6,5% |
| CPU média | **6,1%** |
| CPU pico | **6,5%** |
| PSS total | 1.410.574 kB |
| MemAvailable | **2.666.920 kB (2,54 GiB)** |
| Swap usado | 126.976 kB |
| zRAM físico | 15.796 kB |
| Processos | 318 |
| CPU / GPU / bateria | 51,6 / 50,6 / 34,2 °C |
| PSS do app | 0 (não está rodando) |

## 4. App aberto sem reprodução (release)

| Métrica | Valor |
|---|---:|
| CPU (6 janelas) | 6,6 / 6,8 / 6,9 / 6,9 / 6,9 / 7,0% |
| CPU média | **6,9%** (Δ +0,8 p.p. vs. repouso) |
| CPU pico | **7,0%** |
| PSS total | 1.395.075 kB |
| MemAvailable | **2.668.616 kB (2,54 GiB)** |
| Swap usado | 127.744 kB |
| zRAM físico | 15.720 kB |
| **PSS do app** | **17.936 kB (17,5 MiB)** |
| RSS do app | 126.132 kB (123,2 MiB, inclui páginas compartilhadas) |
| Processos | 317 |
| CPU / GPU / bateria | 51,5 / 49,2 / 33,5 °C |
| Cold start | 1.205 ms |
| Crash/ANR | nenhum |

Para comparação, o mesmo cenário com o APK **debug** deu PSS 42.319 kB e CPU
média 6,8%; o release é bem menor em memória. O RSS não deve ser somado ao PSS.

## 5. Stream H.264 2560×1440 (endpoint único)

Este é o único endpoint fornecido. O `dumpsys media.metrics` confirma
`width=2560`, `height=1440` no decoder; a saída exibida é 1280×720. Portanto,
**não é um 720p “puro”** e não serve para avaliar a meta de CPU específica de
720p. O decoder efetivo foi de hardware.

| Métrica | Resultado |
|---|---:|
| CPU (6 janelas) | 28,0 / 27,8 / 27,9 / 27,5 / 27,7 / 27,9% |
| CPU média | **27,8%** (referência de 20% é para 720p; este cenário é 1440p) |
| CPU pico | **28,0%** |
| PSS do app | **29.363 kB (28,7 MiB)** |
| RSS do app | 139.940 kB (136,7 MiB, inclui páginas compartilhadas) |
| MemAvailable | **2.594.800 kB (2,47 GiB)** |
| Swap / zRAM | 133.376 kB / 16.164 kB |
| CPU / GPU / bateria | **56,4 / 53,6 / 32,9 °C** |
| Decoder | `c2.allwinner.avc.decoder` (HW, vendor, init 75 ms) |
| Formato codificado | 2560×1440 |
| Tamanho de vídeo | 1280×720 |
| FPS declarado | 0 (RTSP não informou) |
| FPS efetivo | **~14,9** na janela; média 14,5–14,6 |
| Frames renderizados na janela | 4.052 → 5.481 (~1.429 em ~96 s) |
| Frames descartados na janela | **0 novos** |
| Frames descartados acumulados | 28 (0,5% desde o início, antes da janela) |
| Primeiro frame | **1.415 ms** |
| Player pronto | 2.845 ms |
| Buffering | 3 eventos / 9.388 ms, todos antes da janela; **0 durante os 120 s** |
| Reconexões / erros na janela | 0 / 0 |
| Crash/ANR | nenhum |

**CPU por processo (janela do `dumpsys cpuinfo`, percentuais por núcleo):**
app ≈34%, `system_server` 16%, HAL de mídia 13%, SurfaceFlinger 10%,
composer 7,7%, Bluetooth 3,2%. O app responde por cerca de **8,5% da capacidade
total de 4 núcleos**; o restante é sistema, HAL e composição. A meta de 20% é
para 720p e **não pode ser avaliada** com este stream 1440p; o valor medido é
27,8% no cenário 1440p.

A reprodução ficou estável nos 120 s (sem novos drops nem buffering), com
hardware confirmado. O início teve 9,4 s de buffering e 1,4 s até o primeiro
frame.

## 6. Teste de erro e reconexão

Endpoint local inacessível (`rtsp://127.0.0.1:8554/test`), apenas para exercitar
o caminho de falha:

| Evento | Resultado |
|---|---|
| Erro | `ERROR_CODE_IO_UNSPECIFIED`, causa `ConnectException`/`UnknownHostException` |
| Backoff | 2 s → 4 s → 8 s → 16 s (próximo seria 30 s) |
| Nova tentativa | recria o player e repete a conexão |
| Botão Parar | cancela tentativas e libera o player |
| URL no log | sanitizada, sem path/credenciais |
| Crash/ANR | nenhum |

Não houve reprodução; nenhum decoder foi inicializado.

**Reconexão app-level após o soak:** o botão **Parar** liberou o player e o PSS
caiu de 34.033 kB para **27.361 kB**. O botão **Conectar** reinicializou o
decoder em **63 ms**, entregou o primeiro frame em **1.259 ms** e ficou pronto
em **2.984 ms**, voltando a ~14,9 fps; PSS após reconectar: **24.217 kB**. Isso
valida liberação/reinit e ausência de crescimento. Uma queda real de rede não
foi provocada, pois isso exigiria alterar firewall/network segment/Wi-Fi; permanece
pendente.

## 7. Metas de desempenho

| Meta para 720p | Resultado | Avaliação |
|---|---|---|
| Decoder de hardware confirmado | `c2.allwinner.avc.decoder` HW/vendor | **atendido** |
| CPU total <20% (720p) | **720p não testado**; o stream 1440p mediu 27,8% | **não avaliado para 720p** |
| PSS do app <150 MiB | **28,7 MiB** no stream 1440p | **atendido no cenário medido** |
| MemAvailable >2 GiB | **2,47 GiB** no stream | **atendido** |
| Reprodução estável | 120 s sem novos drops/buffering; 30 min degradou | **parcial** (120 s OK; soak não homologado) |
| Sem ANR/crash | sim | **atendido** |
| Reconexão automática | validada em erro local | **atendido no caminho de erro** |
| Sem dependência externa | sim (sem GMS/analytics) | **atendido** |

A meta de **CPU total <20% não foi atendida** (27,8%), e o formato codificado
reportado é 2560×1440, embora a saída seja 1280×720. Portanto, este cenário não
homologa um 720p “puro”. PSS, MemAvailable, decoder de hardware e estabilidade
de 120 s foram atendidos. 1080p, Birdseye, múltiplos streams e 720p puro
continuam **pendentes**.

## 8. Comparação com a Fase 02

| Métrica | Fase 02 (T+15) | Fase 03 repouso | Fase 03 app aberto |
|---|---:|---:|---:|
| CPU média | 5,8% | 6,1% | 6,9% |
| MemAvailable | 2.899.764 kB | 2.666.920 kB | 2.668.616 kB |
| Swap usado | 65.792 kB | 126.976 kB | 127.744 kB |
| zRAM físico | 12.848 kB | 15.796 kB | 15.720 kB |
| PSS do app | — | 0 | 17.936 kB |
| Temperatura CPU/GPU/bateria | 52,7/50,7/34,7 °C | 51,6/50,6/34,2 °C | 51,5/49,2/33,5 °C |
| Stream H.264 2560×1440 (1) | — | — | **27,8% CPU; PSS 28,7 MiB; 56,4/53,6/32,9 °C** |
| Soak 30 min do stream | — | — | **31,0% CPU; PSS 34,0 MiB; 64,8/59,5/34,1 °C; degradou** |

A comparação **não é um A/B controlado**: as medições foram feitas em momentos
diferentes, com serviços e cache em estados diferentes. O efeito atribuível ao
app é a diferença app aberto − repouso: **+0,8 p.p. de CPU e +17,9 MB de PSS**.

## 9. Soak de 15 minutos (app aberto)

O soak de 15 minutos do app aberto (sem stream) foi executado para verificar
estabilidade/leak. **Não é um teste de reprodução** e não substitui o soak com
stream.

| Métrica | Resultado |
|---|---:|
| Duração | 900 s (45 janelas de 20 s) |
| CPU média | **6,8%** |
| CPU pico | **8,5%** (uma janela) |
| PSS do app no início | 17.779 kB |
| PSS do app no fim | 18.742 kB |
| Variação de PSS | +963 kB (+5,4%) |
| RSS do app no fim | 127.404 kB |
| MemAvailable | 2.664.716 kB (2,54 GiB) |
| Swap / zRAM | 127.744 kB / 15.720 kB |
| Temperatura CPU/GPU/bateria | 50,9 / 49,7 / 33,4 °C |
| Processos | 317 |
| Crash/ANR | nenhum |

A variação de ~0,9 MB em 15 min é compatível com cache/ruído de medição; não
houve crescimento contínuo aparente. Este soak é apenas de app aberto; o soak
com stream foi executado por 30 min na seção 10 e **degradou**, não sendo
homologado.

## 10. Soak de 30 minutos com stream

O soak foi executado no endpoint único (H.264 2560×1440 codificado, saída
1280×720). O app permaneceu vivo e responsivo, sem crash/ANR, mas o stream
**degradou** e terminou em buffering.

| Métrica | Resultado |
|---|---:|
| Duração | 1.800 s (90 janelas de 20 s) |
| CPU média | **31,0%** |
| CPU pico | **46,6%** (duas janelas atípicas: 46,6% e 41,6%) |
| PSS do app no início | 42.179 kB |
| PSS do app no fim | **34.033 kB** |
| PSS após parar | 27.361 kB |
| PSS após reconectar | 24.217 kB |
| MemAvailable | 2.532.688 kB (2,42 GiB) |
| Swap / zRAM | 133.376 kB / 16.160 kB |
| Temperatura no snapshot do soak | 64,8 / 59,5 / 34,1 °C |
| Temperatura após reconexão | 54,5 / 54,4 °C |
| Throttling | nenhum (`Thermal Status: 0`) |
| Processos | 312 |
| Crash/ANR | nenhum |
| Buffering concluído | 4 eventos / 41,9 s |
| Estado final | **buffering, `fpsNow=0`** |
| Erros/reconexões automáticas | 0 / 0 |

**Diagnóstico do soak:**

- O `dumpsys media.metrics` registrou `width=2560`, `height=1440`,
  `playback_duration_seconds=545` (≈9,1 min) e **8.203 frames** no decoder
  `c2.allwinner.avc.decoder`. Isso dá **≈15,05 fps durante os 545 s de vídeo
  efetivo**.
- O `fpsAvg` do app caiu para **2,7** considerando toda a sessão de ~50 min,
  porque o stream parou de entregar frames e entrou em buffering; o contador de
  buffering concluído (41,9 s) não inclui o período final ainda em buffering.
- A falha ocorreu no fornecimento do stream, não em crash do app. Não foi
  possível isolar se a causa foi rede, go2rtc ou servidor; não houve captura de
  pacotes nem alteração de infraestrutura.
- Após **Parar → Conectar**, o decoder reinicializou em 63 ms, o primeiro frame
  veio em 1.259 ms, o player ficou pronto em 2.984 ms e voltou a ~14,9 fps, com
  PSS de 24,2 MB. Isso mostra que o ciclo de vida/liberação do player está
  funcional.
- **O soak de 30 min não é homologado como estável.** O decoder sustenta ~15 fps
  quando recebe frames, mas o stream não permaneceu disponível por 30 min.
- O player **não emitiu erro** durante a parada; permaneceu em buffering. A
  reconexão automática atual só é acionada por `onPlayerError`/fim de stream,
  não por ausência prolongada de frames. Falta um watchdog de “sem frame por N
  segundos” para esse caso.

## 11. Bloqueio e próximos passos

Um endpoint H.264 2560×1440 foi fornecido e medido. O **máximo homologado é 1
stream** (nem 720p puro); o soak de 30 min degradou e não foi homologado. Ainda
faltam, para completar a homologação:

1. Substream H.264 de baixa resolução.
2. 720p “puro”.
3. H.264 1080p.
4. Birdseye, se habilitado.
5. Dois, quatro e seis streams independentes.

As URLs não devem ser gravadas no repositório. Credenciais, se necessárias,
devem ser de um usuário de teste e não serão registradas nos relatórios. Não
houve varredura de rede nem alteração em Frigate/go2rtc.

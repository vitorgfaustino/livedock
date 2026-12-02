# Changelog

Formato baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/).
Datas em ISO 8601 (America/Sao_Paulo).

## [0.4.0] — Fase 03C (app 0.1.0-alpha.2) — 2026-11-24

### Adicionado

- Watchdog de progresso por stream: 2 s de verificação, 10 s sem frames, 15 s
  de buffering em reprodução, 30 s de conexão; backoff 2/4/8/16/30 s com reset
  após 30 s estável.
- Credenciais RTSP cifradas com AES-GCM e chave no Android Keystore; URL sem
  userinfo/query persistida; logs sanitizados.
- `MultiActivity` experimental com 1/2/3/4/6 slots, `SurfaceView` e player
  independentes, watchdog/reconexão por câmera, inicialização escalonada,
  maximização por toque e retorno ao mosaico.
- Teste de watchdog com listener TCP local que aceita conexão e não responde
  RTSP: detectou buffering 30 s e reconectou.

### Corrigido

- Removidos os hooks `benchmark_url`/`benchmark_auto_start` do `MainActivity`.
- `MultiActivity`: crash de `GridLayout` ao iniciar/maximizar; ordem de reset dos
  `LayoutParams` corrigida.
- Backoff de slot resetava a cada reconexão e gerava loop de 2 s; agora preserva
  tentativas até 30 s de estabilidade.
- APK versionado como `0.1.0-alpha.2` (versionCode 2).

### Resultados

- 1 câmera 720p: CPU 17,6%, PSS 21,0 MiB, 6 FPS, 0 drops — meta <20% atendida.
- 2 câmeras H.264: CPU 29,4%, PSS 24,2 MiB, 6 FPS/câmera, 0 drops — meta <35%
  atendida.
- 3 câmeras H.264: CPU 46,3%, PSS 24,6 MiB, 0 drops — funcional, acima da meta.
- 1 câmera 720p, repetição no build final: CPU 17,4%, PSS 28,5 MB (processo
  acumulado), MemAvailable 2,38 GiB — confirma a meta <20%.
- 4ª câmera (H.265 704×480): falhou com `ERROR_CODE_IO_UNSPECIFIED`; 4 H.264
  distintos não disponíveis. 4 câmeras não homologado.
- 6 câmeras não testado.
- Soak 2 câmeras 30 min, primeira tentativa: 22,4% CPU média / 32,1% pico;
  PSS 28,7 → 28,0 MB; 20 erros e 20 reconexões por câmera por `ConnectException`;
  indisponibilidade externa de ~9 min; watchdog recuperou, mas apenas 72,5% do
  tempo teve vídeo.
- Retry do soak 2 câmeras 30 min: 29,1% CPU média / 33,9% pico; PSS 28,9 →
  31,0 MB (27,4 MB após Parar); 0 drops/erros/reconexões; 65,7/60,5 °C; sem
  throttling. Houve uma interação de maximizar/restaurar, então o resultado é
  válido com interação, mas falta repetir sem toques para um soak intocado.
- APK release-test: 1.576.133 bytes, SHA-256
  `8feabf110fa6c67c28fd242e5d9d423eb24c8f0c155cf99983c97797cb0e7e71`.
- APK debug: 13.131.452 bytes, SHA-256
  `ca04915b80f6ea89e403547b9450511c6bd95c7b9b6b66022b4b74ffe0e8bb55`.

### Limitações

- 4/6 câmeras não homologados; H.265 não reproduziu.
- Soak de 30 min ainda não foi executado sem interação de UI.
- Credenciais autenticadas não testadas ponta a ponta; `rtsps` não homologado.
- GMS/GSF, Android, firmware, Frigate/go2rtc e rede não foram alterados.

## [0.3.1] — 2026-11-24

### Adicionado

- Instrumentação com `DecoderCounters` e `AnalyticsListener`: decoder, flags
  HW/SW/vendor, frames renderizados, FPS efetivo, frames descartados e
  percentual, primeiro frame, buffering, reconexões e erros.
- Hook experimental de benchmark via extras `benchmark_url`/`benchmark_auto_start`
  (não registra a URL).
- Linhas `STATS` a cada 5 s no logcat, sanitizadas.

### Alterado

- APK release-test: 1.551.197 bytes (1,48 MiB), SHA-256
  `0aca16999d5630d3d31c21efa63ab165064b940413c5782598d2fec58b7ef795`.
- APK debug: 13.034.445 bytes (12,43 MiB), SHA-256
  `f8167b4324876bb3e2bc7fc0b1fca386a1bd86ce5a4263d7492057022ae12c30`.

### Resultados

- Um stream H.264 real: decoder `c2.allwinner.avc.decoder` HW/vendor.
- Formato codificado 2560×1440 (saída 1280×720); ~14,9 fps efetivos.
- CPU média 27,8% em 120 s. A meta <20% é para 720p e **não foi avaliada**
  nesse formato 1440p.
- PSS do app 28,7 MiB; MemAvailable 2,47 GiB; 0 novos drops em 120 s.
- Primeiro frame 1.415 ms; 9,4 s de buffering inicial; sem crash/ANR.
- Soak de 30 min: CPU 31,0%, PSS 34,0 MB, 64,8/59,5/34,1 °C, mas o stream
  parou de entregar frames (~15 fps em 545 s de vídeo efetivo e depois
  buffering). **Não homologado como estável.**
- Demais streams, 720p puro, 1080p, Birdseye e 2/4/6 permanecem bloqueados por
  falta de endpoints.

## [0.3.0] — 2026-11-24

### Adicionado

- Protótipo Android nativo em `app/`: Kotlin, Views/XML, Media3 1.4.1 RTSP,
  SurfaceView, sem Compose, WebView-player, GMS, Firebase ou telemetria.
- Build toolchain no Mac (autorizado): OpenJDK 17, command-line tools, SDK 34,
  Build-Tools 34.0.0. Gradle 8.7 via wrapper no projeto.
- APK debug (12,39 MiB) e release-test minificado (1,48 MiB), assinados com a
  chave Android Debug para teste local.
- Funcionalidades: URL RTSP, TCP, tela cheia horizontal, áudio desativado,
  reconexão 2/4/8/16/30 s, tela ligada, decoder/flags, resolução, FPS declarado,
  frames descartados, tempo de conexão, logs sanitizados.
- Documentação `FASE-03-PROTOTIPO.md`, `FASE-03-BENCHMARK.md` e
  `FASE-04-PROPOSTA.md`.
- Evidências em `reports/phase03/`.

### Alterado

- Roadmap reordenado: Fase 03 = protótipo/benchmark; Fase 04 = independência
  GMS/GSF; Fase 05 = launcher/HA/12 câmeras; Fase 06 = hardening.
- `app/homepanel` com `minSdk 31`, `targetSdk 34`, `compileSdk 34`.
- Nenhum pacote, configuração, firmware ou conta do tablet foi alterado.

### Resultados

- App abre sem crash; enumeração de 61 codecs.
- Decoders Allwinner: H.264 2048×2048/16 instâncias; H.265 e MJPEG com altura
  máxima reportada de 1072 px; H.264 é o candidato preferencial.
- App aberto (release): CPU 6,9%, PSS 17,9 MB, MemAvailable 2,54 GiB.
- Android em repouso: CPU 6,1%, MemAvailable 2,54 GiB.
- Erro/reconexão validado com endpoint local inacessível; backoff 2/4/8/16 s.
- Soak de 15 min do app aberto: CPU média 6,8%, PSS 17.779 → 18.742 kB,
  sem crash/ANR. Não substitui o soak com stream.
- Benchmark de streams **bloqueado**: sem endpoints RTSP.

### Segurança

- Permissões INTERNET + ACCESS_NETWORK_STATE (Media3); sem câmera, microfone,
  localização ou contatos.
- Configuração não persiste userinfo/query; logs sem path/credenciais.
- Nenhuma credencial, SSID ou IP registrado.

## [0.2.0] — 2026-11-24

### Adicionado

- Execução da Fase 02 (debloat controlado), autorizada pelo arquiteto responsável.
- `docs/audits/FASE-02-EXECUCAO.md` e `docs/audits/FASE-02-BENCHMARK.md`.
- `docs/audits/FASE-03-PROPOSTA.md` (não executada).
- Scripts `scripts/optimization/phase02-apply.sh`,
  `scripts/rollback/phase02-rollback.sh` e utilitários de snapshot/análise.
- `reports/phase02/` com snapshot lógico, logs, testes e benchmark.

### Alterado

- 7 pacotes desabilitados com `pm disable-user --user 0`:
  - `com.android.vending`
  - `com.google.android.googlequicksearchbox`
  - `com.google.android.apps.chromecast.app`
  - `com.google.android.apps.mediahome.launcher`
  - `com.google.android.apps.wellbeing`
  - `com.google.android.apps.nbu.files`
  - `com.google.android.apps.bard`
- `animator_duration_scale`: `null` → `0.0`.
- Um reboot controlado em 2026-11-24T18:44:01Z.

### Preservado

- `com.google.android.apps.photos` (visualizador padrão de imagem/vídeo).
- GMS, GSF, verifier, setupwizard, WebView, Gboard, Chrome, launcher3, SystemUI,
  Settings, Phone, FOTA, testes de fábrica, pacotes OEM, AnyDesk, DocumentsUI,
  package installer e componentes de mídia/rede/permissões.

### Resultados

- CPU em repouso: 5,8% (T+15), abaixo da meta de 10%.
- `MemAvailable`: 2.899.764 kB (2,77 GiB), +22,2% vs. pré.
- Swap: -82,0%; zRAM físico: -70,0%.
- 8 processos ativos dos pacotes desativados eliminados.
- Used PSS: +9,7%; PSS total de processos (used+cached): -17,3%.
- `logcat -b crash` vazio; mídia Allwinner e WebView preservados.
- Testes manuais de toque/teclado/vídeo/APK pendentes.

### Segurança

- Nenhum pacote desinstalado; nenhum dado ou conta apagado.
- Bootloader, Verified Boot, SELinux, firmware e partições inalterados.
- Rollback disponível e não acionado.

## [0.1.0] — 2026-11-24

### Adicionado

- Estrutura inicial do projeto HomePanel Lite.
- Regras permanentes de segurança e aprovação em `AGENTS.md`.
- Documentação de hardware, arquitetura e roadmap.
- Auditoria de baseline da Fase 01:
  - ambiente, boot, Treble, partições e segurança;
  - memória, PSS por processo, zRAM, CPU, frequências, térmica e armazenamento;
  - inventário de 178 pacotes e classificação em cinco grupos;
  - auditoria multimídia (Codec2/OMX, H.264, H.265, MJPEG, VP9, AV1);
  - avaliação de superfície de segurança e acesso remoto.
- Scripts de coleta, parsing e classificação somente leitura.
- Evidências brutas sanitizadas em `reports/baseline/raw/`.
- Proposta da Fase 02 em `docs/audits/FASE-02-PROPOSTA.md`.

### Alterado

- Nada no tablet.

### Removido

- Nada no tablet.

### Segurança

- Número de série, nome de usuário, conta Google e domínio pessoal removidos das
  evidências antes do armazenamento.
- Nenhum bootloader, firmware, SELinux, conta ou pacote foi modificado.

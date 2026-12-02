# Roadmap — HomePanel Lite

## Princípios

1. **Preservar o hardware e os drivers originais.** Nada de firmware alternativo
   enquanto o stack Allwinner atender.
2. **Mudanças reversíveis e incrementais.** Um grupo por vez, com rollback.
3. **Medir antes e depois.** Sem números inventados.
4. **Local por padrão.** Nenhuma dependência obrigatória de nuvem ou de GMS.
5. **Aprovação humana em cada gate.**

## Fase 00 — Preparação (concluída)

- Estrutura do projeto, regras de segurança e documentação base.

## Fase 01 — Auditoria e baseline (concluída em 2026-11-24)

Entregas:

- hardware confirmado;
- baseline de CPU, memória, zRAM, térmica e armazenamento;
- inventário e classificação de 178 pacotes;
- auditoria multimídia (Codec2/OMX, H.264, H.265, MJPEG, VP9, AV1);
- avaliação de segurança e acesso remoto.

Critério de saída: evidências sanitizadas, nenhuma alteração no tablet.

## Fase 02 — Otimização controlada (executada em 2026-11-24)

Escopo autorizado e executado:

- Grupo A: Play Store e app Google desabilitados; Google Assistant já estava
  desabilitado.
- Grupo B: Chromecast, mediahome, Wellbeing, Files e Bard desabilitados; Photos
  preservado por ser o visualizador padrão; 7 apps já estavam desabilitados.
- Grupo C: `animator_duration_scale=0.0`; as outras escalas já estavam em 0.0.
- Um reboot controlado e benchmark em T+2/T+5/T+15.

Resultado: 24 pacotes desabilitados, `MemAvailable` 2,77 GiB, swap -82%, zRAM
-70%, CPU 5,8% em repouso. `Used PSS` +9,7%, mas PSS total de processos -17,3%.
GMS/GSF permanecem habilitados.

Critério de saída: homologação manual de toque, teclado, vídeo e instalação de
APK; revisão do relatório.

## Fase 03 — Protótipo nativo e benchmark multimídia (executada em 2026-11-24)

Objetivo: homologar a reprodução RTSP real no tablet com um app nativo mínimo.

Entregas:

- projeto Android em `app/` (Kotlin, Views/XML, Media3 RTSP, SurfaceView);
- APK release de teste com 1,48 MiB, minificado, sem GMS/analytics;
- enumeração de codecs via `MediaCodecList`;
- reconexão automática com backoff 2/4/8/16/30 s;
- benchmark de Android em repouso e app aberto sem stream;
- validação de erro/reconexão com endpoint local inacessível;
- soak de 15 min do app aberto (sem stream): CPU 6,8%, PSS 17.779→18.742 kB,
  sem crash;
- **um stream H.264** com decoder `c2.allwinner.avc.decoder` HW/vendor:
  codificado 2560×1440, saída 1280×720, CPU 27,8% na janela de 120 s, PSS
  28,7 MiB, MemAvailable 2,47 GiB, 0 novos drops. O soak de 30 min **degradou**
  (stream parou de entregar frames; ~15 fps em 545 s de vídeo efetivo, depois
  buffering); **não homologado**. A meta de CPU <20% é para 720p e não foi
  avaliada nesse formato.

Bloqueio: ainda faltam 720p “puro”, 1080p, Birdseye, H.265/MJPEG e 2/4/6
streams. A quantidade homologada até agora é **1 stream** (1440p codificado).

Critério de saída: benchmark de 720p puro/1080p, Birdseye, H.265/MJPEG quando
disponível, múltiplos streams e soak de 30 min com stream.

## Fase 03C — Estabilidade e multistream (concluída com ressalvas)

Objetivo: corrigir a falta de detecção de stalls da Fase 03B, proteger
credenciais e medir 1/2/3/4/6 câmeras.

Entregas:

- app `0.1.0-alpha.2` com watchdog de progresso (2 s/10 s/15 s/30 s) e backoff
  2/4/8/16/30 s, com reset após 30 s estável;
- `MultiActivity` experimental com 1/2/3/4/6 `SurfaceView`s, players e watchdogs
  independentes, inicialização escalonada e maximização por toque;
- credenciais RTSP cifradas com AES-GCM/Android Keystore;
- hooks `benchmark_url`/`benchmark_auto_start` removidos;
- substream 720p real (1280×720): **17,6% CPU, PSS 21,0 MiB, 6 FPS, 0 drops**
  em 120 s — meta de CPU <20% atendida para 1 câmera;
- 2 câmeras H.264: **29,4% CPU**, PSS 24,2 MiB, 6 FPS, 0 drops — dentro de <35%;
- 3 câmeras H.264: 46,3% CPU — funcional, mas fora da meta;
- 4ª câmera disponível é H.265 e falhou; 4 H.264 não estavam disponíveis;
- soak de 30 min em 2 câmeras: primeira tentativa com queda externa de ~9 min
  (22,4% CPU média, 20 erros/reconexões); retry com 29,1% CPU, PSS 31,0 MB,
  0 erros/reconexões, mas com interação de maximizar/restaurar;
- backoff corrigido e retestado (2 → 4 → 8 → 16 s) no slot H.265.

Critério de saída: 4 câmeras com CPU <35%, PSS <150 MiB, MemAvailable >2 GiB,
sem crash/ANR e soak de 30 min no melhor cenário. **4 câmeras não homologado;
melhor cenário = 2 câmeras; retry do soak passou em CPU/memória, mas precisa ser
repetido sem interação de UI para ser intocado.**

## Fase 04 — Independência dos serviços Google (proposta; não autorizada)

> Depende do benchmark real da Fase 03 e do MVP da Fase 05. A numeração é
> temática; não desabilitar GMS/GSF antes de validar HA, câmeras e WebView.

Objetivo: reduzir a dependência de GMS/GSF e de conta Google.

Pré-condições:

- app HomePanel e player de câmeras homologados sem GMS;
- plano de atualização manual do WebView;
- decisão do usuário sobre conta Google e FCM;
- rollback testado para GMS/GSF.

Critérios de saída:

- HA e câmeras funcionando sem GMS;
- WebView operacional;
- CPU em repouso abaixo de 5%;
- `MemAvailable` acima de 2,5 GiB;
- 24 h sem crash loop.

Detalhes em `docs/audits/FASE-04-PROPOSTA.md`.

## Fase 05 — Launcher/quiosque, Home Assistant e 12 câmeras

Objetivo: transformar o protótipo em terminal dedicado.

Entregas previstas:

- modo launcher/quiosque (HOME intent, tela fixa, sem barra de status);
- integração Home Assistant REST + WebSocket;
- arquitetura C: mosaico composto no servidor + stream individual ao tocar;
- Birdseye como visão geral e até 4–6 substreams para parede local;
- operação offline, reconexão e política de tela/economia de energia.

Critérios de saída:

- app inicia sozinho após boot;
- 12 câmeras navegáveis sem decodificar 12 streams no tablet;
- consumo em idle menor que o baseline da Fase 02;
- nenhuma dependência de GMS para funções principais.

## Fase 06 — Homologação final, hardening e operação

- matriz final de codecs e streams;
- remoção/restrição de acesso remoto;
- ADB desligado em produção (ou protegido);
- network segment/rede local isolada;
- atualização manual controlada de WebView e apps;
- rotina de backup da configuração do app;
- aceitação final e documentação de recuperação.

## Fora de escopo

- desbloquear bootloader;
- root;
- firmware alternativo;
- alteração de SELinux/verity;
- publicação de dados ou imagens do ambiente.

## Gates

| Gate | Pergunta | Autorização |
|---|---|---|
| G1 | Baseline confiável e sem alterações? | concluído |
| G2 | Fase 02 executada e homologada? | **executada; homologação manual pendente** |
| G3 | Protótipo compila, instala, abre e soak app-open sem crash? | **concluído** |
| G3C | Watchdog, credenciais e 1/2/4 câmeras homologados? | **1/2 câmeras OK; 3 fora da meta; 4 não homologado; soak OK com interação** |
| G4 | Streams reais H.264 720p/1080p e 12 câmeras homologados? | **parcial: 1 stream H.264; faltam 720p puro, 1080p, 2–6 streams e 12 câmeras** |
| G5 | App/quiosque atende HA e câmeras? | futuro |
| G6 | Funciona sem GMS/GSF? | futuro |
| G7 | Operação local e segura por 7 dias? | futuro |

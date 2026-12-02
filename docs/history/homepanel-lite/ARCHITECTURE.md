# Arquitetura — HomePanel Lite

## 1. Situação atual

O tablet roda o Android 12 original da reference Android tablet, com:

- GMS/GSF ainda habilitados; Play Store, app Google, mediahome, Wellbeing, Files
  e Bard desabilitados na Fase 02;
- launcher AOSP `com.android.launcher3` como home padrão;
- camada Allwinner de mídia (Codec2 + OMX) e HAL de vídeo
  `android.hardware.media.aw.c2@1.0-service`;
- apps de usuário: Home Assistant, Reolink, AnyDesk, Alexa; alguns apps Google
  desabilitados;
- 4 GB de RAM e 54 GB de dados, com zRAM de 3,49 GB;
- protótipo nativo `net.homepanellite.app` instalado desde a Fase 03, sem GMS,
  com Media3 RTSP e um único `SurfaceView`.

O boot e a atualização do Play Store geram uma janela de carga alta
(dex2oat/verificação), mas o estado estável é leve. A arquitetura pretendida
aproveita o hardware e remove a dependência de nuvem, não o contrário.

## 2. Arquitetura pretendida

```text
┌──────────────────────────────────────────────────────────────┐
│                     Tablet reference Android tablet                      │
│                                                              │
│  ┌────────────────────────────────────────────────────────┐  │
│  │ App HomePanel (nativo, Kotlin, sem GMS)               │  │
│  │                                                        │  │
│  │  ┌──────────────┐  ┌──────────────┐  ┌─────────────┐  │  │
│  │  │ Launcher /   │  │ Grade de     │  │ Painel HA   │  │  │
│  │  │ Quiosque     │  │ câmeras      │  │ (REST + WS) │  │  │
│  │  └──────────────┘  └──────┬───────┘  └──────┬──────┘  │  │
│  │                           │                 │          │  │
│  │                    ┌──────▼───────┐  ┌──────▼──────┐   │  │
│  │                    │ Media3 /     │  │ HTTP/WS     │   │  │
│  │                    │ MediaCodec   │  │ local       │   │  │
│  │                    └──────┬───────┘  └─────────────┘   │  │
│  └───────────────────────────┼────────────────────────────┘  │
│                              │ Surface/SurfaceView          │
│  ┌───────────────────────────▼────────────────────────────┐  │
│  │ Stack de mídia do vendor: Codec2 + OMX Allwinner       │  │
│  │ H.264 / H.265 / MJPEG (VP9 não disponível em runtime)  │  │
│  └────────────────────────────────────────────────────────┘  │
└──────────────────────────────┬───────────────────────────────┘
                               │ LAN local
              ┌────────────────┼────────────────┐
              │                │                │
       ┌──────▼──────┐  ┌──────▼──────┐  ┌──────▼──────┐
       │ go2rtc      │  │ Frigate     │  │ Home        │
       │ RTSP/HLS    │  │ detectores  │  │ Assistant   │
       └──────┬──────┘  └──────┬──────┘  └─────────────┘
              │                │
       ┌──────▼──────┐  ┌──────▼──────┐
       │ Câmeras     │  │ Birdseye    │
       │ RTSP/H.264  │  │ (composite) │
       └─────────────┘  └─────────────┘
```

Nada sai para a internet por exigência do produto. Atualizações de APK e
WebView são feitas manualmente, em janela controlada.

## 3. Componentes

### 3.1 App nativo

- Kotlin, AndroidX, sem Google Play Services.
- `Media3` para reprodução e `MediaCodec` para seleção explícita de codec.
- Um `SurfaceView` por stream; evitar composição em WebView.
- Camada de rede própria (OkHttp) para Frigate/go2rtc e HA.
- WebSocket para eventos do Home Assistant; REST para comandos e estados.
- Persistência local mínima (DataStore/Room), sem conta e sem telemetria.

### 3.2 Launcher/quiosque

- O app declara `HOME` e vira launcher padrão.
- `device owner`/`LockTask` é o caminho para quiosque real; exige provisionamento
  e autorização própria (não faz parte da Fase 02).
- Alternativa inicial: tela cheia imersiva + `screen pinning`.
- Manter o launcher AOSP instalado como fallback até o app estar homologado.

### 3.3 Vídeo

- H.264 foi homologado em reprodução real com `c2.allwinner.avc.decoder`
  HW/vendor. O substream 1280×720 real consumiu **17,6% de CPU**, PSS **21,0
  MiB**, 6 FPS e 0 drops em 120 s (meta <20% atendida). O stream principal
  2560×1440 consumiu 27,8% e o soak de 30 min degradou; não foi homologado.
  A meta de 720p foi atendida em 1 câmera; 2/4 câmeras ainda serão medidas.
- H.265 é útil para reduzir banda, mas o `MediaCodecList` do aparelho reporta
  altura máxima de 1072 px no decoder de hardware (apesar de o XML declarar
  1080p); 1080p H.265 pode cair para software ou falhar. Validar antes de usar.
- MJPEG tem apenas 4 instâncias e 10–30 fps em 720p declarados; usar só como
  fallback de câmeras específicas.
- Evitar VP9 e AV1: VP9 não está registrado em runtime; AV1 não existe.
- Birdseye deve ser consumido como um stream adicional de baixa resolução, não
  como composição local de todas as câmeras.
- O protótipo usa a seleção padrão do Media3 e registra o decoder escolhido,
  flags de hardware/software/vendor e fallback. Só forçar um decoder por nome
  depois de verificar `isSizeSupported`/capacidades; medir com
  `dumpsys media.metrics` e `top`.

### 3.4 Home Assistant

- REST: `GET /api/states`, `POST /api/services/...`.
- WebSocket: `auth`, `subscribe_events`, `subscribe_trigger`.
- Token de longa duração guardado no Android Keystore; nunca em texto puro ou
  em log.
- Funcionar em LAN, sem DNS externo e sem GMS.

### 3.5 Frigate e go2rtc

- Frigate fornece API de eventos e o Birdseye.
- go2rtc fornece RTSP/HLS/WebRTC local; o app pode consumir RTSP diretamente ou
  HLS quando a latência não for crítica.
- Para grade ao vivo, preferir RTSP com baixa latência e sub-stream das câmeras.
- Limite inicial sugerido: 4 streams 720p; ampliar somente após a homologação
  real de streams da Fase 03/05.

## 4. Por que manter o Android original

- drivers proprietários de vídeo (Codec2/OMX), Wi-Fi AIC8800, toque e térmica;
- bootloader bloqueado e Verified Boot green;
- sem risco de brick ou de perder aceleração;
- o gargalo não é o kernel, e sim o conjunto de serviços Google em segundo plano.

## 5. Riscos arquiteturais

| Risco | Impacto | Mitigação |
|---|---|---|
| GMS removido quebra app de câmera/HA | Alto | testar HA/Reolink sem GMS antes; usar RTSP nativo |
| Codec cai para software | Alto | seleção explícita + medição de CPU/fps |
| 16 instâncias declaradas não são reais | Alto | homologar concorrência na Fase 05 |
| WebView desatualizado sem Play Store | Médio | evitar WebView no app; atualização manual |
| zRAM mascarar falta de RAM | Médio | medir PSS, pressão de memória e swap |
| Térmica em uso contínuo | Médio | teste de 30 min; limite de streams |
| Acesso remoto (AnyDesk) | Alto | remover em produção ou restringir por política |
| Patch de segurança antigo | Alto | isolar network segment, sem internet, acesso físico controlado |

## 6. Decisões pendentes para as próximas fases

- Qual launcher/teclado substituto será adotado (não decidir antes do app).
- Se o GMS será removido por completo ou mantido para atualizações.
- Se o Play Store será mantido apenas em janelas de manutenção.
- Se AnyDesk será removido ou mantido para suporte.
- Se o app usará WebView para o painel HA ou UI nativa.

Nenhuma dessas decisões foi tomada na Fase 03.


## 7. Protótipo nativo da Fase 03

O protótipo vive em `app/` e é deliberadamente pequeno:

- Kotlin, Android Views/XML, um `SurfaceView`, sem Compose e sem WebView;
- `androidx.media3:media3-exoplayer:1.4.1` + `media3-exoplayer-rtsp:1.4.1`;
- `RtspMediaSource` com transporte RTP/TCP opcional;
- áudio desativado por seleção de trilha e volume zero;
- reconexão automática com backoff de 2, 4, 8, 16 e 30 s;
- tela ligada durante buffering/reprodução;
- enumeração de codecs via `MediaCodecList` e exibição do decoder efetivo;
- watchdog de progresso: 2 s de verificação, 10 s sem frames, 15 s de buffering
  em reprodução, 30 s de conexão; backoff 2/4/8/16/30 s;
- `MultiActivity` experimental com 1/2/3/4/6 `SurfaceView`s, players e watchdogs
  independentes, inicialização escalonada e maximização por toque;
- credenciais RTSP em AES-GCM com chave no Android Keystore;
- logs sanitizados (sem userinfo, query ou path);
- configuração persistida sem credenciais em texto claro.

O app **não** é launcher, não usa GMS, não tem analytics/Firebase e não solicita
câmera, microfone, localização ou contatos.

## 8. Arquitetura recomendada para 12 câmeras

A recomendação abaixo é arquitetural e foi calibrada com **1, 2 e 3 streams
H.264** reais. O melhor cenário dentro da meta é **2 câmeras** (CPU 29,4% em
120 s; 29,1% no retry do soak de 30 min, com 31,0 MB e 0 erros/reconexões, mas
com uma interação de UI). 3 câmeras funcionam, mas consomem 46,3% (acima de
35%). A 4ª câmera disponível é H.265 e falhou. Não extrapolar para 12 câmeras.

| Opção | Tablet | Servidor | Latência | 12 câmeras | Recomendação |
|---|---|---|---|---|---|
| A. Birdseye único | 1 decoder, 1 surface | composição no Frigate | maior no composite | sim, visão geral | **padrão para visão geral** |
| B. mosaico de N substreams | N decoders | baixo | baixa por stream | não para 12; 4–6 no máximo | **parede de 4–6** |
| C. mosaico no servidor + troca para stream individual | 1 decoder no mosaico; 1 no foco | composição + restream | média no mosaico; baixa no foco | sim | **recomendada para 12** |

Recomendação: **C como arquitetura principal**, com A como fallback de baixo
custo e B limitado a **2–3 substreams H.264** no tablet. Para 12 câmeras, não
decodificar 12 streams localmente; usar mosaico composto no servidor/Birdseye e
1080p H.264 apenas no stream individual em foco. H.265 não foi homologado e a
4ª câmera H.265 falhou; MJPEG não escala para 12.

O teste de 1 stream 1440p mostrou CPU total de 27,8% em 120 s (31,0% no soak),
com o app respondendo por ~8,5% da capacidade de 4 núcleos e o restante
distribuído entre `system_server`, HAL de mídia, SurfaceFlinger e composer. A
meta <20% é para 720p e foi avaliada na 03C (17,6% em 1 câmera). Uma parede de
4–6 streams precisa ser medida antes de ser recomendada; 12 streams no tablet
não são suportados pela evidência atual. O soak de 30 min da Fase 03B (1440p)
não foi homologado porque o stream parou de entregar frames; a causa
(rede/go2rtc/app) não foi isolada.

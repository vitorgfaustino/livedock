# Fase 03 — Protótipo nativo e benchmark multimídia

**Status:** protótipo compilado, instalado e validado; um stream H.264 2560×1440
foi reproduzido por hardware, mas o soak de 30 min degradou (stream parou de
entregar frames) e não foi homologado. Demais cenários permanecem bloqueados.
**Data:** 2026-11-24
**Pacote:** `net.homepanellite.app`
**Versão:** `0.1.0-alpha.1` (versionCode 1)

## 1. Escopo e autorização

A Fase 03 foi autorizada para criar um protótipo Android nativo de reprodução
RTSP, instalar somente o APK desta fase via ADB e medir seu comportamento. Não
foi autorizado alterar firmware, root, SELinux, GMS/GSF, pacotes existentes,
Frigate ou Home Assistant. Nada disso foi alterado.

## 2. Auditoria do ambiente de desenvolvimento

| Item | Resultado |
|---|---|
| Host | macOS 26.6.2 / Darwin 25.6.0, arm64 |
| Espaço livre no início | ~478 GB |
| Java antes | ausente |
| Android SDK antes | ausente |
| Gradle antes | ausente |
| ADB antes | 1.0.41 / 37.0.1 (Homebrew) |

Componentes instalados com autorização:

- OpenJDK **17.0.21.1** via Homebrew (`openjdk@17`, keg-only; `JAVA_HOME` usado
  apenas no build, sem symlink global);
- Android command-line tools **15859902**;
- SDK Platform **34**;
- Build-Tools **34.0.0**;
- Platform-Tools **37.0.3**;
- Gradle **8.7** baixado localmente e wrapper gerado no projeto.

Nenhum Android Studio foi instalado. O `local.properties` aponta para o SDK e
está no `.gitignore`.

## 3. Stack e versões

| Componente | Versão |
|---|---|
| Kotlin | 1.9.24 |
| Android Gradle Plugin | 8.5.2 |
| Gradle Wrapper | 8.7 |
| compileSdk / targetSdk / minSdk | 34 / 34 / 31 |
| AndroidX Core KTX | 1.13.1 |
| AndroidX AppCompat | 1.7.0 |
| AndroidX Media3 ExoPlayer | 1.4.1 |
| AndroidX Media3 RTSP | 1.4.1 |
| JDK de build | 17 |

Versões fixadas no `build.gradle.kts` e no wrapper, para compilação reproduzível.
Não há Compose, Flutter, React Native, WebView-player, FFmpeg, Firebase,
analytics ou telemetria.

## 4. Estrutura do protótipo

```text
app/
├── settings.gradle.kts
├── build.gradle.kts
├── gradle.properties
├── gradlew / gradlew.bat
├── gradle/wrapper/
├── local.properties          (não versionado)
└── homepanel/
    ├── build.gradle.kts
    ├── proguard-rules.pro
    └── src/main/
        ├── AndroidManifest.xml
        ├── java/net/homepanellite/app/MainActivity.kt
        └── res/
            ├── layout/activity_main.xml
            ├── values/{strings,colors,themes}.xml
            └── drawable/ic_launcher.xml
```

## 5. Funcionalidades implementadas

- Campo de URL RTSP e botões **Conectar / Parar**.
- Reprodução em tela cheia, orientação horizontal (`sensorLandscape`).
- `SurfaceView` dedicado, sem WebView.
- Suporte inicial a H.264 (e tentativa de H.265/MJPEG conforme o stream).
- Transporte RTP/TCP opcional (`setForceUseRtpTcp`).
- Reconexão automática com backoff **2, 4, 8, 16 e 30 s**, indefinida até o
  usuário parar.
- Tela ligada durante buffering/reprodução.
- Áudio desativado por seleção de trilha (`TRACK_TYPE_AUDIO` desabilitada) e
  volume zero.
- Exibição do decoder efetivamente inicializado, com flags HW/SW/vendor.
- Métricas com `DecoderCounters`: frames renderizados, FPS efetivo, frames
  descartados, percentual, primeiro frame, buffering, reconexões e erros.
- Exibição de resolução, FPS declarado e FPS efetivo separadamente.
- Log de falhas sanitizado.
- Liberação do player em parada, erro, `onStop` e `onDestroy`.
- Armazenamento local sem credenciais: userinfo, query e fragment são removidos
  antes de salvar; o app não persiste senha.
- Enumeração de codecs via `MediaCodecList` no início e pelo botão **Codecs**.
- Sem GMS, sem conta Google, sem launcher padrão, sem permissões de câmera,
  microfone, localização ou contatos.


### 5.1 Instrumentação e ciclo de vida (Fase 03B)

- `AnalyticsListener.onVideoEnabled` captura o `DecoderCounters` do player.
- `onVideoDecoderInitialized` registra nome, HW/SW/vendor e tempo de init.
- `onRenderedFirstFrame` registra o tempo até o primeiro frame.
- `DecoderCounters.renderedOutputBufferCount` e `droppedBufferCount` alimentam
  frames renderizados, FPS efetivo e percentual de descarte.
- `onPlaybackStateChanged` conta eventos e tempo de buffering.
- `onPlayerError` e `scheduleReconnect` contam erros e reconexões.
- A cada 5 s o app emite uma linha `STATS` no logcat, sem URL/credenciais.
- `releasePlayer()` remove listeners, libera o player e registra `STATS release`;
  `onStop` e `onDestroy` também liberam. A reconexão cria um novo player após
  liberar o anterior; não há acúmulo de instâncias.
- O transporte é forçado com `RtspMediaSource.Factory.setForceUseRtpTcp(true)`.
  O cenário real usou TCP/8554. Não foi feita captura de pacotes para provar
  ausência de UDP; a configuração é explícita no código e no log (`TCP=true`).

## 6. Build e APK

Comando:

```bash
cd <WORKSPACE>
bash scripts/build/build-apk.sh release   # APK de teste
bash scripts/build/build-apk.sh debug     # desenvolvimento
```

| Variante | Tamanho | SHA-256 | Assinatura |
|---|---:|---|---|
| debug | 13.034.445 bytes (12,43 MiB) | `f8167b4324876bb3e2bc7fc0b1fca386a1bd86ce5a4263d7492057022ae12c30` | debug |
| release-test | 1.551.197 bytes (1,48 MiB) | `0aca16999d5630d3d31c21efa63ab165064b940413c5782598d2fec58b7ef795` | debug |

O release é minificado com R8, com recursos reduzidos e assinado com a chave
**Android Debug** apenas para teste local. Não usar em produção.

`aapt` confirma:

```text
package: net.homepanellite.app
versionCode=1 versionName=0.1.0-alpha.1
sdkVersion=31 targetSdkVersion=34 compileSdkVersion=34
uses-permission: INTERNET
uses-permission: ACCESS_NETWORK_STATE
```

O `DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION` é gerado pelo AndroidX e não é uma
permissão solicitada ao usuário.

**Instalação:** `adb install -r` OK; cold start de 1.205 ms (release) e 1.961 ms
(debug). Activity em foreground; sem crash na inicialização.

## 7. Decoders detectados pelo MediaCodecList

Saída do app:

| Codec | Tipo | Flags | Instâncias | Faixa de tamanho |
|---|---|---|---:|---|
| `c2.allwinner.avc.decoder` | video/avc | HW, vendor | 16 | 320–2048 × 240–2048 |
| `c2.allwinner.hevc.decoder` | video/hevc | HW, vendor | 16 | 192–1920 × 160–**1072** |
| `c2.allwinner.mjpeg.decoder` | video/x-motion-jpeg | HW, vendor | 4 | 32–1920 × 32–**1072** |
| `c2.android.avc.decoder` | video/avc | SW | 16 | 2–2048 × 2–2048 |
| `OMX.google.h264.decoder` | video/avc | SW | 16 | 2–2048 × 2–2048 |
| `c2.android.hevc.decoder` | video/hevc | SW | 16 | 2–2048 × 2–2048 |
| `OMX.google.hevc.decoder` | video/hevc | SW | 16 | 2–2048 × 2–2048 |

Total de codecs no sistema: **61**.

**Achado importante:** o `MediaCodecList` reporta altura máxima de **1072 px**
para os decoders de hardware H.265 e MJPEG, embora o XML do vendor declare
1080p. Portanto, 1080p H.265/MJPEG **não pode ser considerado suportado por
hardware** sem teste e possível fallback. H.264 aceita até 2048×2048.

## 8. Decoder efetivamente utilizado

No endpoint único fornecido, o decoder inicializado foi:

```text
c2.allwinner.avc.decoder | HW | vendor=true | init=75 ms
```

- Formato codificado reportado: **2560×1440**.
- Tamanho de vídeo reportado: **1280×720**.
- FPS efetivo: **~14,9** na janela de 120 s (média 14,5–14,6).
- Frames descartados: **0 novos** na janela; 28 acumulados antes dela.
- Primeiro frame: **1.415 ms**; player pronto: 2.845 ms.
- PSS do app: **29.363 kB (28,7 MiB)**.
- CPU total: **27,8%** no stream 1440p; a meta <20% é para 720p e não foi avaliada nesse formato.
- Temperatura: 56,4/53,6/32,9 °C; sem throttling.

O teste de erro com URL local inacessível continua separado e não inicializou
decoder. Antes do endpoint, esse era o único caminho de player exercitado.

## 9. Teste de erro e reconexão

Com URL local inacessível, o app registrou:

```text
Conectando (rtsp://127.0.0.1:8554/<stream>), TCP=true
Erro: ERROR_CODE_IO_UNSPECIFIED (causa=ConnectException/UnknownHostException)
Reconexão 1 em 2s
Reconexão 2 em 4s
Reconexão 3 em 8s
Reconexão 4 em 16s
Parado
Reprodução interrompida; player liberado.
```

A URL foi sanitizada (sem path/credenciais), o backoff funcionou e o botão
**Parar** cancelou as tentativas e liberou o player. A recuperação após queda
real de rede ainda não foi testada; isso exigiria alterar a rede/firewall, o que
está fora do escopo.

No teste app-level após o soak, **Parar → Conectar** liberou o player
(PSS 34.033 → 27.361 kB), reinicializou o decoder em 63 ms, entregou o primeiro
frame em 1.259 ms, ficou pronto em 2.984 ms e voltou a ~14,9 fps (PSS 24.217 kB).
Isso valida o ciclo de vida, mas não substitui um teste de queda de rede.

## 10. Segurança e privacidade

- Permissões efetivas: `INTERNET` e `ACCESS_NETWORK_STATE`. A segunda é adicionada pelo manifesto do Media3 (permissão normal, não perigosa); o código do app não a usa diretamente.
- Sem câmera, microfone, localização, contatos, armazenamento externo.
- Sem GMS, Firebase, analytics, anúncios ou telemetria.
- Configuração persistida sem userinfo/query/fragment; nenhuma senha em texto
  aberto.
- Logs exibem apenas `scheme://host:porta/<stream>`.
- RTSP é texto claro por padrão. Em rede não confiável, usuário/senha e vídeo
  podem ser interceptados. `rtsps` é aceito na validação, mas **não homologado**.
- O APK de teste é assinado com chave debug; não é um artefato de produção.
- O app não é launcher padrão e não tem serviço em segundo plano.

## 11. Limitações e problemas encontrados

| Item | Situação |
|---|---|
| Endpoints RTSP | um endpoint H.264 medido; demais cenários pendentes |
| Decoder real | `c2.allwinner.avc.decoder` HW/vendor confirmado |
| FPS efetivo | ~14,9 fps via `DecoderCounters`; FPS declarado 0 no RTSP |
| CPU total | 27,8% no stream 1440p; meta de 720p não avaliada |
| Formato codificado | 2560×1440; saída 1280×720; não é 720p “puro” |
| Multi-player | não implementado nesta rodada; apenas um endpoint disponível |
| Stall sem erro | player fica em buffering; não há watchdog de ausência de frames para reconectar |
| Latência | não medida; sem metodologia confiável nesta fase |
| H.265/MJPEG | não testados; altura máxima reportada 1072 |
| `rtsps` | aceito na URL, não homologado |
| `create(uri)` | API incorreta na primeira tentativa; corrigido para `createMediaSource(MediaItem.fromUri(uri))` |
| `onDecoderInitialized` | assinatura incorreta; corrigido para `onVideoDecoderInitialized` |
| `Uri.Builder.userInfo` | inexistente; sanitização refeita via `authority` |
| targetSdk 31 | lint fatal no release; ajustado para 34 |
| APK debug | 12,43 MiB; release minificado em 1,48 MiB |
| Soak 30 min com stream | medido com degradação; **não homologado** (stream parou de entregar frames) |


### 11.1 Auditoria de dependências (sem atualização)

Consulta às metadatas oficiais em 2026-11-24:

| Dependência | Fixada | Última estável disponível | Decisão |
|---|---|---|---|
| Media3 ExoPlayer/RTSP | 1.4.1 | 1.11.1 | não atualizar nesta fase; exige revalidar RTSP/codecs |
| AndroidX AppCompat | 1.7.0 | 1.8.0 | não atualizar; sem impacto no player |
| Kotlin Gradle Plugin | 1.9.24 | 2.4.21 | não atualizar; mudaria toolchain |
| Android Gradle Plugin | 8.5.2 | 9.5.2 | não atualizar; exigiria Gradle/SDK novos |

Não foi feita uma auditoria de CVEs; os números acima são apenas
disponibilidade de versões. Atualizações indiscriminadas de Media3/AGP/Kotlin
podem alterar seleção de decoder, RTSP e comportamento do build, e por isso
devem ser tratadas em fase própria com regressão completa. Nenhuma dependência
foi atualizada nesta fase.
## 12. Bloqueio para continuar

Um endpoint H.264 foi fornecido e medido. Ainda faltam:

1. Substream H.264 de baixa resolução.
2. 720p “puro” (o endpoint medido reporta formato codificado 2560×1440).
3. H.264 1080p.
4. Birdseye.
5. Dois, quatro e seis streams simultâneos.
6. H.265/MJPEG.
7. Soak de 30 min com stream (medido com degradação; não homologado).

Para desbloquear, fornecer URLs RTSP do go2rtc/Frigate por canal local, sem
incluí-las no repositório. Se houver credenciais, usar um usuário de teste e
informar que a URL não deve ser registrada. Não foi feita varredura de rede nem
alteração no Frigate/go2rtc.

## 13. Testes manuais pendentes

- H.265 e MJPEG em reprodução real.
- Toque físico, teclado e rotação.
- Tela ligada durante reprodução (comportamento visual).
- Reconexão após queda real de rede.
- 2/4/6 streams e 12 câmeras.
- Repetir o soak de 30 min com stream estável (o atual degradou).

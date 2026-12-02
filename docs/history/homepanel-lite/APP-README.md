# HomePanel Lite — protótipo Android

Aplicativo experimental de reprodução RTSP, base do futuro HomePanel Lite.
Não é launcher, não usa GMS e não tem analytics/Firebase.

## Requisitos

- JDK 17
- Android SDK Platform 34 e Build-Tools 34.0.0
- `ANDROID_HOME` apontando para o SDK
- Gradle Wrapper incluso (Gradle 8.7)

## Build

```bash
cd app
export JAVA_HOME=/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home
export ANDROID_HOME=/opt/homebrew/share/android-commandlinetools
./gradlew :homepanel:assembleRelease
```

Ou, a partir da raiz do projeto:

```bash
bash scripts/build/build-apk.sh release
bash scripts/build/install-apk.sh
```

## Saídas

- `app/homepanel/build/outputs/apk/release/homepanel-release.apk`
- `reports/phase03/artifacts/homepanel-lite-0.1.0-alpha.2-release-test.apk`

O release é minificado pelo R8 e assinado com a chave **debug** apenas para
teste local. Não é um APK de produção.

## Funcionalidades

- URL RTSP, conectar/parar, RTP/TCP, tela cheia horizontal.
- Media3 ExoPlayer + RTSP + SurfaceView.
- Áudio desativado por seleção de trilha e volume zero.
- Watchdog de progresso (2 s; sem frames 10 s; buffering 15 s; conexão 30 s)
  com backoff 2/4/8/16/30 s e reset após 30 s estável.
- Credenciais RTSP cifradas com AES-GCM e chave no Android Keystore.
- `MultiActivity` experimental com 1/2/3/4/6 slots, players/watchdogs
  independentes, inicialização escalonada e maximização por toque.
- Decoder, resolução, FPS efetivo, frames descartados, tempo de conexão.
- Log sanitizado; configuração sem userinfo/query em texto aberto.

## Limitações

- H.265 não reproduziu no endpoint testado; MJPEG não homologado.
- 4/6 câmeras não homologados; melhor cenário 2 câmeras H.264.
- Retry do soak de 30 min em 2 câmeras passou em CPU/memória, mas teve
  interação de maximizar/restaurar; falta repetir sem toques.
- O campo de URL pode manter o foco e o teclado pode cobrir a grade; corrigir no
  próximo build.
- RTSP é texto claro; `rtsps` não foi homologado.
- Credenciais autenticadas não testadas ponta a ponta.

## Segurança

Permissões efetivas: `INTERNET` e `ACCESS_NETWORK_STATE` (esta última exigida pelo Media3; permissão normal). Sem câmera, microfone,
localização, contatos, armazenamento externo, GMS, Firebase ou telemetria.

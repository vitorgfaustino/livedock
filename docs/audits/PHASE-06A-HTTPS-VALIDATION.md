# Fase 06A — Correções de homologação HTTPS

**Data:** 26/11/2026
**Branch:** `agents/phase-06a-https-validation`
**Base:** `origin/develop` em `5ebde47` (merge do PR #12)
**Ambiente:** HTTPS operacional via reverse proxy em hostname de desenvolvimento omitido;
container de desenvolvimento; câmeras reais autorizadas.
**Estado:** correções implementadas, testadas e integradas em `develop` pelo PR
#13 (`9313e02`). reverse proxy, firewall, DNS, VPN, Frigate, go2rtc e câmeras reais não
foram modificados.

## 1. Causas identificadas

### WebRTC/WHEP 403

O reverse proxy entrega ao Server `Host` externo e
`X-Forwarded-Proto: https`, com peer na faixa de gerenciamento, presente em
`CAMDECK_TRUSTED_PROXIES`. As requisições WHEP feitas pelo reverse proxy retornaram `201`
para H264 nos logs.

Os `403` reproduzidos em `POST /media/whep/...` vinham de requisições
loopback (túnel SSH) depois de `CAMDECK_SECURE_COOKIES=true`: a validação de
`Origin` forçava o esquema esperado para HTTPS mesmo quando o hop local era
HTTP. Uma sessão presente no túnel, com `Origin: http://127.0.0.1:8080`,
portanto, era recusada antes de chegar ao MediaMTX.

Correção: `playbackRequestAllowed` agora deriva o esquema de TLS direto ou de
`X-Forwarded-Proto`/`X-Forwarded-Scheme`, somente quando o peer está em
`CAMDECK_TRUSTED_PROXIES`. Loopback direto usa HTTP. O host é normalizado para
remover `:443`/`:80` padrão. CSRF, `Sec-Fetch-Site`, `Origin`, host e trusted
proxies continuam obrigatórios. Nenhum controle foi desabilitado.

### HLS H265

O MediaMTX 1.21.4 com `hlsVariant: mpegts` respondeu:

```text
the MPEG-TS variant of HLS supports H264 video only
```

A configuração efetiva e os templates de instalação passaram a usar
`hlsVariant: fmp4`. O proxy do Server já aceita e reescreve playlists fMP4 e
encaminha `init.mp4` e segmentos `.mp4` sem alterar o conteúdo.
Não há transcodificação.

### Android H265

O sintoma era `ERROR_CODE_IO_UNSPECIFIED` com
`RtspPlaybackException` aproximadamente um segundo após o início. O ADB mostrou:

- `c2.allwinner.hevc.decoder` inicializado em modo HW;
- formato real `704x480`, `hvc1.1.6.L150`;
- falha em `androidx.media3.exoplayer.rtsp.reader.RtpH265Reader.consume`
  linha 106.

A linha 106 da Media3 1.4.1 lança
`UnsupportedOperationException("need to implement processAggregationPacket")`.
A câmera real envia H265 em RTP Aggregation Packet (AP), que a versão 1.4.1 não
implementa. O MediaCodec e o hardware não eram a causa.

Correção: Media3 1.8.0, estável atual, com `compileSdk` 35. A implementação de
`processAggregationPacket` existe desde a 1.5.0; a 1.4.1 não a possui.
`targetSdk` 34, versionCode, versionName, applicationId, namespace e assinatura
foram preservados. Guava transitiva passou de 33.0.0-android para
33.3.1-android.

## 2. Testes executados

### Server

| Comando | Resultado |
|---|---|
| `go test ./...` | aprovado |
| `go test -race ./...` | aprovado |
| `go vet ./...` | aprovado |

Novo teste cobre: origem HTTP do túnel com `SecureCookies`, origem HTTPS via
proxy confiável, `Host` externo com `:443`, origem HTTP recusada atrás de HTTPS
e CSRF ausente recusado. O teste existente do callback interno continua
rejeitando `Forwarded`, `X-Forwarded-For`, `X-Forwarded-Proto` e `X-Real-IP`.

### Android

| Comando | Resultado |
|---|---|
| `./gradlew testDebugUnitTest` | 55 testes, 0 falhas, 0 erros |
| `./gradlew lintDebug` | 0 erros, 91 avisos |
| `./gradlew assembleRelease` | aprovado |

### Web atrás do reverse proxy

- WHEP H264: `201`, Chromium 158 com vídeo `readyState=4` e `currentTime`
  avançando.
- WHEP H265: `502` com `codecs not supported by client` no Chromium; é uma
  limitação do codec WebRTC do navegador, não 403.
- HLS H264: master, variante, `init.mp4` e segmento com `200`.
- HLS H265: master, variante, `init.mp4` e segmento com `200`; Chromium/HLS.js
  reproduziu com `readyState=4`.
- Playlist master de H265: `CODECS="hvc1.1.6.L150.0"`, 704x480, 6 fps.
- Proxy HLS: `init.mp4` 681/756 bytes e segmentos `.mp4` de ~45–124 KB.

### APP release

- H264 real 1280x720: individual e grade.
- H265 real 704x480: individual e grade, decoder HW, primeiro frame ~0.7–1.4 s,
  zero frames descartados na janela curta.
- Sincronização após reinício do `camdeck-server`: catálogo `200`, players
  existentes continuaram e a sessão gerenciada persistiu.
- Revogação real pelo `/devices`: `204`, sessões RTSP encerradas no MediaMTX e
  APP retornou ao estado desconectado.
- Standalone preservado; o dispositivo revogado exige nova conexão da conta.

## 3. Builds

### Server

| Artefato | Tamanho | SHA-256 |
|---|---:|---|
| `camdeck-server-linux-amd64` | 14.917.794 bytes | `a7489ff6b269f5dc57a9414d016b6e81f58a28558061a775265fd3de616f83ad` |
| `camdeck-server-linux-arm64` | 14.024.866 bytes | `b01d7c80b1975f9238ed1cb0105b21c8c01f41f3588df65e92408a666be2389d` |

### APP

| Artefato | Tamanho | SHA-256 |
|---|---:|---|
| `app-release.apk` | 1.820.927 bytes | `e998452a72906c75b69d9dd77985eef758c0c8c280b42c758a00776f922d8747` |

## 4. Implantação e rollback

- Server AMD64 instalado em `/opt/camdeck/camdeck-server`.
- Binário anterior à 06A preservado em
  `/opt/camdeck/camdeck-server.pre-06a` (SHA-256
  `7eb4fe4182e25fc916509de941158df4a73c8f6507e7cdbdfd3954daa3b5132e`).
- Configuração MediaMTX anterior preservada em
  `/etc/mediamtx/mediamtx.yml.pre-06a` (SHA-256
  `1ed59b40978e4173d1ffe3dd7b549f12bd6990aaefe42925c1cb7fb60697b3b7`);
  configuração atual com fMP4 validada por `--validate-conf`.
- Banco SQLite anterior à Fase 06 permanece em
  `/var/lib/camdeck/camdeck.db.pre-phase06`; a Fase 06A não alterou o esquema.
- APK release instalado in-place; hash do APK instalado confere com o artefato.
- Usuário e dispositivo sintéticos e a sessão de teste por `curl` foram
  removidos; o banco ficou com o administrador, o dispositivo de homologação
  revogado e a sessão administrativa do proprietário preservada.

Rollback:

```bash
sudo install -m 0755 /opt/camdeck/camdeck-server.pre-06a /opt/camdeck/camdeck-server
sudo install -m 0640 -o root -g mediamtx /etc/mediamtx/mediamtx.yml.pre-06a /etc/mediamtx/mediamtx.yml
sudo systemctl restart camdeck-server mediamtx
```

A variante MPEG-TS pode ser restaurada, mas volta a limitar HLS a H264.
O rollback do banco deve seguir o procedimento WAL/SHM documentado em
`docs/server/INSTALLATION.md`.

## 5. Limitações restantes

- H265 WebRTC no Chromium não é suportado pelo codec WebRTC do navegador;
  use HLS. A alternância automática H265 WebRTC→HLS não foi homologada em
  navegador real; HLS explícito foi validado.
- Safari e HLS nativo não foram automatizados.
- RTSP continua em texto claro; usar LAN/VPN.
- A revogação de sessão já aberta depende do Control API; essa rodada conseguiu
  o `kick` real.
- Não houve soak prolongado, benchmark de hardware ou validação de 12 câmeras.
- O dispositivo usado na homologação foi revogado ao final do teste; a conta
  precisa reconectar pelo modo gerenciado.
- reverse proxy, firewall, DNS, VPN, Frigate, go2rtc e câmeras reais não foram alterados.

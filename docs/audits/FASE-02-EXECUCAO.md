# Fase 02 — Execução do debloat controlado

**Status:** executada em 2026-11-24; aguardando revisão e homologação
**Autorização:** Fase 02 aprovada pelo arquiteto responsável, com escopo restrito
aos Grupos A, B e C deste documento.
**Reboot:** um único reboot controlado, após validação dos três grupos.

## 1. Escopo executado

| Grupo | Escopo | Resultado |
|---|---|---|
| A | `com.android.vending`, `com.google.android.googlequicksearchbox`, `com.google.android.apps.googleassistant` | 2 desabilitados; 1 já estava desabilitado |
| B | 13 apps Google opcionais | 5 desabilitados; 1 preservado; 7 já estavam desabilitados |
| C | escalas de animação | 1 alterada; 2 já estavam em 0.0 |
| Fora do escopo | GMS, GSF, WebView, Chrome, launcher, teclado, mídia, rede, FOTA, testes de fábrica, AnyDesk, pacotes OEM | **não modificados** |

Nenhum aplicativo foi desinstalado, nenhum dado foi apagado, nenhuma conta foi
alterada, nenhum firmware/partição/SELinux foi tocado.

## 2. Preparação e snapshot

- Projeto: `<WORKSPACE>`.
- ADB: dispositivo `reference Android tablet` conectado, autorizado.
- Snapshot lógico em `reports/phase02/pre-state/`:
  - identidade, boot, uptime, boot_id;
  - listas de pacotes habilitados/desabilitados;
  - estado individual de cada pacote-alvo (`packages.tsv` e dumps filtrados);
  - animações originais (`animations.tsv`);
  - memória, PSS, swap, zRAM, CPU, térmica, bateria, processos, mídia, WebView,
    launcher, IME e crash buffer.
- Baseline pré-alteração (host, 2026-11-24 ~18:36 UTC):
  - CPU: **5,6% / 5,6% / 5,3%** de 4 núcleos;
  - `MemAvailable`: **2.373.012 kB**;
  - PSS usado: **1.011.253 kB**;
  - swap usado: **366.080 kB**; zRAM físico: **42.852 kB**;
  - CPU 53,1 °C; GPU 51,4 °C; bateria 35,2 °C;
  - 313 processos; 161 pacotes habilitados / 17 desabilitados.

O snapshot é lógico, não é backup integral de firmware.

## 3. Grupo A — principais consumidores de CPU

### 3.1 Ações

| Pacote | Versão | Estado inicial | Ação | Estado final |
|---|---|---|---|---|
| `com.android.vending` | 54.4.11-31 | habilitado (`enabled=1`) | `pm disable-user --user 0` | desabilitado |
| `com.google.android.googlequicksearchbox` | 17.58.16.ve.arm64 | habilitado (`enabled=0`) | `pm disable-user --user 0` | desabilitado |
| `com.google.android.apps.googleassistant` | 0.1.440967883 | já desabilitado (`enabled=3`) | nenhuma | desabilitado |

Comandos executados:

```bash
adb shell pm disable-user --user 0 com.android.vending
adb shell pm disable-user --user 0 com.google.android.googlequicksearchbox
```

### 3.2 Validação

| Teste | Resultado |
|---|---|
| Launcher | `com.android.launcher3/.SearchLauncher` em foreground; processo vivo |
| Settings | `com.android.settings/.Settings` abriu; `mCurrentFocus` confirmado |
| Wi-Fi | `wifi_on=1`; “Wi-Fi is enabled”; network agent Wi-Fi presente |
| Touchscreen | dispositivo `TOUCH`/`TOUCH_MT` presente no `dumpsys input` |
| Teclado | Gboard (`com.google.android.inputmethod.latin`) como IME atual e bound |
| ADB | `device` |
| WebView | `com.google.android.webview` 151.0.7922.199, multiprocessado |
| Crash logs | `logcat -b crash` vazio; sem `FATAL EXCEPTION`/`ANR` |
| Processos do grupo | `vending` e `googlequicksearchbox` sem processos |

### 3.3 Métricas após o Grupo A

- CPU: **5,3% / 5,2% / 5,1%** de 4 núcleos.
- `MemAvailable`: **2.580.376 kB** (+207.364 kB).
- PSS usado: **1.144.158 kB** (+132.905 kB).
- Swap usado: **292.352 kB** (-73.728 kB); zRAM físico: **15.532 kB** (-27.320 kB).
- CPU 54,3 °C; GPU 51,3 °C; bateria 35,4 °C.
- 312 processos; 159 habilitados / 19 desabilitados.

O PSS subiu porque páginas que estavam em swap voltaram para a RAM quando os
processos do Play Store/app Google foram encerrados (swap caiu 73.728 kB). O
ganho real nesta janela é de memória disponível e swap, não de PSS. Não houve
regressão funcional.

## 4. Grupo B — aplicativos Google opcionais

### 4.1 Ações

| Pacote | Versão | Estado inicial | Ação | Estado final |
|---|---|---|---|---|
| `com.google.android.apps.photos` | 8.2.0.1026567706 | habilitado | **preservado** | habilitado |
| `com.google.android.apps.chromecast.app` | 4.29.26.1 | habilitado | desabilitado | desabilitado |
| `com.google.android.apps.mediahome.launcher` | mh.release.1.108.1007060659 | habilitado | desabilitado | desabilitado |
| `com.google.android.apps.wellbeing` | 1.50.1015162751 | habilitado | desabilitado | desabilitado |
| `com.google.android.apps.nbu.files` | 1.12582.983680946.3-release | habilitado | desabilitado | desabilitado |
| `com.google.android.apps.bard` | 1.0.1009090390 | habilitado | desabilitado | desabilitado |
| `com.google.android.apps.docs` | — | já desabilitado | nenhuma | desabilitado |
| `com.google.android.apps.books` | — | já desabilitado | nenhuma | desabilitado |
| `com.google.android.apps.youtube.music` | — | já desabilitado | nenhuma | desabilitado |
| `com.google.android.apps.youtube.kids` | — | já desabilitado | nenhuma | desabilitado |
| `com.google.android.videos` | — | já desabilitado | nenhuma | desabilitado |
| `com.google.android.keep` | — | já desabilitado | nenhuma | desabilitado |
| `com.google.android.apps.tachyon` | — | já desabilitado | nenhuma | desabilitado |

**Photos foi preservado** porque é o handler padrão de imagem e vídeo
(`HostPhotoPagerActivity` resolve para `image/jpeg` e `video/mp4`). Desativá-lo
removeria a visualização padrão de mídia local. A decisão é reversível e pode ser
revista na Fase 03, após um visualizador substituto.

**DocumentsUI foi preservado** (`com.google.android.documentsui` é o handler de
`OPEN_DOCUMENT`), assim como `com.google.android.packageinstaller`.

### 4.2 Validação

| Teste | Resultado |
|---|---|
| Launcher | `com.android.launcher3/.SearchLauncher` em foreground; processo vivo |
| Settings | abriu; `mCurrentFocus` confirmado |
| DocumentsUI | `OPEN_DOCUMENT` resolve para `com.google.android.documentsui/...PickActivity` |
| Visualizador de imagem | resolve para Photos (preservado) |
| Wi-Fi | `wifi_on=1`; “Wi-Fi is enabled” |
| Teclado | Gboard bound |
| ADB | `device` |
| WebView | 151.0.7922.199 |
| Processos do grupo | Chromecast, mediahome, Wellbeing, Files e Bard sem processos |
| Crash logs | vazio; sem `FATAL EXCEPTION`/`ANR` |
| Instalador de APK | pacote `com.google.android.packageinstaller` habilitado; resolução por URI sintética não encontrou activity — ver pendência |

### 4.3 Métricas após o Grupo B

- CPU: **5,7% / 5,2% / 5,6%** de 4 núcleos.
- `MemAvailable`: **2.593.820 kB** (+220.808 kB vs. pré).
- PSS usado: **1.087.962 kB** (+76.709 kB vs. pré).
- Swap usado: **277.760 kB** (-88.320 kB); zRAM físico: **11.708 kB** (-31.144 kB).
- CPU 53,0 °C; GPU 51,8 °C; bateria 35,3 °C.
- 311 processos; 154 habilitados / 24 desabilitados.

O PSS continuou acima do pré, novamente com swap e zRAM menores. GMS e
`system` cresceram durante as janelas; a comparação pós-reboot é a mais válida.

## 5. Grupo C — animações

Valores originais:

```text
window_animation_scale=0.0
transition_animation_scale=0.0
animator_duration_scale=null
```

Ações:

- `window_animation_scale`: já 0.0 — nenhuma alteração;
- `transition_animation_scale`: já 0.0 — nenhuma alteração;
- `animator_duration_scale`: `null` → `0.0`.

Comando:

```bash
adb shell settings put global animator_duration_scale 0.0
```

O rollback restaura `animator_duration_scale` com `settings delete`, pois o valor
original era ausente.

Não foram alterados resolução, densidade, governador, frequência, zRAM, swap,
limite de processos, térmica, gráficos ou bateria.

## 6. Validação pré-reboot

Arquivo: `reports/phase02/tests/pre-reboot.txt`.

| Item | Resultado |
|---|---|
| ADB | `device` |
| Bootloader | `flash.locked=1` |
| Verified Boot | `green` |
| dm-verity | `enforcing` |
| SELinux | `Enforcing` |
| Pacotes | 154 habilitados / 24 desabilitados |
| Protegidos | GMS, GSF, verifier, setupwizard, WebView, Gboard, Chrome, launcher3, SystemUI, Settings, Phone, FOTA, testes de fábrica, OEM e AnyDesk **habilitados** |
| Launcher | launcher3 |
| IME | Gboard |
| WebView | 151.0.7922.199 |
| Wi-Fi | habilitado |
| Mídia | `media.player`, `media.extractor`, `media.resource_manager`, `media.metrics`, `media.codec`, `media.swcodec` e HAL Allwinner ativos |
| Crash buffer | vazio |

## 7. Reboot controlado e estado pós-reboot

- Reboot enviado em **2026-11-24T18:44:01Z**.
- Um único reboot, após os três grupos validados.
- `sys.boot_completed=1` em **2026-11-24T18:46:37Z**, com uptime de 143 s
  (≈2m36s após o comando de reboot).
- `boot_id` mudou de `859d23aa-0a3b-45ce-a21a-16dfa3ebcee5` para
  `47eec9af-41b0-4485-88e1-dde29d7e46e6`: reboot confirmado.
- ADB reconectou como `device`.
- Bootloader `locked`, Verified Boot `green`, verity `enforcing`, SELinux
  `Enforcing`.
- 155 pacotes habilitados / 24 desabilitados.
- Os 7 pacotes desabilitados continuam desabilitados após o reboot.
- Todos os protegidos continuam habilitados (GMS, GSF, verifier, setupwizard,
  WebView, Gboard, Chrome, launcher3, SystemUI, Settings, Phone, FOTA, testes de
  fábrica, OEM, AnyDesk, DocumentsUI, package installer e Photos).
- Launcher3 é o HOME; Gboard é o IME; WebView 151.0.7922.199.
- Wi-Fi habilitado; `ping 1.1.1.1` respondeu e a rede foi marcada como validada;
  Settings abre com `mCurrentFocus` confirmado.
- `media.player`, `media.extractor`, `media.resource_manager`, `media.metrics`,
  `media.codec`, `media.swcodec` e o HAL Allwinner estão ativos; os decoders
  H.264/H.265/MJPEG aparecem em `dumpsys media.player`.
- `logcat -b crash` vazio; nenhum `FATAL EXCEPTION`/`ANR`.

**Pacote de sistema adicional:** após o reboot, `pm list packages` passou de 178
para 179 por causa de `com.google.android.signature`, um pacote de sistema do
APEX do MediaProvider (`/apex/com.android.mediaprovider/priv-app/SignatureGoogle`),
com `firstInstallTime=1969-12-31`. Ele não foi instalado por esta fase e não está
na allowlist de alterações; apenas explica a diferença 154→155 habilitados.

### 7.1 Resumo em T+15 min

| Métrica | Valor |
|---|---:|
| CPU (3 janelas de 20 s) | 6,1% / 5,6% / 5,7% (média 5,8%) |
| MemAvailable | 2.899.764 kB (2,77 GiB) |
| Used PSS | 1.109.364 kB |
| PSS total de processos (used+cached) | 1.439.327 kB |
| Swap usado | 65.792 kB |
| zRAM físico | 12.848 kB |
| Processos | 313 |
| Pacotes habilitados / desabilitados | 155 / 24 |
| Temperatura CPU/GPU/bateria | 52,7 / 50,7 / 34,7 °C |

O benchmark completo, incluindo T+2 e T+5, está em
`docs/audits/FASE-02-BENCHMARK.md`.

## 8. Erros, limitações e decisões

| Item | Situação | Impacto |
|---|---|---|
| PSS não reduziu | `Used PSS` +9,7% vs. pré e +12,7% vs. Fase 01; PSS total de processos (used+cached) -17,3% | GMS/`gms.unstable` e `system` cresceram após o boot; cached PSS caiu 54,8%. Ver benchmark |
| Pacote de sistema novo | `com.google.android.signature` (APEX MediaProvider) apareceu após reboot | Não foi instalado pela fase; system package, `firstInstallTime=1969` |
| Resolução de APK por URI sintética | “No activity found” | O instalador está habilitado; validar instalação real na Fase 03 |
| Settings em foreground | Primeira tentativa entregou o intent à task existente; segunda confirmou `mCurrentFocus` | Sem regressão; apenas comportamento de task |
| Logger inicial | As 3 primeiras linhas de `alteracoes.tsv` perderam o campo `new` | Corrigido; linhas normalizadas e estados conferidos por `pm list` |
| Rollback dry-run | `adb shell` no loop consumia o `stdin` e parava após 1 pacote | Corrigido com `</dev/null`; dry-run final lista 7 pacotes + 3 animações |
| Relógio do tablet | ~10 min atrás do host | Timestamps do host usados nos logs; uptime/boot_id para correlação |
| Testes de toque/teclado | Device e IME presentes, mas sem toque físico | Homologação manual pendente |

## 9. Rollback

Script: `scripts/rollback/phase02-rollback.sh`.

```bash
# reverter um grupo
bash scripts/rollback/phase02-rollback.sh A --confirm
bash scripts/rollback/phase02-rollback.sh B --confirm
bash scripts/rollback/phase02-rollback.sh C --confirm

# reverter tudo
bash scripts/rollback/phase02-rollback.sh all --confirm
```

O script lê `reports/phase02/pre-state/packages.tsv` e restaura o estado exato:

- `enabled=0` → `pm default-state --user 0`;
- `enabled=1` → `pm enable --user 0`;
- `enabled=3` → `pm disable-user --user 0` (pacotes que já estavam desabilitados);
- animações: valor original ou `settings delete` quando era `null`.

Foi executado um **dry-run** (`--dry-run`), sem alterar o tablet. O primeiro
dry-run revelou que comandos `adb shell` dentro do loop consumiam o `stdin` do
arquivo de estado e interrompiam o rollback após o primeiro pacote. O script foi
corrigido com `</dev/null`; o segundo dry-run listou corretamente os 7 pacotes e
as 3 animações:

```text
pm enable ... com.android.vending
pm default-state ... com.google.android.googlequicksearchbox
pm default-state ... com.google.android.apps.chromecast.app
pm default-state ... com.google.android.apps.mediahome.launcher
pm default-state ... com.google.android.apps.wellbeing
pm default-state ... com.google.android.apps.nbu.files
pm default-state ... com.google.android.apps.bard
settings put global window_animation_scale 0.0
settings put global transition_animation_scale 0.0
settings delete global animator_duration_scale
```

Nenhum rollback real foi necessário durante a execução.

## 10. Testes manuais pendentes

- Toque físico na tela (arrastar, multitouch, precisão).
- Digitação real no Gboard (abrir campo de texto e escrever).
- Reprodução real de vídeo H.264/H.265/MJPEG.
- Recepção/transmissão de áudio e microfone.
- Instalação local de um APK pelo DocumentsUI/package installer.
- Verificação visual do launcher e da ausência de diálogos de crash.
- Wi-Fi: associação real e navegação em serviço local (sem expor SSID/IP).

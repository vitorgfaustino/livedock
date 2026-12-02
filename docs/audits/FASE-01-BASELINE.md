# Fase 01 — Auditoria e baseline

**Data:** 2026-11-24
**Aparelho:** reference Android tablet (referência), Allwinner A133
**Modo:** somente leitura, via ADB USB
**Alterações no tablet:** nenhuma

## 1. Escopo

Confirmar hardware e firmware, medir o baseline de CPU/memória/armazenamento,
inventariar e classificar os aplicativos, auditar a capacidade multimídia e
avaliar a superfície de segurança. Nenhum pacote foi desativado, nenhum serviço
foi alterado e o tablet não foi reiniciado.

## 2. Método

- Coleta automatizada em `scripts/audit/collect-baseline.sh`, com comandos de
  leitura (`getprop`, `dumpsys`, `cat`, `ls`, `ps`, `top`, `df`, `settings get`,
  `pm list`).
- Duas campanhas de CPU:
  - **Campanha A:** três amostras de `top` em 60 s (duas janelas de 30 s),
    iniciada com uptime de 724 s, durante atividade de Play Store/dex2oat.
  - **Campanha B:** quatro amostras em 60 s (três janelas de 20 s), iniciada com
    uptime de ~1.215 s, com o sistema já estável.
- Intervalos de CPU calculados por delta de `/proc/stat` (100 ticks/s por núcleo;
  400 ticks/s no total de 4 núcleos), não pela coluna instantânea do `top`.
- Memória comparada por **PSS** (`dumpsys meminfo`); RSS foi registrado apenas
  como referência e não foi somado.
- O clock do tablet estava ~10 min atrás do host. Todas as janelas foram
  conferidas por `/proc/uptime` e pela contagem de ticks.

## 3. Ambiente confirmado

| Item | Resultado |
|---|---|
| ADB host | 1.0.41 (37.0.1-15733141), Darwin arm64 |
| Dispositivo | `reference Android tablet`, product `reference Android tablet`, device `reference Android tablet`, USB |
| Android | 12 / API 31 |
| Build | SQ1A.220105.002 / b3d218647 / 20230703.224222 |
| Firmware | V1.04_20230703 (`reference firmware`) |
| Kernel | 5.4.161, `#8 SMP PREEMPT`, aarch64 |
| ABI | arm64-v8a, armeabi-v7a, armeabi; zygote64_32 |
| Bootloader | locked; Verified Boot `green`; verity `enforcing` |
| SELinux | `Enforcing` |
| `ro.debuggable` / `ro.adb.secure` | 0 / 1 |
| Treble | `true` |
| Partições dinâmicas | `true`, retrofit `true` |
| A/B | `ro.build.ab_update=true`, slot `_b`, sem virtual A/B |
| DSU | não em execução |
| Patch de segurança | 2022-09-05 |
| Tela | 800×1280, 59 Hz, 180 dpi, sem HDR |
| GPU | PowerVR Rogue GE8300, OpenGL ES 3.2 |
| Bateria | 90–91%, 33 °C, em carga |

Detalhes e fontes em `docs/HARDWARE.md`.

## 4. Desempenho

### 4.1 Memória

| Métrica | Campanha A (boot, uptime 724 s) | Campanha B (estável, uptime 1.215 s) |
|---|---:|---:|
| RAM total | 3.879.688 kB (3,70 GiB) | 3.879.688 kB |
| MemFree | 82.036 kB | 313.988 kB |
| MemAvailable | 2.301.132 kB | 2.387.784 kB |
| Used RAM (dumpsys) | 1.668.761 kB | 1.276.950 kB |
| Used PSS | 1.359.901 kB | 984.554 kB |
| Cached PSS | 670.031 kB | 733.992 kB |
| Swap usado | 314.368 kB | 392.960 kB |
| zRAM físico | 45.632 kB | 58.116 kB |
| Swap total | 3.491.712 kB | 3.491.712 kB |

O zRAM usa `lz4` (entre `lzo`, `lzo-rle`, `zstd`) e comprime aproximadamente
6,8:1. O `MemAvailable` alto convive com `MemFree` baixo porque o kernel usa a
memória livre como cache; isso não é vazamento.

**PSS por processo — estado estável (top 15):**

| Processo | PSS |
|---|---:|
| `com.google.android.gms` | 202.856 kB |
| `system` | 146.275 kB |
| `com.google.android.apps.photos` | 119.627 kB |
| `com.google.android.inputmethod.latin` | 98.658 kB |
| `com.android.vending` | 95.513 kB |
| `com.google.android.googlequicksearchbox:googleapp` | 91.187 kB |
| `com.android.vending:background` | 77.231 kB |
| `com.google.android.googlequicksearchbox:search` | 74.708 kB |
| `com.google.android.apps.chromecast.app` | 71.258 kB |
| `com.android.settings` | 58.039 kB |
| `com.android.systemui` | 56.053 kB |
| `com.google.android.apps.mediahome.launcher` | 53.202 kB |
| `zygote` | 50.903 kB |
| `com.google.android.apps.nbu.files` | 40.571 kB |
| `com.google.android.googlequicksearchbox:interactor` | 38.507 kB |

Na janela de boot, `com.google.android.apps.wellbeing` chegou a **211.513 kB de
PSS** e depois caiu para 27.123 kB, com o processo encerrado pelo sistema. Isso é
evidência de consumo transitório, não de um vazamento permanente.

O RSS do GMS (390 MB) e do app Google (610 MB somando três processos) inclui
páginas compartilhadas; por isso a comparação usa PSS.

### 4.2 CPU

**Campanha A — durante Play Store/dex2oat (duas janelas de 30 s):**

| Janela | Ocupação | user | nice | sys | irq/sirq | iowait | idle |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | 25,8% (1,03 núcleo) | 7,8% | 2,8% | 11,7% | 3,6% | 1,0% | 73,2% |
| 2 | 35,1% (1,40 núcleo) | 2,5% | **23,6%** | 7,6% | 1,4% | 0,2% | 64,7% |

Picos instantâneos de `top` chegaram a 248% de 400% (62% da capacidade). O
processo `com.android.vending:background` (pid 6078) marcou 175% de um núcleo em
uma amostra e acumulou 44 s de CPU em 60 s; `dumpsys cpuinfo` o indicou com 76%
em uma janela de 35 s. `system_server` e GMS também apareceram, mas em menor
escala.

**Campanha B — sistema estável (três janelas de 20 s):**

| Janela | Ocupação | user | nice | sys | irq/sirq | iowait | idle |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | 5,4% (0,22 núcleo) | 1,5% | 0,2% | 2,6% | 1,1% | 0,0% | 94,6% |
| 2 | 9,5% (0,38 núcleo) | 2,2% | 1,4% | 4,6% | 1,2% | 0,1% | 90,5% |
| 3 | 5,4% (0,22 núcleo) | 1,4% | 0,2% | 2,7% | 1,1% | 0,0% | 94,5% |

Carga média: 5,16/7,88/6,05 na campanha A e 1,81/3,32/4,57 na campanha B
(caindo). A carga alta no boot não se traduz em 4 núcleos ocupados; há fila de
trabalho e I/O do dex2oat/verificação.

**Conclusão:** o aparelho não é intrinsecamente saturado. O cenário de 95–100%
descrito antes é compatível com a janela de atualização/compilação do Play Store,
não com o estado estável.

### 4.3 Frequências e térmica

- Faixa: 408–1.800 MHz; frequências correntes observadas entre 1.200 e
  1.800 MHz, com todos os núcleos online (`0-3`).
- `scaling_governor`, `scaling_max_freq` e `/sys/class/thermal/*` retornam
  `Permission denied` para o usuário `shell`. A faixa máxima foi confirmada por
  `cpuinfo_max_freq=1800000`.
- Térmica via HAL: CPU 63,3 °C no boot e 53,2 °C estável; GPU 58,5 → 51,5 °C;
  bateria 33,0 → 33,6 °C.
- Limites declarados: CPU 75/85/110 °C; GPU 85/110 °C.
- `Thermal Status: 0` e cooling device em 0 nas duas janelas: **nenhum throttling
  observado**.

### 4.4 Armazenamento

- `/data`: 54 GB, 16 GB usados (31%), F2FS.
- `/`: 1,0 GB, 100% (ext4, somente leitura).
- `/vendor`: 173 MB, 100%; `/product`: 1,8 GB, 100%.
- `/metadata`: 11 MB, 2%.
- F2FS com `discard`, `inline_data`, `inline_dentry`, `flush_merge`.

### 4.5 Serviços e processos

- 216 serviços registrados no `dumpsys -l`; 320–326 tarefas no `ps`.
- Processos de mídia ativos: `media.codec` (pid 510), `media.swcodec` (518),
  `media.extractor` (500), `mediaserver` (505), `media.metrics` (501) e o HAL
  `android.hardware.media.aw.c2@1.0-service` (392).
- Serviços persistentes incluem GMS, app Google, tethering, permission controller,
  SystemUI e Bluetooth.

## 5. Inventário de aplicativos

### 5.1 Números

| Métrica | Valor |
|---|---:|
| Pacotes instalados | 178 |
| Pacotes de sistema | 168 |
| Pacotes de usuário | 10 |
| Habilitados no usuário 0 | 161 |
| Desabilitados | 17 |
| Pacotes Google (`com.google.*` + Play Store) | 76 |
| Pacotes reference Android tablet/Allwinner/Softwinner/testes | 17 |

Inventário completo: `reports/baseline/inventario-pacotes.csv`.
Classificação: `reports/baseline/classificacao-pacotes.csv`.

### 5.2 Launcher, teclado e WebView

| Função | Pacote | Observação |
|---|---|---|
| Launcher padrão | `com.android.launcher3/.SearchLauncher` | default; fallback `com.android.settings/.FallbackHome` |
| Launcher alternativo | `com.google.android.apps.mediahome.launcher` | Google TV; roda em segundo plano, não é o home |
| Teclado | `com.google.android.inputmethod.latin` (Gboard) | IME atual |
| WebView | `com.google.android.webview` 151.0.7922.199 | multiprocessado; único provedor válido |

### 5.3 Aplicativos Google relevantes

| Pacote | Versão instalada | Estado |
|---|---|---|
| `com.android.vending` (Play Store) | 54.4.11-31 | atualizado sobre stub 31.0.39 |
| `com.google.android.gms` | 26.34.36 (263436029) | atualizado sobre stub 22.18.20 |
| `com.google.android.gsf` | 31 | sistema |
| `com.google.android.googlequicksearchbox` | 17.58.16.ve.arm64 | app Google; 3 processos |
| `com.google.android.apps.googleassistant` | 0.1.440967883 | **desabilitado** |
| `com.google.android.apps.wellbeing` | 1.50.1015162751 | ativo; pico de 211 MB PSS |
| `com.google.android.apps.photos` | — | ativo; 119 MB PSS |
| `com.google.android.verifier` | 1.0.991779013 | usuário; Play Protect |

### 5.4 reference Android tablet, Allwinner e testes de fábrica

| Pacote | Versão | Observação |
|---|---|---|
| `com.teclast.update` | 5.28 | FOTA, `PERSISTENT`, 9 MB PSS / 100 MB RSS |
| `com.cghs.stresstest` | 3.0.2 | teste de estresse; `android.uid.system`; receiver de boot |
| `com.clock.pt1.keeptesting` | 2.9.8 | teste de fábrica `PERSISTENT`; 5 MB PSS / 80 MB RSS |
| `com.sktl.pcbtest` | 1.0 | teste de PCB; `android.uid.system` |
| `com.softwinner.awlogsettings` | 12 | configuração de logs Allwinner |
| `com.softwinner.awmanager` | 12 | gerenciador Allwinner; finalidade não comprovada |
| `com.softwinner.dragonatt` | 1.8.001 | finalidade não comprovada; permissões amplas |
| `com.softwinner.fireplayer` | 12 | player local; útil para testes de codec |
| `com.softwinner.timerswitch` | 12 | liga/desliga por horário |
| `com.softwinner.settingssetup` | 12 | receiver de configuração OEM |
| `com.softwinner.screenshot` | 12 | captura de tela OEM |
| `com.allwinnertech.packageoverride` | 12 | override de pacotes; sem função documentada |
| `com.softwinner.theme.*` | 1.0/12 | overlays de ícone/cor |

### 5.5 Aplicativos já desabilitados (17)

```text
com.android.camera2
com.android.deskclock
com.android.nfc
com.google.android.apps.books
com.google.android.apps.docs
com.google.android.apps.googleassistant
com.google.android.apps.kids.home
com.google.android.apps.maps
com.google.android.apps.tachyon
com.google.android.apps.youtube.kids
com.google.android.apps.youtube.music
com.google.android.calendar
com.google.android.contacts
com.google.android.gm
com.google.android.keep
com.google.android.videos
com.google.android.youtube
```

Esses pacotes já estavam desabilitados antes da auditoria. Nada foi alterado.

### 5.6 Classificação

| Classe | Quantidade |
|---|---:|
| `KEEP_CRITICAL` | 59 |
| `KEEP_OPTIONAL` | 78 |
| `DISABLE_LOW_RISK` | 16 |
| `DISABLE_REVIEW` | 22 |
| `UNKNOWN` | 3 |

Critérios:

- **KEEP_CRITICAL:** boot, UI, rede, áudio, permissões, pacotes, WebView, launcher,
  teclado, mídia base.
- **KEEP_OPTIONAL:** funcionalidade secundária ou app de usuário que deve ser
  preservado nesta fase.
- **DISABLE_LOW_RISK:** sem função operacional clara; rollback trivial.
- **DISABLE_REVIEW:** benefício potencial, mas com dependência ou risco a testar.
- **UNKNOWN:** finalidade não comprovada; não desativar sem investigação.

Os 3 `UNKNOWN` são `com.softwinner.dragonatt`, `com.softwinner.awmanager` e
`com.allwinnertech.packageoverride`. O DragonAtt declara `RECOVERY`,
`SHUTDOWN`, `WRITE_SETTINGS`, `SYSTEM_ALERT_WINDOW` e
`MANAGE_EXTERNAL_STORAGE`; não é um pacote para desativar às cegas.

### 5.7 Investigação dos pacotes solicitados

| Pacote | Constatação | Classe |
|---|---|---|
| `com.android.vending` | Play Store 54.4.11 sobre stub 31.0.39; processo `:background` com pico de 175% de CPU e ~173 MB PSS somando processos | `DISABLE_REVIEW` (alto) |
| `com.google.android.gms` | 26.34.36 sobre stub 22.18.20; 203 MB PSS / 390 MB RSS; serviços persistentes | `DISABLE_REVIEW` (alto) |
| `com.google.android.gsf` | versão 31 em `system_ext/priv-app`; acoplado ao GMS | `DISABLE_REVIEW` (alto) |
| `com.google.android.googlequicksearchbox` | 17.58.16; três processos (`googleapp`, `search`, `interactor`), ~204 MB PSS | `DISABLE_REVIEW` (médio) |
| `com.google.android.apps.googleassistant` | 0.1.440967883; **já desabilitado** | `KEEP_OPTIONAL` (sem ação) |
| `com.cghs.stresstest` | 3.0.2; `android.uid.system`; receiver de `BOOT_COMPLETED`; 5 MB PSS / 82 MB RSS | `DISABLE_REVIEW` (médio) |
| `com.clock.pt1.keeptesting` | 2.9.8; `PERSISTENT`; 4,8 MB PSS / 80 MB RSS | `DISABLE_REVIEW` (médio) |
| `com.teclast.update` | 5.28; FOTA `PERSISTENT`; 9 MB PSS / 100 MB RSS | `DISABLE_REVIEW` (médio) |

### 5.8 Dependências identificadas

- Play Store, app Google, Fotos, Wellbeing, Chromecast, verifier e vários apps de
  usuário dependem do GMS/GSF.
- O app Home Assistant funciona em LAN, mas notificações push usam FCM (GMS).
- O WebAPK de câmeras (`org.chromium.webapk...`) depende do Chrome/WebView.
- O launcher AOSP e o Gboard são necessários até existir substituto homologado.
- AnyDesk tem um serviço de acessibilidade habilitado; é controle remoto efetivo.

## 6. Multimídia

### 6.1 O caso `dumpsys media.codec`

O comando retorna `Can't find service: media.codec` porque o SELinux nega ao
usuário `shell` a busca pelo serviço:

```text
avc: denied { find } for pid=... uid=2000 name=media.codec
scontext=u:r:shell:s0 tcontext=u:object_r:default_android_service:s0 tclass=service_manager
```

O serviço **existe**: o processo `media.codec` (pid 510) está rodando e o HAL
`android.hardware.media.aw.c2@1.0-service` (pid 392) também. A alternativa de
leitura que funcionou foi `dumpsys media.player`, que lista os codecs
registrados. Portanto, a ausência do dump não significa ausência de aceleração.

### 6.2 Decodificadores de vídeo

| Codec | Tipo | Atributos | Dimensão | Bitrate | Instâncias | Desempenho declarado |
|---|---|---|---:|---:|---:|---|
| `c2.allwinner.avc.decoder` | H.264 | vendor, hw | 320×240–2048×2048 | 60 Mbps | 16 | 1080p 32–157 fps (medido) |
| `OMX.allwinner.video.decoder.avc.secure` | H.264 | vendor, hw, secure | 320×240–2048×2048 | 60 Mbps | 16 | ponto 1080p = 50 |
| `c2.allwinner.hevc.decoder` | H.265 | vendor, hw | 192×160–1920×1080 | 60 Mbps | 16 | 720p 66–322 fps (medido); ponto 1080p = 50 |
| `OMX.allwinner.video.decoder.hevc.secure` | H.265 | vendor, hw, secure | 192×160–1920×1080 | 60 Mbps | 16 | ponto 1080p = 50 |
| `c2.allwinner.mjpeg.decoder` | MJPEG | vendor, hw | 32×32–1920×1080 | 300 Mbps | 4 | 720p 10–30 fps (medido); ponto 1080p = 50 |
| `c2.allwinner.vp9.decoder` | VP9 | declarado só no XML de performance | — | — | — | **não registrado em runtime** |

Os valores de fps são **declarados pelo firmware** em
`media_codecs_performance.xml`; não foram medidos nesta fase. O H.264 tem
`measured-frame-rate-1920x1080` de 32–157 fps; o H.265 não declara medição em
1080p, apenas ponto de desempenho 50 e medições até 720p.

### 6.3 Limites e concorrência

- H.264: 16 instâncias simultâneas declaradas, 1080p, 60 Mbps, perfil High 5.2.
- H.265: 16 instâncias, 1080p, 60 Mbps, Main/High 5.2.
- MJPEG: 4 instâncias, 1080p, 300 Mbps.
- O número de instâncias é uma **declaração**, não uma garantia de 16 streams
  1080p simultâneos em 4 GB de RAM. A Fase 05 deve medir.
- AV1 está comentado no XML e não existe em runtime.
- VP9: o XML do vendor declara `c2.allwinner.vp9.decoder`, mas o registro em
  runtime só contém `c2.android.vp9.decoder` e `OMX.google.vp9.decoder`
  (software). Não contar com VP9 por hardware.

### 6.4 Serviços de mídia

Disponíveis e acessíveis ao shell:

```text
media.player
media.extractor
media.resource_manager
media.metrics
media.audio_flinger
media.audio_policy
drm.drmManager
```

O `media.resource_manager` registrava um recurso `non-secure-codec/video-codec`
associado ao MediaProvider (pid 1285); não havia player ativo durante a coleta.
O HAL de codec2 do vendor e o `media.swcodec` (software) estavam ativos.

## 7. Segurança

| Controle | Estado | Avaliação |
|---|---|---|
| Bootloader | locked | bom |
| Verified Boot | green | bom |
| dm-verity | enforcing | bom |
| SELinux | Enforcing | bom |
| Root | não | bom |
| `ro.debuggable` | 0 | bom |
| ADB | habilitado, USB, sem TCP | risco físico/operacional |
| `ro.adb.secure` | 1 | exige autorização do host |
| Opções de desenvolvedor | habilitadas | necessário para auditoria |
| Fontes desconhecidas | `install_non_market_apps=1` | risco se o tablet for exposto |
| Device admin | nenhum habilitado | neutro |
| Bloqueio de tela | habilitado (`lockscreen.disabled=0`) | bom |
| Tela sempre ligada | `stay_on=7`, timeout máximo | adequado a quiosque, mas consome energia |
| Conta Google | 1 conta (identificador não registrado) | dependência de nuvem |
| Acesso remoto | AnyDesk + acessibilidade | **alto risco em terminal desassistido** |
| Apps de nuvem | Alexa, Bard, Chromecast | privacidade/dependência externa |
| Patch de segurança | 2022-09-05 | **desatualizado**; Android 12 fora de suporte |

Riscos principais:

1. **Patch de segurança antigo e SO fora de suporte.** Não há correção sem
   firmware novo, o que está proibido. Mitigação: network segment isolada, sem internet,
   acesso físico controlado.
2. **AnyDesk com serviço de acessibilidade.** Permite controle remoto completo.
   Para um terminal dedicado, deve ser removido ou restringido por política.
3. **ADB habilitado.** Mesmo em USB e com autorização, é uma via de
   administração. Desligar em produção ou manter apenas em janela de manutenção.
4. **Conta Google e apps de nuvem** contradizem o requisito de operação
   exclusivamente local. A Fase 02/03 deve decidir o que remover.
5. **Superfície de apps desconhecidos** (DragonAtt, AwManager, PackageOverride)
   com permissões elevadas e finalidade não comprovada.

**Acesso remoto instalado:**

| Pacote | Tipo | Observação |
|---|---|---|
| `com.anydesk.anydeskandroid` | acesso remoto | cliente AnyDesk 7.1.8 |
| `com.anydesk.adcontrol.ad1` | complemento | serviço de acessibilidade **habilitado** |
| `io.homeassistant.companion.android` | painel local | Home Assistant 2026.6.5; não é acesso remoto de suporte |
| `com.amazon.dee.app` | assistente em nuvem | Alexa 2.2.578165.0 |
| `com.google.android.apps.googleassistant` | assistente em nuvem | desabilitado |
| `com.android.remoteprovisioner` | provisionamento | sistema; sem uso previsto |

Não foram encontrados SSH, VNC, RustDesk, TeamViewer ou ADB over TCP.

Nenhum token, senha, conta, e-mail, SSID, IP ou MAC foi exportado. As evidências
brutas foram sanitizadas; ver `reports/baseline/SANITIZACAO.md`.

## 8. Falhas, limitações e pendências

| Item | Situação | Impacto |
|---|---|---|
| `dumpsys media.codec` | bloqueado por SELinux | contornado com `dumpsys media.player` |
| `scaling_governor` / `scaling_max_freq` | permissão negada ao shell | faixa confirmada por `cpuinfo_*` |
| `/sys/class/thermal/*` | permissão negada ao shell | térmica via `dumpsys thermalservice` |
| `dumpsys cpuinfo` repetido | retornou a mesma janela de 35 s | usado `/proc/stat` |
| Teste real de codec | não executado | exige player/arquivo; proibido instalar/push nesta fase |
| Detalhes de Wi-Fi/rede | não coletados | privacidade (SSID/IP/MAC) |
| Relógio do tablet | ~10 min atrás do host | intervalos calculados por uptime/ticks |
| `dumpsys package` | 2,4 MB, inclui stubs e apps ocultos | inventário usou `pm list` como fonte |
| VP9 de hardware | declarado no XML, ausente no runtime | não usar como capacidade garantida |

Pendências para a Fase 02: confirmar a finalidade dos 3 pacotes `UNKNOWN`,
decidir o destino de AnyDesk/Alexa/Bard/Chromecast e definir se o GMS será
mantido para atualizações ou removido.

## 9. Comandos executados

O log completo, com data, comando e código de saída, está em
`reports/baseline/raw/00-comandos.log` (75 entradas, algumas com múltiplos comandos). Grupos principais:

```bash
adb version
adb devices -l
adb shell getprop
adb shell getprop ro.boot.verifiedbootstate
adb shell getenforce
adb shell dumpsys display
adb shell dumpsys meminfo
adb shell dumpsys procstats --hours 3
adb shell dumpsys cpuinfo
adb shell dumpsys thermalservice
adb shell dumpsys battery
adb shell dumpsys diskstats
adb shell dumpsys -l
adb shell top -b -n 1 -m 25
adb shell ps -A
adb shell cat /proc/meminfo
adb shell cat /proc/stat
adb shell cat /proc/cpuinfo
adb shell cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq
adb shell df -h
adb shell mount
adb shell pm list packages -s
adb shell pm list packages -3
adb shell pm list packages -d
adb shell pm list packages -e
adb shell pm list packages -f
adb shell cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.HOME
adb shell settings get secure default_input_method
adb shell dumpsys webviewupdate
adb shell dumpsys package
adb shell dumpsys media.player
adb shell dumpsys media.resource_manager
adb shell dumpsys media.extractor
adb shell service list
adb shell settings get global adb_enabled
adb shell dumpsys account
```

Comandos de escrita, flash, root, reboot ou desinstalação: **nenhum**.

## 10. Evidências

| Arquivo | Conteúdo |
|---|---|
| `reports/baseline/raw/03-getprop-all.txt` | propriedades completas (serial redigido) |
| `reports/baseline/raw/07-boot-security.txt` | boot, verity, SELinux |
| `reports/baseline/raw/08-treble-dsu-particoes.txt` | Treble, A/B, partições |
| `reports/baseline/raw/11-meminfo.txt` | `/proc/meminfo` |
| `reports/baseline/raw/13-dumpsys-meminfo.txt` | PSS/RSS no boot |
| `reports/baseline/raw/27-top-1.txt`, `30-top-2.txt`, `33-top-3.txt` | campanha A |
| `reports/baseline/raw/80-cpu-campanha-3janelas.txt` | campanha B |
| `reports/baseline/raw/81-meminfo-estavel.txt` | memória estável |
| `reports/baseline/raw/60-media-codec-service.txt` | codecs + `dumpsys media.player` |
| `reports/baseline/raw/64-media-codecs-xml.txt` | XMLs de codec |
| `reports/baseline/raw/65-media-codecs-perf.txt` | performance declarada |
| `reports/baseline/raw/44-pacotes-todos.txt` | inventário bruto |
| `reports/baseline/inventario-pacotes.csv` | inventário estruturado |
| `reports/baseline/classificacao-pacotes.csv` | classificação e justificativas |

## 11. Conclusão

O hardware está saudável e o stack Allwinner expõe aceleração de H.264, H.265 e
MJPEG por Codec2/OMX. O gargalo observado é de software: o conjunto
Play Store/GMS/apps Google gera picos de CPU e memória no boot e mantém processos
grandes em segundo plano. Em estado estável, o tablet usa 5–9% de 4 núcleos e
cerca de 1,28 GB de RAM, com folga de 2,39 GB disponíveis.

A Fase 02 pode reduzir processos e superfície de ataque com mudanças reversíveis,
começando pelos testes de fábrica e apps de telemetria, e deixando o núcleo Google
para o fim. Nenhuma mudança foi feita nesta fase.

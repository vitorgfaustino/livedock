# Hardware confirmado — reference Android tablet (revisão de referência)

Todos os dados abaixo foram obtidos por ADB, em modo somente leitura, em
2026-11-24. A coluna **Fonte** indica a evidência usada. Valores entre parênteses
são a saída literal quando relevante.

## 1. Identificação

| Item | Valor | Fonte |
|---|---|---|
| Fabricante | reference Android tablet | `getprop ro.product.manufacturer` |
| Modelo | reference Android tablet | `ro.product.model` |
| Revisão | referência | `ro.config.sktl_versionpac` |
| Device | reference Android tablet | `ro.product.device` |
| Produto | reference Android tablet | `ro.product.name` |
| Placa | exdroid | `ro.product.board` |
| SoC | Allwinner A133 | `ro.soc.manufacturer` / `ro.soc.model` |
| Plataforma | ceres | `ro.board.platform` |
| Hardware | sun50iw10p1 | `ro.hardware` |
| Firmware | V1.04_20230703 | `ro.fota.version`, `ro.config.sktl_display.id` |
| Versão completa | `reference firmware` | `ro.config.sktl_versionpac` |
| Build Android | SQ1A.220105.002 / b3d218647 | `ro.build.id`, `ro.build.version.incremental` |
| Data do build | 2023-07-03 22:51:55 CST | `ro.build.date` |
| Android | 12 (API 31) | `ro.build.version.release`, `ro.build.version.sdk` |
| Kernel | Linux 5.4.161, aarch64, `#8 SMP PREEMPT` | `uname -a`, `/proc/version` |

O número de série foi omitido de todos os documentos.

## 2. CPU, GPU e memória

| Item | Valor | Fonte |
|---|---|---|
| CPU | 4× ARM Cortex-A53 (ARMv8-A), 64 bits | `/proc/cpuinfo` (`CPU part 0xd03`) |
| Arquitetura | ARM64 | `ro.product.cpu.abi=arm64-v8a` |
| ABIs | `arm64-v8a,armeabi-v7a,armeabi` | `ro.product.cpu.abilist` |
| Zygote | `zygote64_32` | `ro.zygote` |
| Frequências | 408 MHz a 1.800 MHz | `cpuinfo_min_freq`, `cpuinfo_max_freq` |
| Frequências disponíveis | 408/600/816/1008/1200/1416/1608/1800 MHz | `scaling_available_frequencies` |
| Governadores declarados | conservative, powersave, performance, schedutil | `scaling_available_governors` |
| GPU | Imagination PowerVR Rogue GE8300 | `dumpsys SurfaceFlinger` |
| OpenGL ES | 3.2 (build 1.15@6052913) | `dumpsys SurfaceFlinger` |
| RAM total | 3.879.688 kB ≈ 3,70 GiB | `/proc/meminfo`, `dumpsys meminfo` |
| RAM nominal | 4 GB | hardware / firmware |
| Armazenamento | 64 GB nominal; `/data` 54 GB, F2FS | `df -h`, `/proc/mounts` |

O governador e o `scaling_max_freq` não são legíveis pelo usuário `shell`
(`Permission denied`); a faixa de 408–1800 MHz foi confirmada por
`cpuinfo_min_freq`/`cpuinfo_max_freq` e pelas frequências correntes.

## 3. Tela, energia e sensores

| Item | Valor | Fonte |
|---|---|---|
| Resolução | 800 × 1280 | `wm size`, `dumpsys display` |
| Densidade | 180 dpi (≈190 dpi físicos) | `dumpsys display` |
| Taxa de atualização | 59 Hz | `dumpsys display` |
| HDR | Nenhum tipo HDR declarado | `dumpsys display` |
| Toque | Tela interna, multitouch | `pm list features` |
| Bateria | 90–91%, 33,0–33,6 °C, em carga | `dumpsys battery` |
| Sensores declarados | acelerômetro | `pm list features` |
| Câmera | frontal/traseira declaradas | `pm list features` |
| NFC | pacote presente, porém desabilitado; feature não listada | `pm list packages -d`, `pm list features` |
| Telefonia | `mHasTelephonyFeature=false` | `dumpsys device_policy` |

## 4. Boot, partições e Treble

| Item | Valor | Fonte |
|---|---|---|
| Bootloader | bloqueado (`flash.locked=1`) | `ro.boot.flash.locked` |
| Verified Boot | `green` | `ro.boot.verifiedbootstate` |
| dm-verity | `enforcing` | `ro.boot.veritymode` |
| vbmeta device state | `locked` | `ro.boot.vbmeta.device_state` |
| SELinux | `Enforcing` | `getenforce` |
| `ro.debuggable` | 0 | `getprop` |
| `ro.adb.secure` | 1 | `getprop` |
| Project Treble | `true` | `ro.treble.enabled` |
| Partições dinâmicas | `true` (retrofit `true`) | `ro.boot.dynamic_partitions`, `ro.boot.dynamic_partitions_retrofit` |
| A/B | `ro.build.ab_update=true`, slot atual `_b` | `getprop` |
| Virtual A/B | não declarado | `ro.virtual_ab.enabled` vazio |
| DSU em execução | não | `ro.gsid.image_running` vazio |
| Patch de segurança | 2022-09-05 | `ro.build.version.security_patch` |
| Patch de vendor | não declarado | `ro.vendor.build.security_patch` vazio |

Partições relevantes observadas em `/dev/block/by-name`:

```text
boot_a, boot_b, vendor_boot_a, vendor_boot_b
vbmeta_a, vbmeta_b, vbmeta_system_a/b, vbmeta_vendor_a/b
super, userdata, metadata, misc, frp, private, media_data
bootloader_a/b, env_a/b, dtbo_a/b
```

O `super` é uma partição única (`mmcblk0p9`) com montagem dinâmica; o aparelho
usa A/B nas partições de boot/vbmeta e partições dinâmicas retrofit.

## 5. Armazenamento

| Mount | Tamanho | Uso | FS | Observação |
|---|---:|---:|---|---|
| `/` | 1,0 GB | 100% | ext4 | somente leitura |
| `/vendor` | 173 MB | 100% | ext4 | somente leitura |
| `/product` | 1,8 GB | 100% | ext4 | somente leitura |
| `/data` | 54 GB | 16 GB (31%) | F2FS | leitura/escrita |
| `/metadata` | 11 MB | 2% | ext4 | leitura/escrita |

O F2FS usa `discard`, `inline_data`, `inline_dentry`, `flush_merge` e
`checkpoint_merge`. As partições de sistema estarem em 100% é esperado, pois são
imagens somente leitura.

## 6. Rede e conectividade

| Item | Valor | Fonte |
|---|---|---|
| Wi-Fi | driver `aicwf` ativo (threads `aicwf_bustx_thr`, `aicwf_busrx_thr`) | `ps -A` |
| Wi-Fi Direct / Passpoint | declarados | `pm list features` |
| Ethernet | feature declarada | `pm list features` |
| Bluetooth | presente; HAL 1.0 ativa | `pm list features`, `ps` |
| Telefonia móvel | não declarada | `dumpsys device_policy` |

O chip Wi-Fi é compatível com AIC8800, conforme identificação prévia; o driver
`aicwf` em execução é a evidência local. SSID, IP e MAC não foram coletados.

## 7. Térmica

| Zona | Boot (≈12 min) | Estável (≈20 min) | Limite |
|---|---:|---:|---|
| CPU | 63,3 °C | 53,2 °C | 75 / 85 / 110 °C |
| GPU | 58,5 °C | 51,5 °C | 85 / 110 °C |
| Bateria | 33,0 °C | 33,6 °C | — |

`Thermal Status: 0` (nenhum throttling) e `CoolingDevice thermal-cpufreq-0 = 0`
nas duas janelas. Os arquivos `/sys/class/thermal/*` não são legíveis pelo
usuário `shell`; os dados vieram do HAL via `dumpsys thermalservice`.

## 8. Codecs de vídeo declarados

| Codec | Tipo | Dimensão máxima | Instâncias | Bitrate | Ponto 1080p |
|---|---|---:|---:|---:|---:|
| `c2.allwinner.avc.decoder` | H.264 | 2048×2048 | 16 | 60 Mbps | 50 |
| `OMX.allwinner.video.decoder.avc.secure` | H.264 seguro | 2048×2048 | 16 | 60 Mbps | 50 |
| `c2.allwinner.hevc.decoder` | H.265 | 1920×1080 | 16 | 60 Mbps | 50 |
| `OMX.allwinner.video.decoder.hevc.secure` | H.265 seguro | 1920×1080 | 16 | 60 Mbps | 50 |
| `c2.allwinner.mjpeg.decoder` | MJPEG | 1920×1080 | 4 | 300 Mbps | 50 |
| `c2.allwinner.vp9.decoder` | VP9 | — | — | — | — |

O valor `50` da coluna "Ponto 1080p" é o *performance point* declarado no
XML, não uma medição de 50 fps. As medições declaradas estão na auditoria
(por exemplo, H.264 1080p em 32–157 fps).

O VP9 está declarado no XML de performance do vendor, mas **não aparece** na lista de codecs em
execução; apenas decodificadores de software foram registrados. AV1 está
comentado no XML e não existe em runtime. Ver
`docs/audits/FASE-01-BASELINE.md` para a análise completa.

## 9. Limitações conhecidas

- Os valores de fps e instâncias são **declarados pelo firmware**, não medidos
  neste projeto. A homologação real ocorre na Fase 05.
- O patch de segurança de 2022-09-05 não pode ser atualizado sem firmware novo,
  o que está fora do escopo.
- O clock do tablet estava cerca de 10 minutos atrás do host durante a auditoria;
  intervalos foram calculados por `/proc/stat`.
- Alguns nós sysfs de cpufreq e térmica são bloqueados por SELinux para `shell`.

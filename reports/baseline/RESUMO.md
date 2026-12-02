# Baseline consolidado — Fase 01

**Data:** 2026-11-24
**Tablet:** reference Android tablet / Allwinner A133 / Android 12
**Alterações:** nenhuma

## Números principais

| Métrica | Valor |
|---|---|
| RAM total | 3.879.688 kB (3,70 GiB) |
| MemAvailable estável | 2.387.784 kB (2,28 GiB) |
| Used RAM estável | 1.276.950 kB (1,22 GiB) |
| Used PSS estável | 984.554 kB |
| Swap total / usado | 3.491.712 kB / 392.960 kB |
| zRAM físico | 58.116 kB (lz4, ~6,8:1) |
| CPU em idle (3 janelas) | 5,4% / 9,5% / 5,4% de 4 núcleos |
| CPU no boot/Play Store (2 janelas) | 25,8% / 35,1% |
| Pico de CPU do Play Store | 175% de um núcleo (top) |
| Frequência | 408–1.800 MHz; 1.200–1.800 MHz observados |
| Térmica estável | CPU 53,2 °C; GPU 51,5 °C; bateria 33,6 °C |
| Throttling | nenhum (status 0) |
| `/data` | 54 GB, 16 GB usados (31%), F2FS |
| Pacotes instalados | 178 (168 sistema, 10 usuário) |
| Desabilitados | 17 (já estavam assim) |
| Serviços | 216 |
| Processos/tarefas | 320–326 |

## Classificação

| Classe | Qtd |
|---|---:|
| KEEP_CRITICAL | 59 |
| KEEP_OPTIONAL | 78 |
| DISABLE_LOW_RISK | 16 |
| DISABLE_REVIEW | 22 |
| UNKNOWN | 3 |

## Multimídia

- H.264: `c2.allwinner.avc.decoder`, 2048×2048, 60 Mbps, 16 instâncias,
  1080p declarado em 32–157 fps.
- H.265: `c2.allwinner.hevc.decoder`, 1920×1080, 60 Mbps, 16 instâncias,
  720p declarado em 66–322 fps.
- MJPEG: `c2.allwinner.mjpeg.decoder`, 1920×1080, 300 Mbps, 4 instâncias,
  720p declarado em 10–30 fps.
- VP9: declarado no XML do vendor, **ausente no runtime**.
- AV1: inexistente (comentado no XML).
- `dumpsys media.codec` é bloqueado por SELinux; `dumpsys media.player` funciona.

## Segurança

- Bootloader locked, Verified Boot green, verity enforcing, SELinux enforcing.
- Patch de segurança 2022-09-05; Android 12 sem suporte.
- ADB USB habilitado, sem TCP; `ro.adb.secure=1`, `ro.debuggable=0`.
- AnyDesk instalado, com serviço de acessibilidade habilitado.
- 1 conta Google configurada (identificador não registrado).
- Nenhum device admin habilitado.
- Alexa, Bard e Chromecast instalados (nuvem).

## Arquivos

| Arquivo | Conteúdo |
|---|---|
| `reports/baseline/inventario-pacotes.csv` | 178 pacotes com versão, origem, estado e caminho |
| `reports/baseline/classificacao-pacotes.csv` | classe, risco, justificativa, ação e rollback |
| `reports/baseline/classificacao-pacotes.md` | candidatos em formato Markdown |
| `reports/baseline/raw/` | 85 arquivos de evidência sanitizada |
| `reports/baseline/SANITIZACAO.md` | o que foi redigido e por quê |
| `reports/baseline/SHA256SUMS` | hashes das evidências brutas |
| `docs/audits/FASE-01-BASELINE.md` | auditoria completa |
| `docs/audits/FASE-02-PROPOSTA.md` | proposta não executada |

## Ressalvas

- Valores de fps/instâncias de codec são declarações do firmware, não medições.
- PSS não é somável entre processos por causa de bibliotecas compartilhadas.
- A janela de boot teve atividade de Play Store/dex2oat; o estado estável veio
  depois.
- O relógio do tablet estava ~10 min atrás do host; os intervalos foram
  calculados por `/proc/stat` e `/proc/uptime`.

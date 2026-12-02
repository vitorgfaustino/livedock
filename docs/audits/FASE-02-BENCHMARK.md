# Fase 02 — Benchmark pós-reboot

**Status:** medido em 2026-11-24; aguardando homologação
**Método:** um reboot controlado; amostras em T+2, T+5 e T+15 min após
`sys.boot_completed=1`; cada amostra com 4 leituras de `/proc/stat` em 20 s
(3 janelas) e `top`/`dumpsys` somente leitura.
**T0:** 2026-11-24T18:46:37Z (`boot_id=47eec9af-41b0-4485-88e1-dde29d7e46e6`).
**Uptime no T0:** 143 s (≈2m36s após o comando de reboot).

Arquivos: `reports/phase02/benchmark/T+2min/`, `T+5min/`, `T+15min/`,
`summary.csv`, `summary.json`, `timeline.txt`.

## 1. CPU

Ocupação média de 4 núcleos, calculada por delta de `/proc/stat`:

| Momento | Janela 1 | Janela 2 | Janela 3 | Média |
|---|---:|---:|---:|---:|
| Pré-Fase 02 | 5,6% | 5,6% | 5,3% | **5,5%** |
| T+2 min | 9,4% | 6,0% | 5,5% | **7,0%** |
| T+5 min | 5,8% | 6,1% | 5,9% | **5,9%** |
| T+15 min | 6,1% | 5,6% | 5,7% | **5,8%** |
| Fase 01 (estável) | 5,4% | 9,5% | 5,4% | **6,8%** |

- Pico de janela: **9,4%** em T+2; nenhuma janela chegou a 10%.
- T+15 vs. pré: **+0,3 ponto percentual** (+5,5% relativo) — estável, dentro da
  variação normal.
- T+15 vs. Fase 01: **-14,3%** relativo.
- Nenhum `dex2oat` ou processo do Play Store no T+2/T+5/T+15. O maior processo no
  T+2 foi `system_server` (6,8% no `top`); no T+15, os maiores foram Bluetooth e
  `sugov` (3,3%).
- `com.android.vending` e `com.google.android.googlequicksearchbox` não têm
  processos.

## 2. Memória

| Métrica | Pré | T+2 | T+5 | T+15 | Δ T+15 vs. pré |
|---|---:|---:|---:|---:|---:|
| MemAvailable | 2.373.012 kB | 2.903.568 kB | 2.906.216 kB | **2.899.764 kB** | **+526.752 kB (+22,2%)** |
| Used RAM | 1.300.601 kB | 1.353.336 kB | 1.345.607 kB | 1.359.236 kB | +58.635 kB (+4,5%) |
| Used PSS | 1.011.253 kB | 1.102.768 kB | 1.094.539 kB | **1.109.364 kB** | **+98.111 kB (+9,7%)** |
| Cached PSS | 729.886 kB | 326.443 kB | 336.632 kB | 329.963 kB | **-399.923 kB (-54,8%)** |
| PSS total de processos (used+cached) | 1.741.139 kB | 1.429.211 kB | 1.431.171 kB | **1.439.327 kB** | **-301.812 kB (-17,3%)** |
| Swap usado | 366.080 kB | 49.152 kB | 65.792 kB | **65.792 kB** | **-300.288 kB (-82,0%)** |
| zRAM físico | 42.852 kB | 9.700 kB | 12.896 kB | **12.848 kB** | **-30.004 kB (-70,0%)** |

Em GiB: `MemAvailable` passou de **2,26 GiB** para **2,77 GiB**.

Leitura correta:

- O campo oficial **Used PSS** subiu 9,7%. Ele exclui processos em cache.
- O **PSS total de processos** (used + cached) caiu 17,3%, puxado pela queda de
  54,8% no cached PSS.
- O swap e o zRAM caíram 82% e 70%, respectivamente. O sistema deixou de precisar
  de ~300 MB de swap em repouso.
- O GMS e o `system` ficaram mais residentes após o boot (ver seção 5), o que
  explica o aumento do Used PSS. Não é possível atribuir esse aumento aos pacotes
  desativados; é o comportamento do GMS no boot.

## 3. Térmica e bateria

| Momento | CPU | GPU | Bateria |
|---|---:|---:|---:|
| Pré | 53,1 °C | 51,4 °C | 35,2 °C |
| T+2 | 56,0 °C | 54,4 °C | 35,3 °C |
| T+5 | 53,7 °C | 52,4 °C | 35,0 °C |
| T+15 | **52,7 °C** | **50,7 °C** | **34,7 °C** |

`Thermal Status: 0` e cooling device em 0 em todas as amostras. Sem throttling.
O pico de 56 °C no T+2 é compatível com o boot e fica 19 °C abaixo do primeiro
limite (75 °C).

## 4. Processos e pacotes

| Métrica | Pré | T+2 | T+5 | T+15 |
|---|---:|---:|---:|---:|
| Processos (`ps`) | 313 | 331 | 319 | 313 |
| Pacotes habilitados | 161 | 155 | 155 | 155 |
| Pacotes desabilitados | 17 | 24 | 24 | 24 |

- **8 processos ativos** dos pacotes desativados foram eliminados: Play Store,
  `vending:background`, os 3 processos do app Google, mediahome, Wellbeing e
  Files. Chromecast e Bard estavam instalados, mas não tinham processo na
  amostra prévia. A contagem total ficou em 313 porque GMS/`system` abriram
  processos substitutos.
- O total de pacotes passou de 178 para 179 após o reboot por causa de
  `com.google.android.signature`, pacote de sistema do APEX do MediaProvider
  (`firstInstallTime=1969-12-31`). Não foi instalado por esta fase.
- Os 155 habilitados = 154 do estado pré-reboot + 1 APEX de sistema.

## 5. Principais consumidores em T+15

| Processo | PSS |
|---|---:|
| `com.google.android.gms` | 243.323 kB |
| `system` | 170.294 kB |
| `com.google.android.inputmethod.latin` | 94.389 kB |
| `com.android.systemui` | 78.281 kB |
| `zygote` | 77.375 kB |
| `com.google.android.apps.photos` | 73.742 kB |
| `com.google.android.gms.unstable` | 62.024 kB |
| `com.android.chrome` | 48.777 kB |
| `com.android.launcher3` | 37.088 kB |
| `com.google.android.permissioncontroller` | 30.680 kB |
| `com.google.android.apps.restore` | 26.019 kB |
| `com.google.android.providers.media.module` | 25.556 kB |

GMS + `gms.unstable` somam **305.347 kB** de PSS. É o maior resíduo e o alvo
natural da Fase 03. Photos (73.742 kB) foi preservado por ser o visualizador
padrão; Chrome (48.777 kB) e verifier (17.780 kB) também permanecem protegidos.

## 6. Atividade de compilação/atualização em segundo plano

- Nenhum `dex2oat` no T+2, T+5 ou T+15.
- `installd` presente, mas com 0,0% de CPU nas três amostras.
- Nenhum processo de `com.android.vending` ou do app Google.
- Nenhum crash de GMS/launcher no `logcat -b crash`.
- `com.google.android.gms.unstable` permanece residente (62 MB PSS), mas sem CPU
  relevante.

## 7. Comparação com a Fase 01

| Métrica | Fase 01 (estável) | Fase 02 (T+15) | Δ |
|---|---:|---:|---:|
| CPU média | 6,8% | 5,8% | -14,3% |
| MemAvailable | 2.387.784 kB | 2.899.764 kB | +21,4% |
| Used PSS | 984.554 kB | 1.109.364 kB | +12,7% |
| Swap usado | 392.960 kB | 65.792 kB | -83,3% |
| zRAM físico | 58.116 kB | 12.848 kB | -77,9% |
| Processos | 320–326 | 313 | -2,2% a -4,0% |
| Pacotes habilitados | 161 | 155 | -3,7% |
| CPU/GPU/bateria | 53,2/51,5/33,6 °C | 52,7/50,7/34,7 °C | CPU -0,5; GPU -0,8; bateria +1,1 °C |

## 8. Critérios de sucesso

| Critério | Resultado | Avaliação |
|---|---|---|
| CPU média em repouso <10% | 5,8% (T+15); pico 9,4% | **atendido** |
| MemAvailable >2 GiB | 2,77 GiB | **atendido** |
| Redução de processos desnecessários | 8 processos dos 7 pacotes eliminados | **atendido no nível dos pacotes**; total estável |
| Redução de PSS vs. baseline | Used PSS +9,7% vs. pré; PSS total de processos -17,3% | **parcial** |
| Ausência de regressões funcionais | testes automatizados OK; manuais pendentes | **parcial** |
| Ausência de crash loops | crash buffer vazio | **atendido** |
| Serviços de mídia Allwinner | HAL e decoders H.264/H.265/MJPEG presentes | **atendido** |
| Rollback disponível | scripts e snapshot validados | **atendido** |

## 9. Ressalvas

1. **PSS não é comparável de forma ingênua.** O Used PSS exclui cached; o cached
   caiu 54,8%, e o swap caiu 82%. O total de PSS de processos caiu 17,3%, mas o
   Used PSS subiu por causa de GMS/`system` residentes após o boot.
2. **GMS/GSF continuam habilitados** por escopo. O resíduo de 305 MB de GMS é
   esperado e será tratado apenas na Fase 03.
3. **A contagem total de processos não caiu** porque GMS/`system` abriram
   processos substitutos; a redução relevante é a ausência dos 7 pacotes.
4. **O reboot mudou o estado do sistema** (APEX do MediaProvider expôs
   `com.google.android.signature`), o que altera a contagem de pacotes em +1.
5. **Testes manuais** de toque, digitação, reprodução de vídeo e instalação de
   APK ainda não foram realizados.
6. A comparação de CPU é limitada: o idle já era baixo antes da fase. O ganho
   principal está na ausência de Play Store/dex2oat e na redução de swap, não em
   derrubar a CPU ociosa.

## 10. Testes manuais pendentes

- Toque físico, multitouch e precisão.
- Digitação no Gboard.
- Reprodução real H.264/H.265/MJPEG.
- Instalação local de APK via DocumentsUI/package installer.
- Verificação visual do launcher e ausência de diálogos de crash.
- Wi-Fi: associação real e acesso a serviço local, sem expor SSID/IP.

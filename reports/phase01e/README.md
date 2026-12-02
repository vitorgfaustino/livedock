# reports/phase01e

Evidências sanitizadas da Fase 01E — homologação final do motor de reprodução
e estabilidade prolongada.

**Status:** Fase 01E aprovada com ressalvas em 25/11/2026, aguardando merge
em `develop`. 33 testes JVM aprovados; lint com 0 erros e 74 avisos.

## Escopo

| ID | Cenário | Obrigatório |
|---|---|---|
| E01 | 2x H.264 720p6, soak de 30 min | Sim |
| E02 | 4x H.264 720p6, soak de 30 min | Sim, se seguro |
| E03 | 6x H.264 360p6, soak de 30 min | Alta prioridade, se seguro |
| E04 | Reprodução individual | Sim |
| E05 | Recriação de Activity | Sim ou bloqueador |
| E06 | Perda de conectividade do cliente | Sim ou bloqueador |
| E07 | H.265 com origem real | Se autorizada |
| E08 | Regressão de segurança | Direcionada |
| E09 | Liberação final de recursos | Sim |
| E10 | Maximização e restauração | Sim |

## Metodologia

- Fixtures H.264 Main 8 bits da Fase 01D, `testsrc2`, 60 s em loop, 6 FPS,
  1280x720 ou 640x360, sem áudio, GOP de 2 s.
- Publicação por MediaMTX 1.21.4 em `127.0.0.1:8554`, uma conexão por path.
- RTP intercalado em TCP e `adb reverse` USB para o tablet.
- Soaks: 60 s de aquecimento, 1800 s de medição contínua, sem interação
  intencional.
- CPU de `/proc/<pid>/stat`, 1 amostra/s, normalizada para um núcleo
  (100% = um núcleo; 25% da capacidade agregada nominal de quatro núcleos).
- PSS a cada 10 s; temperatura do HAL a cada 5 s; frames, primeiro frame e
  reconexões pelo Media3.
- Recuperação térmica entre cenários; condições iniciais registradas.
- Classificação definida antes dos resultados: VALIDATED, FUNCTIONAL, DEGRADED,
  UNSUPPORTED, BLOCKED, NOT TESTED.

## Resultados

| ID | Resultado |
|---|---|
| E01 | 2x720p6, 1.799,3 s, 32,42% CPU, 4 drops/22.265 acumulados, 0 erros/reconexões, 53,8 °C — VALIDATED |
| E02 | 4x720p6, 1.801,0 s, 51,84% CPU, 5 drops/44.600 acumulados, 0 erros/reconexões, 66,1 °C; PSS até 43,3 MiB — VALIDATED com ressalva de memória |
| E03 | 6x360p6, 1.799,6 s, 60,31% CPU, 16 drops/66.861 acumulados, 0 erros/reconexões, 67,3 °C; PSS até 51,7 MiB — FUNCTIONAL, não recomendado contínuo |
| E04 | Pacote isolado; Basic; primeiro frame 1.577 ms; recuperação 2/4 s; 0 drops/erros — PASS |
| E05 | `font_scale` temporário; players liberados; sem duplicatas; sem retomada automática — PASS com limitação |
| E06 | Sem rota Wi-Fi bidirecional isolada; `adb reverse` é USB — BLOCKED |
| E07 | Nenhuma origem H.265 real autorizada — NOT TESTED |
| E08 | 33 testes; Basic; logs sem credenciais; controles 01C — PASS direcionado |
| E09 | PSS 28,1→23,9 MiB após 30 s; KEEP_SCREEN_ON ausente — PASS |
| E10 | 2 e 4 câmeras; 0 drops/erros; picos 48,9–52,9% e 66,5–69,8% — PASS |

Os contadores de frames são cumulativos desde a criação do player e incluem os
60 s de aquecimento; as taxas usam `drops / rendered` e não representam apenas a
janela de 1800 s. A duração efetiva de 1.799–1.801 s tem tolerância de ±1 s
sobre os 1800 s planejados.

A memória de E03 caiu para 31,9 MiB após parar e 29,3 MiB após 30 s, mas não
houve platô durante a operação; não foi declarado vazamento. O perfil
operacional recomendado é 2x720p6; 4x720p6 é o limite validado com monitoramento
e ressalva; 6x360p6 não é recomendado para operação contínua. 6x720p6 permanece
máximo observado em 10 min, sem soak de 30 min.

## Evidências

- `benchmarks/soaks.csv`: consolidado E01–E03.
- `benchmarks/E01-*.csv`, `E02-*.csv`, `E03-*.csv`: séries temporais de 1 s.
- `benchmarks/restore.csv` e `e10-*.csv`: ciclos de maximizar/restaurar.
- `benchmarks/artifacts.csv`: hashes e contagens.
- `scripts/analyze-soak.py`: análise reproduzível; reutiliza os scripts da 01D.
- `README.md`: este índice.
- `docs/audits/PHASE-01E-FINAL-VALIDATION.md`: relatório consolidado.
- `docs/android/PLAYBACK-VALIDATION.md`: homologação do motor de reprodução.

## Sanitização

- Nenhum serial, IP privado, SSID, MAC, URL real ou credencial é versionado.
- Logs brutos, APKs, capturas e dumps ficam fora do Git.
- As fixtures usam apenas loopback e valores sintéticos.

## Limitações

- Um único modelo de tablet.
- Fixtures sintéticas não substituem câmeras reais.
- A bateria do tablet iniciou a fase em 27% e o USB não fornecia corrente
  líquida; a execução foi autorizada com risco e monitoramento, podendo limitar
  cenários se a carga se tornasse insegura.
- H.265 real depende de origem autorizada.
- Perda real de conectividade Wi-Fi depende de um caminho de rede isolado
  disponível; `adb reverse` USB não substitui essa perda.
- A Fase 02 não foi iniciada.

# reports/phase01d

Evidências sanitizadas da Fase 01D — desempenho, dimensionamento e
compatibilidade de hardware.

**Status:** Fase 01D aprovada com ressalvas em 25/11/2026, aguardando merge em
`develop`. 33 testes JVM aprovados; lint com 0 erros e 74 avisos.

## Conteúdo

| Caminho | Conteúdo |
|---|---|
| `benchmarks/summary.csv` | Consolidado dos cenários medidos, com CPU, PSS, temperatura, frames, drops, reconexões e classificação |
| `benchmarks/timeseries/` | Amostras de 1 s por cenário, somente métricas |
| `benchmarks/restore/` | Ciclos de maximizar/restaurar com 4 e 6 câmeras |
| `benchmarks/historical-comparison.csv` | Valores históricos preservados, com método e artefato identificados |
| `scripts/` | Fixtures, amostrador, executor de grade, teste de restauração e servidor HEVC de teste |

## Artefato

| Item | Valor |
|---|---|
| App | CamDeck APP `0.1.0-alpha.2` (versionCode 2) |
| Pacote | `net.homepanellite.app` |
| APK release-test medido (01C) | 1.602.189 bytes |
| SHA-256 medido | `281f27cc4760511e08eabb422df957127ea8f4bd6cb44876c00d4d6663bb0fb6` |
| APK final reconstruído e instalado | 1.602.189 bytes |
| SHA-256 final | `b1a790ecdf2278b3dba55e3280b486bbce405a20e22c39730a23a642171444ed` |
| Equivalência | 357 entradas idênticas; **não binariamente idêntico**; diferença no bloco de assinatura/empacotamento |
| Repetido no APK final | 4x720p6 120 s, 6x720p6 120 s e um ciclo de restauração de 6 câmeras |
| Assinatura | Android Debug (somente teste) |
| Dispositivo | reference Android tablet (referência), Android 12/API 31 |
| Data | 25/11/2026 |
| Decoder | `c2.allwinner.avc.decoder`, `c2.allwinner.hevc.decoder` |

O APK foi extraído do tablet com `pm path` antes da campanha e conferido por
SHA-256. O APK seguro da Fase 01C foi preservado fora do Git.

## Fontes de vídeo

- H.264: fixtures `testsrc2` em MP4, 60 s, sem áudio, Main 8 bits, GOP de 2 s,
  publicadas por MediaMTX 1.21.4 em `127.0.0.1:8554`, uma por path, RTP/TCP.
  Várias câmeras de um cenário usaram o mesmo arquivo em paths independentes;
  cada path tem conexão e decoder próprios, mas o conteúdo é o mesmo.
- H.265: fixture Annex B local servida por `scripts/rtsp-hevc-fixture.py`,
  começando no primeiro access unit com VPS/SPS/PPS no SDP e em banda. A
  fixture foi validada por FFmpeg no host antes do teste no tablet.
- Acesso por `adb reverse` somente nas portas de teste.
- Nenhuma câmera, Frigate, go2rtc, firewall, network segment ou serviço de produção foi
  alterado.

Uma tentativa de relay HEVC por MediaMTX a partir de MP4 em loop foi descartada:
o FFmpeg do host perdeu referências ao decodificar o relay. Esse resultado não
foi usado como evidência de incompatibilidade do app nem do hardware.

## Método resumido

- 60 s de aquecimento e 120 s de medição nos cenários principais; 600 s nos
  soaks de 10 min; 90 s para H.265 com 20 s de aquecimento.
- CPU de `/proc/<pid>/stat`, uma amostra por segundo, normalizada para um
  núcleo (100% = um núcleo). O reference Android tablet tem quatro núcleos; 100% de um núcleo
  equivale a 25% da capacidade agregada nominal. A conversão não representa
  disponibilidade real nem consumo total do sistema.
- PSS/RSS de `dumpsys meminfo`, a cada 10 s.
- Temperatura do HAL (`cpu_thermal_zone`, `gpu_thermal_zone`) e status térmico,
  a cada 5 s.
- Frames, primeiro frame e reconexões pelos eventos e logs do Media3.
- 1 câmera: uma execução; 2 câmeras: três execuções; 3/4/6: uma execução de
  120 s, com soaks de 10 min para 4 e 6.
- O contador de frames renderizados inclui o aquecimento; a taxa efetiva é a
  média informada pelo app.

## Sanitização

- Nenhum número de série, conta, SSID, IP privado, MAC ou credencial RTSP foi
  registrado.
- Todas as origens usam `127.0.0.1` e portas de teste.
- Logs brutos, capturas de tela, APKs e resultados de dispositivo ficam fora do
  Git.
- Os CSVs contêm apenas métricas e identificadores de cenário.

## Reprodução

Consulte [`scripts/README.md`](scripts/README.md). Os scripts exigem
`ADB_SERIAL`, um diretório de saída fora do repositório e as fixtures geradas
localmente. Não há endereço particular do development environment embutido.

## Limitações

- Fixtures sintéticas não substituem câmeras reais.
- Um único modelo de tablet foi testado.
- O soak de 10 min não substitui a homologação de 30 min da Fase 01E.
- 4 câmeras 720p6: 0 drops no teste curto e 2 drops no soak; 0 erros e
  0 reconexões nos dois.
- 6 câmeras 720p6: máximo observado e testado, não limite físico; FUNCTIONAL,
  com PSS em elevação não comprovada como vazamento.
- 6 câmeras 360p6: funcional em teste curto e candidato a recomendação após
  soak de 30 min.
- H.265 real, Main10, 4x/6x 1080p, 9/12 streams, áudio e UDP não foram
  homologados.
- O H.265 histórico de uma câmera real continua sem causa comprovada.
- Os APKs medido e final não são binariamente idênticos; as 357 entradas são
  idênticas e a diferença está no bloco de assinatura/empacotamento.

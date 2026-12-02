# Fase 03C — Relatório final

**Data:** 2026-11-24
**App:** `net.homepanellite.app` `0.1.0-alpha.2` (versionCode 2)
**Status:** execução concluída; **aguardando revisão humana**. Fase 04 não
iniciada.

## 1. Escopo

Homologar, no protótipo, watchdog de progresso, credenciais RTSP e multistream
com 1/2/3/4/6 câmeras, usando somente RTSP/TCP na porta 8554 e endpoints
distintos. Não foram alterados Android, firmware, SELinux, GMS/GSF,
Frigate/go2rtc, firewall, network segments, autenticação RTSP ou qualquer serviço do
development environment. Hosts, paths e credenciais não são registrados neste repositório.

## 2. Artefatos

| Variante | Bytes | SHA-256 |
|---|---:|---|
| release-test | 1.576.133 | `8feabf110fa6c67c28fd242e5d9d423eb24c8f0c155cf99983c97797cb0e7e71` |
| debug | 13.131.452 | `ca04915b80f6ea89e403547b9450511c6bd95c7b9b6b66022b4b74ffe0e8bb55` |

O release foi compilado, instalado e usado nos benchmarks; o debug foi
recompilado após as correções finais. O APK instalado foi extraído via
`pm path` e conferido: SHA-256 idêntico ao release-test acima.

## 3. Resultados por cenário

| Cenário | CPU média / pico | PSS app | MemAvailable | Temp. CPU/GPU | FPS | Drops |
|---|---:|---:|---:|---:|---:|---:|
| 1 câmera 720p | **17,6% / 17,8%** | 21,0 MiB | 2,41 GiB | 57,0/54,8 °C | 6,0 | 0 |
| 2 câmeras H.264 | **29,4% / 29,7%** | 24,2 MiB | 2,34 GiB | 59,2/55,3 °C | 5,9 | 0 |
| 3 câmeras H.264 | **46,3% / 47,1%** | 24,6 MiB | 2,24 GiB | 65,2/61,1 °C | 5,9 | 0 |
| 4 câmeras | — | — | — | — | — | falhou |
| 6 câmeras | — | — | — | — | — | não testado |

- 1 e 2 câmeras atendem às metas de CPU (<20% e <35%).
- 3 câmeras funcionam, mas excedem a meta de 35%.
- A 4ª câmera é H.265 704×480; o decoder de hardware inicializa e a reprodução
  falha com `ERROR_CODE_IO_UNSPECIFIED`. Em tentativas anteriores o HAL de
  mídia do vendor sofreu SIGSEGV. Não há um quarto endpoint H.264 distinto.
- 6 câmeras não foram testadas por falta de endpoints e porque 4 não foi
  homologado. Não houve duplicação de endpoint.

## 4. Watchdog

- Verificação a cada 2 s; timeout de 10 s sem frames; buffering de 15 s em
  reprodução; conexão inicial de 30 s.
- Backoff 2/4/8/16/30 s; sem reconexões concorrentes; reset somente após 30 s
  estável.
- Teste controlado com listener TCP mudo: `WATCHDOG: buffering-30s` e reconexão
  em 2 s.
- Na primeira tentativa do soak, `no-new-frames` e `buffering-15s` foram
  exercitados; a recuperação ocorreu sozinha e o log registrou
  `backoff resetado após 30s estável`.
- No C4 H.265, a progressão observada foi 2 → 4 → 8 → 16 s, sem laço de 2 s.

## 5. Credenciais

- Usuário e senha cifrados com AES-GCM; chave de 256 bits no Android Keystore.
- URL persistida sem userinfo/query/fragment; logs sem credenciais e com host
  redigido.
- Autenticação RTSP real e `rtsps` **não foram testados** ponta a ponta.

## 6. Multistream e ciclo de vida

- Grade de 1/2/3/4/6 slots com `SurfaceView`, player e watchdog independentes.
- Inicialização escalonada de 700 ms, áudio desativado, maximizar por toque,
  restaurar mosaico, liberar slots invisíveis.
- Maximizar/restaurar validado com 2 câmeras; os demais players são liberados e
  recriados sem crash.
- `GridLayout` corrigido; backoff preservado entre reconexões.

## 7. Soak de 30 minutos — 2 câmeras

**Retry:** 1.800 s, 91 amostras, CPU **29,1% média / 33,9% pico**, PSS 28,9 →
31,0 MB antes de parar e 27,4 MB após liberar os players, 0 drops/erros/
reconexões, 65,7/60,5 °C máximas, sem throttling, sem crash/ANR.

Ressalva: a cerca de 18,7 min do início, houve uma sequência de
maximizar/restaurar (quatro eventos), compatível com toque externo/phantom
touch. Os players foram liberados e recriados sem erro e voltaram a 6 FPS em
~1 s. O resultado é válido para estabilidade **com interação**, mas ainda falta
um soak intocado.

A primeira tentativa teve indisponibilidade externa de ~9 min
(`ConnectException` simultâneo nas duas câmeras), 20 erros/reconexões por câmera
e recuperação pelo watchdog; 72,5% da janela teve vídeo.

## 8. Limitações e bloqueios

- 4 câmeras: não homologado (4º endpoint é H.265 e falha).
- 6 câmeras: não testado.
- Soak intocado de 30 min: pendente de repetição sem toques/IME.
- Autenticação RTSP real e `rtsps`: não homologados.
- O campo de URL pode manter o foco e o teclado pode cobrir parte da grade;
  corrigir no próximo build (limpar foco/ocultar IME ao conectar).
- A causa da parada observada na Fase 03B não foi provada; o watchdog agora
  detecta e recupera o stall.
- Para 12 câmeras, a evidência não suporta 12 decoders locais; usar mosaico
  composto no servidor/Birdseye.

## 9. Documentos e evidências

- `docs/audits/FASE-03C-ESTABILIDADE.md`
- `docs/audits/FASE-03C-BENCHMARK.md`
- `reports/phase03/benchmarks/summary.csv`
- `reports/phase03/benchmarks/stream-720p-sub-final/`
- `reports/phase03/benchmarks/multi-2cam/`
- `reports/phase03/benchmarks/multi-3cam/`
- `reports/phase03/benchmarks/multi-4cam/`
- `reports/phase03/benchmarks/soak-multi-2cam-30min/`
- `reports/phase03/benchmarks/soak-multi-2cam-30min-retry/`
- `reports/phase03/artifacts/SHA256SUMS`

## 10. Status

**STATUS FINAL: FASE 03C — AGUARDANDO REVISÃO.**

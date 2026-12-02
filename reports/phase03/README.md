# reports/phase03

Evidências da Fase 03 — protótipo nativo e benchmark multimídia.

## Conteúdo

| Caminho | Conteúdo |
|---|---|
| `artifacts/` | APKs debug/release-test e hashes |
| `app-info.txt` | pacote, versão, permissões, tamanhos e hashes |
| `RELATORIO-FINAL.md` | consolidado da Fase 03C e status |
| `logs/` | builds Gradle, soak, execução |
| `screens/` | capturas do app (sem dados pessoais) |
| `benchmarks/idle/` | Android em repouso |
| `benchmarks/app-open-release/` | app aberto sem stream |
| `benchmarks/app-open-debug/` | comparação com APK debug |
| `benchmarks/soak-app-open-15min/` | soak de app aberto (sem stream) |
| `benchmarks/stream-720p/` | stream principal 1440p, 120 s |
| `benchmarks/stream-720p-sub/` | substream 720p real, 120 s |
| `benchmarks/stream-720p-sub-final/` | confirmação no build final, 120 s |
| `benchmarks/multi-2cam/` | 2 câmeras H.264, 120 s |
| `benchmarks/multi-3cam/` | 3 câmeras H.264, 120 s |
| `benchmarks/multi-4cam/` | 4ª câmera H.265 — falhou |
| `benchmarks/soak-multi-2cam-30min/` | 1ª tentativa; queda externa de ~9 min |
| `benchmarks/soak-multi-2cam-30min-retry/` | retry 30 min; 29,1% CPU, interação de UI |
| `benchmarks/soak-stream-720p-30min/` | soak anterior 1440p (degradou) |
| `benchmarks/_abortado-soak-720p-sub-30min/` | teste interrompido; não usar |
| `benchmarks/summary.csv` | consolidado dos cenários |
| `benchmarks/STREAMS-BLOCKED.md` | bloqueio de endpoints RTSP |

## APKs

| Variante | Bytes | SHA-256 |
|---|---:|---|
| debug | 13.131.452 | `ca04915b80f6ea89e403547b9450511c6bd95c7b9b6b66022b4b74ffe0e8bb55` |
| release-test | 1.576.133 | `8feabf110fa6c67c28fd242e5d9d423eb24c8f0c155cf99983c97797cb0e7e71` |

O release é assinado com a chave **Android Debug** para teste local. Não usar em
produção.

## Sanitização

- Nenhum número de série, conta, e-mail, SSID, IP ou MAC foi registrado.
- Endpoints reais usados nos testes foram omitidos dos documentos e têm o host
  substituído por `<HOST_REDIGIDO>` nos logs preservados.
- Logs do app exibem `host:porta/<stream>`, sem path ou userinfo.
- A captura `screens/stream-test.png` teve a URL e as linhas de log com host
  cobertas; as demais usam host fictício ou localhost.
- Nenhuma credencial RTSP real foi usada; o caminho autenticado não foi testado.

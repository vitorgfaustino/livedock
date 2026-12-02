# Reports and evidence

This directory contains sanitized evidence from the historical phases. It is
versioned so that performance claims in the documentation can be traced to a
source. Private hostnames, addresses and paths have been generalized or removed;
see the [publication privacy audit](../docs/development/PUBLICATION-PRIVACY-AUDIT.md). The product was named CamDeck when these reports were produced and was
renamed to LiveDock in Phase 07B; labels, log tags and artifact names in the
evidence are preserved as historical records.

## Versioned

| Path | Content |
|---|---|
| `baseline/RESUMO.md` | Consolidated baseline summary |
| `baseline/SANITIZACAO.md` | Sanitization procedure used for device captures |
| `phase02/README.md` | Phase 02 record index |
| `phase02/changes.md` | Controlled package changes |
| `phase02/alteracoes.tsv` | Machine-readable change list |
| `phase02/benchmark/summary.csv` | Phase 02 benchmark metrics |
| `phase03/README.md` | Phase 03 evidence index |
| `phase03/RELATORIO-FINAL.md` | Phase 03C consolidated report |
| `phase03/benchmarks/summary.csv` | Scenario metrics |
| `phase03/benchmarks/STREAMS-BLOCKED.md` | Endpoint and codec blockers |
| `phase03/artifacts/SHA256SUMS` | Hash of the historical test APK |
| `phase03/endpoints.example` | Placeholder-only endpoint template |
| `phase01d/README.md` | Phase 01D evidence index and sanitization |
| `phase01d/benchmarks/summary.csv` | Current performance scenarios |
| `phase01d/benchmarks/timeseries/` | Sanitized 1 s metric samples |
| `phase01d/benchmarks/restore/` | Maximize/restore cycle metrics |
| `phase01d/benchmarks/historical-comparison.csv` | Historical values kept separate |
| `phase01d/scripts/` | Fixtures and benchmark tooling |
| `phase01e/README.md` | Phase 01E evidence index and results |
| `phase01e/benchmarks/soaks.csv` | 30-minute soak results |
| `phase01e/benchmarks/` | Time series and restore metrics |

## Not versioned

The following remain in the original project directory `$HOME/livedock-legacy` and
are intentionally excluded:

- raw device captures (`reports/**/raw/`);
- build and soak logs (`reports/**/logs/`);
- screenshots (`reports/**/screens/`);
- pre-change and post-change device snapshots (`reports/**/pre-state/`,
  `reports/**/tests/`);
- compiled APKs (`reports/**/artifacts/*.apk`).

Reasons: they contain machine-specific data, device identifiers, private URLs
or camera imagery, or they are large generated artifacts that can be reproduced.
They are not needed to understand the product and must not be published.

## Rules

- Never add an APK, raw dump, screenshot of a private stream or device log to
  this directory.
- Use placeholders in examples.
- Keep historical values and units unchanged.
- A historical measurement is not a new test.

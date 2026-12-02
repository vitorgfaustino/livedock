# Fase 02 — Evidências

## Conteúdo

| Caminho | Conteúdo |
|---|---|
| `pre-state/` | snapshot lógico antes da primeira alteração |
| `pre-state/packages.tsv` | estado inicial de cada pacote-alvo |
| `pre-state/animations.tsv` | valores originais das animações |
| `pre-state/packages/*.txt` | versão, caminho, flags e estado de cada alvo |
| `tests/after-A/` | métricas após o Grupo A |
| `tests/after-B/` | métricas após o Grupo B |
| `tests/pre-reboot.txt` | validação consolidada antes do reboot |
| `tests/post-reboot.txt` | validação pós-reboot, incluindo mídia, WebView e rede |
| `changes.md` | tabela legível das alterações e preservações |
| `benchmark/T+2min/`, `T+5min/`, `T+15min/` | métricas pós-reboot |
| `benchmark/summary.csv` | tabela consolidada do benchmark |
| `benchmark/timeline.txt` | T0 e horários das amostras |
| `logs/` | logs dos scripts de aplicação e do reboot |
| `alteracoes.tsv` | registro de cada ação (disable/skip/setting) |
| `SHA256SUMS` | hashes das evidências da fase |

## Sanitização

- Nenhum número de série, conta, e-mail, SSID, IP ou MAC foi gravado.
- `pre-state/identity.txt` contém `host_time` gerado pelo relógio do tablet; ele
  estava ~10 min atrás do host. Para intervalos, usar `uptime`/`boot_id`.
- Os dumps de pacote contêm apenas metadados públicos de APK (versão, caminho,
  flags, assinaturas), sem dados de usuário.

## Como reproduzir a análise

```bash
python3 scripts/audit/phase02-analyze.py
```

Gera `benchmark/summary.json` e `benchmark/summary.csv`.

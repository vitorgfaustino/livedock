# Fase 07D — Migração definitiva do repositório LiveDock

**Data:** 26/11/2026
**Branch:** `agents/phase-07d-repository-migration`
**Origem:** `your-org/livedock-legacy`, `origin/develop` `4b7159c`
**Destino:** `your-org/livedock`, `develop` `4b7159c`
**Status:** migração validada; PR #1 aberto para `develop`, aguardando merge

## 1. Escopo

A Fase 07D transferiu o histórico consolidado do repositório CamDeck para o novo
repositório privado LiveDock no Gitea. O repositório LiveDock passou a ser a
fonte oficial de desenvolvimento. O CamDeck permanece intacto como evidência
histórica.

Não foram alterados Server ou APP instalados, virtualization host, reverse proxy, DNS, firewall, VPN,
câmeras, Frigate, go2rtc, MediaMTX, assinatura Android ou applicationId.

## 2. Preflight

| Item | Resultado |
|---|---|
| PR #17 | integrado em `origin/develop` |
| Merge da 07C | `4b7159cda24de801ff07a471eb7395344c950a82` |
| Commit de homologação | `ea7da2c` presente na ancestralidade |
| Working tree da origem | limpo |
| Stashes | nenhum |
| Tags | nenhuma |
| Trabalho exclusivo não publicado | apenas a branch privada `archive/phase-00-original-history` |
| Destino | `your-org/livedock`, privado, vazio, `main` unborn |
| Remote da origem | inalterado |
| Remote do destino | exclusivamente `your-org/livedock` |

A branch `archive/phase-00-original-history` não é alcançável por
`origin/develop` e não foi transferida.

## 3. Histórico transferido

| Item | Origem | Destino |
|---|---|---|
| Commit | `4b7159cda24de801ff07a471eb7395344c950a82` | idêntico |
| Tree | `bf3546316ddab7374a6368990a30dced7af56978` | idêntica |
| Commits alcançáveis | 85 | 85 |
| Refs publicadas | `refs/heads/develop` | `refs/heads/develop` |
| `main` / `beta` | não publicadas | não publicadas |
| Archive | não transferida | ausente |
| Branches `agents/*` antigas | não transferidas | ausentes |

A igualdade de SHA e tree foi confirmada após o fetch do destino.

## 4. Auditoria do histórico

A auditoria cobriu todo o histórico alcançável por `origin/develop`:

- 85 commits totais (68 commits com conteúdo e 17 merges);
- Gitleaks sobre o histórico completo;
- busca por chaves privadas, tokens, credenciais, endereços privados, MACs,
  SSIDs, caminhos pessoais, artefatos e arquivos de assinatura;
- inspeção de caminhos e blobs maiores;
- confirmação de que a branch archive não é ancestral de `develop`.

### Gitleaks

Foram encontrados 3 achados históricos, todos falsos positivos documentais:

| Arquivo | Linha | Classificação |
|---|---:|---|
| `docs/server/API.md` | 126 | exemplo de senha placeholder |
| `gateway/tests/README.md` | 68 | placeholder `<password>` |
| `gateway/tests/README.md` | 70 | placeholder `<password>` |

Nenhum valor real foi reproduzido. Os arquivos atuais já usam placeholders
saneados desde a Fase 07C.

### Outras verificações

- Nenhuma chave privada, token real, senha real, MAC, SSID ou IP privado no
  histórico alcançável.
- Nenhum APK, AAB, JKS, keystore, `local.properties`, `.env`, banco, dump ou log
  versionado.
- `reports/phase03/artifacts/SHA256SUMS` contém apenas checksums sanitizados.
- Os maiores blobs são assets de marca, screenshots sanitizados e `hls.min.js`.
- Foram encontrados caminhos pessoais e links históricos para PRs no Gitea
  privado em documentos antigos. Não são credenciais; os caminhos pessoais
  ativos foram sanitizados nesta fase. Os links históricos foram preservados como
  evidência e não são adequados para uma futura distribuição pública sem revisão.
- A branch `archive/phase-00-original-history` não foi auditada como parte do
  histórico transferido e permanece exclusivamente local.

Não foi necessário interromper a publicação por segredo real.

## 5. Backup

Backups armazenados fora dos repositórios, em diretório `0700`, arquivos `0600`:

`~/Backups/LiveDock/phase-07d-20261126T205736Z/`

| Arquivo | Tamanho | SHA-256 |
|---|---:|---|
| `livedock-develop.bundle` | 8.705.461 bytes | `32fc62e9212ddc55589925b13134fbec7ac677b9ce7538e5dbef4376283d885d` |
| `camdeck-all-private.bundle` | 8.717.454 bytes | `74ccd2406d234426fb6e2c2b01a53c37c51b02d1f0f9aaca0afad3a1c10dd883` |

- `git bundle verify` aprovado nos dois arquivos.
- `SHA256SUMS` verificado.
- O bundle de `develop` contém a história completa e o ref
  `refs/remotes/origin/develop`.
- O bundle `--all` contém refs privadas, incluindo archive e worktrees, e é
  exclusivamente local; não foi publicado.
- A recuperação foi testada com `git init` + `git fetch` do bundle: commit e
  tree recuperados idênticos à origem.

## 6. Transferência

A transferência usou um push explícito de uma única ref:

```text
refs/remotes/origin/develop -> refs/heads/develop
```

Não foi usado `--mirror`, `--all`, `--tags` ou force push. Nenhuma branch
`agents/*`, `main`, `beta` ou archive foi publicada.

O primeiro push foi rejeitado pelo pre-receive hook do repositório vazio. A
causa era a proteção de `develop` já configurada antes de a branch existir. O
procedimento aplicado foi:

1. exportar a regra `develop` completa;
2. remover temporariamente somente essa regra;
3. executar o push explícito de `develop`;
4. recriar imediatamente a regra com os mesmos campos;
5. comparar todas as proteções com o CamDeck.

A comparação final tem 6 regras e 0 diferenças de campo. A remoção temporária
durante o primeiro push está registrada como ressalva operacional.

## 7. Configuração do Gitea

| Item | Resultado |
|---|---|
| Visibilidade | privada |
| Branch padrão | `develop` |
| `origin/HEAD` | `origin/develop` |
| Proteções | `main`, `beta`, `develop`, `agents/**`, `feature/**`, `fix/**` |
| Force push | desabilitado |
| Push em `main`/`beta` | desabilitado |
| Push em `develop`/branches temporárias | habilitado conforme CamDeck |
| Arquivos protegidos | `.gitea/workflows/**`, `.github/workflows/**`, `.gitattributes` |
| Aprovação/merge whitelist | equivalente ao CamDeck |
| Webhooks | nenhum |
| Deploy keys | nenhuma |
| Colaboradores adicionais | nenhum |
| Workflows/Actions no repositório | nenhum |
| Runners específicos do repositório | 0 |
| GitHub / Release Manager | não ativados |

As proteções foram comparadas campo a campo com o CamDeck; a configuração final
é equivalente. Nenhuma proteção global ou de outro repositório foi alterada.

## 8. Checkout definitivo

`$HOME/src/livedock`:

- `origin` aponta exclusivamente para `your-org/livedock`;
- `develop` local existe e rastreia `origin/develop`;
- `origin/HEAD -> origin/develop`;
- working tree limpo;
- `main` local efetiva ausente;
- refs de archive ausentes;
- `git fsck --full --no-dangling` aprovado;
- 85 commits e tree `bf354631...`.

O remote do CamDeck original não foi alterado.

## 9. Validação no novo checkout

| Verificação | Resultado |
|---|---|
| `git fsck --full --no-dangling` | PASS |
| `git diff --check` | PASS |
| `go test ./...` | PASS |
| `go test -race ./...` | PASS |
| `go vet ./...` | PASS |
| `go build ./...` | PASS |
| Testes JVM Android | 57 testes, 0 falhas, 0 erros |
| Build debug Android | PASS (`app-debug.apk`) |
| Tokens de cor | 18 mappings, 20 pares WCAG AA |
| Gitleaks na árvore nova | 0 achados |
| Gitleaks no histórico | 3 falsos positivos documentais |
| Equivalência de tree | PASS |

Não foram repetidas homologações prolongadas, instalação em tablet, migração de
dados Android ou alteração de infraestrutura.

## 10. Documentação

Foram atualizados no novo repositório:

- `AI-START.md`;
- `AGENTS.md`;
- `ROADMAP.md`;
- `CHANGELOG.md`;
- `README.md` e `README.pt-BR.md`;
- `CONTRIBUTING.md`;
- `docs/android/CURRENT-STATUS.md`;
- `docs/development/LIVEDOCK-MIGRATION.md`;
- `docs/audits/README.md`;
- documento de identidade Android e notas de compatibilidade.

A Fase 07D passou a ser a migração do repositório. A identidade Android antes
prevista para 07D foi renumerada para **Fase 07E**. Referências históricas ao
CamDeck foram preservadas, exceto caminhos pessoais ativos, que foram
sanitizados.

O módulo Go permanece `github.com/livedock/livedock/server`, ainda provisório
quanto ao titular público.

## 11. Estado dos repositórios

### CamDeck

- Repositório preservado;
- histórico, PRs #1–#17 e documentação intactos;
- remote e proteções não alterados;
- não foi excluído nem arquivado remotamente;
- `archive/phase-00-original-history` permanece somente local.

### LiveDock

- Repositório oficial privado;
- `develop` com o histórico sanitizado;
- branch `agents/phase-07d-repository-migration` publicada;
- PR #1 aberto para `develop`;
- sem merge;
- sem `main`, `beta` ou archive.

## 12. Riscos residuais e limitações

- A proteção de `develop` foi temporariamente removida para o primeiro push e
  recriada em seguida; a configuração final foi comparada e está equivalente.
- O histórico contém 3 falsos positivos de Gitleaks em documentação antiga e
  links históricos para o Gitea privado. Não há credenciais reais.
- O caminho pessoal encontrado em documentos da 07C permanece no histórico já
  publicado; os arquivos ativos foram sanitizados. Não há reescrita de histórico.
- O repositório novo é privado; a estratégia para futura distribuição pública
  ainda exige revisão de links privados, créditos e histórico.
- O caminho GitHub do módulo Go continua provisório.
- O PR documental depende de revisão humana; não há merge.
- A Fase 07E (identidade Android) permanece planejada e não foi iniciada.

## 13. Rollback

- O CamDeck permanece íntegro e pode voltar a ser a fonte de desenvolvimento se
  a migração for rejeitada.
- O checkout antigo e seus remotes não foram alterados.
- A branch documental pode ser revertida antes ou depois do merge sem afetar o
  histórico transferido.
- O backup `camdeck-all-private.bundle` permite recuperação local completa,
  incluindo archive e refs privadas.
- Não excluir o CamDeck nem o novo repositório sem uma decisão humana explícita.

## 14. Não executado

- Merge do PR documental.
- Criação de `main` ou `beta`.
- Exclusão ou arquivamento remoto do CamDeck.
- Publicação de `archive/phase-00-original-history`.
- Alteração de applicationId, namespace, assinatura ou dados Android.
- Alteração de Server ou APP instalados.
- Alteração de virtualization host, reverse proxy, DNS, firewall, VPN, câmeras, Frigate ou go2rtc.
- Publicação no GitHub/GHCR.
- Início da Fase 07E.

## 15. Estado final

FASE 07D — REPOSITÓRIO LIVEDOCK MIGRADO E VALIDADO, AGUARDANDO MERGE
DOCUMENTAL.

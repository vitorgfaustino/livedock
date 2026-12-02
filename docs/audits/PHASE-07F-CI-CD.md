# Fase 07F — CI/CD, autenticidade de release e correções de homologação

**Data:** 27/11/2026
**Branch:** `agents/phase-07f-ci-cd`
**Base:** `develop` `9433ce1` (merge do PR #2 da Fase 07E)
**Status:** **FASE 07F — PIPELINE CI/CD HOMOLOGADO COM RESSALVA DO DOCKER NO
RUNNER, AGUARDANDO ASSINATURAS OFICIAIS E ENCERRAMENTO**

## 1. Escopo e restrições

A atividade implementou o pipeline de testes, compilação, empacotamento e
preparação de releases, preservou o APK oficial `0.1.0-alpha.1`, corrigiu o
layout do login Web, corrigiu os ícones Android e preparou o candidato
`0.1.0-alpha.2` não assinado. Também investigou a falha de autenticação
administrativa sem redefinir a senha.

Não foi feito:

- push, merge, tag, release, publicação no GitHub/GHCR ou ativação de Release
  Manager;
- criação de `main`/`beta`, repositório GitHub ou container de produção;
- acesso ao Keystore oficial, backups, senhas ou password manager;
- geração da chave oficial Ed25519 do Server;
- assinatura do APK `0.1.0-alpha.2` ou substituição do APK `0.1.0-alpha.1`;
- alteração de reverse proxy, DNS, firewall, VPN, virtualization host, câmeras ou do Runner global;
- início da Fase 07G.

## 2. Estado Git

| Item | Valor |
|---|---|
| Checkout | `$HOME/src/livedock` |
| Remote | `origin` `your-org/livedock` |
| Branch | `agents/phase-07f-ci-cd` |
| Base | `9433ce1` (PR #2 da 07E) |
| Commit de implementação | `15929f0` |
| Correções posteriores | `523352e`, `119e21d`, `5e67a25`, `7aecb49` |
| Commit final de código | `7aecb49` (CI 6/6 e candidate Android/Server) |
| Pull request | #3, aberto para `develop`, sem merge |
| Manifesto do candidato final | `f32fc0ce046e7f5e0df1838262f7b6d0dcf415507566e4b4dbb8f82187df70c7` |
| Working tree final | limpo após os commits de documentação |
| Push | branch `agents/phase-07f-ci-cd` publicada com autorização |
| Tags/stashes | nenhuma nova / nenhum |

O commit `4b04c0e` da Fase 07E está presente na ancestralidade. O working tree
estava limpo no início. Não foram criadas branches `main` ou `beta`.

## 3. Preservação da Alpha oficial

| Item | Valor |
|---|---|
| Package | `app.livedock.android` |
| Versão | `0.1.0-alpha.1` (versionCode 1) |
| APK | `artifacts/release/0.1.0-alpha.1/livedock-app-0.1.0-alpha.1-release.apk` |
| Tamanho | 1.858.498 bytes |
| SHA-256 | `5ec0454005c20c25c6f748c85072afdb11c3dd30e6e79b37d1214d9eae9fd87d` |
| Certificado SHA-256 | `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b` |
| Assinatura | APK Signature Scheme v3 |
| Homologação | `docs/release/homologation/0.1.0-alpha.1.json` |

O artefato não foi recompilado, reassinado ou substituído.
`scripts/ci/check-release-policy.sh` confirmou o hash, o tamanho, o certificado
e o pin e falha se qualquer um mudar. O APK não assinado anterior
`7a4ee82b...` permanece apenas como evidência histórica da 07E.

Pendências de reprodução e recuperação de streams foram registradas no backlog
da próxima Alpha em `ROADMAP.md`: H.265 individual, áudio individual, splash,
portrait/landscape, retomada após queda da origem, Wi-Fi/VPN real, recriação de
Activity, 12 streams, Safari/H.265 e soak de 30 minutos.

## 4. Gitea Actions e Runner

Inspeção e execução real em 27/11/2026:

| Item | Resultado |
|---|---|
| Gitea | 28.4.0 |
| Actions no repositório | habilitado (`has_actions: true`) |
| Workflows existentes antes da fase | nenhum |
| Runner global | `gitea-runner`, runner id 1, label `ubuntu-latest` |
| Runners no escopo do repositório | lista vazia (o Runner é global) |
| Runners globais via API | não inspecionáveis: token sem `read:admin` |
| Configuração global alterada | não |
| CI real | run 106, commit `7aecb49`, 6/6 jobs PASS |
| Candidate real | run 107, commit `7aecb49`: policy/server/android PASS; docker FAIL; assemble skipped |

O Runner atendeu `ubuntu-latest`, instalou Go 1.26.11, JDK 17, Android SDK 35 e
Build-Tools 35.0.0, baixou Gradle 8.7, executou `shellcheck`, `actionlint`,
Gitleaks, govulncheck e `docker compose config: valid`. Os jobs `policy`, `go`,
`android`, `web`, `security` e `compose` do CI passaram. O Android compilou
debug, release não assinado, testes JVM e lint no Runner.

O job `docker` do candidate falhou porque o container do Runner não tem acesso
a um daemon Docker (`ERROR: docker daemon is unavailable`). O CLI `docker` e o
Compose existem, mas o socket não está montado. O job `assemble` foi ignorado.
O Android e o Server do Runner foram concluídos e baixados; o conjunto completo
foi montado manualmente com Docker local (seção 20). A configuração global do
Runner não foi alterada.

A branch precisou de uma exceção de proteção específica porque a regra
`agents/**` protegia `.gitea/workflows/**` e `.github/workflows/**`. A exceção
foi criada com prioridade 0, `protected_file_patterns=.gitattributes`,
`unprotected_file_patterns=.gitea/workflows/**;.github/workflows/**`, force push
desabilitado e os demais parâmetros copiados da regra original. Ela deve ser
removida ao final da fase; as proteções de `develop`, `main`, `beta` e demais
branches não foram alteradas. A criação via API ignorou o campo `priority`; a
prioridade 0 foi aplicada por PATCH específico após a criação.

## 5. Workflows implementados

### 5.1 `.gitea/workflows/ci.yml`

Dispara em pull request para `develop`, push em `develop`/`agents/**` e execução
manual. Jobs:

- `policy`: contexto autorizado, scripts, Python, política de workflows, versões
  fixadas, política do APK oficial, `git diff --check` e actionlint;
- `go`: `go test ./...`, `go test -race ./...`, `go vet ./...`, gofmt;
- `android`: testes JVM, lint, `assembleDebug`, `assembleRelease`, identidade
  package/versão/label e ausência de assinatura no release;
- `web`: `node --check`, hashes de vendor, URLs externas, tokens de cor, pares
  WCAG AA e safe zone dos ícones;
- `security`: Gitleaks, govulncheck, inventário Android e testes Ed25519 com
  chaves descartáveis;
- `compose`: validação estática e, quando disponível, `docker compose config`.

`permissions: contents: read`, sem secrets, sem comandos de publicação e sem
cache de artefatos. Actions fixadas por SHA de commit em
`ci/action-versions.env`.

### 5.2 `.gitea/workflows/candidate.yml`

`workflow_dispatch` com `version` e `channel`. Rejeita tags, `main`, `beta`,
pull-request refs, forks e working tree sujo. Jobs:

- `policy`: versão/canal, contexto autorizado, lint de workflows/scripts;
- `server`: binários e bundles AMD64/ARM64, MediaMTX 1.21.4 verificado por
  SHA-256, SBOM, verifier/admin, checksums;
- `android`: APK debug, APK release não assinado, SBOM, metadados, checksums e
  validação de identidade;
- `docker`: imagens locais AMD64/ARM64, Compose, healthchecks e hardening, sem
  push;
- `assemble`: manifesto `release-candidate`, `SHA256SUMS`, verificação offline,
  testes de assinatura e upload do artefato `livedock-candidate-<version>`.

### 5.3 GitHub Actions

`.github/workflows/publish-release.yml` e
`.github/workflows/publish-ghcr.yml` são manuais, exigem `confirm=PUBLISH`,
ambiente protegido, manifesto `official-release`, assinatura Ed25519 válida,
certificado/homologação, commit ancestral de `develop`, tag oficial inexistente
e intake draft com SHA-256. Não compilam nem assinam o APK. Não foram ativados.

## 6. Ferramentas e dependências fixadas

`ci/tool-versions.env` fixa:

- Go 1.26.11 (linguagem `go 1.26.0`);
- JDK 17.0.13+11, Node 24.18.1, Python 3.12.7;
- Gradle 8.7 e checksum oficial `544c35d6...`;
- AGP 8.5.2, Kotlin 1.9.24, compileSdk 35, Build-Tools 35.0.0;
- MediaMTX 1.21.4 e hashes AMD64/ARM64;
- Gitleaks 8.30.1, govulncheck v1.1.4, actionlint 1.7.7, ShellCheck 0.10.0,
  Pillow 13.0.0.

`ci/critical-dependencies.json` registra as versões críticas e
`scripts/ci/check-tool-versions.sh` compara o JSON, `go.mod`, Gradle, wrapper e
workflows. O wrapper Gradle agora contém `distributionSha256Sum`. O Go 1.26.11
foi adotado porque o govulncheck com Go 1.26.3 encontrou 23 vulnerabilidades de
biblioteca padrão; com 1.26.11 o resultado foi `No vulnerabilities found`.

## 7. Artefatos de build

### 7.1 Server

Binários Linux estáticos, `CGO_ENABLED=0`, `-trimpath`, `-buildvcs=false`:

| Arquivo | Bytes | SHA-256 |
|---|---|---|
| `livedock-server-linux-amd64` | 15.061.154 | `aff95c09a44899d8b3bd6353adfb509eb753952e71212e448fa473001356fe83` |
| `livedock-server-linux-arm64` | 14.155.938 | `bd77c7b36ae49bfd39d130968b42d3d4957e623d79e0032cd3c8da1c27fb8274` |
| `livedock-verify-release-linux-amd64` | 3.477.666 | `67dc629cf6837d029fd6772c5929ae5afc5e29bf58d416583f1519f3046d5c88` |
| `livedock-verify-release-linux-arm64` | 3.276.962 | `6a05cae486c4f69c2edcd5b779475d8e264469dbffa453a1097c27b17d9f53a9` |
| `livedock-admin-linux-amd64` | 6.840.482 | `eb12fe2a4a8b6ca705115ba4fda932ccb40e3f61355607c9579f7b1332cea428` |
| `livedock-admin-linux-arm64` | 6.553.762 | `bc904affd9b570ad19f92d725dc7c5717451b1fd8c4c0bc317f1f44124f6d854` |

Cada bundle contém `bin/livedock-server`, `bin/mediamtx` 1.21.4, verifier,
admin, wrappers de instalação/update/rollback/uninstall, units, logrotate,
licenças, SBOM e `SHA256SUMS`. O tarball é determinístico (mtime 0, uid/gid 0,
ordem estável). O `SBOM.cdx.json` usa `SOURCE_DATE_EPOCH`.

| Bundle final | Bytes/SHA-256 |
|---|---|
| `livedock-bundle-amd64-0.1.0-alpha.2.tar.gz` | `8b571c304c7952ec88005c0f567fa2c6a2cb0290b10648859ddc3ad1be91bd5d` |
| `livedock-bundle-arm64-0.1.0-alpha.2.tar.gz` | `4094ff2605d52771f2397b15e7e23d93c787174e347460cccdfb36e14f5977b9` |

### 7.2 Android

| Item | Valor |
|---|---|
| Versão | `0.1.0-alpha.2` (versionCode 2) |
| Package release | `app.livedock.android` |
| Label release | `LiveDock` |
| Package debug | `app.livedock.android.debug` |
| Label debug | `LiveDock Dev` |
| APK release não assinado | 1.827.332 bytes |
| SHA-256 não assinado | `2757f12f05cfbbb7dd404d0b3508c7722a06fc5403ea8f2f47ef91554915e8df` |
| APK debug | 13.803.686 bytes |
| SHA-256 debug | `026b77b4885a80dfd4c0d49e9b0e35bfffd01a26baf9d16ccf9ac02b9cc13302` |
| SBOM SHA-256 | `a93cb08af967707f9b1fb6d820d611bc7c6d8955d9e62580f2cda1f5cc79a870` |
| Assinatura | ausente (correto para candidato) |
| SBOM | CycloneDX 1.5, 58 componentes |
| Metadados | commit, branch, versão, package, hash, `worktree_dirty=false` no build final |

O APK debug usa a chave debug e não é artefato de distribuição. O APK release
não assinado não pode atualizar o pacote oficial.

### 7.3 Docker

Foram construídas imagens locais AMD64 e ARM64 para `livedock-server` e
`livedock-mediamtx`, com `FROM scratch`, usuários 10001/10002, `read_only`,
`cap_drop: [ALL]`, `no-new-privileges`, limites e healthchecks. O Compose foi
validado com `docker compose config`. As imagens foram salvas como
`.docker.tar`, com hashes e image ids no manifesto. Nenhum push foi feito.

| Arquivo | SHA-256 |
|---|---|
| `livedock-server-...-amd64.docker.tar` | `16c5726c3413f119182ed3619f7a8fcd53e5ab8672e3aeeb647c4836ded05903` |
| `livedock-server-...-arm64.docker.tar` | `9ede609bacb051205d0fc7f88a8574f5ade98474329ee9b6024c870fa455d1cc` |
| `livedock-mediamtx-...-amd64.docker.tar` | `a4d46bbd81305724da625865b00f2f8f2ca8a08da4302998488c72642a8f34cc` |
| `livedock-mediamtx-...-arm64.docker.tar` | `0242d277194982b1063f645121d3e454e4516212f735758e8fd3264780c68e82` |

Image ids finais: server amd64 `sha256:2b316e...`, server arm64
`sha256:e2247d...`, mediamtx amd64 `sha256:830898...`, mediamtx arm64
`sha256:8968c1...`. Os valores completos estão em `docker-images.json` e no
manifesto.

## 8. Manifesto e promoção

O schema `livedock.release-manifest/v1` está documentado em
[RELEASE-MANIFEST.md](../development/RELEASE-MANIFEST.md). Estados:

```text
release-candidate -> signed-artifact -> homologated-artifact -> official-release
```

`create-manifest.py` gera o candidato não assinado. `promote-release.py` verifica
todos os hashes existentes e recusa:

- pular ou repetir estados;
- APK assinado idêntico ao não assinado;
- commit, package, versão, certificado ou hash divergente;
- registro de homologação com hash diferente do APK;
- publicação sem confirmação `OFFICIAL`.

Cada promoção registra o hash do manifesto anterior em `history`, remove a
assinatura obsoleta e regenera `SHA256SUMS`. O proprietário deve reassinar o
manifesto após a última promoção.

## 9. Autenticidade do Server

Mecanismo escolhido: assinatura Ed25519 destacada sobre os bytes exatos do
manifesto, envelope JSON com key id, fingerprint da chave pública, hash do
manifesto e assinatura base64. Verificação offline por binário Go estático,
sem rede e sem serviço externo.

- Chave pública: `deploy/trust/server-release-keys/<key-id>.pub`.
- Pin: `deploy/trust/server-release-key.sha256` (SHA-256 da chave Ed25519 bruta
  de 32 bytes).
- Revogação: `deploy/trust/revoked-keys.txt`.
- Instalação: `install-release.sh` verifica com a chave/pin do release set e
  copia o trust store para `/etc/livedock/trust/`; updates usam o trust store
  instalado e não confiam silenciosamente em uma chave nova.
- `native.sh` recusa install/upgrade sem `LIVEDOCK_RELEASE_VERIFIED=1`; o bypass
  `LIVEDOCK_ALLOW_UNSIGNED_BUNDLE=1` é exclusivo de desenvolvimento.
- Nenhuma chave oficial foi gerada. O trust store está vazio e uma instalação
  oficial falha fechada.

Alternativas avaliadas: Minisign, Sigstore/cosign keyless, OpenSSL `pkeyutl` e
GnuPG. A justificativa e a cerimônia futura estão em
[SERVER-ARTIFACT-AUTHENTICITY.md](../development/SERVER-ARTIFACT-AUTHENTICITY.md).

Testes executados com chaves descartáveis:

```text
scripts/release/test-server-signing.sh       PASS
scripts/release/test-promotion.sh            PASS
scripts/release/test-installer-verification.sh PASS
```

Cobrem assinatura válida, candidato sem assinatura, estado promovido sem
assinatura, artefato adulterado, manifesto adulterado, chave errada, chave
revogada, assinatura ausente, estado fora de ordem, registro de homologação
divergente e instalador em modo oficial recusando candidato/sem pin.

## 10. Assinatura Android e transferência

O fluxo manual está em [RELEASE-SIGNING.md](../development/RELEASE-SIGNING.md).
O pipeline gera o APK não assinado; o proprietário baixa, valida commit/versão/
checksum, assina com `sign-release.sh` (senhas interativas), verifica com
`verify-release.sh`, empacota com `package-release.sh`, promove o manifesto,
homologa e assina o manifesto do Server.

A transferência preparada usa um draft GitHub com tag de intake e um tarball
determinístico `livedock-release-set-<versão>.tar.gz`. O workflow oficial baixa
o tarball, confere o SHA-256 de intake, extrai, verifica a assinatura e os
artefatos e publica após aprovação do ambiente protegido. APKs não são
versionados no Git. O APK `0.1.0-alpha.2` não foi assinado nesta fase.

## 11. Investigação da autenticação administrativa

Prioridade alta, sem redefinir a senha.

| Verificação | Resultado |
|---|---|
| Banco usado pelo serviço | `/var/lib/livedock/livedock.db` |
| Integridade SQLite | `ok`; `foreign_key_check` sem linhas na base atual |
| Conta original | 1 usuário, papel `admin`, ativo, não desabilitado |
| Hash | Argon2id, `v=19`, `m=19456,t=2,p=1`, salt 16 bytes, chave 32 bytes |
| Comparação com backups | hash idêntico em todos os backups disponíveis desde 00:55 |
| `updated_at` da conta | `2026-11-26T00:05:13Z` (33 min após a criação) |
| Backup anterior a 00:05 | não disponível |
| Migração 07B/07C | hash preservado; `user_id` preservado |
| Administrador temporário da 07B | removido; não alterou o `user_id` original |
| Triggers/views/duplicatas | nenhum / nenhuma / nenhuma |
| Código de autenticação | inalterado entre 07B, 07C e 07E (somente imports) |
| Dependências de Argon2 | inalteradas |
| Logs | tentativas recentes retornaram 401 genérico; sem CSRF/rate-limit |
| Sessão/serviço | serviço único; nenhuma instância antiga em 8080 |

Conclusão: não há evidência de corrupção, regressão de código, conta desabilitada
ou alteração indevida demonstrável. O registro foi atualizado antes do backup
mais antigo disponível; o hash atual é válido e estável. A hipótese mais
consistente é divergência entre a senha armazenada e a senha informada (por
exemplo, alteração de senha em 00:05, normalização Unicode ou credencial
salva diferente no cliente). Não foi possível confirmar sem solicitar a senha,
o que foi proibido. **Nenhuma senha do administrador real foi solicitada,
impressa ou redefinida.** Os testes da ferramenta usaram um banco temporário e
credenciais descartáveis.

Foi adicionado `livedock-admin`, ferramenta local e interativa:

```bash
sudo /opt/livedock/current/bin/livedock-admin \
  -db /var/lib/livedock/livedock.db -username <admin> -verify
sudo /opt/livedock/current/bin/livedock-admin \
  -db /var/lib/livedock/livedock.db -username <admin> -reset
```

`-verify` imprime apenas `PASSWORD_MATCH=yes|no`. `-reset` exige digitar `RESET`,
lê a senha duas vezes sem eco e revoga as sessões web na mesma transação. O
teste em PTY confirmou `PASSWORD_MATCH`, reset e revogação de sessões; a senha
não apareceu quando o terminal desabilitou o eco antes da digitação. A
redefinição real depende de autorização do proprietário.

## 12. Correção do layout do login

O alerta era renderizado em `base.html` como irmão do cartão dentro de um
`main` flex. Em caso de erro, o cartão deixava de ficar centralizado e o alerta
aparecia à esquerda. A correção:

- remove o alerta genérico de `base.html` para `BodyClass=auth-page`;
- renderiza o alerta dentro de `.auth-card`, abaixo do subtítulo e acima do
  campo Usuário;
- adiciona `role="alert"` e `aria-live="assertive"`;
- usa `.auth-notice` com largura interna, `overflow-wrap`, `min-width: 0` e
  `overflow-x: hidden` no container;
- mantém a mensagem genérica “Usuário ou senha inválidos.”, sem revelar se o
  usuário existe;
- corrige também o formulário de setup.

Validação visual em 360, 390, 768, 1280 e 1920 px, com login normal, senha
inválida, usuário inválido e mensagens de validação. Em todos os casos o cartão
permaneceu centralizado, o alerta ficou dentro do cartão e não houve overflow
horizontal. Evidências:

- `docs/audits/assets/phase-07f-web-login.png`
- `docs/audits/assets/phase-07f-web-login-error.png`
- `docs/audits/assets/phase-07f-login-viewports-normal.png`
- `docs/audits/assets/phase-07f-login-viewports-error.png`

## 13. Correção dos ícones Android

O problema era o conteúdo essencial ocupar ~63 dp de 108 dp e chegar muito perto
da borda da máscara circular. A correção reduz o conteúdo para 52–53 dp e revê
todas as camadas:

| Recurso | Correção |
|---|---|
| Adaptive foreground | conteúdo 52–53 dp; raio máximo ~35,4 dp |
| Adaptive background | grafite `#0A0E11` preservado |
| `ic_launcher` legado | 70% de conteúdo, fundo arredondado |
| `ic_launcher_round` | novo, 60% de conteúdo em círculo grafite |
| mipmap mdpi–xxxhdpi | foreground, legado, round e monochrome regenerados |
| `mipmap-anydpi-v26` | adaptive icon com foreground e background |
| `mipmap-anydpi-v33` | camada monochrome para Android 13+ |
| Splash | conteúdo 53% e mesma margem de segurança |

Dimensões verificadas pelo audit:

```text
mdpi:    53.0 x 53.0 dp
hdpi:    53.3 x 53.3 dp
xhdpi:   52.5 x 52.5 dp
xxhdpi:  52.3 x 52.3 dp
xxxhdpi: 52.0 x 52.0 dp
splash:  dentro de 0.52-0.60 e do raio de 36 dp
```

O conteúdo está dentro da área segura de 66 × 66 dp e do círculo de 72 dp usado
pela máscara. Foram geradas prévias sanitizadas para máscara circular, quadrada
com cantos arredondados, squircle e quadrada:

- `phase-07f-icon-mask-circle.png`
- `phase-07f-icon-mask-rounded-square.png`
- `phase-07f-icon-mask-squircle.png`
- `phase-07f-icon-mask-square.png`

O launcher real do reference Android tablet (app drawer) mostrou três ícones: o oficial
`LiveDock` (`app.livedock.android`), o legado `LiveDock`
(`net.homepanellite.app`) e `LiveDock Dev` (`app.livedock.android.debug`). O
ícone novo não foi cortado pela máscara circular. O pacote de teste
`net.homepanellite.app.phase01c.test` também permanece instalado. Nenhum pacote
legado ou de teste foi desinstalado. O package debug foi instalado apenas para a
validação e removido depois; o oficial `0.1.0-alpha.1` permaneceu intacto.

Evidências:

- `docs/audits/assets/phase-07f-launcher-livedock-icons.png`
- `docs/audits/assets/phase-07f-launcher-livedock-dev.png`

## 14. Diferenciação e versionamento

- Release: `app.livedock.android`, label `LiveDock`, `0.1.0-alpha.2` / 2.
- Debug: `app.livedock.android.debug`, label `LiveDock Dev`,
  `0.1.0-alpha.2-debug` / 2, chave debug.
- O applicationId oficial e o sufixo `.debug` foram preservados.
- O `User-Agent` gerenciado foi atualizado para `0.1.0-alpha.2`.
- O APK oficial `0.1.0-alpha.1` não foi alterado.

## 15. Validação executada

| Verificação | Resultado |
|---|---|
| `go test ./...` | PASS |
| `go test -race ./...` | PASS |
| `go vet ./...` | PASS |
| `gofmt -l` | vazio |
| Testes JVM | 70 PASS, 0 falhas, 0 erros, 0 ignorados |
| Lint Android | 0 erros, 105 avisos |
| Build debug | PASS |
| Build release não assinado | PASS |
| Identidade/package/label | PASS (`LiveDock`, `LiveDock Dev`, v2) |
| Assinatura do release | ausente, como exigido |
| Ícones/safe zone | PASS em 5 densidades |
| Máscaras | prévias circular, rounded, squircle e quadrada |
| Launcher reference Android tablet | PASS; debug `LiveDock Dev` sem corte |
| Login Web | PASS em 360/390/768/1280/1920 |
| Tokens de cor | 18 mapeamentos, 20 pares WCAG AA |
| Gitleaks 8.30.1 | 0 achados; ~31,70 MB |
| govulncheck v1.1.4 / Go 1.26.11 | nenhuma vulnerabilidade |
| Inventário Android | 5 coordenadas fixadas |
| actionlint 1.7.7 | PASS |
| ShellCheck 0.10.0 | PASS, sem avisos |
| `git diff --check` | PASS |
| Assinatura Ed25519 descartável | PASS |
| Promoção de artefatos | PASS, inclusive recusas |
| Instalador verificado | PASS, inclusive recusas |
| Docker AMD64/ARM64 | 4 imagens locais; Compose válido |
| Runner Gitea | CI run 106 6/6 PASS; candidate 107 Docker bloqueado |
| Manifesto final | ver `20. Homologação final` |
| Verifier Linux ARM64/AMD64 | `VERIFIED=yes`, 36 arquivos, executado em containers Ubuntu 24.04 |
| Bundle ARM64 em Linux | `sha256sum -c` OK, MediaMTX `--validate-conf` OK, server `--version` OK |
| APK oficial preservado | SHA-256 `5ec04540...` confirmado |
| Runner Gitea | CI run 106 PASS; Docker do candidate bloqueado |

## 16. Riscos residuais e bloqueadores

1. O job Docker do candidate não executa no Runner porque o container de job
   não recebe o socket/daemon Docker; o conjunto manual usa Docker local.
2. A chave oficial Ed25519 do Server não existe; a autenticidade oficial e a
   instalação/atualização assinadas estão bloqueadas por design.
3. O APK `0.1.0-alpha.2` do Runner é não assinado e não foi homologado.
4. GitHub Actions, GHCR, tags, ambientes e releases não foram ativados.
5. A senha administrativa não foi confirmada nem redefinida; a recuperação
   depende de autorização do proprietário.
6. O splash do reference Android tablet não foi capturado com o ícone animado; as capturas
   mostraram apenas o fundo e a tela seguinte. A escala do asset foi validada
   pelo audit.
7. O ambiente de produção e o mecanismo de atualização pertencem à Fase 07G.
8. O APK oficial `0.1.0-alpha.1` e o certificado permanecem preservados. A
   verificação de desenvolvedor Google não é bloqueador do projeto; a
   distribuição direta de APK assinado é a decisão, com auditoria independente
   como gate anterior à publicação pública.

## 17. Rollback

- Código: `git revert 15929f0` (ou os commits de documentação) na branch
  temporária, sem tocar em `develop`, `main` ou `beta`.
- Artefatos: remover o diretório de candidate fora do Git; os artefatos oficiais
  em `artifacts/release/0.1.0-alpha.1/` não devem ser apagados.
- Trust store: nenhuma chave oficial foi instalada; não há rollback de chave.
- Servidor de desenvolvimento: nenhuma alteração de infraestrutura foi feita.
- Android: o APK oficial não foi alterado; o package debug foi desinstalado.
- GitHub/GHCR: nada foi publicado; não há tag/release/imagem a remover.

## 18. Execução final do candidato

O candidato final foi montado a partir do commit `7aecb49`, usando o APK e os
binários do Server produzidos pelo Gitea Runner (run 107) e imagens Docker
construídas localmente porque o daemon Docker não está disponível dentro do
container do Runner.

```text
release-manifest.json  state=release-candidate  commit=7aecb49  files=36
SHA-256 manifesto     f32fc0ce046e7f5e0df1838262f7b6d0dcf415507566e4b4dbb8f82187df70c7
SHA256SUMS            verificado integralmente (shasum -a 256 -c)
APK não assinado      2757f12f05cfbbb7dd404d0b3508c7722a06fc5403ea8f2f47ef91554915e8df
APK debug             362bfa2a856388178640371a72de181e4139138b8be9b8331632c5dafd1c2554
Server AMD64          aff95c09a44899d8b3bd6353adfb509eb753952e71212e448fa473001356fe83
Server ARM64          bd77c7b36ae49bfd39d130968b42d3d4957e623d79e0032cd3c8da1c27fb8274
Bundle AMD64          12c6262dd77ed73d11241ea29cf1d019f534b2f2b7a7e98764067f8cddc1dc20
Bundle ARM64          62f0f0558382286da7ac3f69527e9e3e460b2c74f1b68985c4cc1f513a3fa5a4
Docker server AMD64   5e565f80957f9f6c462cc79133380b3f62997d34a691c405054bfc6681f6e664
Docker server ARM64   62d1dc11b816e9378f0d96258ab6fb993bb52c380438bd9917aae8108a444e11
Docker mediamtx AMD64 a82170c32ca6381bfee4a1529b1331fdb783719a8bcdb5f8ed204bf50babb9f5
Docker mediamtx ARM64 768bfad62fbb98c0b54fb1825b477daf60b5b1e91eed328ebc5338f8b4137948
```

O APK não assinado do Runner é **byte-idêntico** ao build local
`2757f12f...`; o binário AMD64 do Server do Runner é idêntico ao binário
implantado no `livedock-dev` (`aff95c09...`). O APK debug do Runner tem hash
`362bfa2a...` e é não-distribuível.

O conjunto completo está em `artifacts/runner-candidate/`, fora do Git. A
verificação offline `livedock-verify-release` retornou `VERIFIED=yes`, estado
`release-candidate`, 36 arquivos e `SIGNED=false`. O manifesto não contém
assinatura Ed25519; a assinatura só é criada após as promoções e a homologação.

O candidate workflow run 107 não gerou o artefato final automaticamente porque
o job `docker` falhou (`docker daemon is unavailable`) e o `assemble` foi
ignorado. O conjunto acima foi montado com os artefatos oficiais do Runner e
Docker local; a limitação está registrada na seção 20.

## 19. Homologação final e execução real

### 19.1 Publicação da branch e PR

- Branch publicada: `agents/phase-07f-ci-cd`.
- PR: `https://github.com/your-org/livedock/pulls/3`.
- PR para `develop`; nenhum merge foi realizado.
- Commit final de código: `7aecb49`; commits posteriores são documentação.
- O push inicial foi recusado pela proteção de arquivos de workflow. Com
  autorização específica do proprietário, foi criada uma regra exata para a
  branch com prioridade 0, `protected_file_patterns=.gitattributes`,
  `unprotected_file_patterns=.gitea/workflows/**;.github/workflows/**`,
  `enable_force_push=false` e os demais parâmetros copiados da regra
  `agents/**`. A regra deve ser removida ao final da fase. As regras de
  `develop`, `main`, `beta` e das demais branches não foram alteradas.
- A API ignorou `priority` na criação; a prioridade 0 foi aplicada por PATCH
  específico. O push e o PR foram concluídos após essa exceção.

### 19.2 Gitea Runner

- Runner global `gitea-runner`, runner id 1, label `ubuntu-latest`.
- CI run 106 (`https://github.com/your-org/livedock/actions/runs/106`),
  commit `7aecb49`: **6/6 jobs PASS** em aproximadamente 13 min 23 s.
  - policy: 41 s;
  - go: 2 min 28 s;
  - android: 6 min 04 s;
  - web: 33 s;
  - security: 1 min 40 s;
  - compose: 4 s.
- O commit de documentação `f6b33fc` passou 6/6 jobs nos runs 108 (push) e 109
  (pull request), confirmando que o fechamento documental não introduziu
  regressão.
- Candidate run 107
  (`https://github.com/your-org/livedock/actions/runs/107`), commit
  `7aecb49`:
  - policy, server e android: PASS;
  - docker: **FAIL** (`docker daemon is unavailable`);
  - assemble: skipped.
- O Runner tem Docker CLI/Compose, mas o container de job não recebe o socket
  do daemon. Para habilitar o job Docker, o proprietário precisa ajustar a
  configuração global do `act_runner` (ação administrativa, não executada):
  montar `/var/run/docker.sock` como volume válido e configurar
  `container.docker_host: "automount"` (ou usar Docker-in-Docker com socket
  TCP), garantindo que o usuário do Runner acesse o socket. Alternativa:
  executar o job Docker em um runner com daemon disponível. Nenhuma dessas
  alterações foi feita.
- Os artefatos Android e Server do Runner foram baixados e preservados. O
  Android APK release não assinado é byte-idêntico ao build local
  `2757f12f...`; o binário Server AMD64 é byte-idêntico ao implantado
  (`aff95c09...`).
- O conjunto completo de 36 arquivos foi montado manualmente em
  `artifacts/runner-candidate/` com os artefatos do Runner e Docker local.
  SHA-256 do manifesto: `f32fc0ce046e7f5e0df1838262f7b6d0dcf415507566e4b4dbb8f82187df70c7`.

### 19.3 Assinatura e upload

- `scripts/release/sign-and-upload.sh` implementado e testado com JKS RSA 4096
  descartável, certificado/pin temporários, APK alpha.2 real e API Gitea mock.
- Resultado: assinatura v3, fingerprint esperado, promoção `signed-artifact`,
  upload de 6 assets, download e verificação SHA-256 de cada asset,
  `UPLOAD_VERIFIED=yes`; reutilização da mesma tag recusada.
- Nenhum Keystore oficial, backup ou password manager foi acessado. Nenhum APK foi
  assinado com a chave oficial.
- A tag de candidato é `candidate-v<versão>-<sha12>` e não conflita com a tag
  oficial futura `v<versão>`. A release Gitea é privada e marcada como
  candidata.
- Comando para o proprietário, após gerar o candidato no Runner:

```bash
scripts/release/sign-and-upload.sh \
  --candidate-dir artifacts/runner-candidate \
  --expected-commit 7aecb490982f9c9ed82b63707a3981f1984b5077
```

O script solicita o token Gitea `write:repository` e as senhas do Keystore no
terminal; não as grava. Para baixar diretamente do run, usar `--run-id 107
--version 0.1.0-alpha.2` quando o artefato final estiver disponível.

### 19.4 Bootstrap de confiança do Server

- Corrigido: a primeira instalação não confia mais na chave, no pin ou no
  manifest fornecidos pelo próprio release set.
- `install-release.sh` exige `--verifier`, `--trusted-key`, `--key-id` e
  `--key-pin` obtidos por canal independente; rejeita chave/pin/verifier dentro
  do release set.
- Updates usam `/etc/livedock/trust/`; rotação exige `--trusted-key`,
  `--key-id`, `--key-pin` e `--rotate-trust`.
- `version-order.sh` rejeita downgrade e versão igual; rollback é o caminho
  explícito por checkpoint.
- Testes descartáveis: substituição maliciosa da chave, substituição simultânea
  de manifest/assinatura/pin, binário adulterado, downgrade, chave errada,
  revogação, rotação e fail-closed: **PASS**.
- Nenhuma chave oficial Ed25519 foi gerada. O trust store oficial continua
  vazio.

### 19.5 Recuperação administrativa no `livedock-dev`

- Banco íntegro; conta original ativa e administradora.
- Backup consistente criado em
  `/var/backups/livedock/manual/<timestamp>/` (root:root 0700;
  DB/config/chave em 0600), com `PRAGMA integrity_check=ok` e SHA256SUMS
  verificado.
- `livedock-admin` disponível em `/opt/livedock/tools/livedock-admin` e
  `/opt/livedock/current/bin/livedock-admin`; SHA-256
  `eb12fe2a4a8b6ca705115ba4fda932ccb40e3f61355607c9579f7b1332cea428`.
- Nenhuma senha foi verificada ou redefinida automaticamente. O proprietário
  deve executar `-verify` e, se necessário, `-reset` manualmente, com o serviço
  parado, conforme `docs/administration/ADMIN-RECOVERY.md`.
- A redefinição revoga sessões Web do usuário; não revoga automaticamente
  dispositivos, Access Tokens, Refresh Tokens ou credenciais RTSP. Câmeras,
  permissões e outros usuários são preservados.

### 19.6 Implantação Web no `livedock-dev`

- Versão implantada: `0.1.0-alpha.2-07f.1`.
- Checkpoint de rollback: `checkpoint.BUISEYJi`.
- `livedock-server` e `mediamtx` ativos; `/healthz=200`; `/login=200`;
  `/monitor=303` para login; CSS estático `200`.
- SQLite `integrity_check=ok`; 1 usuário, 2 câmeras, 1 dispositivo, 4 streams e
  permissões preservados.
- HTTPS validado pelo hostname de desenvolvimento existente (reverse proxy): login `200`
  e tentativa inválida `401`; alerta dentro do cartão, `role="alert"` e mensagem
  genérica. reverse proxy, DNS, firewall e VPN não foram alterados.
- O hostname HTTPS ainda usa o nome legado do ambiente; a página e o Server são
  LiveDock. A migração do hostname reverse proxy não foi feita nesta fase.
- O upgrade inicial falhou por um bug de ativação de symlink (`mv` relativo);
  foi corrigido, o slot novo foi recriado e o upgrade final passou. Os
  checkpoints das tentativas falhas foram preservados.

### 19.7 Política de distribuição Android

- Decisão registrada: não registrar desenvolvedor Google, não pagar taxas, não
  usar Play Store e distribuir APK assinado diretamente.
- A verificação de desenvolvedor não é tratada como bloqueador obrigatório do
  projeto; dispositivos que a aplicam podem exigir o fluxo avançado do Android.
- A auditoria independente permanece o gate anterior à distribuição pública.
- Documentação corrigida em `ANDROID-DISTRIBUTION.md`, `SECURITY.md`,
  `AI-START.md`, `CURRENT-STATUS.md` e `ROADMAP.md`.

### 19.8 Riscos residuais

1. O job Docker do candidate não executa no Runner; é necessária ação
   administrativa no `act_runner` (socket/daemon). O conjunto manual usa Docker
   local e está claramente identificado.
2. A chave oficial Ed25519 do Server não existe; a autenticidade oficial e a
   instalação/atualização assinadas seguem bloqueadas por design.
3. O APK `0.1.0-alpha.2` do Runner é não assinado e não homologado; a assinatura
   manual e a homologação física são do proprietário.
4. A senha administrativa não foi verificada nem redefinida; a recuperação é
   manual e depende de autorização.
5. O hostname HTTPS/reverse proxy ainda é legado; não foi alterado.
6. GitHub Actions/GHCR não foram ativados; nenhuma release/tag/imagem oficial
   foi publicada.
7. O ambiente de produção e a Fase 07G não foram iniciados.
8. A regra de proteção específica da branch foi removida em 27/11/2026; as
   regras originais de `main`, `beta`, `develop` e as globais permanecem.

## 20. Conclusão

A Fase 07F está **homologada com a ressalva do Docker no Runner**. O CI real
passou 6/6 jobs; o candidate gerou Android e Server válidos; o Docker foi
construído localmente e o bloqueio do daemon no Runner foi documentado com a
configuração exata a ajustar. O bootstrap de confiança foi corrigido, o fluxo
`sign-and-upload` foi testado com chave descartável, as correções Web foram
implantadas no `livedock-dev`, a recuperação administrativa foi preparada e a
política de distribuição foi corrigida.

Aguardando assinaturas oficiais e homologação física do `0.1.0-alpha.2`.
Nenhum merge, release oficial, tag oficial, publicação GitHub/GHCR ou início da
Fase 07G foi realizado.

## 21. Encerramento definitivo

- O job Android do run 111 foi reexecutado isoladamente em 27/11/2026
  (`run_attempt=2`, job 245) e passou. O run 111 ficou **6/6 PASS** na segunda
  tentativa. A falha original foi um crash transitório do daemon Gradle
  (`hs_err_pid442.log`), sem falha de teste ou compilação; o run 110 no mesmo
  commit já havia passado 6/6.
- Foi implementado o perfil `native`: `candidate-native.yml`,
  `assemble-candidate.sh --profile native`, `create-manifest.py --profile` e
  `verify-server-release.sh --subset native`. O manifesto declara
  `distribution.profile`, `includes_server`, `includes_android` e
  `includes_docker`; o perfil nativo rejeita `docker/` e o perfil completo exige
  Docker, sem converter falha em sucesso.
- O conjunto nativo do Alpha.2 foi montado com o APK e os binários preservados
  do run 107: `artifacts/runner-candidate-native/`, 31 arquivos, commit
  `7aecb490982f9c9ed82b63707a3981f1984b5077`, APK
  `2757f12f05cfbbb7dd404d0b3508c7722a06fc5403ea8f2f47ef91554915e8df`,
  manifesto `32b0ae12a5dc01690ae2c04fbf3ee82c66e114be90cc1cd14e8fce4aba4c6417`.
  O APK não foi reconstruído nem alterado; o hash do manifesto mudou apenas
  porque o campo `distribution` foi adicionado.
- O socket Docker do host não foi liberado para containers de job e a
  configuração global do `act_runner` não foi alterada. A automação
  Docker/GHCR permanece pendência futura; o perfil nativo é o caminho
  prioritário.
- O procedimento definitivo de assinatura do Alpha.2 nativo e a cerimônia
  manual da chave Ed25519 do Server foram documentados. Nenhum Keystore,
  backup ou password manager foi acessado e nenhuma chave oficial foi gerada.
- `livedock-admin` foi confirmado no `livedock-dev` com hash
  `eb12fe2a4a8b6ca705115ba4fda932ccb40e3f61355607c9579f7b1332cea428`;
  nenhuma senha foi verificada ou redefinida.
- A exceção de proteção da branch foi removida; as regras originais
  permanecem. Nenhum merge, release, tag, publicação GitHub/GHCR, `main`,
  `beta`, novo Runner, ambiente de produção ou Fase 07G foi criado.

## 22. Assinatura com chave Ed25519 criptografada

A chave oficial Ed25519 foi gerada pelo mantenedor como PKCS#8 criptografado
com AES-256-CBC. O assinador anterior usava `x509.ParsePKCS8PrivateKey`
diretamente e não aceitava o bloco `ENCRYPTED PRIVATE KEY`.

Implementação:

- o bloco PEM `ENCRYPTED PRIVATE KEY` é detectado e a senha é solicitada
  interativamente com `golang.org/x/term.ReadPassword`, sem eco;
- a senha não é aceita por argumento, variável de ambiente ou arquivo, não é
  impressa e é zerada após o uso;
- a decriptação usa `github.com/youmark/pkcs8` (MIT, Go puro, PBES2/PBKDF2/
  AES-CBC); nenhuma primitiva criptográfica é implementada pelo LiveDock;
- a chave decriptada existe somente em memória e é zerada após a assinatura;
- o fingerprint raw de 32 bytes é comparado com o pin oficial **antes** da
  assinatura; senha errada, chave inválida ou pin divergente não produzem
  assinatura;
- o envelope JSON e o formato do manifesto permanecem inalterados;
- a assinatura é publicada por arquivo temporário e `rename` atômico;
- chaves PKCS#8 não criptografadas continuam aceitas para testes descartáveis.

Dependência: `github.com/youmark/pkcs8`
`v0.0.0-20240726163527-a2c0da244d78`, MIT. A chave pública e o pin oficiais
registrados no commit `4399243` não foram alterados.

Testes executados localmente com chaves descartáveis em diretórios temporários:

- chave AES-256-CBC gerada pelo OpenSSL, senha correta: assinatura e
  verificação do manifesto;
- senha incorreta: falha, sem arquivo de assinatura;
- chave não criptografada: assinatura e verificação;
- fingerprint divergente: falha antes da assinatura;
- ausência de chave decriptada em disco;
- testes Go unitários de parsing, pin e envelope;
- cross-build para Linux AMD64 e macOS ARM64;
- `SERVER_SIGNING_TEST`, `PROMOTION_TEST` e `INSTALLER_VERIFICATION_TEST`.

O comando manual do mantenedor passa a exigir o pin:

```bash
scripts/release/sign-server-release.sh \
  /path/to/release-set/release-manifest.json \
  "$HOME/livedock-signing/Server/livedock-server-release-2026.pem" \
  livedock-server-release-2026 \
  --key-pin deploy/trust/server-release-key.sha256
```

Nenhuma assinatura oficial foi executada nesta atividade e nenhum push foi
realizado.

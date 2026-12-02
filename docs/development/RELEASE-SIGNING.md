# Assinatura oficial do LiveDock APP

> **English summary.** This is the detailed maintainer procedure for the Android
> release signing. Contributors do not need these keys. The public release path
> is documented in [RELEASE-PIPELINE.md](RELEASE-PIPELINE.md) and
> [GITHUB-PUBLICATION.md](GITHUB-PUBLICATION.md). The `sign-and-upload.sh`
> helper is an optional Gitea-compatible homologation staging tool; it is not
> required for a GitHub Release. Never share the Keystore, passwords or backups
> with CI, containers, the Server or an AI agent.


Status: **chave oficial gerada e custodiada pelo mantenedor; certificado
público validado e fixado; APK oficial `0.1.0-alpha.1` assinado e homologado;
candidato `0.1.0-alpha.2` não assinado; conjunto nativo do CI preparado para
assinatura**. A assinatura é uma operação manual do
mantenedor em terminal independente. Nenhum agente, runner, serviço ou
automação recebe a chave privada. A Fase 07F não acessou o Keystore oficial, não
assinou o novo APK e não substituiu o artefato `0.1.0-alpha.1`.

Certificado público versionado:
[`docs/release/livedock-release-cert.pem`](../release/livedock-release-cert.pem).

Fingerprint SHA-256 oficial:
`ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b`.

## 1. Parâmetros aprovados

| Item | Valor |
|---|---|
| Arquivo | `livedock-release.jks` |
| Formato | JKS |
| Alias | `livedock-release` |
| Algoritmo | RSA |
| Tamanho | 4096 bits |
| Validade | aproximadamente 50 anos (`18250` dias) |
| Titularidade | pessoa física |
| Diretório externo | `$HOME/livedock-signing/` |
| Uso | somente APK release do applicationId `app.livedock.android` |

O diretório do Keystore fica fora do repositório. O script de assinatura recusa
um Keystore dentro do checkout Git. O `.gitignore` bloqueia `*.jks`,
`*.keystore`, `*.p12` e `*.key`, mas isso não substitui o controle de acesso.

## 2. Geração manual da chave

Procedimento já executado pelo mantenedor. Não gerar outra chave nem executar
estes comandos novamente sem uma fase de rotação aprovada. Eles permanecem
registrados para recuperação e auditoria.

Executar somente em terminal local da estação do mantenedor, sem compartilhar
a tela e sem registrar a sessão. Os comandos abaixo **não** devem ser executados
por um agente.

```bash
mkdir -p "$HOME/livedock-signing"
chmod 700 "$HOME/livedock-signing"
cd "$HOME/livedock-signing"

keytool -genkeypair -v \
  -storetype JKS \
  -keystore livedock-release.jks \
  -alias livedock-release \
  -keyalg RSA \
  -keysize 4096 \
  -validity 18250 \
  -dname "CN=LiveDock, O=<titular>, C=BR"

chmod 600 livedock-release.jks
```

- O `keytool` solicita a senha do Keystore e a senha da chave de forma
  interativa. Não use `-storepass`, `-keypass`, variáveis de ambiente, arquivos
  ou argumentos de linha de comando.
- Use senhas fortes e distintas para o Keystore e para a chave.
- O DN é público e aparece no certificado. `<titular>` deve ser o nome ou a
  identificação escolhida pelo mantenedor; não use dados sensíveis
  desnecessários.
- O Java 17 pode avisar que JKS é um formato mantenedor. O formato JKS foi
  aprovado para este projeto; não troque para PKCS12 sem uma decisão registrada,
  pois a troca altera o arquivo e o procedimento de recuperação.

Não gerar a chave em CI, runner, GitHub Actions, LiveDock Server,
em container efêmero ou em máquina compartilhada.

## 3. Verificação do Keystore

```bash
keytool -list -v \
  -keystore "$HOME/livedock-signing/livedock-release.jks" \
  -alias livedock-release
```

Conferir:

- tipo do Keystore `JKS`;
- alias `livedock-release`;
- algoritmo `RSA` e tamanho `4096`;
- validade compatível com aproximadamente 50 anos;
- DN do titular;
- fingerprint SHA-256.

Exportar o certificado público:

```bash
keytool -exportcert -rfc \
  -keystore "$HOME/livedock-signing/livedock-release.jks" \
  -alias livedock-release \
  -file "$HOME/livedock-signing/livedock-release-cert.pem"

keytool -printcert -file "$HOME/livedock-signing/livedock-release-cert.pem"
```

O `keytool` solicita a senha do Keystore. O certificado público não contém a
chave privada.

Certificado público oficial, já validado e versionado:

- arquivo: `docs/release/livedock-release-cert.pem`;
- SHA-256 do arquivo PEM:
  `5c67a3f015fce6adc8a93cb6277f562382e3f08b6e8d827d01d750c10ecca656`;
- algoritmo da chave: RSA 4096 bits;
- assinatura do certificado: `sha256WithRSAEncryption`;
- validade: 26/11/2026 a 13/11/2076;
- fingerprint SHA-256:
  `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b`.

O fingerprint normalizado está fixado em:

```text
docs/release/android-release-cert.sha256
```

Esse arquivo é público e obrigatório para `sign-release.sh`,
`verify-release.sh` e `package-release.sh`. O certificado contém apenas dados
públicos do titular; não contém chave privada.

O fingerprint não substitui a validação da assinatura pelo Android.

O certificado público e o pin continuam sendo a identidade do release oficial e
fazem parte das ferramentas de assinatura/verificação do projeto. O LiveDock
Server **não** usa esse certificado para autenticar uploads: ele confere apenas
estrutura, metadados e SHA-256. O instalador Android e o APP comparam a
identidade de assinatura com o aplicativo instalado. O Server nunca recebe a
chave privada, o Keystore, as senhas ou o backup; a chave continua sendo usada
somente na estação offline do mantenedor. Consulte
[Android updates](../architecture/ANDROID-UPDATES.md).

## 4. Backup independente e criptografado

Requisitos:

- dois backups independentes, em mídias separadas e locais fisicamente
  distintos;
- o arquivo de backup é cifrado com uma senha forte, diferente das senhas do
  Keystore;
- o checksum SHA-256 do arquivo cifrado e a localização das mídias ficam
  registrados no password manager, não no Git;
- o backup nunca é enviado ao serviço de homologação, GitHub, LiveDock Server, nuvem não
  criptografada ou chat.

Exemplo com `age` (a senha é solicitada interativamente):

```bash
umask 077
cd "$HOME/livedock-signing"
tar -czf - livedock-release.jks livedock-release-cert.pem \
  | age -p -o "livedock-release-backup-$(date +%Y%m%d).tar.gz.age"
shasum -a 256 livedock-release-backup-*.tar.gz.age
```

Alternativa com GnuPG:

```bash
umask 077
cd "$HOME/livedock-signing"
tar -czf - livedock-release.jks livedock-release-cert.pem \
  | gpg --symmetric --cipher-algo AES256 \
      --output "livedock-release-backup-$(date +%Y%m%d).tar.gz.gpg"
shasum -a 256 livedock-release-backup-*.tar.gz.gpg
```

Não apague o Keystore original após criar o backup. Copie o arquivo cifrado para
as duas mídias com ferramentas do sistema operacional e confira o checksum em
cada cópia.

## 5. Teste de recuperação

O teste de recuperação é obrigatório antes de publicar a primeira release:

1. Escolher uma estação separada ou um diretório temporário que não seja o
   checkout Git.
2. Descriptografar uma das cópias de backup.
3. Comparar o SHA-256 do arquivo `.jks` recuperado com o valor registrado no
   password manager.
4. Executar `keytool -list -v` e conferir alias, algoritmo, tamanho, validade e
   fingerprint SHA-256.
5. Exportar o certificado e comparar o fingerprint com o certificado original.
6. Opcionalmente, assinar um APK de teste local e executar
   `apksigner verify --verbose --print-certs`; o certificado deve ser o mesmo.
7. Apagar os arquivos temporários decifrados e confirmar que o backup original
   permanece intacto.

O teste não deve publicar o APK, copiar a chave para o repositório nem deixar o
Keystore em `Downloads`, área de trabalho sincronizada ou pasta compartilhada.

## 6. password manager

Registrar no password manager, em itens separados e com acesso restrito:

- senha do Keystore;
- senha da chave;
- senha dos backups cifrados;
- fingerprint SHA-256 do certificado;
- caminho do Keystore na estação e localização das duas mídias de backup;
- data do último teste de recuperação.

Nunca enviar essas senhas pelo chat, por issue, por commit, por log ou por
variável persistente. O OpenCode e qualquer agente não recebem acesso ao
password manager nesta fase.

## 6.1 Primeiro APK oficial homologado

| Item | Valor |
|---|---|
| Arquivo | `artifacts/release/0.1.0-alpha.1/livedock-app-0.1.0-alpha.1-release.apk` |
| Tamanho | 1.858.498 bytes |
| SHA-256 | `5ec0454005c20c25c6f748c85072afdb11c3dd30e6e79b37d1214d9eae9fd87d` |
| Assinatura | APK Signature Scheme v3 |
| Certificado | `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b` |
| Package / versão | `app.livedock.android` / `0.1.0-alpha.1` (versionCode 1) |
| Instalação | byte-idêntica ao artefato no reference Android tablet |
| Homologação | concluída com ressalvas, registrada no checklist H01–H24 |

O APK instalado e o artefato assinado têm o mesmo SHA-256. Nenhum APK diferente
foi homologado.

## 6.2 Candidato `0.1.0-alpha.2`

A correção do ícone Android exige um novo APK. O artefato oficial anterior
permanece intocado.

> A Alpha.3A (27/11/2026) compilou internamente `0.1.0-alpha.3` (versionCode 3)
> para desenvolvimento, sem assinatura e sem autorização de release. Esse build
> não substitui o candidato `0.1.0-alpha.2` descrito abaixo e não deve ser
> assinado ou publicado nesta etapa.

| Item | Valor |
|---|---|
| Versão | `0.1.0-alpha.2` (versionCode 2) |
| Package release | `app.livedock.android` |
| Package debug | `app.livedock.android.debug` |
| Label debug | `LiveDock Dev` |
| APK release | `<release-set>/android/livedock-app-<version>-release.apk` |
| Estado | **não assinado; aguardando assinatura manual** |
| APK não assinado | produzido pelo workflow de candidato; não versionado no Git |
| SHA-256 não assinado | registrado nos metadados e no manifesto do candidato |
| Commit de origem | o commit revisado do candidato |
| Conjunto nativo | produzido por `candidate-native.yml`; não versionado no Git |
| Manifesto | `release-manifest.json` do conjunto candidato, perfil `native` |

O checksum e o commit exatos devem ser copiados do manifesto e dos metadados do
candidato aprovado. O perfil nativo contém Server e Android, não contém
`docker/` e é verificado com `--subset native`. Não assine um APK cujo commit,
versão, package ou checksum não tenham sido revisados.

## 6.3 Transferência controlada

O APK assinado e o conjunto de release não entram no Git. O fluxo preparado:

1. o mantenedor baixa o candidato do CI;
2. confere commit, versão, `release-manifest.json` e `SHA256SUMS`;
3. assina localmente e executa `verify-release.sh` e `package-release.sh`;
4. copia APK assinado, metadados e SBOM para o release set;
5. promove o manifesto para `signed-artifact`, homologa e promove para
   `homologated-artifact`;
6. assina o manifesto com Ed25519;
7. cria um **draft** GitHub com tag de intake e envia o tarball determinístico
   `livedock-release-set-<versão>.tar.gz`;
8. executa o workflow de publicação após aprovação do ambiente protegido.

O workflow de publicação não compila nem assina o APK; ele valida o hash, o
certificado, a homologação e a assinatura Ed25519 e publica o artefato
homologado. Consulte [RELEASE-PIPELINE.md](RELEASE-PIPELINE.md).

## 7. Assinatura local do APK

O Gradle produz um release **não assinado**. A ausência do Keystore, do
fingerprint oficial ou de uma assinatura válida interrompe o fluxo; nunca há
fallback para a chave debug. O fingerprint já está em
`docs/release/android-release-cert.sha256` e é obrigatório em todas as etapas.

```bash
# 1. Build release não assinado
OFFLINE=1 scripts/build/build-apk.sh release

# 2. Assinatura manual; apksigner solicita as senhas no terminal
scripts/release/sign-release.sh \
  artifacts/livedock-app-0.1.0-alpha.1-release-unsigned.apk \
  artifacts/livedock-app-0.1.0-alpha.1-release.apk

# 3. Verificação, SBOM, metadados e SHA256SUMS
scripts/release/package-release.sh \
  artifacts/livedock-app-0.1.0-alpha.1-release.apk
```

O script de assinatura:

- recusa Keystore dentro do repositório;
- recusa um APK que já tenha assinatura, inclusive a debug;
- executa `zipalign -p 4`;
- chama `apksigner sign` sem `--ks-pass` e sem `--key-pass`;
- verifica a assinatura e rejeita o certificado debug conhecido;
- exige o fingerprint oficial e compara com `LIVEDOCK_EXPECTED_CERT_SHA256` ou
  `docs/release/android-release-cert.sha256`; em caso de divergência, remove o
  APK recém-assinado e falha;
- não publica nada.

O script de empacotamento:

- **exige** o fingerprint esperado no arquivo público ou em
  `LIVEDOCK_EXPECTED_CERT_SHA256`; sem pin, recusa gerar o pacote oficial;
- verifica assinatura v2 ou v3;
- confere applicationId `app.livedock.android`, `versionName`, `versionCode`,
  label `LiveDock`, activity inicial e ausência de `debuggable`;
- rejeita o certificado debug e qualquer certificado diferente do fingerprint
  esperado;
- confere que o certificado público versionado corresponde ao pin, é RSA 4096
  bits e está dentro da validade;
- confere `zipalign -p 4` no APK assinado;
- gera `SBOM.cdx.json` a partir das dependências resolvidas de
  `releaseRuntimeClasspath`;
- gera `<apk>.metadata.json` com hash, tamanho, identidade, commit e fingerprint;
- gera `SHA256SUMS`.

Os artefatos ficam em `artifacts/`, que é ignorado pelo Git. Não versione APK,
Keystore, senha, certificado privado ou arquivo de assinatura.

## 7.1 Comandos exatos da primeira assinatura

O APK não assinado atual tem SHA-256
`7a4ee82b32511fa3c194959af5bf19fed57523fbed1363ad3b56a9d1aef8b210`. Se
qualquer alteração de código Android ocorrer antes da assinatura, regenerar o
artefato e atualizar o checksum.

```bash
# 1. Assinar; o apksigner solicita as senhas no terminal.
scripts/release/sign-release.sh \
  artifacts/livedock-app-0.1.0-alpha.1-release-unsigned.apk \
  artifacts/livedock-app-0.1.0-alpha.1-release.apk

# 2. Verificar assinatura, package, versão, zipalign, certificado e pin.
scripts/release/verify-release.sh \
  artifacts/livedock-app-0.1.0-alpha.1-release.apk

# 3. Confirmar o certificado público e o fingerprint.
openssl x509 -in docs/release/livedock-release-cert.pem \
  -noout -fingerprint -sha256
$ANDROID_HOME/build-tools/35.0.0/apksigner verify --print-certs \
  artifacts/livedock-app-0.1.0-alpha.1-release.apk

# 4. Empacotar SBOM, metadados e SHA256SUMS.
scripts/release/package-release.sh \
  artifacts/livedock-app-0.1.0-alpha.1-release.apk

# 5. Conferir os checksums no diretório de release.
cd artifacts/release/0.1.0-alpha.1
shasum -a 256 -c SHA256SUMS   # macOS
# sha256sum -c SHA256SUMS      # Linux
```

Não executar a assinatura em CI, runner, container compartilhado ou pelo
OpenCode. O script não aceita senhas em argumentos e não as registra.

## 7.2 Comandos exatos do candidato `0.1.0-alpha.2`

Executar somente na estação do mantenedor. Use o candidato aprovado e confirme
o hash nos metadados antes de assinar.

```bash
# 1. Confirmar o hash e os metadados do não assinado.
shasum -a 256 \
  <candidate-dir>/android/livedock-app-<version>-release-unsigned.apk

# 2. Assinar; o apksigner solicita as senhas no terminal.
scripts/release/sign-release.sh \
  <candidate-dir>/android/livedock-app-<version>-release-unsigned.apk \
  <release-set>/android/livedock-app-<version>-release.apk

# 3. Verificar package, versão, v2/v3, zipalign, certificado e pin.
scripts/release/verify-release.sh \
  <release-set>/android/livedock-app-<version>-release.apk

# 4. Gerar SBOM, metadados e SHA256SUMS do assinado.
scripts/release/package-release.sh \
  <release-set>/android/livedock-app-<version>-release.apk

# 5. Conferir o certificado e o fingerprint.
openssl x509 -in docs/release/livedock-release-cert.pem \
  -noout -fingerprint -sha256
$ANDROID_HOME/build-tools/35.0.0/apksigner verify --print-certs \
  <release-set>/android/livedock-app-<version>-release.apk

# 6. Conferir os checksums.
cd <release-set>/android
shasum -a 256 -c SHA256SUMS
```

Não execute esses comandos em CI, runner, container compartilhado ou pelo
OpenCode. O script não aceita senhas em argumentos e não as registra.

## 7.3 Assinatura e upload automatizado

`scripts/release/sign-and-upload.sh` é o fluxo definitivo na estação do
mantenedor. Ele baixa ou recebe o candidato do runner de CI, valida o
manifesto e o APK, pede confirmação explícita, assina localmente, empacota,
promove o manifesto para `signed-artifact` e envia o APK assinado e metadados
para uma release **privada de homologação** em um serviço Gitea-compatível (opcional). A publicação pública usa GitHub Releases, conforme [GITHUB-PUBLICATION.md](GITHUB-PUBLICATION.md).

```bash
# Candidato baixado manualmente do artifact do CI.
scripts/release/sign-and-upload.sh \
  --candidate-dir /caminho/do/livedock-candidate-0.1.0-alpha.2 \
  --expected-commit <commit-do-candidato>

# Ou baixar pelo run id do CI (requer --version).
scripts/release/sign-and-upload.sh \
  --run-id <run-id> --version 0.1.0-alpha.2 \
  --expected-commit <commit-do-candidato>

# Opcional: fixar o versionCode esperado além do valor do manifesto.
scripts/release/sign-and-upload.sh \
  --candidate-dir /caminho/do/candidato \
  --expected-commit <commit-do-candidato> \
  --version-code 4
```

O script:

- exige `release-manifest.json` em estado `release-candidate`, commit, versão,
  package e checksums conferidos;
- exige que o APK seja `app.livedock.android`, label `LiveDock`, o
  `versionName` do manifesto, o `versionCode` do manifesto (ou
  `--version-code` explícito) e **não assinado**;
- pede confirmação digitada `SIGN`;
- chama `sign-release.sh` (apksigner solicita as senhas no terminal);
- verifica fingerprint, v2/v3, zipalign, SBOM, metadados e SHA-256;
- promove para `signed-artifact` e remove qualquer assinatura de manifesto
  obsoleta;
- cria uma release privada Gitea-compatível com tag `candidate-v<versão>-<sha12>`, título
  `[CANDIDATO NÃO OFICIAL]`, `prerelease=true`, corpo de homologação e nunca
  sobrescreve tag/asset existente;
- envia APK, metadados, SBOM, manifesto, `SHA256SUMS` e `CANDIDATE-README.txt`;
- baixa cada asset enviado e compara o SHA-256 com o local.

O token do serviço de homologação é solicitado interativamente ou lido de `GITEA_TOKEN_FILE` /
`GITEA_TOKEN`; nunca é aceito como argumento, nunca é gravado no Git e é usado
em um arquivo `curl` temporário `0600` removido no encerramento. O escopo mínimo
é `write:repository`; não use token administrativo.

Tag oficial futura no GitHub: `v<versão>`. Tag de candidato: `candidate-v<versão>-<sha12>`;
não há conflito. Uma release de homologação não é uma release oficial.

Teste executado na Fase 07F: JKS RSA 4096 descartável, certificado e pin
temporários, APK alpha.2 real, `--skip-upload` e upload contra uma API
Gitea-compatível mock local. Resultado: assinatura v3, promoção `signed-artifact`, upload de 6
assets e `UPLOAD_VERIFIED=yes`; a tentativa de reutilizar a mesma tag foi
recusada. Nenhum Keystore oficial foi acessado.

### 7.3.1 Procedimento do mantenedor — Alpha.2 nativo (exemplo interno)

Pré-requisitos na estação do mantenedor:

- Keystore oficial em `$HOME/livedock-signing/livedock-release.jks`;
- Android SDK com `build-tools/35.0.0` (`aapt` e `apksigner`);
- conjunto nativo aprovado em `<candidate-dir>`;
- token do serviço de homologação com escopo mínimo `write:repository` (sem `admin`, sem `user`).

Variáveis de ambiente **não sensíveis** (podem ser exportadas no terminal):

```bash
export GITEA_URL="https://gitea.example.com"
export GITEA_REPO="your-org/livedock"
export ANDROID_HOME="$HOME/Library/Android/sdk"
export PATH="$ANDROID_HOME/build-tools/35.0.0:$PATH"
```

O token **não** deve ser exportado como valor em variável. Use o prompt
interativo do script ou um arquivo `0600` fora do repositório:

```bash
umask 077
printf '%s\n' '<token-write-repository>' > "$HOME/.config/livedock/gitea-token"
chmod 600 "$HOME/.config/livedock/gitea-token"
export GITEA_TOKEN_FILE="$HOME/.config/livedock/gitea-token"
```

Verificação independente antes de assinar:

```bash
cd /caminho/para/livedock
scripts/release/verify-server-release.sh \
  --manifest <candidate-dir>/release-manifest.json \
  --root <candidate-dir> \
  --allow-unsigned \
  --require-state release-candidate \
  --subset native

jq '{version,commit,distribution,android:{application_id:.android.application_id,version_name:.android.version_name,version_code:.android.version_code,unsigned_apk_sha256:.android.unsigned_apk_sha256}}' \
  <candidate-dir>/release-manifest.json

shasum -a 256 \
  <candidate-dir>/android/livedock-app-0.1.0-alpha.2-release-unsigned.apk
```

Valores esperados:

```text
versão            0.1.0-alpha.2
versionCode       2
applicationId     app.livedock.android
commit            <commit>
APK SHA-256       <apk-sha256>
manifesto nativo  <manifest-sha256>
certificado       ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b
tag               candidate-v0.1.0-alpha.2-<sha12>
```

Assinatura e upload (o script pede confirmação `SIGN` e as senhas do Keystore
no terminal):

```bash
scripts/release/sign-and-upload.sh \
  --candidate-dir <candidate-dir> \
  --expected-commit <commit>
```

O script valida o perfil `native`, assina com o Keystore oficial, verifica o
fingerprint fixado, promove o manifesto para `signed-artifact`, cria a release
**privada de homologação** `candidate-v<version>-<sha12>` e envia APK,
metadados, SBOM, manifesto, `SHA256SUMS` e `CANDIDATE-README.txt`. Cada asset é
baixado novamente e comparado por SHA-256 (`UPLOAD_VERIFIED=yes`). A tag oficial
futura `v0.1.0-alpha.2` não é criada.

Confirme `source.repository` no manifesto. Se ele contiver um nome de
repositório privado ou de pré-publicação, regenere o manifesto com
`GITHUB_REPOSITORY`/`--repository` e verifique novamente antes de assinar. Não
publique um manifesto que exponha um repositório privado.

Não execute este procedimento em CI, runner, container compartilhado ou pelo
OpenCode. Nesta atividade, nenhum Keystore oficial, backup ou password manager foi
acessado e nenhum APK foi assinado.

## 8. Verificação independente

```bash
scripts/release/verify-release.sh \
  --expected-cert "$(cat docs/release/android-release-cert.sha256)" \
  artifacts/release/0.1.0-alpha.1/livedock-app-0.1.0-alpha.1-release.apk

apksigner verify --verbose --print-certs \
  artifacts/release/0.1.0-alpha.1/livedock-app-0.1.0-alpha.1-release.apk
sha256sum -c SHA256SUMS     # Linux
shasum -a 256 -c SHA256SUMS # macOS
```

Conferir package, `versionName`, `versionCode`, certificado e SHA-256. A saída
`EXPECTED_CERT_MATCH=yes` comprova que a assinatura usa o certificado fixado,
não apenas que ela não é debug. Publicar o fingerprint do certificado e os
checksums junto do APK somente após autorização de release.

## 9. Rotação e perda da chave

- A chave de release não deve ser rotacionada sem uma fase aprovada. Uma nova
  chave muda a identidade de atualização do Android.
- A perda definitiva da chave impede atualizações in-place do mesmo pacote; a
  recuperação exigiria um novo applicationId e uma migração explícita.
- Comprometer a chave exige revogação da confiança, comunicação aos usuários e
  um plano de nova identidade. Não gere uma segunda chave silenciosamente.
- O certificado público pode ser mantido no repositório após validação humana;
  a chave privada nunca.

A assinatura Android autentica somente o APK. Binários do Server, bundles e
imagens GHCR precisam de autenticação criptográfica própria, conforme
[CI-CD-STRATEGY.md](CI-CD-STRATEGY.md). O fluxo de publicação e a preservação do
SHA-256 homologado também estão nessa estratégia.

Consulte também [build Android](BUILD-ANDROID.md),
[distribuição Android](ANDROID-DISTRIBUTION.md) e o
[relatório da Fase 07E](../audits/PHASE-07E-ANDROID-IDENTITY.md).

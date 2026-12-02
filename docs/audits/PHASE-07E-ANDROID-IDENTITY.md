# Fase 07E — Identidade Android e assinatura de release

**Data:** 26/11/2026
**Branch:** `agents/phase-07e-android-release-identity`
**Base:** `develop` `f4ab95e` (merge do PR #1 da Fase 07D)
**Status:** **FASE 07E — CERTIFICADO OFICIAL VALIDADO, PIPELINE PREPARADO,
AGUARDANDO ASSINATURA MANUAL DO APK**

## 1. Escopo

A Fase 07E consolidou a identidade definitiva do LiveDock Android, adotou os
identificadores LiveDock de armazenamento e criptografia, separou o build debug
do pacote oficial e preparou o pipeline manual de assinatura. A revisão
complementar verificou a persistência da autenticação gerenciada e corrigiu o
cache MAIN/SUB, a versão do User-Agent e o tratamento de falhas recuperáveis.
O proprietário gerou manualmente o Keystore oficial e o certificado público foi
validado e fixado. Esta atividade não gerou nem acessou a chave privada, não
assinou o APK, não instalou o APP e não publicou nada.

Fora do escopo executado: gerar o Keystore oficial, acessar o password manager,
alterar o Server instalado, desinstalar o APP antigo, publicar APK, criar
`main`/`beta`, modificar infraestrutura, implementar atualização automática e
iniciar a Fase 07F.

## 2. Preflight Git

| Item | Resultado |
|---|---|
| Checkout | `$HOME/src/livedock` |
| Remote `origin` | `your-org/livedock` |
| Branch inicial | `develop` |
| HEAD inicial | `f4ab95e` (merge do PR #1) |
| Commit `d5dcc50` | presente na ancestralidade |
| Working tree inicial | limpo |
| `main` / `beta` | locais e remotas ausentes |
| Stashes / tags | nenhum / nenhuma |
| Branch criada | `agents/phase-07e-android-release-identity` |

O remote antigo, o repositório CamDeck, as proteções de branch, o Server
instalado e o tablet não foram alterados.

## 3. Identidade adotada

| Item | Valor |
|---|---|
| ApplicationId | `app.livedock.android` |
| Namespace | `app.livedock.android` |
| Nome visível | `LiveDock` |
| versionName | `0.1.0-alpha.1` |
| versionCode | `1` |
| minSdk / targetSdk / compileSdk | 31 / 34 / 35 |
| Kotlin / AGP / Gradle | 1.9.24 / 8.5.2 / 8.7 |
| Media3 | 1.8.0 |
| Debug package | `app.livedock.android.debug` |
| Debug versionName | `0.1.0-alpha.1-debug` |
| Debug signing | certificado Android Debug `88fe1128...` |
| Release Gradle | minificada, `isShrinkResources`, **não assinada** |
| Release oficial | chave `livedock-release` do proprietário; certificado fixado; APK v3 assinado e homologado |

O versionCode menor é intencional: o novo applicationId é um aplicativo Android
diferente, sem distribuição oficial anterior. Não existe atualização in-place a
partir de `net.homepanellite.app`.

## 4. Alterações de código

- Sources Kotlin movidos de `android/app/src/*/java/net/homepanellite/app/` para
  `android/app/src/*/java/app/livedock/android/`.
- Package declarations, imports, runner de instrumentação, imports de testes e
  referências internas atualizados para `app.livedock.android`.
- `namespace`, `applicationId`, `testInstrumentationRunner`, `versionCode` e
  `versionName` atualizados em `android/app/build.gradle.kts`.
- Build debug recebeu `applicationIdSuffix = ".debug"` e
  `versionNameSuffix = "-debug"`.
- O build release perdeu `signingConfig = signingConfigs.getByName("debug")`.
  Não há fallback para a chave debug.
- Nenhuma regra ProGuard/R8 específica foi necessária para o rename; o build
  release minificado concluiu.
- O Manifest não possuía FileProvider próprio. A authority gerada pelo
  AndroidX Startup passou a ser `app.livedock.android.androidx-startup`.
- `ManagedRepository` recebeu interfaces de API e storage injetáveis, relógio
  para testes e passou a usar `ManagedAuthPolicy`.
- O cache gerenciado passou a persistir `main` e `sub`; o `User-Agent` gerenciado
  foi corrigido para `0.1.0-alpha.1`.
- `MainActivity` e `MultiActivity` deixaram de encerrar a reprodução em falhas
  recuperáveis (`token_expired`, `rate_limited`, `https_required`).
- O pipeline de assinatura passou a exigir fingerprint esperado para o pacote
  oficial.
- Nenhuma permissão, activity exportada, intent, protocolo do Server, regra de
  Privacy Mode, `FLAG_SECURE`, autenticação de transporte ou recuperação de
  stream foi alterada.

## 5. Identificadores de armazenamento e criptografia

| Uso | Antes | Depois |
|---|---|---|
| Banco Standalone | `camdeck_standalone.db` | `livedock_standalone.db` |
| Preferências manuais | `homepanel` | `livedock` |
| Preferência legada | `homepanel_credentials` | `livedock_credentials` |
| Credenciais por origem | `homepanel_credentials_by_source_v1` | `livedock_credentials_by_source_v1` |
| Alias por origem | `homepanel_rtsp_credentials_by_source_v1` | `livedock_rtsp_credentials_by_source_v1` |
| Catálogo Standalone | `camdeck_standalone_catalog_v1` | `livedock_standalone_catalog_v1` |
| Sessão gerenciada | `camdeck_managed_v1` | `livedock_managed_v1` |
| Seleção gerenciada | `camdeck_managed_selection_v1` | `livedock_managed_selection_v1` |
| Alias gerenciado | `camdeck_managed_v1` | `livedock_managed_v1` |
| AAD Standalone | `camdeck:standalone:*` | `livedock:standalone:*` |
| AAD gerenciado | `camdeck:managed:*` | `livedock:managed:*` |
| Hash de origem | `camdeck:standalone:rtsp:v1` | `livedock:standalone:rtsp:v1` |

A busca no código Android ativo por `net.homepanellite.app`, `homepanel` e
`camdeck` não retornou identificadores. Os valores legados remanescentes no
repositório pertencem a documentação histórica, ao Server (AAD legado
`camdeck:v1:source:`), à sanitização de logs, à limpeza de snapshots Web, às
ferramentas de migração do Server e à evidência de fases anteriores.

Não foi implementada migração entre packages. O novo aplicativo não tenta acessar
o banco, as preferências ou as chaves do pacote antigo. Consequências
documentadas:

- novo login no LiveDock Server e novo registro de dispositivo;
- novo cadastro de câmeras Standalone;
- registro antigo do dispositivo permanece no Server até revogação pelo
  proprietário;
- pacote antigo não é desinstalado nem tem os dados apagados por esta fase.

## 6. Assinatura e distribuição

Parâmetros oficiais confirmados:

| Item | Valor |
|---|---|
| Keystore | `livedock-release.jks` |
| Formato | JKS |
| Alias | `livedock-release` |
| Algoritmo / tamanho | RSA / 4096 bits |
| Validade | 18250 dias (aproximadamente 50 anos) |
| Titularidade | pessoa física |
| Diretório | `$HOME/livedock-signing/` |
| Estado da chave | gerada manualmente pelo proprietário; não acessada por esta atividade |

### 6.0 Certificado público oficial

| Item | Valor |
|---|---|
| Arquivo versionado | `docs/release/livedock-release-cert.pem` |
| SHA-256 do PEM | `5c67a3f015fce6adc8a93cb6277f562382e3f08b6e8d827d01d750c10ecca656` |
| Fingerprint SHA-256 | `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b` |
| Algoritmo da chave | RSA 4096 bits |
| Assinatura do certificado | `sha256WithRSAEncryption` |
| Validade | 26/11/2026 a 13/11/2076 |
| Pin versionado | `docs/release/android-release-cert.sha256` |
| Material privado no PEM | nenhum; um único `BEGIN CERTIFICATE` |

O fingerprint foi conferido com `openssl x509 -fingerprint -sha256` e coincide
exatamente com o valor fornecido pelo proprietário. O PEM foi copiado e teve
somente os fins de linha normalizados para LF; o conteúdo X.509 e o fingerprint
não mudaram. O certificado contém dados
públicos do titular (C, ST, L, O, OU e CN); não contém chave privada. O diretório
privado não foi listado. Nenhum arquivo privado foi copiado, inspecionado ou
alterado; somente `certificate.pem` foi lido diretamente e copiado.

Ressalva operacional: um teste negativo de `sign-release.sh` foi executado e o
script encontrou o Keystore padrão, solicitou a senha e abortou porque a entrada
interativa não estava disponível. Nenhuma senha foi fornecida, nenhuma chave foi
carregada, copiada ou alterada e nenhum APK foi criado. O teste não foi repetido.

Scripts adicionados:

- `scripts/release/sign-release.sh`: recusa Keystore dentro do repositório,
  recusa APK já assinado, executa `zipalign -p 4`, chama `apksigner sign` sem
  `--ks-pass`/`--key-pass`, verifica o resultado, rejeita o certificado debug e
  remove o APK recém-assinado se o fingerprint divergir do esperado;
- `scripts/release/verify-release.sh`: exige fingerprint oficial; confere o
  certificado público versionado, RSA 4096, validade e `zipalign -p 4`; verifica
  assinatura v2/v3, certificado, package, versionName, versionCode, label,
  activity inicial e ausência de `debuggable`; rejeita o certificado debug e
  qualquer fingerprint divergente; só emite `EXPECTED_CERT_MATCH=yes` no match;
- `scripts/release/package-release.sh`: **exige** fingerprint esperado
  (`docs/release/android-release-cert.sha256` ou
  `LIVEDOCK_EXPECTED_CERT_SHA256`) antes de gerar um pacote oficial; gera SBOM
  CycloneDX, metadados do artefato e `SHA256SUMS`;
- `scripts/release/generate-metadata.py`: converte o relatório de dependências
  `releaseRuntimeClasspath` em 58 componentes Maven no SBOM e grava o metadata
  com hash, tamanho, identidade, commit e fingerprint.

Procedimentos documentados em
[RELEASE-SIGNING.md](../development/RELEASE-SIGNING.md): geração interativa,
verificação do Keystore, exportação do certificado, fingerprint SHA-256, dois
backups criptografados independentes, teste de recuperação e password manager.

A política de distribuição está em
[ANDROID-DISTRIBUTION.md](../development/ANDROID-DISTRIBUTION.md): GitHub
Releases como canal planejado, ADB, fontes desconhecidas, limitações do fluxo
avançado do Android, requisitos de atualização consentida futura via Server e
decisão de não realizar verificação de desenvolvedor Google. Nenhum APK ou
release foi publicado.

## 6.1 Persistência da autenticação gerenciada

A revisão complementar verificou o comportamento no código, nos testes JVM e na
instrumentação do store real executada no package debug. Manter conectado é o
padrão.

| Requisito | Evidência |
|---|---|
| Restauração após fechar o APP | `ManagedRepository.loadSession`/`cachedSnapshot`; teste `restoresPersistedSessionAndCachedCatalog`; store reaberto na instrumentação executada no debug |
| Persistência após reinício do Android | SharedPreferences com `commit` e Keystore não exportável; a instrumentação no debug cria uma nova instância do store; reinício físico do APK oficial executado |
| Renovação automática de Access/Refresh | margem de 90 s e rotação persistida; testes `refreshesAccessAndPersistsRotatedRefreshToken` e `retriesCatalogOnceAfterTokenExpired` |
| Reconexão após Server/Wi-Fi/VPN temporariamente indisponíveis | `syncOrCached` devolve catálogo cifrado; teste `offlineSyncUsesCacheWithoutClearingSession`; falha física de rede não executada |
| Ausência de logout indevido | `ManagedAuthPolicy` trata `token_expired`, `rate_limited` e `https_required` como recuperáveis; testes de Server temporário e rate limit; playback não é encerrado nesses casos |
| Preservação do catálogo e da seleção | seleção em `livedock_managed_selection_v1`; teste `selectionSurvivesRepositoryRecreation`; cache agora serializa `main`/`sub`; comparação completa validada na instrumentação do debug |
| Desconexão voluntária | `disconnect` chama o Server quando possível e sempre limpa sessão, catálogo e seleção; teste `voluntaryDisconnectClearsLocalStateEvenWhenServerIsOffline` |
| Revogação administrativa | `device_revoked` limpa sessão, catálogo e seleção; teste `administrativeRevocationClearsSessionCatalogAndSelection` |
| Tokens cifrados | `ManagedSessionStore` usa AES-GCM e alias `livedock_managed_v1`; a instrumentação verifica que tokens e senhas não aparecem em claro nas preferências |
| Senha da conta não armazenada | a senha só é parâmetro de `ManagedApi.register`; `ManagedSession` não possui campo de senha; testes de conexão e da instrumentação |
| Fingerprint oficial esperado | `sign-release.sh`, `verify-release.sh` e `package-release.sh` exigem pin; `verify` confere certificado público, RSA 4096, validade e zipalign; `sign` remove saída divergente |

Validação negativa do pipeline, sem usar a chave privada oficial:

- `package-release.sh` sem pin falhou antes de criar o pacote;
- `package-release.sh` com pin oficial e APK debug foi rejeitado pelo
  certificado debug;
- `verify-release.sh --expected-cert` com fingerprint divergente falhou antes
  de qualquer assinatura;
- `verify-release.sh` com o fingerprint oficial e o APK não assinado falhou na
  validação de assinatura;
- `zipalign -c -p 4` passou nos APKs local e não assinado;
- o APK oficial assinado passou em `EXPECTED_CERT_MATCH=yes`, v3, package,
  versão, label, `zipalign` e ausência de `debuggable`.

Deficiências comprovadas e corrigidas:

1. O catálogo em cache omitia `main` e `sub`; após reiniciar, a grade voltava ao
   caminho primário (MAIN) em vez de usar SUB. A serialização e a leitura foram
   corrigidas e cobertas pela instrumentação executada no debug.
2. O `User-Agent` gerenciado ainda anunciava `0.1.0-alpha.2`; foi corrigido para
   `0.1.0-alpha.1`.
3. `MainActivity` e `MultiActivity` encerravam a reprodução em qualquer
   `ManagedAuthException`, inclusive `rate_limited` e `https_required`. Agora
   usam `ManagedAuthPolicy` e mantêm a sessão/reprodução em falhas recuperáveis.
4. O pipeline só rejeitava o certificado debug. Agora há pin obrigatório para o
   pacote oficial e comparação explícita no `verify` e no `sign`.

Os testes JVM novos são 13: 11 de `ManagedRepository` e 2 de
`ManagedAuthPolicy`. A instrumentação `ManagedSessionInstrumentation` foi
executada no package debug separado, sem instrumentar o APK oficial:
`result=PASS`, `managedSessionPersistence=PASS`, `managedKeySecurityLevel=1`.
Reinício físico do Android, force-stop e reabertura foram executados no APK
oficial. Wi-Fi/VPN diretos continuaram bloqueados porque o tablet não tinha rede
ativa.

## 6.2 APK oficial assinado e homologação física

O proprietário assinou manualmente o APK. O artefato oficial foi validado e
instalado no reference Android tablet para a homologação.

| Item | Resultado |
|---|---|
| Arquivo | `artifacts/release/0.1.0-alpha.1/livedock-app-0.1.0-alpha.1-release.apk` |
| Tamanho | 1.858.498 bytes |
| SHA-256 | `5ec0454005c20c25c6f748c85072afdb11c3dd30e6e79b37d1214d9eae9fd87d` |
| Assinatura | APK Signature Scheme v3; v1/v2/v4 ausentes |
| Certificado | `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b` |
| `EXPECTED_CERT_MATCH` | `yes` |
| Package / versão | `app.livedock.android` / `0.1.0-alpha.1` (versionCode 1) |
| `debuggable` | ausente |
| SBOM | CycloneDX 1.5, 58 componentes |
| Metadados | hash, tamanho, identidade, commit `fa81d1b`, assinatura e fingerprint |
| `SHA256SUMS` | APK, SBOM e metadados verificados |
| APK instalado | byte-idêntico ao artefato (`5ec04540...`) |
| App legado | `net.homepanellite.app` preservado |

A homologação física completa foi executada conforme
[PHASE-07E-HOMOLOGATION-CHECKLIST.md](../android/PHASE-07E-HOMOLOGATION-CHECKLIST.md).
Resumo:

- login gerenciado HTTPS, catálogo de 2 câmeras, persistência após force-stop e
  reinício do Android: PASS;
- renovação de Access Token e rotação de Refresh Token: PASS, com expiração
  forçada apenas no dispositivo de teste;
- parada/reinício do Server: catálogo anterior preservado e ressincronização sem
  logout: PASS;
- revogação administrativa e desconexão voluntária: PASS;
- H.264 MAIN individual e grade SUB: PASS;
- H.265 SUB 704x480 na grade e H.265 MAIN 4K maximizado: PASS com ressalva de
  carga; H.265 individual teve uma primeira tentativa estagnada;
- áudio MAIN AAC na grade, mute e retorno ao SUB, exclusividade de áudio e
  liberação de leitores MAIN: PASS;
- `ManagedSessionInstrumentation` no package debug: `result=PASS`, com
  ciphertext, MAIN/SUB e seleção preservados;
- FLAG_SECURE: `screencap` vazio na tela gerenciada; player protegido no código;
- Standalone permaneceu vazio/isolado enquanto o gerenciado exibia câmeras.

Ressalvas da homologação:

- o tablet não tinha rede Wi-Fi/VPN ativa; o fluxo gerenciado usou `adb reverse` e
  túnel HTTPS reversível para o servidor de desenvolvimento, não uma conexão
  direta LAN/VPN;
- a configuração temporária de `LIVEDOCK_PUBLIC_RTSP_BASE` foi restaurada e os
  túneis removidos;
- após queda do túnel RTSP, o fallback de grade permaneceu em MAIN em vez de
  voltar automaticamente ao SUB; os players recuperaram a reprodução sem logout;
- H.265 individual e áudio individual permanecem parciais;
- splash e portrait/landscape não foram revalidados de forma conclusiva nesta
  execução;
- H.264/H.265 em grade e MAIN foram executados com o APK oficial; a
  instrumentação de storage foi executada apenas no build debug separado.

Contas, dispositivos, sessões e credenciais de teste foram removidos. O
`livedock-dev` foi restaurado à configuração anterior.

## 6.3 Estratégia de CI/CD

Criado [CI-CD-STRATEGY.md](../development/CI-CD-STRATEGY.md), documentando:

- Gitea como fonte oficial e Gitea Runner para testes/builds;
- APK release não assinado no pipeline;
- assinatura exclusivamente na estação do proprietário;
- transferência controlada do APK assinado e homologado;
- GitHub Actions apenas para validação e publicação;
- publicação de APK, binários AMD64/ARM64, SBOM, checksums e imagens GHCR;
- canais Stable/Beta e atualização de `livedock` via GitHub Releases;
- autenticação criptográfica independente para artefatos do Server;
- rastreabilidade commit → versão → APK → assinatura → homologação → release.

Nenhum workflow, runner, release, imagem ou ambiente de produção foi criado.

## 7. Validação executada

### 7.1 Android

Com JDK 17.0.21.1, Android SDK Platform 35 e Build-Tools 35.0.0:

```bash
cd android
./gradlew --offline :app:testDebugUnitTest :app:lintDebug \
  :app:assembleDebugAndroidTest
OFFLINE=1 scripts/build/build-apk.sh release
```

| Item | Resultado |
|---|---|
| Testes JVM | 70 executados, 70 aprovados, 0 falhas, 0 erros, 0 ignorados |
| Testes gerenciados novos | 13 (11 repositório + 2 política de autenticação) |
| Instrumentação do store gerenciado | executada no package debug: `result=PASS` |
| Lint | 0 erros, 105 avisos |
| Build debug | sucesso |
| Build release não assinado | sucesso |
| Debug package | `app.livedock.android.debug` |
| Debug versionName | `0.1.0-alpha.1-debug` |
| Debug assinatura | Android Debug `88fe1128...` |
| Release package | `app.livedock.android` |
| Release versionName / versionCode | `0.1.0-alpha.1` / 1 |
| Release label | `LiveDock` |
| Release launcher | `app.livedock.android.CameraListActivity` |
| Release não assinada | assinatura ausente, como esperado |
| Release `debuggable` | ausente |
| Release authority gerada | `app.livedock.android.androidx-startup` |

Os 105 avisos de lint são os avisos de internacionalização, tamanho de texto e
dependências já registrados nas fases anteriores; não houve erro novo de
manifesto, pacote ou assinatura.

O APK oficial assinado também foi validado no dispositivo: `adb install`
preservou o app legado, o `base.apk` extraído tem o mesmo SHA-256 do artefato e a
assinatura v3 foi aceita pelo Android 12/API 31.

### 7.2 Artefatos

| Artefato | Bytes | SHA-256 |
|---|---:|---|
| `livedock-app-0.1.0-alpha.1-release-unsigned.apk` | 1.815.427 | `7a4ee82b32511fa3c194959af5bf19fed57523fbed1363ad3b56a9d1aef8b210` |
| `livedock-app-0.1.0-alpha.1-release.apk` (oficial) | 1.858.498 | `5ec0454005c20c25c6f748c85072afdb11c3dd30e6e79b37d1214d9eae9fd87d` |

O APK debug é local, assinado pela chave debug e não é artefato de distribuição;
o hash não é registrado como release.

O APK release não assinado foi conferido nesta atividade: o SHA-256 coincide
exatamente com o valor informado. Nenhuma alteração desta etapa afetou o APK,
portanto ele não foi regenerado. O artefato está em `artifacts/`, ignorado pelo
Git. O SBOM de teste do artefato não assinado foi gerado com 58 componentes; o
pacote oficial será regenerado após a assinatura. Nenhum APK, Keystore, senha ou
chave privada foi versionado.

### 7.3 Outros componentes

```bash
go test ./...
python3 scripts/audit/check-color-tokens.py
git diff --check
```

| Verificação | Resultado |
|---|---|
| `go test ./...` | aprovado |
| Tokens de cor | 18 mapeamentos sincronizados |
| Contraste WCAG | 20 pares AA aprovados |
| `git diff --check` | aprovado |
| Gitleaks v8.30.1 | 0 achados; executado via `go run`, sem instalação global |
| Revisão manual de segredos nos arquivos alterados | sem chave, senha, token ou keystore |
| Certificado público | fingerprint, RSA 4096, validade e PEM conferidos |
| Pin do certificado | confere com o fingerprint fornecido |
| Pipeline sem pin | rejeitado |
| Pipeline com pin divergente | rejeitado |
| Pipeline com APK debug | rejeitado |
| Pipeline com APK não assinado | rejeitado |
| `zipalign -c -p 4` | aprovado nos APKs local e não assinado |
| APK oficial assinado | v3 verificado, pin oficial e APK instalado byte-idêntico |

O Gitleaks escaneou aproximadamente 20,62 MB da árvore em 3,6 s e reportou
`no leaks found`. Arquivos acima de 5 MB foram ignorados pelo limite de tamanho,
incluindo os APKs, o DEX agregado e o `mapping.txt` do R8; esses artefatos são
gerados localmente, estão no `.gitignore` e foram revisados quanto à presença
acidental no Git. Nenhuma ferramenta global foi instalada.

## 8. Compatibilidade com o Server

- Rotas, campos JSON, cabeçalho `X-LiveDock-API-Version`, permissões, tokens,
  revogação e caminhos `livedock-<id>` não foram alterados.
- O Server não usa o applicationId Android para autorizar o dispositivo; o
  registro usa usuário, senha e nome do dispositivo.
- O novo pacote precisa de novo registro. O dispositivo antigo pode permanecer
  autorizado até o proprietário revogá-lo em `/devices`.
- Nenhuma migração de sessão gerenciada, token ou credencial RTSP entre packages
  foi implementada.
- O Server instalado não foi reiniciado, modificado ou acessado para escrita.
- O APP antigo e o novo podem coexistir no mesmo tablet, pois têm
  applicationIds distintos.

## 9. Segurança e preservação

Preservados sem alteração funcional:

- Privacy Mode e `FLAG_SECURE` nas telas protegidas;
- proteção de credenciais com AES-GCM e Android Keystore;
- autenticação HTTPS e validação de certificado no modo gerenciado;
- isolamento entre Standalone e Gerenciado;
- catálogo gerenciado, autorização de dispositivos, MAIN/SUB, áudio, revogação
  e recuperação de streams;
- sessão e catálogo gerenciados cifrados com AES-GCM no Keystore; a senha da
  conta não é persistida;
- renovação e rotação de tokens persistidas, cache offline e recuperação após
  reabertura do processo;
- falhas recuperáveis não apagam a sessão nem encerram a reprodução;
- ausência de telemetria, anúncios, GMS ou Firebase;
- `allowBackup=false` e exclusões de backup/transferência.

Riscos e ressalvas:

- o APK oficial foi assinado e homologado com ressalvas; a publicação ainda não
  foi autorizada;
- o certificado público versionado contém os dados públicos do titular (nome e
  cidade); não contém material privado;
- o novo pacote não foi homologado em dispositivo;
- a instrumentação do store gerenciado foi executada apenas no build debug separado;
- reinício físico do Android, perda real de Wi-Fi/VPN e reabertura do APP no
  tablet continuam sem teste de dispositivo;
- a migração de dados do pacote antigo não existe;
- a verificação de desenvolvedor Android não foi realizada e pode limitar a
  instalação direta em dispositivos certificados;
- a distribuição pública ainda exige revisão de links, créditos e histórico do
  repositório.

## 10. Rollback

1. Antes do merge: descartar a branch
   `agents/phase-07e-android-release-identity`; `develop` permanece em `f4ab95e`.
2. Após o merge, antes de publicar: reverter o commit da fase em uma branch de
   correção. Nenhum dado de usuário ou chave oficial depende desta branch.
3. A instalação antiga `net.homepanellite.app` permanece intacta e utilizável.
4. O novo pacote pode ser desinstalado sem afetar o pacote antigo.
5. Depois de uma release oficial, a reversão exige a mesma chave de assinatura.

## 11. Estado final

- Identidade Android consolidada em `app.livedock.android`.
- Armazenamento e criptografia Android com identidade LiveDock.
- Persistência gerenciada revisada: sessão, tokens, catálogo MAIN/SUB e seleção
  preservados; falhas temporárias não fazem logout; revogação e desconexão
  limpam o estado local.
- Release Gradle não assinada, sem fallback debug.
- Certificado público oficial validado e versionado; fingerprint
  `ce48ca35...` fixado.
- Pipeline de assinatura, verificação, fingerprint fixado, SBOM e checksums
  preparado; fingerprint oficial obrigatório.
- Ambientes `livedock-dev` e `livedock` formalizados; produção não implantada.
- Documentação de distribuição independente e atualização futura preparada.
- APK oficial assinado, instalado byte-idêntico e homologado com ressalvas;
  aguardando merge em `develop`.
- Checklist físico H01–H24 executado em
  [PHASE-07E-HOMOLOGATION-CHECKLIST.md](../android/PHASE-07E-HOMOLOGATION-CHECKLIST.md).
- Branch publicada e PR aberto para `develop`; nenhum merge, release ou
  publicação de APK/GitHub/GHCR.

## 12. Commits locais

| Commit | Conteúdo |
|---|---|
| `8ee530d` | Código Android, identidade LiveDock, storage, scripts de release e build |
| `a922bed` | Documentação da Fase 07E, assinatura, distribuição e registros |
| `c0fdd6a` | Persistência gerenciada, testes de sessão, cache MAIN/SUB e pin do certificado |
| `60b06b6` | Evidências da sessão gerenciada, pin do certificado e documentação |
| `06f96a0` | Nota de fingerprint fixado nos READMEs |
| `3fa0d4d` | Certificado público, fingerprint oficial, verificação RSA/zipalign e pin obrigatório |
| `29e6a1b` | Evidências do certificado, pipeline negativo, checklist físico e ambientes |
| `1d652de` | A homologação do APK oficial, resultados físicos e estratégia de CI/CD |

A branch `agents/phase-07e-android-release-identity` foi publicada e o PR #2 foi
aberto para `develop` em `your-org/livedock`:
https://github.com/your-org/livedock/pulls/2. O SHA remoto acompanha o
HEAD da branch e pode ser conferido no PR; o PR está aberto e mergeable, sem
merge. Não houve release, publicação de APK no GitHub ou criação de
`main`/`beta`.

**Status:** FASE 07E — APK OFICIAL ASSINADO E HOMOLOGADO COM RESSALVAS,
AGUARDANDO MERGE EM DEVELOP.

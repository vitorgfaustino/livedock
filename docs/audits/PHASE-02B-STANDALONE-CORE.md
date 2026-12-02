# Fase 02B — Cadastro persistente e reprodução Standalone essencial

**FASE 02B — APROVADA E INTEGRADA EM DEVELOP.**

25/11/2026

> Atualização: integrada em `develop` pelo PR #7, commit de merge `d05bd05`,
> antes do início da Fase 03.

## Aprovação

O proprietário aprovou a Fase 02B para integração em `develop`, com base no
HEAD aprovado `aa446b77fe94cc657549e272168db830d1c8dc71` e nos commits
`0b48413` (implementação) e `aa446b7` (documentação). A publicação foi
autorizada exclusivamente para a branch `agents/phase-02b-standalone-core`,
com Pull Request para `develop` e merge humano.

A aprovação registra:

- cadastro, edição, exclusão e reprodução de câmeras implementados;
- 50 testes JVM aprovados;
- 12 cenários de instrumentação aprovados — 8 do catálogo e 4 de regressão
  da Fase 01C;
- zero erros de lint e 73 avisos;
- release-test de 1.676.101 bytes, SHA-256 `0e0b495d...`;
- APK instalado e homologado no reference Android tablet;
- catálogo vazio e pronto para utilização real;
- segurança e isolamento de credenciais preservados;
- nenhuma dependência nova;
- próxima etapa: Fase 03 — MediaMTX Gateway.

A automação de testes usou credenciais sintéticas e registrou o texto digitado
no log do `adbd`. Essa ocorrência é uma limitação do harness ADB, não do
aplicativo, e permanece documentada. Nenhuma credencial real foi usada em
comandos ADB. Nenhum teste, build ou benchmark foi repetido neste encerramento.

## 1. Encerramento e estado

A Fase 02B entrega o cadastro básico persistente de câmeras RTSP e a seleção
dessas câmeras para o player individual e para a grade existente. A
implementação reutiliza o SQLite v1, o Android Keystore e o motor Media3
homologado nas fases anteriores. Não houve nova dependência, migração de
esquema, alteração de `applicationId`, `namespace`, versão ou assinatura.

| Item | Evidência |
|---|---|
| Base | `origin/develop` em `0ba83af`, merge do PR #6 da Fase 02A. |
| Branch | `agents/phase-02b-standalone-core`, criada com `--no-track` em `origin/develop`. |
| Commit de implementação | `0b48413` — `feat(android): add persistent camera registration and grid selection`. |
| Commit documental aprovado | `aa446b7` — `docs(phase-02b): record standalone core delivery and validation`. |
| Aprovação | Aprovada pelo proprietário em 25/11/2026; branch autorizada para publicação e PR em `develop`. |
| APK instalado | `net.homepanellite.app`, `0.1.0-alpha.2` (versionCode 2), release-test assinado com a chave debug. |

O encerramento executou testes JVM, lint, build debug, release-test,
instrumentação Android isolada e homologação funcional no reference Android tablet. A
instalação foi in-place, preservando o sandbox e o `firstInstallTime` do
aplicativo principal.

## 2. Funcionalidades entregues

- Tela principal com lista de câmeras cadastradas, logo atual preservada,
  estado vazio e contagem de selecionadas.
- Cadastro com nome, URL RTSP, usuário opcional e senha opcional.
- Edição de nome e endpoint, com estados explícitos **Manter**, **Substituir**
  e **Remover** para a credencial.
- Exclusão com diálogo de confirmação; a exclusão em cascata do esquema remove
  origens e referências de painel.
- Abertura individual de uma câmera com o player existente.
- Seleção de 1, 2, 3, 4 ou 6 câmeras por checkbox e abertura da grade existente.
- Persistência da seleção básica da grade no painel `Grade` do catálogo, sem
  painéis personalizados ou rotação.
- Maximização e restauração, watchdog independente por slot, reconexão e
  liberação dos players ao sair, herdados do motor da Fase 01E.
- Reprodução somente após ação explícita; cadastrar uma câmera não abre conexão.

A Fase 02B gerencia uma origem por câmera. Mainstream/substream avançado,
painéis adicionais, rotação, grupos, ONVIF, Android TV, M3U, Privacy Mode
completo, redesenho visual e CamDeck Server permanecem no backlog.

## 3. Persistência e integração com a Fase 02A

O esquema `camdeck_standalone.db` permanece na versão 1. Foram adicionados
métodos no repositório existente:

- `createCameraWithSource` grava câmera e primeira origem na mesma transação.
- `updateCameraRegistration` altera o nome e, opcionalmente, endpoint e
  credencial na mesma transação. Manter a credencial não abre o Keystore.
- `gridSelection` e `saveGridSelection` usam `panels` e `panel_items` com o
  nome fixo `Grade`. A seleção é persistida ao marcar/desmarcar câmeras e ao
  abrir a grade.
- A remoção de câmera continua usando as chaves estrangeiras e a cascata já
  existentes.

Não há tabela, coluna, versão de banco ou alias novo. Câmeras, origens e
seleção são lidas fora da thread de interface. Nenhuma operação do repositório
inicia conexão RTSP.

## 4. Segurança

| Controle | Resultado |
|---|---|
| Endpoint e credencial | Cifrados com AES-256-GCM e chave do alias `camdeck_standalone_catalog_v1`. Nenhum texto claro no SQLite. |
| Isolamento | Credencial vinculada ao UUID da origem e ao endpoint canônico completo. Sem fallback global ou compartilhamento entre câmeras. |
| Alteração de endpoint | A credencial da origem é removida na mesma transação. A interface bloqueia **Manter** e exige **Substituir** ou **Remover**. |
| Edição de nome | Não abre o Keystore e não altera endpoint nem credencial. |
| Senha na interface | Campo `textPassword`, nunca preenchido com o valor armazenado. |
| Tela de edição | `FLAG_SECURE` confirmado por `dumpsys window` (`SECURE`). Campos com `saveEnabled=false` não persistem segredos no estado da Activity. |
| RTSPS | Rejeitado no cadastro com mensagem explícita. Nenhum downgrade para RTSP é aplicado. |
| Transporte | O catálogo força RTSP sobre TCP no player; a preferência legada `tcp` não é aplicada às câmeras do catálogo. |
| Logs | Nenhuma URL, usuário ou senha nas mensagens do app. Ver a ressalva sobre o log do `adbd` na seção 8. |
| Exclusão | Confirmação explícita e cascata conforme a Fase 02A. |

O endpoint completo é exibido apenas na tela de edição, protegida por
`FLAG_SECURE`, porque o usuário precisa alterá-lo. A senha armazenada não é
exibida em nenhum momento.

## 5. Player e grade

- `MainActivity` preserva o motor de reprodução, watchdog, backoff, estatísticas
  e liberação da Fase 01E. No modo catálogo, resolve a origem, oculta os campos
  manuais e mostra uma barra com nome, status, reconectar, parar e voltar.
- `MultiActivity` preserva os slots de 1/2/3/4/6, o player independente, a
  maximização/restauração, o watchdog e a liberação de slots ocultos. No modo
  catálogo, recebe apenas os UUIDs selecionados, resolve as origens e exibe o
  nome da câmera no overlay.
- A grade inicia 700 ms entre players, como na implementação anterior.
- Câmeras fora da seleção não são resolvidas nem recebem player.
- O motor existente não foi reconstruído; buffers, watchdog e políticas de
  reconexão não foram alterados.

## 6. Testes JVM

Comando, a partir de `android/`:

```bash
./gradlew --offline :app:testDebugUnitTest
```

**PASS: 50 testes, 0 falhas, 0 erros, 0 ignorados.** Os 39 testes anteriores
foram preservados e 11 casos novos cobrem validação de formulário, canonicalização
de endpoint, rejeição de userinfo e RTSPS, modos de credencial, exigência de
usuário e mapeamento dos layouts aceitos pela grade.

| Suíte | Casos |
|---|---:|
| `RtspUrlTest` | 9 |
| `RtspSecurityTest` | 10 |
| `PlaybackRecoveryTest` | 11 |
| `MultiGridLayoutTest` | 3 |
| `StandaloneModelTest` | 6 |
| `CameraFormPolicyTest` (nova) | 11 |

## 7. Instrumentação Android

A suíte foi executada em uma cópia descartável com `applicationIdSuffix =
".phase02b"`, sem tocar no aplicativo principal. O pacote isolado foi instalado,
validado e removido.

```bash
adb shell am instrument -w -e suite standalone \
  net.homepanellite.app.phase02b.test/net.homepanellite.app.CredentialInstrumentation
adb shell am instrument -w \
  net.homepanellite.app.phase02b.test/net.homepanellite.app.CredentialInstrumentation
```

| Caso | Resultado |
|---|---|
| `registrationAndReopen` | PASS. Cadastro atômico, leitura após reabertura, seleção de grade e colunas cifradas. |
| `editKeepsOrRevokesCredential` | PASS. Nome preserva a credencial; endpoint novo a revoga; substituição e remoção funcionam. |
| `deleteAndGridSelection` | PASS. Duas credenciais no mesmo endpoint, cascata, 5 layouts recusado, duplicata recusada e limpeza do painel. |
| Cinco casos da Fase 02A | PASS. Modelo, painéis, isolamento, escrita atômica, esquema e legado. |
| Regressão da Fase 01C | PASS. Isolamento legado, persistência/IV, troca de registro e chave ausente. |

Resultado do runner: `passed=8`, `result=PASS`. A regressão 01C retornou
`result=PASS`. `securityLevel=1` refere-se à chave temporária do runner, não à
chave do aplicativo principal.

## 8. Homologação no reference Android tablet

Dispositivo de referência: reference Android tablet (`reference Android tablet`, revisão de referência),
Android 12/API 31. Origens sintéticas: H.264 Main 8 bits, 640x360, 6 FPS,
sem áudio, RTP sobre TCP, Basic auth, loopback USB por `adb reverse`. Nenhuma
câmera, IP privado, SSID ou credencial de produção foi usada.

| Cenário | Resultado |
|---|---|
| Cadastro de câmera | PASS. Duas câmeras com credenciais distintas. |
| Persistência após fechar e reabrir | PASS. `force-stop` e reabertura mantiveram câmeras e seleção. |
| Edição de nome | PASS. Credencial preservada; reprodução continuou com Basic. |
| Edição de endpoint | PASS. A credencial foi removida, a lista exibiu "Sem credencial" e a tentativa anônima recebeu 401 sem fallback. |
| Substituição de credencial | PASS. Player voltou a autenticar e reproduzir. |
| Remoção de credencial | PASS. Interface e banco passaram a indicar ausência de credencial. |
| Exclusão de câmera | PASS. Confirmação exibida; origem e referência de grade removidas. |
| Reprodução individual | PASS. Decoder de hardware `c2.allwinner.avc.decoder`; primeiro frame entre 765 e 1.396 ms nas execuções registradas. |
| Duas câmeras na grade | PASS. C1 e C2 com primeiro frame em 640–858 ms e 647–781 ms; 0 drops nos trechos curtos. |
| Maximização e restauração | PASS. C2 foi liberada ao maximizar e reconectou ao restaurar. |
| Reconexão após interrupção da origem | PASS. C2 recebeu `ended`, aguardou o timeout de conexão de 30 s, aplicou backoff e voltou com `reconnects=2`; C1 seguiu sem reconexões. |
| Isolamento de credenciais | PASS. Credenciais distintas por câmera; endpoint alterado não reutilizou credencial anterior. |
| Seleção persistida da grade | PASS. Após `force-stop`, as duas câmeras voltaram selecionadas. |
| Grade de uma câmera | PASS. Layout de 1 slot abriu e reproduziu. |

A recuperação da origem levou aproximadamente 38 s após a interrupção, dentro
da política herdada de 30 s sem primeiro frame mais backoff. Nenhum soak de
30 minutos foi executado nesta fase, conforme a orientação. A grade de 3, 4 e
6 câmeras não foi rehomologada nesta atividade; a implementação e os testes JVM
existentes foram preservados, e as evidências de 4 e 6 câmeras pertencem às
Fases 01D/01E.

### Instalação

O release-test final foi instalado com `adb install -r` sobre o APK 01E. Não
houve `adb uninstall` do aplicativo principal, `pm clear`, remoção de chave do
Keystore, reset ou alteração de firmware.

| Item | Antes | Depois |
|---|---|---|
| Pacote | `net.homepanellite.app` | `net.homepanellite.app` |
| Versão | `0.1.0-alpha.2` / 2 | `0.1.0-alpha.2` / 2 |
| `firstInstallTime` | 2026-11-24 18:04:52 | 2026-11-24 18:04:52 (preservado) |
| Assinatura | Android Debug | Android Debug, mesmo certificado |
| Catálogo | ausente/novo | esquema v1 criado sob demanda, sem dados de teste ao final |

As duas câmeras sintéticas da homologação foram excluídas ao final. O banco, a
chave do catálogo e as preferências existentes permanecem; o aplicativo ficou na
lista vazia, pronto para o cadastro de câmeras reais.

### Vazamento de segredos

As mensagens do aplicativo (`CamDeckApp`) e as bibliotecas Media3/RTSP não
continham usuário, senha ou URL autenticada. A única ocorrência da senha
sintética no logcat completo foi a linha do próprio `adbd` registrando o comando
de automação `input text` usado no teste; ela não foi produzida pelo processo do
aplicativo. Nenhuma credencial de produção foi usada.

## 9. Build e identidade

| Artefato | Bytes | SHA-256 |
|---|---:|---|
| Debug 02B (final) | 13.742.099 | `d461429f387f3521ff05a2ac8471cc8e942a47f9e241af6f8fb9a0064c8958fe` |
| Release-test 02B (final) | 1.676.101 | `0e0b495d39ba77c41c228fd256f1f6aedb43587ffd90566d194da7b1777a4563` |
| APK instalado no reference Android tablet | 1.676.101 | `0e0b495d39ba77c41c228fd256f1f6aedb43587ffd90566d194da7b1777a4563` |
| Release-test 02A | 1.627.725 | `375f4541e817b71abd03f5edde6a85cd073f8a2c7388684b11e94ab24cc40c34` |
| Release-test 01E preservado | 1.602.189 | `b1a790ecdf2278b3dba55e3280b486bbce405a20e22c39730a23a642171444ed` |

O release-test cresceu 48.376 bytes (+2,97%) em relação à 02A e permanece
abaixo de 5 MiB. `assembleDebug`, `lintDebug` e o build release passaram com
Gradle Wrapper 8.7, JDK 17.0.21.1 e Android SDK 34. O lint retornou **0 erros e
73 avisos**; os novos arquivos de tela não geraram avisos próprios. Os avisos
incluem dois novos alertas intencionais de orientação fixa e avisos herdados de
textos de status, tamanhos pequenos, overdraw, dependências e recursos legados.

Identidade preservada:

- `applicationId` e `namespace`: `net.homepanellite.app`;
- `versionName`: `0.1.0-alpha.2`;
- `versionCode`: 2;
- assinatura: certificado Android Debug SHA-256
  `88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620`;
- logo e ícone atuais preservados.

A regra R8 temporária da 02A foi removida porque o catálogo passou a ter
chamadores de produção. O release-test foi exercitado no dispositivo após a
minificação.

## 10. Evidências e capturas

Evidências locais, ignoradas pelo Git:

- `artifacts/phase-02b/camdeck-app-0.1.0-alpha.2-release-test.apk`;
- `artifacts/phase-02b/installed-after-02b.apk`;
- `artifacts/phase-02b/preinstall/camdeck-app-installed-01e.apk`;
- `artifacts/phase-02b/screens-main/`: lista vazia, duas câmeras, player
  individual, grade de duas câmeras e captura final do player;
- `artifacts/phase-02b/screens/`: lista vazia, cadastro, player e ciclos de
  grade/maximização/restauração do pacote isolado.

As capturas usam apenas nomes sintéticos, `127.0.0.1` e fixtures de teste. Não
contêm câmeras reais, SSID, MAC, serial ou credencial de produção. Nenhum APK,
banco, log bruto ou captura é versionado.

## 11. Limitações e riscos residuais

- A grade foi exercitada com 1 e 2 câmeras nesta fase. Os layouts de 3, 4 e 6
  permanecem implementados e cobertos pelos testes JVM e pelas fases anteriores,
  mas não foram rehomologados em soak nesta entrega.
- Nenhum soak de 30 minutos foi executado, conforme a instrução da fase.
- O endpoint completo aparece na tela de edição para permitir alteração; a tela
  usa `FLAG_SECURE` e os campos não persistem estado. A senha nunca aparece.
- A edição de uma câmera com origem desabilitada, indisponível ou com chave
  ausente permite apenas alterar o nome; endpoint e credencial ficam bloqueados.
  Essa é a recuperação conservadora da 02A.
- O fluxo manual antigo ainda existe no código do player, mas não é acessível
  pela tela inicial. Ele usa o armazenamento legado e não serve de fallback para
  o catálogo.
- Não há retomada automática após segundo plano; o usuário reconecta pela barra
  do player ou pelo botão da grade, conforme a política herdada.
- A seleção de 5 câmeras não é um layout válido; a interface exige 1, 2, 3, 4
  ou 6. O limite de 6 é o da grade atual, não uma declaração de capacidade
  universal do aplicativo ou do hardware.
- O log do `adbd` registra comandos de automação de teste, inclusive o texto
  sintético digitado. Isso não é um log do aplicativo e não deve ser confundido
  com exposição de credenciais pelo produto.
- Permanecem os riscos de hardening de Gradle, Kotlin Gradle Plugin e Guava
  registrados nas fases anteriores. A distribuição pública continua condicionada
  a esse tratamento.

## 12. Rollback

- **Git:** a árvore está limpa no commit de aprovação da fase; os commits
  permanecem na branch `agents/phase-02b-standalone-core`. Para retornar à base,
  usar `git switch --detach 0ba83af` sem apagar a branch.
- **APK:** o release-test 01E preservado em
  `artifacts/phase-02b/preinstall/camdeck-app-installed-01e.apk` tem a mesma
  assinatura e pode ser reinstalado com `adb install -r`, se autorizado. A 02A
  também permanece em `artifacts/phase-02a/`.
- **Dados:** não desinstalar nem limpar o pacote principal. O banco do catálogo,
  a chave do Keystore e as preferências antigas permanecem no sandbox. O APK
  01E não abre o catálogo novo e conserva o fluxo anterior.

## 13. Pendências e próxima etapa

Pendências humanas: revisão e merge do Pull Request em `develop`, validação
com câmeras reais autorizadas e decisão sobre reexecutar 3/4/6 câmeras em
atividade própria. A próxima etapa prioritária é exclusivamente:

**FASE 03 — MEDIAMTX GATEWAY OPERACIONAL.**

Mainstream/substream, painéis avançados, rotação, grupos, ONVIF, Android TV,
M3U, Privacy Mode completo, redesenho visual, CamDeck Server e CamDeck Web
permanecem no backlog e não foram antecipados.

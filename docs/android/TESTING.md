# Testes Android

A Fase 01A adicionou testes JVM no módulo `android/app`. JUnit 4.13.2 é a
única dependência direta nova e fica em `testImplementation`. O executor
padrão do Gradle é suficiente para testar a lógica pura. Os testes usam
domínios reservados e valores fictícios, sem Android, câmeras, rede ou mocks.

A Fase 01B não adicionou testes JVM. Ela manteve os 23 existentes e executou a
matriz de dispositivo T01–T13 com origens RTSP sintéticas. A correção de
`FLAG_KEEP_SCREEN_ON` é uma flag de janela e não tem teste JVM possível; a
regressão foi verificada por `dumpsys window windows` em dispositivo.

## Execução

Com JDK 17 e o SDK descrito no [guia de build](../development/BUILD-ANDROID.md):

```bash
cd android
./gradlew --version
./gradlew :app:testDebugUnitTest
./gradlew :app:lintDebug
./gradlew :app:assembleDebug
```

Na raiz do monorepo, `scripts/build/build-apk.sh release` produz o release
minificado **não assinado**. A assinatura oficial é manual e depende da chave do
proprietário; o build debug usa `app.livedock.android.debug` e a chave debug. Com
as dependências já resolvidas, as tarefas Gradle também aceitam `--offline`.

Os nomes de pacote e de alias nas seções históricas abaixo preservam a evidência
do momento em que os testes foram executados. A identidade atual é
`app.livedock.android`; consulte a seção Fase 07E no fim deste documento.

## Cobertura funcional

| Suite | Casos | O que exercita |
|---|---:|---|
| `RtspUrlTest` | 9 | URL com e sem userinfo, usuário sem senha, credenciais codificadas, remoção de query e fragmento, caminho codificado, IPv6, `rtsps` como forma de armazenamento e entradas inválidas ou vazias. |
| `PlaybackRecoveryTest` | 11 | Backoff de 2/4/8/16/30 s, teto, reset por instância e estados fora da faixa. Intervalo de 2 s, limites de 10/15/30 s, precedência entre causas, timestamps ausentes e estabilidade de 30 s. O tempo entra como valor `Long`, sem espera real. |
| `MultiGridLayoutTest` | 3 | Contagens 1/2/3/4/6, rejeição das demais, dimensões e limites internos. Substituído na Alpha.3B por `GridLayoutPolicyTest`. |

Em 2026-11-25 foram executados 23 testes. Os 23 passaram, com 0 falhas,
0 erros e 0 ignorados. Os resultados XML ficam em
`android/app/build/test-results/testDebugUnitTest/`. O relatório HTML fica em
`android/app/build/reports/tests/testDebugUnitTest/index.html`. O lint produz
`android/app/build/reports/lint-results-debug.xml` e HTML na mesma pasta.
Os resultados de build e a comparação com a fundação estão no
[relatório da Fase 01A](../audits/PHASE-01A-ANDROID-AUDIT.md).

A repetição da Fase 01B usou o mesmo comando e voltou a executar 23 testes,
23 aprovações, 0 falhas, 0 erros e 0 ignorados. O lint online terminou com 0
erros e 73 avisos; o cache local desta estação não continha JUnit para o modo
offline, então a execução foi online.

## Homologação em dispositivo

A Fase 01B foi **aprovada com ressalvas em 25/11/2026** e integrada em
`develop` no PR #2 (`b36c4b6`). A classificação final foi **11 testes aprovados, 1 parcial e 1
bloqueado**. A matriz T01–T13, os tempos de watchdog/backoff, os ciclos de falha
e os resultados de desempenho estão no
[relatório da Fase 01B](../audits/PHASE-01B-PLAYBACK-RECOVERY.md). O
funcionamento do watchdog e da reconexão está em
[PLAYBACK-RECOVERY.md](PLAYBACK-RECOVERY.md).

Resumo:

| Item | Resultado |
|---|---|
| T01–T11 | 11 testes aprovados nos cenários registrados |
| T12 | Parcial: encerramento, morte de processo e reabertura testados; recriação por configuração não executada |
| T13 | Bloqueado: sem método isolado seguro para derrubar a conectividade do cliente |
| Teste de 10 minutos | Duas câmeras 720p 6 FPS; 0 reconexões, 0 erros; 0 frame descartado em C1 e 2 em C2 |
| Soak de 30 minutos | Pendente |

Limitações:

- A tela individual não foi exercitada com stream para preservar a URL e as
  credenciais locais do dispositivo.
- Não há testes instrumentados de ciclo de vida, superfície, janela ou codec.
- O soak de 10 minutos não substitui o soak de 30 minutos.
- Testes JVM não substituem a homologação em hardware.

## Validação posterior

- Instrumentar início, parada, recriação, ida a segundo plano e retorno.
  Medir conexões e releases por instância para observar callbacks cancelados
  e garantir que um player antigo não assuma a sessão atual. A Fase 01B
  validou o comportamento por logs e `dumpsys`, mas não criou testes
  instrumentados.
- Repetir maximização e restauração com a fila de 700 ms em andamento, erro em
  um slot, comando Parar, 4/6 slots e toque posterior. Testar foco, IME e
  restauração da tela em ambiente Android autorizado.
- Definir e testar a política de falhas permanentes. A ausência de primeiro
  frame, congelamento, buffering, recuperação e reset já foram exercitadas na
  Fase 01B; o terminal de falha permanente continua em aberto.
- Validar o Android Keystore com credenciais fictícias, atualização da
  instalação, perda da chave, ciphertext inválido, limpeza, backup e
  transferência. A cifra, o Keystore, a persistência efetiva e a
  aplicação da regra de backup dependem da plataforma.
- Validar interpretação de URL e userinfo pelo `android.net.Uri` e pelo Media3,
  autenticação, compatibilidade de endpoints e escopo das credenciais. O teste
  JVM de `rtsps` cobre a string persistida.
- Repetir medições de reprodução, decoders e métricas com método controlado,
  4/6 streams, H.265 e soak de 30 minutos. A Fase 01B registrou uma sessão de
  10 minutos; ela não substitui a homologação prolongada.

## Fase 01C

As tarefas `:app:testDebugUnitTest`, `:app:lintDebug` e
`:app:assembleDebug` foram executadas com JDK 17, Gradle Wrapper 8.7 e
SDK 34 em cópia descartável, usando cache local. A suíte conservou os 23
testes existentes e acrescentou 10 casos de identidade, URLs, AES-GCM,
enquadramento RTSP e classificação de falhas.

O runner `CredentialInstrumentation` usa a implementação de produção com
arquivos de preferências e alias aleatórios de teste. Executar `:app:assembleDebug`
e `:app:assembleDebugAndroidTest` numa cópia descartável com pacote de
aplicação isolado. Instalar os dois APKs de teste e rodar
`adb shell am instrument -w <pacote-isolado>.test/app.livedock.android.CredentialInstrumentation`.
O runner retorna o estado das verificações e o nível da chave informado
pelo provedor. Ele remove somente as preferências e o alias que criou. O nome
`net.homepanellite.app` nessa seção histórica foi substituído pelo namespace
atual; o resultado original de 2026 permanece registrado no relatório da 01C.

Para o release-test, as origens sintéticas usam H.264 leve em listeners
loopback independentes, acessíveis por USB com `adb reverse`. Nenhum
endereço ou segredo de produção integra os testes. A Fase 01C registra os
resultados e os casos pendentes na [matriz da fase](../security/PHASE-01C-RTSP-SECURITY.md).

A aprovação da 01C registrou 33 testes JVM e 17 cenários em dispositivo
aprovados, com dois cenários de TLS bloqueados. S07, S11 e a medição de TEE
usaram o alvo debug isolado. A leitura do nível do Keystore mediu a chave
temporária do runner. A aprovação não atribui esse nível à chave do
APK principal. Os IDs dos pacotes de teste, a retenção e as condições de
remoção estão no [registro de encerramento](../security/PHASE-01C-RTSP-SECURITY.md#pacotes-isolados-no-teclast).

## Fase 01D

A Fase 01D foi aprovada com ressalvas em 25/11/2026 e integrada em
`develop` pelo PR #4 (`a78e885`). A fase não alterou código de produção nem dependências. Os 33 testes
JVM da 01C foram reexecutados em 25/11/2026: 33 aprovados, 0 falhas, 0 erros e
0 ignorados. O lint terminou com 0 erros e 74 avisos. Nenhum teste novo foi necessário; os scripts de benchmark são
ferramentas de medição, não testes unitários do aplicativo.

Comandos executados com JDK 17 e Gradle Wrapper 8.7:

```bash
cd android
./gradlew --offline :app:testDebugUnitTest
./gradlew --offline :app:lintDebug
./gradlew --offline :app:assembleDebug
```

A matriz de dispositivo mediu 0, 1, 2, 3, 4 e 6 streams H.264, resoluções de
360p a 1080p, FPS de 6 a 25, H.265 Main 8 bits, uma grade mista de 3x H.264 +
1x HEVC, três ciclos de maximizar/restaurar com 4 câmeras, dois com 6 câmeras e
soaks de 10 min com 4 e 6 câmeras. Os resultados, classificações e limitações
estão em [PERFORMANCE.md](PERFORMANCE.md) e
[DEVICES.md](../compatibility/DEVICES.md).

As fixtures foram sintéticas e locais, sem câmera de produção. O H.265 usou
uma fixture validada por FFmpeg no host. O relay HEVC por MediaMTX foi
descartado por não produzir um fluxo decodificável nem no host; não foi contado
como falha do aplicativo.

A homologação de 30 minutos intocados, a reprodução individual com stream, a
recriação de Activity e a perda isolada de conectividade continuam pendentes
para a Fase 01E. A matriz de segurança S01–S19 da 01C não foi repetida porque
nenhum código de reprodução, credencial ou ciclo de vida foi alterado.

## Fase 01E

A Fase 01E foi aprovada com ressalvas em 25/11/2026 e integrada em
`develop` pelo PR #5 (`60c1f4b`).
Não houve alteração de código de produção nem dependências. Os 33 testes JVM
permaneceram aprovados, com 0 falhas, 0 erros, 0 ignorados; o lint ficou em
0 erros e 74 avisos. Nenhum teste novo foi necessário.

A matriz de dispositivo executou E01–E10:

- E01: 2x720p6, soak de 30 min, VALIDATED; 4 drops em 22.265 frames, 0
  erros/reconexões.
- E02: 4x720p6, soak de 30 min, VALIDATED com ressalva de memória; 5 drops em
  44.600 frames, 0 erros/reconexões.
- E03: 6x360p6, soak de 30 min, FUNCTIONAL; 16 drops em 66.861 frames, 0
  erros/reconexões; PSS até 51,7 MiB e 67,3 °C; não recomendado contínuo.
- E04: reprodução individual em pacote debug isolado, Basic, recuperação e
  liberação; PASS.
- E05: recriação de Activity por alteração temporária de `font_scale`, com
  restauração para 1,15; PASS com limitação de não retomada automática.
- E06: perda real de Wi-Fi do cliente BLOCKED por ausência de caminho
  bidirecional isolado; `adb reverse` é USB/loopback.
- E07: H.265 real NOT TESTED por ausência de origem autorizada.
- E08: segurança direcionada; 33 testes e Basic sem exposição de credenciais.
- E09: liberação de recursos; PSS 28,1→23,9 MiB em 30 s; KEEP_SCREEN_ON ausente.
- E10: maximizar/restaurar 2 e 4 câmeras; 0 drops/erros; picos de 48,9–52,9% e
  66,5–69,8%; 6 câmeras não executado por bateria e achado de memória.

A reprodução individual e a recriação usaram o pacote isolado
`net.homepanellite.app.phase01e`, não o APK principal. O pacote phase01c e o app
principal permaneceram intactos. A escala de fonte foi restaurada ao valor
original.

O build final da 01E mantém o release-test `b1a790ec...`; o APK instalado
naquela fase era o mesmo.

## Fase 02A

Com JDK 17 e o cache local preparado, executar a partir de `android/`:

```bash
./gradlew --offline :app:testDebugUnitTest
./gradlew --offline :app:lintDebug
./gradlew --offline :app:assembleDebug
./gradlew --offline :app:assembleDebugAndroidTest
```

A suíte JVM preserva os 33 testes anteriores e acrescenta seis testes de
validação de modelo, limites e AAD. Os relatórios são gerados em
`android/app/build/test-results/testDebugUnitTest/` e
`android/app/build/reports/lint-results-debug.xml`.

A matriz Android usa o SQLite e o Android Keystore do dispositivo, com
fixtures sintéticas. Para reproduzir, usar uma cópia descartável do projeto
Android com `applicationIdSuffix = ".phase02a"` somente no build type debug.
Gerar o debug e androidTest nessa cópia e conferir o pacote e o
`targetPackage` do APK de teste antes de instalar. A suíte recusa executar
fora de `net.homepanellite.app.phase02a`.

```bash
adb -d shell am instrument -w -e suite standalone \
  net.homepanellite.app.phase02a.test/net.homepanellite.app.CredentialInstrumentation
adb -d shell am instrument -w \
  net.homepanellite.app.phase02a.test/net.homepanellite.app.CredentialInstrumentation
```

Esperar `result=PASS` nas duas invocações e `passed=5` na primeira. A segunda
executa o runner da 01C dentro do mesmo pacote isolado para exercício do
formato e da geração de chave compartilhados. Remover somente os dois
pacotes isolados após a validação. O escopo dos cenários e os resultados
constam do [relatório 02A](../audits/PHASE-02A-DATA-ARCHITECTURE.md).

## Fase 02B

Com JDK 17 e o cache local preparado, executar a partir de `android/`:

```bash
./gradlew --offline :app:testDebugUnitTest
./gradlew --offline :app:lintDebug
./gradlew --offline :app:assembleDebug
./gradlew --offline :app:assembleDebugAndroidTest
```

A suíte JVM preserva os 39 testes da 02A e acrescenta 11 casos de formulário e
seleção. Resultado da 02B: **50 testes, 0 falhas, 0 erros, 0 ignorados**. O
lint retornou **0 erros e 73 avisos**. Os novos arquivos de tela não geraram
avisos próprios.

A instrumentação foi executada em cópia descartável com
`applicationIdSuffix = ".phase02b"` apenas no build type debug. O runner recusa
executar fora de `net.homepanellite.app.phase02b`.

```bash
adb -d shell am instrument -w -e suite standalone \
  net.homepanellite.app.phase02b.test/net.homepanellite.app.CredentialInstrumentation
adb -d shell am instrument -w \
  net.homepanellite.app.phase02b.test/net.homepanellite.app.CredentialInstrumentation
```

Resultado: `passed=8` e `result=PASS` na primeira invocação; a regressão da
01C retornou `result=PASS`. A primeira cobre cadastro/reabertura, edição de nome
e endpoint, substituição/remoção de credencial, exclusão, seleção de grade e
os cinco casos da 02A. A segunda executa os quatro casos da 01C no mesmo pacote
isolado. O total é de 12 cenários de instrumentação aprovados. Os pacotes
isolados foram removidos após a validação.

A homologação funcional usou H.264 Main 360p6, sem áudio, RTP/TCP e Basic
auth, com loopback por `adb reverse`. Foram exercitados cadastro, persistência
após `force-stop`, reprodução individual, grade de 1 e 2 câmeras,
maximização/restauração, reconexão após interrupção da origem, alteração e
remoção de credencial, exclusão e ausência de segredos nos logs do aplicativo.
Não houve soak de 30 minutos nem rehomologação de 3/4/6 câmeras nesta fase.
A Fase 02B foi aprovada em 25/11/2026 e aguarda merge em `develop`; os testes,
builds e benchmarks não foram repetidos no encerramento. O registro do texto
sintético pelo `adbd` permanece documentado como limitação da automação, não
do aplicativo. Detalhes e resultados no
[relatório 02B](../audits/PHASE-02B-STANDALONE-CORE.md).

## Fase 07E

A identidade definitiva é `app.livedock.android`, versão `0.1.0-alpha.1`
(versionCode 1). O build debug usa `app.livedock.android.debug` e
`0.1.0-alpha.1-debug`; a release do Gradle é não assinada.

Com JDK 17, Android SDK Platform 35 e Build-Tools 35.0.0:

```bash
cd android
./gradlew --offline :app:testDebugUnitTest
./gradlew --offline :app:lintDebug
./gradlew --offline :app:assembleDebug
```

A validação da Fase 07E executou 70 testes JVM, com 0 falhas, 0 erros e 0
ignorados. O lint reportou 0 erros e 105 avisos. O build debug e o build release
não assinado concluíram. O release APK foi inspecionado com `aapt` e não contém
assinatura, `debuggable` ou o package antigo. O build debug foi assinado com o
certificado Android Debug e usa o sufixo `.debug`.

Os 13 testes novos da revisão de persistência gerenciada cobrem:

- restauração da sessão e do catálogo em uma nova instância do repositório;
- renovação do Access Token e persistência do Refresh Token rotacionado;
- retry único de catálogo após `token_expired`;
- cache offline sem apagar a sessão;
- falhas HTTP temporárias e `rate_limited` sem logout;
- revogação administrativa com limpeza de sessão, catálogo e seleção;
- desconexão voluntária mesmo com o Server offline;
- expiração local do Refresh Token;
- conexão sem persistir a senha da conta;
- seleção de câmeras entre instâncias;
- classificação de falhas recuperáveis versus fatais.

A instrumentação `ManagedSessionInstrumentation` usa o Android Keystore real,
SharedPreferences e reabertura do store para verificar ciphertext, ausência de
tokens/senhas em claro e preservação de MAIN/SUB e da seleção. Ela foi compilada
com `:app:assembleDebugAndroidTest`, mas não executada porque nenhum APK foi
instalado no tablet. O comando preparado é:

```bash
adb shell am instrument -w -e suite managed \
  app.livedock.android.debug.test/app.livedock.android.CredentialInstrumentation
```

Reinício físico do Android, perda de Wi-Fi e queda de VPN continuam pendentes de
teste de dispositivo.

O release oficial exige a chave manual do proprietário. Sem ela,
`scripts/release/sign-release.sh` falha antes de produzir qualquer artefato. A
verificação de uma release assinada usa:

```bash
scripts/release/verify-release.sh <apk>
scripts/release/package-release.sh <apk>
```

Consulte [assinatura oficial](../development/RELEASE-SIGNING.md) e
[distribuição](../development/ANDROID-DISTRIBUTION.md).

## Alpha.3A

A Alpha.3A executou a suíte com JDK 17.0.21.1, Gradle Wrapper 8.7, Android SDK
Platform 35 e Build-Tools 35.0.0:

```bash
cd android
./gradlew :app:testDebugUnitTest --offline
./gradlew :app:lintDebug --offline
./gradlew :app:assembleDebug --offline
./gradlew :app:assembleRelease --offline
```

Resultado: **103 testes JVM, 0 falhas, 0 erros, 0 ignorados**; lint **0 erros e
102 avisos**; debug e release não assinado concluídos. O release não é assinado
e não é um artefato oficial.

Suítes relevantes:

| Suíte | Casos | Cobertura |
|---|---:|---|
| `PlaybackProfilePolicyTest` | 26 | MAIN/SUB, fallback, recuperação e cooldown, áudio, autenticação, codec, maximizar/restaurar, concorrência, slots independentes |
| `PlaybackDiagnosticsTest` | 6 | token de callbacks antigos, classificação de falha, H.265 e spread de reconexão |
| `RtspSecurityTest` | 11 | 401 e 403 distintos, autenticação/autorização terminal, política de destino, credenciais e enquadramento RTSP |

Casos relevantes: SUB→MAIN por áudio; MAIN→SUB ao mutar; fallback e recuperação
de SUB; individual priorizando MAIN; reconexão preservando o perfil desejado;
alternância grade/individual; áudio concorrente com recuperação; callbacks de
players antigos; falha isolada de um slot; sessão autenticada terminal e
ausência de perfil disponível.

Verificações de repositório: `check-context.sh`, `check-scripts.sh` (shellcheck
e actionlint ausentes), `check-workflows.sh`, `check-release-policy.sh`,
`check-tool-versions.sh`, `check-android-identity.sh` e Gitleaks 8.30.1 (0
vazamentos). Go `test`, `vet` e `gofmt` passaram com `GOTOOLCHAIN=go1.26.11`.
O `go` local 1.26.3 divergia do pin 1.26.11; o script passou a respeitar o
`GOTOOLCHAIN` do chamador e
`GOTOOLCHAIN=go1.26.11 scripts/ci/check-dependencies.sh` retornou
`No vulnerabilities found`.

O tablet `P80T_EEA` (Android 12) recebeu o APK debug autorizado
`app.livedock.android.debug`; o package oficial Alpha.2 permaneceu intocado.
Foram executados cenários Standalone com fontes sintéticas locais e reversíveis
(MediaMTX 1.21.4, FFmpeg, fixture HEVC Annex B e `adb reverse`): H.264/H.265,
MAIN/SUB, áudio individual e exclusivo, fallback, recuperação, maximizar,
segundo plano, liberação, FLAG_SECURE e terminais 401/403 sem fallback. Managed
físico e progressão 10/20/30 min do cooldown ficaram bloqueados/pendentes. Ver
[ALPHA-03A-PLAYBACK.md](../audits/ALPHA-03A-PLAYBACK.md).

## Alpha.3B

A Alpha.3B manteve a suíte da Alpha.3A e acrescentou testes puros para layouts,
paginação, limite de players, preferências persistentes por orientação e
restauração da câmera maximizada.

Resultado após o refinamento de player Android/Web de 28/11/2026:
**138 testes JVM, 0 falhas, 0 erros, 0 ignorados**; lint **0 erros e 81 avisos**;
debug e release não assinado concluídos. O check-js também executa os testes de
paginação/swipe do monitor Web. O release continua sem assinatura e não é um artefato
oficial.

| Suíte | Casos | Cobertura |
|---|---:|---|
| `GridLayoutPolicyTest` | 8 | layouts 1/2/4/6/9/12, orientação, capacidade visual, página de 6 players, clamp e limites |
| `GridPreferencesTest` | 6 | padrões (tela cheia ligada, nomes desligados, auto-open), layouts independentes por orientação, restauração, reset, parse inválido e restauração de maximização |
| `AppLaunchPolicyTest` | 3 | seleção podada/ordenada, limite de 6 e decisão de abertura automática |
| `ManagedRepositoryTest` | 18 | sessão/catálogo em cache, refresh rotacionado, concorrência, offline, grant expirado, retry de access token recusado, erros temporários, revogação, seleção por escopo e ausência de senha |
| `ManagedSelectionScopeTest` | 3 | hash estável, muda com servidor/conta/device, não expõe texto sensível |
| `GridSwipePolicyTest` | 4 | direção, dominância horizontal, distância, velocidade, bordas e cooldown |
| `PlaybackProfilePolicyTest` | +4 | MAIN/SUB manual, reset por modo/sessão, áudio temporário e retorno ao SUB |
| `CameraFormPolicyTest` | 11 | validação do formulário e armazenamento de seleção de 1 a 12 câmeras |

Instrumentação no pacote debug autorizado:

```bash
adb shell am instrument -w \
  app.livedock.android.debug.test/app.livedock.android.CredentialInstrumentation
adb shell am instrument -w -e suite managed \
  app.livedock.android.debug.test/app.livedock.android.CredentialInstrumentation
adb shell am instrument -w -e suite standalone \
  app.livedock.android.debug.test/app.livedock.android.CredentialInstrumentation
```

Resultados: credenciais `result=PASS`; gerenciado `result=PASS` (Keystore,
sessão, catálogo, seleção por escopo e migração); Standalone **7 cenários PASS e
1 SKIP**. A instrumentação usa preferências e alias aleatórios e não limpa os
dados do pacote debug. O cenário `schemaAndLegacyIsolation` exige o pacote
isolado histórico `app.livedock.android.phase02b` para não tocar nas preferências
reais do pacote debug; ele permanece disponível para uma atividade isolada.

Testes físicos com o APK debug e fontes sintéticas H.264/AAC locais: 12 câmeras
selecionadas, layouts 1/2/4/6/9/12, 6 players ativos por página, paginação,
posições vazias, orientação retrato/paisagem, fullscreen, revelação de controles,
maximizar/restaurar, segundo plano, parada explícita, atualização manual, áudio
exclusivo, estatísticas opcionais, Sobre, proporção/recorte e formulário. Managed
físico continua bloqueado sem login manual autorizado. No complemento visual de
28/11/2026, 1/2/4 câmeras em fullscreen e no modo normal foram verificados sem a
faixa full-width por célula; toque simples/duplo, ícone de áudio pequeno e
diálogo de volume também foram exercitados.

Os ajustes finais Web foram validados na página real: setas 56x56 com SVG
centralizado (delta 0 px), margens de 14 px e topos simétricos; duplo clique no
vídeo maximizou MAIN e restaurou SUB preservando a página 1/2; `/logs` com o par
checkbox/Atualizar em 44 px, fonte 13,6 px, centro vertical igual e sem overflow;
componente responsivo sem overflow de 360 a 1920 px. Fullscreen API e double-tap
touch real seguem para confirmação manual.

A implantação no ambiente dev foi validada com backup SQLite/config/chave/binário,
integridade `ok`, contagens preservadas (1 usuário, 2 câmeras, 2 fontes, 4
dispositivos), health/HTTPS 200 e assets servidos com hash igual ao HEAD. A
homologação Web integrada encontrou um bloqueador no probe de áudio com
estatísticas desligadas; a correção foi commitada e implantada como hotfix
`0.1.0-alpha.3.1`. WebRTC/HLS, SUB/MAIN, maximizar/restaurar, páginas 1↔2,
estatísticas, PiP e `/logs` (filtros e auto-refresh) passaram na sessão
autenticada do mantenedor. Fullscreen API e swipe touch real ficaram para
confirmação manual.

## Review final e integração (2026-11-28)

O review do diff completo da Alpha.3B contra `develop` não encontrou bloqueador
crítico, alto ou médio. Os itens baixos estão registrados no
[relatório técnico](../audits/ALPHA-03B-ANDROID-UX.md): `403` no poll do monitor
Web encerra os players sem encerrar a sessão; o probe de áudio Web reavalia a
faixa em um `playing` repetido (pré-existente); APK debug não é reproduzível
byte a byte.

Validação executada no HEAD final:

| Verificação | Resultado |
|---|---|
| `:app:testDebugUnitTest` (rerun forçado) | 138 testes, 0 falhas, 0 erros, 0 ignorados |
| `:app:lintDebug` (rerun forçado) | 0 erros, 81 avisos |
| `assembleDebug` / `assembleRelease` | sucesso; release não assinada |
| `check-android-identity.sh` | `ANDROID_IDENTITY=ok`, Alpha.3, versionCode 3, não assinada |
| Instrumentação (credenciais) | PASS |
| Instrumentação `-e suite managed` | PASS |
| Instrumentação `-e suite standalone` | 7 PASS, 1 SKIP (pacote isolado histórico) |
| Go `test` / `test -race` / `vet` / `gofmt` | PASS |
| `check-js.sh`, paginação e hashes vendor | PASS |
| Tokens de cor / contraste / ícones | 18 mapeamentos, 20 pares AA, PASS |
| `check-context`, `check-secrets`, `check-scripts`, `check-workflows` | PASS |
| `check-tool-versions`, `check-release-policy`, `check-compose` | PASS |
| `check-dependencies.sh` (Go 1.26.11) | `No vulnerabilities found` |
| `test-server-signing.sh` (Ed25519 descartável) | PASS |
| Gitleaks em `origin/develop..HEAD` | sem achados |
| Gitleaks no histórico completo | 3 placeholders históricos de documentação |

A instrumentação reutilizou o pacote debug e fixtures isoladas; nenhum dado do
aplicativo foi limpo. O APK debug foi reconstruído a partir do mesmo código e
tem SHA-256 diferente do build anterior por causa da assinatura de debug, que
não é reproduzível byte a byte; a identidade funcional permanece
`0.1.0-alpha.3`/versionCode 3.

No refinamento Android/Web, a recuperação autônoma foi validada sem tocar em
**Atualizar**: a rede voltou após ~38 s e a grade abriu ~6 s depois na mesma
tarefa/PID. O swipe foi exercitado nas duas direções, com controles visíveis e
ocultos; as setas de 56 dp, a bolinha em fullscreen (ligada/desligada), as
estatísticas responsivas e a paginação de 4 câmeras em layouts 1/2 foram
verificadas. O monitor Web foi exercitado em harness local com 4 câmeras,
layouts 1/2, páginas parciais, MAIN/SUB e larguras de 360 a 1920 px sem overflow;
não houve sessão autenticada integrada.

No refinamento de interface/streams/navegação, a auto-abertura foi validada com
a tarefa removida por `am stack remove` mantendo o mesmo PID: o ícone criou uma
nova tarefa e abriu a grade. Home/resume manteve a mesma Activity; auto-open
desligado permaneceu no Servidor; offline mostrou **Offline** e, após a rede
voltar, **Atualizar** sincronizou e abriu a grade. MAIN/SUB manual, áudio
temporário, estatísticas, paginação de 4 câmeras em layout 1/2, página parcial de
3 câmeras em layout 2 e os cabeçalhos foram exercitados no dispositivo. O Web
monitor foi validado com o CSS/JS reais em harness local (layout 1/2 e
maximizado), sem sessão autenticada de produção.

No refinamento complementar anterior, o APK debug foi instalado com `adb install -r`
(mesmo package e assinatura) sem limpar dados: a sessão gerenciada, o catálogo
Standalone, as seleções e as preferências sobreviveram. A grade gerenciada abriu
automaticamente em fullscreen sem novo login; sair para a tela do servidor,
voltar do segundo plano e desligar a abertura automática foram verificados. Sem
rede, a sessão foi preservada, a tela mostrou **Offline** com catálogo em cache e
não abriu a grade. No Standalone, toque na linha e no checkbox de 48 dp, botão
**Abrir** independente, ordem da seleção (Cam2, Cam4, Cam1, Cam3), reinício de
processo, atualização in-place, remoção de câmera e poda para 3 câmeras foram
validados. Ver
[ALPHA-03B-ANDROID-UX.md](../audits/ALPHA-03B-ANDROID-UX.md).

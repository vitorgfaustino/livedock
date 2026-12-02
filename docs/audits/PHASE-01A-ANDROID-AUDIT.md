# Fase 01A — Auditoria técnica do CamDeck APP

**Data:** 25/11/2026

**Estado:** FASE 01A — APROVADA, AGUARDANDO MERGE EM DEVELOP.

**Integração:** merge commit `a7b345cf052b403f833d0044ffc0c628bf878d11` em
`develop` (PR #1), confirmado na retomada da Fase 01B.

A aprovação técnica com ressalvas abrange `e1dbda8` (Android e testes) e
`68c9509` (documentação). A Fase 01C tem como requisito obrigatório isolar as
credenciais RTSP por origem. A investigação dos avisos de Gradle, Kotlin
Gradle Plugin e Guava permanece pendente. O encerramento é documental, e o
merge em `develop` requer aprovação humana no Gitea.

## 1. Resumo executivo

Foi auditado o protótipo Android do monorepo CamDeck. Entraram 23 testes JVM,
ajustes pequenos de privacidade e gerenciamento de recursos, documentação da
fundação e evidências de build. Os 23 testes passaram, o lint offline passou
de 70 para 69 avisos com 0 erros, e debug e release-test conservaram a
identidade e o certificado da fundação. O release-test atingiu 1.577.549 bytes,
abaixo da meta de 5 MiB.

A grade reaproveita as credenciais salvas entre origens. A definição de escopo
das credenciais e a mitigação dos avisos das ferramentas de build são os
pontos mais relevantes antes de ampliar distribuição. Watchdog, codecs,
Keystore, autenticação e tela permanecem sujeitos a validação operacional.
A antiga Fase 03C é evidência histórica. Dois H.264 ficaram dentro da meta,
três ultrapassaram a meta de CPU, quatro e seis seguem sem homologação, e
o soak de duas câmeras requer repetição sem interação.

## 2. Estado Git inicial e fundação

| Item | Estado inicial |
|---|---|
| Branch e upstream | `develop` → `origin/develop` |
| HEAD | `2587b57514b880d2ec80365327b4ca8c3da202ef` |
| Working tree e índice | Limpos, incluindo ausência de untracked não ignorados |
| Referências | `git fetch origin` concluído. `develop...origin/develop` contou `0 0`. `git merge-base --is-ancestor` confirmou o commit de fundação. |
| Default do Gitea | `git ls-remote --symref origin HEAD` retornou `refs/heads/develop` no mesmo commit. |
| Histórico local | Duas referências históricas locais preservadas, apontando para os mesmos 9 commits ausentes em remotes. Sem tags ou stashes. |
| Ignorados | Caches, saídas Android, artefatos e pasta privada já existiam. Mantidos em seus locais. |
| Branch criada | `agents/phase-01a-android-audit` a partir de `origin/develop`, local e sem upstream. |

As Fases 00, 00.1 e 00.2 receberam aprovação técnica. O Gitea privado contém
a fundação em commit único. O histórico preparatório permanece local. A
publicação no GitHub segue inexistente.

## 3. Arquitetura Android

O código fica em `android/app/src/main`. Compila com Kotlin e JVM 17, Android
Views/XML, AppCompat e Media3. A interface está distribuída entre
`activity_main.xml` e `activity_multi.xml`, com temas, cores, strings e ícone
em `res/`. O Manifest contém duas Activities próprias. Startup e
ProfileInstaller entram pelo merge AndroidX. Serviços, provider de arquivos,
camada de domínio, armazenamento de catálogo e integração com servidor estão
ausentes.

| Componente | Responsabilidade atual |
|---|---|
| `MainActivity` | Configuração de uma origem, preferências, credenciais, conexão RTSP, SurfaceView, callbacks Media3, métricas, watchdog e log. |
| `MultiActivity` | Grade montada em View, validação de quantidade, fila inicial, seleção, maximização, restauração, credenciais compartilhadas e diagnóstico. |
| `MultiActivity.Slot` | Instância de ExoPlayer, superfície, estado, timers de recuperação, métricas e overlay por origem. |
| `CredentialStore` | Preferências privadas para ciphertext e integração com Android Keystore. |
| `RtspUrl.kt`, `PlaybackRecovery.kt`, `MultiGridLayout.kt` | Lógica JVM usada nas entradas existentes para armazenamento de URL, temporização e geometria da grade. |

O uso de `Handler(Looper.getMainLooper())` serializa ações da UI e do
agendamento. Os players têm threads internas de reprodução. A Activity
concentra controle de sessão, layout, credenciais e diagnóstico. Há duplicação
na configuração/release do player e nos callbacks de métricas, inclusive nas
duas entradas de criação do slot. O acoplamento dificulta trocar a origem de
configuração entre Standalone e Gerenciado, testar a sessão sem UI e manter
o foco/política de panes em TV. A fase extraiu apenas regras puras já usadas.

## 4. Player, superfícies e ciclo de vida

- A tela individual cria um ExoPlayer por tentativa e liga a SurfaceView.
  A grade cria no máximo um player por slot conhecido. A política de codecs
  é a seleção padrão do Media3/MediaCodec. As métricas reportam classificação
  do decoder. A política não força hardware em toda combinação de plataforma
  e codec. O NDK e bibliotecas próprias de software não entram no APK.
- Cada tentativa remove listeners, desliga a superfície e libera o player
  anterior no caminho normal. A fase moveu a atribuição da instância para
  imediatamente após `Builder.build()`, antes da configuração que pode
  lançar exceção. O single passou a desassociar explicitamente sua SurfaceView.
  O callback de erro enfileirado no single verifica a instância antes de
  iniciar outra tentativa. O cenário de falha tardia é evidência de código.
- `onCreate` cria as views, lê configurações e inicia loops. O single marca
  foreground em `onResume`. As Activities não sobrescrevem `onStart` e
  `onPause`. No single, `onStop` para em transições ordinárias e preserva o
  comportamento existente quando `isChangingConfigurations` é verdadeiro.
  Na grade, `onStop` para os slots. `onDestroy` cancela a fila dos
  respectivos handlers e libera recursos. Player e sessão da grade não são
  reconstruídos automaticamente a partir de estado salvo.
- Na grade, slots fora da seleção são marcados `GONE` e parados. Maximizar
  mantém o player escolhido e libera os outros. A restauração reinicia os
  slots liberados no mesmo ciclo, ao contrário dos 700 ms entre inícios
  da conexão inicial. É um risco de pico de recursos em hardware modesto.
- `generation` invalida callbacks de início da grade. A fila com referências
  continua retida até o callback executar ou o handler ser limpo. Erros e
  watchdog usam guarda por tentativa, mas ainda faltam testes de ordering,
  reentrância de callback e liberação parcial. Os loops de UI e watchdog
  permanecem agendados até a destruição. Fora de foreground a checagem do
  single retorna cedo; slots parados da grade também retornam cedo.
- A main thread carrega preferências e Keystore, faz enumeração de codecs,
  gera estatísticas, atualiza overlays e executa chamadas públicas de
  preparação e release. Não houve profiling de custo dessas operações.
  O código não demonstra vazamento persistente. Duração dos callbacks,
  superfícies e contagem de decoders devem ser medidas em Android real.

## 5. Watchdog e recuperação

Os relógios de diagnóstico e recuperação são distintos. Os timeouts usam
`SystemClock.elapsedRealtime()`, monotônico; o horário de parede só rotula
logs. Os dois modos amostram a cada 2 s. Antes do primeiro frame, o limite é
30 s. Após o primeiro frame, o buffering usa 15 s e a ausência de progresso de
frames usa 10 s. Os limites de recuperação usam `>`, então a ação ocorre no
primeiro tick elegível. Se o sinal de ausência de frames ultrapassa 10 s
durante buffering, pode agir antes de 15 s. Quando ambas as causas estão
vencidas no mesmo tick, buffering tem precedência.

Cada slot e a tela individual têm estado próprio de backoff. O atraso é
2/4/8/16/30 s por tentativa, com teto de 30 s. O reset usa `>= 30 s` de
`READY` com histórico de frames e sem violar o limite de ausência. O critério
não mede progresso contínuo a cada tick. Ler `DecoderCounters` sem
`ensureUpdated()` contraria o protocolo de visibilidade documentado.
[Referência Media3](https://developer.android.com/reference/androidx/media3/exoplayer/DecoderCounters).

Erros, fim do stream e watchdog compartilham o agendamento. Há guardas
por runnable e, no single, flag de reconexão. Falhas permanentes e
transitórias recebem a mesma política e podem repetir indefinidamente no
teto. A Fase 01A exercitou decisões de tempo, razões e backoff em JVM.
A aplicação Android das guardas, cancelamento e interação com Media3
continua pendente.

## 6. Segurança e privacidade

O Manifest empacotado confirma que a Activity externa é a launcher e
que a grade é interna. O receiver exportado de ProfileInstaller exige
`DUMP`; o provider AndroidX Startup é privado. As permissões efetivas
relevantes são rede e estado da rede. Os campos sensíveis deixam de gravar
estado automático e as regras explícitas Android 12+ excluem a cópia de
dados no backup e na transferência.

A chave AES-256 permanece no Android Keystore. O app usa AES-GCM com IV
gerado pelo provedor e tag de 128 bits. Os logs próprios omitiram o
destino da conexão após a correção. Preferências guardam a parte sanitizada
da URL e a escolha TCP. A grade reaproveita o mesmo par cifrado entre
origens, e o RTSP em claro traz riscos de rede mesmo com TCP. O
[relatório de segurança](../security/PHASE-01A-ANDROID-SECURITY.md) contém
inventário de dados, fronteiras, recuperação e limites de Privacy Mode.

## 7. Dependências

O [inventário de dependências](../android/DEPENDENCIES.md) registra versões,
licenças, consulta OSV de 62 coordenadas, advisories oficiais e escopo de
sobreposição com os APKs. Permanecem Gradle 8.7, AGP 8.5.2, Kotlin 1.9.24,
Core KTX 1.13.1, AppCompat 1.7.0 e Media3 1.4.1. JUnit 4.13.2 e Hamcrest
1.3 são exclusivos do classpath de teste.

Houve correspondências para Gradle 8.7, Kotlin Gradle Plugin 1.9.24 e Guava
33.0.0-android. Os dois primeiros são riscos da cadeia de build. Na Guava,
a versão transitiva e classes no release foram confirmadas. O caminho
entre uma entrada do app e a operação afetada permanece sem evidência.

## 8. Achados

Os nomes de arquivo abaixo referem-se aos fontes do módulo `android/app`.
A severidade considera o impacto no contexto do CamDeck. A confiança
distingue evidência de código, risco condicionado, hipótese e limitação.

| ID | Severidade | Problema, arquivo e evidência | Impacto e probabilidade | Estado e correção indicada | Fase |
|---|---|---|---|---|---|
| SEC-01 | HIGH | `MultiActivity.kt`, `onCreate/buildUri` injeta o par salvo em todas as origens; `MainActivity.kt`, `restorePreferences` pré-carrega o par. | Credenciais podem cruzar a fronteira entre origens. Aplicação da URI comprovada por código. Envio e impacto dependem do destino e da autenticação. | Risco condicionado. Vincular o par à origem, preservar userinfo explícito quando autorizado, definir transição dos dados legados. | Antes de distribuir, decisão humana. |
| SEC-02 | MEDIUM | `activity_main.xml` e `activity_multi.xml`: quatro EditTexts com ID permitiam estado automático. | O sistema pode preservar texto de URL ou credenciais na recriação. Acesso por terceiro não demonstrado. | Caminho de código corrigido com `saveEnabled=false`. Validar recriação em Android. | 01A; validação posterior. |
| SEC-03 | MEDIUM | `AndroidManifest.xml` dependia apenas de `allowBackup=false`. Alguns OEMs mantêm transferência direta. | Cópia de configuração local e ciphertext depende de OEM e serviço. | Risco de plataforma mitigado com exclusões de dados nos dois modos. Validar em Android. | 01A; validação posterior. |
| SEC-04 | LOW | `MainActivity.kt`, `connectInternal` registrava esquema, host e porta; `CredentialStore.kt`, `save` ocultava falhas síncronas ao chamador. | Metadados presentes a cada conexão e diagnóstico enganoso se houver falha de cifra. Leitura depende de acesso a logs. | Corrigido no código próprio. Avaliar mensagens do player em laboratório. | 01A. |
| SEC-05 | MEDIUM | `AndroidManifest.xml`, cleartext habilitado; as Activities usam `RtspMediaSource` e aceitam `rtsps` na validação de entrada. | Com RTSP convencional, um observador no caminho pode ver vídeo e metadados e, com BASIC, credenciais. | Limitação conhecida. Manter RTSP; definir operação em rede confiável e critério independente para RTSPS. | Homologação de rede. |
| SEC-06 | MEDIUM | `CredentialStore.kt`, `load/key`, e `MainActivity.kt`, `savePreferences` em operação separada. O caminho da URL fica em preferências. | Falha de chave ou persistência pode deixar par/URL divergente; segredos no caminho podem persistir. Depende do formato e do dispositivo. | Risco condicionado. Validar recuperação e definir contrato de endpoint e persistência por origem. | Homologação de armazenamento. |
| SEC-07 | INFORMATIONAL | Manifests mesclados, `MainActivity`, AndroidX Startup e ProfileInstaller. | Launcher acessível, provider privado e receiver sob `DUMP`. Não foi encontrado fluxo de Intent para configuração ou conexão. | Observação estática. Repetir revisão após alterações do Manifest. | 01A. |
| DEP-01 | HIGH | `gradle-wrapper.properties` e `android/build.gradle.kts`. Gradle 8.7 e Kotlin Gradle Plugin 1.9.24 em faixas de advisories. | Risco da estação de build, condicionado a cache, projeto, repositório ou host compartilhado não confiável. | Correspondência de versão verificada. Atualização compatível e configuração de cache/verificação de dependências em revisão própria. | Antes de build compartilhado ou distribuição. |
| DEP-02 | MEDIUM | `app/build.gradle.kts` → Media3 → Guava 33.0.0-android, GHSA-xxph-c9ww-hj94. | Potencial consumo de memória. A entrada alcançável pelo app não foi demonstrada. | Risco de dependência. Validar alcance e versão corrigida para Android em atualização separada. | Manutenção Android. |
| PLAY-01 | MEDIUM | `MainActivity.kt`, `connectInternal/releasePlayer/onPlayerError`; `MultiActivity.kt`, `Slot.start/startInternal`. | Configuração parcial poderia ficar sem owner. Uma ação de erro enfileirada poderia atingir sessão nova. Depende de exceção/ordering. | Corrigido por atribuição imediata, detach explícito no single e checagem da instância; teste Android pendente. | 01A; 01B para validação. |
| PLAY-02 | MEDIUM | `MultiActivity.kt`, `stopAll/Slot.stop/maximize/restoreGrid`. A parada mantinha URLs da sessão e do slot. | Um toque posterior podia percorrer caminhos da sessão parada. | Listas e URLs do slot agora são limpas. O texto digitado permanece visível na tela atual. | 01A; 01B para validação. |
| PLAY-03 | MEDIUM | `MultiActivity.kt`, `restoreGrid` inicia slots seguidos na main thread; `onIsPlayingChanged` mantém a tela ligada sem limpeza explícita em `stopAll`. | Pico potencial de conexão e decoders na restauração. Tela pode permanecer ligada depois de parar a grade. | Launches e flag comprovados por código; custo/efeito depende do dispositivo. Medir pico, definir escalonamento e liberar a flag na parada. | 01B. |
| WD-01 | MEDIUM | `checkWatchdog/scheduleReconnect` nas Activities. Erros repetidos compartilham o backoff, sem terminal de falha permanente. | Tráfego e tentativas contínuas enquanto o usuário não para. Provável durante erro persistente. | Comportamento confirmado em código. Classificar falhas, definir política de parada e observar transições sob falhas controladas. | 01B. |
| WD-02 | MEDIUM | `checkWatchdog` nas Activities lê contadores sem `ensureUpdated()`; `stableSince` usa READY e contagem histórica. | Métricas podem ficar atrasadas e o backoff pode resetar durante progresso intermitente. Ocorrência em hardware permanece incerta. | Risco de concorrência/comportamento. Conferir visibilidade dos contadores e definir estabilidade pelo resultado de teste. | 01B. |
| LIFE-01 | LOW | `onStop/onDestroy` e loops nas Activities. Ticks de UI continuam enquanto uma Activity parada está retida. Callbacks iniciais invalidados podem manter referências por até 3,5 s. | Atualizações em segundo plano e retenção temporária. Vazamento persistente não demonstrado. | Risco de consumo. Medir e delimitar a fila pela sessão ou pelo ciclo de vida. | 01B. |
| UI-01 | MEDIUM | `activity_*.xml` e `MultiActivity.buildSlots`. Texto pequeno, layout em landscape e UI da grade orientada a toque. | Acessibilidade, IME, foco e visibilidade a distância. Depende do dispositivo. | Limitação. Implementar foco explícito e validar navegação sem toque em fase TV. | 07. |
| TEST-01 | INFORMATIONAL | `src/test` usa regras JVM. Estado de views, MediaCodec, GCM do Keystore e rede dependem de Android. | Build e testes JVM não medem operação física. | Limitação de cobertura. Executar cenários instrumentados em ambiente autorizado. | 01B e fases de homologação. |

Nenhum achado CRITICAL foi demonstrado no app. As dependências da estação de
build e as condições de transporte foram tratadas segundo sua aplicabilidade.

## 9. Correções executadas e revisão

| Arquivos | Alteração verificada | Risco residual e retorno |
|---|---|---|
| `MainActivity.kt`, `MultiActivity.kt` | Dono do player definido antes de configurar; detach no single; guarda de callback de erro; lista e URL limpa ao parar a grade. | Compile/lint passaram. Recriação, ordem de eventos e rede precisam de Android. Reverter o commit Android restaura o fluxo herdado. |
| `MainActivity.kt`, `RtspUrl.kt`, `CredentialStore.kt` | Log sem destino, falha síncrona de armazenamento sinalizada, caminho codificado preservado e descarte de userinfo/query/fragmento. | `java.net.URI` é mais estrita que `android.net.Uri`. Endereços aceitos pelo player e rejeitados para persistência precisam ser redigitados. A credencial não se associa automaticamente a uma origem. |
| `PlaybackRecovery.kt`, `MultiGridLayout.kt`, Activities | Lógica pura compartilhada para backoff, limites, dimensões e quantidade de slots. | Valores e precedência cobertos em JVM. Integração com handlers, callbacks de Android e geometria visual precisa de homologação. |
| `activity_main.xml`, `activity_multi.xml`, Manifest e `data_extraction_rules.xml` | Campos sensíveis sem estado automático. Exclusões explícitas Android 12+ de cloud backup e transferência. | Rascunhos sensíveis deixam de ser restaurados; as preferências do app seguem sendo a fonte do valor salvo. Validação OEM pendente. |
| `app/build.gradle.kts`, `src/test` | JUnit 4.13.2 na configuração de testes e três suites determinísticas. | Sem dependência de produção adicionada. Reverter o commit Android retira a dependência, testes e extrações em conjunto. |

O diff foi revisado, incluindo alterações Kotlin, recursos, Manifest e
classpaths. Os arquivos rastreados e propostos passaram por inspeção local
de nomes sensíveis, credenciais, chaves, URIs com userinfo, artefatos e dados
privados. Os dados sintéticos dos testes usam placeholders.

## 10. Testes unitários

`./gradlew :app:testDebugUnitTest` executou **23 testes, 23 aprovações,
0 falhas, 0 erros e 0 ignorados**. Nove testes cobrem sanitização, 11 cobrem
backoff e relógio e três cobrem geometria. As entradas são determinísticas.
[Escopo, comandos e validação posterior](../android/TESTING.md).

## 11. Build, APKs e lint

Ambiente local de referência em macOS 26.6.2 arm64, JDK 17.0.21.1, Gradle
Wrapper 8.7 e SDK Platform/Build-Tools 34/34.0.0. Foi usada uma cópia isolada
dos fontes do monorepo que correspondem ao commit Android
`e1dbda8440efeb5371b1151564f26bcf907c1ed3`. A execução usou cache em
diretório temporário, Gradle offline, loopback para a JVM e a chave debug
existente. Os artefatos da fundação foram preservados.

| Comando | Resultado e evidência |
|---|---|
| `./gradlew --offline --no-daemon --version` | Sucesso, relatório `version-final.log`. |
| `./gradlew --offline --no-daemon :app:lintDebug :app:dependencies --configuration debugRuntimeClasspath` | Sucesso na fundação. `lint-baseline.xml` e grafo resolvido. |
| `./gradlew --offline --no-daemon --continue :app:testDebugUnitTest :app:lintDebug :app:assembleDebug` | Sucesso. 51 tarefas, JUnit XML, lint XML e APK debug. |
| `scripts/build/build-apk.sh release` na raiz | Sucesso, incluindo lint vital, R8 e assinatura debug. `release.log` e APK release-test. |
| `aapt dump badging`, `apksigner verify --verbose --print-certs`, `shasum -a 256` | Identidade, certificação e hashes verificados nos dois APKs. O certificado v2 é o mesmo dos APKs da fundação. |

As primeiras tentativas esbarraram em restrições de socket e pasta temporária
do Gradle. A revisão automática rejeitou abrir a entrada de rede para
interfaces além do loopback. A execução bem-sucedida usou apenas loopback
com IPv4 forçado e arquivos temporários confinados.

| APK | Fase 00 | Fase 01A | Delta | SHA-256 da Fase 01A |
|---|---:|---:|---:|---|
| Debug | 13.045.968 bytes | 13.049.091 bytes | +3.123 (+0,024%) | `52aa9c7d360b96e01194f0d66e611c7f60f6eb45a68de0a363efff44170fdd6f` |
| Release-test | 1.576.121 bytes | 1.577.549 bytes | +1.428 (+0,091%) | `fdb1c26e81f84c915628dcbdd88eb18aafc08a28d59ce25740f7d84fef2506b9` |

As diferenças vêm principalmente dos DEX e dos recursos e Manifest. O
delta comprimido nesses grupos é +2.264 e +719 bytes no debug e +644 e
+685 bytes no release-test, respectivamente. Ambos exibem **CamDeck APP**,
`net.homepanellite.app`, `0.1.0-alpha.2`, versionCode 2, minSdk 31 e
targetSdk 34. Certificado Android Debug, SHA-256
`88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620`.
Os APKs e relatórios sanitizados desta execução ficam na pasta local ignorada
`artifacts/phase-01a/`. As medições de CPU, memória e temperatura ainda
dependem de novo teste autorizado.

### Lint por categoria

A Fase 00 registrou 74 avisos, inclusive quatro `GradleDependency`. A
repetição offline no commit de fundação gerou 70. A Fase 01A gerou 69
no mesmo modo, com a remoção de `DataExtractionRules` por correção no
Manifest e no recurso XML. Nenhuma regra foi suprimida.

| Categoria pedida | Fase 00 offline | Fase 01A offline | Avaliação |
|---|---:|---:|---|
| Segurança | 1 | 0 | `DataExtractionRules` corrigido. |
| Estabilidade | 0 | 0 | Achados de reprodução exigem verificação além do lint. |
| Compatibilidade | 2 | 2 | `DiscouragedApi`, orientação fixa em ambos os componentes. Rever para telas grandes/TV. |
| Desempenho | 2 | 2 | `Overdraw` por pintura de fundo duplicada. Benefício precisa de medição. |
| Ciclo de vida | 0 | 0 | Avaliado no código e pendente de instrumentação. |
| Acessibilidade | 9 | 9 | `SmallSp` nos layouts; legibilidade e foco são relevantes em TV. |
| API deprecated | 0 | 0 | O compilador Kotlin, fora do lint, emitiu dois avisos de `onVideoSizeChanged` legado. |
| Manutenção | 2 | 2 | `UnusedResources` para cor e string. Os quatro avisos históricos de dependência ficam fora da comparação offline. |
| Internacionalização | 54 | 54 | 53 `SetTextI18n` e 1 `HardcodedText`. Externalizar na próxima revisão de UI. |
| Cosmético | 0 | 0 | Sem categoria residual. |
| **Total** | **70** | **69** | **0 erros** nas duas execuções. |

## 12. Identidade Android definitiva

| Opção | Condição e efeito |
|---|---|
| `com.camdeck.app` para applicationId e namespace | Candidato preferido se houver controle de `camdeck.com`, disponibilidade e aprovação de marca. Curto e independente do fornecedor. |
| `org.camdeck.app` ou `io.camdeck.app` | Alternativas condicionadas ao domínio correspondente e à mesma verificação. Mantêm o nome de produto nas lojas e no ecossistema Android TV. |
| `net.homepanellite.app` | Mantém atualização e dados sob a assinatura compatível. Preserva o nome técnico anterior. Útil para continuidade do protótipo até a decisão. |

A pesquisa pública por nomes exatos não encontrou listagens indexadas das
três alternativas e não demonstra reserva, disponibilidade em loja ou
titularidade. Confirmar marca, controle de domínio e disponibilidade no canal
de publicação antes de adotar um identificador. Para o id definitivo,
recomenda-se alinhá-lo ao namespace antes da primeira distribuição pública.
[Configuração Android](https://developer.android.com/build/configure-app-module),
[assinatura Android](https://developer.android.com/studio/publish/app-signing).

Mudança de applicationId resulta em outro app, instalação e sandbox.
SharedPreferences, alias/Keystore e ciphertexts da instalação atual não
migram com uma simples renomeação. Definir provisionamento ou migração
explícita das configurações e reentrada protegida das credenciais. Associar
assinatura de produção, rotas de atualização e backups ao novo identificador.
Ajustar scripts ADB de instalação/auditoria, filtros de logs, Manifest,
automação de build e homologação da atualização. Uma mudança isolada de
namespace mantém a instalação quando o applicationId é explícito,
mas exige atualização de pacotes, imports, recursos e referências ao Manifest.

## 13. Android TV e Privacy Mode

O Manifest atual declara launcher comum e landscape. Android TV precisa de
`LEANBACK_LAUNCHER`, banner e declaração de touchscreen opcional. A
grade usa células de clique e textos que instruem toque. Os botões comuns
podem receber foco padrão, mas ordem, foco entre slots e restauração de foco
após zoom e Voltar carecem de contrato. Os campos de URL e credencial acionam
IME. A UI compacta e fontes de 8–12 sp precisam ser avaliadas à distância.

Na Fase 07, validar uso só com D-pad da entrada à saída de fullscreen,
alvos legíveis, feedback de foco, forma segura de configurar origens,
IME e Voltar. Conservar Views/XML e testar SurfaceView e limite de
decoders em TVs e dispositivos modestos autorizados. `minSdk=31` exclui
modelos com versão anterior. [Guia Android TV](https://developer.android.com/training/tv/get-started/create).

Privacy Mode ativo por padrão é requisito de MVP. A especificação deve
definir proteção de telas e superfícies, recentes, overlays, sessões,
exportação, destinos e casting. Opções e limitações ficam no
[relatório de segurança](../security/PHASE-01A-ANDROID-SECURITY.md).

## 14. Documentação

Foram criados este relatório, `docs/security/PHASE-01A-ANDROID-SECURITY.md`,
`docs/android/DEPENDENCIES.md` e `docs/android/TESTING.md`. Foram atualizados
`AI-START.md`, `ROADMAP.md`, `CHANGELOG.md`, `docs/android/CURRENT-STATUS.md`,
`docs/development/PHASE-00-MIGRATION.md` e
`docs/development/BUILD-ANDROID.md`. Os relatórios históricos da 03C foram
preservados.

## 15. Estado Git ao concluir a auditoria e rollback

A auditoria foi entregue com a branch local `agents/phase-01a-android-audit`
no HEAD `68c9509a7b8de18e1d2322aff9161f913be3f069`, com dois commits sobre
a fundação. A working tree e o índice estavam limpos. A aprovação técnica
autorizou documentar o encerramento, publicar essa branch no Gitea privado e
preparar o pull request para `develop`.

Para manter o trabalho local e voltar à base, usar
`git switch develop` com a árvore limpa. Para desfazer a fase mantendo
o histórico, reverter os commits em branch de trabalho autorizada, começando
pelo encerramento, depois a documentação da auditoria e por fim Android e
testes. Validar o estado com `git status` e repetir o build aplicável.
Para comparação histórica, usar os APKs
preservados da Fase 00. Qualquer instalação em dispositivo depende de
autorização separada.

## 16. Pendências

- **Bloqueadores para ampliar distribuição.** Isolar as credenciais por
  origem na Fase 01C. Tratar os avisos de Gradle/Kotlin antes de rodar
  builds em ambiente compartilhado ou consumir cache não confiável.
- **Riscos em aberto na revisão local.** RTSP em claro, Guava transitiva,
  reconexões de falhas permanentes, estado de diagnóstico, visibilidade de
  contadores e criação simultânea na restauração da grade.
- **Melhorias futuras.** Cobrir lifecycle e foco em Android, medir churn da
  grade, validar autenticação, RTSPS, H.265, quatro/seis streams e soak
  sem interação. Revisar internacionalização e tamanhos de texto.
- **Decisões humanas.** Tratamento de credenciais legadas, applicationId/namespace,
  assinatura de distribuição, Privacy Mode, M3U, merge em `develop` e
  autorização para a Fase 01B.

## 17. Escopo recomendado para a Fase 01B

Em ambiente autorizado com origens de laboratório, instrumentar a identidade
de cada tentativa e confirmar conexão inicial, ausência de frames,
buffering, término, falhas permanentes/transitórias e estabilidade pós-retorno.
Testar Parar, onStop/onDestroy, recriação e troca de player com callbacks
pendentes. Cobrir maximizar/restaurar com inícios escalonados e um slot
em falha. Medir cancelamento, latência de recuperação e uso de recursos.
A evidência deve orientar mudanças localizadas no watchdog, cronograma de
tentativas e limpeza de recursos.

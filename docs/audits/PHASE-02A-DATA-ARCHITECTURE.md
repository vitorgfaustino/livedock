# Fase 02A — Arquitetura de dados e persistência Standalone

**FASE 02A — APROVADA COM RESSALVAS E INTEGRADA EM DEVELOP.**

25/11/2026

> Atualização: integrada em `develop` pelo PR #6, commit de merge `0ba83af`,
> antes do início da Fase 02B.

## Encerramento e aprovação

O proprietário aprovou com ressalvas os commits `1d24add` e `3b32eaf`.
A aprovação cobre SQLite nativo v1, UUIDs estáveis, integridade
referencial, cifragem de endpoints e credenciais e remoção da associação
da credencial na alteração do endpoint. A revisão Git confirmou que
Activities, motor de reprodução, Manifest, recursos visuais e versões
das dependências coincidem com a base `60c1f4b`.

A evidência original registra 39 testes JVM aprovados, nove cenários de
instrumentação aprovados no pacote isolado (cinco da 02A e quatro de
regressão da 01C), zero erros de lint e release-test de 1.627.725 bytes.
Nenhuma dependência foi adicionada. O APK principal segue sem atualização.
Neste encerramento, a verificação foi documental e Git, com `git diff --check`
e inspeção local dos arquivos rastreados e das alterações da branch. Builds,
testes, benchmarks e ADB ficaram restritos à evidência da execução anterior.

A próxima entrega planejada é a 02B com cadastro persistente básico e
reuso do player, seguida do Gateway. O replanejamento da
[Alpha interna](../../ROADMAP.md#prioridade-operacional-alpha-interna)
preserva o backlog do MVP público.

## 1. Resumo executivo

A Fase 02A entrega a fundação interna do catálogo Standalone com câmeras,
origens e painéis em SQLite. Endpoints inteiros e credenciais são cifrados
com AES-256-GCM e uma chave do Android Keystore. O catálogo funciona sem
CamDeck Server e nasce vazio. As telas atuais continuam usando o fluxo
de reprodução homologado na 01E.

A validação passou no host e no reference Android tablet com pacote isolado. As ressalvas
são a ausência de atualização do APK principal no tablet e de medição de
tempo de inicialização, I/O e memória com volume real de cadastro. Os riscos
de dependências herdados mantêm a distribuição pública condicionada ao
hardening. A Fase 02B exige autorização própria.

## 2. Estado Git

| Item | Evidência |
|---|---|
| Checkout encontrado | `develop` em `a78e885584f001f88fb55071e498a0a170f35e6f`, árvore limpa. |
| Base atualizada | `git fetch origin` e `git ls-remote --symref origin HEAD` confirmaram `develop` como default e `60c1f4b7e76dadc06e0571febf573117dfb01fa5` como ponta. |
| PR #5 | Commit de merge `60c1f4b`. Segundo pai `de7b9cbe7ac83be2730158f6fe7934dc9c212d7f`, HEAD aprovado da 01E. |
| Ancestralidade | `git merge-base --is-ancestor` confirmou a fundação `2587b57514b880d2ec80365327b4ca8c3da202ef` e as pontas aprovadas 01A–01E. |
| Branch de trabalho | `agents/phase-02a-data-architecture`, criada com `--no-track` em `origin/develop`. |
| Commits aprovados | Implementação e testes em `1d24addcb776353192cb43f931920bd6275a3b63` e documentação original em `3b32eafb785ae71e4c8c07fff7a2e6128698d60c`. |

A execução original terminou com os dois commits locais. O encerramento
documental segue para revisão por PR da branch temporária em `develop`,
com merge humano.

## 3. Arquitetura

O protótipo já tinha preferências individuais e credenciais por endpoint.
A Fase 02A acrescenta modelos Kotlin, um helper SQLite, um repositório
síncrono para thread de trabalho e a proteção de segredos do catálogo.
Listar metadados não abre o Keystore. A abertura do banco é sob demanda
e as Activities existentes não invocam o novo repositório. Cadastro e
alterações do catálogo não iniciam um player ou conexão. A regra R8 temporária
mantém a API interna no release-test até haver um chamador nas telas.

[Arquitetura Standalone](../architecture/STANDALONE-ARCHITECTURE.md).

## 4. Decisão de persistência

| Alternativa | Benefícios | Desvantagens | Dependências | Decisão |
|---|---|---|---|---|
| SQLite nativo | FKs, transações, índices e API 31. | SQL, mapeamento e migrações explícitos. | Nenhuma nova. | Catálogo v1. |
| AndroidX Room | Verificação de consultas e suporte a migrações. | Geração de código e aumento do grafo. | Runtime Room e processamento. | Reavaliar com mais consultas ou migrações. |
| Arquivos locais | Portabilidade e inspeção do formato. | Relações, concorrência e validação manuais. | Nenhuma com APIs padrão. | Possível formato de intercâmbio futuro. |
| SharedPreferences | Simples e suficiente para preferências escalares. | Sem integridade relacional ou transação com SQLite. | Nenhuma. | Mantida no fluxo anterior. |

[ADR 0001](../architecture/decisions/ADR-0001-STANDALONE-PERSISTENCE.md).

## 5. Modelo de dados

`cameras` guarda nome, habilitação, ordem e datas. `sources` vincula cada
origem à câmera e guarda papel, nome opcional, habilitação, prioridade,
endpoint e credencial opcional. `panels` guarda nome e layout. `panel_items`
liga câmera e painel com posição e preferência opcional por uma origem
daquela câmera. Câmeras, origens e painéis têm UUIDs estáveis. Layouts de
1, 2, 3, 4, 6, 9 e 12 descrevem organização, com capacidade de decodificação
sujeita à homologação do dispositivo.

[Campos, restrições e diagrama](../architecture/DATA-MODEL.md).

## 6. Esquema de armazenamento

SQLite v1 em `Context.getDatabasePath("camdeck_standalone.db")`. FKs são
habilitadas na abertura. Câmera excluída remove suas origens e referências
nos painéis. Origem excluída remove apenas a preferência relacionada.
Reordenar a lista inteira de um painel é transacional. Índices de PK e
unicidade, mais `panel_items_camera_source`, cobrem os acessos e referências.
As regras de extração existentes abrangem banco e preferências para cloud
backup e transferência de dispositivo. Versões desconhecidas falham
preservando o arquivo.

[Persistência Android](../android/PERSISTENCE.md).

## 7. Credenciais e segurança

O catálogo compartilha a implementação de envelope AES-GCM e geração de
chave com a 01C. O alias dedicado e a AAD distinguem versão, finalidade e
UUID. O envelope de credencial também autentica o endpoint canônico completo.
Duas origens com a mesma URL podem ter credenciais independentes. Substituir
endpoint limpa a credencial na mesma escrita. Registro inválido ou chave
ausente retorna indisponível. A associação inexistente por decisão explícita
retorna anônima. RTSPS segue bloqueado para reprodução no player atual.

Endpoint e credencial são cifrados antes da gravação. A entrada do
Keystore pode sobreviver a uma gravação SQLite abortada, sem criar vínculo
com qualquer origem. A exclusão é lógica. A recuperação de um snapshot antigo
no mesmo dispositivo não é detectada pela AAD.

[Credenciais](../android/CREDENTIALS.md).

## 8. Migração

`MainActivity` persiste somente `last_url_sanitized` e `tcp` em `homepanel`.
`MultiActivity` mantém sua grade em estado transitório. `CredentialStore`
isola o par legado e usa registros autenticados por hash de endpoint na 01C.
Esses dados não formam um catálogo e o par legado não tem vínculo comprovado
com a última URL.

A abertura inicial cria um esquema vazio. As fixtures de abertura repetida
mantiveram preferências simples, um par legado incompleto e um envelope
v1 inválido. Nenhum registro foi importado e nenhuma chave foi criada
durante essas aberturas. O armazenamento anterior continua disponível para
o fluxo atual e para o rollback à 01E.

[Decisão por tipo de dado](../android/PERSISTENCE.md#compatibilidade-e-migração-inicial).

## 9. Evolução para o modo Gerenciado

Uma futura fonte de configurações gerenciadas pode abastecer a seleção do
mesmo motor de reprodução. Autorização do plano de vídeo e credenciais
Standalone permanecem em domínios distintos. A Fase 02A implementa somente
a fonte local e seu armazenamento. API, sincronização, tokens, cadastro de
dispositivo e autorização MediaMTX pertencem a fases posteriores.

## 10. Testes automatizados

| Comando | Resultado | Evidência gerada |
|---|---|---|
| `./gradlew --offline :app:testDebugUnitTest` | **PASS.** 39 aprovados (33 anteriores e 6 novos), 0 falhas, 0 erros, 0 ignorados. | Cinco arquivos `TEST-*.xml` em `app/build/test-results/testDebugUnitTest/`. Suítes de 3, 11, 10, 9 e 6 casos. |
| `./gradlew --offline :app:lintDebug` | **PASS.** 0 erros e 70 avisos. Nenhuma ocorrência adicional em relação à base na mesma execução offline. | `app/build/reports/lint-results-debug.xml`. Comparação por ID e severidade. |
| `./gradlew --offline :app:assembleDebug` | **PASS.** | APK debug validado por AAPT e apksigner. |
| `./gradlew --offline :app:assembleDebugAndroidTest` | **PASS.** | APK de instrumentação gerado para os alvos normal e isolado. |
| `OFFLINE=1 scripts/build/build-apk.sh release` | **PASS.** | APK release-test, SHA-256, identidade e certificado na saída do script. |

As quatro tarefas Gradle foram agrupadas com o wrapper 8.7, JDK
17.0.21.1, cache copiado, daemon descartável e compilador Kotlin em
processo. O sandbox limitou as comunicações do Gradle a loopback. Os
testes JVM exercitaram modelo, validação e AAD em Java. A evidência de SQLite
e Keystore Android vem da instrumentação abaixo.

As tentativas iniciais pararam antes de compilar por restrições ao socket
local do Gradle. As tarefas completaram com loopback IPv4 no sandbox.

## 11. Homologação Android

Modelo verificado por USB `reference Android tablet` (reference Android tablet, referência referência),
API 31. APK debug `net.homepanellite.app.phase02a` e teste
`net.homepanellite.app.phase02a.test`. A cópia descartável recebeu apenas
o sufixo de aplicação para debug. O manifesto do runner foi conferido para
o alvo isolado. Comando de execução a partir do host:

```bash
adb -d shell am instrument -w -e suite standalone \
  net.homepanellite.app.phase02a.test/net.homepanellite.app.CredentialInstrumentation
adb -d shell am instrument -w \
  net.homepanellite.app.phase02a.test/net.homepanellite.app.CredentialInstrumentation
```

| Evidência do runner | Resultado |
|---|---|
| `modelAndReopen` | PASS. CRUD, reabertura, UUID, habilitação, ordenação, origem única e múltiplas. |
| `panelIntegrityAndRollback` | PASS. Painéis vazios e compartilhados, FKs, ordem, cascata e rollback de gravação inválida. |
| `credentialIsolation` | PASS. Mesmo endpoint com pares distintos, ausência de fallback, AAD, rotação e revogação, RTSPS bloqueado e verificação das colunas cifradas. |
| `atomicWritesAndMissingKey` | PASS. Gatilho sintético abortou o update e preservou o par anterior. Chave ausente bloqueou leitura e gravação, sem substituição implícita. |
| `schemaAndLegacyIsolation` | PASS. Versão 1, FKs, downgrade recusado, aberturas repetidas e fixtures legadas preservadas. |
| Runner 01C no pacote isolado | PASS. `legacyIsolation`, `persistenceAndIv`, `recordSwap` e `missingKeyAndRemoval`; chave não exportável de 256 bits. |

O catálogo retornou `passed=5` e `result=PASS`. A regressão da 01C retornou
`result=PASS`. Os dois APKs isolados foram instalados e removidos. A lista
de pacotes e os campos de versão e atualização do aplicativo principal e
dos dois pacotes da 01C foram idênticos antes e depois. Os dados reais
permaneceram fora da instrumentação. As Activities do player e as fixtures
de vídeo ficaram fora da execução.

## 12. Build e desempenho

| Artefato | Bytes | SHA-256 |
|---|---:|---|
| Debug 02A | 13.150.309 | `68cb60a8c1881518aceb3f68ff89eac4b42d41e755519cde56024317a25aca9f` |
| Release-test 02A | 1.627.725 | `375f4541e817b71abd03f5edde6a85cd073f8a2c7388684b11e94ab24cc40c34` |
| Debug isolado 02A | 13.150.313 | `48f411b3db9402fc6b2d6f0735271ff9f7b15058c1bc28e1d93eec29bf50ef42` |
| AndroidTest isolado 02A | 61.582 | `64f20e24e56bbc0a15f5882c2674e7d81b7725f6ef62f3e254dc6dd80df9d805` |
| Release-test histórico 01E | 1.602.189 | `b1a790ecdf2278b3dba55e3280b486bbce405a20e22c39730a23a642171444ed` |
| Release-test base 01E reconstruído | 1.602.189 | `327437f5b0aaa53f953124fec160fec824a9cad54c3bd182384d8bc0f9d404bf` |

O release-test 02A cresceu 25.536 bytes (+1,59%) e ficou abaixo de 5 MiB.
O mapa R8 confirmou a inclusão do repositório. Os 357 conteúdos internos
do APK base reconstruído coincidiram byte a byte com o APK histórico,
apesar da diferença de SHA-256 do contêiner. O lint histórico anotou
74 avisos; a comparação offline no mesmo ambiente deu 70 em ambos,
com os mesmos IDs e contagens.

Os APKs principais conservaram nome CamDeck APP, applicationId e namespace
`net.homepanellite.app`, versionName `0.1.0-alpha.2`, versionCode 2 e
certificado Android Debug SHA-256
`88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620`.
Media3 1.4.1, o Manifest, os recursos visuais e o código do player
coincidem com a base. Não houve benchmark de inicialização, memória ou
reprodução nesta fase. Os APKs principais 02A estão em `artifacts/phase-02a/`,
diretório local ignorado pelo Git.

## 13. Documentação

Criados este relatório, [arquitetura Standalone](../architecture/STANDALONE-ARCHITECTURE.md),
[modelo de dados](../architecture/DATA-MODEL.md),
[ADR 0001](../architecture/decisions/ADR-0001-STANDALONE-PERSISTENCE.md) e
[persistência Android](../android/PERSISTENCE.md).

Atualizados AI-START, ROADMAP, CHANGELOG, especificação do projeto,
estado Android, testes, credenciais, dependências e índice de auditorias.
A divisão 02A–02G está no [ROADMAP](../../ROADMAP.md#fase-02-camdeck-app-standalone).
Nenhum arquivo de legado foi migrado ou removido.

## 14. Rollback

- Git. Com a árvore limpa, `git switch --detach 60c1f4b7e76dadc06e0571febf573117dfb01fa5`
  retorna à base aprovada e conserva os commits locais na branch temporária.
- APK. Com autorização, usar o release-test 01E com a mesma assinatura e
  atualização em lugar se aceita pelo Android. Preservar o sandbox do app.
- Dados. A 01E não abre o catálogo. Conservar o banco e o alias do catálogo
  permite retomar com um APK compatível com o esquema 1. As preferências e
  aliases anteriores permanecem utilizáveis no fluxo 01E.

## 15. Pendências

| Categoria | Estado |
|---|---|
| Bloqueadores da revisão 02A | Nenhum identificado nos gates executados. |
| Riscos residuais | Perda da chave do catálogo, replay de snapshot completo, caminho sensível na preferência antiga e falta de medições com uso representativo. Os avisos de Gradle, Kotlin Gradle Plugin e Guava exigem hardening antes da distribuição pública. |
| Decisões humanas | Revisão da branch, autorização de push/integração, eventual atualização do APK principal e autorização de fase. |
| Melhorias futuras | Validar volumes de catálogo quando houver um fluxo de cadastro e reavaliar a regra R8 temporária após sua integração. |

## 16. Próxima etapa

Fase 02B — Cadastro básico persistente e integração com o player, após
autorização humana. A Fase 03 — MediaMTX Gateway segue na ordem da Alpha.

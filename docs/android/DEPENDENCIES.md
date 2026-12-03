# Dependências Android

Inventário e consulta em **26/11/2026**. A fonte de versões é
`android/build.gradle.kts`, `android/app/build.gradle.kts`,
`android/gradle/wrapper/gradle-wrapper.properties` e o grafo resolvido pelo
Gradle. O módulo compila para JVM 17 e usa Platform 35, Build-Tools 35.0.0,
minSdk 31 e targetSdk 34.

A Fase 06A atualizou Media3 de 1.4.1 para 1.8.0 e `compileSdk` de 34 para 35.
A justificativa é objetiva: o `RtpH265Reader` 1.4.1 não implementa Aggregation
Packet (AP) de H265 e lançava `UnsupportedOperationException` com a câmera real.
A implementação `processAggregationPacket` existe desde a 1.5.0; foi adotada a
1.8.0, estável atual, que exige `compileSdk` 35. O `targetSdk`, o versionCode,
o versionName e a assinatura foram preservados.

O Wrapper baixa do repositório de distribuições Gradle. Plugins resolvem em
Google Maven, Maven Central e Gradle Plugin Portal. O aplicativo resolve em
Google Maven e Maven Central, com `FAIL_ON_PROJECT_REPOS`. `assembleRelease`
usa R8 e shrinker de recursos. A versão de teste é assinada com a chave debug.

## Componentes e manutenção

| Componente | Versão | Finalidade e dependências relevantes | Licença | Resultado da consulta | Manutenção | Risco e recomendação |
|---|---|---|---|---|---|---|
| Gradle Wrapper e engine | 8.7 | Automação de build, distribuição e cache. O Gradle reporta Kotlin embarcado 1.9.22. | Apache-2.0 | Versão no intervalo de avisos de resolução, temporários, cache/daemon e registro de daemons. Ver abaixo. | Projeto ativo. 8.7 é uma linha antiga. | Alto para a cadeia de build. Planejar Wrapper/AGP compatíveis e pin de SHA-256. |
| Android Gradle Plugin | 8.5.2 | Compilação Android, recursos, D8/R8, lint e empacotamento. | Apache-2.0 no plugin aberto. SDK e ferramentas seguem os termos de seus pacotes. | A coordenada Maven consultada não teve retorno no OSV. A árvore dos plugins de build não foi consultada integralmente. | Projeto ativo. 8.5.2 é uma linha antiga. | Alto pela interação com Gradle, SDK, Kotlin, lint e R8. Atualizar em etapa própria. |
| Kotlin Gradle Plugin | 1.9.24 | Compilação Kotlin do módulo. | Apache-2.0 | CVE-2026-53914, ligado a metadados do cache de build. | Projeto ativo. 1.9 é linha legada. | Alto pela troca de compilador e compatibilidade com AGP. Validar em host dedicado e cache confiável. |
| Kotlin stdlib/JVM | 1.9.24 | Runtime. São resolvidos `stdlib-common` 1.9.24 e bridges `jdk7/jdk8` 1.8.0. | Apache-2.0 | Sem retorno nas coordenadas consultadas no OSV. O CVE do plugin não foi atribuído à stdlib. | Projeto ativo. Linha antiga. | Médio. Comparar grafo e APK ao atualizar o plugin. |
| Core KTX e Core | 1.13.1 | Extensões Android, inset APIs, componentes de núcleo e annotations. | Apache-2.0 | Sem retorno nas coordenadas consultadas no OSV. | AndroidX ativo. | Médio. Revalidar layouts, Manifest merged, API 31 e SDK exigido. |
| AppCompat e AppCompat Resources | 1.7.0 | Activities, temas, widgets. Usa Activity 1.7.0, Fragment 1.5.4 e Lifecycle 2.6.2. | Apache-2.0 | Sem retorno nas coordenadas consultadas no OSV. | AndroidX ativo. | Médio. Revalidar tema fullscreen, IME, Voltar e foco. |
| Media3 ExoPlayer e RTSP | 1.8.0 | MediaCodec, RTP/RTSP e `RtpH265Reader` com Aggregation Packet (AP). `common`, `container`, `datasource`, `database`, `decoder` e `extractor` na mesma versão. | Apache-2.0 | Sem retorno nas coordenadas consultadas no OSV ou no painel de advisories do projeto. Guava transitiva tem aviso próprio. | Media3 ativo. 1.8.0 exige `compileSdk` 35. | Atualização justificada pela falha H265 AP real; validar H264/H265, reconexão e RTSP após cada atualização. |
| Guava Android | 33.3.1-android | Transitiva de Media3 Common 1.8.0. `failureaccess` e `listenablefuture` resolvidos pelo grafo. | Apache-2.0 | Consulta OSV não foi repetida nesta atividade; a versão é mais nova que a 33.0.0 anterior. O app não implementa desserialização Java de dados externos. | Projeto ativo. | Médio. Confirmar faixa Android corrigida e validar o grafo e a reprodução após a atualização. |
| AndroidX auxiliares | Ver abaixo | Inicialização, perfil, persistência de estado, animações suportadas pela UI e metadados. | Apache-2.0 | Sem retorno nas coordenadas consultadas no OSV. | Linhas com cadências diferentes. | Médio. Avaliar em conjunto com Core, AppCompat ou Media3 conforme a origem. |
| Kotlinx Coroutines | 1.6.4 | Runtime transitivo Android/JVM. | Apache-2.0 | Sem retorno nas coordenadas consultadas no OSV. | Projeto ativo. Linha antiga. | Médio. Acompanhar o grupo Kotlin e validar o grafo. |
| JUnit 4 e Hamcrest Core | 4.13.2 / 1.3 | Asserções e execução JVM. Hamcrest é transitivo de JUnit. | EPL-1.0 / BSD-3-Clause | CVE-2020-15250 de JUnit corrigido desde 4.13.1. A consulta OSV não retornou avisos para as versões usadas. | JUnit 4 em manutenção. Hamcrest 1.3 é linha antiga. | Baixo, escopo de teste. O runner do Gradle dispensa plugins adicionais. |

Fontes upstream: [AGP 8.5](https://developer.android.com/build/releases/past-releases/agp-8-5-0-release-notes),
[Kotlin](https://kotlinlang.org/docs/security.html),
[AppCompat](https://developer.android.com/jetpack/androidx/releases/appcompat),
[Core](https://developer.android.com/jetpack/androidx/releases/core),
[Media3](https://developer.android.com/jetpack/androidx/releases/media3),
[segurança Media3](https://github.com/androidx/media/security) e
[JUnit GHSA-269g-pwp5-87pp](https://github.com/junit-team/junit4/security/advisories/GHSA-269g-pwp5-87pp).

## Transitividade e conteúdo dos APKs

- `androidx.media3:media3-exoplayer-hls:1.8.0` adiciona parser e fonte HLS à
  versão do Media3 já usada pelo player RTSP. A fonte de dados usa TLS da
  plataforma e restringe origem e caminho antes de enviar o bearer.

- UI e estado. Annotation / Annotation JVM 1.6.0, Annotation Experimental
  1.4.0, Arch Core 2.2.0, Collection 1.2.0, SavedState 1.2.1, Startup 1.1.1,
  Emoji2 1.3.0, ProfileInstaller 1.3.1, Tracing 1.0.0, ResourceInspection 1.0.1,
  CursorAdapter, CustomView, DrawerLayout, Interpolator, Loader e ViewPager
  1.0.0, VectorDrawable e Animated 1.1.0 e VersionedParcelable 1.1.1.
- Outros artefatos transitivos. ExifInterface 1.3.6, Concurrent Futures 1.1.0
  e JetBrains Annotations 13.0. A BOM de coroutines 1.6.4 e os constraints
  Media3 coordenam versões. Na Fase 06A, Media3 1.8.0 resolve Guava
  33.3.1-android.
- Os manifests mesclados declaram AndroidX Startup, Emoji2, Lifecycle e
  ProfileInstaller. Ambos os APKs contêm classes de Media3 e AndroidX,
  com redução e ofuscação no release-test. A inspeção ZIP contou quatro
  DEX no debug, um DEX no release-test e nenhuma entrada `lib/*.so`
  nas duas variantes. O mapeamento R8 confirma classes de Guava e Media3
  RTSP no release-test.
  Gradle, AGP, JUnit e Hamcrest ficam fora do runtime do aplicativo.
- Conferir o grafo de cada variante com `./gradlew :app:dependencies
  --configuration debugRuntimeClasspath` e `releaseRuntimeClasspath`, a
  partir de `android/`. O grafo de resolução, os metadados ZIP e o DEX
  têm granularidades distintas após o shrinker. A auditoria não produziu
  uma SBOM por classe do release.

## Avisos verificados e aplicabilidade

A consulta ao [OSV querybatch](https://google.github.io/osv.dev/api/#tag/api/operation/OSV_QueryBatch)
enviou 62 pares públicos de coordenada Maven e versão, incluindo runtime
resolvido e as ferramentas/testes principais. Retornou três coordenadas com
avisos. Os advisories do fabricante foram conferidos em separado. Ausência de
retorno indica o alcance da consulta, inclusive quando a coordenada não é
indexada na base. A árvore completa dos plugins e a plataforma Android do
dispositivo não integram a consulta.

- **Gradle 8.7.** OSV retornou GHSA-mqwm-5m85-gmcv e GHSA-w78c-w6vf-rw82.
  A investigação da Fase 01C abaixo detalha as faixas, condições de aplicação
  e versões corrigidas nos avisos upstream.
- **Kotlin Gradle Plugin 1.9.24.** CVE-2026-53914 abrange a versão
  configurada. O relatório de segurança trata o cenário de cache como
  restrição para consumir artefatos não confiáveis em build. [JetBrains](https://www.jetbrains.com/privacy-security/issues-fixed/),
  [registro revisado GHSA-r937-wjx7-w2jp](https://github.com/advisories/GHSA-r937-wjx7-w2jp).
- **Guava 33.0.0-android.** GHSA-xxph-c9ww-hj94 trata consumo de memória
  na desserialização de coleções. Há correspondência por pacote e versão.
  O inventário não estabeleceu um caminho de dados RTSP até essa operação.
  [Registro revisado GHSA-xxph-c9ww-hj94](https://github.com/advisories/GHSA-xxph-c9ww-hj94).

## Estratégia de atualização

1. Separar a atualização da infraestrutura de build. Escolher versões
   compatíveis de Wrapper, AGP, JDK e Kotlin que cubram os avisos, fixar
   checksum de distribuição e avaliar verificação de dependências. Validar em
   cache isolado, com testes, lint, Manifest merged e ambos os APKs.
2. Tratar Media3 e Guava em revisão própria. Comparar classes, permissões,
   codecs, estabilidade RTSP, 1/2/4 streams, 720p/1440p, CPU, PSS, temperatura
   e soak em hardware de baixo custo autorizado.
3. Atualizar Core/AppCompat separadamente com foco em Manifest, APIs do SDK e
   compatibilidade de UI. Repetir a consulta das transitivas e documentar
   licenças e hashes antes de promover artefatos.

## Investigação dirigida da Fase 01C

Consulta histórica em **25/11/2026**. O Wrapper fixou Gradle 8.7, o build
aplicou Kotlin Gradle Plugin 1.9.24 e o grafo `releaseRuntimeClasspath`
confirmou `media3-exoplayer[-rtsp]:1.4.1 → media3-common:1.4.1 →
guava:33.0.0-android`. Nenhuma versão foi alterada naquela atividade. A Fase
06A atualizou Media3 para 1.8.0 e Guava para 33.3.1-android; os riscos
históricos de Gradle e Kotlin permanecem.

### Tempo de build

A severidade nesta tabela é a publicada pelo mantenedor. O build da 01C
usou cache local, isolamento de rede e um diretório Gradle descartável.
A recomendação é validar em atividade própria uma atualização compatível
com AGP, JDK e Kotlin. Para o conjunto abaixo, as linhas corrigidas do
Gradle são 8.14.8 e 9.9.2, ou posteriores. Nenhuma dependência foi atualizada
no encerramento.

| Advisory | Componente instalado | Correção publicada | Escopo e APK | Severidade | Alcance no LiveDock | Mitigação e recomendação |
|---|---|---|---|---|---|---|
| [GHSA-mqwm-5m85-gmcv](https://github.com/gradle/gradle/security/advisories/GHSA-mqwm-5m85-gmcv), [GHSA-w78c-w6vf-rw82](https://github.com/gradle/gradle/security/advisories/GHSA-w78c-w6vf-rw82) | Gradle 8.7 | 8.14.4 / 9.3.0 | Build; ausente | Alta | Resolução online pode buscar outro repositório após falha de rede ou DNS. O projeto declara vários repositórios e não fixa a verificação de conteúdo. | Manter cache confiável e build offline quando possível. Avaliar filtros e verificação de dependências na atualização. |
| [GHSA-j5m7-59rp-24f5](https://github.com/gradle/gradle/security/advisories/GHSA-j5m7-59rp-24f5) | Gradle 8.7 | 8.14.6 / 9.8.1 | Build; ausente | Alta | Resolução online pode continuar após erro de TLS no repositório. O build homologado foi offline. | Restringir fontes e validar verificação de artefatos com a atualização. |
| [GHSA-xwqc-3h47-hg64](https://github.com/gradle/gradle/security/advisories/GHSA-xwqc-3h47-hg64), [GHSA-mvvg-497x-hmj8](https://github.com/gradle/gradle/security/advisories/GHSA-mvvg-497x-hmj8) | Gradle 8.7 | 8.14.6 / 9.8.1 | Build; ausente | Alta | Requer acesso de outro processo local ao canal do daemon ou worker. Relevante em hosts compartilhados; exploração não testada. | Isolar o ambiente local de execução e priorizar a atualização antes de usar um host compartilhado. |
| [GHSA-gqrr-4j89-5267](https://github.com/gradle/gradle/security/advisories/GHSA-gqrr-4j89-5267), [GHSA-pcp8-98xm-c6pr](https://github.com/gradle/gradle/security/advisories/GHSA-pcp8-98xm-c6pr) | Gradle 8.7 | 8.14.7 / 9.9.1 | Build; ausente | Alta | Exige registro de daemon manipulado ou obsoleto. O projeto não aponta para outro registro; a 01C usou diretório Gradle descartável e daemon de uso único. | Usar registro privado, evitar builds de fontes não confiáveis e atualizar o Wrapper. |
| [GHSA-3cfg-jpcr-gfp3](https://github.com/gradle/gradle/security/advisories/GHSA-3cfg-jpcr-gfp3) | Gradle 8.7 | 8.14.7 / 9.9.1 | Build; ausente | Crítica | Exige catálogo de versões não confiável. A árvore atual não declara nem importa catálogo. | Evitar catálogos externos até validar a atualização. |
| [GHSA-99wf-vhq9-wm2x](https://github.com/gradle/gradle/security/advisories/GHSA-99wf-vhq9-wm2x) | Gradle 8.7 | 8.14.8 / 9.9.2 | Build; ausente | Alta | Requer TestKit em contexto que use temporário compartilhado. Não há uso de TestKit na configuração consultada; o aviso exclui macOS com temporário por usuário. | Manter diretório por usuário ou job se adotar TestKit e validar a atualização. |
| [GHSA-7f7r-77ff-fr6f](https://github.com/gradle/gradle/security/advisories/GHSA-7f7r-77ff-fr6f) | Gradle 8.7 | 8.14.8 / 9.9.2 | Build; ausente | Alta | Exige verificação de dependências e resolução de snapshot transitivo mutável. A configuração atual não tem verificação habilitada nem repositório de snapshots declarado. | Ativar a verificação com Gradle corrigido e manter dependências fixadas. |
| [GHSA-4mf6-7pm2-6wm8](https://github.com/gradle/gradle/security/advisories/GHSA-4mf6-7pm2-6wm8) | Gradle 8.7 | 8.14.8 / 9.9.2 | Build; ausente | Alta | Exige resolução ou publicação de dependências por SFTP. O projeto usa repositórios HTTPS oficiais. | Manter HTTPS e reavaliar verificação de host se algum repositório SFTP for adotado. |
| [GHSA-35pj-rg5r-8rpv](https://github.com/gradle/gradle/security/advisories/GHSA-35pj-rg5r-8rpv) | Gradle 8.7 | 8.14.8 / 9.9.2 | Build; ausente | Alta | Exige outro usuário local com acesso ao diretório do registro na criação. Risco de host compartilhado; exploração não testada. | Usar diretório Gradle acessível só ao usuário do build e atualizar. |
| [GHSA-465q-w4mf-4f4r](https://github.com/gradle/gradle/security/advisories/GHSA-465q-w4mf-4f4r) | Gradle 8.7 | 8.12.1 | Build; ausente | Alta | Afeta somente 8.12. | Evitar a versão 8.12 na atualização. |
| [CVE-2026-53914 / GHSA-r937-wjx7-w2jp](https://github.com/advisories/GHSA-r937-wjx7-w2jp) | Kotlin Gradle Plugin 1.9.24 | 2.4.20 pelo fornecedor; primeiro Maven corrigido em 2.4.20-Beta1 | Build; plugin ausente | Moderada (6,7, JetBrains) | Execução de código requer metadados de cache de build não confiáveis. A configuração não define cache remoto. A stdlib empacotada tem outro escopo. | Manter cache confiável e avaliar Kotlin 2.4.20 com a matriz AGP, JDK e R8. |

### Runtime

| Advisory | Componente instalado | Correção publicada | Escopo e APK | Severidade | Alcance no LiveDock | Mitigação e recomendação |
|---|---|---|---|---|---|---|
| [CVE-2026-102554 / GHSA-xxph-c9ww-hj94](https://github.com/google/guava/security/advisories/GHSA-xxph-c9ww-hj94) | Guava 33.0.0-android | [33.7.2-android](https://github.com/google/guava/releases/tag/v33.7.2) | Runtime; classes Guava confirmadas no R8 | Moderada (5,9, mantenedor); alta (8,2, [GitHub Advisory Database](https://github.com/advisories/GHSA-xxph-c9ww-hj94)) | Consumo de memória exige desserialização Java de uma coleção afetada a partir de bytes não confiáveis. A árvore do app não abre `ObjectInputStream` e o fluxo RTSP examinado usa texto e enquadramento RTP. O alcance transitivo no APK permanece indeterminado. | Evitar desserialização Java de dados externos. Avaliar a atualização isolada da Guava e de `failureaccess` 1.0.3 e revisar grafo, R8, API 31, Basic, Digest e reconexões. |

A revisão documental de 25/11/2026 incluiu os quatro avisos publicados
pelo Gradle em 19/11/2026. A presença de código Guava no APK confirma
a dependência. O alcance transitivo indeterminado permanece como risco
residual. Nenhuma vulnerabilidade alta ou crítica foi demonstrada como
explorável no fluxo do LiveDock avaliado.

## Fase 01D

Nenhuma dependência foi adicionada, removida ou atualizada. O build e os
benchmarks usaram o grafo já aprovado na 01C: Media3 1.4.1, Guava
33.0.0-android, Kotlin Gradle Plugin 1.9.24 e Gradle 8.7. Os riscos e as
mitigações acima permanecem aplicáveis. A fase não alterou o APK para melhorar
indicadores de desempenho.

## Fase 01E

Nenhuma dependência foi adicionada, removida ou atualizada. O motor continuou em
Media3 1.4.1, com o mesmo grafo da 01D. Os riscos de Gradle, Kotlin Gradle
Plugin e Guava permanecem para uma atividade específica de atualização e
hardening antes de distribuição pública. A Fase 01E não é uma auditoria
definitiva de segurança de todas as dependências.

## Fase 02A

O catálogo usa SQLite e Android Keystore da plataforma. A Fase 02A não
adicionou nem atualizou dependências de produção ou teste. Os riscos de
Gradle, Kotlin Gradle Plugin e Guava registrados na 01C continuam pendentes.
O hardening e a validação correspondente são requisitos antes da
distribuição pública ou do uso de CI compartilhado sem isolamento adequado.

## Fase 07A

A revisão de dependências da Alpha usou `osv-scanner` 2.7.1 offline com bases
OSV Maven e npm atualizadas em 26/11/2026, além da árvore de runtime do APK.

Resultados:

- o APK release-test resolve `com.google.guava:guava:33.3.1-android` e
  `failureaccess:1.0.2`; o aviso CVE-2026-102554 / GHSA-xxph-c9ww-hj94
  permanece na faixa afetada;
- `org.jetbrains.kotlin:kotlin-gradle-plugin:1.9.24` permanece afetado por
  CVE-2026-53914; o plugin não é empacotado no APK;
- HLS.js 1.7.4, HTMX 2.0.4, os componentes AndroidX/Media3 e o runtime Go do
  Server não retornaram avisos nas bases consultadas;
- o APK não abre `ObjectInputStream` para dados de câmera, servidor, arquivo ou
  rede, então a condição de deserialização da Guava não foi demonstrada como
  alcançável;
- o build usou cache Gradle local e não importou cache remoto de terceiros.

Nenhuma dependência foi atualizada na Fase 07A. Guava 33.7.2 e Kotlin 2.4.20
exigem uma atualização coordenada com Media3, AGP, R8 e validação em dispositivo.
O risco permanece registrado para a revisão de distribuição pública.

O APK final da Alpha tem 1.864.199 bytes, SHA-256
`70fe8d0c405a9576ea97a3088454d600bb770a86f8d82da6aa203d0636adf689`,
57 testes JVM aprovados, 0 falhas/erros e lint com 0 erros e 100 avisos.

## Alpha.3C: atualização de APKs

A Alpha.3C não adicionou dependência de runtime ao APP. O download usa
`HttpsURLConnection` da plataforma, o hash usa `MessageDigest`, a verificação de
pacote usa `PackageManager`/`PackageInfo` e a abertura do instalador usa
`FileProvider` do AndroidX Core já presente. Nenhum `buildConfig` adicional ou
dependência criptográfica foi adicionado; a assinatura é validada pelo Android.

O Server adicionou `github.com/shogo82148/androidbinary` v1.0.6 (MIT, sem
dependências transitivas de runtime) para interpretar AndroidManifest.xml
binário e promoveu `golang.org/x/sys` a dependência direta para `Statfs`. A
arquitetura simplificada não valida assinatura no Server, portanto não há parser
v2/v3 nem dependência criptográfica adicional. `govulncheck` não reportou
vulnerabilidades e `go mod verify` passou. O certificado oficial e o pin
continuam no processo de release; a identidade do aplicativo instalado é a
referência no Android. Ver
[Android updates](../architecture/ANDROID-UPDATES.md).

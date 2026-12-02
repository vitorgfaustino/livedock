# Fase 01C — Credenciais e segurança RTSP

**Estado em 25/11/2026. FASE 01C — APROVADA COM RESSALVAS E INTEGRADA
EM DEVELOP PELO PR #3 (`9f7fa6f`).**

O CamDeck vincula a credencial cifrada ao endpoint autorizado, mantém o
armazenamento antigo isolado e suspende apenas a sessão afetada por um
401 conclusivo ou violação da política RTSP. No APK final, o reference Android tablet
reproduziu origens Basic e Digest em paralelo, recuperou uma origem
autenticada após interrupção e rejeitou redirecionamento. A instrumentação
isolada verificou o Android Keystore. A matriz tem 17 cenários PASS e dois
BLOCKED, referentes a RTSPS, que a stack atual rejeita antes de abrir uma
conexão. Nenhum bloqueador funcional de isolamento apareceu nos cenários
executados. RTSP continua em claro, e compatibilidade com câmeras e
variações de protocolo além das fixtures permanece em aberto.

## Modelo de ameaças

| Ativo e fronteira | Ameaça | Controle previsto |
|---|---|---|
| Campos da interface → sessão | A edição do destino leva usuário ou senha de outra origem | Vincular a sessão ao endpoint completo, descartar os campos de credenciais ao editar a URL e exigir associação explícita |
| Preferências → Android Keystore → sessão | Leitura de senha, troca de registros entre origens, reutilização de IV, perda da chave ou corrupção | AES-256-GCM, IV novo gerado pelo provedor, tag de 128 bits, AAD com versão e identidade; preservar registros em falha |
| Estado legado → implementação nova | A última URL e um registro global são tratados como evidência de associação | Isolar registros legados sem leitura ou uso automáticos; pedir configuração explícita |
| App → Media3 → servidor RTSP | Redirecionamento, pistas secundárias de outro destino, resposta 401 e credenciais reaplicadas | Limitar o canal da sessão ao destino autorizado, rejeitar redirecionamentos e suspender o slot em falhas conclusivas |
| Rede local → app | Basic em claro, observação de vídeo e metadados, DNS ou destino comprometido, TLS inválido ou downgrade | Rejeitar RTSPS sem TLS funcional; documentar o risco do RTSP em rede aberta e exigir TLS validado em qualquer suporte futuro |
| App → logs, backup, Intents e estado Android | Senha, URL, query ou mensagens do servidor atravessam os limites do processo | Omitir dados sensíveis em diagnósticos, excluir campos do estado salvo, preservar exclusões de backup e restringir a entrada à interface local |
| App → distribuição gerenciada futura | Segredos de câmeras atravessam a fronteira do servidor | Segregar credenciais originais, acesso temporário ao plano de vídeo e identidade do dispositivo |

O endereço de rede selecionado pelo usuário continua sendo uma fronteira de
confiança. RTSP em claro não autentica o servidor nem protege o transporte.
Android Keystore limita a exportação da chave conforme as capacidades do
dispositivo. Firmware, dispositivo com root, processo comprometido, teclado e
serviços de acessibilidade autorizados têm acesso potencial a dados em uso.
A fase não cobre proteção visual contra captura ou overlays.

## Implementação e achados

| ID | Severidade | Evidência | Correção e estado |
|---|---|---|---|
| 01C-01 | HIGH | A grade carregava um par global e recompunha as URLs de todos os players. A tela individual pré-preenchia esse par antes de o destino ser editado. | Busca por origem canônica na tela individual e em cada slot. Removidos o carregamento e o fallback globais. |
| 01C-02 | MEDIUM | O armazenamento anterior tratava o par como dois ciphertexts sem AAD de origem. Uma falha de leitura apagava as preferências e a operação de decifrar também podia criar chave. | Registro único versionado, AAD vinculada ao endpoint, chave dedicada e leitura sem geração ou exclusão. Legado preservado. |
| 01C-03 | MEDIUM | O Media3 1.4.1 pode mudar a URI e o userinfo da sessão em respostas 301 e 302. A URI de pista também pode ser absoluta. A mudança é confirmada no código da versão fixada. O envio do par original após redirecionamento não foi demonstrado. | Rejeição de respostas 3xx antes de chegarem ao player e validação de destinos do controle RTSP. |
| 01C-04 | MEDIUM | O app aceitava `rtsps://` na entrada com uma stack cujo socket padrão não estabelece TLS. | Rejeição explícita antes de abrir o socket. Suporte a RTSPS continua pendente. |
| 01C-05 | MEDIUM | Antes da fase, erro conclusivo de autenticação usava o mesmo caminho de reconexão que I/O transitório. | Suspensão do player afetado para 401 conclusivo e erros de desafio reconhecidos. Outros slots continuam independentes. |
| 01C-06 | MEDIUM | Os diagnósticos do Media3 podem carregar dados do servidor em exceções. O app anterior só filtrava suas próprias linhas de log. | Desativado o logger do Media3 neste processo. Diagnósticos do CamDeck usam códigos, classes de erro e mensagens fixas. |
| 01C-07 | MEDIUM | Basic via RTSP em claro expõe o par a quem observa a sessão. Digest também deixa o vídeo sem cifragem. | Risco residual do protocolo. A fase mantém RTSP convencional e documenta requisitos para TLS futuro. |

A implementação mantém `homepanel`, `homepanel_credentials` e o alias
legado. Os registros v1 ficam em `homepanel_credentials_by_source_v1`, fora do
arquivo que o APK 01B pode limpar. A identidade lógica Standalone é derivada
do endpoint completo e serve de referência para um registro por origem. Uma mudança de esquema,
host, porta efetiva, caminho ou query seleciona outro registro. Conexões e
reconexões operam sobre o snapshot do slot, com a mesma associação durante
maximização e restauração. O modelo futuro mantém credenciais e tokens de
sessão gerenciada no âmbito do plano de vídeo autorizado. O servidor retém
os segredos originais das câmeras. [Credenciais](../android/CREDENTIALS.md).

As preferências legadas guardavam o par e a última URL em operações
independentes. A fase conserva o ciphertext e a chave antiga sem ler o par,
inclusive quando apenas um campo existe ou está corrompido. Ao encontrar
o legado, a tela principal indica que cada origem precisa de configuração.
Nenhuma escrita de migração ocorre ao abrir o app. Uma nova associação grava
somente o registro v1 correspondente.

A aplicação usa AES-256-GCM com IV aleatório de 96 bits fornecido pelo
Android Keystore, tag de 128 bits e AAD com versão, identidade e endpoint.
A chave é gerada sob o alias dedicado, com uso restrito a GCM para cifrar e
decifrar. Uma chave ausente com registros v1 impede regeneração implícita.
O teste em pacote isolado no reference Android tablet verificou geração, AES-256,
não exportabilidade da chave, cifragem, leitura, IV diferente em operações
independentes, troca de registros, perda simulada do alias e remoção por
origem. A API retornou nível 1 para a chave da fixture, correspondente a
TEE. O resultado é específico para a chave temporária gerada pelo
runner. O nível de proteção das chaves do APK principal, inclusive o
alias legado, não foi medido. Reinicialização do tablet e persistência
de v1 após atualização do APK principal ficaram fora do teste.
[Android KeyProperties](https://developer.android.com/reference/android/security/keystore/KeyProperties#SECURITY_LEVEL_TRUSTED_ENVIRONMENT).

## Git e base

A branch foi criada a partir de `origin/develop` após `git fetch origin`.
`git ls-remote --symref origin HEAD` confirmou `develop` como default e
`b36c4b62d7b6e55f26657f198a936941a235627f` como HEAD. O merge do PR #2,
a fundação `2587b57`, o fechamento 01A `1c840f3` e o HEAD aprovado
01B `80bfb7d` foram verificados por ancestralidade. O requisito documental
complementar da 01D veio pelo commit `80bfb7d`. A árvore inicial estava
limpa. A branch de trabalho é `agents/phase-01c-rtsp-security`. A
implementação homologada está em `6d86c2e9f8abb36ef3a7c521ecd239a3d816b8fb`.
O commit documental `ab3e766f412fe6618718710f43ecbe99f7db2a4b`
registra a evidência. A revisão de encerramento manteve o código, as
dependências e o artefato homologado.

## Testes automatizados e build

| Comando | Resultado |
|---|---|
| `./gradlew :app:testDebugUnitTest` | 33 aprovados, 0 falhas, 0 erros, 0 ignorados. 23 anteriores e 10 novos. |
| `./gradlew :app:lintDebug` | 0 erros, 70 avisos offline. A 01B registrou 73 em lint online. |
| `./gradlew :app:assembleDebug` | Sucesso. APK debug com 13.224.735 bytes. |
| `./gradlew :app:assembleDebugAndroidTest` | Sucesso. O runner foi exercitado em cópia debug com ID de teste isolado. |
| `scripts/build/build-apk.sh release` | Sucesso. APK release-test com 1.602.189 bytes, 24.620 acima da 01B e abaixo da meta de 5 MiB. |
| `./gradlew :app:dependencyInsight --configuration releaseRuntimeClasspath --dependency guava` | Sucesso. Confirmados Media3 1.4.1 e Guava 33.0.0-android. |
| `adb shell am instrument -w <pacote-isolado>.test/net.homepanellite.app.CredentialInstrumentation` | PASS para legado, persistência/IV, troca de registros, perda de chave e remoção. Nível da chave 1. |

O build usou JDK 17, Wrapper 8.7 e SDK Android 34, em cópia descartável e
com resolução offline. O SDK emitiu aviso de versão de XML 4 para uma
ferramenta que reconhece até 3. A primeira tentativa no sandbox não conseguiu
reservar a porta local do Gradle. A repetição em IPv4, com comunicação
restrita ao loopback, completou as tarefas. Os relatórios XML e as saídas de
build ficam fora do Git.

| Variante | SHA-256 | Estado |
|---|---|---|
| Debug | `b81840377e0193eaf7fa3a2ec35969315cefb07bd8c1beedbb064ce951afca6d` | Gerado para validação. A instrumentação usou uma cópia debug com pacote separado. |
| Release-test 01C | `281f27cc4760511e08eabb422df957127ea8f4bd6cb44876c00d4d6663bb0fb6` | Instalado in-place. SHA-256 do APK instalado conferido no reference Android tablet. |
| Release-test anterior 01B | `6a00f53a8d5bfd998bf6745a0efdece63026480882957c28d3470ff2b93cb47b` | Backup local ignorado. SHA-256 confirmado antes da substituição. |

O release-test exibe **CamDeck APP**, pacote e namespace
`net.homepanellite.app`, versionName `0.1.0-alpha.2` e versionCode `2`.
A assinatura debug usa o certificado de SHA-256
`88fe11289470a56169eca3555389e498a28a67d9a5af155d32a3c9adcbbc0620`,
compatível com a instalação anterior. O teste não enfraqueceu a variante
release-test para ler seu armazenamento.

## Dependências

A [auditoria de dependências](../android/DEPENDENCIES.md#investigação-dirigida-da-fase-01c)
registra os identificadores, faixas atingidas, versões corrigidas,
precondições, presença no APK e recomendações. Gradle 8.7 e Kotlin Gradle
Plugin 1.9.24 afetam a estação de build. Guava 33.0.0-android é transitiva
do Media3 Common e aparece no APK. O caminho de desserialização Java
descrito no aviso da Guava não foi associado por evidência ao tráfego RTSP
do CamDeck. As propostas de atualização ficam sujeitas a aprovação e
validação próprias.

## Privacidade e limites da verificação

A análise de código e do manifesto cobre as duas telas, a entrada por Intents,
os campos com `saveEnabled=false`, a preferência privada e a exclusão de
backup em nuvem e transferência de dados na API 31. A tela principal é
exportada para o launcher. A grade permanece interna e é aberta com Intent
sem extras. A atividade não recebe origens por deep link. O app não grava
a URI autenticada em arquivos nem usa clipboard para transferir credenciais.
O teste de armazenamento lê apenas os arquivos da variante debug isolada.
O APK release-test foi inspecionado estaticamente e seus logs de teste
foram filtrados por processo e por marcadores sintéticos. O teste não
cobre restauração OEM, tráfego real, dumps de memória, firmware, teclado,
acessibilidade ou outras aplicações do dispositivo.

As fixtures de rede reutilizam H.264 sintético da 01B, em listeners somente
loopback, com transporte TCP intercalado e USB por `adb reverse`. Usam
origens anônima, Basic e Digest e credenciais independentes. Para repetir,
iniciar uma instância da fixture por porta, encaminhar apenas as portas de
teste, cadastrar as URLs sintéticas na grade e verificar primeiro frame,
método de autenticação e estado de cada slot. A fixture registra resultado
do desafio sem imprimir o valor de Authorization. Desligar os listeners e
remover apenas os encaminhamentos criados nesta atividade ao finalizar.
Os scripts, evidências e APKs da atividade ficam em diretório ignorado.

## Documentação e rollback

Foram criados este relatório, [Credenciais](../android/CREDENTIALS.md) e
[Compatibilidade RTSP](../android/RTSP-COMPATIBILITY.md). Foram atualizados
o estado Android, testes, recuperação, dependências, especificação
arquitetural, AI-START, roadmap, changelog e política de segurança.

O rollback em Git pode ser feito por `git revert` dos commits da 01C
na branch temporária, em ordem inversa. Para rollback de APK autorizado,
verificar o backup 01B pelo SHA-256 e pelo certificado da tabela e usar
atualização in-place com `adb install -r <apk-01b>`. Os APKs têm mesmo
pacote, versão e certificado. O rollback do APK mantém as preferências
existentes e os aliases; a versão 01B usa a política antiga para a dupla
legada e ignora o arquivo v1. Reabrir a versão antiga pode expor a antiga
credencial global nas origens configuradas. Usar destinos sintéticos ou
anônimos ao validar o rollback. O APK 01B fica reservado para diagnóstico
e recuperação interna mediante autorização. A volta ao comportamento
global o torna inadequado para distribuição. O encerramento preservou o
APK instalado e os registros cifrados legados e v1.

O proprietário autorizou exclusivamente a publicação da branch temporária
no Gitea privado e a abertura do PR para `develop`. O merge depende de
aprovação humana. O início da 01D e mudanças nas dependências exigem
autorizações próprias.

## RTSP e RTSPS

| Protocolo | Autenticação | Suporte da biblioteca | Testado | Resultado | Limitação |
|---|---|---|---|---|---|
| RTSP | Anônima | Sim | reference Android tablet, release-test | PASS | H.264 com TCP intercalado na fixture |
| RTSP | Basic | Sim, por desafio | reference Android tablet, release-test | PASS | Credencial em Base64 sobre TCP em claro |
| RTSP | Digest | Sim, MD5 legado | reference Android tablet, release-test | PASS | Perfil RFC 2069; mídia e metadados em claro |
| RTSP | Outros mecanismos | Fora da implementação | Código e classificação JVM | PARTIAL | Ausência de homologação em dispositivo com desafio de mecanismo diferente |
| RTSPS | Qualquer | Sem TLS efetivo na stack | Bloqueio de entrada no reference Android tablet | BLOCKED para sessão TLS | Comportamento de certificados depende de stack com TLS |

O app bloqueia RTSPS antes de abrir a conexão e mantém o esquema informado.
A validação de certificados depende de uma futura stack que estabeleça TLS.
[Fontes da biblioteca e limites operacionais](../android/RTSP-COMPATIBILITY.md).

## Matriz S01–S19

| ID | Cenário | Resultado | Evidência | Limitação |
|---|---|---|---|---|
| S01 | Origem anônima | PASS | Release-test exibiu primeiro frame; fixture observou requisições sem Authorization | Fixture H.264/TCP |
| S02 | Credencial válida | PASS | Players chegaram ao primeiro frame após autenticação | Credenciais fictícias |
| S03 | Credencial inválida | PASS | Fixture recusou o par fictício; slot exibiu falha e não disparou retry automático | Janela observada acima do primeiro backoff |
| S04 | Basic e Digest | PASS | Listeners distintos aceitaram PLAY para Basic e Digest com os respectivos pares | Somente perfil Digest MD5 legado |
| S05 | Duas origens autenticadas | PASS | C1 e C2 alcançaram primeiro frame no mesmo mosaico | Duas origens |
| S06 | Válida e inválida em paralelo | PASS | Primeiro frame em C1, 401 terminal em C2 e ausência de retry de C2 | Fixture restrita ao reference Android tablet |
| S07 | Alteração de destino | PASS | No debug isolado, caminho diferente no mesmo host e porta recebeu tentativa sem Authorization após outra origem ter credencial salva | UI do APK debug, sem alteração das preferências reais |
| S08 | Redirecionamento | PASS | Origem autenticada por Basic respondeu 302. O listener indicado ficou sem conexão; o slot parou com estado de política | Aviso após 30,4 s pelo watchdog na fixture |
| S09 | Reconexão autenticada | PASS | Pausa de RTP em C1 acionou recuperação; C1 voltou a renderizar e C2 continuou | Interrupção no servidor de teste |
| S10 | Alteração de senha | PASS | A fixture alterou a senha esperada. Release-test rejeitou a anterior e voltou a produzir frames após a entrada explícita da nova | Credencial de sessão da grade |
| S11 | Persistência | PASS | A tela individual no debug isolado autenticou, reiniciou o processo e reproduziu com o par salvo. Inspeção dos XML da fixture sem marcadores de usuário ou senha | Sem reinício do tablet |
| S12 | Android Keystore | PASS | Instrumentação com AES-256, IVs distintos, leitura, exportabilidade ausente, perda de chave e nível 1 (TEE) | Debug isolado; sem reboot ou inspeção da chave real |
| S13 | Adulteração | PASS | Troca de ciphertext A→B recusada em Android, sem afetar A; tag inválida exercitada também no JVM | Somente dados sintéticos |
| S14 | Migração legada | PASS | Instrumentação com par no formato legado, campo ausente e registro corrompido. Nenhum caso usado como fallback; limpar o arquivo de fixture legado preservou v1 | Não há evidência de associação comprovável no formato antigo |
| S15 | Logs | PASS | Filtros por processo e marcadores no release-test; sem marcadores nem crash nos logs filtrados. Marcadores ausentes no APK | Sem captura integral de outros processos, tráfego ou memória |
| S16 | RTSPS válido | BLOCKED | Socket padrão do Media3 fixado sem TLS para RTSPS | Sem sessão TLS |
| S17 | RTSPS e certificados inválidos | BLOCKED | A entrada bloqueia a abertura da conexão | Validação de certificado não se aplica à stack atual |
| S18 | Ausência de downgrade | PASS | O listener RTSP candidato não recebeu conexão após entrada `rtsps://`; o código nem cria a sessão | Janela de observação de 4 s |
| S19 | Regressão operacional | PASS | Mosaico, dois slots, watchdog, recuperação, maximização, restauração e parada no release-test; backoff e cancelamento cobertos também no código e nos testes existentes | Repetição focada da 01B; sem benchmark e sem matriz de decoders |

Os arquivos ignorados `device-summary.txt` e `device-additional.txt` registram
os resultados dinâmicos sanitizados. `redirect-final.txt` registra a
repetição do S08 no mesmo APK, após o teste inicial encerrar a espera antes
do prazo do watchdog. A repetição confirmou o aviso e nenhum acesso ao
destino indicado. `keystore-summary.txt` contém o
resultado do runner e o nível de proteção. As tentativas preliminares
ficaram separadas da evidência do APK final. A primeira tentativa de
automação da UI foi bloqueada pelo requisito de ociosidade do
`uiautomator`. A repetição usou as posições das views fornecidas pelo
Android, sem registrar o conteúdo dos campos.

Os 70 avisos de lint incluem 55 de internacionalização de textos em código,
8 de fonte pequena, 2 de API desencorajada, 2 de sobreposição, 2 de recursos
não usados e 1 de texto fixo. O APK release-test contém um DEX e nenhuma
biblioteca nativa empacotada. A leitura local verificou a ausência dos
marcadores das fixtures nas entradas do APK.

## Pendências para revisão

- O transporte RTSP em claro, as particularidades de pistas do Media3 e
  a rejeição de RTSPS limitam a compatibilidade. O aviso no caso S08 é
  emitido pelo watchdog quando o Media3 não propaga a interrupção de leitura.
- A autenticação e a recuperação foram repetidas com H.264 e TCP intercalado.
  Permanecem fora da matriz canais reais, UDP, perfis Digest modernos,
  reboot para persistência v1 e restauração do fabricante.
- A recuperação de registros após perda permanente da chave exige exclusão
  explícita por origem, seguida de novo cadastro. A revisão de dependências
  identificou correções candidatas, sem alteração do grafo.
- Os serviços e redirecionamentos USB temporários foram encerrados. O
  release-test permaneceu instalado após a homologação. A cópia do APK
  anterior está preservada para diagnóstico e recuperação interna.

## Revisão de encerramento

A aprovação cobre 33 testes JVM aprovados e 17 cenários aprovados em
dispositivo, incluindo Basic, Digest, reconexão autenticada e isolamento
por endpoint. S16 e S17 seguem bloqueados por falta de TLS no motor atual.
No S08, o destino indicado pela resposta 302 recebeu zero conexões e o
watchdog apresentou o aviso em 30,4 s. No S18, a origem RTSPS foi rejeitada
antes de qualquer conexão pela porta candidata. Os resultados são da
homologação já registrada, com nova leitura dos XML, dos relatórios e
dos hashes locais no encerramento.

O Media3 1.4.1 foi mantido. A indisponibilidade de RTSPS é uma limitação
documentada e não bloqueia o MVP enquanto o aplicativo rejeitar o
esquema sem downgrade. Uma VPN existente pode proteger o trecho
encaminhado por ela. O suporte a RTSPS será reavaliado em atividade
própria. A investigação de dependências registra os riscos no build e a
alcançabilidade indeterminada da desserialização Guava no aplicativo.
A revisão não encontrou um bloqueador de segurança pelos critérios de
aprovação. [Compatibilidade](../android/RTSP-COMPATIBILITY.md) ·
[Advisories](../android/DEPENDENCIES.md#investigação-dirigida-da-fase-01c)

### Pacotes isolados no reference Android tablet

| Pacote da homologação | Finalidade | Retenção |
|---|---|---|
| `net.homepanellite.app.phase01c` | APK debug isolado, alvo da instrumentação e da persistência sintética S07/S11 | Útil para repetir testes isolados. Dispensável para executar o CamDeck principal. |
| `net.homepanellite.app.phase01c.test` | APK com o runner `CredentialInstrumentation` que mede a fixture do Keystore | Útil somente junto do alvo debug quando houver nova rodada autorizada. |

Os dois pacotes ficaram instalados ao fim da homologação, conforme o
registro da execução e os APKs de teste preservados. O encerramento foi
documental e não consultou o tablet. A remoção futura dos dois pacotes de
teste pode ser feita mediante autorização, preservando antes a evidência
e conferindo os IDs. Isso descarta o ambiente e os dados sintéticos da
fixture. O pacote principal `net.homepanellite.app` fica fora dessa ação.

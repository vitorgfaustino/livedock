# Alpha.3C — Simplificação da distribuição de APKs e homologação

**Status:** arquitetura de distribuição simplificada, validações estruturais e de
metadados implementadas, responsabilidades de segurança documentadas, testes
executados, DEV homologado em `0.1.0-alpha.3.8-alpha3c`, seletor Web simplificado
com seleção em massa e limpeza visual Mobile validada. Nenhum APK oficial foi
assinado, instalado ou publicado.
**Data:** 2026-11-28; simplificação e refinamento Web Mobile em 2026-11-28.
**Base:** `develop` em `301af616d6b70639c8f85e681ec3bc22cd0dcb2e`; Alpha.3B
integrada pelo merge `301af61` (PR #6; CI pós-merge run 126: 6/6).
**Branch:** `agents/alpha-03c-app-updates`.
**Histórico preservado:** os 10 commits locais da primeira implementação foram
mantidos. A simplificação foi feita em commits adicionais; nenhum histórico foi
reescrito.
**App:** LiveDock APP `0.1.0-alpha.3` (versionCode 3), release não assinado;
debug `app.livedock.android.debug`; package oficial `app.livedock.android`.

**Restrições:** sem push, PR, CI remoto, merge, produção, tags, releases,
assinatura/instalação do APK oficial, `pm clear`, alteração do package debug,
Kiosk, Device Owner ou Alpha.3D. O deploy foi limitado ao `livedock-dev`
autorizado. Nenhuma chave privada real foi acessada.

## 1. Decisão do mantenedor

O LiveDock Server é um distribuidor privado de atualizações, não uma plataforma
de certificação de aplicativos. A origem e a confiabilidade do APK são
responsabilidade do administrador. A validação criptográfica definitiva da
assinatura é do instalador nativo do Android, complementada pelas verificações do
APP. O Server não mantém parser criptográfico próprio de APK v2/v3.

## 2. Componentes criptográficos removidos

Foram removidos da implementação de produção do Server:

- o verificador APK Signature Scheme v2/v3;
- o parser do APK Signing Block;
- a validação RSA/ECDSA e os digests de conteúdo Android;
- a exigência do certificado oficial LiveDock e do pin no upload;
- os testes/fixtures de assinatura criptográfica;
- os campos de certificado e de “validação” criptográfica do schema ativo.

O commit histórico que introduziu o verificador (`dc54310`) permanece no
histórico, mas o código foi removido por commits posteriores.

## 3. Dependências

| Dependência | Estado | Motivo |
|---|---|---|
| `github.com/shogo82148/androidbinary` v1.0.6 (MIT) | preservada | leitura segura do AndroidManifest.xml binário |
| `golang.org/x/sys` v0.50.0 | preservada | `Statfs` para espaço livre |
| Go stdlib | preservada | SHA-256, ZIP, SQLite indireto |
| Java/JDK/apksigner no Server | não adicionada | fora da arquitetura de produção |
| biblioteca criptográfica de APK | não adicionada | validação removida |
| dependência de runtime Android | não adicionada | `PackageManager`, `MessageDigest`, HTTPS e `FileProvider` já existentes |

`check-dependencies.sh` e `govulncheck` passaram sem vulnerabilidades. Pins de
ferramentas não foram alterados.

## 4. Nova política de validação

O Server verifica:

- ZIP estrutural, nomes, duplicatas, entradas criptografadas, métodos de
  compressão, limites de entradas e tamanho descomprimido, e proteção básica
  contra ZIP bomb;
- AndroidManifest.xml binário com limite de leitura;
- package configurado (`LIVEDOCK_ANDROID_PACKAGE`, padrão
  `app.livedock.android`);
- VersionName, VersionCode, minSdk, targetSdk;
- `debuggable` e `testOnly` ausentes;
- rejeição de AAB, split APK e APK aninhado;
- tamanho por arquivo, SHA-256 em streaming e rechecagem no disco;
- downgrade e reutilização do mesmo VersionCode com conteúdo diferente;
- limite agregado de armazenamento.

O Server **não** verifica assinatura, não extrai/autentica certificado, não
calcula digest Android e não afirma que o APK é oficial ou seguro. SHA-256
comprova correspondência de bytes, não origem confiável.

## 5. Modelo de dados e API

A migração 6 original é preservada no histórico. A migração 7:

- remove `cert_fingerprint`;
- substitui o texto de validação por `metadata_summary` preciso;
- preserva as linhas existentes e é compatível com banco de teste no schema 6.

O modelo final não contém certificado, fingerprint ou esquema de assinatura. A
API de dispositivo retorna package, versão, SHA-256, tamanho, SDK e notas, sem
fingerprint. O admin recebe `metadata_summary` e o aviso de responsabilidade.

O upload administrativo exige CSRF e a confirmação `trust_confirmed` (formulário
ou header da API). A confirmação é registrada na auditoria, mas não substitui
validação técnica.

## 6. Aviso de responsabilidade

A seção de upload do `/updates` mostra permanentemente:

> **Responsabilidade do administrador.** Disponibilize somente APKs de origem
> confiável. O LiveDock Server verifica a estrutura, os metadados e a
> integridade do arquivo, mas não certifica sua autenticidade ou segurança. A
> compatibilidade da assinatura é verificada pelo aplicativo e pelo instalador
> do Android.

A tradução em inglês está na mesma seção. O envio exige o checkbox
**Confirmo que o APK possui origem confiável.**

## 7. Validações Android preservadas

- download autenticado, HTTPS com TLS normal e sem redirect;
- SHA-256 e tamanho;
- package, VersionCode e VersionName;
- minSdk/compatibilidade;
- identidade do signatário do APK comparada com o aplicativo instalado;
- distinção entre `apkContentsSigners` atual e histórico; rotação/lineage não é
  suportada nesta fase;
- `PackageManager` é usado apenas para identidade; a limitação de não ser prova
  criptográfica completa está documentada;
- instalador Android permanece a autoridade final;
- package debug não recebe o package oficial;
- nenhum parser criptográfico próprio no Android.

## 8. Compatibilidade com forks

O certificado e o pin oficiais permanecem no processo de release do LiveDock
(`docs/release/` e scripts de assinatura), mas o Server não os exige no upload.
Um fork configura `LIVEDOCK_ANDROID_PACKAGE` e usa sua própria chave/build. O APP
compara package e certificado do APK com o aplicativo instalado; uma resposta do
Server nunca altera essa âncora. Não há bypass de assinatura.

## 9. Armazenamento, autorização e limites

Preservados: diretório privado fora do SQLite, `0700/0600`, temporários,
movimentação atômica, limite de 128 MiB, espaço livre, path traversal/symlink,
download autenticado, revogação, Range autenticado, CSRF, auditoria, publicação
manual, retirada e histórico.

Adicionado: `LIVEDOCK_UPDATES_MAX_TOTAL_BYTES` (padrão 2 GiB), verificado antes do
upload e antes do commit, para evitar esgotamento por uploads sucessivos. Versões
publicadas não são removidas automaticamente.

## 10. Hashing, retirada e limitações

SHA-256 é calculado pelo Server e conferido pelo cliente, mas não comprova
isoladamente a origem. A retirada bloqueia novas requisições e downloads; não
desinstala nem apaga APKs já obtidos. A revalidação de autorização e recomendação
ocorre antes da solicitação de instalação. Não há promessa de revogação remota.

## 11. Testes automatizados

Resultados finais estão na seção 17. A matriz cobre:

- APK válido, não APK, truncado, manifesto inválido;
- package diferente, debug, split, layout AAB;
- tamanho excessivo, limite agregado, SHA-256 divergente;
- VersionCode duplicado com conteúdo diferente, downgrade;
- confirmação de origem ausente, CSRF, usuário sem permissão;
- token expirado, dispositivo revogado, versão retirada;
- download interrompido/cancelado, Range, arquivo armazenado corrompido;
- migração 7 a partir do schema 6;
- parser de manifesto e estrutura ZIP.

Fixtures são APKs/ZIPs estruturais sem chave real. Um APK adulterado ou assinado
por outra chave é aceito quanto a metadados se a estrutura for válida; o APP e o
instalador Android são os responsáveis por rejeitá-lo. O Server não é apresentado
como prova de autenticidade.

## 11.1 Implantação no DEV

O ambiente autorizado foi confirmado como `livedock-dev` (LXC 121, instalação
nativa), Server anterior `0.1.0-alpha.3.3`, schema 5, SQLite `integrity_check=ok`,
1 usuário, 2 câmeras, 4 streams, 4 dispositivos e 2 sessões. Não houve acesso à
produção, NPM, DNS, firewall, VPN ou Proxmox.

Checkpoint consistente criado no próprio ambiente antes da mudança: SQLite via
API de backup, master key, `server.env`, unidade systemd, configuração MediaMTX,
slot anterior, permissões/ownership e `SHA256SUMS`. A integridade do backup foi
`ok` e os contadores coincidiram. O banco e a master key não foram copiados para o
Mac.

O Server foi compilado com Go 1.26.11 para Linux AMD64, `-trimpath` e
`-buildvcs=false`, versão de desenvolvimento `0.1.0-alpha.3.4-alpha3c`. A
revisão final do rodapé Web foi implantada como `0.1.0-alpha.3.5-alpha3c`. A
configuração recebeu `LIVEDOCK_UPDATES_DIR`, `LIVEDOCK_ANDROID_PACKAGE`,
limite individual de 128 MiB, limite agregado de 2 GiB e concorrência 2. O
diretório `updates/` foi criado com `0700 livedock:livedock`.

Resultado:

- schema final **7**, `integrity_check=ok`;
- usuários 1, câmeras 2, streams 4, dispositivos 4 e sessões 2 preservados;
- serviço ativo, `/healthz` 200 com a nova versão;
- `/login`, `/monitor`, `/logs`, `/devices` e `/updates` acessados por sessão
  administrativa já existente; monitor reproduziu WebRTC 1280×720 com
  `readyState=4` e `currentTime` avançando;
- upload de fixture de 783 bytes e do APK oficial de 1,86 MB pelo proxy
  existente, sem alteração de NPM; o limite global do nginx é 2000 MiB;
- publicação, retirada e exclusão de rascunhos validada; os rascunhos de teste
  foram removidos e o canal ficou sem versão publicada;
- auditoria tem apenas os eventos das ações de teste; não há APK em
  `/var/lib/livedock/updates/`;
- o rodapé Web final (`0.1.0-alpha.3.5-alpha3c`) mostra `LiveDock Server
  <versão>`, `Projeto por Vitor Faustino · GitHub · Apache-2.0` com link para
  `https://github.com/vitorgfaustino/livedock`, e `Operação local · sem
  telemetria`; o Apache-2.0 duplicado ao lado da versão foi removido.

## 12. Homologação física descartável

Executado com package exclusivo `app.livedock.updatetest`, chave RSA descartável
própria, builds **release não debuggable**, VersionCode 1 e 2, sem `testOnly`, e
um Server isolado com HTTPS de CA de teste embutida somente nesses APKs. A chave
oficial e os APKs oficiais não foram usados.

Fluxo realizado:

1. v1 `0.1.0-updatetest.1` (2.041.241 bytes, SHA-256
   `765c4244...a6354c`) instalada via ADB como instalação inicial permitida.
2. Login Managed no Server isolado (`127.0.0.1` via `adb reverse` e HTTPS com
   CA de teste) e sincronização do catálogo.
3. Dados representativos criados: câmera Standalone `FixtureData`.
4. v2 `0.1.0-updatetest.2` (2.041.241 bytes, SHA-256 `2fdacaca...a8081` no
   build final de diagnóstico; o artefato entregue no primeiro download tinha
   SHA-256 `307f6ea5...d215d0`) enviada pelo administrador e publicada.
5. O APP detectou a atualização (`0.1.0-updatetest.2`, 1,9 MiB), baixou pelo
   fluxo normal e o Server registrou 2.041.241 bytes.
6. SHA-256, package, VersionCode e identidade de assinatura foram conferidos pelo
   APP; o instalador Android abriu “Quer atualizar esse app?”.
7. O mantenedor confirmou manualmente **ATUALIZAR**; não houve automação do
   toque.
8. v2 abriu; sessão Managed e câmera `FixtureData` permaneceram.
9. O inventário do Server passou a `0.1.0-updatetest.2` (2),
   `update_status=up_to_date`.
10. O dispositivo de fixture foi revogado; o APP voltou à tela de login.

Ressalva de fixture: após a instalação, a CA de teste foi rotacionada para
corrigir a validade temporal; o mesmo package/versão/assinatura foi reinstalado
via ADB apenas como diagnóstico de TLS, preservando dados e sessão, para que o
inventário final fosse reportado. Isso não substitui a homologação oficial; o
ciclo de atualização real já havia sido concluído e confirmado antes. O package
descartável foi desinstalado, o appop de instalação foi restaurado e o Server
isolado/CA temporários foram removidos.

Package official/debug do mantenedor não foram instalados, substituídos,
limpos ou desinstalados. Todo o teste físico usou o package isolado.

## 13. Capturas

- `/updates` em Server isolado, com o aviso bilíngue de responsabilidade, o
  checkbox obrigatório, a versão publicada, o SHA-256, o resumo de metadados e a
  auditoria. Captura em 985 CSS px sem overflow horizontal do documento; a
  tabela permanece em contêiner rolável.
- Tela Android real do package descartável, 1280×800, exibindo versão instalada,
  canal, estado Standalone e a mensagem de indisponibilidade. A tela de produção
  usa `FLAG_SECURE`; para a captura do package descartável o flag foi removido
  apenas no build temporário, que foi desinstalado e não versionado.
- Nenhuma captura contém host privado, câmera, credencial, token ou dado
  produtivo.

## 14. Achados e limitações

- O Server não detecta APK malicioso assinado por chave desconhecida; a
  responsabilidade é do administrador e a barreira efetiva é o instalador/APP.
- `PackageManager` não é apresentado como prova criptográfica completa.
- v3.1/rotação de chave, A/B, instalação silenciosa, Kiosk, Device Owner e
  atualização forçada não são implementados.
- A retirada não revoga APKs já distribuídos.
- Sem auditoria de segurança independente.
- Homologação DEV concluída; homologação física de uma atualização **oficial**
  assinada pelo mantenedor continua pendente.
- A fixture física usou CA de teste e um artefato de diagnóstico com a mesma
  versão/assinatura; não é um artefato de release.

## 15. Rollback

O DEV foi alterado de forma autorizada. Rollback: parar o serviço, restaurar o
checkpoint local (SQLite, master key, `server.env`, unidade, configuração
MediaMTX, slot anterior e `updates/`), religar o slot anterior e validar
`/healthz`, login e contadores. O checkpoint permanece no ambiente e não foi
copiado para o Mac. Não remover a chave ou APKs oficiais preservados.

## 16. Estado Git

Branch `agents/alpha-03c-app-updates`, base `301af61`, histórico anterior
preservado. Os commits da simplificação e da homologação DEV/física estão
listados abaixo. Sem push.

## 17. Resultados finais das validações

| Verificação | Resultado |
|---|---|
| `go test ./...` | **121 testes, 0 falhas, 1 skip condicionado ao APK oficial** |
| `go test -race ./...` | pass |
| `go vet ./...` / `gofmt -l .` | pass / nenhum arquivo |
| migração 6→7 e store | pass; linha preservada e `cert_fingerprint` removido |
| API/Web upload → publish → download → withdraw → revoke | pass |
| armazenamento, path traversal, limite agregado, concorrência | pass |
| `:app:testDebugUnitTest` | **146 testes, 0 falhas, 0 erros, 0 skips** |
| `:app:lintDebug` | **0 erros, 88 warnings** |
| `:app:assembleDebug` | pass; package `app.livedock.android.debug`, versão 3 |
| `:app:assembleRelease` | pass; **não assinado** |
| `:app:assembleDebugAndroidTest` | pass |
| instrumentação no dispositivo | não executada (exigiria substituir o APK debug) |
| captura Android descartável | pass; package isolado desinstalado |
| `check-context` | pass |
| `check-secrets` / Gitleaks | nenhum leak |
| `check-scripts` | pass; shellcheck/actionlint indisponíveis localmente |
| `check-workflows` | pass, 5 arquivos |
| `check-tool-versions` | pass |
| `check-release-policy` | pass; APK oficial e pin preservados |
| `check-android-identity` | pass; release não assinado, versão 3 |
| `check-compose` | pass |
| `check-js` / paginação / seletor | pass; catálogos 2/16/30/50/100, busca, seleção e swipe |
| `check-dependencies` + govulncheck | pass; sem vulnerabilidades |
| benchmark do verificador estrutural | 1,97 ms/op; 266.709 B/op; 3.225 allocs/op (M1, APK 1,86 MB) |
| implantação DEV / schema 7 | pass; contadores e integridade preservados |
| rodapé Web final | pass em `0.1.0-alpha.3.8-alpha3c`; link GitHub, licença e telemetria externa |
| menu Mobile / offcanvas / foco | pass em 320–1920 px e no DEV |
| seletor com 100 câmeras e busca | pass em harness local isolado |
| seleção em massa 2/12/16/30/50/100 | pass; ordem, páginas, players e limpeza |
| limite fixo de 12 seleções | removido da Web; players ativos permanecem 6 |
| player Mobile, volume e controles de 44 px | pass em emulação e no DEV |
| separação cabeçalho / barra do player | pass; pílula Câmeras distinta do hamburger |
| limpeza visual Mobile | pass; pílula 36/44 px, status sr-only, badges ocultos |
| playback real no DEV durante offcanvas | pass; 2/2 WebRTC 1280×720 e 704×480 |
| upload pelo proxy existente | pass; 783 bytes e 1,86 MB, sem alteração NPM |
| homologação física descartável v1→v2 | pass com ressalva de CA de teste; confirmação manual do instalador; sessão/dados preservados; inventário v2 |

Artefatos de desenvolvimento:

| Artefato | Tamanho | SHA-256 |
|---|---:|---|
| Debug APK | 14.203.913 bytes | `89dd7d82880e561cf728a6f0a63a6b97418d9e1c7144edb4b5a3ababe0dfeeba` |
| Release não assinado | 1.997.628 bytes | `41dc61849249c1c58ccedb2267809be0e136d0288497a8e157b9f8832d9f35f7` |

O release não verifica como assinado; nenhum artefato oficial foi gerado. As
hashes dos APKs oficiais preservados não foram alteradas.

Medição do verificador estrutural: 1,97 ms por APK oficial de 1,86 MB no host
Apple M1 arm64, 266 KB alocados e 3.225 alocações por operação. Não é medição do
LXC Linux, não é pior caso de 128 MiB e não é soak. O Server não retém o APK em
memória após a requisição.

## 18. Procedimento de homologação no DEV

1. Review e autorização de push/PR/CI.
2. Checkpoint consistente de SQLite, `updates/` e configuração.
3. Deploy do Server simplificado; validar migração 7, health e login.
4. Configurar `LIVEDOCK_ANDROID_PACKAGE` e limites de armazenamento.
5. Usar package/chave descartáveis v1/v2 e Server isolado.
6. Instalar v1, criar preferências, conectar Managed e publicar v2.
7. Verificar descoberta, download, SHA-256, identidade e solicitação de
   instalação; o mantenedor confirma manualmente o instalador.
8. Confirmar v2, preservação de sessão/dados e inventário no Server.
9. Testar retirada, revogação, token expirado e restauração inconsistente.
10. Registrar evidências e riscos; não publicar release/APK oficial sem
    autorização separada.

## 19. Commits da simplificação

```text
a53536c feat(web): clean up the mobile monitor chrome
5fa7acc feat(web): simplify camera selection and add bulk actions
cad1e20 feat(web): refine mobile navigation and monitoring
e40314f test(web): allow the footer repository link as navigation
bf250c1 feat(web): attribute the project and repository in the footer
17cf5d1 docs: register the pre-publication README product rewrite
a5e71f5 fix(android): avoid duplicate standalone update message
e971a4b fix(server): load and validate the update storage budget
486160b refactor(android): derive update trust from the installed app
8518f5c refactor(server): simplify APK updates to structural validation
```

O commit `cad1e20` registra o refinamento Web Mobile; o commit de documentação
final registra a implantação DEV e as evidências. Os 10 commits históricos de
`301af61..edc2afa` foram preservados; nenhum histórico foi reescrito e nenhum
commit foi enviado ao remoto.


## 20. Refinamento responsivo Web Mobile

### 20.1 Diagnóstico anterior

A interface desktop aprovada tinha bom comportamento em largura ampla, mas em
smartphones e tablets o menu principal quebrava em várias linhas, a barra do
player ocupava duas ou três linhas, o slider de volume ficava sempre visível, os
controles dos blocos usavam textos longos e o seletor de câmeras não tinha busca,
contador nem área de rolagem própria. Em `/devices`, o `display:flex` aplicado
diretamente à célula de ações podia interromper a continuidade do separador da
linha. O rodapé repetia a assinatura de protocolo e dizia “sem telemetria”, o que
não distinguia a telemetria local de dispositivos da ausência de serviços
externos.

### 20.2 O que foi implementado

- **Menu compartilhado:** botão hamburger no cabeçalho Mobile, logo e usuário;
  offcanvas com as páginas autorizadas, ícones, `aria-current="page"`,
  `aria-expanded`/`aria-controls`, foco preso, fechamento por botão, backdrop,
  Escape ou seleção de página, retorno de foco e rolagem interna. O menu e o
  seletor de câmeras não ficam abertos ao mesmo tempo. Abrir o menu não encerra
  players.
- **Barra do player:** no Mobile, Câmeras, Estatísticas, Volume e Tela cheia são
  botões de 44×44 CSS px com ícones e `aria-label`; o desktop mantém os rótulos
  textuais. O status ocupa uma linha compacta própria.
- **Volume:** slider permanente no desktop; no Mobile, botão com popover de
  260 px, slider, percentual, foco no controle, fechamento por Escape ou toque
  fora e retorno de foco. O volume global do dispositivo não é alterado e o
  áudio não inicia sozinho.
- **Blocos de câmera:** maximizar/restaurar, PiP e áudio usam ícones de 44×44 no
  Mobile, com estado visual e `aria-pressed`; MAIN/SUB continua textual. A
  indisponibilidade de áudio usa ícone com corte e a tentativa via HLS mostra a
  nota `HLS`. Toque simples, duplo toque, duplo clique, swipe, paginação,
  fullscreen, indicadores e Privacy Mode foram preservados.
- **Seletor de câmeras:** cabeçalho e rodapé fixos, corpo rolável, `100dvh` com
  fallback, safe areas, `min-height: 0`, busca por nome sem iniciar players,
  contador de exibidas/autorizadas/selecionadas, estado vazio, rodapé
  **Concluir** e limite de 12. A lista não é truncada nas primeiras 12; a última
  câmera de um catálogo de 100 permanece alcançável. A seleção não fecha o
  painel e sobrevive ao filtro.
- **Limites independentes:** catálogo autorizado completo, seleção de até 12,
  até 6 players ativos e layouts 1/2/4/6/9/12 com paginação.
- **Páginas administrativas:** cabeçalhos, filtros, formulários, cartões,
  tabelas e rodapé revisados; tabelas largas rolam apenas dentro de
  `.table-wrap`; `/devices` usa um contêiner de ações dentro da célula, mantendo
  separadores contínuos e alinhamento à direita; o aviso de responsabilidade de
  `/updates` ficou somente em português; o rodapé passou a usar “Operação local ·
  sem telemetria externa”.

### 20.3 Harness e resultados

Foi usado um Server local isolado, sem copiar banco ou master key do DEV, com
100 câmeras sintéticas e os assets reais embutidos. O Chrome 158 headless foi
usado para emulação de viewport; os testes de lógica rodaram em Node.

| Verificação | Resultado |
|---|---|
| catálogos de 2, 16, 30, 50 e 100 câmeras | pass; busca pelo nome, última câmera e seleção distribuída |
| limite de 12 e desmarcação | pass; 13ª seleção recusada e caixas não selecionadas desabilitadas |
| seleção sob filtro vazio | pass; seleção preservada |
| larguras 320, 360, 390, 430, 600, 768, 1024, 1280 e 1920 | pass; sem overflow horizontal do documento |
| retrato 390×844 e paisagem 844×390 | pass; última câmera e fechar acessíveis |
| cabeçalho Mobile | 61 px; dentro da faixa 52–64 |
| controles do player e dos blocos | 44×44; rótulos ocultos e `aria-label` presente |
| popover de volume | abre, altera percentual, fecha e devolve foco |
| abertura do seletor | 0 players antes e depois; nenhum player adicional |
| rolagem do seletor | não alterou a página da grade |
| swipe na grade | página 1 → 2, indicador “2 de 12” |
| menu + seletor | nunca simultâneos; players mantidos |
| rodapé Mobile | 3 linhas compactas, versão/atribuição/licença/telemetria externa |

O harness é emulação, não homologação Safari/iOS nem dispositivo físico. O
teclado virtual foi representado por viewport de altura reduzida; não houve
digitação em teclado físico de smartphone.

### 20.4 Implantação e homologação no DEV

- ambiente confirmado: `livedock-dev`, instalação nativa, LXC 121;
- versão anterior: `0.1.0-alpha.3.5-alpha3c`; versão final:
  **`0.1.0-alpha.3.6-alpha3c`**;
- binário Linux AMD64 com Go 1.26.11, `-trimpath`, `-buildvcs=false`,
  15.650.978 bytes, SHA-256
  `86aa4256862bba42c6bf7aafc3af94b9cf10ec8e839f1523ae7f585eb66d7452`;
- checkpoint root-only em
  `/var/backups/livedock/alpha3c-web-20261128T222454Z`, com SQLite via backup
  online (`integrity_check=ok`, schema 7), master key, `server.env`, unidade,
  MediaMTX, `updates/`, release anterior `.5`, permissões e `SHA256SUMS`
  validado; nada foi copiado para o Mac;
- serviço e MediaMTX ativos; `/healthz` 200 com a versão `.6`; schema 7 e
  integridade `ok`; 1 usuário, 2 câmeras, 4 streams, 4 dispositivos, 2 sessões,
  `android_updates=0` e 6 eventos de auditoria preservados;
- configuração de updates preservada: `app.livedock.android`, 128 MiB por
  arquivo, 2 GiB agregados, concorrência 2, diretório `0700 livedock:livedock`;
- assets servidos com 200: `app.css`, `monitor.css`, `monitor.js`, `nav.js` e
  `monitor-selector.js`; `/login` contém o rodapé final;
- NPM, DNS, firewall, VPN e Proxmox não foram alterados.

No navegador autenticado do DEV, em viewport real de **373×791**:

- menu Mobile abriu com foco no botão de fechar, `aria-expanded=true` e a página
  Monitoramento marcada; Escape fechou e devolveu o foco; o vídeo continuou de
  22,18 s para 22,68 s durante a abertura;
- o seletor abriu com 791 px de altura, botão fechar de 44 px, busca “frente 2”
  exibindo 1 de 2 câmeras e mantendo as 2 selecionadas; **Concluir** fechou e
  devolveu o foco; o vídeo continuou de 37,32 s para 38,17 s;
- o popover de volume abriu com 260 px, foco no slider, alterou 70% → 55% e
  voltou a 70% (preferência restaurada), fechando por Escape com foco de volta;
- os quatro controles da barra e os controles dos blocos mediram 44×44; o áudio
  do bloco apareceu como `Áudio via HLS`;
- a reprodução permaneceu **2/2 ao vivo**, WebRTC, 1280×720 e 704×480,
  `readyState=4`, sem overflow horizontal;
- em `/devices`, as 4 linhas mantiveram separador `solid`, célula de ações
  `table-cell`, alinhamento à direita, contêiner flex e todas as células com
  167 px de altura; `/updates` não exibiu o aviso duplicado em inglês.

O layout desktop do DEV não foi redimensionado porque a janela autenticada
disponível estava em 373 px; ele foi validado no harness local com os mesmos
assets e, no DEV, a reprodução e a navegação Mobile foram exercitadas com
câmeras reais.

### 20.5 Limitações residuais

- Safari/iOS e teclado virtual físico não foram homologados.
- O catálogo de 100 câmeras é sintético; não foi testada reprodução simultânea
  de 100 câmeras nem aumento do limite de 6 players.
- O layout desktop do DEV foi validado no harness, não em uma janela desktop
  autenticada no ambiente.
- A atualização oficial assinada pelo mantenedor continua pendente.
- Nenhum arquivo Android foi alterado; os APKs preservados e a identidade
  `app.livedock.android` / `app.livedock.android.debug` permanecem iguais.

**Rollback Web:** parar o serviço, restaurar o checkpoint
`alpha3c-web-20261128T222454Z` (SQLite, master key, `server.env`, unidade,
MediaMTX, `updates/` e release `.5`), religar o slot anterior e validar
`/healthz`, login, contadores e reprodução.


## 21. Refinamentos finais do seletor e do cabeçalho Mobile

### 21.1 Seletor simplificado

A apresentação principal do seletor passou a priorizar nome, checkbox e estado de
seleção:

- removidos caminhos técnicos abaixo do nome, badges de câmera “ativa”, o badge
  total duplicado, textos longos de layout, explicações permanentes de WebRTC,
  HLS, proporção, estatísticas e Privacy Mode;
- mantidos título, fechar, layouts 1/2/4/6/9/12, **Câmeras**, busca, ações em
  massa, lista, contador conciso, **Concluir** e indicador textual de câmera
  indisponível;
- **Configurações avançadas** recolhidas por padrão com protocolo, indicadores,
  resumo de privacidade e notas técnicas necessárias;
- expansão das configurações mantém o catálogo alcançável pelo corpo rolável,
  inclusive em paisagem e altura reduzida.

### 21.2 Seleção em massa e remoção do limite de 12

- **Selecionar todas** opera no catálogo elegível completo, mesmo com busca
  ativa; a interface avisa que a ação inclui todo o catálogo.
- **Selecionar exibidas** aparece somente com filtro ativo e opera nos
  resultados visíveis.
- **Limpar seleção** desmarca tudo atomicamente e encerra os players.
- As operações em massa atualizam o estado uma vez e chamam `render()` uma vez;
  não há reconstrução por checkbox.
- A ordem existente é preservada e novas câmeras entram na ordem do catálogo.
- O limite fixo de 12 seleções foi removido da Web. Não havia limite equivalente
  na API, no banco ou na persistência; apenas o estado local e o helper de
  seleção aplicavam 12.
- Permanecem: catálogo autorizado completo, seleção sem limite fixo, layout
  visual de 1/2/4/6/9/12, página atual e no máximo **6 players ativos**.
- A página e a seleção são persistidas; a página é restaurada após recarga e
  corrigida quando a seleção encolhe.
- Selecionar todas preserva a página atual. Páginas ocultas não recebem tokens
  nem abrem WHEP/HLS.

### 21.3 Cabeçalho e barra do player

O botão do seletor deixou de repetir o quadrado do hamburger:

- pílula horizontal com ícone de câmera de vídeo, rótulo **Câmeras**, contador
  discreto de selecionadas e chevron;
- destaque verde discreto, borda arredondada e 44 px de altura;
- contador oculto em zero e `aria-label` com a quantidade selecionada;
- Estatísticas, Volume e Tela cheia permanecem com alvos de 44×44, agora com
  ícones mais leves e sem caixa visual pesada;
- em 320 px, o chevron é ocultado e os espaçamentos reduzem sem esconder o
  rótulo ou o contador; não há overflow.

### 21.4 Catálogos e players

Harness local isolado com os componentes reais, catálogo restaurado entre cada
medição. Layout 2 e layout 12 foram exercitados em todos os tamanhos.

| Câmeras | Páginas layout 2 | Players layout 2 | Páginas layout 12 | Players layout 12 |
|---|---:|---:|---:|---:|
| 2 | 1 | 2 | 1 | 2 |
| 12 | 6 | 2 | 2 | 6 |
| 16 | 8 | 2 | 3 | 6 |
| 30 | 15 | 2 | 5 | 6 |
| 50 | 25 | 2 | 9 | 6 |
| 100 | 50 | 2 | 17 | 6 |

Em todos os casos:

- selecionar todas marcou exatamente o catálogo;
- limpar seleção levou a 0 players, 0 vídeos e estado vazio;
- a última câmera foi selecionada individualmente e, depois, apareceu como
  primeira da ordem ao completar a seleção;
- a página foi preservada na recarga (teste com layout 4, 100 selecionadas e
  página 3 de 25);
- nenhuma página oculta iniciou player.

Requisições de mídia observadas no harness, por janela de 900 ms:

- layout 2, 100 selecionadas: 2 elementos `<video>`, 2 players, 2 caminhos WHEP
  e 2 fallbacks HLS (4 requisições);
- layout 12, 100 selecionadas: 6 elementos `<video>` e 6 players; 5 caminhos WHEP
  e 5 fallbacks HLS foram observados na janela de 900 ms (10 requisições);
- nenhuma requisição foi feita para câmeras de páginas ocultas.

Isso comprova que selecionar 100 câmeras não abre 100 sessões. Não declara
homologação de 100 reproduções simultâneas.

### 21.5 Implantação DEV

- checkpoint root-only:
  `/var/backups/livedock/alpha3c-web2-20261128T224948Z`;
- release anterior preservada: `0.1.0-alpha.3.6-alpha3c`;
- versão final: **`0.1.0-alpha.3.7-alpha3c`**;
- binário Linux AMD64 com Go 1.26.11, 15.659.170 bytes, SHA-256
  `e1f0f3c128fae124cf349be0f5bad644e4cc9a5172e576583f8d0d829bf57e9b`;
- schema 7, integridade `ok`, 1 usuário, 2 câmeras, 4 streams, 4 dispositivos,
  2 sessões, `android_updates=0`, 6 eventos de auditoria;
- serviço e MediaMTX ativos; `/healthz` 200; assets servidos;
- configuração de updates, master key, permissões e `updates/` preservados;
- NPM, DNS, firewall, VPN e Proxmox não alterados.

No DEV autenticado, em viewport de 1000 px:

- a pílula Câmeras ficou oculta no desktop e a barra textual aprovada permaneceu;
- o seletor exibiu somente os nomes, sem badges ou caminhos técnicos;
- as configurações avançadas iniciaram fechadas e abriram/fecharam sem
  interromper a reprodução;
- **Limpar seleção** removeu os 2 players; **Selecionar todas** restaurou os 2;
- a reprodução final permaneceu 2/2 WebRTC, 1280×720 e 704×480, `readyState=4`.

No harness Mobile, em 320 px com 100 selecionadas, a pílula mediu 141×44 px e o
documento permaneceu sem overflow.

### 21.6 Limitações residuais

- Safari/iOS e teclado virtual físico continuam não homologados.
- O catálogo de 100 câmeras é sintético; o limite de players permanece 6.
- A janela autenticada do DEV foi validada em 1000 px; o Mobile foi validado no
  harness com os mesmos assets.
- O limite Android e suas preferências não foram alterados.
- A atualização oficial assinada pelo mantenedor continua pendente.


## 22. Limpeza visual final do monitor Mobile

### 22.1 Pílula Câmeras

- fonte: **13 CSS px**;
- ícone de câmera: **17 px**;
- contador: **19×19 px**, com fonte de 10,5 px;
- chevron: **12 px**, opacidade 0,65;
- altura visual: **36 px** (inset vertical de 4 px dentro do alvo);
- área interativa: **44×44 px**;
- padding horizontal: **6 px**, reduzido para 4 px em 320/360 px;
- formato horizontal, borda arredondada e destaque verde discreto preservados.

Foco por teclado: `:focus-visible` com contorno sólido de 2 px e offset de 2 px. Foco por toque/programático não desenha contorno, evitando o destaque excessivo. O contador permanece oculto em zero e o `aria-label` informa a quantidade selecionada.

Medições: pílula de **110 px** sem seleção e **146 px** com 100 selecionadas em 390 px; **86 px** sem seleção e **120 px** com 100 selecionadas em 320 px. Sem overflow horizontal.

### 22.2 Linha de status

No Mobile, a linha visual `2/2 ao vivo · layout 2 · 1/1 · Automático` foi removida do fluxo. O elemento continua no DOM como região viva `role="status"` em formato sr-only (1×1 px), preservando anúncios de acessibilidade e estado interno. A altura da barra caiu de 81 px para **57 px** em 320–430 px e 61 px em 768 px.

A paginação permanece visível (`1 de 50`, `1 de 15`, etc.). Mensagens de erro, indisponibilidade, reconexão e autorização permanecem nos blocos. O desktop mantém a linha de status visual e a interface aprovada.

### 22.3 Ícones da ferramenta

- Estatísticas, Volume e Tela cheia: ícones de **22–23 px** medidos, CSS 23 px;
- alvos de **44×44 px**;
- centralização, alinhamento com a pílula, espaçamento uniforme, contraste, estados ativos e `aria-*` preservados;
- sem fundos sólidos ou botões quadrados pesados.

### 22.4 Badges dos players

No Mobile, `.tile-badges` fica oculto. Portanto:

- `AO VIVO`, `WEBRTC` e `HLS` de protocolo não aparecem no cabeçalho do tile;
- permanecem o nome da câmera, a bolinha de conexão e os controles;
- a nota `HLS` do botão de áudio continua disponível quando necessária;
- protocolo e métricas continuam nas Estatísticas;
- mensagens de conexão, recuperação, indisponibilidade, erro e autorização continuam no estado do tile;
- a bolinha só fica verde quando `markState(..., "live")` é acionado; o mecanismo não foi alterado.

No desktop, os badges continuam visíveis (`display:flex`) e o status visual permanece estático. Validação no DEV em 1000 px confirmou `AO VIVO`/`WEBRTC` no tile.

### 22.5 Aproveitamento vertical e validações

- Barra do monitor: 57 px em 320/360/390/430/768 px; 51 px no desktop.
- Estado vazio ajustado para iniciar em 58 px (Mobile estreito) ou 61 px (tablet), sem faixa artificial.
- Grid preservado; nenhuma deformação, corte ou reformulação.
- Viewports: 320, 360, 390, 430, 768, 1024, 1280 e 1920 px; paisagem 844×390.
- 2, 30 e 100 câmeras selecionadas; contadores de 1, 2 e 3 dígitos.
- Estatísticas ligadas/desligadas; fullscreen/immersive; teclado; toque; sem overflow.
- Com 100 selecionadas: 2 players/2 vídeos no layout 2, 6 no layout 12; nenhuma sessão de página oculta.

### 22.6 Implantação DEV

- checkpoint root-only:
  `/var/backups/livedock/alpha3c-web3-20261129T002952Z`;
- release anterior: `0.1.0-alpha.3.7-alpha3c`;
- versão final: **`0.1.0-alpha.3.8-alpha3c`**;
- binário Linux AMD64 com Go 1.26.11, **15.659.170 bytes**, SHA-256
  `da397276f4e18cb798cf5a70cf202673264edc9e3e70eb8491ce007b0b59088c`;
- schema 7, integridade `ok`, 1 usuário, 2 câmeras, 4 streams, 4 dispositivos,
  2 sessões, `android_updates=0`, 6 eventos de auditoria;
- serviço e MediaMTX ativos; `/healthz` 200; assets CSS/JS servidos;
- reprodução real 2/2 WebRTC, 1280×720 e 704×480, `readyState=4`;
- NPM, DNS, firewall, VPN e Proxmox não alterados.

### 22.7 Limitações residuais

- Safari/iOS e teclado virtual físico não homologados.
- Mobile validado no harness Chrome 158 com os mesmos assets; a janela
  autenticada do DEV foi usada em 1000 px.
- Catálogo de 100 câmeras é sintético; players simultâneos continuam limitados
  a 6.
- Atualização oficial assinada pelo mantenedor continua pendente.


## 23. Review final, correções e integração

### 23.1 Correções aplicadas nesta revisão

| Severidade | Achado | Correção |
|---|---|---|
| Alto | `UpdateActivity` guardava a sessão de `onCreate`; o `check()` renovava o token e descartava a sessão nova, deixando download/revalidação com token inválido | `check`, `download` e `install` passam a obter `sessionForUpdateCheck()` antes da operação e atualizam a sessão da tela |
| Médio | Falha transitória de rede/autenticação na preparação da instalação apagava um APK já verificado e a reportava como falha de verificação local | Somente `UpdateVerificationException`/`UpdateUnavailableException` removem o arquivo; falhas de sessão/rede preservam o APK e o estado READY |
| Médio | A checagem opcional de atualização podia limpar sessão, catálogo e seleção ao encontrar `invalid_refresh` | `sessionForUpdateCheck()` usa `ensureAccess(..., clearOnFailure=false)`; a sincronização normal continua sendo a autoridade para limpeza definitiva |
| Baixo | `update.id` era limitado por tamanho, mas não por charset, e era usado em nome de arquivo temporário | `UpdatePolicy.isSafeId` restringe a letras, dígitos, `-` e `_`; `UpdateJson` rejeita IDs inválidos |
| Baixo/médio | Excluir uma versão retirada liberava o `UNIQUE(channel, version_code)` e permitia reutilizar o código com bytes diferentes | Exclusão limitada a rascunhos nunca publicados; versões publicadas/retiradas só podem ser arquivadas, preservando VersionCode e histórico |

Testes adicionados: preservação do estado gerenciado na checagem opcional e validação de IDs seguros. Resultado Android: **146 testes JVM**, 0 falhas, lint 0 erros/88 avisos, builds debug/release/androidTest.

Correções Web aplicadas na mesma revisão:

| Severidade | Achado | Correção |
|---|---|---|
| Alto | O backdrop do menu estava dentro do `topbar` com `backdrop-filter`, então `position:fixed` era relativo ao cabeçalho e o toque fora só atingia uma faixa de 60–68 px | O backdrop voltou a ser irmão do `header`; mediu 390×844 no viewport e o clique fora fechou o menu |
| Médio | A linha de status Mobile ficou sr-only e mensagens críticas como “Server indisponível”/“reprodução encerrada” deixaram de ser visíveis | Adicionado `stage-alert` visível apenas no Mobile para erros/indisponibilidades, mantendo `stage-status` como live region e o alerta apenas visual para não duplicar anúncios |
| Baixo | O resumo `role=status` era reescrito a cada poll de 20 s, reanunciando o mesmo texto | O texto só é alterado quando o valor muda |
| Baixo | O popover de volume permanecia aberto ao cruzar 900 px | O resize fecha o volume e limpa `aria-expanded` |
| Baixo | Escape no campo de busca fechava o seletor inteiro | Escape limpa a busca e mantém o seletor aberto quando há texto |
| Baixo | Selecionar outra câmera durante PiP podia iniciar um player adicional | `start()` recusa players quando outro `pipCameraId` está ativo |

Validação Web: backdrop completo e clique fora; alerta “Não foi possível abrir o Picture-in-Picture” visível; Escape na busca manteve o painel aberto e limpou o filtro; rotação 390→1000 px fechou o volume e removeu `aria-expanded`.

### 23.2 Achados não bloqueadores preservados

- **Médio:** `zip.NewReader` materializa a central directory antes do limite de 200.000 entradas; um APK administrativo adversarial muito grande pode elevar heap. O ator é administrador autenticado; permanece como endurecimento futuro.
- **Médio:** o download rehasheia o APK inteiro em cada GET/Range/HEAD. O APK já é verificado na publicação, no download e pelo cliente; um cache por inode/mtime ou verificação apenas no primeiro GET integral reduziria I/O. Não altera integridade.
- **Médio:** `android_updates.uploaded_by` não possui `ON DELETE`; um administrador que publicou APK pode não ser excluído enquanto a referência existir. Migração futura deve preservar auditoria com `SET NULL` ou equivalente.
- **Baixo:** CSRF do formulário HTML, slot de concorrência e pré-checagem de quota ocorrem depois da escrita do corpo; uploads concorrentes de administradores podem ocupar mais temporários que `LIVEDOCK_UPDATE_CONCURRENCY`.
- **Baixo:** a pré-checagem de quota usa o tamanho máximo, não o tamanho real; artefatos órfãos não são recolhidos; configuração de package inválida só falha no upload; a biblioteca `androidbinary` deriva contagens de campos não confiáveis.
- Nenhum desses itens é bypass de autorização, execução remota, reinstalação silenciosa ou quebra da arquitetura simplificada. Ficam registrados para endurecimento e não bloqueiam o PR.

### 23.3 Segurança, histórico e Gitleaks

- Nenhuma chave privada oficial, keystore, APK ou binário novo foi versionado.
- O certificado oficial em `docs/release/livedock-release-cert.pem` é público e intencional.
- Gitleaks no árbol atual: nenhum leak.
- Gitleaks no histórico completo (160 commits): 3 achados falsos positivos em documentação antiga — um campo de exemplo de senha fictícia e duas ocorrências de `-u 'viewer-a:<password>'`. Não são credenciais reais; o histórico foi preservado e nenhuma exceção genérica foi adicionada.
- O verificador criptográfico APK removido permanece apenas no histórico e não foi reintroduzido. A autoridade final de assinatura continua no instalador Android.

### 23.4 Identidade e integração

- Release: `app.livedock.android` / `LiveDock` / `0.1.0-alpha.3` / versionCode 3 / não assinado.
- Debug: `app.livedock.android.debug` / `LiveDock Dev` / `0.1.0-alpha.3-debug` / versionCode 3.
- Hashes atuais dos APKs de desenvolvimento:
  - debug `89dd7d82880e561cf728a6f0a63a6b97418d9e1c7144edb4b5a3ababe0dfeeba`;
  - release não assinado `41dc61849249c1c58ccedb2267809be0e136d0288497a8e157b9f8832d9f35f7`.
- `check-android-identity` passou.
- O identificador `0.1.0-alpha.3.8-alpha3c` continua sendo uma revisão intermediária de DEV e não gera release oficial.
- O `livedock-dev` **não foi alterado** nesta revisão: permanece em
  `0.1.0-alpha.3.8-alpha3c`. As correções Android e Web acima pertencem ao HEAD
  do PR #7 e foram validadas localmente/CI, não implantadas no DEV.

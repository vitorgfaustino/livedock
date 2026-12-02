# Atualizações Android pelo LiveDock Server

Status: Alpha.3C integrada em `8f217415` (PR #7). O
[relatório Alpha.3D.1](../audits/ALPHA-03D1-SECURITY-STABILITY.md) registra a
validação. A chave privada de assinatura permanece offline.

Versão em inglês: [ANDROID-UPDATES.md](ANDROID-UPDATES.md).

## 1. Decisão e responsabilidade

O LiveDock Server é um distribuidor privado de atualizações administrado pelo
responsável pela instalação. Ele **não** é uma autoridade de certificação de
aplicativos.

O administrador é responsável por disponibilizar APKs de origem confiável. O
Server verifica a estrutura ZIP, os metadados declarados no manifesto Android e
o SHA-256 do arquivo. Ele **não** verifica a assinatura APK, não autentica o
certificado de assinatura e não certifica que o APK é oficial ou seguro.

A validação criptográfica definitiva continua sendo responsabilidade do
instalador nativo do Android, complementada pelas verificações independentes de
identidade e integridade do APP LiveDock. O APP não mantém parser próprio de
assinatura APK.

Esta decisão substitui a exigência anterior de implementar e auditar um parser
v2/v3 próprio no Server. Os commits históricos da Alpha.3C são preservados, mas o
Server simplificado não inclui esse verificador.

## 2. Modelo de confiança

| Componente | Confiável para | Não confiável para |
|---|---|---|
| Administrador | Escolher a origem do APK e publicar conscientemente | Provar que o APK é oficial ou livre de malware |
| LiveDock Server | Estrutura/metadados, SHA-256, autorização e armazenamento | Assinatura, autenticidade do certificado ou análise de malware |
| APP Android | Correspondência de identidade, hash, tamanho, package e versão | Substituir a verificação final do instalador |
| Instalador Android | Verificação criptográfica final e política de instalação | Escolher a política de release correta |
| Telemetria do dispositivo | Versão instalada declarada | Prova criptográfica do APK instalado |

O SHA-256 prova a correspondência entre os bytes servidos e a referência enviada
pelo administrador. Ele não prova quem assinou o APK nem que a origem é confiável.
A identidade da assinatura é conferida no Android contra o aplicativo instalado;
o instalador faz a aceitação final.

## 3. Política de validação do Server

O Server mantém:

- estrutura ZIP, nomes de entradas, duplicatas, compressão não suportada e
  entradas criptografadas;
- ZIP de disco único, até 65.534 entradas e diretório central de até 16 MiB.
  Registros, offsets e comprimentos são conferidos antes de materializar entradas;
  ZIP64 e diretórios ambíguos são recusados;
- limites de tamanho descomprimido e proteção contra ZIP bomb;
- `AndroidManifest.xml` descomprimido de até 2 MiB, com limites de chunks,
  atributos, offsets/comprimentos de strings e do XML expandido antes do parser;
- package exato conforme `LIVEDOCK_ANDROID_PACKAGE` (padrão
  `app.livedock.android`);
- VersionName, VersionCode, minSdk e targetSdk;
- rejeição de APK debug, testOnly, AAB e split;
- limite por arquivo, SHA-256 em streaming e consistência de tamanho;
- prevenção de downgrade e reutilização do mesmo VersionCode com conteúdo
  diferente.

O Server **não**:

- interpreta APK Signing Block ou assinaturas v1/v2/v3/v4;
- valida RSA/ECDSA ou digests de conteúdo Android;
- exige o certificado original LiveDock;
- extrai certificado para exibição ou decisão;
- afirma que um APK é autenticado, oficial ou criptograficamente seguro.

O parser de manifesto é `github.com/shogo82148/androidbinary` v1.0.6 (MIT),
usado somente para AndroidManifest.xml binário. Nenhum Java/JDK, `apksigner` ou
verificador criptográfico externo é adicionado ao Server de produção.

## 4. Armazenamento e limites

```text
/var/lib/livedock/updates/        modo 0700, usuário livedock
  <sha256>.apk                    modo 0600, nome gerado pelo Server
  .upload/upload-*.part           upload temporário, modo 0600
```

`LIVEDOCK_UPDATES_DIR` altera o caminho. No Compose, o diretório fica no volume
persistente de `/var/lib/livedock` e nunca é servido como estático.

- upload em streaming, sem carregar o APK inteiro na memória;
- `LIVEDOCK_UPDATE_MAX_BYTES` padrão de 128 MiB;
- `LIVEDOCK_UPDATES_MAX_TOTAL_BYTES` padrão de 2 GiB abrange APKs armazenados,
  parciais abandonados e reservas ativas até remover ou efetivar o temporário;
- margem de espaço livre via `Statfs`, descontando os bytes ainda não escritos
  das outras reservas do processo. Escritas externas não são reservadas;
- SHA-256 durante a recepção e rechecagem no disco;
- nome final gerado a partir do SHA-256;
- publicação recheca existência, tamanho, hash, estrutura e metadados;
- temporários com mais de 24 h são removidos na inicialização;
- recepção/validação do upload e validação na publicação compartilham vagas
  (`LIVEDOCK_UPDATE_CONCURRENCY`, padrão 2);
- SQLite guarda metadados, nunca BLOBs;
- path traversal, symlinks e arquivos não regulares são recusados.

## 5. Modelo de dados

A migração 6 introduziu as tabelas de atualização. A migração 7 remove a coluna
obsoleta `cert_fingerprint`, substitui o texto de validação por
`metadata_summary` preciso e preserva as linhas existentes. Isso dá
compatibilidade explícita a bancos locais/de teste criados antes da simplificação.

Campos finais: canal, package, VersionName, VersionCode, SHA-256, tamanho, minSdk,
targetSdk, arquivo, notas, estado, resumo de metadados, uploader, datas,
recomendação única por canal, auditoria e telemetria declarada dos dispositivos.

Estados: `draft`, `published`, `withdrawn`, `archived`. Publicar uma versão mais
nova retira a recomendação anterior na mesma transação. VersionCode menor ou
igual não substitui a atual. Restrições únicas impedem conteúdo diferente com o
mesmo VersionCode e SHA-256 duplicado. A exclusão fica restrita a rascunhos
nunca publicados; versões publicadas/retiradas podem ser arquivadas, preservando
VersionCode e histórico. Retirar não desinstala o aplicativo.

Usuários referenciados por upload ou evento da auditoria não podem ser
excluídos; desative a conta para manter a identidade histórica. A recusa de
exclusão não revoga sessões nem dispositivos. O schema não mudou.

## 6. API e autorização

Rotas do dispositivo, com Bearer Managed e revalidação por requisição:

- `GET /api/v1/devices/updates`
- `GET /api/v1/devices/updates/{id}/download` (Range)
- `POST /api/v1/devices/update-status`

Tokens não são aceitos em query string nem registrados em logs. Revogação,
expiração, usuário desativado e publicação são rechecados, inclusive em cada
Range. `GET`, `HEAD` e `Range` recalculam o SHA-256 completo antes de enviar
bytes do APK.

Os metadados contêm package, versão, SHA-256, tamanho, SDK e notas. Não contêm
fingerprint de certificado nem afirmação de “assinatura verificada pelo Server”.

Rotas administrativas exigem sessão e CSRF. No HTML multipart, CSRF, confirmação
de origem e notas opcionais devem vir antes do arquivo. A API usa
`X-CSRF-Token` e aceita `X-LiveDock-Trust-Confirmed: true` ou o campo de
confirmação antes do arquivo. O preâmbulo tem limite de 64 KiB; autorização,
CSRF, confirmação, vaga e capacidade precedem o temporário. Sem comprimento
declarado, é reservado o limite individual; com comprimento declarado, ele
serve de teto conservador. O tamanho real é sempre limitado em streaming.
Um proxy reverso com buffering pode já ter escrito o corpo antes do Server.
Publicação, retirada, arquivamento, notas e exclusão segura seguem manuais e
auditados.

## 7. Fluxo Android

1. Verificação em primeiro plano com intervalo mínimo de 24 h e backoff; sem
   serviço permanente ou polling agressivo.
2. `404` de Server antigo significa “sem suporte”, não sessão inválida.
3. Indicador discreto, sem diálogo repetido, overlay ou interrupção da reprodução.
4. Tela com versão instalada, versão disponível, tamanho, notas, progresso,
   **Baixar e atualizar**, **Cancelar download** e **Agora não**.
5. Download HTTPS com TLS normal, sem redirect, limite de tamanho, SHA-256,
   espaço livre e armazenamento privado.
6. Antes de instalar: SHA-256, tamanho, package, VersionCode, VersionName,
   minSdk e identidade de assinatura do APK contra o aplicativo instalado.
7. `FileProvider` concede leitura somente do APK verificado; o instalador verifica a assinatura
   e pede confirmação explícita.
8. Download concluído não é instalação concluída; a versão é confirmada em
   execução posterior.

Cache e operações vinculam-se a Server, conta e dispositivo Managed, não ao
token rotativo. Parciais ficam fora do diretório compartilhado. O APK verificado
sobrevive a falhas transitórias de revalidação e outro download não o sobrescreve
enquanto o instalador pode lê-lo. Após o processo encerrar, não há retomada
de `.part`.

### Limitação do PackageManager

`PackageManager.getPackageArchiveInfo`/`signingInfo` fornecem a identidade atual
do signatário pela API oficial e são usados para comparação. Essa consulta não é
apresentada como prova criptográfica completa de que a cópia do Server foi
verificada; o instalador da plataforma é a verificação definitiva. O APP nunca
confia em certificado enviado pelo Server nem altera sua âncora de confiança por
resposta remota.

## 8. Forks e builds debug

- O certificado oficial e o pin continuam no processo de release do LiveDock
  (`docs/release/`, scripts e assinatura do mantenedor), não como exigência de
  upload do Server.
- Um fork pode usar seu próprio `LIVEDOCK_ANDROID_PACKAGE` e publicar APKs
  assinados com sua própria chave.
- O APP compara package e identidade do signatário com o aplicativo instalado.
  O Server não pode substituir remotamente essa identidade.
- O package debug permanece isolado e não recebe APK do package oficial.
- Rotação de chave não é implementada nesta fase.

## 9. Retirada, revogação e backup

Versão retirada ou substituída não é oferecida a novas requisições. Dispositivo
revogado, usuário desativado, token expirado ou sessão removida são recusados na
próxima requisição, inclusive em novo Range. Download já iniciado pode terminar;
novas requisições são recusadas e o cliente revalida antes de instalar.

Um APK já obtido pode permanecer fora do controle do Server. Retirada não é
revogação de certificado nem desinstalação remota.

O diretório `updates/` faz parte do backup junto com SQLite e chave-mestra; a
chave Android nunca é incluída. Após restauração, o Server verifica nome,
tamanho e SHA-256 no download e também a estrutura na publicação. Arquivo ausente ou divergente bloqueia
publicação e download em vez de servir bytes inconsistentes. A Alpha.3E deverá
preservar esse diretório no rollback.

## 10. Ameaças e limitações

Mitigações principais: aviso e confirmação de responsabilidade, auditoria,
package/versão/SDK, limites de tamanho e agregado, SHA-256, autorização por
requisição, CSRF, nomes gerados, diretório privado e revalidação após restauração.
O Server não detecta APK malicioso assinado por chave desconhecida; o instalador
Android e a identidade do aplicativo instalado são a fronteira efetiva.

Fora do escopo: estação de assinatura comprometida, Android/instalador
comprometido, administrador legítimo malicioso e rotação de chave. Não há
instalação silenciosa, atualização forçada, Kiosk, A/B ou promessa de revogação
remota. A homologação física de uma atualização oficial permanece pendente.

## 11. Documentos relacionados

- [API do Server](../server/API.md)
- [Instalação e backup](../server/INSTALLATION.pt-BR.md)
- [Distribuição Android](../development/ANDROID-DISTRIBUTION.md)
- [Relatório Alpha.3C](../audits/ALPHA-03C-APP-UPDATES.md)

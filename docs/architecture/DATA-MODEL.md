# Modelo de dados Standalone e de atualizações

Este documento cobre o banco SQLite local do APP Standalone e, na seção final, o
banco SQLite do LiveDock Server para atualizações Android. São bancos e
identidades independentes.

## Entidades e identidades

| Entidade | Campos do esquema v1 | Regras |
|---|---|---|
| `cameras` | `id`, `name`, `enabled`, `display_order`, `created_at`, `updated_at` | UUID v4 estável em TEXT. Nome obrigatório. Ordem inteira não negativa. Datas em milissegundos Unix, atualização monotônica por câmera. Uma câmera pode começar sem origens. |
| `sources` | `id`, `camera_id`, `role`, `name`, `enabled`, `display_order`, `endpoint_record`, `credential_record` | UUID v4 próprio em TEXT. Câmera existente. Papel `SINGLE`, `MAIN` ou `SUB`. Rótulo opcional. Um endpoint canônico cifrado por origem e um registro opcional de credencial na mesma linha. Destinos idênticos podem ser cadastrados em origens independentes. |
| `panels` | `id`, `name`, `layout_slots` | UUID v4 em TEXT. Nome obrigatório. Os códigos de layout são 1, 2, 3, 4, 6, 9 e 12. Um painel pode ficar vazio. |
| `panel_items` | `panel_id`, `position`, `camera_id`, `preferred_source_id` | PK composta pelo painel e posição. Câmera única dentro do mesmo painel. A preferência opcional aponta para uma origem daquela câmera. A câmera pode aparecer em vários painéis. |

Nomes aceitam até 120 caracteres no repositório, com validação contra branco
e controles. As consultas de câmera e origem desempatam a ordem por UUID.
A posição de painel é a ordem lógica da lista e começa em zero após gravar
uma lista. Exclusões em cascata podem deixar lacunas preservando a ordem.
A quantidade de itens pode exceder o número de slots para comportar a futura
rotação. Os códigos de 1, 2, 3, 4 e 6 vêm da grade do protótipo. A
[especificação](PROJECT-SPECIFICATION.md#131-desempenho) prevê 9 e 12
condicionados ao cliente. Layout descreve configuração, e a capacidade de
decodificação depende da homologação e do hardware.

```mermaid
erDiagram
    CAMERAS ||--o{ SOURCES : possui
    CAMERAS ||--o{ PANEL_ITEMS : aparece
    PANELS ||--o{ PANEL_ITEMS : ordena
    SOURCES o|--o{ PANEL_ITEMS : preferência
```

## Relacionamentos e índices

- `sources.camera_id` e `panel_items.camera_id` referenciam `cameras.id` com
  exclusão em cascata. `panel_items.panel_id` referencia `panels.id` com
  exclusão em cascata.
- A FK composta `(camera_id, preferred_source_id)` referencia
  `sources(camera_id, id)`. Ao excluir a origem, o gatilho
  `clear_panel_source` remove somente a preferência. A posição e a câmera
  seguem no painel enquanto a câmera existir.
- Os índices das PKs cobrem leitura por ID e por painel/posição. O índice
  implícito `sources(camera_id,id)` é exigido pela FK composta e atende
  buscas por câmera. O índice explícito
  `panel_items(camera_id,preferred_source_id)` suporta a cascata e o gatilho.
  A unicidade `(panel_id,camera_id)` bloqueia duplicata no mesmo painel.
- A substituição do conteúdo de um painel usa transação e preserva o conjunto
  anterior se qualquer posição, câmera ou origem violar uma restrição.

## Credenciais e fronteiras

UUID é identidade de catálogo. O destino é o endpoint completo canônico,
incluindo caminho e query. `credential_record` é a associação nullable e o
envelope criptográfico próprio da origem. A AAD da credencial autentica versão,
finalidade, UUID e destino completo. Câmera, posição, rótulo e função da origem
podem mudar sem reatribuir a credencial. Substituir o destino limpa a associação
na mesma gravação. A coluna `endpoint_record` cifra o endpoint completo,
pois caminho e query podem conter segredos. Userinfo entra como credencial
separada.

Agrupamentos, locais, descrição e perfis persistentes de reprodução ficam
para decisões de produto. Layouts são códigos conhecidos, sem tabela auxiliar.
O modelo comporta evolução aditiva com migrações explícitas. Consulte
[Persistência](../android/PERSISTENCE.md) e [Credenciais](../android/CREDENTIALS.md).

## Banco do LiveDock Server: atualizações Android

A migração 6 é aditiva e preserva usuários, câmeras, permissões e dispositivos.
A migração 7 remove a coluna obsoleta `cert_fingerprint` e renomeia o resumo de
validação para `metadata_summary`, mantendo os registros. O schema final não
representa verificação criptográfica pelo Server.

| Tabela | Finalidade | Regras principais |
|---|---|---|
| `update_channels` | Canais de distribuição | `default` nesta fase; não confundir com branch Git ou release |
| `android_updates` | Metadados dos APKs disponibilizados | package, VersionName, VersionCode, SHA-256, tamanho, minSdk, targetSdk, arquivo, notas, estado, resumo de metadados, uploader e datas |
| `update_channel_recommended` | Uma versão recomendada por canal | transação de publicação retira a anterior; sem downgrade |
| `update_audit` | Histórico administrativo | upload, notas, publicação, retirada, arquivamento e exclusão |
| `devices` (colunas) | Inventário declarado | versão instalada, Android/SDK, estado derivado e datas do informe |

Estados de `android_updates`: `draft`, `published`, `withdrawn`, `archived`.
`(channel, version_code)` e `sha256` são únicos. O BLOB do APK nunca é gravado
no SQLite; `file_name` referencia um arquivo privado com nome derivado do
SHA-256. Publicação e download revalidam arquivo, tamanho, hash, estrutura e
metadados. A assinatura não é validada pelo Server; o instalador Android é a
autoridade final.
Detalhes e modelo de ameaças em
[Android updates](ANDROID-UPDATES.md).

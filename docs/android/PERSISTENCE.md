# Persistência Android

A Fase 02A usa o SQLite da plataforma com `SQLiteOpenHelper`. O banco privado
fica em `Context.getDatabasePath("livedock_standalone.db")`, no armazenamento
do aplicativo, e abre sob demanda. A versão inicial é 1. O esquema, as
restrições e os índices estão no [modelo de dados](../architecture/DATA-MODEL.md).

A Fase 07E adotou a identidade definitiva `app.livedock.android` e o banco
`livedock_standalone.db`. O novo pacote é uma instalação independente: não lê o
banco `camdeck_standalone.db`, as preferências, os aliases do Keystore nem as
chaves do pacote antigo `net.homepanellite.app`. Não há migração automática de
dados entre pacotes. O catálogo Standalone deve ser cadastrado novamente no novo
aplicativo. O pacote antigo não é desinstalado nem alterado por esta fase.

A abertura habilita as foreign keys antes da criação ou consulta. A criação
do esquema é transacional pelo helper. Versões desconhecidas falham sem
recriar o banco, e o handler de corrupção conserva o arquivo para recuperação
explícita. Migrações futuras devem ser sequenciais, transacionais e testadas
com dados sintéticos de cada versão suportada. A versão 1 conserva o modo de
journal padrão do Android; a fase não força WAL. Usar as operações do
repositório fora da thread de interface. Uma lista de origens não precisa
decifrar endpoints ou abrir o Keystore.

## Cadastro e seleção da Fase 02B

A tela inicial lê somente metadados de câmeras e origens para montar a lista;
não decifra endpoints e não abre o Keystore. O cadastro usa
`createCameraWithSource` para publicar câmera e primeira origem na mesma
transação. A edição usa `updateCameraRegistration` para alterar nome,
endpoint e credencial de forma atômica. Editar apenas o nome não abre o
Keystore.

A seleção da grade é o painel fixo `Grade`, sem sistema avançado de painéis.
`gridSelection` lê as câmeras na ordem de `panel_items` e `saveGridSelection`
substitui a lista em uma transação. São persistidos somente os layouts 1, 2,
3, 4 e 6. Seleções com 5 câmeras não são gravadas e a interface exige 1, 2,
3, 4 ou 6. Excluir uma câmera remove suas origens e referências de painel pela
cascata existente. O esquema permanece na versão 1; não há migração nesta
fase.

## Consistência e recuperação

| Operação | Efeito e recuperação |
|---|---|
| Criação de origem | SQLite publica o endpoint e a credencial opcional juntos. A geração inicial da chave acontece sob a transação de escrita e somente se o alias e as origens estiverem ausentes. Uma interrupção pode deixar a chave criada com o catálogo vazio. Uma nova criação reutiliza essa chave. |
| Associação ou atualização de credencial | O repositório resolve o endpoint dentro da transação, sela a credencial com a AAD da origem e grava a substituição. Uma falha anterior ao commit conserva o registro anterior. |
| Substituição de endpoint | Endpoint cifrado e limpeza da credencial são uma única atualização. Reintroduzir a URL, mesmo equivalente, é uma substituição explícita com nova autorização necessária. Edições de metadados usam outro método. |
| Revogação e exclusão | A remoção da credencial ou da origem dispensa decifração. Excluir uma câmera remove as origens e os itens associados. A chave permanece após exclusão, e itens ficam sem a preferência se apenas sua origem for excluída. |
| Registro inválido ou chave ausente | Origem existente com falha de decifração fica indisponível. O catálogo evita gerar outra chave enquanto houver registros de origem existentes e preserva as linhas para recuperação. A ausência intencional de associação permite acesso anônimo. |
| Escritas interrompidas | O SQLite mantém a atomicidade da mudança. Nenhum ciphertext do catálogo fica órfão em outro armazenamento. A entrada Keystore pode permanecer sem linhas de origem e não concede autorização sozinha. |

A exclusão é lógica. O SQLite pode manter restos de páginas cifradas em espaço
livre e no journal até reutilização. A AAD detecta trocas de ciphertext entre
origens, finalidades e destinos. Ela não fornece proteção contra a restauração
adversarial de um snapshot antigo inteiro no mesmo dispositivo com a mesma
chave. A aplicação mantém a proteção de arquivos do Android e as exclusões de
backup. Falhas de disco ou perda permanente da chave exigem decisão explícita
de recuperação, reconfiguração ou remoção dos registros afetados.

## Identidade e migração inicial

| Armazenamento no novo pacote | Decisão |
|---|---|
| `livedock.last_url_sanitized` | Sugestão do último uso individual. O caminho pode conter dado sensível e fica no sandbox do aplicativo; o catálogo cifra seus próprios endpoints integralmente. |
| `livedock.tcp` | Preferência do fluxo manual legado, mantida no novo namespace. |
| `livedock_credentials` | Par legado dentro da nova identidade, sem associação comprovável com a última URL. Permanece isolado conforme a política da 01C. |
| `livedock_credentials_by_source_v1` e alias `livedock_rtsp_credentials_by_source_v1` | Ciphertexts indexados pelo hash do endpoint canônico. O catálogo não deriva câmeras desses registros. |
| Grade e estado de reprodução | Estado transitório. Nenhuma coleção persistente a migrar. |

O novo pacote começa sem dados. `MainActivity`, `MultiActivity` e
`CredentialStore` usam apenas os nomes `livedock*`; nenhum deles lê preferências,
banco ou chaves do pacote `net.homepanellite.app`. O teste de instrumentação usa
registros fictícios parciais e v1 inválidos no pacote de teste para verificar
preservação e catálogo vazio. Cadastro e associação exigem configuração
explícita.

## Backup, intercâmbio e rollback

O Manifest mantém `allowBackup=false`. As regras Android de extração excluem
os domínios de banco e preferências tanto de cloud backup quanto de
transferência entre dispositivos, inclusive as variantes device-protected.
O catálogo fica coberto pelas exclusões existentes. As chaves do Android
Keystore não são exportáveis pelo app. Uma cópia do banco em outro aparelho
não dá acesso aos endpoints e credenciais originais.

Um backup de configurações e uma exportação de câmeras precisam de formato
versionado e decisão explícita sobre material sensível. Senhas, caminhos e
queries com tokens devem ficar fora de exportações em claro por padrão.
Exportação M3U exige as regras de autorização e revogação da fase própria.
Backup de segredos e dados gerenciados são operações com requisitos próprios.

A reversão para um APK do pacote antigo `net.homepanellite.app` não altera o
novo pacote `app.livedock.android`: são sandboxes distintos. No novo pacote, a
reversão para uma versão anterior assinada com a mesma chave oficial mantém o
banco `livedock_standalone.db` e o esquema 1. O build debug usa
`app.livedock.android.debug` e não substitui a instalação oficial. Não
desinstalar nem limpar dados do pacote antigo para reverter a Fase 07E.

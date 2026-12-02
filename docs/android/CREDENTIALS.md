# Credenciais RTSP

Na tela individual, preencha o destino antes de digitar as credenciais. O
botão **Conectar** associa os campos preenchidos ou o userinfo fornecido
àquele destino completo e grava o par de forma cifrada. Alterar o campo da
URL limpa os campos de credenciais. A tela abre com usuário e senha vazios.
Ao conectar com os campos vazios, o app busca somente o registro daquele
destino. Na ausência de registro, a tentativa é anônima.

A grade aceita uma URL por linha e conserva os separadores legados quando
seguidos de outro esquema RTSP. Cada entrada usa o próprio registro ou
a credencial informada na URL daquela entrada. O userinfo fornecido na
grade vale para a sessão, sai do editor ao conectar e permanece em memória
para os retries e a restauração do mosaico. Uma nova ação **Conectar grade**
refaz as associações. Ao parar a grade ou encerrar a tela, o app libera
as sessões. Falha terminal libera a credencial do slot que falhou.

## Identidade e normalização

| Identidade | Definição |
|---|---|
| Origem lógica Standalone | Identificador determinístico da configuração exata. Neste protótipo cada endpoint canônico representa uma origem. Dois slots com o mesmo endpoint representam a mesma origem, com estados de reprodução independentes. |
| Destino de rede | Esquema, host, porta efetiva, caminho codificado e query codificada. |
| Referência do registro | Prefixo `source_v1_` seguido de SHA-256 com separação de domínio e representação Base64 URL-safe. A entrada é o endpoint, sem usuário ou senha. |

A normalização usa `java.net.URI` com autoridade de servidor. Esquema e
host passam para minúsculas. A porta RTSP omitida equivale à porta explícita
554. O app preserva caminho, caixa, escapes, parâmetros, ordem da query e
a diferença entre query vazia e ausente. Hosts distintos e formas IPv6
alternativas conservam identidades separadas. Aliases DNS ficam separados.
Fragmentos, controles, esquemas estranhos, portas inválidas e entradas acima
de 8.192 caracteres são rejeitados. O app só inicia sessões com `rtsp`.

A preferência `livedock` mantém a última URL livre de userinfo e query e a
seleção TCP. Quando o destino informado tem query, o app retira a sugestão de
última URL para que a próxima abertura não proponha um endpoint diferente.
O caminho pode conter dados sensíveis específicos de um servidor e fica
no sandbox do aplicativo, sem registro em logs. A URL autenticada é montada
para a tentativa de conexão, entregue ao Media3 e mantida em memória pelo
tempo exigido pela biblioteca.

## Formato e ciclo de vida

- SharedPreferences privada `livedock_credentials_by_source_v1`. Cada entrada v1 é
  `1:Base64(IV):Base64(ciphertext || tag)`. O par em UTF-8 usa um separador
  NUL, que a validação exclui dos campos.
- O alias `livedock_rtsp_credentials_by_source_v1` guarda uma chave
  AES-256 do provedor Android Keystore para cifrar e decifrar em GCM sem
  padding. Cada cifragem usa um `Cipher` novo com IV aleatório gerado pelo
  provedor. O app exige 12 bytes de IV e usa tag de 128 bits.
- A AAD inclui domínio Standalone, versão, identificador e endpoint canônico.
  Trocar os ciphertexts de dois destinos, inclusive dois canais na mesma
  porta, invalida a tag. A chave permanece disponível entre sessões e
  atualizações compatíveis do app enquanto o Android mantiver sua entrada.
- A gravação substitui o registro completo em uma operação síncrona das
  preferências. A leitura de versão desconhecida, registro corrompido ou
  chave ausente produz estado indisponível para aquela origem. Um registro
  existente impede gerar silenciosamente uma nova chave para substituí-lo.
- **Remover credencial da origem** encerra a reprodução individual e remove
  somente a entrada selecionada. Manter um registro inválido permite avaliar
  recuperação da chave. Quando a perda da chave é permanente, a recuperação
  exige a remoção explícita das entradas órfãs antes de gerar outra chave.
  O app conserva o alias quando o último registro é removido.
- Strings imutáveis da JVM e buffers internos do Media3 têm seu próprio ciclo
  de vida. A implementação limpa o array de bytes de plaintext após o uso.

## Registros legados e rollback

A nova identidade não lê nem migra os dados do pacote antigo
`net.homepanellite.app`. O Keystore, as preferências e as chaves do pacote
antigo pertencem a outro sandbox e não são acessíveis ao novo aplicativo. Não
tente importar, copiar ou abrir diretamente esses arquivos: a operação exigiria
root, quebraria o isolamento do Android e não é suportada.

Dentro do novo pacote, os campos cifrados `user` e `password` de
`livedock_credentials` continuam isolados. O fluxo anterior gravava o par e a
última URL em operações separadas. A presença simultânea dos dois constitui
evidência insuficiente de associação. O catálogo não deriva câmeras dessas
entradas. Repetir a abertura ou interromper a configuração deixa o legado
isolado. O APK debug `app.livedock.android.debug` é independente da instalação
oficial e não substitui uma release assinada.

## Modos e políticas do produto

No Standalone, o usuário autoriza a credencial diretamente para a origem.
No modo Gerenciado futuro, a infraestrutura retém os segredos de origem e
o app recebe apenas autorização de acesso ao plano de vídeo, com escopo e
validade próprios. Identidade do dispositivo, tokens gerenciados e
configuração pertencem a âmbitos diferentes. Esta implementação cobre
somente Standalone.

O Privacy Mode permanece habilitado por padrão como requisito do MVP.
Criptografia, escopo por origem, proteção de logs e validação de transporte
são controles obrigatórios em qualquer estado da função. A futura exportação
M3U deve ter autorização por origem, proteção das credenciais originais,
indicação explícita de campos sensíveis e revogação onde aplicável.

## Catálogo Standalone da Fase 02A

A identidade de catálogo é um UUID por origem. A identidade determinística
por endpoint da seção anterior continua em uso nas telas do protótipo.
O catálogo usa o mesmo formato AES-256-GCM v1 e uma chave no alias
`livedock_standalone_catalog_v1`, independente dos aliases de reprodução já
existentes. A Fase 07E adotou as strings AAD `livedock:*` no novo pacote
`app.livedock.android`. Como não há dados do pacote antigo no novo sandbox, não
foi necessária re-cifragem. Endpoint e credencial são cifrados em envelopes
próprios no SQLite. O endpoint inclui esquema, destino, caminho e query, sem
userinfo.
A AAD do endpoint autentica versão, finalidade e UUID. A da credencial
também inclui o endpoint completo, permitindo credenciais diferentes
mesmo quando duas origens usam o mesmo destino.

Atualizar nome, papel ou ordem mantém a associação. Substituir endpoint
limpa a credencial na mesma escrita. Um registro ausente por escolha
explícita permite conexão anônima; chave ausente ou cifra inválida retorna
origem indisponível. Excluir uma origem ou limpar sua credencial não exige
decifrar os registros. O catálogo nunca procura credenciais do protótipo.
[Persistência e recuperação](PERSISTENCE.md).

## Interface e player da Fase 02B

O cadastro aceita usuário e senha opcionais e rejeita userinfo embutido na
URL. Na edição, a credencial existente aparece apenas como estado; a senha
nunca é preenchida no campo. Os modos **Manter**, **Substituir** e **Remover**
são explícitos. Alterar a URL desabilita **Manter** e invalida a associação
anterior na mesma transação; o usuário deve substituir ou remover. Se a chave
ou o endpoint estiver indisponível, a tela permite apenas editar o nome.

A tela de edição usa `FLAG_SECURE` e campos sem estado salvo. O endpoint
completo é exibido nessa tela protegida porque é editável. O player do
catálogo usa RTSP/TCP e não aplica a preferência legada `tcp`; RTSPS é
rejeitado sem downgrade. Nenhuma URL, usuário ou senha é gravado nos logs do
aplicativo. A reprodução individual e a grade recebem a credencial resolvida
pela origem selecionada, sem fallback global.

O armazenamento legado dentro do novo namespace continua isolado e não é
consultado pelo catálogo. A tela manual antiga permanece no código, mas não é
acessível pela tela inicial. O pacote antigo `net.homepanellite.app` permanece
intacto e separado. [Guia de uso](USAGE.md) e
[relatório 02B](../audits/PHASE-02B-STANDALONE-CORE.md).

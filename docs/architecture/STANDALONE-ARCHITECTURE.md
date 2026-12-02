# Arquitetura do LiveDock APP Standalone

A Fase 02A adiciona um catálogo local de câmeras, origens e painéis ao módulo
Android existente. Kotlin, Views/XML, Media3 e o fluxo atual de reprodução
continuam em uso. O catálogo pode ser usado sem LiveDock Server, conta, internet,
Google Play Services, serviços de nuvem, telemetria ou publicidade. Uma sessão
RTSP iniciada no futuro continua dependendo da conectividade à origem escolhida.

| Componente | Responsabilidade |
|---|---|
| `standalone/StandaloneModels.kt` | Identidades e configuração persistente, sem tipos de interface, codecs ou Media3. |
| `standalone/StandaloneRepository.kt` | Fronteira interna para CRUD, ordem dos painéis e resolução explícita de uma origem. O chamador faz I/O fora da thread principal e é dono do ciclo de vida do repositório. |
| `standalone/StandaloneDatabase.kt` | Esquema SQLite, chaves estrangeiras, abertura tardia e política de versão. |
| `standalone/SourceSecrets.kt` | Normalização RTSP, cifragem e autenticação por finalidade, UUID da origem e endpoint, conforme o tipo de registro. |
| `CameraListActivity` | Lista, cadastra, edita, exclui e seleciona câmeras; persiste a grade básica no painel `Grade`. |
| `CameraEditActivity` | Edita nome, endpoint e credencial com `FLAG_SECURE` e modos manter/substituir/remover. |
| `CredentialStore` / `CredentialRecord` | O fluxo manual legado continua isolado. O catálogo reutiliza o formato AES-GCM, a validação e a geração de chave. |
| Activities e motor | `MainActivity` reproduz uma câmera do catálogo e `MultiActivity` reproduz a seleção; watchdog, MediaCodec e superfícies continuam no domínio do player. |

`sources(cameraId)` lê metadados sem abrir o Keystore. `resolveSource(id)` é
uma leitura pontual que retorna endpoint e credencial em memória somente para
uma origem habilitada vinculada a uma câmera habilitada. Os resultados
`Missing`, `Disabled`, `UnsupportedTransport` e `Unavailable` devem impedir
a abertura de sessão. `Ready` pode ter credencial nula quando a origem foi
explicitamente configurada sem autenticação. RTSPS continua bloqueado para o
player atual, sem downgrade. Nenhuma operação do repositório abre uma conexão.

O repositório compõe as fronteiras atuais sem DI, interface genérica ou novos
módulos. A primeira invocação do catálogo abre o banco. A Fase 02B passou a
chamar o repositório nas telas de cadastro e na abertura do player; a regra R8
temporária da 02A foi removida e o release-test foi exercitado minificado.

## Evolução planejada

A Fase 02C decide mainstream/substream e qualidade, inclusive a escolha manual.
A 02D define apresentação, política de ordem, rotação e intervalo. A 02E
especifica painel inicial, retomada, primeiro plano, limites e recuperação. As
escolhas de política que exigem UX ou validação de hardware ficam sem coluna
até terem semântica definida. Configuração persistente descreve o que
reproduzir; os estados de conexão, watchdog, buffer, decoder e callbacks
pertencem ao player.

Quando o modo Gerenciado existir, uma fonte de configuração separada poderá
produzir uma seleção para o mesmo consumidor de reprodução. O formato da
escolha dependerá da autorização do servidor e da validade do acesso ao plano
de vídeo. Credenciais RTSP locais e futuras autorizações gerenciadas têm
fronteiras diferentes. O catálogo local mantém sua autonomia, sem IDs remotos,
sincronização, tokens ou API nesta fase.

Privacy Mode habilitado por padrão e exportação M3U seguem como requisitos
do MVP. Comportamento visual e regras de exportação serão especificados nas
fases correspondentes. Os controles de segurança de persistência e transporte
se aplicam sempre. Android TV, Launcher e Kiosk permanecem na Fase 07.

- [Modelo de dados](DATA-MODEL.md)
- [Persistência Android](../android/PERSISTENCE.md)
- [ADR 0001](decisions/ADR-0001-STANDALONE-PERSISTENCE.md)

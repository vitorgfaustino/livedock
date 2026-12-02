# LiveDock APP — Modo gerenciado

**Estado:** Fase 06 integrada em `develop` pelo PR #12. A Fase 06A validou o
fluxo pela rede real com HTTPS/reverse proxy, câmeras reais, H264/H265 e o APK release. A
Fase 07E adotou o pacote definitivo `app.livedock.android` e os identificadores
de armazenamento LiveDock. O modo Standalone permanece funcional e o protocolo
do Server não foi alterado.

## 1. Modos

O APP abre no catálogo local:

- **Standalone:** câmeras RTSP cadastradas manualmente, com o banco
  `livedock_standalone.db` e as credenciais por origem do novo pacote.
- **Gerenciado:** acessado pelo botão **Servidor**, recebe somente as câmeras
  autorizadas de um LiveDock Server.

Os dados são isolados:

| Dado | Standalone | Gerenciado |
|---|---|---|
| Catálogo | `livedock_standalone.db` | cache cifrado em `livedock_managed_v1` |
| Credenciais RTSP | por origem, Android Keystore | credencial individual do dispositivo, cifrada |
| Seleção de grade | tabela de painel local | chaves `managed_selection_v2_<sha256>` sem servidor, conta ou segredo |

Conectar, sincronizar ou desconectar do servidor não altera o banco Standalone.
A tela de conexão avisa que a senha da conta não é armazenada.

A Fase 07E adotou `livedock_standalone.db`, `livedock_managed_v1`,
`livedock_managed_selection_v1`, o alias `livedock_managed_v1`, os aliases
Standalone `livedock_*` e as AAD `livedock:*`. O novo applicationId
`app.livedock.android` é uma instalação independente: não lê o banco,
preferências, sessão ou chaves do pacote antigo `net.homepanellite.app`. É
necessário conectar novamente ao Server e registrar um novo dispositivo. O
registro antigo permanece no Server até ser revogado pelo proprietário. Nenhum
protocolo, rota, campo JSON ou modelo de permissão do Server foi alterado.

## 2. Conexão

Campos:

- endereço HTTPS do servidor;
- usuário da conta do LiveDock Server;
- senha da conta;
- nome opcional deste dispositivo.

O APP valida o endereço antes de qualquer requisição:

- somente `https://`;
- sem userinfo, query, fragmento, espaços ou segmentos `..`;
- certificado e hostname validados pela implementação padrão do Android;
- redirecionamentos não são seguidos;
- não há fallback para HTTP.

O endereço não é fixo no código; qualquer servidor compatível com o contrato
`/api/v1/devices` funciona.

## 3. Registro e credenciais

1. O APP envia usuário e senha por HTTPS para
   `POST /api/v1/devices/register`.
2. O Server valida a conta com Argon2id e gera um identificador próprio.
3. O Server devolve:
   - access token de API (30 min por padrão);
   - refresh token de uso único (30 dias por padrão);
   - usuário e senha RTSP do dispositivo, no namespace `dev#`.
4. O APP grava a sessão em um registro AES-GCM protegido por chave do Android
   Keystore. A senha da conta não é persistida.
5. O catálogo autorizado é baixado e armazenado em cache cifrado.

O access token é renovado automaticamente antes do vencimento. Se a renovação
falhar por expiração ou revogação, o APP remove a sessão local e pede nova
conexão. O refresh é de uso único; perder a resposta exige reconectar com
usuário e senha.

O token de API e a senha RTSP são credenciais diferentes. O token não é aceito
pelo MediaMTX e a senha RTSP não é aceita pela API. O APP nunca recebe a URL ou a
credencial da origem.

## 4. Catálogo e reprodução

O catálogo contém somente:

- identificador estável da câmera;
- nome;
- estado ativo/desativado;
- caminho primário no Gateway;
- endpoint RTSP primário;
- objetos `main` e `sub` com caminho e endpoint, quando existirem.

O `path`/`endpoint` de nível superior permanece para compatibilidade e aponta
para o stream primário (MAIN quando existe). A reprodução individual usa MAIN e
a grade usa SUB, com fallback para o stream disponível. Ao maximizar, o APP
troca para MAIN; ao restaurar a grade, volta ao SUB. A troca libera o player e a
sessão RTSP anteriores.

O áudio é desativado por padrão. Há um botão individual por câmera/slot e um
controle de volume persistido; somente uma câmera da grade pode ter áudio ativo.
Quando o SUB não expõe faixa de áudio e a câmera tem MAIN, o botão mostra
`Áudio MAIN` e reinicia aquele slot no MAIN para obter o AAC. Se o MAIN também
não tiver áudio, o controle fica desativado como `Sem áudio`. Não há áudio
bidirecional nem transcodificação.

A credencial RTSP do dispositivo é usada pelo ExoPlayer no canal RTSP/TCP. O
Gateway valida dispositivo, usuário, permissão, câmera, caminho, validade e
ação de leitura em cada nova autenticação.

## 5. Sincronização

O APP sincroniza:

- imediatamente após conectar;
- ao abrir ou retornar à tela gerenciada;
- ao abrir ou retornar à reprodução gerenciada;
- manualmente pelo botão **Atualizar**;
- a cada 60 segundos enquanto a tela gerenciada ou a reprodução estiver ativa.

Em caso de indisponibilidade transitória, o catálogo anterior é exibido com
aviso e a reprodução atual não é interrompida. A autorização continua sendo
decidida pelo Gateway.

Quando uma permissão é removida, uma câmera é desativada ou o dispositivo é
revogado:

- a câmera sai da seleção ativa;
- a reprodução afetada é encerrada;
- as demais câmeras autorizadas continuam;
- dados locais não substituem a decisão do servidor.

## 6. Desconexão e revogação

**Desconectar** no APP chama `POST /api/v1/devices/disconnect` quando possível,
apaga sessão, catálogo e credenciais gerenciadas locais e retorna ao modo
Standalone. Se o servidor estiver indisponível, a limpeza local ocorre mesmo assim; o
administrador pode revogar o registro em `/devices`.

O administrador vê nome, usuário, data de registro, última comunicação, estado e
ação de revogação. Revogar um dispositivo:

- bloqueia novos tokens de API e novas autenticações RTSP;
- encerra sessões RTSP/HLS/WebRTC do dispositivo no MediaMTX;
- não revoga os outros dispositivos do usuário.

Desativar o usuário revoga todos os dispositivos. Remover permissão ou desativar
câmera encerra somente o caminho afetado quando o Control API está disponível.

## 6.1 Orientação e identidade

Todas as activities usam orientação `sensor`: o APP funciona em retrato e
paisagem. A tela de login foi verificada em 800x1280 e 1280x800, com o card
centralizado e sem rolagem vertical na maior parte dos casos. O player e a grade
reaproveitam o SurfaceView/GridLayout existentes e reflowam com a orientação.

A Fase 07B substituiu o símbolo de quatro blocos pelo mark LiveDock, formado
por uma grade de dock e um bloco de reprodução. O mark aparece no Web, no APP,
nos favicons, nos ícones de launcher e no splash. O wordmark usa LiveDock com a
assinatura `RTSP • HLS • WebRTC`. Favicons, ícones de app e splash usam apenas
o símbolo; o login usa o lockup horizontal completo. O applicationId, o
namespace e a assinatura não foram alterados.

## 7. Privacy Mode

As telas de monitoramento e a tela de conexão usam `FLAG_SECURE`:

- reprodução individual;
- grade;
- maximização dentro da grade;
- conexão gerenciada, que contém a senha da conta e o endereço do servidor;
- cadastro/edição de credenciais Standalone já existente.

O conteúdo não aparece em `screencap`, gravação de tela ou miniatura de
aplicativos recentes. Nenhum thumbnail, frame ou screenshot de câmera é
armazenado pelo LiveDock.

Limitação: `FLAG_SECURE` não protege contra sistema operacional comprometido,
root, firmware malicioso, câmera externa ou captura por outro dispositivo.
A proteção de credenciais permanece obrigatória independentemente de
preferências visuais.

## 8. Build e instalação

- applicationId e namespace: `app.livedock.android`.
- versão: `0.1.0-alpha.1` (versionCode 1) para o novo pacote.
- build debug: `app.livedock.android.debug`, chave debug, sem distribuição.
- build release: não assinado no Gradle; a assinatura oficial é manual. A chave
  `livedock-release` existe sob custódia do proprietário, o certificado público
  está fixado e o APK oficial foi assinado e homologado.
- nenhuma dependência nova; `HttpsURLConnection` e `org.json` da plataforma.
- o novo pacote começa sem dados. Não há atualização in-place do pacote antigo,
  nem acesso ao banco, preferências ou Keystore dele. É necessário novo login e
  novo registro de dispositivo.
- instalações futuras do mesmo pacote oficial, com a mesma chave, preservam os
  dados do novo aplicativo.

O APK de release usa somente as âncoras de confiança do sistema. A CA usada no
teste local de instrumentação não faz parte do APK versionado nem do release.

## 8.1 Persistência da autenticação e reconexão

Manter a sessão conectada é o comportamento padrão. A sessão gerenciada é
gravada em `livedock_managed_v1` com AES-GCM e uma chave não exportável do
Android Keystore. O catálogo autorizado e a seleção de grade ficam no mesmo
armazenamento local; a senha da conta não é gravada.

Fluxo implementado:

- ao abrir o APP, `ManagedRepository` carrega a sessão persistida e o catálogo
  cifrado; o catálogo anterior é exibido enquanto a sincronização tenta a rede;
- após reinício do Android, o processo recria o repositório e lê a mesma sessão
  e o mesmo Keystore, sem novo login;
- o Access Token é renovado com margem de 90 segundos; o Refresh Token é
  rotacionado pelo Server e a nova sessão é gravada antes de continuar;
- se o catálogo responde `token_expired`, `invalid_token` ou `unauthorized`, o
  APP força uma renovação legítima e repete a consulta uma vez; a sessão só é
  apagada se essa renovação também for recusada;
- falhas temporárias de Server, Wi-Fi ou VPN não apagam a sessão; a tela mostra
  o catálogo anterior e mantém a seleção;
- `rate_limited`, `https_required`, `token_expired`, códigos desconhecidos e
  falhas temporárias não são tratados como perda definitiva de sessão;
- somente `device_revoked`, `user_disabled`, `refresh_expired`,
  `invalid_refresh`, `invalid_token`, `unauthorized` e `not_connected` encerram a
  sessão local, e `invalid_token`/`unauthorized` só depois de uma renovação
  recusada;
- a seleção gerenciada é vinculada por SHA-256 a servidor + usuário + device ID;
  uma seleção legada sem proveniência é descartada (somente a seleção) e a sessão
  cifrada é preservada;
- o catálogo em cache pode ser consultado offline, mas não autoriza a abertura
  automática; a reprodução em cache também é bloqueada quando o grant de
  reprodução armazenado expirou, embora a sessão permaneça;
- o Refresh Token tem validade padrão de 30 dias no Server e é renovado a cada
  sincronização; após esse prazo sem contato, é necessário novo login;
- **Desconectar** chama o Server quando possível e sempre apaga sessão, catálogo,
  seleção e credencial de reprodução locais;
- a revogação administrativa encerra a sessão, o catálogo e a seleção locais;
- o catálogo em cache preserva os streams MAIN e SUB, não apenas o caminho
  primário.

Testes automatizados JVM cobrem restauração da sessão, renovação, rotação do
Refresh Token, retry de `token_expired`/`invalid_token`, cache offline com grant
expirado, falhas temporárias, escopo da seleção,
revogação, desconexão voluntária, expiração de refresh, seleção e ausência de
senha da conta no estado persistido. A renovação mantém a sessão enquanto o
Refresh Token estiver válido; não há sessão eterna. A instrumentação
`ManagedSessionStore` verifica no dispositivo o Keystore real, o ciphertext, a
reabertura da sessão e a preservação de MAIN/SUB; ela foi compilada, mas não
executada nesta atividade porque a instalação no tablet é proibida. Reinício
físico do Android e perda real de Wi-Fi/VPN continuam pendentes de teste de
dispositivo.

## 9. Limitações

- HTTPS/reverse proxy foi validado na Fase 06A com câmeras reais e o APK release.
- RTSP continua em texto claro. Use LAN confiável ou VPN.
- H265 WebRTC não é suportado pelo Chromium; use HLS nesse navegador.
- Um servidor gerenciado por vez.
- A migração de dados do pacote antigo não foi implementada. O proprietário deve
  conectar novamente e recadastrar câmeras Standalone.
- Não há Android TV, Kiosk, M3U, multi-tenancy, administração avançada de
  hardware ou telemetria.
- A revogação de uma sessão RTSP já aberta depende do `kick` do MediaMTX; se o
  Control API estiver indisponível, a sessão pode persistir até a expiração.
- Um refresh token perdido exige nova conexão com usuário e senha. A rotação é
  de uso único: se o servidor girar o token e a resposta se perder por falha de
  rede, o token antigo deixa de valer e o APP pede reconexão. Não há janela de
  replay, para não enfraquecer a rotação.
- Não há testes prolongados de estabilidade gerenciada nesta fase.

Consulte o [contrato da API](../server/API.md#8-api-de-dispositivos-app-gerenciado)
e a [revisão de segurança](../security/PHASE-06-MANAGED-APP.md).

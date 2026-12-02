# LiveDock Server — Segurança

**Estado:** Alpha.3 experimental, sem auditoria de segurança independente. O DEV executa schema SQLite 9 com o watchdog operacional; BETA.1 não está aprovada. Este documento descreve
o plano de controle, a reprodução Web e a API de dispositivos. O detalhamento do
monitoramento está em [docs/web/SECURITY.md](../web/SECURITY.md) e o do APP em
[docs/android/MANAGED-MODE.md](../android/MANAGED-MODE.md).

## 0. Segurança operacional (Alpha.3E.1)

- A alteração de acesso grava o escopo de encerramento na mesma transação
  SQLite. O reconciliador retoma pendências após reinicialização e exige duas
  leituras limpas do inventário, além de aguardar a materialização de sessões
  em andamento. Um `200` de `kick` não confirma encerramento.
- A página Gateway é restrita ao administrador. A Control API pode estar
  indisponível enquanto a mídia continua sendo entregue.
- O watchdog nativo lê o SQLite em modo somente leitura e interrompe
  `mediamtx.service` quando uma revogação **crítica** não confirmada excede a
  tolerância (30 s por padrão). Logout, expiração e rotação rotineira de
  credencial não acionam a parada global. Um marcador persistente e o guard de
  inicialização impedem o MediaMTX de voltar, inclusive após reboot.
- O watchdog roda em conta dedicada, sem chave-mestra, senha da API ou
  credenciais RTSP. A parada e o marcador/trava de contenção são gravados por
  helper root one-shot com alvo fixo; a conta do watchdog não pode limpar um
  bloqueio confirmado. Não há shell, endpoint Web ou unidade configurável pelo
  usuário.
- A retomada é exclusivamente manual: pare o watchdog, execute
  `/opt/livedock/livedock-watchdog resume --confirm` e valide reprodução e
  recusa da credencial revogada. Detalhes em
  [watchdog](../administration/MEDIA-WATCHDOG.pt-BR.md).
- Se o próprio watchdog estiver parado ou sem estado recente, o painel mostra
  indisponível; um marcador confirmado ainda bloqueia o início, mas não há
  garantia de contenção nova até a supervisão ser restaurada.

## Fase 07A

- A sessão WHEP é vinculada ao hash da sessão web que a criou.
- A origem é resolvida uma vez, todas as respostas DNS são validadas e o
  MediaMTX recebe um destino numérico. Respostas mistas com endereço negado são
  rejeitadas.
- `rtsp+ws`, `rtsps`, userinfo e esquemas não RTSP são rejeitados.
- Logs removem userinfo e query strings e registram o padrão de rota.
- O instalador nativo e o Compose usam estado protegido, unidades endurecidas e
  containers read-only. Consulte a
  [revisão de segurança 07A](../security/PHASE-07A-SECURITY-REVIEW.md).

## 0. Fase 06B

- MAIN e SUB têm credenciais e caminhos independentes; ambos usam as mesmas
  permissões e são revogados juntos.
- A página `/logs` é restrita a administradores no backend e lê somente dois
  arquivos configurados. Não há shell, journald irrestrito ou caminhos do
  navegador. Conteúdo é sanitizado e escapado antes da renderização.
- O logout remove sessão e CSRF, revoga mídia e encerra players/PiP em um clique.
- PiP mantém somente o player escolhido com a aba oculta; logout/expiração/
  revogação encerram o PiP.
- O áudio é local, começa mudo e não usa microfone. A Permissions-Policy continua
  negando câmera e microfone.

## 1. Modelo de exposição

- Painel administrativo, monitoramento, API e proxy de mídia em
  `127.0.0.1:8080`.
- Control API do MediaMTX em `127.0.0.1:9997`.
- HLS e sinalização WHEP do MediaMTX em `127.0.0.1:8888` e `127.0.0.1:8889`.
- ICE/WebRTC em `:8189/udp`, alcançável pela LAN/VPN para a mídia.
- RTSP em `8554/tcp` na LAN/VPN, protegido por autenticação do Server.
- Não há exposição pública, NAT, CDN, telemetria ou nuvem obrigatória.
- O acesso remoto de desenvolvimento usa túnel SSH. HTTPS e proxy reverso
  estão documentados, mas não foram configurados nesta atividade.

O firewall não é alterado pelo Server. RTSP deve ser restrito à LAN/VPN pelo
firewall do host ou do segmento.

## 2. Bootstrap do administrador

- Não existe usuário/senha padrão.
- Sem usuários, o Server gera um token aleatório de 32 bytes, grava apenas o
  hash no SQLite e o valor em `/var/lib/livedock/setup-token` (`0600`,
  `livedock:livedock`).
- O setup exige o token, um usuário válido e senha de pelo menos 12 caracteres.
- Após criar o primeiro administrador, o token e o arquivo são removidos.
- O setup e o login têm rate limiting em memória.

Se o token for perdido antes do setup, reinicie o serviço; um novo token é
gerado somente enquanto não houver administrador.

## 3. Senhas e sessões

- Senhas de usuários: Argon2id, `m=19456,t=2,p=1`, salt de 16 bytes e hash de
  32 bytes.
- Sessões: token aleatório de 32 bytes; o banco guarda somente o SHA-256.
- Cookie `livedock_session`: `HttpOnly`, `SameSite=Lax`, `Path=/`, expiração
  absoluta (padrão 12 h). `Secure` depende de `LIVEDOCK_SECURE_COOKIES=true`.
- CSRF: token por sessão em formulários e no cabeçalho `X-CSRF-Token` da API.
  O login anônimo usa cookie de duplo envio; o setup usa o token de bootstrap.
- Logout apaga a sessão no banco, revoga credenciais de reprodução e limpa o
  cookie.
- Sessões expiradas são removidas na autenticação e no login; a sessão de mídia
  é revogada.
- Usuário desativado não faz login; sessões e mídia são revogadas.
- `X-Forwarded-For` e `X-Forwarded-Proto` são aceitos somente de endereços em
  `LIVEDOCK_TRUSTED_PROXIES`.

Limitações: o rate limiting é em memória e reiniciado com o processo; não há
MFA, recuperação de senha, bloqueio permanente de conta ou auditoria imutável.
Atrás de um proxy reverso, configure o CIDR exato do proxy; não confie em
`X-Forwarded-*` de origens arbitrárias.

## 4. Autorização

- Administradores gerenciam usuários, câmeras e Gateway.
- Visualizadores só leem câmeras com permissão explícita.
- Todo acesso é verificado no backend; IDs de câmera/usuário não são usados
  como autorização.
- Câmeras desativadas não são servidas e seu caminho é removido do MediaMTX.
- A API não retorna senhas, credenciais da origem ou o hash de senha.
- A interface administrativa não exibe senhas armazenadas.

## 5. Credenciais das origens

- URL, usuário e senha da origem são cifrados com AES-256-GCM.
- AAD inclui versão, UUID da câmera e campo, impedindo troca entre registros.
- A chave-mestra de 32 bytes fica em `/etc/livedock/master.key`
  (`livedock:livedock 0600`), fora do SQLite e do Git.
- O banco em `/var/lib/livedock/livedock.db` fica `livedock:livedock 0600`.
- O Server precisa decifrar a origem para entregá-la ao MediaMTX; a credencial
  existe em memória e na configuração efetiva do MediaMTX durante a operação.
- O cliente nunca recebe a credencial upstream; recebe apenas o caminho e a
  credencial do Gateway.
- A Control API responde com a origem redigida (`<redacted>`), mas o MediaMTX
  mantém a URL recuperável em memória. Isso não é proteção absoluta.

Backup do banco sem a chave é inútil para as origens; backup da chave sem o
banco também. Proteja ambos e faça rotação se houver suspeita de compromisso.

## 6. Autenticação do Gateway

O MediaMTX usa `authMethod: http` e consulta o Server para cada ação:

- `read`: exige usuário, senha, câmera ativa e permissão;
- `api`: exige o usuário de serviço e senha local, a partir do loopback;
- `publish`, `playback`, `metrics`, `pprof`: negados.

O callback também aceita credenciais efêmeras `pb_*` criadas pelo proxy Web.
Elas são vinculadas ao usuário, sessão, câmera e caminho e validadas em cada
requisição.

O callback interno só é aceito de loopback direto. Requisições que chegam com
`Forwarded`, `X-Forwarded-For`, `X-Forwarded-Proto` ou `X-Real-IP` são
rejeitadas, mesmo em loopback, para impedir que um reverse proxy mal configurado exponha
`/internal/`. O reverse proxy também deve negar `/internal/` explicitamente.

Dispositivos gerenciados usam um namespace RTSP separado, `dev#<id>`. A senha é
aleatória, guardada apenas como SHA-256 e validada a cada autenticação contra:

- dispositivo não revogado;
- usuário existente e ativo;
- permissão atual do usuário;
- câmera ativa;
- caminho exato e ação `read`;
- validade da credencial de reprodução.

Token de API, senha de conta e credencial Web não são aceitos nesse namespace.
O prefixo `dev#` não pode ser criado como usuário de conta pela validação atual.

Se o Server estiver indisponível, o MediaMTX não recebe autorização e nega
novas conexões. Sessões já estabelecidas podem continuar até o `expireAt` ou
até serem encerradas por `kick`. Para reprodução Web, `expireAt` é limitado por
`LIVEDOCK_PLAYBACK_SESSION_TTL` (padrão 5 min). O Server executa `kick` em
revogações de permissão, mudança de papel/senha, desativação, logout, expiração
e exclusão/desativação de câmera. Após reinício, as credenciais Web efêmeras
anteriores não são reaproveitadas e são reconciliadas pelo Server.

Revogações usam os endpoints de sessões RTSP, HLS e WebRTC da 1.21.4.
Conexões RTSP não identificam usuário e câmera o suficiente para um kick
seletivo; o Server usa o identificador da sessão RTSP.

### Dispositivos gerenciados

- O registro autentica a conta com Argon2id, exige HTTPS (ou loopback/proxy
  confiável) e tem rate limiting.
- Access tokens de 32 bytes (SHA-256 no banco), validade padrão de 30 min.
- Refresh tokens de uso único e rotação imediata, validade padrão de 30 dias.
- A senha da conta não é armazenada nem registrada em log.
- A credencial RTSP é independente e só serve para `read` do caminho autorizado.
- Revogar um dispositivo encerra apenas suas sessões; desativar o usuário
  revoga todos os dispositivos; remover permissão ou desativar câmera encerra o
  caminho afetado.
- O catálogo não expõe origem, credencial upstream, segredos do Server ou
  configuração do MediaMTX.
- Não há coleta de IMEI, MAC, serial ou advertising ID.

## 7. SSRF

O cadastro aceita apenas `rtsp://`, sem userinfo, fragmento ou esquema
arbitrário. A resolução DNS é validada no momento do cadastro. Endereços
privados RFC1918, CGNAT e ULA são permitidos para câmeras locais. Loopback,
link-local, multicast, broadcast e faixas especiais são bloqueados, salvo
exceção explícita em `LIVEDOCK_ORIGIN_ALLOWED_CIDRS`.

Riscos residuais:

- DNS pode mudar depois da validação (DNS rebinding).
- O MediaMTX resolve a origem novamente ao conectar.
- Redirecionamentos e comportamento do cliente RTSP upstream não são
  totalmente controlados pelo Server.
- Endereços públicos permitidos podem alcançar serviços públicos; a
  segmentação de rede continua sendo a defesa principal.
- Não há prova formal de resistência a SSRF.

Visualizadores não podem cadastrar ou alterar origens.

## 8. Logs e erros

- Logs de requisição registram método, caminho sem query, status, duração,
  bytes e IP remoto.
- Senhas, access tokens, refresh tokens, credenciais RTSP, URLs completas de
  origem e corpos JSON não são registrados.
- O logger não imprime a identificação do dispositivo em mensagens de erro de
  autenticação; eventos administrativos registram apenas o ID próprio.
- O log de inicialização não inclui a URL pública de RTSP.
- Erros da API são genéricos e não devolvem stack trace ou segredo.
- O journald é o destino; trate-o como dado operacional sensível.

## 9. Transporte e HTTPS

Nesta fase o painel é HTTP em loopback, acessado por túnel SSH. Não há TLS
próprio, HSTS, proxy reverso homologado ou certificado gerenciado pelo Server.
Para publicar o painel:

- mantenha o listener em loopback ou em interface privada;
- termine TLS em um proxy reverso confiável;
- configure `LIVEDOCK_SECURE_COOKIES=true`;
- configure `LIVEDOCK_TRUSTED_PROXIES` somente com o proxy;
- restrinja o acesso por firewall/VPN;
- valide CSRF, redirecionamentos, CSP e cabeçalhos antes de expor;
- lembre que o proxy HTTP não encaminha ICE/UDP.

O procedimento está em [docs/web/REVERSE-PROXY.md](../web/REVERSE-PROXY.md).

A API de dispositivos exige HTTPS com validação normal de certificado. Ela recusa
registro, renovação e uso de tokens quando a requisição chega em texto claro por
interface não loopback e não vem de proxy confiável com
`X-Forwarded-Proto: https`. Não há fallback para HTTP nem TrustManager
permissivo no APP.

RTSP continua em claro. Use LAN confiável ou VPN.

## 9.1 Atualizações Android

O Server distribui APKs disponibilizados pelo administrador, mas não possui a
chave privada Android, não assina artefatos e não é uma autoridade de
certificação. Upload e publicação verificam estrutura ZIP, manifesto, package
e versões; cada download verifica tamanho e SHA-256. O Server **não verifica a assinatura
APK** nem autenticam o certificado. O administrador é responsável por usar uma
origem confiável. A validação criptográfica definitiva é feita pelo instalador
Android, complementada pela conferência de identidade do APP contra o aplicativo
instalado.

Os APKs ficam em diretório privado (`LIVEDOCK_UPDATES_DIR`, padrão
`/var/lib/livedock/updates`), com nomes gerados pelo Server a partir do SHA-256,
permissões restritivas, temporários, movimentação atômica, limite por arquivo e
limite agregado (`LIVEDOCK_UPDATES_MAX_TOTAL_BYTES`). Não há diretório estático
público. Autorização administrativa, CSRF, confirmação de origem, vaga de
validação e reserva de espaço precedem a escrita temporária. O SQLite guarda
apenas metadados. Contas referenciadas no histórico de atualizações podem ser
desativadas, mas não excluídas. Download e consulta usam a sessão
Managed existente, revalidam revogação/expiração em cada requisição, não aceitam
token em query string e não registram Authorization. Retirada bloqueia novos
downloads, mas não desinstala nem apaga um APK que já tenha saído do Server.

O modelo de ameaças, a validação no cliente e as limitações estão em
[Android updates](../architecture/ANDROID-UPDATES.md). A chave privada Android
nunca deve ser copiada para o Server, containers, CI, backups do Server ou
ferramentas de recuperação. O pin do certificado oficial permanece no processo
de release do projeto; forks usam seu próprio package e certificado.

## 10. Limitações e pendências

- Sem auditoria de segurança independente ou teste de intrusão.
- Sem MFA, recuperação de senha, bloqueio de conta ou trilha de auditoria.
- Sem rate limiting distribuído; uma instância em memória.
- Sem TLS/proxy homologado. A homologação do APP gerenciado pela rede real
  depende do reverse proxy, DNS e firewall; bloqueador registrado na Fase 06.
- Sem homologação com câmeras reais, H.265, NAT/VPN ou muitos espectadores.
- Docker Compose Linux foi validado em ARM64 e AMD64; Docker Desktop e
  publicação de imagens não fazem parte da Alpha.
- Sem M3U ou multi-tenancy. O APP gerenciado foi implementado para um servidor
  por dispositivo nesta fase.
- A revogação seletiva de sessão já aberta depende da Control API. O Server
  verifica o plano de controle a cada 5 s e não descarta a pendência por
  idade. O watchdog contém após a tolerância, mas 30 s não é um limite
  universal de entrega: mídia em buffer, agendamento e falha do supervisor
  permanecem fora. A contenção afeta todos os visualizadores.
- Sem garantia de revogação de mídia já entregue a buffers do navegador ou de
  pacotes em voo; consulte [docs/web/SECURITY.md](../web/SECURITY.md).
- Revogação RTSP foi corrigida para os endpoints oficiais, mas a matriz
  completa de revogação RTSP desta atividade é limitada.
- A chave-mestra e o banco devem ser protegidos e copiados juntos.

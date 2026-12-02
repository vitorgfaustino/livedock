# LiveDock Web - Segurança

**Estado:** Fases 05/06/06A/06B, 07A e 07B integradas; Fase 07C homologada no ambiente de desenvolvimento, com HTTPS operacional no ambiente de desenvolvimento. Versão do Server:
`0.1.0-alpha.2`. Não houve auditoria de segurança independente.

## 1. Modelo de exposição

- Administração, monitoramento, API, HLS e sinalização WHEP usam a mesma origem
  HTTP do LiveDock Server.
- O Server escuta em loopback por padrão. O acesso de desenvolvimento usa túnel
  SSH; produção deve usar HTTPS no proxy reverso aprovado.
- Os serviços HTTP do MediaMTX (HLS em `127.0.0.1:8888` e WHEP em
  `127.0.0.1:8889`) continuam em loopback. O navegador não fala diretamente com
  eles.
- O Control API do MediaMTX continua em `127.0.0.1:9997`.
- RTSP continua em `8554/tcp`, autenticado pelo Server, e deve ser restrito à
  LAN/VPN pelo firewall.
- ICE/WebRTC usa UDP. A porta ICE precisa ser alcançável pelo navegador na
  LAN/VPN; um proxy HTTP não encaminha UDP. Não há TURN nem STUN externo nesta
  fase.
- Nenhuma porta foi publicada na internet. Firewall, reverse proxy, DNS e VPN não foram
  alterados nesta execução.

## 2. Autenticação e sessão

- Login por usuário e senha Argon2id; não há credencial padrão.
- Sessão com token aleatório; o banco guarda somente SHA-256.
- Cookie `livedock_session`: `HttpOnly`, `SameSite=Lax`, `Path=/` e expiração
  absoluta. O nome anterior `camdeck_session` deixou de ser emitido na Fase
  07C; sessões Web antigas foram invalidadas de forma controlada e documentada. `Secure` é habilitado por `LIVEDOCK_SECURE_COOKIES=true` atrás de
  HTTPS.
- CSRF por sessão em formulários e no cabeçalho `X-CSRF-Token`. O login
  anônimo usa cookie de duplo envio.
- Sessão expirada, usuário desativado, usuário excluído e logout invalidam a
  sessão e revogam as credenciais de reprodução.
- O Server aceita `X-Forwarded-For` e `X-Forwarded-Proto` somente quando o
  peer imediato pertence a `LIVEDOCK_TRUSTED_PROXIES`. Sem essa configuração,
  cabeçalhos encaminhados são ignorados para IP e esquema.
- Limitações: rate limiting em memória; sem MFA, recuperação de senha,
  bloqueio permanente ou auditoria imutável.

## 3. Autorização do monitoramento

A lista de câmeras na interface não é o controle de acesso. O backend valida
toda requisição de página, API e mídia:

- sessão existente e não expirada;
- usuário existente e habilitado;
- papel `admin` ou permissão `can_read` na câmera;
- câmera habilitada;
- caminho `livedock-*` existente;
- para WHEP, CSRF e origem permitida.

Administradores têm acesso implícito a todas as câmeras. Visualizadores veem
somente as câmeras autorizadas. Uma câmera desativada deixa de ser servida e
as sessões de mídia associadas são encerradas. Retirar a permissão de uma
câmera preserva o login e os outros streams autorizados.

O polling do monitor distingue sessão inválida (`401`, redireciona para login)
de proibição do monitor (`403`, encerra reprodução e polling até recarregar,
sem logout). Uma câmera indisponível ou proibida para a sessão não inicia
outro perfil ou transporte para tentar contornar a negativa. Falhas
transitórias mantêm o polling; após duas falhas, a reprodução só retoma
depois de nova resposta válida.

## 4. Credenciais efêmeras de reprodução

O navegador nunca recebe:

- URL ou credencial upstream da câmera;
- chave-mestra;
- senha administrativa da Control API;
- senha armazenada do usuário;
- token permanente do MediaMTX.

Fluxo:

1. O Server autentica a sessão e a permissão da câmera.
2. O Server cria um usuário e segredo aleatórios e efêmeros, prefixados por
   `pb_`, vinculados a usuário, sessão, câmera e caminho. O TTL padrão é 2 min e
   é renovado a cada requisição autorizada.
3. O proxy interno injeta essas credenciais no MediaMTX via Basic Auth.
4. O callback HTTP do MediaMTX valida o segredo, o caminho, a sessão, o usuário
   e a permissão antes de autorizar a leitura.
5. O navegador recebe somente caminhos relativos em `/media/hls/...` e
   `/media/whep/...`.

O MediaMTX mantém internamente o cookie de sessão HLS. O Server o captura e
reinjeta nas requisições internas, sem repassar `Set-Cookie` ao navegador. O
identificador de sessão WebRTC do MediaMTX não é exposto: o navegador recebe um
identificador opaco do proxy.

O TTL da credencial efêmera não é o tempo máximo de uma sessão WebRTC já
estabelecida. O callback informa `expireAt` ao MediaMTX, limitado por
`LIVEDOCK_PLAYBACK_SESSION_TTL` (padrão 5 min) e pela expiração da sessão LiveDock.
Revogações normais usam `kick` imediato no Control API.

## 5. Proxy de mídia e SSRF

- `LIVEDOCK_MEDIAMTX_HLS` e `LIVEDOCK_MEDIAMTX_WHEP` são destinos fixos de
  configuração; não há URL arbitrária por requisição.
- O caminho é validado contra o banco e contra o prefixo do caminho da câmera.
- Componentes de caminho HLS aceitam somente letras, números, ponto, sublinhado
  e hífen; `..`, barras invertidas e segmentos vazios são rejeitados.
- Redirecionamentos do MediaMTX são seguidos somente no mesmo host e dentro do
  caminho da câmera.
- O cliente HTTP interno não usa proxy de ambiente e não segue redirecionamentos
  para outros hosts.
- Cabeçalhos do navegador não são repassados: o proxy define `Authorization`
  interno, `Accept`, `Content-Type` e o cookie interno.
- `Set-Cookie`, `Server`, CORS e cabeçalhos administrativos do upstream não são
  copiados para o navegador.

Riscos residuais: o proxy depende de um host MediaMTX confiável configurado
pelo operador; DNS rebinding em origens RTSP continua sendo uma pendência da
Fase 04. Não há proxy HTTP genérico.

## 6. CSRF, origem e cabeçalhos

- Operações WHEP (`POST`, `PATCH`, `DELETE`) exigem `X-CSRF-Token` da sessão.
- Quando `Origin` está presente, host e esquema precisam coincidir com a
  requisição. O esquema esperado vem de TLS direto ou, para um peer em
  `LIVEDOCK_TRUSTED_PROXIES`, de `X-Forwarded-Proto`/`X-Forwarded-Scheme`. Um
  acesso loopback por túnel SSH é HTTP; o reverse proxy externo envia HTTPS. Hosts com
  `:443` ou `:80` padrão são normalizados. `LIVEDOCK_SECURE_COOKIES=true` não
  força mais um esquema HTTPS para um túnel HTTP local.
- O reverse proxy deve enviar `X-Forwarded-Proto` e preservar o `Host` externo. Sem esses
  cabeçalhos, a validação de origem continua fail-closed.
- Requisições marcadas como `cross-site` são recusadas.
- CSP: scripts, estilos, imagens, mídia e workers são locais. O hash do bloco
  de estilo interno do HTMX 2.0.4 está autorizado. Não há script inline.
- `X-Frame-Options: DENY` e `frame-ancestors 'none'` impedem incorporação.
- `Cross-Origin-Resource-Policy: same-origin`, `X-Content-Type-Options:
  nosniff`, `Referrer-Policy: no-referrer` e `Permissions-Policy` restritiva.
- Páginas, API e mídia autenticada usam `Cache-Control: no-store`.
- HSTS é enviado somente quando `LIVEDOCK_SECURE_COOKIES=true`.

## 7. Revogação: resultados e limites

| Evento | HLS | WebRTC | RTSP |
|---|---|---|---|
| Permissão removida | Com login válido, novas playlists/variantes/segmentos da câmera recebem `403`; sessão HLS do MediaMTX é encerrada por `kick`. Buffer já entregue pode permanecer curto. | Sessão da câmera é encerrada por `kick`; novas sinalizações são negadas. Pacotes em trânsito podem chegar por instantes. | Sessão ativa é encerrada por `kick` nos endpoints `rtspconns`/`rtspsessions`. |
| Logout | Sessão invalidada; grants e sessões HLS encerrados. | Sessão invalidada; DELETE do navegador e `kick` encerram a sessão. | Sessão invalidada; `kick` encerra leitores RTSP. |
| Expiração de sessão | Novas requisições recebem `401`; grant é revogado no primeiro acesso expirado. | `expireAt` e `kick` encerram a sessão; a página consulta a sessão a cada 20 s. | `kick`/expiração conforme MediaMTX. |
| Usuário desativado | Sessões apagadas, grants revogados, HLS encerrado. | Sessões apagadas, grants revogados, WebRTC encerrado. | `kick` por usuário. |
| Câmera desativada | Novas requisições recebem `403`; sessões da câmera encerradas. | Sessões da câmera encerradas. | Sessões da câmera encerradas. |
| Server indisponível | Novas autenticações e requisições pelo proxy falham. Mídia já entregue no buffer local pode continuar por curto intervalo. | Novas autenticações falham. Sessão ativa pode continuar até `expireAt`; o shutdown gracioso revoga antes de sair. | Novas autenticações falham; sessão ativa limitada pelo MediaMTX. |

Evidências desta atividade:

- HLS: playlist, variante e segmento responderam `401` após revogação; a sessão
  HLS do MediaMTX foi encerrada.
- WebRTC: duas sessões sintéticas foram encerradas por `kick` após remoção de
  permissão e após expiração de sessão; o navegador recebeu `401` e voltou ao
  login.
- Logout: as sessões HLS sintéticas ativas foram encerradas e as requisições
  seguintes falharam.
- Server parado: uma nova autenticação HLS direta no MediaMTX retornou `401`;
  após reiniciar, voltou a `200`.
- Shutdown gracioso: o Server revoga as sessões de reprodução antes de encerrar;
  o MediaMTX registrou as sessões como `terminated`.
- RTSP: o cliente de controle foi corrigido para usar os endpoints oficiais
  `rtspconns` e `rtspsessions`. A validação funcional de revogação RTSP desta
  atividade é limitada; a Fase 04 já havia validado o `kick` RTSP no ambiente.

Não se declara revogação imediata integral. Mídia já decodificada, buffers do
navegador e pacotes em voo não podem ser recuperados. O intervalo residual de
uma sessão ativa após queda abrupta do Server é limitado por
`LIVEDOCK_PLAYBACK_SESSION_TTL` (padrão 5 min) e pelo `expireAt` informado ao
MediaMTX. O cliente também encerra os players após duas falhas de consulta.

## 8. Privacy Mode

Implementado:

- nenhuma gravação, thumbnail ou captura de imagem;
- nenhum poster ou frame persistido;
- `Cache-Control: no-store` em páginas, API e mídia;
- `Referrer-Policy: no-referrer`;
- players encerrados quando a aba fica oculta;
- players encerrados ao sair da página ou fazer logout;
- streams não selecionados não iniciam;
- ao maximizar, as demais conexões são liberadas.

Limitações explícitas:

- um navegador não impede screenshots, gravação de tela, extensões maliciosas,
  DevTools ou captura pelo sistema operacional;
- mídia já entregue e buffers locais podem permanecer por um curto intervalo;
- o proxy mantém cookies internos do MediaMTX em memória durante a sessão;
- DRM não é implementado e não é prometido;
- o modo privacidade é básico nesta fase; a especificação completa do produto
  continua pendente.

## 9. Streams, áudio, PiP e logs

- MAIN e SUB usam caminhos distintos (`livedock-<id>` e `livedock-<id>-sub`) e as
  mesmas permissões da câmera. A autorização resolve o caminho para a câmera e
  rejeita um caminho de stream inexistente.
- A troca MAIN/SUB libera a sessão anterior. O player não mantém duas conexões
  simultâneas para a mesma câmera.
- Áudio é local ao navegador e começa em volume zero. Não há captura de
  microfone; a Permissions-Policy continua negando microfone e câmera.
- PiP usa a API nativa. Ao ocultar a aba sem PiP, os players são encerrados; com
  PiP, somente ele permanece. Logout, sessão expirada e revogação encerram o PiP.
- A listagem administrativa de câmeras não captura nem persiste imagens,
  thumbnails, snapshots ou miniaturas. A limpeza de chaves legadas com prefixo
  `camdeck.cameras.snapshots.` ocorre globalmente na inicialização Web, em
  qualquer página, sem depender de autenticação; preferências legítimas são
  preservadas.
- O diálogo de endpoints exibe somente caminhos do Gateway, sem credenciais ou
  userinfo upstream. A cópia usa a API de clipboard do navegador ou fallback
  local, sem enviar o endpoint a terceiros.
- `/logs` exige papel de administrador no backend. A página lê somente dois
  arquivos configurados, com `Lstat` regular, limite de 4 MiB/5.000 linhas,
  no máximo 1.000 registros, sanitização de credenciais e escape HTML. Não há
  shell, journald irrestrito, `sudo` ou caminhos fornecidos pelo navegador.
- O Server grava `/var/log/livedock/livedock-server.log` com `0600`; o MediaMTX
  grava `/var/log/mediamtx/mediamtx.log` com `0640` e o serviço do Server tem
  apenas o grupo necessário para leitura. O logrotate mantém 7 rotações e
  limita cada arquivo a 10 MiB.
- O logout remove a sessão e o cookie CSRF, revoga as credenciais de reprodução
  e encerra os players/PiP. O redirecionamento é `303` para `/login`.

## 10. Proxy reverso e HTTPS

A preparação está em [REVERSE-PROXY.md](REVERSE-PROXY.md). Pontos críticos:

- uma única origem externa para administração, monitoramento, API, HLS e WHEP;
- MediaMTX HTTP em loopback;
- `LIVEDOCK_SECURE_COOKIES=true`;
- `LIVEDOCK_TRUSTED_PROXIES` restrito ao proxy;
- HSTS, cookies `Secure`, URLs relativas e CSP;
- ICE/UDP não é encaminhado pelo proxy HTTP;
- reverse proxy, DNS, firewall e VPN não foram modificados nesta execução; o HTTPS foi
  validado com a configuração existente do reverse proxy.

## 11. Riscos residuais e bloqueadores

Antes de produção:

- **validado na 06A:** câmeras reais autorizadas, TLS/reverse proxy, cookies `Secure`,
  trusted proxies, H264 WebRTC e H264/H265 HLS;
- **validado na 06A:** revogação de dispositivo com encerramento de sessão
  RTSP em um fluxo real; a matriz completa de revogação continua pendente;
- H265 WebRTC depende do navegador; Chromium não oferece HEVC e usa HLS;
- **validado na 07A:** SSRF e DNS rebinding nas origens RTSP, com pinagem
  numérica e respostas DNS mistas rejeitadas;
- **validado na 07A:** vínculo da sessão WHEP ao navegador e retorno ao SUB ao
  silenciar áudio; a interação audível no tablet não foi repetida;
- validar ICE/UDP na LAN e VPN, incluindo NAT e candidatos;
- medir 12 streams simultâneos, CPU, memória, banda e número de espectadores;
- testar Safari e HLS nativo;
- acompanhar o aviso GO-2026-6278 do MediaMTX 1.21.4; o caminho vulnerável exige
  origem `rtsp+ws`/`rtsps+ws`, rejeitada pelo LiveDock;
- executar auditoria de segurança independente.

Falhas que permitam acesso continuado indevido devem ser tratadas como
bloqueadores. Nenhuma auditoria independente foi executada.

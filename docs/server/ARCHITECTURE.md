# LiveDock Server — Arquitetura

**Estado:** Fases 06A/06B, 07A e 07B integradas; Fase 07C homologada no ambiente de desenvolvimento, versão
`0.1.0-alpha.2`. A 07A adiciona retry de revogação, pinagem de origem,
isolamento WHEP, bundle nativo e Docker Compose. A 07C consolida a identidade
técnica LiveDock.
**Escopo:** plano de controle essencial, administração, monitoramento Web,
gerenciamento do MediaMTX Gateway e integração do APP gerenciado. Não inclui
M3U, gravação, transcodificação, mosaicos no servidor ou multi-tenancy.

## 1. Componentes

```text
Navegador (administração + /monitor + /media/*)
        │ SSH tunnel ou HTTPS futuro
        v
LiveDock Server :8080 (loopback)
  ├── HTML + HTMX + HLS.js incorporados
  ├── REST /api/v1
  ├── SQLite /var/lib/livedock/livedock.db
  ├── chave-mestra /etc/livedock/master.key
  ├── proxy HLS/WHEP com credencial efêmera
  └── Control API 127.0.0.1:9997
        │
        v
MediaMTX 1.21.4
  ├── RTSP :8554 (LAN/VPN)
  ├── HLS/WHEP HTTP 127.0.0.1:8888/8889
  └── ICE :8189/udp (LAN/VPN)
        │ autenticação HTTP externa
        └── POST /internal/mediamtx/auth
```

O Server é a fonte autoritativa das câmeras. O MediaMTX é o plano de vídeo e
não é bifurcado. O Server não decodifica, não grava e não transcodifica. O
navegador recebe mídia pela mesma origem do Server; os serviços HTTP do
MediaMTX permanecem em loopback. A mídia WebRTC usa ICE/UDP diretamente entre o
navegador e o MediaMTX.

## 2. Processo e implantação

- Binário estático em `/opt/livedock/releases/<versão>`, link
  `/opt/livedock/livedock-server`, usuário `livedock`.
- Configuração em `/etc/livedock/server.env` (`root:root 0600`), lida pelo
  systemd/Docker antes do drop de privilégios.
- Chave-mestra em `/etc/livedock/master.key` (`livedock:livedock 0400`).
- Banco em `/var/lib/livedock/livedock.db` (`livedock:livedock-db 0640` com
  watchdog instalado), WAL; o diretório é setgid para o grupo de leitura. Sem
  watchdog, o banco continua `livedock:livedock 0600` em diretório `0700`.
- Unidade `livedock-server.service` com `NoNewPrivileges`, `ProtectSystem=strict`,
  `ProtectHome`, `PrivateTmp`, `CapabilityBoundingSet=` vazio,
  `ReadWritePaths=/var/lib/livedock`, `AF_NETLINK` e reinício automático.
- Watchdog independente: `livedock-watchdog.service` (conta dedicada,
  somente leitura), `livedock-watchdog-apply.path`/`.service` (helper root
  one-shot com alvo fixo) e drop-in `mediamtx.service` com condição/guard.
  Estado informativo em `/var/lib/livedock-watchdog`; o helper root grava o
  marcador/trava de contenção root-owned, que o supervisor não privilegiado
  não pode remover. Status sanitizado em `/run/livedock-watchdog/status.json`.
- O Server escuta `127.0.0.1:8080` por padrão. O MediaMTX Control API escuta
  `127.0.0.1:9997`. Nenhum dos dois é exposto à LAN.
- Logs dedicados: `/var/log/livedock/livedock-server.log` (`livedock:livedock
  0600`) e `/var/log/mediamtx/mediamtx.log` (`mediamtx:mediamtx 0640`). O
  serviço do Server recebe o grupo suplementar `mediamtx` apenas para leitura.
  O logrotate mantém 7 rotações de até 10 MiB.

## 3. Dependências

| Dependência | Uso | Licença | Justificativa |
|---|---|---|---|
| `modernc.org/sqlite` | SQLite | BSD-3-Clause | Driver puro Go, sem CGO, compila para AMD64/ARM64 e evita instalar toolchain C na container |
| `golang.org/x/crypto/argon2` | Senhas | BSD-3-Clause | Argon2id, parâmetros explícitos, sem implementação caseira |
| Biblioteca padrão | HTTP, HTML, AES-GCM, JSON, TLS futuro | BSD-3-Clause | Menor superfície e manutenção |
| HTMX 2.0.4 local | Interação leve | Zero-Clause BSD | Sem CDN, sem Node.js; apenas atualização de status do Gateway |
| HLS.js 1.7.4 local | Reprodução HLS no navegador | Apache-2.0 | Sem CDN; fallback para HLS nativo quando MSE não está disponível |

As licenças diretas foram conferidas no host de build. O arquivo
`server/internal/web/static/HTMX-LICENSE.txt` acompanha a distribuição do
HTMX; os demais módulos mantêm suas licenças permissivas no cache de módulos.

Não há Redis, PostgreSQL, React, Vue, Angular ou framework Go de roteamento.

## 4. Modelo de dados

Migrações versionadas em `internal/database/database.go`.

| Tabela | Finalidade |
|---|---|
| `users` | Administradores e visualizadores; hash Argon2id; papel; desativação |
| `cameras` | Identidade estável, nome, caminho `livedock-<id>`, ativação |
| `sources` | Tabela legada da Fase 06A; mantida para rollback e espelhada a partir do MAIN |
| `camera_streams` | MAIN/SUB, URL e credencial opcionais por stream, cifradas com AES-256-GCM; PK `(camera_id, role)` |
| `camera_permissions` | Leitura por usuário e câmera, com FK em cascata |
| `sessions` | Hash do token, CSRF, expiração, IP e user-agent |
| `devices` | Dispositivos do APP: identificador do Server, usuário, tokens de API/renovação e credencial RTSP, todos em hash; estado de revogação e última comunicação |
| `settings` | Token de bootstrap e configurações essenciais |
| `gateway_paths` | Hash da última origem aplicada ao MediaMTX, para reconciliação |
| `media_revocations` | Escopos pendentes, severidade crítica/rotineira, idade e tentativa mais recente (schema 9) |
| `media_grants` | Relação entre identificador efêmero Web, sessão e câmera, sem segredo de reprodução |
| `media_admissions` | IDs do MediaMTX autorizados após a revisão pendente do mesmo escopo |

A URL e a credencial de cada stream usam AAD que autentica a versão, o UUID da
câmera e o campo; os campos SUB usam o prefixo `sub_`. A chave-mestra não fica
no banco. A senha de usuário usa
Argon2id com `m=19456,t=2,p=1`, salt de 16 bytes e hash de 32 bytes.

## 5. Integração com MediaMTX

### Autenticação

O MediaMTX usa `authMethod: http` e chama
`http://127.0.0.1:8080/internal/mediamtx/auth` para cada ação. O Server:

- autoriza `read` de conta somente para usuário existente, câmera ativa e
  permissão explícita (administradores têm acesso implícito);
- autoriza `read` de dispositivo no namespace reservado `dev#`, validando
  dispositivo ativo, usuário ativo, permissão atual, câmera ativa, caminho exato,
  validade da credencial de reprodução e ação somente de leitura;
- autoriza `api` somente para o usuário de serviço configurado, a partir do
  loopback;
- nega `publish`, `playback`, `metrics` e `pprof`;
- devolve `expireAt` curto para a reprodução Web e a validade da credencial
  (30 dias por padrão) para dispositivos, evitando interrupções periódicas;
- aceita o callback apenas de loopback direto e rejeita cabeçalhos
  `Forwarded`/`X-Forwarded-*`/`X-Real-IP`, impedindo a exposição acidental pelo
  reverse proxy; o proxy também deve negar `/internal/`;
- nega novas autorizações se o Server estiver indisponível; sessões já
  estabelecidas não têm essa garantia.

### Reprodução Web

O navegador usa a mesma origem do Server:

- `/media/hls/<caminho>/...` faz proxy do HLS do MediaMTX;
- `/media/whep/<caminho>` faz proxy da sinalização WHEP;
- `/api/v1/monitor/cameras` fornece somente IDs, nomes, estado e caminhos
  MAIN/SUB das câmeras autorizadas.

O HLS.js 1.7.4 é local. O Server mantém os cookies internos de sessão HLS do
MediaMTX, captura o `Location` opaco do WHEP e não expõe o identificador de
sessão do MediaMTX ao navegador.

Cada requisição de mídia valida sessão, usuário, permissão, câmera e caminho.
Uma credencial efêmera `pb_*` é criada por usuário/sessão/caminho, renovada a
cada requisição e validada pelo callback do MediaMTX. MAIN e SUB têm grants,
cookies HLS e sessões WHEP separados; a revogação da câmera atinge os dois
caminhos. A revogação usa `kick` nos endpoints oficiais de sessões RTSP, HLS
e WebRTC. Uma auditoria periódica consulta a autorização atual como segunda
linha de defesa. A fila em SQLite também distingue sessões antigas quando a
autorização já tiver sido restaurada.

### Control API

O Server chama a Control API oficial em `127.0.0.1:9997` com Basic Auth. Os
caminhos gerenciados usam o prefixo `livedock-`. A API não é exposta aos
usuários e não é proxyada para o navegador.

Uma verificação de `GET /v3/info` com timeout de 1,5 s roda a cada 5 s.
O mesmo worker agrupa as pendências e inventaria sessões por transporte.
A configuração de caminhos continua em um ciclo separado. A resposta de
saúde do Server não certifica a Control API ou entrega de mídia.

O watchdog é um binário Go separado, com leitura somente leitura do SQLite.
Ele não substitui a reconciliação: após a tolerância, apenas uma revogação
crítica não confirmada dispara a parada global. A confirmação exige o
MediaMTX inativo e um marcador persistente; o drop-in do MediaMTX e o guard
root bloqueiam o reinício. A retomada é manual. Consulte
[watchdog](../administration/MEDIA-WATCHDOG.pt-BR.md) e o
[relatório](../audits/ALPHA-03E1-OPERATIONAL-SECURITY.md).

### Reconciliação

O reconciliador roda no início e a cada 30 segundos, além de um gatilho após
alterações. Ele:

1. lê as câmeras ativas do SQLite e decifra as origens;
2. lista os caminhos do MediaMTX;
3. adiciona caminhos ausentes;
4. aplica `PATCH` quando o hash da origem mudou;
5. remove caminhos `livedock-*` que não correspondem a câmeras ativas;
6. registra o hash aplicado em `gateway_paths`.

O hash é necessário porque a Control API redige usuário e senha da origem nas
respostas. Sem ele, o Server tentaria `PATCH` a cada ciclo. Caminhos manuais
sem o prefixo `livedock-` não são removidos.

Alterações da Control API não são consideradas persistidas em disco. Após um
reinício do MediaMTX, o reconciliador recria os caminhos. Uma falha de
decifragem aborta a reconciliação em vez de remover caminhos por engano.

## 6. Sessões, CSRF e autorização

- Token de sessão aleatório de 32 bytes; apenas o SHA-256 é armazenado.
- Cookie `HttpOnly`, `SameSite=Lax`, `Secure` quando
  `LIVEDOCK_SECURE_COOKIES=true`.
- Expiração absoluta configurável (padrão 12 h).
- CSRF por sessão em formulários e cabeçalho `X-CSRF-Token` na API.
- Bootstrap anônimo com cookie de duplo envio no login.
- Autorização de backend em todas as rotas administrativas e de câmera.
- Usuário desativado não faz login e tem sessões, credenciais efêmeras e
  sessões de mídia revogadas.
- IP e esquema efetivos usam `X-Forwarded-*` somente de proxies listados em
  `LIVEDOCK_TRUSTED_PROXIES`.
- Revogação: mudança de senha, papel, permissão ou estado apaga sessões web e
  executa `kick` das sessões RTSP/HLS/WebRTC correspondentes. Logout e expiração
  também revogam as credenciais de reprodução.

## 6.1 Dispositivos gerenciados

O registro troca a senha da conta por credenciais do dispositivo somente após
autenticação Argon2id. A senha da conta não é armazenada. O Server gera um
identificador próprio, sem IMEI, MAC, serial ou advertising ID.

- A API de dispositivo usa `Authorization: Bearer` e somente tokens de acesso
  aleatórios de 32 bytes, armazenados como SHA-256. Não há JWT.
- Access token padrão de 30 min; refresh token de uso único com validade de 30
  dias e rotação imediata.
- A credencial RTSP é independente: usuário `dev#<id>` e senha aleatória de 24
  bytes, aceita apenas no callback RTSP do MediaMTX. A validade deslizante é de
  30 dias, renovada pelo catálogo; a revogação usa `kick`.
- O catálogo devolve somente ID estável, nome, estado, caminho e endpoint
  primários, além de `main`/`sub` quando existirem. Nunca devolve origens,
  credenciais upstream ou configuração do MediaMTX.
- O APP aplica HTTPS com validação padrão de certificado e hostname. O Server
  recusa registro/renovação em texto claro fora do loopback/proxy confiável.
- Revogar um dispositivo encerra apenas as sessões dele. Desativar o usuário
  revoga todos os dispositivos. Remover permissão ou desativar câmera encerra as
  sessões daquele caminho.
- A tela `/devices` lista nome, usuário, registro, última comunicação, estado e
  ação de revogação. Não há inventário de hardware nem telemetria.

Limitações: a revogação seletiva de sessão já aberta depende do `kick` do
MediaMTX e da leitura posterior do inventário. Durante uma falha persistente,
a sessão pode permanecer; não há limite automático homologado. A contenção
emergencial fica no terminal administrativo. RTSP continua sem criptografia
de transporte.

## 7. SSRF e origens

O cadastro aceita apenas `rtsp://`, sem userinfo, fragmento ou esquema
arbitrário. Endereços privados são permitidos; loopback, link-local,
multicast e faixas especiais são bloqueados, salvo exceção explícita em
`LIVEDOCK_ORIGIN_ALLOWED_CIDRS`. A resolução DNS é validada no cadastro.

Limitações residuais: DNS pode mudar depois da validação; o MediaMTX resolve a
origem novamente; redirecionamentos RTSP e o comportamento do cliente upstream
não são controlados pelo Server. A segmentação de rede continua necessária.

## 8. Logs administrativos

`GET /logs` exige administrador. O Server lê apenas os dois caminhos
configurados, rejeita arquivos não regulares, limita a 4 MiB e 5.000 linhas por
fonte, filtra em memória e devolve no máximo 1.000 registros. A sanitização
remove senhas, tokens, cookies, chaves, userinfo de URLs RTSP/HTTP e
`Authorization: Bearer`. O template escapa todo o conteúdo. Não há execução de
comandos, shell, `sudo` ou journald irrestrito. O logrotate mantém 7 rotações de
até 10 MiB por serviço.

## 9. Limites desta fase

- Sem TLS próprio; o painel é loopback e o acesso remoto usa túnel SSH/reverse proxy. A
  Fase 06A validou HTTPS/reverse proxy; reverse proxy, DNS e firewall não foram alterados na 06B.
- Sem MFA, recuperação de senha ou auditoria imutável.
- Sem M3U, gravação, transcodificação ou mosaicos no servidor.
- A API de dispositivos e o RTSP do dispositivo foram validados com câmeras
  reais em HTTPS/reverse proxy; a revogação de uma sessão em andamento depende do `kick`.
- A grade Web tem no máximo 12 posições. Paginação para mais de 12 câmeras
  ainda não foi implementada.
- Áudio real não foi validado: as câmeras disponíveis não expõem faixa de áudio.
  O estado `Sem áudio`, o volume persistido e o bloqueio de múltiplos áudios
  foram validados na interface.
- Safari/HLS nativo, NAT/VPN e muitos espectadores continuam pendentes.
- Consulte [USAGE](../web/USAGE.md), [SECURITY](../web/SECURITY.md) e
  [REVERSE-PROXY](../web/REVERSE-PROXY.md).

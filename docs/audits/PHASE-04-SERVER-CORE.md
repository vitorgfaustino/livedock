# Fase 04 — CamDeck Server essencial

**FASE 04 — APROVADA COM RESSALVAS, AGUARDANDO MERGE EM DEVELOP.**

25/11/2026

## Aprovação

O proprietário aprovou a Fase 04 com ressalvas para integração. A aprovação
cobre o HEAD funcional `e0e3010ad1799c85bcb6c9ddbb3cc8eefd0be9fa`, sobre a base
`c9c81a4` (merge do PR #9), e a branch `agents/phase-04-server-core`.

O merge permanece humano e não foi realizado. A publicação da branch e a
abertura do Pull Request para `develop` foram autorizadas.

### Pendências obrigatórias

1. HTTPS e reverse proxy.
2. Refinamento do firewall.
3. Homologação com câmeras reais.
4. Validação do APP com autenticação do Server.
5. Revogação de acessos HLS e sessões WebRTC.
6. Proteção adicional contra SSRF e DNS rebinding.
7. Verificação da divergência de hostname.
8. Instalação Docker e homologação ARM64.
9. Auditoria de segurança antes da distribuição pública.

A revogação RTSP existente foi validada. **Não se declara revogação integral de
todos os protocolos**: HLS e sessões WebRTC ainda exigem teste específico.

## 1. Escopo e resultado

Foi implementada e instalada a primeira versão funcional do CamDeck Server:
Go, SQLite, API REST `/api/v1`, interface HTML/HTMX incorporada, autenticação,
permissões por câmera, cifragem de origens e integração com o MediaMTX 1.21.4.

Resultados principais:

- Server ativo e habilitado no systemd, em `127.0.0.1:8080`.
- MediaMTX usando autenticação HTTP externa do Server; Control API somente em
  `127.0.0.1:9997`.
- Setup de administrador, login/logout, CSRF, rate limiting, sessões e
  revogação validados.
- Cadastro, edição, ativação/desativação e exclusão de câmeras persistentes.
- Reconciliação de caminhos `camdeck-*` no MediaMTX, incluindo recuperação
  após reinício do MediaMTX e falha parcial.
- RTSP, HLS e WHEP autenticados; anônimo, senha errada, publicação e acesso
  cruzado bloqueados.
- Playback sintético H.264 1280x720 a 6 fps por cliente RTSP.
- Nenhuma câmera real foi cadastrada; o ambiente ficou pronto para o cadastro
  manual.

## 2. Ambiente confirmado

| Item | Resultado |
|---|---|
| Host | container Ubuntu 26.10, kernel 7.0.14, systemd 261 |
| CPU | 2 vCPU efetivas |
| RAM | 2,0 GiB + 1,0 GiB swap |
| Disco | 7,8 GiB, ~6,5 GiB livres |
| Hostname | **divergente do pretendido; não foi alterado; o valor permanece em evidência privada** |
| MediaMTX | 1.21.4, ativo, RTSP `8554/tcp` liberado |
| Firewall | UFW inativo; nenhuma regra alterada |
| Portas 8080/9997 | livres antes da instalação; depois somente loopback |

A divergência de hostname é uma pendência de infraestrutura e não impediu a
instalação. Não foi feita alteração de hostname, hardware ou firewall.

## 3. Git

- Branch: `agents/phase-04-server-core`, criada de `origin/develop` em
  `c9c81a4` (merge do PR #9; contém `131bbaf`).
- Commits da Fase 04 na branch; a publicação e o PR para `develop` foram
  autorizados no encerramento. O merge permanece humano.
- O relatório final da atividade registra o HEAD exato e o SHA remoto.
- Nenhum arquivo de configuração efetiva, banco, chave, binário ou credencial
  foi versionado.

## 4. Arquitetura e dependências

- Go 1.26, biblioteca padrão para HTTP/HTML/JSON/AES-GCM.
- SQLite puro Go (`modernc.org/sqlite`), sem CGO, cross-compilação
  AMD64/ARM64.
- Argon2id (`golang.org/x/crypto/argon2`).
- HTMX 2.0.4 local; sem CDN, Node.js ou framework frontend.
- Migrações versionadas, FKs, transações e WAL.
- Licenças diretas documentadas em `server/README.md` e `NOTICE`: Go,
  `modernc.org/sqlite` e `golang.org/x/crypto` em BSD-3-Clause; HTMX 2.0.4 em
  Zero-Clause BSD, com texto em `server/internal/web/static/HTMX-LICENSE.txt`.
- `gateway_paths` registra o hash da última origem aplicada, porque a Control
  API redige credenciais nas respostas e a comparação direta causaria `PATCH`
  desnecessário a cada ciclo.
- Prefixo `camdeck-` delimita os caminhos gerenciados; caminhos manuais não são
  removidos.
- Binário final AMD64: SHA-256
  `f4881852d27a0c848e5b3d6372067938c1ad366b7b6b96367148c5edacca002d`,
  compilado com `CGO_ENABLED=0`, `-trimpath` e `-buildvcs=false`. O build é
  reproduzível e não depende do estado do Git.

## 5. Funcionalidades entregues

- Bootstrap de administrador com token de uso único, sem credencial padrão.
- Login, logout, sessão com expiração, cookie HttpOnly/SameSite/Secure
  configurável.
- CSRF em formulários e API; rate limiting de login/setup e de falhas de
  autenticação do Gateway.
- Usuários administradores e visualizadores; permissões de leitura por câmera.
- Câmeras com ID estável, caminho estável, origem RTSP, credencial opcional,
  ativação/desativação e endpoint do Gateway.
- Cifragem AES-256-GCM da URL/usuário/senha da origem; chave-mestra separada.
- API REST documentada em [API.md](../server/API.md).
- Interface administrativa responsiva com telas de setup, login, câmeras,
  usuários, permissões, endpoint e estado do Gateway.
- Logs sanitizados, sem senhas, tokens ou URLs de origem.

## 6. Integração com MediaMTX

O MediaMTX foi migrado de autenticação interna para HTTP externa:

```yaml
authMethod: http
authHTTPAddress: http://127.0.0.1:8080/internal/mediamtx/auth
authInternalUsers: []
api: true
apiAddress: 127.0.0.1:9997
```

O callback autoriza `read` por usuário/câmera, autoriza `api` somente para o
usuário de serviço local e nega `publish`/`playback`/`metrics`/`pprof`. Se o
Server estiver fora, novas autenticações são negadas. Sessões estabelecidas
são limitadas por `expireAt` (30 min) e encerradas por `kick` em revogações.

A reconciliação adiciona, atualiza e remove caminhos; após reinício do
MediaMTX, recria os caminhos; após falha parcial, converge no próximo ciclo
(30 s) ou gatilho. A configuração anterior do MediaMTX foi preservada em
`mediamtx.yml.pre-phase04` no host, com permissões restritas.

## 7. Segurança

- Argon2id `m=19456,t=2,p=1`; salt e hash aleatórios.
- Sessões apenas com hash do token no banco.
- CSRF por sessão e cookie de duplo envio no login.
- Autorização no backend; IDs não concedem acesso.
- Origem cifrada com AAD por câmera/campo.
- Chave-mestra `0600`, banco `0600`, configuração `0640`, serviço sem root.
- Callback e Control API somente loopback.
- SSRF: apenas `rtsp://`, sem userinfo; loopback/link-local/multicast
  bloqueados salvo exceção explícita; DNS validado no cadastro.
- Logs e API sem credenciais; teste de segredos no journal e no banco não
  encontrou senhas em claro.

Limitações residuais estão em [SECURITY.md](../server/SECURITY.md): sem
auditoria independente, sem TLS próprio, sem MFA, rate limiting em memória,
DNS rebinding possível, sessões podem sobreviver até `expireAt` se o Server
cair, e a credencial upstream é recuperável em memória/configuração efetiva do
MediaMTX.

## 8. Testes executados

| Teste | Resultado |
|---|---|
| `go test ./...` e `go test -race ./...` | todos os pacotes aprovados |
| `go vet ./...` | sem achados |
| Setup do administrador via token | aprovado; token removido |
| Login válido, senha inválida, logout | aprovados |
| Sessão expirada | rejeitada com `401` |
| CSRF ausente em mutação | rejeitado com `403` |
| Rate limiting de login | 5 falhas `401`; 6ª `429` |
| CRUD de câmera e persistência após restart | aprovados |
| Control API: add, patch, delete | aprovados |
| Reconciliação após restart do MediaMTX | caminhos recriados |
| Falha parcial com MediaMTX parado | câmera persistida; convergiu ao voltar |
| Caminho órfão `camdeck-*` | removido; caminho manual preservado |
| RTSP anônimo / senha errada | `401` |
| RTSP autorizado | `200` |
| Acesso cruzado entre câmeras | `401` |
| Publicação com visualizador | `401` |
| Revogação de permissão | sessão RTSP existente encerrada (`kick`) |
| Server indisponível | autenticação RTSP válida também negada (`401`) |
| HLS anônimo / autorizado | `401` / `200` |
| WHEP anônimo / autorizado | `401` / `200` |
| Playback VLC | H.264 1280x720, 5,6 s, ~6 fps |
| Interface `/login`, `/cameras`, `/users`, `/gateway`, edição/exclusão | `200` e templates renderizados |
| Varredura de senhas no journal e no banco | não encontradas em claro |
| API de câmera para administrador | sem campos de senha/usuário upstream |

A matriz Android não foi repetida. O APP existente não foi alterado nem
reinstalado; o playback desta fase usou cliente RTSP/VLC. A compatibilidade do
APP com RTSP Basic já havia sido validada na Fase 03.

## 9. Serviços e portas

| Serviço | Endereço | Exposição |
|---|---|---|
| CamDeck Server | `127.0.0.1:8080` | loopback; túnel SSH |
| MediaMTX Control API | `127.0.0.1:9997` | loopback |
| RTSP | `*:8554/tcp` | LAN/VPN, autenticado pelo Server |
| HLS | `127.0.0.1:8888` | loopback |
| WebRTC/WHEP | `127.0.0.1:8889` | loopback |
| ICE | `127.0.0.1:8189/udp` | loopback |

RTMP, SRT, MoQ, métricas, pprof, gravação e hooks continuam desabilitados.
Nenhuma porta foi publicada na internet.

## 10. Consumo observado

| Processo | Memória atual | Pico | CPU acumulada | Tarefas |
|---|---:|---:|---:|---:|
| `camdeck-server` | ~23,5 MiB ocioso (faixa observada 23–44 MiB) | ~44 MiB durante os testes | ~0,12 s | 7 |
| `mediamtx` | ~15,5 MiB ocioso (faixa observada 15–27 MiB) | ~27 MiB | ~0,73 s | 8 |

Medição curta, sem carga real, em container de 2 vCPU/2 GiB. Não representa muitos
espectadores, 4K, H.265, VPN ou produção.

## 11. Estado final da instalação

- `camdeck-server.service`: ativo e habilitado.
- `mediamtx.service`: ativo e habilitado.
- Banco: apenas o administrador bootstrap; zero câmeras, origens,
  permissões de câmera, caminhos gerenciados e sessões após a limpeza.
- Token de setup removido.
- Câmeras e usuário sintéticos removidos.
- Configuração anterior do MediaMTX preservada como backup.
- Nenhuma câmera real foi cadastrada.

## 12. Limitações e pendências

- **Hostname:** o valor atual diverge do pretendido; não foi alterado e exige
  decisão do proprietário. O valor permanece em evidência privada.
- Firewall não foi alterado; RTSP `8554` está acessível pela rede laboratorial.
- HTTPS/proxy reverso não homologados; painel acessível por túnel SSH.
- Nenhuma câmera real, H.265, NVR ou VPN real foi testada.
- A interface Web de monitoramento pertence à Fase 05.
- APP gerenciado, M3U, Android TV, gravação, transcodificação, mosaicos e
  multi-tenancy permanecem fora do escopo.
- Docker não implementado/homologado.
- Sem auditoria de segurança independente.

## 13. Rollback

- **Server:** `systemctl disable --now camdeck-server`, remover a unidade,
  reinstalar o binário anterior ou restaurar banco/chave/configuração do
  backup. O `uninstall.sh` preserva dados por padrão.
- **MediaMTX:** restaurar `mediamtx.yml.pre-phase04`, validar e reiniciar. Isso
  retorna à autenticação interna anterior.
- **Banco:** restaurar o arquivo com o serviço parado; migrações mais novas
  exigem binário compatível.
- **Chave:** sem a chave-mestra, as origens cifradas não são recuperáveis.
- **Git:** a branch é publicada no encerramento; o merge é humano e não
automático.

## 14. Pendências obrigatórias após o merge

As ressalvas registradas na aprovação devem permanecer no roadmap:

- HTTPS e reverse proxy;
- refinamento do firewall;
- homologação com câmeras reais;
- validação do APP com autenticação do Server;
- revogação de acessos HLS e sessões WebRTC;
- proteção adicional contra SSRF e DNS rebinding;
- verificação da divergência de hostname;
- instalação Docker e homologação ARM64;
- auditoria de segurança antes da distribuição pública.

A revogação de sessão RTSP existente foi validada. Não há evidência para
declarar revogação integral de HLS e WebRTC.

## 15. Próxima etapa

A próxima fase deve priorizar o **CamDeck Web funcional**, com reprodução
autenticada de câmeras e grade de monitoramento. A Fase 05 não foi iniciada.
A integração gerenciada do APP, M3U e Android TV permanecem fora desta etapa.

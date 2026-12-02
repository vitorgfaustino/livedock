# Fase 06 — Integração essencial do CamDeck APP gerenciado

**Data:** 26/11/2026
**Branch:** `agents/phase-06-managed-app`
**Base:** `origin/develop` em `7f7cf00` (merge do PR #11), contendo o HEAD
aprovado da Fase 05 `a8a2459`.
**Estado:** concluída com ressalvas; homologação de rede bloqueada por HTTPS/reverse proxy.
**Versão:** `0.1.0-alpha.2` (versionCode 2 preservado).

## 1. Entregas

### Server

- migração 4 com a tabela `devices`;
- API de dispositivos versionada em `/api/v1/devices/*`;
- registro autenticado, rotação de tokens, catálogo, estado, credencial de
  reprodução, desconexão e revogação administrativa;
- tela `/devices` com nome, usuário, registro, última comunicação, estado e
  revogação;
- autenticação RTSP individual por dispositivo no callback do MediaMTX;
- revogação isolada, cascata por usuário e encerramento de caminho;
- `kick` das sessões RTSP/HLS/WebRTC em revogações;
- TTLs configuráveis para access, refresh e credencial RTSP.

### APP

- tela gerenciada com layout de login em card, identidade visual atual e campos
  de endereço, usuário, senha e nome do dispositivo;
- HTTPS obrigatório, validação padrão de certificado e hostname, sem fallback;
- sessão gerenciada e catálogo cifrados com Android Keystore/AES-GCM;
- senha da conta usada uma vez e não persistida;
- renovação automática de token;
- catálogo autorizado, reprodução individual e grade reutilizando o Media3;
- sincronização no início, retorno, manual e a cada 60 s;
- revogação/remoção de permissão encerra somente o que foi afetado;
- desconexão limpa os dados gerenciados e preserva o Standalone;
- `FLAG_SECURE` nas telas de conexão, reprodução e grade;
- novo símbolo de quatro blocos e botão de reprodução aplicado ao Web, ao APP,
  favicons, ícones de launcher e splash; wordmark preservado;
- ícone e texto separados: favicon/launcher usam somente o símbolo, enquanto
  header/login usam o lockup horizontal;
- login compacto com logo horizontal em uma linha, economizando altura;
- tema `CamDeck Dark` compartilhado entre APP e Web, com fundo verde-preto mais
  escuro, tokens canônicos em `assets/branding/color-tokens.json` e verificação
  de sincronização;
- suporte a orientação retrato e paisagem em todas as telas;
- nenhuma dependência nova e nenhum servidor fixo no código.

## 2. Contrato da API

Contrato completo em [docs/server/API.md](../server/API.md#8-api-de-dispositivos-app-gerenciado).

Resumo:

| Método | Rota | Autenticação |
|---|---|---|
| POST | `/api/v1/devices/register` | usuário + senha, HTTPS |
| POST | `/api/v1/devices/token` | refresh token de uso único |
| GET | `/api/v1/devices/me` | Bearer |
| GET | `/api/v1/devices/catalog` | Bearer |
| POST | `/api/v1/devices/playback-credential` | Bearer |
| POST | `/api/v1/devices/disconnect` | Bearer |
| GET | `/api/v1/devices` | sessão admin |
| POST | `/api/v1/devices/{id}/revoke` | sessão admin + CSRF |

Respostas usam `api_version: 1` e `X-CamDeck-API-Version: 1`. O catálogo expõe
somente ID, nome, estado, caminho e endpoint RTSP do Gateway. Nenhum segredo
upstream, chave-mestra ou configuração administrativa é retornado.

## 3. Credenciais e autorização

- Access token: 32 bytes, hash SHA-256, TTL padrão 30 min.
- Refresh token: 32 bytes, uso único, rotação imediata, TTL padrão 30 dias.
- Credencial RTSP: usuário `dev#<id>`, senha 24 bytes, hash no banco, TTL
  deslizante padrão 30 dias.
- O token de API não autentica RTSP; a credencial RTSP não autentica a API; a
  senha da conta não autentica o namespace de dispositivo.
- A autorização RTSP valida dispositivo, usuário, permissão, câmera, caminho,
  validade e ação somente de leitura.
- Revogar um dispositivo não revoga os demais. Desativar usuário revoga todos.
- O Control API permanece separado e loopback.

## 4. Sincronização e revogação

- O catálogo é buscado ao conectar, ao abrir/retornar, manualmente e a cada 60 s
  enquanto a tela/reprodução gerenciada está ativa.
- Falha transitória mantém o catálogo anterior e não interrompe a reprodução.
- Remoção de permissão ou desativação de câmera sai da seleção e encerra somente
  o player afetado.
- Revogação de dispositivo encerra as sessões e retorna o APP à conexão.
- A revogação de sessão em andamento depende do `kick` do MediaMTX 1.21.4.

## 5. Testes executados

### Server

| Comando | Resultado |
|---|---|
| `go test ./...` | aprovado |
| `go test -race ./...` | aprovado |
| `go vet ./...` | aprovado |

Cobertura nova: registro, senha inválida, catálogo autorizado, ausência de
segredos upstream, rotação e expiração de tokens, segregação de credenciais,
revogação isolada, dois dispositivos do mesmo usuário, desativação de usuário,
remoção de permissão, desativação de câmera, `kick` de sessão, transporte
HTTPS/loopback, persistência do dispositivo após reabrir o SQLite e rejeição do
callback interno quando há cabeçalhos de proxy.

### Android

| Comando | Resultado |
|---|---|
| `./gradlew testDebugUnitTest` | 55 testes, 0 falhas, 0 erros |
| `./gradlew lintDebug` | 0 erros, 91 avisos |
| `./gradlew assembleDebug` | aprovado |
| `./gradlew assembleRelease` | aprovado |
| `./scripts/audit/check-color-tokens.py` | 12 mapeamentos sincronizados |

Testes JVM novos: política HTTPS, rejeição de HTTP/userinfo/query/fragmento e
segmentos codificados, normalização de endereço, política de renovação e
catálogo ativo.

### Dispositivo (reference Android tablet)

Executados com usuários, câmeras e origens sintéticas:

- rejeição de certificado autoassinado com mensagem segura;
- conexão a servidor isolado com CA de teste apenas no build de instrumentação;
- recebimento de catálogo autorizado;
- reprodução individual H.264 720p;
- grade de 2 câmeras H.264;
- remoção de permissão: uma câmera encerrada, outra preservada;
- revogação do dispositivo: grade encerrada e tela de conexão restaurada;
- reinício do APP com sessão preservada sem senha da conta;
- desconexão: dados gerenciados apagados, banco Standalone intacto;
- ausência da senha da conta em `shared_prefs` e `databases`;
- `screencap` vazio nas telas com `FLAG_SECURE`;
- lista e login verificados em retrato 800x1280; lista, login e painel
  conectado verificados em paisagem 1280x800; o login horizontal cabe sem
  rolagem em ambos;
- novo símbolo visível no header do APP, na tela de login, no favicon Web e nos
  ícones de launcher.

Capturas: as telas de conexão e monitoramento bloqueiam `screencap` por
`FLAG_SECURE`. A revisão visual do login usou um build temporário sem dados
reais; nenhuma captura do tablet foi versionada. A evidência funcional é a
hierarquia de UI sanitizada e os logs sem segredos.

Não foram executados benchmarks prolongados nem alterações nas câmeras reais.

## 6. Builds

### Server

| Artefato | Tamanho | SHA-256 |
|---|---:|---|
| `camdeck-server-linux-amd64` | 14.917.794 bytes | `7eb4fe4182e25fc916509de941158df4a73c8f6507e7cdbdfd3954daa3b5132e` |
| `camdeck-server-linux-arm64` | 14.024.866 bytes | `b4fe6845df2301481a1cb243f346723926f518ca772d623d47ee9ee308d2e21a` |

### APP

| Artefato | Tamanho | SHA-256 |
|---|---:|---|
| `app-release.apk` | 1.808.543 bytes | `1aab3ca41e92692a50eb4b31f9b044178d365e61b6baa2e6cbd9cd2486cf8319` |

O APK permanece abaixo da meta preferencial de 5 MiB. O novo conjunto de ícones
reduziu o tamanho em relação à identidade anterior. ApplicationId, namespace,
versionCode e assinatura de release-test foram preservados.

## 7. Implantação

- Binário AMD64 atualizado em `/opt/camdeck/camdeck-server` na container de
  desenvolvimento, incluindo a nova identidade visual e os assets Web.
- Binário anterior à fase preservado em
  `/opt/camdeck/camdeck-server.pre-phase06` (SHA-256
  `712895cb9040248138fff26cdadc8c36f3fcedace1016e0f08da34699f01691d`).
  O binário aprovado da revisão intermediária também foi preservado em
  `/opt/camdeck/camdeck-server.pre-closing`.
- Banco anterior preservado em `/var/lib/camdeck/camdeck.db.pre-phase06`.
- Contagens antes/depois: 1 usuário, 2 câmeras, 0 permissões; nenhuma câmera
  real alterada.
- Migração 4 aplicada; `devices` vazia em produção.
- `camdeck-server` e `mediamtx` ativos; `/healthz` respondeu `200`.
- O callback interno implantado respondeu `403` com `X-Forwarded-Proto` e
  `401` sem credenciais em loopback direto, confirmando a defesa adicional.
- Endpoints de dispositivo sem autenticação responderam `401`.
- Configuração, chave-mestra e banco existentes preservados.
- O APK final de release foi instalado in-place; dados do APP preservados.
- O estado final do APP foi deixado sem sessão gerenciada, em modo Standalone,
  com rotação automática habilitada.
- O favicon servido pelo Server foi conferido por SHA-256 contra o asset
  versionado.

## 7.1 Revisão de encerramento

- Testes JVM preservados em 55, sem falhas; Go, race detector e vet aprovados.
- Isolamento API/RTSP confirmado pelos testes de segredo trocado.
- Revogação individual e cascata por usuário cobertas.
- Senha permanente da conta ausente do armazenamento do APP.
- Standalone preservado após conectar, desconectar e revogar.
- `FLAG_SECURE` verificado no APK release; `screencap` retorna vazio.
- Certificado autoassinado rejeitado pelo APK release.
- Renovação perdida: rotação de uso único; o APP exige reconexão e não há
  janela de replay.
- Control API indisponível: novas autenticações são bloqueadas, mas a sessão já
  aberta pode persistir até a expiração ou reinício do MediaMTX.
- Persistência da sessão após reabrir o SQLite coberta por teste de store.
- Rollback SQLite documentado com parada do serviço, WAL/SHM, integridade,
  proprietário e permissões.
- Callback interno rejeita cabeçalhos de proxy e o reverse proxy deve negar `/internal/`.
- Cores de fundo, painéis, campos, bordas e acentos do APP e da Web foram
  unificados em um token set canônico; `scripts/audit/check-color-tokens.py`
  confirmou 12 mapeamentos sincronizados.
- Nenhum segredo real foi encontrado nos arquivos versionados; apenas
  credenciais sintéticas de teste.

## 8. HTTPS, firewall e bloqueadores

O Server continua em `127.0.0.1:8080`. O APP exige HTTPS e não aceita HTTP; por
isso a homologação do APK release contra o servidor real pela rede está
**bloqueada** até:

1. reverse proxy publicar um hostname com certificado válido;
2. `CAMDECK_SECURE_COOKIES=true` e `CAMDECK_TRUSTED_PROXIES` configurado;
3. firewall permitir 443/TCP para o reverse proxy e 8554/TCP apenas na LAN/VPN;
4. 8080/8888/8889/9997 permanecerem em loopback;
5. o teste de aceitação TLS ser feito sem CA instalada manualmente no tablet.

Não foram modificados reverse proxy, DNS, firewall ou VPN.

## 9. Rollback

Server:

```bash
sudo install -m 0755 /opt/camdeck/camdeck-server.pre-phase06 /opt/camdeck/camdeck-server
sudo systemctl restart camdeck-server
```

Se for necessário restaurar o banco anterior, pare o serviço antes de tocar em
`camdeck.db`, `camdeck.db-wal` e `camdeck.db-shm`. Restaure o backup
autocontido `/var/lib/camdeck/camdeck.db.pre-phase06`, remova/mova o WAL e o SHM
antigos, mantenha o arquivo em `camdeck:camdeck 0600`, valide
`PRAGMA integrity_check` e só então inicie o serviço. O backup foi criado pela
API de backup do SQLite, não por cópia direta com WAL ativo. A migração 4 apenas
adiciona a tabela `devices`; o binário anterior ignora essa tabela.

APP:

```bash
adb install -r artifacts/camdeck-app-0.1.0-alpha.2-release.apk
```

A instalação in-place preserva o banco Standalone e o Keystore. Para reverter
apenas a sessão gerenciada, use **Desconectar** no APP ou revogue o dispositivo
em `/devices`.

## 10. Pendências

- configurar HTTPS/reverse proxy e homologar o fluxo gerenciado pela rede real;
- validar o callback RTSP do dispositivo contra o MediaMTX real;
- testar revogação de sessão RTSP real com câmeras sintéticas;
- validar recuperação após reinício do Server e do MediaMTX (a persistência dos
  tokens foi validada em teste de reabertura do SQLite);
- executar soak moderado da grade gerenciada;
- registrar que uma resposta de renovação perdida exige reconexão e que uma
  revogação sem Control API pode não encerrar a sessão já aberta;
- revisar os 91 avisos de lint e o hardening de dependências em atividade
  própria;
- definir o versionamento e a assinatura de produção.

## 11. Estado final

**FASE 06 — APROVADA COM RESSALVAS, AGUARDANDO MERGE EM DEVELOP.**

A limitação de homologação de rede por HTTPS/reverse proxy está registrada e não foi
contornada com HTTP, CA instalada no dispositivo ou TrustManager permissivo.
A Fase 06B foi registrada como obrigatória para a Alpha e não foi implementada.

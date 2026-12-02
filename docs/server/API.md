# LiveDock Server — API REST v1

Base: `/api/v1`. A API é experimental e pertence às Fases 04–06B. Ela cobre a
interface administrativa, o monitoramento Web, MAIN/SUB e o APP gerenciado.

Existem dois planos de autenticação independentes:

- **sessão Web**: cookie `livedock_session` e CSRF, usada pela administração e
  pelo monitoramento;
- **dispositivo gerenciado**: token Bearer emitido no registro do APP, aceito
  somente nos endpoints `/api/v1/devices/*`.

O token Bearer de dispositivo não é aceito como sessão administrativa, senha de
conta, senha RTSP ou credencial do Control API. A credencial RTSP do dispositivo
também não é aceita como token de API.

## 1. Autenticação Web

A API Web usa cookie de sessão `livedock_session` e CSRF.

1. `GET /api/v1/auth/csrf` define o cookie `livedock_csrf` e devolve o token.
2. `POST /api/v1/auth/login` com `X-CSRF-Token` e JSON `username`, `password`.
3. A resposta define o cookie de sessão e devolve o token CSRF da sessão.
4. Requisições mutantes exigem `X-CSRF-Token` com o token da sessão.
5. `POST /api/v1/auth/logout` encerra a sessão.

Exemplo:

```bash
curl -c cookies.txt http://127.0.0.1:8080/api/v1/auth/csrf
# guarde csrfToken
curl -b cookies.txt -c cookies.txt \
  -H 'Content-Type: application/json' \
  -H "X-CSRF-Token: $CSRF" \
  -d '{"username":"admin","password":"..."}' \
  http://127.0.0.1:8080/api/v1/auth/login
```

O cookie de sessão é `HttpOnly`, `SameSite=Lax` e `Secure` quando
`LIVEDOCK_SECURE_COOKIES=true`. A API é destinada ao loopback/túnel SSH nesta
fase.

### Setup inicial

- `GET /api/v1/setup` → `{"required": true|false}`
- `POST /api/v1/setup` com `{"token","username","password"}`. O token é o
  conteúdo de `/var/lib/livedock/setup-token`. Não há CSRF porque o token é o
  segredo de bootstrap; há rate limiting.

## 2. Formato de erro

```json
{
  "error": {
    "code": "invalid_camera",
    "message": "mensagem sem segredos"
  }
}
```

Códigos HTTP usados: `200`, `201`, `204`, `400`, `401`, `403`, `404`, `409`,
`415`, `429` e `500`.

## 3. Usuário atual

### `GET /api/v1/me`

```json
{"user":{"id":"...","username":"admin","role":"admin"}}
```

## 4. Câmeras

Campos de resposta:

| Campo | Descrição |
|---|---|
| `id` | Identificador estável |
| `name` | Nome exibido |
| `path` | Caminho estável primário no MediaMTX, prefixo `livedock-` |
| `enabled` | Câmera ativa |
| `endpoint` | `rtsp://<gateway>:8554/<path>` |
| `origin_url` | URL sanitizada do MAIN (ou SUB quando não há MAIN); omitida para visualizadores |
| `has_credentials` | Existe credencial upstream em pelo menos um stream |
| `has_main`, `has_sub` | Streams habilitados |
| `main`, `sub` | `{path, endpoint}` por stream; omitido quando ausente |
| `created_at`, `updated_at` | Datas RFC3339 |

### `GET /api/v1/cameras`

Administrador recebe todas; visualizador recebe apenas as autorizadas. A
resposta é `{"cameras":[...]}`.

### `POST /api/v1/cameras` — administrador

```json
{
  "name": "Portão",
  "main": {
    "url": "rtsp://camera.example:554/main",
    "username": "origem",
    "password": "segredo-da-origem"
  },
  "sub": {
    "url": "rtsp://camera.example:554/sub",
    "username": "origem",
    "password": "segredo-da-origem"
  },
  "enabled": true
}
```

`main` e `sub` são opcionais, mas pelo menos um deve ser informado. Cada stream
tem URL, usuário e senha independentes. A forma legada `url`/`username`/
`password` continua aceita e equivale a `main`. A URL deve ser `rtsp://`, sem
userinfo. Usuário e senha são opcionais, mas senha exige usuário. A resposta é
`201` com `{"camera":{...}}`. O caminho primário é gerado pelo Server e não
muda; quando MAIN e SUB existem, o SUB usa o sufixo `-sub`.

### `GET /api/v1/cameras/{id}`

Administrador ou visualizador autorizado. Acesso cruzado retorna `403`.

### `PATCH /api/v1/cameras/{id}` — administrador

Campos opcionais: `name`, `enabled`, `main`, `sub` e os campos legados
`url`, `username`, `password`, `remove_credentials` (equivalentes a `main`).
Cada objeto de stream aceita `url`, `username`, `password`,
`remove_credentials` e `remove`. Se a URL de um stream mudar e houver
credencial armazenada, a senha deve ser informada novamente ou a credencial
deve ser removida. Pelo menos um stream deve permanecer.

### `DELETE /api/v1/cameras/{id}` — administrador

Remove a câmera, a origem cifrada, as permissões e o caminho do Gateway.
Resposta `204`.

## 4.1 Logs administrativos

`GET /logs` não é uma API JSON: é uma página HTML exclusiva de administradores.
Consulta os arquivos `LIVEDOCK_LOG_FILE` e `LIVEDOCK_MEDIAMTX_LOG_FILE` com
filtros `service`, `severity`, `period`, `q` e `limit`. O backend valida papel,
limita a leitura a 4 MiB/5.000 linhas por fonte, devolve no máximo 1.000
registros, remove credenciais e escapa o conteúdo. Visualizadores recebem
`403`. Não existe endpoint para caminhos arbitrários, shell ou journald.

## 5. Usuários

### `GET /api/v1/users` — administrador

```json
{"users":[{"id":"...","username":"viewer","role":"viewer","disabled":false}]}
```

### `POST /api/v1/users` — administrador

```json
{
  "username": "viewer",
  "password": "<senha-do-usuario>",
  "role": "viewer",
  "camera_ids": ["camera-id"]
}
```

Papéis: `admin` ou `viewer`. Administradores têm acesso implícito a todas as
câmeras. Visualizadores recebem apenas as câmeras listadas.

### `PATCH /api/v1/users/{id}` — administrador

Campos aceitos: `role`, `password`, `camera_ids` e `disabled`. Desativar um
usuário apaga suas sessões, revoga credenciais de reprodução e encerra sessões
de mídia. Não é possível desativar o próprio usuário nem o último
administrador ativo.

Campos opcionais: `role`, `password`, `camera_ids`. O nome de usuário é
imutável nesta fase. Alterar senha, papel ou permissões encerra sessões web e
sessões de vídeo do usuário.

### `DELETE /api/v1/users/{id}` — administrador

Resposta `204`. O último administrador e o próprio usuário não podem ser
excluídos.

### Permissões

- `GET /api/v1/users/{id}/permissions`
- `PUT /api/v1/users/{id}/permissions` com `{"camera_ids":["..."]}`

Somente visualizadores recebem permissões explícitas. A alteração revoga
sessões existentes do usuário e executa `kick` no MediaMTX.

## 6. Gateway

### `GET /api/v1/gateway/status` — administrador

```json
{
  "gateway": {
    "last_attempt": "2026-11-25T23:00:00Z",
    "last_success": "2026-11-25T23:00:00Z",
    "last_error": "",
    "last_duration": "2 ms",
    "desired": 2,
    "active": 2,
    "api_url": "http://127.0.0.1:9997",
    "ping": "ok"
  }
}
```

`active` conta os caminhos vistos no MediaMTX, incluindo caminhos manuais.
`desired` conta apenas câmeras ativas com origem. O Server reconcilia a cada
30 s e após alterações; uma falha é exibida em `last_error` e não derruba o
processo.

## 7. Monitoramento

### `GET /api/v1/monitor/cameras`

Autenticado. Retorna somente o necessário para a grade:

```json
{"cameras":[{"id":"...","name":"Entrada","path":"livedock-...","enabled":true,
  "main_path":"livedock-...","sub_path":"livedock-...-sub","has_main":true,"has_sub":true}]}
```

Não retorna origem, credenciais, endpoint RTSP ou usuário upstream. Câmeras
desativadas permanecem na resposta com `enabled: false` para a interface
mostrar indisponibilidade. A página consulta esse endpoint periodicamente para
detectar revogação, expiração e desativação.

Os endpoints de mídia (`/media/hls/...` e `/media/whep/...`) não fazem parte da
API administrativa: usam cookie de sessão, validação de permissão por câmera e,
no WHEP, CSRF. Consulte [USAGE](../web/USAGE.md).

## 8. API de dispositivos (APP gerenciado)

Contrato versionado `api_version: 1`. Toda resposta de dispositivo inclui o
cabeçalho `X-LiveDock-API-Version: 1` e `Cache-Control: no-store`. O cabeçalho
foi renomeado na Fase 07C; o APP gerenciado lê `api_version` do corpo e não
depende do nome do cabeçalho para funcionar. Consulte o
[relatório da Fase 07C](../audits/PHASE-07C-TECHNICAL-IDENTITY.md).

### Transporte

O APP aceita somente `https://` com validação normal de certificado e hostname.
Não há fallback para HTTP. O Server também recusa o registro, a renovação e o
uso de tokens quando a requisição chega em texto claro por uma interface não
loopback e não vem de um proxy confiável com `X-Forwarded-Proto: https`.

O túnel SSH e o reverse proxy acessam o Server por loopback. Em produção, o reverse proxy
deve publicar somente HTTPS e encaminhar `/api/v1/devices/*` sem reescrever o
caminho. Consulte [REVERSE-PROXY](../web/REVERSE-PROXY.md).

### Registro

`POST /api/v1/devices/register`

```json
{
  "username": "viewer",
  "password": "senha-da-conta",
  "device_name": "Tablet da sala",
  "app_version": "0.1.0-alpha.2"
}
```

A senha da conta é usada apenas nesta requisição, validada com Argon2id e nunca
armazenada. O Server gera um identificador próprio do LiveDock, sem IMEI, MAC,
serial ou advertising ID. A resposta `201` contém:

```json
{
  "api_version": 1,
  "device": {
    "id": "AbCdEfGhIjKl",
    "name": "Tablet da sala",
    "app_version": "0.1.0-alpha.2",
    "status": "active",
    "created_at": "2026-11-26T00:00:00Z",
    "last_seen_at": "2026-11-26T00:00:00Z"
  },
  "user": {"id": "...", "username": "viewer", "role": "viewer", "disabled": false},
  "api": {
    "access_token": "<aleatório>",
    "access_expires_at": "2026-11-26T00:30:00Z",
    "refresh_token": "<aleatório>",
    "refresh_expires_at": "2026-12-26T00:00:00Z"
  },
  "playback": {
    "username": "dev#AbCdEfGhIjKl",
    "password": "<aleatório>",
    "rtsp_base": "rtsp://gateway.example:8554",
    "expires_at": "2026-12-26T00:00:00Z"
  }
}
```

- `api.access_token` autoriza somente a API de dispositivos e expira em 30 min
  por padrão. O APP renova antes do vencimento.
- `api.refresh_token` é de uso único e expira em 30 dias por padrão. A resposta
  de renovação traz um novo par; o anterior deixa de valer imediatamente.
- `playback.username` e `playback.password` são a credencial RTSP individual do
  dispositivo, distinta dos tokens de API e das contas Web. O nome começa com
  `dev#`, prefixo impossível em um usuário de conta.
- A senha de reprodução não é devolvida nas consultas seguintes. O APP a guarda
  cifrada com AES-GCM e chave do Android Keystore.
- O limite padrão é 12 dispositivos ativos por usuário. Dispositivos revogados
  permanecem no histórico administrativo e não contam para o limite.

### Renovação

`POST /api/v1/devices/token`

```json
{"refresh_token": "<refresh_token>"}
```

Resposta `200` com `device`, `user`, `api` e `playback` sem a senha de
reprodução. A rotação é imediata. Se a resposta se perder, o APP precisa
reconectar com usuário e senha; esse comportamento é intencional para evitar a
reutilização de refresh tokens. Não há janela de replay do token anterior.

Se o Control API do MediaMTX estiver indisponível no instante da revogação, o
dispositivo fica bloqueado para novas autenticações, mas a sessão já aberta pode
permanecer até a validade da credencial ou até o MediaMTX reiniciar. O Server
registra a falha de `kick` no log; não há fila persistente de revogação nesta
fase.

### Estado e catálogo

`GET /api/v1/devices/me` — `Authorization: Bearer <access_token>`.

```json
{
  "api_version": 1,
  "device": {"id": "...", "name": "...", "status": "active"},
  "user": {"id": "...", "username": "viewer", "role": "viewer", "disabled": false},
  "playback": {"username": "dev#...", "rtsp_base": "rtsp://...", "expires_at": "..."},
  "server": {"version": "0.1.0-alpha.2", "time": "2026-11-26T00:00:00Z"}
}
```

`GET /api/v1/devices/catalog` — mesma autenticação.

```json
{
  "api_version": 1,
  "device": {"id": "...", "status": "active", "last_seen_at": "..."},
  "user": {"id": "...", "username": "viewer", "role": "viewer"},
  "playback": {"username": "dev#...", "rtsp_base": "rtsp://...", "expires_at": "..."},
  "server": {"version": "0.1.0-alpha.2", "time": "..."},
  "catalog": {
    "version": "331702dfe4911316",
    "generated_at": "2026-11-26T00:00:00Z",
    "cameras": [
      {
        "id": "camera-id",
        "name": "Entrada",
        "enabled": true,
        "path": "livedock-camera-id",
        "endpoint": "rtsp://gateway.example:8554/livedock-camera-id",
        "has_main": true,
        "has_sub": true,
        "main": {
          "path": "livedock-camera-id",
          "endpoint": "rtsp://gateway.example:8554/livedock-camera-id"
        },
        "sub": {
          "path": "livedock-camera-id-sub",
          "endpoint": "rtsp://gateway.example:8554/livedock-camera-id-sub"
        }
      }
    ]
  }
}
```

O catálogo inclui somente câmeras autorizadas para o usuário (todas para
administradores), inclusive as desativadas com `enabled: false`. `path` e
`endpoint` apontam para o stream primário (MAIN quando existe); `main` e `sub`
permitem ao APP escolher SUB na grade e MAIN na reprodução individual. Não expõe
`origin_url`, credenciais upstream, usuário/senha da origem, chave-mestra,
configuração do Server ou credenciais administrativas do MediaMTX. A consulta
estende a validade da credencial de reprodução (sliding expiration).

### Credencial de reprodução

`POST /api/v1/devices/playback-credential` — Bearer.

Rotaciona a senha RTSP do dispositivo, estende sua validade e encerra as sessões
RTSP/HLS/WebRTC abertas com a credencial anterior. A resposta inclui
`playback.password` uma única vez. O APP usa essa rota somente para recuperação
ou rotação explícita; a sincronização normal não troca a senha.

### Desconexão

`POST /api/v1/devices/disconnect` — Bearer. Resposta `204`.

Marca o dispositivo como revogado, impede novas autenticações de API e de RTSP e
executa `kick` nas sessões de mídia abertas. O registro permanece visível na
administração. O APP apaga a sessão, o catálogo e a credencial de reprodução
locais; o catálogo Standalone não é tocado.

### Administração

- `GET /api/v1/devices` — sessão de administrador. Lista ID, nome, usuário,
  datas e estado, sem tokens.
- `POST /api/v1/devices/{id}/revoke` — sessão de administrador com CSRF.
  Revoga um dispositivo e encerra suas sessões de mídia. A tela `/devices`
  oferece a mesma ação.

Revogar um dispositivo não revoga os demais dispositivos do mesmo usuário.
Desativar ou excluir o usuário revoga todos os dispositivos associados. Remover
uma permissão de câmera ou desativar uma câmera encerra as sessões do
dispositivo naquele caminho e preserva as demais.

### Erros e códigos

Formato:

```json
{"api_version": 1, "error": {"code": "token_expired", "message": "..."}}
```

Códigos relevantes: `invalid_credentials`, `device_limit`, `https_required`,
`invalid_token`, `token_expired`, `invalid_refresh`, `refresh_expired`,
`device_revoked`, `user_disabled`, `rate_limited`, `not_found` e
`internal_error`.

### Variáveis de validade

```bash
LIVEDOCK_DEVICE_ACCESS_TTL=30m
LIVEDOCK_DEVICE_REFRESH_TTL=720h
LIVEDOCK_DEVICE_PLAYBACK_TTL=720h
```

Intervalos aceitos: access de 5 min a 24 h; refresh e playback de 1 h a 90 dias.
O refresh não pode ser menor que o access. A credencial de reprodução usa
validade deslizante renovada pelo catálogo; a revogação não depende da expiração
e usa `kick`.

### Limitações conhecidas

- A revogação impede novas autenticações e usa `kick` para sessões existentes.
  Se o Control API do MediaMTX estiver indisponível, a sessão já aberta pode
  permanecer até a expiração da credencial; não há garantia além das operações
  comprovadas do MediaMTX 1.21.4.
- O RTSP continua em texto claro, sem TLS. A credencial individual do
  dispositivo pode ser observada na rede; use somente LAN confiável ou VPN.
- O `expireAt` devolvido na autenticação RTSP é a validade da credencial de
  reprodução (30 dias por padrão), não um TTL curto. Isso evita interrupções
  periódicas, mas significa que a revogação de uma sessão em andamento depende
  do `kick`.
- Não há MFA, recuperação de senha, administração avançada de hardware ou
  telemetria.

## 8.1 Atualizações Android

O subsistema é opcional. Um Server antigo sem estas rotas continua válido; o APP
trata `404` como "servidor sem suporte a atualizações", não como sessão
inválida. Todas as rotas do dispositivo usam o access token Bearer existente e
revalidam a revogação, a expiração, o usuário e a publicação a cada requisição.
Nenhum token é aceito em query string.

### `GET /api/v1/devices/updates` — Bearer

Resposta quando há versão publicada e o arquivo conferido existe:

```json
{
  "api_version": 1,
  "channel": "default",
  "update": {
    "id": "update-id",
    "channel": "default",
    "package": "app.livedock.android",
    "version_name": "0.1.0-alpha.4",
    "version_code": 4,
    "sha256": "<64 hex>",
    "size": 1942112,
    "min_sdk": 31,
    "target_sdk": 34,
    "release_notes": "Notas publicadas pelo administrador.",
    "published_at": "2026-11-28T18:00:00Z",
    "download_path": "/api/v1/devices/updates/update-id/download"
  },
  "installed": {
    "version_name": "0.1.0-alpha.3",
    "version_code": 3,
    "android_version": "12",
    "android_sdk": 31
  },
  "compatible": true,
  "available": true
}
```

Sem versão publicada, com a versão retirada ou com o arquivo inconsistente, a
resposta é `200` com `update: null` e um `reason` como `no_published_update` ou
`artifact_unavailable`. O APP nunca deve baixar por um caminho público: o
download usa o ID e o Bearer. O SHA-256 garante correspondência de bytes; ele
não comprova a origem confiável nem a assinatura do APK.

### `GET /api/v1/devices/updates/{id}/download` — Bearer

Entrega o APK disponibilizado pelo administrador, com `Content-Type:
application/vnd.android.package-archive`, `Content-Disposition: attachment`,
`X-Checksum-SHA256` e `Accept-Ranges: bytes`. Requisições `Range` são
suportadas e cada uma é autenticada e autorizada novamente. A versão precisa
continuar publicada e ser a recomendada no canal; uma versão retirada ou
substituída responde `410`. O Server recalcula o SHA-256 do arquivo antes de
servir e recusa metadados divergentes. A estrutura e os metadados básicos são
conferidos; a assinatura não é verificada pelo Server. Uma resposta já iniciada pode terminar
mesmo que a publicação seja retirada durante o streaming; novas requisições e
novas faixas são recusadas. O cliente valida o APK novamente antes de instalar.

### `POST /api/v1/devices/update-status` — Bearer

```json
{
  "installed_version_name": "0.1.0-alpha.3",
  "installed_version_code": 3,
  "android_version": "12",
  "android_sdk": 31,
  "state": "up_to_date"
}
```

Os valores são telemetria declarada do inventário, não prova criptográfica de
integridade do dispositivo. O Server deriva `update_available`,
`up_to_date`, `incompatible` ou `not_reported` a partir da versão recomendada e
retorna os metadados atuais. Não são coletados IMEI, serial, MAC, localização ou
identificador publicitário.

### Administração — sessão de administrador + CSRF

- `GET /api/v1/admin/updates` — lista metadados, estado, `metadata_summary`,
  arquivo disponível, versão recomendada e limites.
- `POST /api/v1/admin/updates` — `multipart/form-data` com `file`,
  `release_notes` opcional e `trust_confirmed=true`; exige `X-CSRF-Token` ou a
  confirmação `X-LiveDock-Trust-Confirmed: true`. Cria um rascunho. Recusa AAB,
  split APK, package diferente de `LIVEDOCK_ANDROID_PACKAGE`, build debug,
  `targetSdk` fora da política, APK acima de `LIVEDOCK_UPDATE_MAX_BYTES` e
  estrutura/manifesto inválidos. Não verifica a assinatura.
- `PATCH /api/v1/admin/updates/{id}` — `{"release_notes":"..."}`.
- `POST /api/v1/admin/updates/{id}/publish` — publica e torna recomendada.
  Exige arquivo presente, SHA-256, estrutura e metadados revalidados, e
  `versionCode` estritamente maior que o recomendado.
- `POST /api/v1/admin/updates/{id}/withdraw` — retira a recomendação. Não
  desinstala a versão dos dispositivos.
- `POST /api/v1/admin/updates/{id}/archive` — arquiva rascunho ou versão
  retirada, preservando o histórico.
- `DELETE /api/v1/admin/updates/{id}` — exclui somente metadados e arquivo de
  versão não publicada.

O upload não publica automaticamente e exige a confirmação de que o APK possui
origem confiável; a confirmação não substitui validação técnica. O canal
funcional desta fase é `default`. As ações são registradas em `update_audit` e
no log do Server. O Server não possui a chave privada Android, não assina APKs e
não certifica a assinatura do arquivo. O certificado oficial e o pin continuam
no processo de release do projeto; forks podem usar seu próprio package e chave.

### Erros adicionais

`update_not_found`, `update_withdrawn`, `artifact_unavailable`,
`artifact_inconsistent`, `incompatible`, `invalid_update`, `update_conflict`,
`invalid_transition`, `csrf_failed` e `forbidden`. Os códigos de autenticação
de dispositivo continuam os mesmos da seção 8.

## 9. Health

- `GET /healthz` — texto/JSON simples para systemd e túnel.
- `GET /api/v1/health` — `{"status":"ok","version":"..."}`.

Não há métricas Prometheus nesta fase.

## 10. Fora do escopo

Não existem endpoints de painéis, M3U, gravação, transcodificação, multi-tenancy
ou API keys de longa duração. A Control API do MediaMTX não é proxyada para
clientes.

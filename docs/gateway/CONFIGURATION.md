# Configuração do LiveDock MediaMTX Gateway

A referência é o arquivo de configuração do **MediaMTX 1.21.4**:
`mediamtx.yml` oficial do repositório, na tag `v1.21.4`. Campos de versões
antigas não foram reutilizados sem validação. O perfil sanitizado do projeto é
`gateway/config/mediamtx.example.yml`.

> **Estado após a Fase 06B:** a implantação integrada ao LiveDock Server
> usa `authMethod: http` com callback em `127.0.0.1:8080`, Control API em
> `127.0.0.1:9997`, HLS/WHEP HTTP em loopback, ICE em `:8189/udp` e o systemd
> com `AF_NETLINK`. As seções de autenticação interna abaixo permanecem como
> referência do gateway standalone da Fase 03. Consulte também
> [Segurança Web](../web/SECURITY.md) e [Proxy reverso](../web/REVERSE-PROXY.md).

## 1. Perfil de rede

O perfil de referência:

- habilita RTSP, HLS e WebRTC;
- usa RTSP somente em TCP;
- desabilita RTMP, SRT, MoQ, playback, gravação, Control API, métricas e pprof;
- não define hooks de conexão/desconexão;
- autentica usuários com a base interna do MediaMTX;
- mantém caminhos explícitos, sem redirecionamento para a URL de origem.

Endereços de referência:

```yaml
rtspAddress: :8554
hlsAddress: :8888
webrtcAddress: :8889
webrtcLocalUDPAddress: :8189
```

O perfil de teste em `gateway/tests/mediamtx.test.yml` usa apenas
`127.0.0.1` e não deve ser usado em produção.

Na primeira implantação Linux, o RTSP ficou em `:8554` para a LAN/VPN, mas HLS,
sinalização WebRTC e ICE foram limitados a `127.0.0.1` até a definição de HTTPS,
reverse proxy e homologação WebRTC. O Control API, métricas e pprof
permaneceram desabilitados.

## 2. Caminhos e origens

Cada câmera ou canal recebe um caminho estável, independente das credenciais da
origem:

```yaml
paths:
  camera-01:
    source: "rtsp://origin-user:origin-password@origin.example:554/stream-01"
    sourceOnDemand: true
    sourceOnDemandCloseAfter: 30s
  camera-02:
    source: "rtsp://origin-user:origin-password@origin.example:554/stream-02"
    sourceOnDemand: true
```

Os nomes `camera-01`, `camera-02` e `nvr-01-channel-03` são exemplos. Nomes de
caminho não são controle de segurança; a autorização é feita por usuário e
caminho.

Exemplos de origens compatíveis incluem câmeras IP, canais individuais de
NVR/DVR, Frigate, go2rtc, MediaMTX e outros servidores RTSP. Use uma origem e
credenciais próprias por caminho. Mainstream e substream podem ser caminhos
distintos:

```text
camera-01-main
camera-01-sub
```

Não há seleção automática de qualidade, redirecionamento que exponha a URL
original ou reutilização de credenciais de clientes como credenciais upstream.

### Distribuição sob demanda

```yaml
pathDefaults:
  sourceOnDemand: true
  sourceOnDemandStartTimeout: 10s
  sourceOnDemandCloseAfter: 30s
  rtspTransport: tcp
  rtspAnyPort: false
```

- Sem espectadores, uma origem `sourceOnDemand` não é puxada.
- O primeiro leitor inicia a conexão upstream.
- Leitores adicionais do mesmo caminho compartilham o mesmo fluxo upstream.
- Depois do último leitor, a origem é liberada após `sourceOnDemandCloseAfter`.
- Caminhos distintos que apontam para a mesma câmera podem abrir conexões
  upstream distintas; não há promessa de conexão única entre caminhos.
- `rtspTransport: tcp` evita UDP upstream e combina com o perfil homologado do
  APP. `rtspAnyPort` permanece desabilitado.

## 3. Autenticação e permissões

A referência usa autenticação interna temporária:

```yaml
authMethod: internal
authInternalUsers:
  - user: viewer-a
    pass: "sha256:REPLACE_WITH_SHA256_BASE64"
    permissions:
      - action: read
        path: camera-01
  - user: viewer-b
    pass: "sha256:REPLACE_WITH_SHA256_BASE64"
    permissions:
      - action: read
        path: camera-02
```

Regras:

- não existe usuário `any`/anônimo;
- clientes têm somente `read` no caminho autorizado;
- não há `publish`, `api`, `metrics` ou `pprof` para os visualizadores;
- um usuário de `camera-01` não lê `camera-02` e vice-versa;
- o APP usa Basic; a configuração fixa `rtspAuthMethods: [basic]`;
- HLS e WebRTC usam Basic no cabeçalho HTTP ou a página nativa do navegador;
- o nome do caminho não é segredo.

Gere o hash substituto:

```bash
printf '%s' 'sua-senha-forte' | openssl dgst -binary -sha256 | openssl base64
```

O formato do MediaMTX aceita `sha256:` e `argon2:`. A implantação Linux da
Fase 03 validou Argon2id gerado fora da configuração com
`m=19456,t=2,p=1` (mínimo recomendado pelo OWASP). Aumente o custo de memória
em host com mais RAM e valide novamente. Os placeholders do exemplo não são
credenciais válidas.

## 4. HLS

```yaml
hls: true
hlsAddress: :8888
hlsEncryption: false
hlsVariant: fmp4
hlsSegmentCount: 7
hlsSegmentDuration: 1s
hlsMuxerCloseAfter: 60s
```

O perfil usa fMP4 para cobrir H264 e H265. A variante MPEG-TS do MediaMTX
1.21.4 aceita apenas H264; por isso não é mais o padrão. A leitura autenticada
usa `http://gateway:8888/camera-01/index.m3u8`; a playlist mestre aponta para
uma playlist de variante, um arquivo de inicialização MP4 e segmentos MP4. O
MediaMTX usa cookies de sessão HLS (`hlsSession` e `cookieCheck`), então
clientes HTTP precisam aceitar cookies e redirecionamentos.

O proxy do LiveDock Server reescreve a URL base e encaminha `init.mp4` e
segmentos `.mp4` sem alterar o conteúdo. H264 continua funcionando; H265 exige
um navegador com suporte a HEVC em MSE, HLS nativo ou WebRTC HEVC. Não há
transcodificação.

## 5. MAIN, SUB e logs

Cada câmera pode gerar dois caminhos:

- `livedock-<id>`: stream primário (MAIN quando existe; SUB quando é o único);
- `livedock-<id>-sub`: SUB quando MAIN e SUB coexistem.

Os dois usam `sourceOnDemand`, as mesmas permissões da câmera e credenciais
upstream independentes. A revogação da câmera remove ambos. O caminho legado
`livedock-<id>` é preservado para clientes anteriores.

O perfil de referência grava o log em
`/var/log/mediamtx/mediamtx.log` (`logDestinations: [file]`). A unidade systemd
cria o diretório com `LogsDirectory=mediamtx`, e o logrotate mantém 7 rotações
de até 10 MiB. O LiveDock Server lê esse arquivo somente para a página `/logs`
de administradores.

Para produção:

- publique HLS somente por HTTPS;
- use um reverse proxy TLS ou habilite `hlsEncryption` com certificado no
  MediaMTX;
- restrinja `hlsAllowOrigins` à origem do LiveDock Web;
- não use `*` em produção;
- proteja os cookies de sessão como credenciais de leitura.

## 6. WebRTC

```yaml
webrtc: true
webrtcAddress: :8889
webrtcEncryption: false
webrtcLocalUDPAddress: :8189
webrtcLocalTCPAddress: ""
webrtcIPsFromInterfaces: true
webrtcAdditionalHosts: []
webrtcICEServers2: []
```

A página nativa fica em `http://gateway:8889/camera-01`; WHEP fica em
`http://gateway:8889/camera-01/whep`. A sinalização HTTP deve ser publicada por
HTTPS em produção. A mídia WebRTC é protegida por DTLS/SRTP, mas o listener
UDP/ICE precisa ser alcançável pelo cliente. Um reverse proxy HTTP não encaminha
o transporte ICE.

Em LAN/VPN, os IPs descobertos pelas interfaces podem ser suficientes. Se o
cliente não alcançar os candidatos:

- defina `webrtcIPsFromInterfaces: false`;
- informe endereços alcançáveis em `webrtcAdditionalHosts`;
- ou use um TURN/STUN compatível em `webrtcICEServers2`.

Não invente que o proxy HTTP resolve NAT, ICE ou firewall. Teste a partir da
mesma rede/VPN em que o navegador será usado.

## 7. Variáveis de ambiente e configuração efetiva

O MediaMTX permite sobrescrever parâmetros com `MTX_*` e por índices em listas.
O perfil de teste usa isso para não versionar credenciais:

```bash
MTX_AUTHINTERNALUSERS_0_PASS='<senha>' \
MTX_PATHS_CAMERA01_SOURCE='rtsp://<origem>' \
./mediamtx gateway/tests/mediamtx.test.yml
```

Variáveis de ambiente **não são armazenamento criptografado**. Em produção,
proteja o arquivo de configuração e o arquivo de ambiente do systemd. A versão
1.21.4 também suporta criptografia da configuração inteira com `MTX_CONFKEY`
(NaCl `crypto_secretbox`). A chave precisa existir no host, por exemplo em
`/etc/mediamtx/mediamtx.env` com modo `0600`; ela não elimina o risco de acesso
root ao host.

Validação sem iniciar:

```bash
./mediamtx --validate-conf=/etc/mediamtx/mediamtx.yml
```

## 8. Contrato com o LiveDock Server

A Fase 04 implementou o LiveDock Server e a integração de autenticação HTTP e
Control API em loopback. As capacidades efetivamente disponíveis na versão
fixa são:

- **Autenticação HTTP externa:** `authMethod: http`,
  `authHTTPAddress: http://127.0.0.1:8080/internal/mediamtx/auth`. O MediaMTX
  envia um POST com
  `user`, `password`, `token`, `ip`, `action`, `path`, `protocol`, `id`,
  `query` e `userAgent`; resposta `20x` autoriza. `authHTTPExclude` pode excluir
  `api`, `metrics` e `pprof`.
- **Expiração:** a resposta HTTP pode retornar `{"expireAt":"..."}`; o
  MediaMTX usa esse limite para encerrar a sessão. A Fase 05 usa um TTL curto
  para reprodução Web e mantém `kick` para revogação imediata.
- **Control API:** existe na 1.21.4 e foi habilitada em `127.0.0.1:9997` na
  implantação com o Server. Oferece configuração de caminhos e
  usuários, listagem de sessões e endpoints de `kick` para sessões RTSP, HLS e
  WebRTC. Na 1.21.4, use `rtspconns`/`rtspsessions`, `hlssessions` e
  `webrtcsessions`, por exemplo `/v3/rtspsessions/kick/{id}`.
- **Revogação:** remover um usuário ou negar novas autenticações impede novas
  conexões; não encerra automaticamente sessões já estabelecidas. Use
  `expireAt` ou `kick` para encerrar sessões ativas.
- **Estado:** a Control API expõe paths e sessões. O LiveDock Server mantém o
  mapeamento entre câmera/origem, API `/api/v1`, SQLite e interface
  administrativa; o LiveDock Web de monitoramento pertence à Fase 05.
- **Identidade:** o caminho do MediaMTX é a identidade estável do plano de
  vídeo; o Server gera o prefixo `livedock-` e reconcilia os caminhos.

O Control API não deve ser exposto à rede de clientes. Se habilitado, mantenha
o listener no loopback, crie um usuário dedicado com permissão `api` e
`ips: ["127.0.0.1", "::1"]`, e proteja o processo do Server.

## 9. Configuração de referência

Use `gateway/config/mediamtx.example.yml` como ponto de partida. Ela contém
apenas placeholders, não possui `any`, não concede `publish` e mantém os
serviços administrativos desligados. O perfil de teste
`gateway/tests/mediamtx.test.yml` é separado e não deve ser promovido para
produção.

# Fase 07A — revisão de segurança da Alpha

Data: 26/11/2026
Branch: `agents/phase-07a-alpha-readiness`
Base: `f8cb362` (`origin/develop`, PR #14)
Status: revisão interna concluída; nenhuma auditoria independente.

## 1. Método

A revisão combinou leitura do código, testes automatizados, análise de fluxo,
execução em VM isolada, inspeção de permissões e varredura de dependências.

Ferramentas e bases:

- `go test ./...`, `go test -race ./...`, `go vet ./...`;
- `gofmt` e `git diff --check`;
- `govulncheck` com a base local `vuln.go.dev` de 24/11/2026;
- `osv-scanner` offline com bases OSV Maven, npm e Go;
- `gitleaks` 8.30.1 sobre a árvore versionada e os arquivos novos;
- `apksigner verify --print-certs`;
- MediaMTX 1.21.4 e Server em VM Debian 13 isolada, com origem e publishers
  sintéticos;
- containers Docker Compose ARM64 e AMD64, read-only, sem capabilities.

Os resultados históricos foram separados dos testes executados nesta atividade.
Não foram usados dados, câmeras ou credenciais de produção.

## 2. Resumo dos achados

| ID | Severidade | Achado | Situação |
|---|---|---|---|
| F01 | Alta | Revogação de caminho encerrava somente o MAIN, deixando o SUB ativo | Corrigido |
| F02 | Alta | Falha do Control API abortava a revogação e podia deixar sessão ativa | Corrigido com retry + auditoria periódica |
| F03 | Alta | Sessão WHEP não estava vinculada à sessão web que a criou | Corrigido |
| F04 | Alta | DNS rebinding podia trocar o destino entre validação e conexão do MediaMTX | Corrigido com pinagem numérica |
| F05 | Média | Logs podiam reter userinfo/query de URLs de origem | Corrigido |
| F06 | Média | Autorização de leitura do caminho `-sub` usava consulta legada | Corrigido |
| F07 | Média | MediaMTX 1.21.4 contém GO-2026-6278 em `gorilla/websocket` v1.5.3 | Não alcançável na configuração suportada; risco residual documentado |
| F08 | Alta (não alcançável) | Guava 33.3.1-android tem CVE-2026-102554 (deserialização) | Não alcançável no APP; dependência transitiva |
| F09 | Média | Plugin Kotlin 1.9.24 tem CVE-2026-53914 (build cache) | Somente build; ambiente confiável |
| F10 | Baixa | Configuração de API/HLS/WHEP aceitava path/query/userinfo | Corrigido |
| F11 | Baixa | Rotação `size` não garantia retenção diária | Corrigido para `maxsize` |
| F12 | Baixa | Instalação nativa não atualizava unidades no upgrade | Corrigido |
| F13 | Baixa | Perfil logrotate do Compose usava usuários inexistentes | Corrigido |
| F14 | Baixa | `RestrictAddressFamilies` impedia descoberta de interfaces locais | Corrigido com `AF_NETLINK` |
| F15 | Operacional | Primeira reconciliação do Compose podia receber 401 antes do MediaMTX subir | Retry automático; conexões sem keep-alive |
| F16 | Operacional | Bundle inicial publicava RTSP/ICE apenas em loopback | Corrigido para LAN/VPN |

Nenhuma vulnerabilidade crítica confirmada permaneceu aberta. As pendências de
produção estão na seção 8.

## 3. Correções comprovadas

### F01/F02 — revogação MAIN/SUB e indisponibilidade do Control API

O caminho `camdeck-<id>` e o caminho `camdeck-<id>-sub` pertencem à mesma
câmera. A revogação antiga verificava apenas a igualdade exata do caminho e
podia encerrar somente o MAIN. Agora `cameraSession` aceita o caminho principal e
o sufixo `-sub` em `RevokePath` e `RevokeUserPath`.

Quando o Control API falha, a solicitação é colocada em uma fila limitada e
repetida por até dois minutos. Cada solicitação carrega um `cutoff`; a repetição
não encerra sessões criadas depois do pedido original. Isso evita que uma
credencial restaurada seja derrubada por uma revogação antiga.

Evidência:

- `TestRevocationRetryCoversBothProfilesAndPreservesNewSessions`;
- VM isolada: interrupção real do Control API, revogação persistida, retry de
  MAIN e SUB, sessões novas preservadas;
- `go test -race ./...` aprovado.

A fila de dois minutos é o caminho rápido. Além dela, toda reconciliação
bem-sucedida (a cada 30 s) executa uma auditoria de sessões: lista
`rtspconns`, `rtspsessions`, `hlssessions` e `webrtcsessions`, consulta a
autorização **atual** no banco e no gerenciador de reprodução e encerra somente
as sessões sem autorização. A auditoria não usa o `cutoff` da revogação
original; por isso uma sessão legítima criada depois da restauração de uma
permissão não é encerrada. Sessões sem usuário ainda não autenticado são
ignoradas; erros de consulta não provocam kick.

Tempo residual efetivo após a revogação:

| Protocolo | Control API disponível | API indisponível por até 2 min | API recupera depois | API nunca recupera |
|---|---|---|---|---|
| RTSP | kick imediato, tipicamente < 5 s | retry a cada 2 s | próxima auditoria em até 30 s | sessão pode permanecer; não há TTL de sessão RTSP |
| HLS | kick imediato; muxer pode levar até 60 s para fechar | retry a cada 2 s | próxima auditoria em até 30 s | sessão ativa pode permanecer enquanto houver leitura |
| WebRTC | kick imediato | retry a cada 2 s | próxima auditoria em até 30 s | mídia estabelecida pode permanecer |

A auditoria não consegue encerrar sessões se o Control API nunca voltar. Nesse
cenário de falha permanente do plano de controle, a garantia exige reiniciar o
MediaMTX ou bloquear a mídia na rede; isso é uma limitação de infraestrutura,
não uma sessão que fica indefinidamente após a recuperação.

### F03 — vínculo da sessão WHEP

O gerenciador WHEP agora guarda o hash da sessão web que criou a reprodução.
`PATCH` e `DELETE` exigem que o cookie de sessão corresponda ao hash gravado.
Uma sessão WHEP não pode ser reutilizada por outro navegador que conheça o
`playID`.

Evidência:

- `TestWHEPManagerBindsPlaybackToWebSession`;
- testes de autorização e expiração existentes continuam aprovados.

### F04 — DNS rebinding e SSRF

O validador de origem agora resolve o host uma vez, valida **todas** as respostas
DNS contra allowlist/denylist e grava no MediaMTX um destino numérico
(`IP:porta`). O hostname original permanece apenas no cadastro. Respostas DNS
mistas que contenham um endereço negado são rejeitadas. Endereços de interface
local são bloqueados mesmo quando são privados.

O Server aceita somente `rtsp://`, sem userinfo, com path e porta válidos.
`rtsp+ws`, `rtsps`, `http` e `https` são rejeitados. Origens loopback e
link-local exigem CIDR explícita; redes privadas RFC1918 de câmeras continuam
permitidas.

Evidência:

- `TestPinOriginResolvesOnceAndHonorsDeniedNetworks`;
- `TestOriginValidatorRejectsUnsafeURLs` inclui `rtsp+ws` e `rtsps`;
- reconciliação usa `OriginValidator.Pin` antes de enviar a origem ao MediaMTX.

Risco residual: a pinagem depende do DNS no momento do cadastro/reconciliação.
Uma câmera que muda de endereço precisa ser revalidada; o Server repete a
resolução na reconciliação. Não há DNSSEC nem fixação manual de IP nesta fase.

### F05 — sanitização de logs

O sanitizador remove userinfo de URLs RTSP/HTTP, remove query strings completas,
redige chaves sensíveis, tokens Bearer, cookies e CSRF e limita o tamanho da
linha. O middleware registra o padrão de rota, não o caminho bruto, evitando
nomes de câmeras e IDs em logs de requisição.

Evidência:

- `TestSanitizeLogURLsWithoutDisclosingQueryOrUserInfo`;
- rotação forçada na VM com busca por segredos sintéticos antes e depois da
  rotação: nenhum segredo encontrado.

### F06 — autorização de SUB

O callback de autenticação do MediaMTX consulta o caminho publicado, incluindo
`-sub`, e resolve a câmera proprietária. Antes, a consulta pelo caminho legado
podia negar leitura do SUB ou autorizar a câmera errada em cenários de borda.

Evidência: teste funcional de RTSP/HLS para MAIN e SUB com o mesmo usuário de
dispositivo; `go test ./...` aprovado.

### F10 — validação de URLs internas

`CAMDECK_MEDIAMTX_API`, `CAMDECK_MEDIAMTX_HLS` e `CAMDECK_MEDIAMTX_WHEP` agora
exigem `http`/`https`, host, sem userinfo, query, fragment ou path. Isso impede
que uma configuração malformada transforme o cliente interno em proxy para um
destino arbitrário.

### F11/F13/F14 — operação e systemd

- `maxsize` substitui `size` para combinar rotação diária com limite de 10 MiB.
- O logrotate do Compose usa `su root root` e não depende de usuários
  `camdeck`/`mediamtx` do host.
- `AF_NETLINK` foi adicionado às unidades para a descoberta de interfaces usada
  pela checagem de endereço local e pelo ICE.
- O Compose usa host networking, containers read-only, `cap_drop: [ALL]`,
  `no-new-privileges`, `pids_limit`, `mem_limit` e healthchecks.

### F15/F16 — inicialização e exposição

A primeira reconciliação pode ocorrer antes de o MediaMTX aceitar o Control API.
O Server repete a cada 30 segundos; o cliente não reutiliza conexões keep-alive
de uma instância anterior. O template publica RTSP e ICE na LAN/VPN e mantém
HLS/WHEP/API em loopback.

## 4. MediaMTX e GO-2026-6278

Fontes oficiais consultadas em 26/11/2026:

- Go Vulnerability Database:
  https://pkg.go.dev/vuln/GO-2026-6278 e
  https://vuln.go.dev/ID/GO-2026-6278.json;
- GitHub Advisory Database:
  https://github.com/advisories/GHSA-w67g-5rqw-f597;
- código oficial do `gorilla/websocket` na tag v1.5.3 e o commit de correção
  `d67f41855da42d7bccd9ef050c49f7e54e783b95`;
- `go.mod` oficial do MediaMTX na tag v1.21.4;
- releases oficiais do MediaMTX e do `gorilla/websocket`.

### 4.1 Versão afetada e correção

| Item | Registro |
|---|---|
| Módulo | `github.com/gorilla/websocket` |
| Versão no MediaMTX 1.21.4 | `v1.5.3` |
| Faixa do Go DB | introduzida em `1.5.3`; corrigida em `1.5.4-0.20240701034025-d67f41855da4` |
| Correção | commit `d67f41855da42d7bccd9ef050c49f7e54e783b95` (2023-08-26), troca `math/rand` por `crypto/rand` |
| Release corrigida | **não há tag oficial**; a última tag do `gorilla/websocket` é v1.5.3 (2024-06-14) e o código dessa tag ainda usa `math/rand` |
| MediaMTX mais recente | v1.21.4 (2026-11-15); ainda fixa `gorilla/websocket v1.5.3` |

O GitHub Advisory classifica o aviso como **Medium** e sua API declara faixa
`< 1.5.3` com correção em `1.5.3`. Essa metadata é inconsistente com o código
da tag v1.5.3, que contém `rand.Uint32()` em `newMaskKey`, e com o Go DB, que
marca a reintrodução em `1.5.3`. Para o binário Go, prevalecem o Go DB e o
código-fonte verificado: **v1.5.3 é afetada e não existe release oficial
corrigida**.

### 4.2 Caminho vulnerável e condições de exploração

A falha está na geração da máscara de frames enviados por um **cliente**
WebSocket. Um atacante que consiga prever ou recuperar a chave de máscara pode
tentar injetar conteúdo em uma conexão WebSocket. A exploração exige que o
produto atue como cliente WebSocket contra um par controlado ou observável.

No MediaMTX 1.21.4:

- o caminho de cliente existe em
  `gortsplib/client_tunnel_websocket.go`, chamado por `Source.Run` quando uma
  origem é configurada como `rtsp+ws://` ou `rtsps+ws://`;
- o caminho de servidor WebSocket (`Upgrader.Upgrade`, leitura de frames) não
  gera máscara de cliente e não executa `newMaskKey`;
- o binário MediaMTX inclui o pacote e o `govulncheck -mode source` encontrou o
  traço `Source.Run -> Client.Start -> newClientTunnelWebSocket ->
  Dialer.DialContext`.

### 4.3 Inacessibilidade no CamDeck

- O validador de origem do Server aceita somente `rtsp://` e rejeita
  `rtsp+ws`, `rtsps` e `rtsps+ws`.
- O reconciliador grava `rtspTransport: tcp` e um destino numérico; não há
  configuração de túnel WebSocket.
- O bundle `mediamtx.yml` não contém paths estáticos (`paths: {}`).
- O Control API é loopback e autenticado; não é um caminho de configuração
  remoto para origens WS.
- O caminho de servidor WebSocket, se um cliente RTSP-over-WS se conectar ao
  MediaMTX, não usa a máscara de cliente vulnerável.

Conclusão: a condição vulnerável **não é alcançável pela configuração
suportada** do CamDeck. O risco residual é uma origem `rtsp+ws`/`rtsps+ws`
adicionada manualmente por um operador com acesso root/API, ou uma mudança
futura do MediaMTX que passe a usar WebSocket como cliente em outro fluxo.

### 4.4 Risco residual e decisão

Não atualizamos o MediaMTX 1.21.4 nesta fase: não existe release oficial
corrigida do `gorilla/websocket` nem do MediaMTX, e a troca para um pseudo-build
quebraria o baseline homologado. A recomendação é acompanhar as releases
oficiais, testar uma versão nova em laboratório e só então atualizar. O risco
residual deve ser reavaliado se o suporte a origens WebSocket for autorizado.

Evidência local:

- `govulncheck -mode binary` no binário MediaMTX: 1 aviso;
- `govulncheck -mode source` na árvore v1.21.4: traço de cliente WebSocket;
- `grep` de código e configuração: nenhuma origem WS no bundle nem no Server.

## 5. Dependências Android

OSV offline encontrou:

| Pacote | Versão | Aviso | Avaliação |
|---|---|---|---|
| `com.google.guava:guava` | 33.3.1-android | GHSA-xxph-c9ww-hj94 / CVE-2026-102554 | Deserialização Java de entrada não confiável. O APP não usa `ObjectInputStream` em dados de rede, câmera, servidor ou arquivo importado. Dependência transitiva do Media3. Não atualizada nesta fase. |
| `org.jetbrains.kotlin:kotlin-gradle-plugin` | 1.9.24 | GHSA-r937-wjx7-w2jp / CVE-2026-53914 | Execução via build cache não confiável. Só afeta o ambiente de build, não o APK distribuído. O build usa cache local e não importa cache de terceiros. |
| HLS.js | 1.7.4 | nenhum | — |
| HTMX | 2.0.4 | nenhum | — |
| Server Go | go1.26.11 | nenhum no `govulncheck` | — |

Guava e Kotlin não foram atualizados porque a correção exige mudanças maiores
(Guava 33.7.2 e Kotlin 2.4.20) e não há caminho de exploração comprovado no uso
atual. O risco residual e a necessidade de reavaliação antes da distribuição
oficial estão registrados no relatório da fase.

## 6. Privacidade

Confirmado no código e na configuração:

- o Server não grava imagens, snapshots ou thumbnails; gravação do MediaMTX está
  desativada;
- o Web remove chaves legadas `camdeck.cameras.snapshots.*` no bootstrap;
- a lista administrativa não abre conexões de vídeo e não exibe miniaturas;
- o APP usa `FLAG_SECURE` nas telas de login, lista, reprodução e configuração;
- o PiP Web encerra as demais conexões e só mantém a câmera selecionada;
- o Privacy Mode continua habilitado por padrão, sem novos controles fictícios;
- logs e banco não armazenam credenciais de origem em claro; a chave-mestra fica
  fora do banco.

## 7. Permissões, segredos e arquivos

- Chave-mestra nativa: `camdeck:camdeck 0400`; no Compose: `10001:10001 0400`.
- `server.env`: `root:root 0600`; lido pelo systemd ou pelo Docker, não pelo
  processo após o drop de privilégios.
- Banco e diretório de estado: `0700`.
- Logs: `0600` no Server e `0640` no MediaMTX, com grupo de leitura restrito.
- Unidades systemd: `ProtectSystem=strict`, `NoNewPrivileges=true`,
  `CapabilityBoundingSet=` vazio, `PrivateTmp=true`, `ProtectHome=true`.
- Containers: read-only, sem capabilities, non-root e sem novas privileges.
- Gitleaks encontrou três falsos positivos documentais:
  `gateway/tests/README.md` (exemplos `curl -u 'viewer-a:<password>'`) e
  `docs/server/API.md` (placeholder de senha). Nenhum valor real foi
  encontrado.

## 8. Riscos residuais e bloqueadores

1. **Assinatura Android**: o APK release-test usa a chave debug. A chave oficial
   não foi gerada. Distribuição pública é bloqueada até o plano de identidade
   ser aprovado e executado.
2. **Verificação de desenvolvedor Android**: o registro oficial de package name
   e a verificação de identidade são decisões do proprietário; instalações ADB
   continuam permitidas, mas distribuição ampla em dispositivos certificados
   exige preparação.
3. **MediaMTX GO-2026-6278**: não alcançável no uso suportado; permanece como
   risco de configuração manual de `rtsp+ws`/`rtsps+ws`.
4. **Revogação com Control API indisponível**: retry limitado a dois minutos;
   indisponibilidades maiores podem deixar acesso residual até a expiração ou o
   próximo kick.
5. **RTSP em texto claro**: Basic/Digest não cifram a mídia. A operação deve
   permanecer em LAN/VPN.
6. **Cobertura de dispositivo**: a correção de mute/retorno ao SUB foi validada
   no controlador Web e no build Android, mas não foi reexecutada em tablet
   físico nesta fase. A homologação sonora anterior é da Fase 06B.
7. **Safari/HLS nativo e 12 streams**: não homologados nesta fase.
8. **Auditoria independente**: não realizada. Esta revisão é interna.

## 9. Conclusão

As falhas comprovadas de autorização, revogação, SSRF e vazamento em logs foram
corrigidas e cobertas por testes. As dependências de runtime do Server e do Web
não apresentaram vulnerabilidades conhecidas nas bases consultadas. O MediaMTX
tem um aviso upstream cuja condição não é alcançável pela configuração suportada.
A Alpha continua condicionada à assinatura oficial, ao registro de
desenvolvedor, à homologação em dispositivo e à revisão independente.

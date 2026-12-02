# Fase 03 — MediaMTX Gateway operacional

**FASE 03 — APROVADA COM RESSALVAS, INTEGRADA PELO PR #8 E COM IMPLANTAÇÃO
LINUX VALIDADA NA container DE DESENVOLVIMENTO. CÂMERAS REAIS PENDENTES.**

25/11/2026

## Aprovação

O proprietário aprovou a Fase 03 com ressalvas para integração, com base nos
commits `32eb1e1` (configuração e ferramentas) e `b0e968c` (documentação). A
publicação foi autorizada exclusivamente para a branch
`agents/phase-03-mediamtx-gateway`, com Pull Request para `develop` e merge
humano. O PR #8 foi integrado em `develop` pelo merge `d4ef83c`. Nenhum teste,
benchmark, build ou comando ADB foi repetido neste encerramento.

A implantação Linux autorizada foi executada em 25/11/2026 na container de
desenvolvimento. O instalador oficial, o binário 1.21.4, o systemd, o usuário
dedicado, o Argon2id, o RTSP Basic e uma origem sintética foram validados. A
seção 15 registra o procedimento e as ressalvas; nenhuma câmera real foi
configurada.

A aprovação registra:

- MediaMTX **1.21.4** fixado, licença MIT e integridade dos artefatos oficiais
  verificada por SHA-256;
- 16 cenários funcionais aprovados (G01–G16);
- RTSP, HLS e WebRTC validados;
- isolamento de acesso por caminho validado;
- distribuição sob demanda validada;
- compartilhamento de conexão upstream entre leitores do mesmo caminho
  validado;
- CamDeck APP compatível sem alterações, inclusive reprodução individual e
  grade de duas câmeras;
- instalação nativa e Compose preparados;
- instalação nativa executada em Ubuntu 26.10/container com systemd 261; Debian 13
  ainda não foi executado;
- Argon2id validado no host de implantação;
- HTTPS, VPN e câmeras reais ainda não homologados;
- consumo observado em macOS ARM64 e em uma container de 1 vCPU/512 MiB não
  representa dimensionamento definitivo de produção.

### Pendências da implantação real

1. **Validado na container de desenvolvimento:** Argon2id com
   `m=19456,t=2,p=1`; SHA-256 permanece suportado.
2. **Validado no host de desenvolvimento:** configuração efetiva em
   `root:mediamtx 0640`, ambiente em `root:root 0600`, estado e runtime em
   `0700`; revalidar em produção.
3. **Pendente:** publicar HLS e sinalização WebRTC por HTTPS.
4. **Pendente:** restringir RTSP à LAN confiável ou à VPN no firewall aprovado.
5. **Pendente:** validar a recuperação do APP após interrupção upstream com
   câmera real.
6. **Pendente:** validar o acesso aos segmentos HLS e à sinalização WebRTC
   através do proxy reverso, incluindo o transporte ICE.
7. **Pendente:** manter o Control API desabilitado inicialmente ou restrito ao
   loopback quando necessário para a futura integração.
8. **Pendente:** verificar os mecanismos de revogação de sessões na futura
   integração com o CamDeck Server, distinguindo novas conexões de sessões já
   estabelecidas.

## 1. Resumo

O gateway MediaMTX foi configurado, executado e validado em ambiente controlado
com origens sintéticas. RTSP autenticado para o CamDeck APP, HLS e WebRTC para
navegadores funcionaram; acesso anônimo, credencial inválida, caminho cruzado e
publicação não autorizada foram bloqueados. As credenciais upstream não foram
entregues aos clientes nem apareceram nos logs do MediaMTX. O APP instalado no
reference Android tablet reproduziu uma câmera e uma grade de duas câmeras através do gateway.

Não houve alteração do APP, do development environment, de câmeras reais, firewall, network segment, DNS,
VPN, virtualization host, Frigate, go2rtc ou de qualquer serviço permanente. Binários e
configurações locais não foram versionados.

## 2. Versão, licença e integridade

| Item | Resultado |
|---|---|
| Versão fixa | **MediaMTX 1.21.4** |
| Release | https://github.com/bluenviron/mediamtx/releases/tag/v1.21.4 |
| Publicação | 2026-11-15T13:33:52Z |
| Licença | MIT |
| Linux AMD64 | `be0c05d9c8af8338116977e7f1c3fcb409fbf882075e5ab075cf8baad76a59d2` |
| Linux ARM64 | `47784081da54c0608ea4dc359f5cfb19880209434769c532b3ed3a67ea99c29d` |
| macOS ARM64 (teste) | `20dfa23c1db149b935c2f23439ffbf0820a0ac1d6979a6eb9b21f74fc8376647` |

Os três artefatos foram baixados das releases oficiais e conferidos contra
`checksums.sha256`. O binário de teste se identificou como `v1.21.4`. Nenhum
binário foi adicionado ao Git.

### Advisories consultados

Em 25/11/2026 foram revisados os 13 advisories publicados no repositório
oficial. As faixas vulneráveis conhecidas terminam antes de 1.21.4:

| Área | Faixa vulnerável | Situação em 1.21.4 |
|---|---|---|
| Gravações via `readUser`/`readPass` legado | `>= 1.6.0, < 1.21.2` | corrigido |
| CSRF no Control API | `>= 1.0.0, < 1.21.1` | corrigido; API desabilitada |
| Panics H.264/H.265 via RTMP | `< 1.21.0` | corrigido; RTMP desabilitado |
| MoQ: DoS/memória/CORS/timing | `< 1.21.0`, `< 1.20.1`, `< 1.19.3` | corrigido; MoQ desabilitado |
| Hooks, redirecionamento e DoS HTTP | `< 1.18.1` / `< 1.19.1` | corrigido |
| Compilador Go vulnerável | `>= 1.15.0, < 1.18.0` | corrigido |

A versão 1.21.4 também inclui correções de redação de segredos na API e de
corpos de requisição sensíveis. Isso reduz o risco conhecido, mas não constitui
uma auditoria de segurança independente nem garante ausência de falhas futuras.

## 3. Estado Git

| Item | Evidência |
|---|---|
| Base | `origin/develop` em `d05bd05`, merge do PR #7 da Fase 02B. |
| Branch | `agents/phase-03-mediamtx-gateway`, criada com `--no-track`. |
| Commit de configuração | `32eb1e1` — `feat(gateway): add pinned MediaMTX gateway profile and install tooling`. |
| Commit documental aprovado | `b0e968c` — `docs(phase-03): record MediaMTX gateway validation and operational contract`. |
| Aprovação | Aprovada com ressalvas em 25/11/2026; branch autorizada para publicação e PR em `develop`. |

## 4. Arquivos criados

```text
gateway/
├── README.md
├── config/mediamtx.example.yml
├── docker-compose.example.yml
├── scripts/install.sh
├── scripts/uninstall.sh
├── systemd/mediamtx.service
└── tests/
    ├── README.md
    └── mediamtx.test.yml

docs/gateway/
├── INSTALLATION.md
├── CONFIGURATION.md
└── SECURITY.md

docs/audits/PHASE-03-MEDIAMTX-GATEWAY.md
```

O perfil de teste é separado do perfil de produção. O primeiro usa loopback e
placeholders de ambiente; o segundo contém apenas placeholders sanitizados.
Nenhum arquivo versionado contém câmera real, IP privado, domínio interno,
credencial real ou binário.

## 5. Configuração e portas

| Serviço | Endereço de teste | Exposição prevista |
|---|---|---|
| RTSP/TCP | `127.0.0.1:8554` | LAN/VPN |
| HLS | `127.0.0.1:8888` | HTTPS no proxy ou VPN |
| WebRTC/WHEP | `127.0.0.1:8889` | HTTPS no proxy ou VPN |
| WebRTC ICE | `127.0.0.1:8189/udp` | LAN/VPN; não passa pelo proxy HTTP |

Desabilitados e verificados fechados: RTMP `1935`, SRT `8890`, MoQ `8892/8893`,
Control API `9997`, métricas `9998` e pprof `9999`. O RTSP usa apenas TCP; não
foram abertos listeners UDP de RTP/RTCP. Não há hooks, gravação, playback,
mosaico, transcodificação ou FFmpeg no gateway.

O perfil de referência usa `sourceOnDemand`, `sourceOnDemandCloseAfter: 30s`,
`rtspTransport: tcp`, `rtspAnyPort: false` e caminhos explícitos. O perfil de
teste usa 5 s para observar a liberação upstream.

## 6. Matriz G01–G16

| ID | Cenário | Resultado | Evidência |
|---|---|---|---|
| G01 | Inicialização com configuração válida | **PASS** | `--validate-conf` do exemplo e do teste; logs de listeners RTSP/HLS/WebRTC. |
| G02 | RTSP autorizado | **PASS** | `ffmpeg` leu H.264 Main 640x360 6 FPS com `viewer-a` em `camera01`; exit 0. |
| G03 | RTSP anônimo bloqueado | **PASS** | DESCRIBE sem credenciais retornou 401. |
| G04 | Credencial inválida bloqueada | **PASS** | Senha errada retornou 401. |
| G05 | Isolamento entre caminhos/usuários | **PASS** | `viewer-a` não leu `camera02`; `viewer-b` não leu `camera01`; 401 em RTSP, HLS e WHEP. |
| G06 | Publicação não autorizada bloqueada | **PASS** | ANNOUNCE de `viewer-a` em `camera01` retornou 401. |
| G07 | Origem autenticada sem entregar credenciais ao cliente | **PASS** | Origem exigiu Basic; cliente usou apenas credencial do gateway; logs sem URL/credencial upstream. |
| G08 | Dois clientes simultâneos no mesmo caminho | **PASS** | Dois leitores RTSP simultâneos; ambos exit 0; uma única nova sessão upstream na origem. |
| G09 | Distribuição sob demanda e liberação upstream | **PASS** | Origem não conectada sem leitor; iniciou no primeiro; encerrou após 5 s sem leitores. |
| G10 | Interrupção e recuperação da origem | **PASS** | Origem interrompida; erro detectado; novo leitor após reinício funcionou. Ressalva: o leitor existente não retomou transparentemente. |
| G11 | HLS autorizado e bloqueio de playlists/segmentos | **PASS** | Master/variante/segmento sem auth = 401; com auth = 200; segmento MPEG-TS de 62.604 bytes; Chromium reproduziu 640x360. |
| G12 | WebRTC autorizado e bloqueio de sinalização | **PASS** | Página sem auth = 401; WHEP sem auth/senha errada = 401; autorizado = 201 e vídeo 640x360 no Chromium. |
| G13 | Listeners e interfaces administrativas | **PASS** | Apenas 8554/8888/8889 TCP e 8189 UDP; portas administrativas e protocolos não usados fechados. |
| G14 | Reprodução no CamDeck APP instalado | **PASS** | APP 02B, SHA-256 `0e0b495d...`, reproduziu `camera01` com `viewer-a`; primeiro frame em 2.598 ms; decoder de hardware. |
| G15 | Grade de duas câmeras pelo Gateway | **PASS** | `camera01` e `camera02` na grade; primeiros frames em 1.968 ms e 2.596 ms; ambos com decoder de hardware. |
| G16 | Exposição de segredos em logs/configurações/artefatos | **PASS** | Log do MediaMTX sem credenciais upstream/senhas/URL; APP sem credenciais do gateway nos logs. Ressalva: a limitação do `adbd` com entrada sintética permanece documentada. |

### G10 em detalhe

O leitor RTSP longo foi encerrado quando a origem caiu. O MediaMTX registrou
`[RTSP source] stopped: an error occurred` e liberou a origem após o timeout de
`sourceOnDemandCloseAfter`. Depois do reinício da origem, um novo leitor
autorizado recebeu H.264 normalmente. Não houve retomada transparente da
sessão RTSP já aberta; isso não foi prometido pela configuração e deve ser
tratado como reconexão do cliente. O APP possui seu próprio watchdog/backoff.

## 7. Autenticação e autorização

Dois usuários sintéticos e dois caminhos:

| Usuário | Permissão | Caminho | Resultado |
|---|---|---|---|
| `viewer-a` | `read` | `camera01` | autorizado |
| `viewer-b` | `read` | `camera02` | autorizado |
| `viewer-a` | — | `camera02` | 401 |
| `viewer-b` | — | `camera01` | 401 |
| `viewer-a` | — | publicação | 401 |
| anônimo | — | qualquer | 401 |

Não existe usuário `any`, não há permissão de publicação e não há permissão
`api`/`metrics`/`pprof` para visualizadores. As senhas de cliente são hashes
`sha256:` no modelo de referência; um teste adicional confirmou autenticação
com senha hasheada. Argon2id também é suportado e recomendado quando disponível.

## 8. HLS e WebRTC

- **HLS:** MPEG-TS, playlist master/variante e segmentos autenticados. O
  MediaMTX usa redirecionamento de cookie e cookies de sessão HLS; clientes
  precisam aceitar cookies. A reprodução em Chromium confirmou 640x360 e avanço
  de `currentTime`.
- **WebRTC:** página nativa e WHEP autenticados em Chromium; WHEP autorizado
  respondeu 201; vídeo 640x360 com `currentTime` avançando. WHEP anônimo ou com
  senha inválida retornou 401.
- **Produção:** HLS e sinalização WebRTC devem usar HTTPS; o reverse proxy não
  transporta ICE. O listener UDP 8189 precisa ser exposto na LAN/VPN ou
  resolvido com TURN/STUN.

A validação foi em loopback. NAT, firewall externo, latência e VPN real ainda
não foram homologados.

## 9. Compatibilidade com o APP

O APK não foi alterado nem reconstruído. O SHA-256 do APK instalado foi
conferido como
`0e0b495d39ba77c41c228fd256f1f6aedb43587ffd90566d194da7b1777a4563`
(versionCode 2, `0.1.0-alpha.2`). O APP cadastrou endpoints
`rtsp://127.0.0.1:8554/camera01` e `camera02` com credenciais próprias do
gateway e reproduziu individual e em grade. As câmeras de teste foram excluídas
e o catálogo voltou a ficar vazio.

## 10. Consumo observado

Observação preliminar, não benchmark homologado, em macOS ARM64 com H.264
640x360 6 FPS e dois leitores RTSP:

| Métrica | Observação |
|---|---|
| RSS do MediaMTX | 29–32 MB |
| CPU | ~0,1% no `top` com dois leitores |
| Tráfego upstream | ~240 kbps |
| Tráfego downstream | ~484 kbps para dois leitores |
| Duração da amostra | 8 s (`nettop`) |

O tráfego de saída acompanha o número de espectadores; não dimensione o host
apenas pela quantidade de câmeras cadastradas. A medição não representa Debian,
VPN, 4K, H.265 ou muitos espectadores.

## 11. Instalação nativa

Foram entregues:

- `gateway/scripts/install.sh` com versão fixa, SHA-256 embutido, download
  HTTPS, usuário dedicado, permissões restritas e configuração preservada;
- `gateway/scripts/uninstall.sh` com remoção padrão e `--purge`;
- `gateway/systemd/mediamtx.service` com `NoNewPrivileges`, `ProtectSystem`,
  `ProtectHome`, `PrivateTmp`, `CapabilityBoundingSet` vazio,
  `StateDirectoryMode=0700`, `RuntimeDirectoryMode=0700`, `Restart` e logs no
  journald;
- configuração de referência com hashes e placeholders;
- Docker Compose opcional com imagem oficial, sem build próprio.

Validações da entrega funcional: `bash -n` dos scripts, `--validate-conf` das
duas configurações e `docker compose config`. A implantação Linux autorizada
foi executada em Ubuntu 26.10 e está registrada na seção 15. Debian 13 e o
Compose não foram executados.

Recomendação inicial: Debian 13, container não privilegiado, 2 vCPUs, 2 GB RAM,
8 GB de disco, sem GPU, sem transcodificação. Valores preliminares, não
homologados.

## 12. Contrato mínimo para o CamDeck Server

A Fase 03 verificou as capacidades da 1.21.4 e documentou o contrato em
[CONFIGURATION.md](../gateway/CONFIGURATION.md):

- autenticação HTTP externa com `authMethod: http` e `authHTTPAddress`;
- payload de autorização com usuário, senha/token, IP, ação, caminho, protocolo,
  identificador, query e user-agent;
- `expireAt` para encerrar sessões;
- Control API no loopback para paths, usuários e `kick` de sessões RTSP/HLS/
  WebRTC, se habilitado;
- revogação de novas conexões não encerra automaticamente sessões existentes;
- caminho é a identidade estável do plano de vídeo; o mapeamento de câmeras e
  origens pertence ao Server futuro.

Não foram criados backend Go, SQLite do Server, API CamDeck, interface Web ou
gerenciamento de dispositivos.

## 13. Limitações e riscos

- G10 não oferece retomada transparente da sessão RTSP existente; um novo
  leitor recupera após o reinício da origem.
- HLS/WebRTC foram testados em HTTP loopback; HTTPS/TLS e proxy reverso reais
  ainda não foram homologados.
- WebRTC ICE foi testado em loopback; NAT, VPN, firewall e TURN permanecem
  pendentes.
- Nenhuma câmera real, NVR ou origem H.265 foi usada.
- A instalação nativa foi executada em Ubuntu 26.10; Debian 13 não foi
  homologado.
- O Compose foi apenas validado sintaticamente.
- A medição de CPU/memória/tráfego é observacional e curta.
- As credenciais upstream existem em formato recuperável na configuração
  efetiva e exigem proteção no host; a criptografia de configuração é opcional.
- Cookies HLS são credenciais de leitura; HTTPS é obrigatório na implantação.
- A automação ADB registra texto sintético no `adbd`; não use credenciais reais
  em comandos ADB. O buffer do dispositivo foi limpo após os testes.

## 14. Rollback

- **Git:** a Fase 03 foi integrada em `develop` pelo PR #8 (`d4ef83c`). A
  branch de implantação é independente e não faz merge automático.
- **Gateway (host de desenvolvimento):** `sudo systemctl disable --now
  mediamtx.service`; remover a unidade de `/etc/systemd/system/`; executar
  `sudo systemctl daemon-reload`; preservar `/etc/mediamtx` ou usar o
  `uninstall.sh` oficial. Antes de atualizar, copiar o binário e a configuração
  anteriores verificados.
- **development environment:** apenas a container de desenvolvimento foi alterada. Nenhum firewall,
  network segment, DNS, VPN, virtualization host, Frigate, go2rtc, câmera ou NVR foi modificado.
- **APP:** o teste de implantação usou um usuário e um caminho temporários,
  removidos ao final; o catálogo voltou a ficar vazio. O APK não foi alterado.

## 15. Implantação Linux (2026-11-25)

### Ambiente

| Item | Resultado |
|---|---|
| OS | Ubuntu 26.10, container, kernel 7.0.14 |
| systemd | 261 |
| Arquitetura | x86_64 |
| CPU efetiva | 1 vCPU |
| RAM | 512 MiB |
| Disco | 7,8 GiB, aproximadamente 6,6 GiB livres |
| Hostname | divergente do pretendido; não foi alterado e o valor permanece em evidência privada |
| Firewall local | inativo; nenhuma regra foi alterada |

O ambiente é menor que a recomendação inicial de 2 vCPUs e 2 GiB. A validação
prova a instalação, não o dimensionamento de produção. Debian 13 permanece
recomendado, mas não foi executado.

### Instalação e integridade

- O instalador oficial `gateway/scripts/install.sh` foi transferido com a
  unidade systemd e a configuração de referência; não foi clonado o monorepo.
- Nenhum pacote de desenvolvimento, Go, Gradle, Node.js, FFmpeg ou Docker foi
  instalado no servidor.
- O arquivo oficial AMD64 foi conferido contra o SHA-256 fixado
  `be0c05d9...`; o binário instalado se identificou como `v1.21.4` e tem
  SHA-256 `e64868f1cfedc3d4d3d009021216c8d1b5d4dcac94562e07ce1665a04f76c72c`.
- O serviço foi habilitado e iniciado; `systemctl restart` alterou o PID e
  manteve o serviço ativo. `systemd-analyze security` classificou a exposição
  como `3.4 OK`.
- Usuário/grupo dedicados `mediamtx`; processo executado sem privilégios.
- Permissões: `/opt/mediamtx` `root:root 0755`, `/etc/mediamtx`
  `root:mediamtx 0750`, `mediamtx.yml` `root:mediamtx 0640`,
  `mediamtx.env` `root:root 0600`, `/var/lib/mediamtx` e `/run/mediamtx`
  `mediamtx:mediamtx 0700`.

### Correção encontrada

O systemd criou `/var/lib/mediamtx` e `/run/mediamtx` com modo `0755`, apesar
de o instalador criar o estado com `0700`. A unidade foi corrigida com
`StateDirectoryMode=0700` e `RuntimeDirectoryMode=0700`. O instalador oficial
foi executado novamente, preservou a configuração existente e o serviço
recomeçou com os diretórios em `0700`.

### Rede e autenticação

| Item | Resultado |
|---|---|
| RTSP/TCP `8554` | escuta em todas as interfaces; acessível da rede autorizada |
| HLS `8888/tcp` | somente `127.0.0.1` |
| WebRTC/WHEP `8889/tcp` | somente `127.0.0.1` |
| WebRTC ICE `8189/udp` | somente `127.0.0.1` |
| RTMP, SRT, MoQ | desabilitados; portas fechadas |
| Control API, métricas, pprof | desabilitados; portas fechadas |
| Gravação e hooks | desabilitados |

A autenticação interna usou Argon2id (`m=19456,t=2,p=1`). Em um caminho
sintético temporário, `DESCRIBE` anônimo e com senha errada retornou `401`;
com a credencial correta retornou `200`; `ANNOUNCE` com o usuário de leitura
retornou `401`. Não existe usuário `any` nem permissão de publicação para
visualizadores. HLS e WHEP anônimos terminaram em `401`; com Basic terminaram
em `200`, mas permaneceram acessíveis apenas pelo loopback.

### Reprodução sintética e APP

- Origem sintética H.264 1280x720 a 6 fps, autenticada, publicada por um túnel
  SSH local e consumida pelo gateway sob demanda.
- Leitor RTSP recebeu 8,5 s de vídeo, aproximadamente 243 kbps, com resolução
  e taxa corretas.
- O CamDeck APP 0.1.0-alpha.2 abriu o caminho pelo gateway sem alteração:
  primeiro frame em 1,691 s, decoder de hardware `c2.allwinner.avc.decoder`,
  6 fps, 0 drops e 0 erros no relatório do APP. O decoder do vendor emitiu
  mensagens `fetchGraphicBlock status 11` no logcat; a reprodução continuou
  estável e não houve crash ou ANR.
- O usuário e o caminho de teste foram removidos; o catálogo do APP voltou a
  ficar vazio. Nenhuma câmera real foi usada.

### Consumo observado

| Momento | Resultado |
|---|---|
| Ocioso | aproximadamente 11 MiB de memória do serviço |
| Um leitor 720p6 | aproximadamente 0,8% de CPU em 20 s; pico de memória de aproximadamente 79 MiB |

A medição é curta e observational. Não representa muitos espectadores, 4K,
H.265, VPN ou produção.

### Logs

O journal foi inspecionado durante a instalação e os testes. Não foram
encontradas senhas de visualizador, credenciais da origem sintética, usuários
ou URLs RTSP. Os logs registraram IPs de clientes, caminhos e resultados de
autenticação, como esperado; esses dados permanecem em evidência privada.

### Preparação para o CamDeck Server

O MediaMTX ocupa `/opt/mediamtx`, `/etc/mediamtx`, `/var/lib/mediamtx` e o
usuário `mediamtx`. O futuro CamDeck Server deve usar caminhos, configuração,
dados e usuário próprios. O Control API permanece desabilitado; a futura
comunicação local pode usar autenticação HTTP ou Control API restrito ao
loopback, após decisão da Fase 04/06. Nenhum backend, SQLite, API CamDeck ou
interface Web foi instalado.

### Limitações da implantação

- Nenhuma câmera real, NVR ou origem H.265 foi configurada.
- HLS, WebRTC e ICE permaneceram no loopback; HTTPS, reverse proxy e NAT/VPN
  não foram homologados.
- O firewall não foi alterado; as regras necessárias dependem de aprovação.
- O APP foi validado com origem sintética, não com câmera real.
- A matriz G01–G16 não foi repetida; a validação focou na instalação Linux.
- O hostname divergiu do pretendido e não foi alterado automaticamente.

## 16. Próxima etapa

A instalação do Gateway está concluída na container de desenvolvimento e aguarda a
configuração de origens reais. A próxima etapa autorizada é cadastrar a
primeira câmera real, aprovar as regras de firewall/VPN e definir HTTPS para
HLS/WebRTC. A **Fase 04 — CamDeck Server essencial** não foi iniciada.

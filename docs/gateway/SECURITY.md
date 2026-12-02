# Segurança do MediaMTX Gateway

Este documento cobre o gateway da Fase 03. Ele não substitui uma auditoria de
segurança independente. O MediaMTX é um componente externo, fixado em
**1.21.4**, e não foi modificado.

Na integração das Fases 04 e 05, a autenticação é HTTP externa pelo LiveDock
Server, a Control API fica em loopback, o HTTP de HLS/WHEP fica em loopback e o
systemd precisa permitir `AF_NETLINK` para o ICE. Consulte
[docs/web/SECURITY.md](../web/SECURITY.md).

## 1. Modelo de exposição

A implantação prevista é interna, em LAN e pela VPN existente. Não exponha
RTSP, HLS ou WebRTC diretamente à internet. A configuração de referência:

- desabilita Control API, métricas, pprof, RTMP, SRT, MoQ, playback e gravação;
- usa RTSP apenas em TCP;
- mantém apenas os listeners de RTSP, HLS, WebRTC e ICE;
- não usa hooks externos;
- não usa `latest`.

Portas de referência: `8554/tcp`, `8888/tcp`, `8889/tcp` e `8189/udp`.
Restrinja-as no firewall/VPN. RTSP convencional não oferece confidencialidade;
o tráfego pode ser observado fora de um túnel ou de uma rede confiável.

## 2. Credenciais upstream

As URLs das câmeras contêm usuário e senha para o MediaMTX autenticar na
origem. Esses valores precisam ser recuperáveis pelo processo e, portanto:

- existem no arquivo de configuração efetivo;
- não são entregues ao cliente, que recebe apenas o caminho do gateway;
- não aparecem nos logs testados da versão 1.21.4;
- exigem proteção no host.

Permissões mínimas:

```bash
chown root:mediamtx /etc/mediamtx/mediamtx.yml
chmod 0640 /etc/mediamtx/mediamtx.yml
chown root:root /etc/mediamtx/mediamtx.env
chmod 0600 /etc/mediamtx/mediamtx.env
```

A criptografia da configuração inteira com `MTX_CONFKEY` (NaCl
`crypto_secretbox`) é suportada pelo MediaMTX 1.21.4. Ela protege o arquivo em
repouso, mas a chave também precisa estar no host (por exemplo em
`mediamtx.env`, modo `0600`). Root ou comprometimento do host continua sendo
um limite de confiança. Variáveis de ambiente **não** são criptografia.

## 3. Credenciais de clientes

- Não existe usuário anônimo `any` na referência.
- `viewer-a` só lê `camera-01`; `viewer-b` só lê `camera-02`.
- Nenhum visualizador tem `publish`, `api`, `metrics` ou `pprof`.
- O caminho não é usado como segredo; a autorização é explícita por usuário e
  caminho.
- Senhas de clientes são armazenadas como `sha256:` ou `argon2:`, não como
  texto claro. O exemplo usa SHA-256; a implantação Linux da Fase 03 validou
  Argon2id com `m=19456,t=2,p=1`.
- RTSP usa Basic apenas no perfil do gateway. O RTP/RTSP continua em claro.
- HLS e WebRTC aceitam Basic no cabeçalho HTTP ou a página nativa do navegador.
- HLS cria cookies de sessão `hlsSession` e `cookieCheck` (HttpOnly/Secure).
  Eles são credenciais de leitura e exigem HTTPS em produção. Na integração com
  o LiveDock Server, o proxy mantém esses cookies no servidor e os reinjeta nas
  requisições internas; o navegador não os recebe.
- WebRTC negocia chaves por DTLS/SRTP; a sinalização HTTP ainda precisa de
  HTTPS em produção.

## 4. HTTPS, reverse proxy e WebRTC

Para HLS e WebRTC em produção:

- publique a sinalização HTTP por HTTPS;
- prefira terminar TLS no reverse proxy ou habilitar TLS no MediaMTX com
  certificados válidos;
- restrinja `hlsAllowOrigins` e `webrtcAllowOrigins` à origem do LiveDock Web;
- não use `*` em produção.

Um reverse proxy HTTP **não** encaminha automaticamente o transporte ICE. O
listener UDP/ICE (`8189/udp` por padrão) precisa ser alcançável pelo navegador
na LAN/VPN, ou a implantação precisa de TURN/STUN compatível. WebRTC não é
sinônimo de que a rede esteja resolvida.

## 5. Logs e artefatos

A inspeção da Fase 03 não encontrou credenciais upstream, senhas de
visualizadores ou URLs RTSP no log do MediaMTX. A versão 1.21.4 também inclui
correções de redação de segredos em respostas da API e de corpos sensíveis.
Ainda assim:

- trate logs como dados sensíveis;
- não habilite `logLevel: debug` em produção sem necessidade;
- não versione logs, configurações efetivas, capturas de rede ou dumps;
- não inclua credenciais em comandos ou scripts versionados.

A automação de testes da Fase 02B usou `adb shell input text` com uma senha
sintética, que foi registrada pelo próprio `adbd`. Isso é uma limitação do
harness ADB, não do aplicativo. Nunca use credenciais reais em comandos ADB.
A Fase 03 não usou credenciais reais e o buffer de log do dispositivo foi
limpo após os testes.

## 6. Atualizações e advisories

A versão 1.21.4 foi publicada em 15/11/2026. A revisão de 25/11/2026
consultou os 13 advisories publicados no repositório oficial. Todas as faixas
vulneráveis conhecidas terminam antes de 1.21.4, incluindo:

- leitura não autenticada de gravações via `readUser`/`readPass` legado
  (`< 1.21.2`);
- CSRF no Control API (`< 1.21.1`);
- panics por parâmetros H.264/H.265 vazios via RTMP (`< 1.21.0`);
- DoS e retenção de memória em MoQ (`< 1.21.0`/`< 1.20.1`/`< 1.19.3`);
- CORS, redirecionamento e timing de credenciais em versões anteriores;
- injeção em hooks e DoS do middleware HTTP em versões anteriores.

O perfil usado também desabilita RTMP, MoQ e o Control API, reduzindo a
exposição. Isso não é uma garantia de ausência de vulnerabilidades futuras.
Antes de atualizar:

1. consulte novamente os advisories;
2. confira a licença e o SHA-256 oficial;
3. revise os campos da configuração da nova versão;
4. valide em ambiente controlado;
5. mantenha um binário anterior verificado para rollback.

Não use `latest`. Não instale artefatos sem checksum.

## 7. Revogação e sessões

- Alterar ou remover um usuário interno ou uma regra no arquivo impede novas
  autenticações, mas não encerra automaticamente sessões já abertas.
- A autenticação HTTP externa pode devolver `expireAt`; ao chegar o instante, a
  sessão é encerrada.
- O Control API da 1.21.4 possui operações de `kick` para sessões RTSP, HLS e
  WebRTC. Na Fase 04 ele foi habilitado apenas no loopback e o LiveDock Server
  executa `kick` em revogações de permissão, papel, senha e câmera.
- Reiniciar o serviço encerra todas as sessões, mas é uma ação operacional
  disruptiva; prefira `expireAt`/`kick` na integração com o Server.

## 8. Checklist antes de implantar

- [ ] Versão e SHA-256 conferidos.
- [ ] Configuração editada e validada com `--validate-conf`.
- [ ] Nenhum placeholder de senha ou URL permanece.
- [ ] `mediamtx.yml` em `root:mediamtx 0640` e `mediamtx.env` em `0600`.
- [ ] Usuários com apenas `read` nos caminhos autorizados.
- [ ] Sem `any`, sem `publish`, sem API/métricas expostas.
- [ ] Firewall/VPN permitindo apenas `8554/tcp`, `8888/tcp`, `8889/tcp` e
      `8189/udp` das redes autorizadas.
- [ ] HLS/WebRTC com HTTPS na sinalização de produção.
- [ ] Teste de caminho cruzado, acesso anônimo e publicação negado.
- [ ] Logs inspecionados sem credenciais.
- [ ] Backup do binário/configuração para rollback.

# Fase 06 — Revisão de segurança do APP gerenciado

**Data:** 26/11/2026
**Estado:** aprovado com ressalvas e integrado em `develop` pelo PR #12. A Fase
06A validou HTTPS/reverse proxy, H264/H265 e revogação com câmeras reais. Sem auditoria
independente.

## 1. Escopo

- registro de dispositivo e troca de senha de conta por credenciais próprias;
- API `/api/v1/devices/*`;
- autenticação RTSP individual no callback do MediaMTX;
- catálogo autorizado sem credenciais upstream;
- sincronização, revogação, desativação de usuário e permissões;
- armazenamento cifrado e `FLAG_SECURE` no Android.

Não estão no escopo: Android TV, M3U, multi-tenancy, gravação, transcodificação,
telemetria e administração avançada de hardware.

## 2. Ativos e limites de confiança

Ativos protegidos:

- senha da conta (usada uma vez, não persistida);
- tokens de API/refresh;
- credencial RTSP do dispositivo;
- credenciais das origens (nunca enviadas ao APP);
- chave-mestra do Server;
- imagens das câmeras.

Limites:

```text
APP (Keystore + FLAG_SECURE)
   │ HTTPS + Bearer
   v
Server (loopback atrás de reverse proxy/túnel)
   │ callback HTTP loopback
   v
MediaMTX (RTSP em claro)
   │
   v
Origens RTSP
```

O APP não confia em dados locais para autorização. O Gateway consulta o Server a
cada nova autenticação RTSP.

## 3. Controles implementados

### Credenciais

- Senha da conta validada com Argon2id; nunca armazenada ou registrada.
- Access token de 32 bytes; somente SHA-256 no SQLite.
- Refresh token de uso único, rotação imediata, validade de 30 dias.
- Credencial RTSP separada, usuário `dev#<id>`, senha aleatória de 24 bytes,
  somente hash no banco.
- Token de API não é aceito como senha RTSP, sessão Web, conta ou Control API.
- Credencial RTSP não é aceita como token de API.
- A senha da conta não é aceita para autenticar o namespace `dev#`.

### Transporte

- APP: `HttpsURLConnection` com trust manager e hostname verifier padrão.
- Sem `TrustManager` permissivo, sem bypass de hostname, sem fallback para HTTP.
- Redirecionamentos recusados; `https` verificado antes da conexão.
- Server: registro/renovação/tokens recusados em texto claro fora do loopback e
  sem `X-Forwarded-Proto: https` de proxy confiável.
- Callback interno: somente loopback direto; rejeita `Forwarded`,
  `X-Forwarded-For`, `X-Forwarded-Proto` e `X-Real-IP`. O reverse proxy também deve negar
  `/internal/`.
- RTSP continua em claro por limitação do protocolo/MediaMTX; usar LAN/VPN.

### Autorização RTSP

O callback valida:

1. prefixo reservado `dev#`, impossível em usuário de conta;
2. hash da senha RTSP;
3. dispositivo não revogado;
4. validade da credencial;
5. usuário existente e ativo;
6. câmera ativa;
7. permissão atual (administrador tem acesso implícito);
8. caminho exato e ação `read`.

Qualquer falha gera `401`. `publish` e outras ações são negadas.

### Revogação

- Dispositivo: `revoked_at`, novas autenticações bloqueadas e `kick` do usuário
  RTSP do dispositivo em `rtspconns`, `rtspsessions`, `hlssessions` e
  `webrtcsessions`.
- Usuário desativado/excluído: todos os dispositivos revogados e sessões
  encerradas.
- Permissão removida ou câmera desativada: `kick` do dispositivo apenas no
  caminho afetado; demais players continuam.
- A revogação de sessão em andamento depende do Control API; indisponibilidade
  pode deixar a sessão até a expiração. Não há garantia além do comportamento
  comprovado da versão 1.21.4.

### Sincronização

- Catálogo autorizado com TTL deslizante.
- Remoção/desativação no servidor encerra a reprodução afetada e limpa a
  seleção.
- Falha transitória não apaga o catálogo nem interrompe a sessão RTSP.
- Dados em cache não autorizam nada no Gateway.

### Armazenamento Android

- Sessão gerenciada e catálogo em AES-GCM com chave do Android Keystore,
  aliases separados do Standalone.
- AAD vincula catálogo ao servidor e ao dispositivo.
- Nenhuma senha de conta persistida.
- Nenhum thumbnail, frame ou screenshot de câmera.
- `FLAG_SECURE` em conexão, reprodução individual, grade e edição de credenciais.
- Banco Standalone, SharedPreferences e Keystore existentes preservados.

### Servidor

- Tokens e senhas nunca aparecem em logs de requisição.
- Catálogo não expõe origem, userinfo, credencial upstream, chave-mestra ou
  configuração do MediaMTX.
- Tela administrativa não exibe tokens.
- Rate limiting no registro, renovação e autenticação RTSP.
- Limite de 12 dispositivos ativos por usuário.
- Identificador próprio do CamDeck; sem IMEI, MAC, serial ou advertising ID.

## 4. Evidências executadas

- Testes Go de registro, senha inválida, catálogo, rotação, expiração,
  revogação isolada, desativação de usuário, permissões, câmera desativada,
  separação de credenciais e transporte.
- `go test -race ./...` e `go vet ./...` aprovados.
- 55 testes JVM Android aprovados.
- Rejeição de certificado autoassinado em dispositivo real.
- Conexão gerenciada, catálogo, reprodução individual e grade de 2 câmeras
  validadas com servidor isolado e CA de teste em build de instrumentação.
- Remoção de permissão encerrou uma câmera da grade e preservou a outra.
- Revogação de dispositivo encerrou a grade e restaurou a tela de conexão.
- Reinício do APP manteve a sessão sem reutilizar a senha da conta.
- Desconexão apagou os dados gerenciados; banco Standalone permaneceu intacto.
- `screencap` do dispositivo retornou arquivo vazio nas telas protegidas.
- Inspeção do diretório privado do APP não encontrou a senha da conta em texto
  claro.

## 5. Riscos residuais

- reverse proxy, DNS, firewall e certificado real não foram configurados; a conexão do
  APK release ao servidor real ainda não foi homologada.
- RTSP em texto claro pode expor a credencial do dispositivo na rede.
- Comprometimento do SO/root/firmware invalida `FLAG_SECURE` e o Keystore.
- Control API indisponível impede `kick` imediato.
- Refresh token perdido exige nova conexão. A rotação de uso único não tem
  janela de replay; uma resposta perdida após a rotação força reconexão.
- Se o Control API estiver indisponível na revogação, a sessão RTSP já aberta
  pode permanecer até a validade da credencial ou o reinício do MediaMTX.
- Sem MFA, recuperação de senha, auditoria imutável ou teste de intrusão.
- Sem validação com câmeras reais no modo gerenciado.
- Sem soak prolongado da grade gerenciada.

## 6. Recomendações para a próxima atividade

1. Configurar reverse proxy com certificado válido e publicar somente HTTPS.
2. Restringir 8080/8888/8889/9997 ao loopback/proxy e 8554 à LAN/VPN.
3. Homologar registro, renovação, catálogo, RTSP, revogação e reconexão pela
   rede real com câmeras sintéticas.
4. Revalidar revogação de sessão RTSP com o MediaMTX real e o Control API.
5. Executar soak moderado da grade gerenciada, sem repetir benchmarks longos.
6. Revisar logs e tráfego em busca de segredos antes de disponibilizar a Alpha.

# LiveDock Server e MediaMTX — instalação, atualização e rollback

A versão em inglês está em [INSTALLATION.md](INSTALLATION.md).

Para um host nativo limpo, consulte o
[guia do bootstrap livedock-install](NATIVE-BOOTSTRAP.pt-BR.md).

Este guia cobre a instalação coordenada do LiveDock Server, watchdog e
MediaMTX 1.21.4. A instalação nativa não exige Go, Python, Gradle, Git,
compilador, Docker nem acesso a um repositório no host de destino.

`livedock-dev` e `livedock` são exemplos de nomes de ambiente. O ambiente de
produção ainda **não foi implantado** e não deve ser criado por este guia sem
uma fase aprovada. Consulte
[ENVIRONMENTS.md](../development/ENVIRONMENTS.md) para separação de dados,
credenciais, atualizações e rollback.

O bundle é específico de arquitetura. Use AMD64 em hosts x86-64 e ARM64 em
hosts aarch64. Não misture os binários.

## 1. Requisitos

Instalação nativa:

- Linux AMD64 ou ARM64 com systemd;
- acesso root;
- Bash, GNU coreutils, diffutils, findutils, grep/sed/awk, OpenSSL, systemd e
  suas ferramentas de unidades transitórias e tmpfiles, logrotate, utilitários
  de contas (`getent`, `useradd`, `usermod`, `groupadd`), util-linux (`flock`,
  `runuser`), curl e iproute2 (`ss`);
- portas `8554/tcp` (RTSP) e `8189/udp` (ICE) livres na LAN/VPN;
- `8080/tcp`, `8888/tcp`, `8889/tcp` e `9997/tcp` em loopback;
- túnel SSH em loopback para administração local ou proxy reverso HTTPS para
  acesso direto à Web e à API de dispositivos.

Docker Compose:

- Docker Engine com Compose v2 em Linux;
- suporte a `network_mode: host`;
- as mesmas portas e restrições de firewall.

Docker Desktop não oferece o comportamento de host networking necessário para
ICE/WebRTC. Use a instalação nativa ou um host Linux.

## 2. Artefatos e integridade

O bundle contém:

```text
BUNDLE_ARCH
BUNDLE_VERSION
NATIVE.json
SHA256SUMS
SBOM.cdx.json
bin/livedock-server
bin/mediamtx
bin/livedock-verify-release
bin/livedock-admin
bin/livedock-watchdog
units/
rotate/
licenses/
native.sh
install-release.sh
update-release.sh
rollback-release.sh
uninstall-release.sh
release-verify.sh
migrate-legacy.sh
compose.yml
init-compose.sh
mediamtx.yml
server.env.example
Dockerfile
.dockerignore
README.md
RELEASE-NOTES.md
trust/
```

O conjunto de release, distribuído fora do Git, contém ainda
`release-manifest.json`, `release-manifest.json.ed25519.sig`, `SHA256SUMS`, a
chave pública/pin do Server, o certificado Android e os artefatos listados no
manifesto. O inventário nativo registra versão, commit, arquitetura, Server,
watchdog, MediaMTX, schema 9, tamanho e SHA-256 de cada integrante. Não execute
scripts ou binários de um pacote recebido antes da validação, nem para imprimir
a versão.

### 2.1 Autenticidade e trust store

Obtenha o bootstrap revisado por canal independente: o wrapper, seu
`release-verify.sh` e o verificador nativo. Mantenha-os em caminho protegido
por root. Obtenha a chave pública, ID, pin e lista atual de revogações por
canal independente do pacote. Forneça a lista mesmo quando vazia. O instalador
não tem modo sem assinatura.

O par de chaves oficial do Server existe; a chave pública e o pin do fingerprint
estão registrados em `deploy/trust/`. A chave privada permanece offline e
criptografada. Ainda não há release oficial assinada do Server, então instalação oficial
não assinada falha fechada. Consulte
[SERVER-ARTIFACT-AUTHENTICITY.md](../development/SERVER-ARTIFACT-AUTHENTICITY.md).
Não trate SHA-256 isolado como prova de autenticidade.

Layout do release set:

```text
release-set/
├── release-manifest.json
├── release-manifest.json.ed25519.sig
├── SHA256SUMS
├── trust/
│   ├── server-release-key.sha256
│   ├── revoked-keys.txt
│   ├── android-release-cert.sha256
│   └── server-release-keys/<key-id>.pub
├── server/
│   ├── livedock-bundle-amd64-<versão>.tar.gz
│   ├── livedock-bundle-arm64-<versão>.tar.gz
│   └── NATIVE-amd64.json / NATIVE-arm64.json
├── android/
├── docker/
├── build-policy/
└── homologation/<versão>.json
```

## 3. Instalação nativa limpa

Primeira instalação verificada. A chave pública, o key id e o fingerprint devem
vir de um canal independente do release set; o verifier também não pode estar
dentro do conjunto:

```bash
sudo /trusted/install-release.sh /caminho/do/release-set \
  --verifier /trusted/livedock-verify-release-linux-amd64 \
  --trusted-key /trusted/livedock-server-release-2026.pub \
  --key-id livedock-server-release-2026 \
  --key-pin /trusted/livedock-server-release-2026.sha256 \
  --revoked-keys-file /trusted/revoked-keys.txt
```

O bootstrap seleciona a arquitetura, exige estado `homologated-artifact` ou
posterior e verifica assinatura, chave, pin, revogações, tamanhos e hashes da
cópia em staging protegido. A extração só aceita os integrantes declarados.
O caminho nativo não instala Android nem Docker. Revise a identidade exibida
e digite `YES` para prosseguir.

O instalador:

- cria `livedock`, `livedock-watchdog` e `mediamtx`, sem shell ou privilégios
  administrativos, e separa o acesso de leitura do SQLite via `livedock-db`;
- instala os binários em `/opt/livedock/releases/<versão>` e mantém o link
  `/opt/livedock/current`;
- instala `/etc/livedock/server.env` e `/etc/livedock/master.key`;
- instala `/etc/mediamtx/mediamtx.yml` somente se ainda não existir;
- cria `/var/lib/livedock` (`livedock:livedock-db 2750`), `/etc/livedock`
  (`root:livedock 0750`), `/etc/mediamtx` (`root:mediamtx 0750`) e os diretórios
  de log;
- instala unidades, drop-ins, tmpfiles e perfis logrotate;
- inicia Server, apply path e watchdog antes de autorizar o MediaMTX;
- não modifica firewall, DNS, VPN, proxy reverso, Frigate ou go2rtc.

A mesma release assinada pode ser reinstalada sem sobrescrever configuração,
dados ou contenção. Uma instalação nova gera chave-mestra e segredo da Control
API sem imprimi-los. Layouts desconhecidos e slots divergentes são recusados.

### 3.1 Configuração do MediaMTX

O template do bundle usa:

```yaml
rtspAddress: :8554
rtspTransports: [tcp]
hlsAddress: 127.0.0.1:8888
webrtcAddress: 127.0.0.1:8889
webrtcLocalUDPAddress: :8189
webrtcIPsFromInterfaces: true
apiAddress: 127.0.0.1:9997
authMethod: http
authHTTPAddress: http://127.0.0.1:8080/internal/mediamtx/auth
paths: {}
```

RTSP e ICE ficam acessíveis na LAN/VPN para o APP e para a mídia WebRTC. HLS,
sinalização WHEP e Control API ficam em loopback e são consumidos pelo Server.
O firewall deve restringir `8554/tcp` e `8189/udp` às redes autorizadas.

Se os clientes não alcançarem os endereços descobertos automaticamente,
configure `webrtcAdditionalHosts` com o endereço da LAN/VPN. Não publique
`9997`, `8888`, `8889` ou `8080` diretamente.

Valide depois de qualquer edição:

```bash
sudo /opt/mediamtx/mediamtx --validate-conf=/etc/mediamtx/mediamtx.yml
sudo systemctl restart mediamtx
sudo systemctl status mediamtx
```

O Control API é loopback e autenticado pelo Server. Com `authMethod: http`, uma
indisponibilidade do Server bloqueia novas autenticações; isso é intencional.

### 3.2 Configuração do Server

Edite `/etc/livedock/server.env` (modo `0600`):

```bash
LIVEDOCK_LISTEN=127.0.0.1:8080
LIVEDOCK_DB=/var/lib/livedock/livedock.db
LIVEDOCK_UPDATES_DIR=/var/lib/livedock/updates
LIVEDOCK_ANDROID_PACKAGE=app.livedock.android
LIVEDOCK_UPDATE_MAX_BYTES=134217728
LIVEDOCK_UPDATES_MAX_TOTAL_BYTES=2147483648
LIVEDOCK_UPDATE_CONCURRENCY=2
LIVEDOCK_MASTER_KEY=/etc/livedock/master.key
LIVEDOCK_SECURE_COOKIES=true
LIVEDOCK_PUBLIC_RTSP_BASE=rtsp://gateway.example:8554
LIVEDOCK_MEDIAMTX_API=http://127.0.0.1:9997
LIVEDOCK_MEDIAMTX_USER=livedock-server
LIVEDOCK_MEDIAMTX_PASSWORD=<gerado-pelo-instalador>
LIVEDOCK_MEDIAMTX_HLS=http://127.0.0.1:8888
LIVEDOCK_MEDIAMTX_WHEP=http://127.0.0.1:8889
LIVEDOCK_TRUSTED_PROXIES=
LIVEDOCK_ORIGIN_ALLOWED_CIDRS=
LIVEDOCK_ORIGIN_DENIED_CIDRS=
```

- `LIVEDOCK_PUBLIC_RTSP_BASE` é o endereço RTSP que o APP gerenciado consegue
  alcançar. Não contém credenciais.
- `LIVEDOCK_TRUSTED_PROXIES` contém somente o CIDR do proxy reverso. Vazio por
  padrão.
- `LIVEDOCK_ORIGIN_ALLOWED_CIDRS` é uma exceção explícita para origens
  loopback/link-local. Em produção, mantenha vazio. Redes privadas RFC1918 de
  câmeras são aceitas sem exceção.
- `LIVEDOCK_ORIGIN_DENIED_CIDRS` é uma negação explícita, avaliada antes da
  allowlist. Use para impedir que câmeras alcancem redes de gerência.
- `LIVEDOCK_SECURE_COOKIES=true` é destinado a HTTPS. Na homologação Alpha.3F,
  o Chromium aceitou o cookie `Secure` no túnel SSH local por loopback; outros
  navegadores não foram testados. Para uso geral, use HTTPS.

Depois:

```bash
sudo systemctl restart livedock-server
sudo systemctl status livedock-server
sudo journalctl -u livedock-server -n 50 --no-pager
```

### 3.3 Migração de uma instalação de desenvolvimento anterior

Instalações feitas antes da Fase 07C usam `/opt/camdeck`, `/etc/camdeck`,
`/var/lib/camdeck`, a conta `camdeck` e `camdeck-server.service`. O bundle
LiveDock inclui uma migração controlada:

```bash
sudo ./migrate-legacy.sh migrate
```

O procedimento para o serviço antigo, grava um checkpoint completo em
`/var/backups/livedock/camdeck-migration.XXXXXXXX`, copia o estado e a
configuração, renomeia o banco, reescreve os caminhos gerenciados de
`camdeck-<id>` para `livedock-<id>`, verifica a integridade do SQLite, descriptografa
todas as credenciais RTSP armazenadas e só então inicia o novo serviço. Os
arquivos antigos permanecem para rollback.

Rollback:

```bash
sudo ./migrate-legacy.sh rollback camdeck-migration.XXXXXXXX
```

Não faça uma migração destrutiva nem copie apenas o banco: a chave-mestra e o
banco devem ser preservados juntos. Detalhes e limitações estão em
[deploy/README.md](../../deploy/README.md).

### Watchdog operacional

O pacote coordenado instala watchdog, apply path, helper de parada root e
guard de boot. O instalador avulso é restrito ao desenvolvimento legado.
Uma contenção confirmada bloqueia o MediaMTX inclusive após atualização ou
reboot. Consulte o [runbook do watchdog](../administration/MEDIA-WATCHDOG.pt-BR.md).

## 4. Primeiro acesso

Em uma instalação sem administrador, o Server cria
`/var/lib/livedock/setup-token`:

```bash
sudo cat /var/lib/livedock/setup-token
```

Publique o painel por HTTPS no proxy reverso, ou use um túnel SSH:

```bash
ssh -L 8080:127.0.0.1:8080 usuario@servidor
```

Abra `http://127.0.0.1:8080/setup` e crie o primeiro administrador. O token é
consumido e o arquivo é removido. Não existe senha padrão.

## 5. Portas e firewall

| Porta | Serviço | Exposição |
|---:|---|---|
| `443/tcp` | HTTPS do proxy reverso | LAN/VPN, conforme política |
| `8080/tcp` | LiveDock Server | loopback; somente proxy/túnel |
| `8554/tcp` | RTSP do MediaMTX | LAN/VPN autorizada |
| `8888/tcp` | HLS do MediaMTX | loopback; via Server |
| `8889/tcp` | WHEP do MediaMTX | loopback; via Server |
| `8189/udp` | ICE/WebRTC | LAN/VPN autorizada |
| `9997/tcp` | Control API | loopback; somente Server |

RTSP é texto claro. Use LAN confiável ou VPN e não publique `8554` na internet.
HLS/WHEP devem ser publicados por HTTPS. O proxy HTTP não encaminha a mídia ICE.

## 6. Logs e retenção

O Server grava `/var/log/livedock/livedock-server.log` com modo `0600`. O MediaMTX
grava `/var/log/mediamtx/mediamtx.log` com modo `0640` e grupo `mediamtx`. O
usuário `livedock` participa do grupo `mediamtx` somente para leitura do log do
gateway.

Os perfis em `/etc/logrotate.d/livedock` e `/etc/logrotate.d/mediamtx` usam
rotação diária, `maxsize 10M`, sete arquivos, compressão e `copytruncate`. A
rotação não interrompe a escrita dos serviços.

A página `/logs` é restrita a administradores, lê apenas os arquivos dedicados,
aplica limites de leitura e remove userinfo, query strings, tokens e segredos
antes de renderizar.

## 7. Backup

Use `sudo livedock-backup create` e `sudo livedock-backup verify CHECKPOINT`.
O fluxo para os serviços, consolida SQLite e preserva banco, chave, APKs,
configuração e estado do watchdog juntos. Veja o
[runbook de operação nativa](../administration/NATIVE-LIFECYCLE.pt-BR.md).

O banco e a chave-mestra são igualmente necessários. Sem a chave, as origens
cifradas não são recuperáveis. O backup é tão sensível quanto o original.

O diretório `updates/` contém APKs disponibilizados pelo administrador e nunca
contém a chave de assinatura Android. O Server verifica estrutura, metadados
declarados no manifesto e SHA-256; ele não valida a assinatura nem certifica a
origem do APK. Disponibilize somente arquivos de origem confiável.
`LIVEDOCK_ANDROID_PACKAGE` seleciona o package aceito (padrão
`app.livedock.android`) e `LIVEDOCK_UPDATES_MAX_TOTAL_BYTES` limita o
armazenamento agregado.

Faça o backup do banco e de `updates/` juntos. Após uma restauração, o Server
recalcula o SHA-256 e confere nome, tamanho, estrutura e metadados antes de
publicar ou servir um APK; arquivos ausentes ou divergentes ficam indisponíveis
e bloqueiam a publicação, em vez de serem servidos. O instalador Android, não o
Server, faz a validação definitiva da assinatura.

## 8. Atualização e rollback

`/healthz` verifica o processo HTTP e a conexão SQLite, não o Gateway nem a
entrega de vídeo. Confira **Gateway** como administrador após instalação ou
reinício. Uma falha isolada da Control API não é motivo para reiniciar um
Server saudável. Se não for aceitável aguardar o encerramento seletivo, siga
o [procedimento de interrupção emergencial](../administration/EMERGENCY-MEDIA-STOP.pt-BR.md).

```bash
sudo livedock-update check /caminho/do/release-set
sudo livedock-update install /caminho/do/release-set
sudo livedock-update rollback
sudo livedock-update rollback <versão>
```

A atualização confia somente em `/etc/livedock/trust/`, cria checkpoint antes
da ativação e só aceita schema 9 em instalações existentes. Rollback reverte
binários e unidades compatíveis, nunca o banco. Para falha de implantação,
restauração, retenção e limpeza, consulte o
[runbook de operação nativa](../administration/NATIVE-LIFECYCLE.pt-BR.md).

## 9. Desinstalação

```bash
sudo /opt/livedock/current/uninstall-release.sh
```

Para e desabilita os serviços, preservando configuração, banco, releases,
logs, checkpoints e contenção. Não remove dados.

## 10. Docker Compose

O perfil Compose é uma alternativa oficial em Linux, com host networking,
containers read-only, `cap_drop: [ALL]`, `no-new-privileges`, limites de
processos/memória e healthchecks.

```bash
sudo ./init-compose.sh /absolute/new/state-directory
# Edite /absolute/new/state-directory/server.env antes de iniciar.
export LIVEDOCK_STATE=/absolute/new/state-directory
export LIVEDOCK_ARCH="$(cat BUNDLE_ARCH)"
export LIVEDOCK_BUNDLE="$(cat BUNDLE_VERSION)"
docker compose -f compose.yml up -d --build --wait
```

O diretório de estado contém banco, chave-mestra, `server.env`, configuração do
MediaMTX e logs. Faça backup do diretório inteiro junto. O perfil não publica
portas de container; a exposição é a mesma da instalação nativa e depende do
firewall do host.

Atualização: substitua o bundle, mantenha `LIVEDOCK_STATE`, ajuste
`LIVEDOCK_BUNDLE` e execute `docker compose up -d --build --wait`. Rollback:
volte `LIVEDOCK_BUNDLE` para a versão anterior e recrie a stack após backup.
Rotacione os logs do host com o `logrotate.conf` gerado; o modo `copytruncate`
mantém a escrita dos containers.

## 11. Diagnóstico

```bash
systemctl status livedock-server mediamtx
journalctl -u livedock-server -n 100 --no-pager
journalctl -u mediamtx -n 100 --no-pager
sudo tail -n 100 /var/log/livedock/livedock-server.log
sudo tail -n 100 /var/log/mediamtx/mediamtx.log
sudo ss -lntup | grep -E ':(8080|8554|8888|8889|9997|8189)'
```

Recuperação local do administrador (interativa, sem expor a senha em argumentos,
logs ou histórico):

```bash
sudo systemctl stop livedock-server
sudo /opt/livedock/current/bin/livedock-admin \
  -db /var/lib/livedock/livedock.db -username <admin> -verify
sudo /opt/livedock/current/bin/livedock-admin \
  -db /var/lib/livedock/livedock.db -username <admin> -reset
sudo systemctl start livedock-server
```

`-verify` imprime apenas `PASSWORD_MATCH=yes|no`. `-reset` exige digitar
`RESET`, lê a nova senha duas vezes sem eco e revoga as sessões web na mesma
transação. Não há reset automático nem endpoint web. A ferramenta não altera
câmeras, dispositivos ou permissões.

Falhas comuns:

- `origin address is blocked`: adicione a CIDR explícita somente se a origem for
  loopback/link-local; redes privadas de câmeras já são aceitas.
- `gateway reconciliation failed: HTTP 401`: o MediaMTX ainda não iniciou ou o
  segredo interno não coincide. O Server repete a reconciliação; confira
  `LIVEDOCK_MEDIAMTX_PASSWORD` e os logs de ambos.
- WebRTC sem mídia: confirme `8189/udp` na LAN/VPN e
  `webrtcAdditionalHosts`/`webrtcIPsFromInterfaces`.
- HLS 502: confirme a origem RTSP, a autenticação do caminho e
  `/var/log/mediamtx/mediamtx.log`.

## 12. Limitações da Beta

- RTSP permanece em texto claro.
- O APK oficial `0.1.0-beta.2` (versionCode 5) está assinado e publicado.
  Artefatos Alpha preservados mantêm suas assinaturas históricas.
- A identidade Android definitiva existe; a chave pública e o pin Ed25519 do
  Server estão registrados, e a chave privada permanece offline e criptografada.
- Instalação física, checagens de saúde dos serviços e aceitação física do
  Android são validadas na primeira instalação em produção.
- Safari/HLS nativo, 12 streams simultâneos e capacidade de produção não foram
  homologados nesta fase.
- O Compose exige Linux; Docker Desktop não é equivalente.
- O MediaMTX 1.21.4 contém o aviso GO-2026-6278 em `gorilla/websocket`. O
  LiveDock aceita somente origens `rtsp://` e não configura `rtsp+ws`; consulte o
  relatório da Fase 07A para a análise de alcançabilidade e o risco residual.
- A revogação de mídia usa o Control API. Há retry rápido por dois minutos e
  auditoria de sessões a cada 30 s; após a recuperação da API, o residual é de
  até 30 s. Se a API nunca voltar, a contenção exige reiniciar o MediaMTX ou
  bloquear a mídia na rede.

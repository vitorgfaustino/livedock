# Instalação do LiveDock MediaMTX Gateway

Este guia instala o MediaMTX **1.21.4** como gateway de vídeo nativo em Linux,
preferencialmente Debian 13, com systemd. O APP continua usando RTSP; HLS e
WebRTC são destinados a navegadores. Não há transcodificação, gravação, mosaico
ou servidor de streaming próprio.

> A instalação nativa foi executada em Ubuntu 26.10 (container, systemd 261, AMD64)
> na validação de implantação da Fase 03. A Fase 07A executou o bundle oficial
> em Debian 13 AMD64 isolado, com systemd, logrotate, RTSP/HLS, revogação e
> soak. O ambiente de teste funcional anterior usou o binário oficial no macOS
> e os mesmos parâmetros de configuração.

## 1. Versão e integridade

| Item | Valor |
|---|---|
| Versão | **1.21.4** (fixa; não usar `latest`) |
| Licença | MIT |
| Release oficial | https://github.com/bluenviron/mediamtx/releases/tag/v1.21.4 |
| Linux AMD64 SHA-256 | `be0c05d9c8af8338116977e7f1c3fcb409fbf882075e5ab075cf8baad76a59d2` |
| Linux ARM64 SHA-256 | `47784081da54c0608ea4dc359f5cfb19880209434769c532b3ed3a67ea99c29d` |
| Configuração de referência | https://github.com/bluenviron/mediamtx/blob/v1.21.4/mediamtx.yml |

O `gateway/scripts/install.sh` baixa o arquivo oficial por HTTPS, compara o
SHA-256 com o valor fixo acima e só instala depois da verificação. O binário
não é versionado no Git.

A implantação Linux da Fase 03 executou esse instalador em Ubuntu 26.10 (container,
systemd 261, AMD64). O arquivo oficial foi conferido contra o SHA-256 AMD64 e
o binário instalado se identificou como `v1.21.4`. Debian 13 permanece a
recomendação, mas ainda não foi executado.

## 2. Requisitos

- Linux AMD64 ou ARM64 com systemd;
- acesso root/sudo;
- `curl`, `tar`, `sha256sum`, `systemctl` e `install`;
- portas livres: `8554/tcp`, `8888/tcp`, `8889/tcp` e `8189/udp` (valores de
  referência);
- rede confiável ou VPN. Não exponha RTSP diretamente à internet.

Recomendação inicial, não homologada: Debian 13, container não privilegiado, 2 vCPUs,
2 GB de RAM, 8 GB de disco, sem GPU e sem transcodificação. A largura de banda
de saída cresce com o número de espectadores e não deve ser dimensionada apenas
pela quantidade de câmeras cadastradas.

## 3. Instalação nativa

A partir do checkout do monorepo, em um host Linux:

```bash
sudo ./gateway/scripts/install.sh
```

O script:

1. cria o usuário/grupo de serviço `mediamtx`;
2. cria `/opt/mediamtx` e `/etc/mediamtx` com permissões restritas;
3. baixa e verifica o binário oficial da versão fixa;
4. instala `/opt/mediamtx/mediamtx` e a licença;
5. instala `/etc/mediamtx/mediamtx.yml` **somente se ainda não existir**;
6. instala `/etc/systemd/system/mediamtx.service` e
   `/etc/logrotate.d/mediamtx`;
7. cria `/etc/mediamtx/mediamtx.env` com modo `0600` para uma eventual
   `MTX_CONFKEY`;
8. habilita o serviço, mas **não o inicia** por padrão.

O script preserva uma configuração existente. Ele não imprime credenciais.
O unit fixa `StateDirectoryMode=0700` e `RuntimeDirectoryMode=0700`; sem essas
diretivas, o systemd pode criar `/var/lib/mediamtx` e `/run/mediamtx` com modo
`0755`, contrariando o modelo de permissões restritas.

### Configuração inicial

```bash
sudo editor /etc/mediamtx/mediamtx.yml
```

Substitua todos os placeholders:

- usuários e hashes de senha;
- URLs RTSP das origens e suas credenciais;
- nomes de caminhos;
- endereços/origens permitidos de HLS e WebRTC;
- `webrtcAdditionalHosts`, se os IPs descobertos automaticamente não forem
  alcançáveis pelos clientes.

Não use as senhas de exemplo. Gere hashes com o método suportado:

```bash
printf '%s' 'sua-senha-forte' | openssl dgst -binary -sha256 | openssl base64
# Prefixe o resultado com sha256:
```

O MediaMTX também suporta Argon2id com o prefixo `argon2:`. Na implantação
Linux, o hash foi gerado fora da configuração e validado pelo binário 1.21.4
com `m=19456,t=2,p=1` (mínimo recomendado pelo OWASP para Argon2id). Esse custo
de memória é adequado a hosts pequenos; aumente `m` em host com mais RAM e
valide novamente. O [guia de configuração](CONFIGURATION.md) detalha os campos.

Permissões esperadas:

```bash
sudo chown root:mediamtx /etc/mediamtx/mediamtx.yml
sudo chmod 0640 /etc/mediamtx/mediamtx.yml
sudo chown root:root /etc/mediamtx/mediamtx.env
sudo chmod 0600 /etc/mediamtx/mediamtx.env
```

O arquivo de configuração contém as credenciais upstream em formato
recuperável pelo serviço. Proteja-o no host. A criptografia opcional da
configuração com `MTX_CONFKEY` está documentada em
[SECURITY.md](SECURITY.md), mas não substitui o controle de acesso ao host.

### Validar e iniciar

```bash
sudo /opt/mediamtx/mediamtx --validate-conf=/etc/mediamtx/mediamtx.yml
sudo systemctl enable --now mediamtx.service
sudo systemctl status mediamtx.service
```

Também é possível instalar e iniciar em uma etapa:

```bash
sudo ./gateway/scripts/install.sh --start
```

Use `--start` apenas depois de editar a configuração. O próprio unit executa
`--validate-conf` antes de iniciar.

## 4. Portas e rede

| Porta | Serviço | Exposição recomendada |
|---:|---|---|
| `8554/tcp` | RTSP/TCP para o LiveDock APP | LAN confiável ou VPN |
| `8888/tcp` | HLS | HTTPS no proxy reverso ou VPN |
| `8889/tcp` | Sinalização WebRTC/WHEP | HTTPS no proxy reverso ou VPN |
| `8189/udp` | ICE/WebRTC | LAN/VPN; não é encaminhada por proxy HTTP |

Na primeira implantação Linux, apenas `8554/tcp` ficou acessível na LAN/VPN.
HLS (`8888/tcp`), sinalização WebRTC (`8889/tcp`) e ICE (`8189/udp`) ficaram em
`127.0.0.1`, porque HTTPS, reverse proxy e homologação WebRTC ainda não foram
definidos. O firewall não foi alterado.

A configuração de referência desabilita Control API, métricas, pprof, RTMP, SRT,
MoQ, playback e gravação. Na Fase 04 o Control API foi habilitado apenas em
`127.0.0.1:9997` para o LiveDock Server, junto com autenticação HTTP externa em
`http://127.0.0.1:8080/internal/mediamtx/auth`. O listener não é exposto à
LAN.

RTSP convencional não oferece confidencialidade. Use a VPN existente ou uma
rede confiável. Para HLS, publique por HTTPS. Para WebRTC, proteja a sinalização
HTTP com HTTPS; a mídia usa DTLS/SRTP, mas o listener UDP/ICE precisa ser
alcançável diretamente e não passa pelo proxy HTTP.

Não abra portas no firewall público. Restrinja a origem às redes LAN/VPN
autorizadas no firewall do host ou do segmento.

## 5. Operação

```bash
sudo systemctl start mediamtx
sudo systemctl stop mediamtx
sudo systemctl restart mediamtx
sudo systemctl status mediamtx
sudo journalctl -u mediamtx -f
sudo tail -f /var/log/mediamtx/mediamtx.log
```

Diagnóstico:

```bash
sudo ss -lntup | grep -E '8554|8888|8889|8189'
sudo /opt/mediamtx/mediamtx --validate-conf=/etc/mediamtx/mediamtx.yml
```

A validação de implantação usou uma origem H.264 sintética 1280x720 a 6 fps e
um usuário de teste com Argon2id. O leitor RTSP recebeu o fluxo e o LiveDock APP
abriu o caminho pelo gateway com decoder de hardware. A origem e o usuário de
teste foram removidos depois; nenhuma câmera real foi usada.

Teste RTSP com uma origem sintética e credenciais de teste, sem usar câmeras
reais:

```bash
ffmpeg -rtsp_transport tcp \
  -i 'rtsp://<usuario>:<senha>@<host-do-gateway>:8554/camera01' \
  -t 3 -f null -
```

## 6. Atualização e rollback

O instalador preserva a configuração existente, mas não faz backup automático
do binário anterior. Antes de atualizar:

```bash
sudo cp /opt/mediamtx/mediamtx /opt/mediamtx/mediamtx.previous
sudo cp /etc/mediamtx/mediamtx.yml /etc/mediamtx/mediamtx.yml.bak
```

Atualize o script para uma versão oficial verificada, revise a configuração
para os campos da nova versão e execute novamente:

```bash
sudo ./gateway/scripts/install.sh
sudo /opt/mediamtx/mediamtx --validate-conf=/etc/mediamtx/mediamtx.yml
sudo systemctl restart mediamtx
```

Rollback:

```bash
sudo systemctl stop mediamtx
sudo cp /opt/mediamtx/mediamtx.previous /opt/mediamtx/mediamtx
sudo cp /etc/mediamtx/mediamtx.yml.bak /etc/mediamtx/mediamtx.yml
sudo systemctl start mediamtx
```

Não use `latest`. Não substitua o binário por um artefato sem SHA-256
verificado.

## 7. Remoção

```bash
sudo ./gateway/scripts/uninstall.sh          # preserva /etc/mediamtx
sudo ./gateway/scripts/uninstall.sh --purge  # remove configuração e usuário
```

O `--purge` remove `/etc/mediamtx` e `/var/lib/mediamtx`. Como gravação está
desativada, não há dados de gravação a preservar nesta fase.

## 8. Docker Compose opcional

A instalação nativa é o caminho preferencial para desenvolvimento e homologação. O perfil opcional
`gateway/docker-compose.example.yml` usa a imagem oficial
`bluenviron/mediamtx:1.21.4`, sem construir imagem própria, com rede do host e
configuração somente leitura. O perfil all-in-one Server + MediaMTX da Alpha
está em [docs/server/INSTALLATION.md](../server/INSTALLATION.md) e em
`deploy/compose.yml`; ele é validado em Linux e não substitui esta instalação
nativa do gateway.

```bash
cp gateway/config/mediamtx.example.yml gateway/config/mediamtx.local.yml
chmod 0640 gateway/config/mediamtx.local.yml
# editar o arquivo local
docker compose -f gateway/docker-compose.example.yml up -d
```

O `network_mode: host` é necessário para WebRTC no Linux. No Docker Desktop, o
comportamento não é equivalente ao Linux; use a instalação nativa. O Compose foi
validado sintaticamente nesta fase, mas não foi o caminho homologado em execução.

## 9. Limitações desta entrega

- A instalação nativa foi executada em Ubuntu 26.10 na Fase 03 e em Debian 13
  AMD64 isolado na Fase 07A. A container histórica tinha 1 vCPU e 512 MiB de RAM,
  abaixo da recomendação; o consumo medido não representa dimensionamento de
  produção.
- HLS, sinalização WebRTC e ICE permaneceram no loopback nesta implantação;
  HTTPS e reverse proxy ainda não foram homologados.
- HLS e WebRTC usam HTTP sem TLS na configuração de teste; a referência exige
  HTTPS na publicação real.
- RTSP permanece em claro; use LAN/VPN.
- Não há câmeras reais, ONVIF, descoberta, gravação, transcodificação ou
  mosaicos.
- A integração com LiveDock Server e LiveDock Web pertence às fases seguintes.

## 10. Pendências para a implantação real

A aprovação da Fase 03 é com ressalvas. Antes de considerar a implantação
homologada:

- **validado:** Argon2id gerado fora da configuração e aceito pelo binário
  1.21.4 com `m=19456,t=2,p=1`; revisar o custo ao mudar de host;
- **validado no host de desenvolvimento:** configuração efetiva em
  `root:mediamtx 0640`, ambiente em `root:root 0600`, estado e runtime em
  `0700`; revalidar em produção;
- **pendente:** publicar HLS e sinalização WebRTC por HTTPS;
- **pendente:** restringir RTSP à LAN confiável ou à VPN no firewall aprovado;
- **pendente:** validar a recuperação do APP após interrupção upstream com
  câmera real;
- **pendente:** validar segmentos HLS e sinalização WebRTC através do proxy
  reverso, incluindo o transporte ICE;
- **validado na Fase 04:** Control API restrito a `127.0.0.1:9997` e
  autenticação HTTP externa no LiveDock Server;
- **validado na Fase 04:** revogação por `kick` de sessões RTSP existentes em
  mudanças de permissão.

O consumo observado em macOS ARM64 e na container de 1 vCPU/512 MiB não representa
dimensionamento definitivo de produção.

# Instalação nativa do LiveDock

[English](NATIVE-BOOTSTRAP.md)

O `livedock-install` instala Server, MediaMTX e Watchdog em um Debian ou
Ubuntu limpo com o gerenciador de sistema do systemd ativo. O bootstrap e os
bundles têm alvos Linux AMD64 e ARM64. Compilar ou testar com fixtures não
homologa hardware físico, outras distribuições ou LXC. Um LXC precisa suportar
o hardening e o isolamento das units existentes; uma amostra Ubuntu 26.10
AMD64 em LXC está registrada na homologação Alpha.3F, e outras configurações
de LXC continuam não validadas. Consulte os
[requisitos](../REQUIREMENTS.pt-BR.md) para as combinações testadas. A versão
`0.1.0-beta.1` está publicada no GitHub e este guia descreve a instalação a
partir dos artefatos públicos.

## Requisitos

- Acesso root, Linux AMD64 ou ARM64 e os utilitários de sistema do Debian
  ou Ubuntu. O host de destino dispensa Go, Java, Android SDK, Git, Docker
  e Node.js.
- Bash, coreutils, diffutils, findutils, awk, grep, sed, logrotate, OpenSSL,
  curl, iproute2, util-linux, passwd, libc-bin e systemd. Downloads por HTTPS
  também precisam do pacote `ca-certificates`.
- Espaço para o download quando usado, a cópia verificada, a release
  instalada e futuros backups. O bootstrap consulta o espaço antes do
  staging e verifica o tamanho real da cópia mais uma reserva de 32 MiB
  antes de ativar a release. Reserve espaço para SQLite, APKs, logs e
  checkpoints conforme o uso. Os mínimos de CPU e RAM do bootstrap ainda
  aguardam homologação.
- Uma conexão SSH confiável para administrar via túnel ou um proxy reverso
  HTTPS configurado. A política de firewall depende da instalação.

Em um host mínimo, revise o plano do gerenciador de pacotes antes de
confirmar a instalação das dependências ausentes:

```bash
sudo apt install bash coreutils diffutils findutils mawk grep sed logrotate \
  openssl curl iproute2 util-linux passwd libc-bin systemd ca-certificates
```

## Autenticar o bootstrap

Obtenha do distribuidor o **diretório do bootstrap da sua arquitetura**. Ele
contém a CLI, o wrapper nativo e sua biblioteca de verificação, o verificador
nativo, a chave pública, o fingerprint e a lista de revogação. Receba o
SHA-256 do arquivo `SHA256SUMS` por uma fonte separada e já autenticada,
por exemplo um comunicado assinado pelo mantenedor com uma chave que você
já confia. Confirme a arquitetura e a vigência da lista de revogação. Um
checksum publicado ao lado do pacote no mesmo canal sem autenticação não
estabelece confiança inicial.

Em um diretório privado sob seu controle, defina `BOOTSTRAP_SHA256` com esse
digest autenticado e execute:

```bash
cd /caminho/do/bootstrap-recebido
printf '%s  SHA256SUMS\n' "$BOOTSTRAP_SHA256" | sha256sum --check --strict &&
  sha256sum --check --strict SHA256SUMS
```

Prossiga após as duas verificações. Instale o diretório verificado em
`/usr/local/lib/livedock-bootstrap`, com pai protegido, arquivos de
propriedade do root e sem escrita por grupo ou outros. Crie o destino uma
vez e mantenha-o separado do conjunto de release:

```bash
sudo mkdir -m 0755 /usr/local/lib/livedock-bootstrap &&
  sudo cp -RP -- \
    livedock-install livedock-verify-release install-release.sh release-verify.sh trust SHA256SUMS \
    /usr/local/lib/livedock-bootstrap/
sudo chown -R root:root /usr/local/lib/livedock-bootstrap
sudo chmod -R go-w /usr/local/lib/livedock-bootstrap
```

Confirme o posicionamento protegido antes da primeira execução privilegiada.
Os dois comandos não devem imprimir nada:

```bash
sudo find /usr/local/lib/livedock-bootstrap -xdev \
  \( ! -user root -o -perm /022 \) -print
sudo find /usr/local/lib/livedock-bootstrap -xdev -type f ! -links 1 -print
```

O instalador repete as verificações de proprietário, permissões, arquivo
regular e hardlink único no executável, wrapper, verificador e âncoras de
confiança. O digest do `SHA256SUMS` recebido fora de banda continua sendo a
âncora de confiança inicial; essas verificações detectam uma cópia parcial ou
insegura, mas não a substituem.

O distribuidor prepara o bootstrap em um checkout revisado, com a versão
fixada do Go:

```bash
server/scripts/build.sh amd64 VERSAO
scripts/release/prepare-native-bootstrap.sh amd64 /caminho/do/novo-bootstrap
```

Use `arm64` para essa arquitetura. Verifique a proveniência da compilação e
autentique o digest impresso pelo canal independente. O script de preparo
gera apenas o diretório, sem assinar ou publicar.

## Checar, verificar e instalar

### Instalação a partir da release pública

Com o bootstrap provisionado e verificado, a instalação da Beta oficial usa a
release pública:

```bash
sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
sudo /usr/local/lib/livedock-bootstrap/livedock-install --release 0.1.0-beta.1
```

O instalador seleciona a tag exata, baixa o conjunto assinado e confere
assinatura Ed25519, Key ID, pin, revogações, hashes, inventário e arquitetura
antes de gravar qualquer arquivo. As referências de integridade do bootstrap e a
limitação de confiança inicial estão em
[Confiança e verificação](BOOTSTRAP-TRUST.md).

Opcionalmente, `--dry-run` mostra o plano sem instalar:

```bash
sudo /usr/local/lib/livedock-bootstrap/livedock-install --release 0.1.0-beta.1 --dry-run
```

### Instalação a partir de um conjunto offline

```bash
sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
sudo /usr/local/lib/livedock-bootstrap/livedock-install --local /caminho/do/release-set --dry-run
sudo /usr/local/lib/livedock-bootstrap/livedock-install --local /caminho/do/release-set
```

`--local` aceita um diretório de uma mídia offline. Prepare o conjunto
descompactado fora do diretório do bootstrap. O verificador exige pelo menos
`homologated-artifact` para um conjunto offline selecionado explicitamente,
inclusive para conjuntos experimentais assinados com confiança de teste
separada. Ele verifica assinatura Ed25519, Key ID, pin, revogações, SHA-256
e tamanho assinados, registro de homologação, arquitetura e inventário
nativo completo. Só então o instalador extrai os arquivos verificados
para staging privado.

`--check` consulta host, dependências, portas ocupadas e espaço sem ler um
release set ou acessar a rede. `--dry-run` também verifica a release
selecionada e mostra o plano. Ele usa staging temporário e o lock de
manutenção. Sem parâmetros, a CLI mostra a ajuda. `--version` mostra a
versão do bootstrap. Para instalar, confira a versão assinada e digite
`YES` para o instalador nativo provisionar e verificar os serviços.

### Releases por HTTPS

Após publicar uma versão autorizada, `--release VERSAO` seleciona a tag
exata pela API de releases do LiveDock no GitHub. Versões estáveis têm o
formato `X.Y.Z` e Betas têm `X.Y.Z-beta.N`. O download exige um manifesto
assinado `official-release` com versão, canal, tag e autorização
correspondentes, oriundo da `main` do repositório público. Um draft é
recusado mesmo quando a marca de prerelease está desativada. Uma Beta
oficial pode ter essa marca. A CLI sempre exige seleção explícita.

Para uma release privada no GitHub, acrescente `--private` e informe um
token fine-grained limitado a esse repositório, com acesso somente leitura
a `Contents` e a menor validade prática. Um token clássico mais amplo é
desnecessário. Um administrador também pode usar `--release VERSAO --mirror DIRETORIO_HTTPS --private`
com um diretório HTTPS controlado que já sirva a release selecionada.
Ele precisa fornecer manifesto, assinatura destacada, bundle da arquitetura
e registro de homologação com seus nomes de publicação. O inventário é
verificado dentro do bundle assinado e contra a entrada individual no manifesto.
A política de release oficial vale para ambos os transportes. Para fixtures
Alpha privadas, use `--local`.

O token é digitado no terminal sem eco e enviado apenas no cabeçalho de
autorização. Ele vai para a origem HTTPS selecionada; não reutilize um
token do GitHub em um espelho que você não controla. O espelho recusa
redirecionamentos. O download pelo GitHub pode seguir um redirecionamento
HTTPS para um host de artefatos do GitHub sem reenviar o token. O download
usa as CAs confiáveis do sistema e falha diante de certificado TLS,
assinatura, tamanho ou hash inválido. Variáveis de proxy são ignoradas;
use `--mirror` para uma origem HTTPS controlada alcançável pelo host.

## Primeiro administrador e câmera

1. Na sua estação, estabeleça um túnel SSH ligado apenas ao loopback.
   Verifique a chave do servidor SSH pelo canal de provisionamento confiável:

   ```bash
   ssh -o StrictHostKeyChecking=yes -o ExitOnForwardFailure=yes -N -L 127.0.0.1:8080:127.0.0.1:8080 user@server
   ```

   Substitua `user` e `server` pela conta administrativa e pelo host cuja
   chave você verificou.

2. Abra `http://127.0.0.1:8080/setup` em um navegador que aceite cookies
   Secure em loopback, como Chromium. Cada trecho HTTP fica em loopback
   e o SSH cifra o tráfego entre máquinas. Use o mesmo hostname na
   configuração e no login. Um IP da LAN ou VPN em URL HTTP fica fora
   desse fluxo.
3. Leia o token de configuração no host, em um terminal privilegiado e
   privado:

   ```bash
   sudo cat /var/lib/livedock/setup-token
   ```

   Digite o token no formulário com uma senha forte e exclusiva. O
   LiveDock invalida o token após a criação do primeiro administrador.
   Mantenha Secure Cookies e CSRF ativados.
4. Em **Câmeras**, cadastre uma origem autorizada usando os campos
   próprios para credenciais. Abra **Monitoramento**, selecione a câmera
   e confira a reprodução. Para Android Gerenciado, configure um endpoint
   HTTPS confiável e ajuste `LIVEDOCK_PUBLIC_RTSP_BASE` para o endereço
   RTSP acessível na LAN ou VPN.

O bootstrap recusa uma segunda instalação sobre um `/opt/livedock` existente.
O caminho de atualização nunca cria administrador, e o Server apaga o token
de configuração quando já existe usuário; reinstalar não recria o primeiro
administrador.

Para acesso por IP ou hostname sem túnel, siga o
[guia de proxy reverso HTTPS](../web/REVERSE-PROXY.md). Um proxy reverso
com certificado confiável para o cliente pode oferecer acesso por
endereço privado, inclusive em uma VPN. Restrinja o CIDR do proxy confiável,
preserve o Host externo e o esquema HTTPS e mantenha as verificações de TLS.
Uma VPN também pode transportar o túnel SSH.

| Porta | Finalidade e exposição |
| --- | --- |
| TCP 8080 | Web/API do Server e autorização de mídia interna, loopback |
| TCP 8888 | HLS consumido pelo Server, loopback |
| TCP 8889 | Sinalização WebRTC consumida pelo Server, loopback |
| TCP 9997 | Control API autenticada do MediaMTX, loopback |
| TCP 8554 | Distribuição RTSP, apenas LAN ou VPN confiável |
| UDP 8189 | Mídia WebRTC (ICE), apenas LAN ou VPN confiável |
| TCP 443 | Proxy reverso HTTPS opcional, conforme a política local |

O SSH usa a porta configurada no host. O instalador não modifica firewall,
DNS, VPN ou proxy reverso.

Confirme a exposição efetiva antes de criar um administrador:

```bash
sudo ss -ltnp | grep -E ':(8080|8888|8889|9997)[[:space:]]'
sudo ss -ltnup | grep -E ':(8554|8189)[[:space:]]'
```

O primeiro grupo deve mostrar `127.0.0.1`. O segundo pode mostrar o endereço
confiável da LAN ou VPN. Uma porta de loopback ligada a um endereço curinga é
um achado a resolver antes de continuar; não desative Secure Cookies nem CSRF
para compensar.

## Manutenção e diagnóstico

- Confira `systemctl status livedock-server mediamtx livedock-watchdog`
  e a saúde local em `http://127.0.0.1:8080/healthz`.
- Instalações coordenadas existentes usam `livedock-update check` e
  `livedock-update install` com um conjunto local. O bootstrap informa
  a versão instalada antes de tocar no estado do produto.
- Use `livedock-backup create` e `livedock-backup verify CHECKPOINT`. Em
  caso de journal de implantação, estado parcial ou retenção de
  restauração, siga o
  [runbook de manutenção nativa](../administration/NATIVE-LIFECYCLE.pt-BR.md).
- O rollback nativo usa a release assinada retida e preserva o banco.
  A primeira instalação ainda não tem release anterior. O
  `/opt/livedock/current/uninstall-release.sh` interrompe e desabilita
  as units coordenadas, preservando dados, configuração, backups e
  contenção.

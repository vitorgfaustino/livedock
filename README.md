# LiveDock

**Centralize. Distribua. Visualize.**
Suas câmeras. Seus dispositivos. Sua infraestrutura.

[![Licença](https://img.shields.io/badge/licen%C3%A7a-Apache--2.0-00CC66?style=flat-square)](LICENSE)
[![Versão](https://img.shields.io/badge/vers%C3%A3o-0.1.0--beta.2-2A3640?style=flat-square)](https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.2)
[![Servidor](https://img.shields.io/badge/servidor-Linux-2A3640?style=flat-square)](docs/server/NATIVE-BOOTSTRAP.pt-BR.md)
[![Clientes](https://img.shields.io/badge/clientes-Android%20%7C%20Web-22B8CF?style=flat-square)](docs/compatibility/DEVICES.md)

**Português** · [English](README.en.md)


O LiveDock reúne suas câmeras em um só lugar e entrega o vídeo aos dispositivos
que você já usa. Ele roda no seu próprio hardware, mantém as credenciais na sua
rede e não exige conta em nuvem, telemetria ou transcodificação no servidor.

**Versão atual: `0.1.0-beta.2`** — release Beta publicada em
[Releases](https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.2).

## O que você ganha

- **Um lugar para todas as fontes.** Câmeras IP, canais de NVR/DVR, Frigate,
  go2rtc e outros servidores RTSP são cadastrados uma vez e compartilhados com
  quem você autorizar.
- **Menos conexões nas câmeras.** Vários visualizadores do mesmo perfil usam uma
  única conexão de origem, em vez de uma conexão por tela.
- **Sem transcodificação.** O plano de vídeo encaminha os streams que as câmeras
  já produzem; o servidor não recodifica.
- **Seu hardware, suas regras.** Servidor, banco, credenciais e permissões ficam
  na sua infraestrutura.
- **Qualquer tela.** Android (12+) e navegadores modernos, com grades
  configuráveis, tela cheia, áudio e picture-in-picture.
- **Operação reversível.** Releases assinadas, checkpoints, atualização
  coordenada, rollback documentado e watchdog de mídia.

## Uma câmera, muitos visualizadores


*Sem LiveDock: quatro visualizadores, doze conexões diretas.*


*Com LiveDock: três conexões de origem compartilhadas por quatro visualizadores.*

| Exemplo com 3 câmeras e 4 visualizadores | Sem LiveDock | Com LiveDock |
|---|---:|---:|
| Conexões nas fontes | 12 | 3 |

É um exemplo teórico, não um benchmark: considera todos os visualizadores no
mesmo perfil de 2 Mbps e não representa economia universal de banda. Os limites
de conexão da própria câmera continuam valendo.

### Protocolos na BETA.2

O LiveDock centraliza o acesso aos streams. Câmeras e NVRs podem ser origens
diretas. go2rtc e Frigate são integrações opcionais. Visualizadores gerenciados
acessam o gateway, sem precisar alcançar a VLAN das câmeras.

- **APP Android por HTTPS/HLS:** usa apenas a porta HTTPS do Server, normalmente
  `443/tcp`. É a opção para proxies HTTPS, VPNs e VLANs limitadas. Segmentos HLS
  podem acrescentar latência.
- **APP Android por RTSP/TCP:** usa HTTPS para gerenciar o catálogo e uma porta
  TCP adicional, normalmente `8554/tcp`, para vídeo. RTSP convencional trafega
  em texto claro. Use rede confiável ou VPN. O APP preserva RTSP como padrão.
- **Web/PWA:** HLS usa HTTPS. WebRTC sinaliza por HTTPS e usa a porta ICE do
  MediaMTX para mídia. O Android nativo oferece Wallmount e Kiosk básico.

Consulte o [guia de proxy e portas](docs/web/REVERSE-PROXY.md) e a
[operação do APP](docs/android/USAGE.md).

## Galeria

<table>
  <tr>
    <td width="50%"><img src="docs/assets/screenshots/web-monitoring-desktop.webp" alt="Monitoramento do LiveDock Web com grade de quatro câmeras em um navegador desktop"></td>
    <td width="50%"><img src="docs/assets/screenshots/web-monitoring-mobile.webp" alt="Monitoramento do LiveDock Web com as mesmas câmeras em um navegador de celular"></td>
  </tr>
  <tr>
    <td colspan="2"><em>Ilustração omitida nesta distribuição até a confirmação dos direitos de uso.</em></td>
  </tr>
</table>

As capturas mostram a interface real em execução com fixtures sintéticas.

## Instalação rápida

Requisitos: Debian ou Ubuntu limpo com systemd, acesso root, `curl` e os
utilitários de sistema do Debian/Ubuntu. AMD64 é a arquitetura validada; ARM64
tem build e evidência de instalação, mas ainda não tem homologação física. Não é
necessário Go, Java, Docker, Node.js ou GPU no servidor.

Substitua `amd64` por `arm64` nos nomes de arquivo para servidores ARM64. O
anchor de integridade do `SHA256SUMS` é diferente por arquitetura: use
`161d1050616a4d11b00f78d3044ebe91c5a56332e4a83faaaaccd3eaa28dad63` para AMD64 e
`383c6999d4304e778c692af4a85924b3b72d329b51aa087af7c6e31974ada840` para ARM64.
Copie o bloco inteiro em um único shell: o `set -euo pipefail` interrompe a
sequência na primeira falha de download, extração, checksum, provisionamento ou
verificação, e nada é instalado.

```bash
set -euo pipefail

# 1. Baixar e extrair o instalador
curl -fLO https://github.com/vitorgfaustino/livedock/releases/download/v0.1.0-beta.2/livedock-bootstrap-amd64-0.1.0-beta.2.tar.gz
tar -xzf livedock-bootstrap-amd64-0.1.0-beta.2.tar.gz
cd livedock-bootstrap-amd64-0.1.0-beta.2

# 2. Verificar a integridade do instalador
export BOOTSTRAP_SHA256="161d1050616a4d11b00f78d3044ebe91c5a56332e4a83faaaaccd3eaa28dad63"
printf '%s  SHA256SUMS\n' "$BOOTSTRAP_SHA256" | sha256sum --check --strict
sha256sum --check --strict SHA256SUMS

# 3. Provisionar o bootstrap verificado
sudo mkdir -m 0755 /usr/local/lib/livedock-bootstrap
sudo cp -RP -- livedock-install livedock-verify-release \
  install-release.sh release-verify.sh trust SHA256SUMS \
  /usr/local/lib/livedock-bootstrap/
sudo chown -R root:root /usr/local/lib/livedock-bootstrap
sudo chmod -R go-w /usr/local/lib/livedock-bootstrap

# 4. Instalar a release pública
sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
sudo /usr/local/lib/livedock-bootstrap/livedock-install --release 0.1.0-beta.2
```

O instalador baixa a release exata, confere a assinatura Ed25519, a chave
fixada, a lista de revogação, os hashes, o inventário e a arquitetura, e só então
grava os arquivos. Revise a versão apresentada e digite `YES`. Para ver o plano
sem instalar, use `--dry-run` antes do comando final.

Depois da instalação, abra a configuração com um túnel SSH e crie o primeiro
administrador:

```bash
ssh -o StrictHostKeyChecking=yes -o ExitOnForwardFailure=yes -N \
  -L 127.0.0.1:8080:127.0.0.1:8080 usuario@servidor
# abra http://127.0.0.1:8080 e leia o token no servidor:
sudo cat /var/lib/livedock/setup-token
```

Guia completo: [instalação nativa](docs/server/NATIVE-BOOTSTRAP.pt-BR.md) ·
[confiança e verificação](docs/server/BOOTSTRAP-TRUST.md).

## Aplicativo Android

Baixe `livedock-app-0.1.0-beta.2-release.apk` na
[release](https://github.com/vitorgfaustino/livedock/releases/tag/v0.1.0-beta.2)
e instale em Android 12 ou superior. O APK é `app.livedock.android`,
versionCode 5, assinado com APK Signature Scheme v3. SHA-256 esperado do APK:
`a4fd07ca18793f15554c849dc5eaba50b27eaee7c83d0057ade2bd85b15e5491`.
SHA-256 esperado do certificado:
`ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b`.

## Requisitos recomendados

| Uso | CPU | RAM | SSD |
|---|---:|---:|---:|
| 1–4 câmeras | 1 vCPU | 1 GB | 10 GB |
| 5–10 câmeras | 2 vCPU | 2 GB | 15 GB |
| 11–20 câmeras | 2 vCPU | 2 GB | 20 GB |

São pontos de partida de provisionamento, não limites homologados. Portas `8080`,
`8888`, `8889` e `9997` ficam em loopback; `8554/tcp` e `8189/udp` devem ficar em
LAN confiável ou VPN. Detalhes em
[requisitos](docs/REQUIREMENTS.pt-BR.md) e
[compatibilidade](docs/compatibility/DEVICES.md).

## Confiança e verificação

- **Confiança inicial:** o pacote do instalador vem da release oficial no
  GitHub, da conta `vitorgfaustino`. A referência de integridade é o SHA-256 do
  arquivo `SHA256SUMS`, documentado em
  [BOOTSTRAP-TRUST](docs/server/BOOTSTRAP-TRUST.md).
- **Integridade:** a conferência do passo 2 detecta corrupção ou substituição do
  arquivo durante o download. Ela **não** é autenticação independente quando o
  valor é lido do mesmo canal.
- **Releases:** todo conteúdo de release é autenticado por assinatura Ed25519
  (chave `livedock-server-release-2026`) e verificado pelo instalador. A chave
  pública e o fingerprint acompanham o instalador.

A autenticação independente do próprio instalador é uma limitação conhecida
desde a BETA.1, com proposta de correção documentada em
[BOOTSTRAP-TRUST](docs/server/BOOTSTRAP-TRUST.md).

## Documentação

| Documento | Conteúdo |
|---|---|
| [Instalação nativa](docs/server/NATIVE-BOOTSTRAP.pt-BR.md) | Instalação, verificação, primeiro acesso e manutenção |
| [Requisitos](docs/REQUIREMENTS.pt-BR.md) | Requisitos, compatibilidade e dimensionamento |
| [Operação nativa](docs/administration/NATIVE-LIFECYCLE.pt-BR.md) | Atualização, checkpoint, rollback e recuperação |
| [Segurança](SECURITY.pt-BR.md) | Modelo de segurança e relato de vulnerabilidades |
| [Roadmap](ROADMAP.md) | Estado do produto e limites conhecidos |
| [Índice da documentação](docs/README.md) | Todos os guias técnicos |

## Licença

Apache License 2.0. Consulte [LICENSE](LICENSE) e [NOTICE](NOTICE).

O LiveDock é um projeto independente. Não é afiliado a fabricantes de câmeras,
NVRs, Frigate, go2rtc ou MediaMTX. Marcas citadas pertencem aos seus titulares.

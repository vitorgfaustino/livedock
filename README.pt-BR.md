# LiveDock

**Centralize. Distribua. Visualize.**
Suas câmeras. Seus dispositivos. Sua infraestrutura.

[![Licença](https://img.shields.io/badge/licen%C3%A7a-Apache--2.0-00CC66?style=flat-square)](LICENSE)
[![Status](https://img.shields.io/badge/status-Beta-00CC66?style=flat-square)](ROADMAP.md)
[![Servidor](https://img.shields.io/badge/servidor-Linux-2A3640?style=flat-square)](docs/server/INSTALLATION.pt-BR.md)
[![Clientes](https://img.shields.io/badge/clientes-Android%20%7C%20Web-22B8CF?style=flat-square)](docs/compatibility/DEVICES.md)

Português · [English](README.md)


O LiveDock reúne suas câmeras em um só lugar e as compartilha com os dispositivos
que você já usa. Ele roda no seu próprio hardware, mantém as credenciais das
câmeras na sua rede e centraliza a gestão de pessoas, dispositivos e acessos, sem
conta em nuvem e sem transcodificação no servidor.

**LiveDock Beta**

O LiveDock está em desenvolvimento ativo, com foco em desempenho, estabilidade,
privacidade e facilidade de utilização. Novos recursos e melhorias de
compatibilidade serão incorporados nas próximas versões. Os recursos atuais e os
limites conhecidos estão no [roadmap](ROADMAP.md).

Para acesso remoto, recomendamos utilizar uma VPN ou uma infraestrutura de acesso
seguro.

## Por que LiveDock?

- **Um lugar para todas as fontes.** Câmeras, canais de NVR, Frigate, go2rtc e
  outros servidores RTSP são cadastrados uma vez e compartilhados com quem
  precisa.
- **Menos conexões nas câmeras.** Quando vários visualizadores assistem ao mesmo
  perfil de stream, o LiveDock mantém uma conexão de origem por perfil em vez de
  uma por visualizador. Essa é a diferença central em relação a ligar cada
  dispositivo direto em cada câmera.
- **Sem transcodificação no meio do caminho.** O plano de vídeo encaminha os
  streams que as câmeras já produzem. O LiveDock não recodifica no servidor.
- **Seu hardware, suas regras.** Plano de controle, banco de dados, credenciais
  e regras de acesso ficam na sua infraestrutura.
- **Qualquer tela.** Monitoramento em Android e em navegadores modernos, com
  grades configuráveis para uma mesa, uma sala ou um pequeno escritório.
- **Operação reversível.** Releases assinadas, checkpoints, atualização
  coordenada, rollback documentado e um watchdog que contém a mídia quando uma
  mudança crítica de segurança não pode ser confirmada.

## Uma câmera, muitos visualizadores

Existem duas formas de levar as mesmas três câmeras para quatro telas.

**Sem LiveDock** — cada dispositivo estabelece suas próprias conexões com as
câmeras, aumentando o consumo de banda e a quantidade de conexões simultâneas nas
fontes de vídeo.

**Com LiveDock** — o LiveDock centraliza as conexões com as câmeras e compartilha
os streams entre os dispositivos autorizados, reduzindo conexões redundantes e a
carga sobre as fontes de vídeo.


*Sem LiveDock: quatro visualizadores, doze conexões diretas.*


*Com LiveDock: três conexões de origem compartilhadas por quatro visualizadores.*

| Métrica | Sem LiveDock | LiveDock |
|---|---:|---:|
| Câmeras | 3 | 3 |
| Visualizadores | 4 | 4 |
| Conexões nas fontes | 12 | 3 |
| Tráfego agregado nas fontes | 24 Mbps | 6 Mbps |

Neste exemplo as fontes carregam **75% menos conexões e 75% menos tráfego
agregado**. Os números descrevem uma situação específica:

- é um exemplo teórico, não um benchmark;
- todos os visualizadores usam o mesmo perfil de stream por câmera, a 2 Mbps;
- a redução acontece **nas fontes**;
- não representa economia universal de banda nem redução equivalente no tráfego
  total da rede — a distribuição para os quatro visualizadores continua exigindo
  o tráfego de saída correspondente;
- os perfis MAIN e SUB podem exigir conexões de origem distintas;
- o resultado real depende dos perfis em uso, da quantidade de visualizadores e
  do comportamento de cada fonte.

## Mais dispositivos, menos conexões nas câmeras

Muitas câmeras IP e NVRs limitam quantos visualizadores podem assistir ao mesmo
tempo, especialmente no stream de alta resolução. A Reolink, por exemplo,
documenta dois visualizadores simultâneos no stream nítido para a maior parte de
suas câmeras e NVRs.

O LiveDock mantém uma conexão por perfil de stream compartilhado na câmera e
permite que vários dispositivos autorizados assistam a ela. Você pode adicionar
telas de monitoramento sem abrir uma nova conexão com a câmera para cada uma, o
que reduz a carga sobre as fontes e aproveita melhor a infraestrutura que você já
tem.

- O limite da própria câmera continua valendo para as conexões que o LiveDock abre.
- Cada visualizador do LiveDock não exige uma nova conexão direta à câmera quando
  utiliza o mesmo perfil compartilhado.
- MAIN e SUB são perfis distintos e podem usar conexões de origem distintas.
- Outros sistemas conectados diretamente à câmera continuam consumindo as
  próprias conexões.
- Publicar a mesma origem em paths diferentes pode criar conexões adicionais.
- A capacidade do LiveDock não é ilimitada: depende do servidor, da rede e dos
  perfis de vídeo utilizados.

O LiveDock não modifica nem remove os limites internos do fabricante. Referência:
[Reolink — How many online users can live view the camera at the same
time](https://support.reolink.com/articles/360008742233-How-Many-Online-Users-can-Live-View-the-Camera-at-the-Same-Time/).

## Galeria do produto

<table>
  <tr>
    <td width="50%"><img src="docs/assets/screenshots/web-monitoring-desktop.webp" alt="Monitoramento do LiveDock Web com grade de quatro câmeras em um navegador desktop"></td>
    <td width="50%"><img src="docs/assets/screenshots/web-maximized.webp" alt="Uma câmera maximizada, mostrando o stream MAIN e o controle de restaurar"></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/assets/screenshots/web-monitoring-mobile.webp" alt="Monitoramento do LiveDock Web com as mesmas câmeras em um navegador de celular"></td>
    <td width="50%"><img src="docs/assets/screenshots/web-camera-selection.png" alt="Painel de seleção de câmeras com escolha de layout, busca e permissões por câmera"></td>
  </tr>
  <tr>
    <td colspan="2"><em>Ilustração omitida nesta distribuição até a confirmação dos direitos de uso.</em></td>
  </tr>
</table>

As capturas mostram a interface real em execução em um ambiente local de
demonstração. As cenas de vídeo são fixtures sintéticas, não instalações reais.

## Principais recursos

**Distribuição e reprodução**

- Fontes RTSP, incluindo câmeras IP, canais individuais de NVR/DVR, Frigate,
  go2rtc e outras instâncias do MediaMTX.
- Streams MAIN e SUB por câmera, com seleção automática: SUB na grade, MAIN na
  visualização maximizada e fallback quando um perfil não está disponível.
- WebRTC (WHEP) e HLS no navegador, com fallback automático e sem
  transcodificação no servidor.
- Reprodução RTSP nativa no Android.

**Monitoramento**

- Grades com 1, 2, 4, 6, 9 e 12 posições, limite seguro de seis players ativos e
  paginação nos layouts maiores.
- Seleção de câmeras com busca, seleção em massa e limites independentes para
  seleção e players ativos.
- Visualização maximizada, picture-in-picture, tela cheia, controles de áudio e
  estatísticas opcionais.
- Layouts persistentes por orientação no Android.

**Acesso e segurança**

- Usuários, permissões de leitura por câmera, papel de administrador e revogação
  de sessões.
- Dispositivos Android gerenciados com credencial por dispositivo; a senha da
  conta nunca é armazenada no aparelho.
- Padrões de privacidade: sem gravação, sem miniaturas, respostas `no-store` e
  players encerrados ao ocultar a aba ou encerrar a sessão.
- `FLAG_SECURE` nas telas de conexão, reprodução e grade do Android.
- Estatísticas e indicadores por câmera podem ser desativados.

**Operação**

- Instalação nativa em Linux com systemd ou perfil Docker Compose em host Linux.
- Manifesto de release assinado (Ed25519) com verificação SHA-256, checkpoints e
  atualização coordenada.
- `livedock-backup`, `livedock-update` e rollback de binários e units.
- Supervisão por watchdog com contenção de mídia quando uma revogação crítica
  não pode ser confirmada.
- Painéis administrativos para câmeras, usuários, dispositivos, estado do
  gateway, logs e distribuição de atualizações Android.

## Compatibilidade

A tabela separa o que já foi validado do que depende de configuração ou ainda
está planejado. "Suportado" significa que o recurso existe e foi exercitado;
"condicional" significa que depende do dispositivo, navegador, perfil ou codec;
"planejado" significa que não está implementado.

| Recurso | Estado | Observações |
|---|---|---|
| Fontes RTSP | Suportado | Somente `rtsp://`, sem credenciais embutidas, com Basic ou Digest. RTSPS é rejeitado. |
| Câmeras IP | Suportado | Qualquer câmera com stream RTSP padrão. Nenhum fabricante é certificado individualmente. |
| Canais de NVR/DVR | Suportado | Cadastre um canal RTSP por câmera. |
| Frigate, go2rtc, outras instâncias MediaMTX | Suportado | Usados como fontes RTSP. Nenhum deles é obrigatório. |
| H.264 / AVC | Suportado | Validado na Web (HLS e WebRTC) e no Android. |
| H.265 / HEVC | Condicional | Funcional no tablet Android de referência com decoder de hardware e fixture sintética Main 8 bits; câmeras H.265 reais não são homologadas. No navegador depende do browser, da GPU e do stream. |
| Cliente Android | Suportado | Standalone e Gerenciado. Um tablet de referência (Android 12 / API 31) homologado fisicamente. |
| Cliente Web | Suportado | Chromium 158 em desktop; layout móvel responsivo aprovado. Safari e Firefox não foram homologados individualmente. |
| Linux AMD64 | Suportado | Instalação nativa e perfil Docker Compose. |
| Linux ARM64 | Compilado, não homologado | Os bundles compilam e foram inspecionados; ainda não há homologação física em servidor ARM64. |
| Android TV, modo kiosk, Android anterior ao 12 | Planejado | Não implementado. |
| 9/12 decoders simultâneos | Não declarado | Layouts maiores paginam em seis players ativos. |

Os requisitos do servidor são Linux com systemd para a instalação nativa, ou um
host Linux com Docker e Compose v2. O Docker Desktop não oferece a semântica de
host networking Linux usada pelo perfil Compose.

## Modos Standalone e Gerenciado

O aplicativo Android opera em dois modos isolados. Os dados de um modo nunca são
lidos pelo outro.

| | Standalone | Gerenciado |
|---|---|---|
| Servidor necessário | Não | Sim, um LiveDock Server por aplicativo |
| Catálogo | Banco local | Catálogo do servidor, com cache cifrado no aparelho |
| Credenciais das câmeras | Por origem, cifradas com chave do Android Keystore | Credencial por dispositivo emitida pelo servidor |
| Controle de acesso | O proprietário do aparelho | Papel da conta e permissões por câmera |
| Revogação | Não se aplica | Revogação do dispositivo e desconexão |
| Atualizações | Instalação manual do APK | Distribuição opcional de APK pelo servidor, confirmada no instalador do Android |

O modo Gerenciado registra cada dispositivo separadamente, então um tablet
perdido pode ser revogado sem alterar a senha da conta. O servidor armazena o APK
e seus metadados; o instalador do Android, não o servidor, valida a assinatura.

## Arquitetura

![Diagrama: câmeras IP, NVR/DVR, Frigate e go2rtc alimentam o grupo self-hosted do LiveDock com Server, MediaMTX, SQLite e watchdog, que distribui vídeo para Android, navegador e clientes RTSP compatíveis](docs/assets/illustrations/livedock-architecture.pt-BR.webp)

O LiveDock separa o plano de controle do plano de vídeo:

```text
LiveDock Web / LiveDock APP        clientes
            |
            | HTTPS / API
            v
    LiveDock Server (Go, SQLite)   configuração, autorização, APIs
            |
            | controle e autorização
            v
        MediaMTX 1.21.4            distribuição de vídeo (RTSP, HLS, WebRTC)
            |
            | RTSP
            v
        Origens de câmera
```

- **LiveDock Server** é o plano de controle: usuários, câmeras, permissões,
  sessões, autorização de reprodução, API de dispositivos, distribuição de
  atualizações Android e integração com o MediaMTX. O estado fica em SQLite
  local.
- **MediaMTX** é o plano de vídeo externo oficial, fixado na release 1.21.4. Ele
  consome os streams das câmeras e os serve por RTSP, HLS e WebRTC.
- **SQLite** guarda configuração e autorização. Não faz parte do caminho da
  mídia.
- **livedock-watchdog** supervisiona gateways e estado de revogação. Não é
  intermediário do tráfego de mídia.

O LiveDock não cria fork do MediaMTX e não implementa motor de vídeo,
transcodificador, gravador, detecção de objetos ou reconhecimento facial. Não há
serviço central em nuvem: o servidor é o único ponto de coordenação, e ele é seu.

## Segurança e privacidade

- **Privacidade por design.** O LiveDock funciona na sua própria infraestrutura,
  sem exigir contas em serviços de nuvem e sem enviar telemetria de utilização aos
  desenvolvedores. Informações operacionais — versão do aplicativo, estado dos
  dispositivos e indicadores de reprodução — são usadas localmente para
  gerenciamento e diagnóstico. No modo gerenciado, as informações necessárias à
  administração dos dispositivos são comunicadas ao seu próprio LiveDock Server.
  Suas imagens, credenciais e informações operacionais permanecem sob seu
  controle.
- HTTPS é obrigatório na frente da interface web e da API de dispositivos
  gerenciados; RTSP é texto claro, então mantenha o tráfego das câmeras em uma LAN
  ou VPN confiável.
- As credenciais das câmeras são cifradas em repouso com AES-GCM e chave do
  Android Keystore no aparelho, e vinculadas à conta no servidor.
- Sessões gerenciadas usam uma chave separada do Keystore. A senha da conta é
  usada uma vez e não é persistida.
- Releases do Server e bundles nativos são autenticados por assinatura Ed25519
  destacada sobre o manifesto, além da verificação SHA-256. A primeira
  instalação precisa obter a chave pública e o fingerprint por um canal
  independente: o conjunto de release não é sua própria âncora de confiança.
- Revogações são duráveis. Mudanças de acesso são persistidas e, quando uma
  revogação crítica não pode ser confirmada, o watchdog contém a mídia após 30
  segundos por padrão, sobrevive a reinício do Server ou do host e exige retomada
  manual. É um mecanismo de contenção, não um limite garantido de entrega: mídia
  já armazenada em buffer e uma falha do supervisor continuam sendo riscos
  residuais.
- Privacidade é um conjunto de padrões, não uma garantia contra um dispositivo
  comprometido. Um navegador ou sistema operacional ainda pode capturar a tela,
  e mídia já entregue pode persistir brevemente em buffer.

| Informação | Onde permanece |
|---|---|
| Credenciais das câmeras | Cifradas no aparelho (Android Keystore) e no banco do seu servidor |
| Registro do dispositivo, versão do app, versão e estado do Android | Seu LiveDock Server |
| Sessões e autorização de reprodução | Seu LiveDock Server |
| Estatísticas de reprodução e indicadores de conexão | Somente no seu dispositivo ou navegador |
| Logs de requisição e registros de auditoria | Sistema de arquivos e SQLite do seu servidor |
| Server para o plano de mídia | Control API, HLS e WHEP em loopback |
| Fontes RTSP | O MediaMTX conecta diretamente às origens que você configura |
| Navegadores e dispositivos gerenciados | Conectam-se ao seu LiveDock Server por HTTPS |
| Outros serviços externos | Apenas o que você configurar: origens, reverse proxy, resolvedor DNS |
| Telemetria de utilização enviada aos desenvolvedores | Nenhuma |

O LiveDock não contata os desenvolvedores. As conexões externas são as que você
configura: as origens RTSP às quais o MediaMTX se conecta, o seu reverse proxy, o
seu resolvedor DNS e os dispositivos que acessam o seu servidor.

Limitações de segurança e o modelo de ameaças estão em
[SECURITY.pt-BR.md](SECURITY.pt-BR.md). Relate vulnerabilidades em canal privado,
nunca como issue pública.

## Instalação rápida

Em um Debian ou Ubuntu limpo com systemd, use o bootstrap autenticado
`livedock-install` para Linux AMD64 ou ARM64. O distribuidor fornece o
bootstrap e um checksum autenticado por um canal independente. Para
instalar offline, obtenha também o conjunto de release assinado.

```bash
sudo /usr/local/lib/livedock-bootstrap/livedock-install --check
sudo /usr/local/lib/livedock-bootstrap/livedock-install --local /caminho/do/release-set
```

Depois da instalação, abra a configuração pelo túnel SSH local ou por
um proxy reverso HTTPS. Crie o primeiro administrador, cadastre uma câmera
e verifique a reprodução em **Monitoramento**. O guia cobre a conferência da
confiança, o primeiro acesso e a manutenção. A BETA.1 aguarda publicação.
[Guia de instalação nativa](docs/server/NATIVE-BOOTSTRAP.pt-BR.md)

## Atualizações e manutenção

![Ciclo de cinco etapas: release assinada, verificação, checkpoint, implantação coordenada e healthcheck, com um caminho de recuperação protegida voltando ao checkpoint](docs/assets/illustrations/signed-update-lifecycle.pt-BR.webp)

```bash
sudo livedock-update check /caminho/do/release-set
sudo livedock-update install /caminho/do/release-set
sudo livedock-update rollback               # lista a release anterior elegível
sudo livedock-update rollback <versão>      # apenas binários e units
```

- Atualizações nunca são automáticas. O operador inicia cada atualização e
  revisa a identidade da release.
- A atualização cria um checkpoint com os serviços parados, verifica Server,
  SQLite, watchdog e Control API, e ativa os componentes em conjunto.
- O rollback restaura binários e units; nunca restaura o banco de dados. Uma
  restauração que não consegue provar continuidade de autorização mantém os dois
  serviços offline para revisão, e uma restauração divergente pode exigir
  recuperação offline.
- `livedock-backup create` cria um checkpoint privado e verificado. Faça backup
  do banco junto com `updates/` para manter as versões Android publicadas
  consistentes.
- `livedock-update` e `livedock-backup` fazem parte da instalação nativa. O perfil
  Docker Compose não inclui `livedock-admin`, e a recuperação via Compose não é
  homologada.

Consulte [Operação nativa](docs/administration/NATIVE-LIFECYCLE.pt-BR.md) para
atualizações interrompidas, restauração, retenção e manutenção de APKs.

## Requisitos do Sistema

**Dimensionamento sugerido do Server**

São pontos de partida para provisionamento, não capacidade homologada. As
tabelas assumem streams H.264 de 1–2 Mbps e poucos espectadores simultâneos.
Caminhos ativos, bitrate e quantidade de espectadores importam mais do que
câmeras cadastradas.

| Câmeras | CPU | RAM | SSD |
|---|---:|---:|---:|
| 1–4 | 1 vCPU | 1 GB | 10 GB |
| 5–10 | 2 vCPU | 2 GB | 15 GB |
| 11–20 | 2 vCPU | 2 GB | 20 GB |
| 21–40 | 4 vCPU | 4 GB | 30 GB |

Não é necessária GPU dedicada. O LiveDock não grava nem transcodifica; ele
distribui os streams que suas câmeras já produzem.

**Sugestões de hardware**

- Computadores Intel Core i3/i5 ou AMD equivalentes reaproveitados.
- Mini PCs corporativos como Dell OptiPlex, Lenovo ThinkCentre e HP EliteDesk.
- Mini PCs Intel N100/N150 ou equivalentes.
- VM ou LXC no Proxmox.
- Raspberry Pi 4/5: os builds ARM64 existem, mas ARM64 físico ainda não foi
  homologado.

**Software**

- Linux AMD64 (validado) ou ARM64 (compila; hardware físico ainda não homologado)
  com systemd, ou host Linux com Docker e Compose v2.
- Um reverse proxy HTTPS para a interface Web e os dispositivos gerenciados.
- RTSP `8554/tcp` e ICE do WebRTC `8189/udp` acessíveis somente em LAN ou VPN
  confiável.

**Android**

- Android 12 (API 31) ou mais recente.
- 4 GB de RAM recomendados; 2 GB para uso básico (orientação inicial, não mínimo
  medido).
- Decodificação H.264 por hardware. H.265 depende de um decoder de hardware
  compatível e de um perfil validado.
- Um tablet de referência foi homologado. Outros aparelhos e Android TV ainda
  não foram homologados.

**Navegador**

- Um navegador Chromium atual. Firefox e Safari não são homologados.
- WebRTC exige UDP `8189` na rede confiável.

Consulte [requisitos e dimensionamento](docs/REQUIREMENTS.pt-BR.md) para as
tabelas e os limites completos, e [dispositivos e codecs medidos](docs/compatibility/DEVICES.md)
para as evidências Android. A compilação a partir do código está em
[Build Android](docs/development/BUILD-ANDROID.md).

## Roadmap

O roadmap público está em [ROADMAP.md](ROADMAP.md). Em resumo:

**Disponível hoje**

- Plano de controle do Server, monitoramento web e modos Standalone e Gerenciado
  do Android.
- Política MAIN/SUB, layouts, tela cheia, áudio e padrões de privacidade.
- Instalação nativa, ciclo assinado, backup, restauração, rollback e watchdog.
- Distribuição de atualizações Android pelo servidor.

**Em desenvolvimento**

- Instalador guiado, que baixa e verifica um conjunto de release assinado.
- Trabalho de desempenho e estabilidade, soaks mais longos e cobertura maior de
  dispositivos.
- Homologação ampliada de ARM64.
- Modos kiosk e launcher para tablets dedicados.
- Interfaces localizadas, começando pelas páginas web e pelo aplicativo Android.

**Planejado**

- Especificação completa do Privacy Mode e exportação M3U com permissões por
  câmera.
- Canais adicionais de atualização para versões beta e estáveis.
- Auditoria de segurança independente antes de uma release estável pública.

Não há datas prometidas.

## Documentação

| Documento | Finalidade |
|---|---|
| [Índice da documentação](docs/README.md) | Ponto de entrada de toda a documentação pública |
| [Requisitos e dimensionamento](docs/REQUIREMENTS.pt-BR.md) | Requisitos do Server e do Android, matriz de compatibilidade e dimensionamento de rede |
| [Instalação do Server](docs/server/INSTALLATION.pt-BR.md) | Bundle nativo, Compose, backup e rollback |
| [Operação nativa](docs/administration/NATIVE-LIFECYCLE.pt-BR.md) | Atualização, checkpoint, restauração e recuperação |
| [Recuperação do administrador](docs/administration/ADMIN-RECOVERY.pt-BR.md) | Verificação/reset local de senha e recuperação |
| [Uso do Web](docs/web/USAGE.md) | Monitoramento, perfis, protocolos e limites |
| [Estado do Android](docs/android/CURRENT-STATUS.md) | Identidade do APP, builds e limites conhecidos |
| [Compatibilidade de dispositivos](docs/compatibility/DEVICES.md) | Aparelhos e codecs medidos |
| [Arquitetura](docs/server/ARCHITECTURE.md) | Plano de controle e modelo de dados |
| [Política de segurança](SECURITY.pt-BR.md) | Divulgação responsável e modelo de segurança |
| [Pipeline de release](docs/development/RELEASE-PIPELINE.md) | Candidato, assinatura e publicação |
| [Roadmap](ROADMAP.md) | Estado do produto e trabalho planejado |

## Licença

Copyright 2026 os contribuidores do projeto LiveDock.

O LiveDock é licenciado sob a Apache License 2.0. Consulte [LICENSE](LICENSE) e
[NOTICE](NOTICE) para componentes de terceiros. As ilustrações em
`docs/assets/` são recursos gerados por IA; a origem, o modelo e as condições de
uso estão registrados em [docs/assets/README.md](docs/assets/README.md) e
[docs/assets/LICENSE.md](docs/assets/LICENSE.md).

Contribuições são bem-vindas sob a mesma licença. Leia
[CONTRIBUTING.md](CONTRIBUTING.md) e [AGENTS.md](AGENTS.md) antes de abrir um pull
request.

## Créditos e tecnologias

- **Go** e a biblioteca padrão — Server e ferramentas operacionais.
- **SQLite** (`modernc.org/sqlite`, Go puro) — estado local.
- **MediaMTX** — plano de vídeo externo fixado; o projeto não é um fork.
- **AndroidX Media3 / ExoPlayer** — reprodução RTSP nativa no Android.
- **HTMX** e **HLS.js** — administração renderizada no servidor e reprodução no
  navegador, ambos servidos localmente, sem CDN.
- **Inter** — fonte de desenho do wordmark, não redistribuída.
- **Magnific** — ilustrações comerciais geradas por IA, criadas para este projeto
  e documentadas no inventário de assets.
- Os mantenedores e contribuidores do LiveDock, que mantêm o projeto pequeno,
  auditável e honesto sobre seus limites.

# Requisitos e dimensionamento do LiveDock

[English](REQUIREMENTS.md)

O LiveDock roda em Linux e distribui os streams que suas câmeras já produzem. O
Server é plano de controle e distribuidor: não grava, não transcodifica, não
compõe mosaicos e não executa inteligência artificial. GPU dedicada não é
necessária.

**Sobre os números.** Os valores medidos vêm da amostra Alpha.3F em LXC AMD64,
do soak da Fase 07A em VM Debian 13 e dos testes documentados de Android e Web.
As tabelas de dimensionamento, as sugestões de hardware e os exemplos de rede
são orientação inicial de provisionamento, não capacidade homologada. Outro
host, câmera, codec ou quantidade de espectadores precisa de validação própria.

## 1. Server

| Item | Requisito |
|---|---|
| Sistema operacional | Debian ou Ubuntu com systemd para a instalação nativa. Ubuntu 26.10 em LXC AMD64 e Debian 13 AMD64 em VM foram exercitados. |
| Arquitetura | AMD64 é a arquitetura validada. Os bundles ARM64 compilam e têm evidência de instalação, mas nenhum servidor ARM64 físico foi homologado. |
| Virtualização | VM ou LXC com systemd funcional. Proxmox é um exemplo comum; outros hipervisores não foram testados. |
| Docker Compose | Docker Engine Linux com Compose v2 e host networking. O Docker Desktop não oferece a semântica de rede Linux necessária. |
| Portas | `8080`, `8888`, `8889` e `9997` ficam em loopback. `8554/tcp` (RTSP) e `8189/udp` (ICE do WebRTC) são acessíveis somente em LAN ou VPN confiável. |
| Runtime | Bash, coreutils, OpenSSL, `logrotate`, `curl`, `iproute2`, util-linux e systemd. Go, Java, Git, Docker e Node.js não são necessários no host de destino. |

Não há exigência de GPU dedicada para o fluxo atual. O MediaMTX encaminha os
streams já codificados; o Server não os decodifica. O LiveDock não é um NVR e
não grava continuamente.

## 2. Dimensionamento sugerido

São pontos de partida para provisionamento, não limites homologados. As tabelas
assumem streams H.264 de cerca de 1–2 Mbps e poucos espectadores simultâneos.

| Câmeras | CPU | RAM | SSD |
|---|---:|---:|---:|
| 1–4 | 1 vCPU | 1 GB | 10 GB |
| 5–10 | 2 vCPU | 2 GB | 15 GB |
| 11–20 | 2 vCPU | 2 GB | 20 GB |
| 21–40 | 4 vCPU | 4 GB | 30 GB |

Caminhos de origem ativos, bitrate, uso de MAIN/SUB, protocolo, espectadores e
reconexões importam mais do que a quantidade de câmeras cadastradas no catálogo.
Uma câmera cadastrada que não está sendo assistida não consome banda de vídeo.

O disco inclui sistema operacional, produto, releases preservadas, checkpoints,
logs e armazenamento de atualizações Android. A amostra Alpha.3F usou 7,8 GB
totais com uma origem; 10 GB deixam pouca folga para atualizações e backups. Use
SSD e mantenha espaço livre para staging e checkpoints.

## 3. Exemplos de equipamentos

- Computadores Intel Core i3/i5 ou AMD equivalentes reaproveitados.
- Mini PCs corporativos como Dell OptiPlex, Lenovo ThinkCentre e HP EliteDesk.
- Mini PCs Intel N100/N150 ou equivalentes.
- VM ou LXC no Proxmox.
- Raspberry Pi 4/5: os builds ARM64 existem, mas ARM64 físico ainda não foi
  homologado.

São exemplos, não certificações. Qualquer máquina Linux AMD64 com RAM e SSD
suficientes pode rodar o Server. GPU não faz parte do requisito.

## 4. Dimensionamento de rede

Use o bitrate dos perfis ativos, não a resolução de marketing da câmera:

```text
Entrada = soma do bitrate de cada caminho de origem ativo
Saída   = soma do bitrate entregue a cada sessão de espectador
```

Exemplo: 8 câmeras a 1 Mbps, 3 espectadores assistindo a todas. O LiveDock
mantém 8 caminhos de origem, então a entrada é 8 Mbps e a saída é 24 Mbps. Sem
compartilhamento, as câmeras carregariam 24 Mbps e 24 conexões; a redução na
origem é de 66,7%. Os 24 Mbps continuam atravessando a rede até os espectadores.

| Câmeras | Espectadores | Entrada | Saída |
|---:|---:|---:|---:|
| 4 | 3 | 4 Mbps | 12 Mbps |
| 8 | 3 | 8 Mbps | 24 Mbps |
| 16 | 3 | 16 Mbps | 48 Mbps |
| 32 | 3 | 32 Mbps | 96 Mbps |

MAIN e SUB são caminhos independentes e podem usar duas conexões de origem por
câmera. Conte-os separadamente. O bitrate de vídeo varia e os protocolos
adicionam overhead; reserve 20–30% de folga para picos e keyframes. Ethernet
Gigabit é ampla para os exemplos acima, mas Wi-Fi, VPN e uplinks de internet
costumam limitar antes do Server.

## 5. Android

- Android 12 (API 31) ou mais recente. Sem dependência de Google Play Services.
- 2 GB de RAM para uso básico; 4 GB ou mais recomendados. É orientação inicial,
  não mínimo medido.
- Decodificação H.264 por hardware. H.265 funciona apenas com decoder de
  hardware compatível e perfil validado; câmeras H.265 reais não são homologadas.
- O app reproduz até seis players ativos ao mesmo tempo. Layouts de 9 ou 12
  posições paginam.
- No tablet de referência (Android 12, 4 GB, 1280x800), 2x e 4x 720p a 6 FPS
  ficaram estáveis por 30 minutos; 4x teve ressalva de memória. 6x 720p a 6 FPS
  foi o máximo observado em 10 minutos, não recomendação contínua. 6x 360p a
  6 FPS rodou por 30 minutos, mas esquentou e não é recomendado para uso
  contínuo.
- Outros celulares e tablets, Android TV, TV boxes, áudio, RTP/UDP, Wi-Fi real e
  VPN não foram validados. Não há integração com launcher de Android TV.
- O modo Gerenciado exige um LiveDock Server; o modo Standalone não.

## 6. Web

- Chromium 158 foi testado com H.264 em HLS e WebRTC/WHEP em rede confiável.
  Firefox e Safari não são homologados.
- HTTPS por reverse proxy é a implantação normal. O Chromium aceitou cookies
  Secure pelo túnel SSH em loopback na homologação Alpha.3F; não generalize esse
  resultado para navegadores que não foram testados.
- WebRTC exige UDP `8189`. O LiveDock não fornece relay TURN; use HLS quando o
  ICE não conectar por VPN, firewall ou NAT simétrico.
- A reprodução H.265 depende do navegador, da GPU e do stream. O navegador
  decodifica o vídeo; o Server não transcodifica nem compõe mosaicos.
- A interface Web também limita os players ativos a seis e pagina layouts
  maiores.

## 7. Consumo medido

| Amostra | Resultado |
|---|---|
| Alpha.3F: Server / MediaMTX / Watchdog | Cerca de 45 / 50 / 10,5 MB PSS; total de cerca de 105,5 MB. CPU de cerca de 0,1% / 0–1% / 0% durante reprodução HLS. |
| Alpha.3F: disco | Bootstrap cerca de 11 MB; release set cerca de 44 MB; primeira instalação cerca de 136 MB; três releases preservadas cerca de 406 MB; quatro checkpoints cerca de 1,6 MB. |
| Fase 07A: VM Debian 13, 30 min, MAIN/SUB | Server com RSS de cerca de 53 MiB; MediaMTX com RSS de cerca de 73 MiB. |
| Android: 2x 720p6, 30 min | Cerca de 32% de um núcleo, 28 MiB de PSS máximo, 54 °C. |
| Android: 4x 720p6, 30 min | Cerca de 52% de um núcleo, 43 MiB de PSS máximo, 66 °C. |
| Android: 6x 720p6, 10 min | Cerca de 82% de um núcleo, 39 MiB de PSS máximo, 70 °C. Máximo observado. |

São amostras dos ambientes indicados, não máximos garantidos. PSS e RSS são
medições diferentes e não são somados.

## 8. Compatibilidade e limitações

- Instalações nativas, em VM e em LXC AMD64 foram exercitadas. ARM64 físico e
  Raspberry Pi não são homologados.
- Docker Compose funciona em Linux; a recuperação via Compose não é homologada e
  o Docker Desktop não é suportado.
- O Android foi validado em um tablet de referência. Outros aparelhos e Android
  TV não são homologados.
- Chromium é o navegador validado. Firefox e Safari não foram testados, e WebRTC
  em LAN geral, NAT, VPN ou rede móvel continua não validado.
- Oito ou mais streams no Android, grades 1080p, H.265 Main 10 e câmeras H.265
  reais, áudio, UDP, Wi-Fi real e VPN não foram testados.
- A seleção MAIN/SUB funciona, mas cada perfil é um caminho de origem separado.
  Layouts de nove e doze blocos paginam em seis players ativos.
- O LiveDock não grava, não transcodifica, não compõe mosaicos no servidor e não
  executa inteligência artificial. Não é um NVR.

## 9. Documentação detalhada

- [Instalação, atualização e rollback do Server](server/INSTALLATION.pt-BR.md)
- [Bootstrap nativo](server/NATIVE-BOOTSTRAP.pt-BR.md)
- [Operação nativa](administration/NATIVE-LIFECYCLE.pt-BR.md)
- [Arquitetura do Server](server/ARCHITECTURE.md)
- [Uso do Web](web/USAGE.md)
- [Desempenho Android](android/PERFORMANCE.md)
- [Compatibilidade de dispositivos](compatibility/DEVICES.md)
- [Homologação Linux Alpha.3F](development/ALPHA-03F-LINUX-HOMOLOGATION.md)
- [Prontidão da Fase 07A](audits/PHASE-07A-ALPHA-READINESS.md)
- [Desempenho da Alpha.3D.2](audits/ALPHA-03D2-PERFORMANCE.md)

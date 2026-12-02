# Interrupção emergencial de mídia

Esta operação local de administrador interrompe a entrega de mídia para
**todos** os visualizadores atendidos pela instância do MediaMTX. O LiveDock
Server, o SQLite e as origens das câmeras permanecem intactos. Use-a quando não
for possível confirmar o encerramento seletivo e a exposição for inaceitável.
Não reinicie o serviço repetidamente.

## Contenção automática

O watchdog nativo pode executar a mesma parada global automaticamente quando
uma **revogação crítica não confirmada** excede a tolerância configurada
(padrão 30 segundos). Ele não interrompe a mídia apenas porque a Control API
está indisponível, e logout de navegador ou renovação rotineira de credencial
de dispositivo não contam como crítico. Uma contenção confirmada grava um
marcador persistente e o MediaMTX não inicia, inclusive após o boot, até a
retomada administrativa. Consulte o [procedimento do watchdog](MEDIA-WATCHDOG.pt-BR.md).
A contenção automática não é um limite universal de entrega; mídia já em
buffer e falha do próprio supervisor permanecem fora dele.

## Instalação nativa

1. Confirme o host e a instância `mediamtx.service`. Quando possível, confirme
   que a alteração de acesso foi gravada e anote a idade da pendência em
   **Gateway**. Se o Server estiver fora do ar, não atrase a contenção só para
   consultar o painel.
2. Em um terminal administrativo autorizado, registre a ação e pare apenas o
   Gateway:

   ```sh
   sudo logger -t livedock-operator 'Emergency media stop requested'
   sudo systemctl stop mediamtx.service
   sudo systemctl show mediamtx.service -p ActiveState -p SubState -p MainPID
   ```

3. Confirme que a unidade está inativa e `MainPID=0`. Confira os listeners TCP
   de RTSP, HLS e WHEP e o listener UDP de ICE. Use as portas configuradas e
   confirme que não há outro Gateway distribuindo o mesmo tráfego. Nenhuma
   verificação depende da Control API.

   ```sh
   sudo ss -lnt '( sport = :8554 or sport = :8888 or sport = :8889 )'
   sudo ss -lnu '( sport = :8189 )'
   ```

4. Verifique que um leitor RTSP existente não recebe novos pacotes RTP, que a
   contagem de bytes RTP de um par WebRTC não avança e que novas requisições
   HLS não obtêm segmentos da origem. Tente reconectar com uma identidade de
   teste autorizada. Conte bytes novos, sem confundir com mídia no buffer do
   cliente ou do proxy. Registre o último dado novo e a recusa da reconexão
   separadamente.

Não conceda `sudo` ao usuário de serviço `livedock`. A aplicação Web não executa
esses comandos. Registre a ação no journal local e não copie logs com nomes,
endereços ou URLs de mídia para relatórios públicos.

## Retomada após contenção automática

Não inicie o MediaMTX com `systemctl start` enquanto o marcador existir; o
systemd recusará. Use o procedimento administrativo local:

```sh
sudo systemctl stop livedock-watchdog.service
sudo /opt/livedock/livedock-watchdog resume --confirm --reason "<incidente>"
sudo systemctl start livedock-watchdog-apply.path
```

O comando verifica identidade do host, trava root, integridade SQLite, Server
operacional e MediaMTX parado antes de liberar o marcador; depois aguarda o
encerramento das pendências. Ele inicia e verifica o serviço do watchdog e a
path unit. Se uma verificação pós-início falhar, ele recontém. Estado ausente
ou corrompido exige `--recover` somente após verificação manual. Não use
`--recover` apenas porque a Control API voltou.

## Retomada após parada manual

- Com a mídia parada, verifique as alterações de autorização e corrija a falha
  da Control API sem expor seu listener. Se o Server estiver parado, inicie-o e
  verifique o banco primeiro. Não restaure uma cópia anterior à revogação só
  para limpar o alerta.
- Com autorização do responsável pelo incidente, execute `sudo systemctl start
  mediamtx.service` somente se o watchdog estiver claro e não houver marcador.
  Aguarde a verificação autenticada da Control API, a republicação dos caminhos
  pelo SQLite e a confirmação de encerramento. Confirme reprodução autorizada e
  recusa da identidade revogada.
- Registre a parada confirmada e a retomada autorizada com `sudo logger -t
  livedock-operator`. Se a verificação falhar, mantenha a mídia parada ou
  escale ao responsável; não reinicie em loop.

No Compose de referência, use `docker compose stop mediamtx` somente no projeto
correto. Confirme o estado do container e dos transportes, depois execute
`docker compose start mediamtx` com autorização. Não compartilhe o socket do
Docker com o Server. Esta etapa não homologa parada e retomada via Docker.

[English](EMERGENCY-MEDIA-STOP.md)

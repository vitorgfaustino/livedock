# Watchdog operacional de mídia

O watchdog é um componente nativo e local de segurança. Ele não é um servidor
de vídeo, um segundo plano de controle ou substituto da reconciliação seletiva
do MediaMTX. Ele aplica a contenção **global** de último recurso: se uma
alteração crítica de autorização não puder ser confirmada dentro da tolerância,
a distribuição de mídia é interrompida e depende de retomada administrativa.

## O que faz e não faz

- Lê as revogações pendentes diretamente do SQLite do LiveDock em modo somente
  leitura. Não depende do processo LiveDock Server nem da API HTTP.
- Para somente `mediamtx.service`, por um helper root fixo. Não executa shell,
  unidade arbitrária ou caminho fornecido pelo usuário.
- Não interrompe a mídia apenas porque a Control API está indisponível. Também
  não interrompe por logout, expiração de sessão ou renovação rotineira de
  credencial de dispositivo.
- Não reinicia o MediaMTX após a contenção. Reinício em loop não é política de
  segurança.
- Não promete um limite universal de 30 segundos. Mídia em buffer e falha do
  próprio watchdog permanecem fora do comportamento medido.

## Estados

| Estado | Significado |
|---|---|
| Claro | Nenhuma pendência crítica. Reprodução normal. |
| Pendente | Revogação crítica em reconciliação dentro da tolerância. |
| Contido | A tolerância foi excedida; a mídia foi interrompida e o marcador persistente bloqueia o reinício. |
| Contenção não confirmada | A parada foi solicitada, mas o systemd não confirmou o MediaMTX inativo. Trate como incidente. |
| Indisponível/desconhecido | Não há estado recente do watchdog. Não trate a supervisão como funcional. |
| Estado inválido | Estado ausente, corrompido ou de outro host; o guard bloqueia o início do MediaMTX. |

Uma revogação administrativa, a perda de acesso a uma câmera ou a desconexão
definitiva de um dispositivo gerenciado pode gerar pendência crítica. Logout
Web, expiração de sessão Web, limpeza de permissões temporárias de reprodução
e renovação de credencial gerenciada geram pendências rotineiras. A paginação
e a troca MAIN/SUB atuam nos players em uso.

A Control API é verificada a cada cinco segundos. A reconciliação exige duas
leituras limpas e aguarda pelo menos 15 segundos para remover a pendência. Uma
pendência crítica pode aparecer com a Control API disponível nesse intervalo.
Uma falha de controle mantém a idade da pendência. O watchdog usa a tolerância
configurada, de 30 segundos por padrão, e exige retomada manual após contenção
confirmada.

## Configuração

| Variável | Padrão | Limites |
|---|---|---|
| `LIVEDOCK_WATCHDOG_DB` | `/var/lib/livedock/livedock.db` | caminho SQLite absoluto |
| `LIVEDOCK_WATCHDOG_STATE_DIR` | `/var/lib/livedock-watchdog` | caminho absoluto |
| `LIVEDOCK_WATCHDOG_RUNTIME_DIR` | `/run/livedock-watchdog` | caminho absoluto |
| `LIVEDOCK_WATCHDOG_TOLERANCE` | `30s` | 15s–10m; valor inválido impede a inicialização |
| `LIVEDOCK_WATCHDOG_API_ADDR` | `127.0.0.1:9997` | host:porta usado apenas na retomada manual |

A avaliação é fixa em dois segundos. Alterar a tolerância não altera
silenciosamente o intervalo de confirmação. Uma configuração incapaz de impor
contenção não é tratada como “desabilitada”; uma unidade com falha é reportada
como indisponível, e o guard ainda impõe um estado contido já instalado.

## Privilégios e arquivos

- Conta `livedock-watchdog`: sem shell, home, root, chave-mestra, senha da API
  ou credencial de câmera em texto claro.
- Grupo `livedock-db`: somente leitura/travessia do SQLite e dos arquivos
  WAL/SHM.
- `/var/lib/livedock-watchdog`: sticky, root:livedock-watchdog. O marcador de
  instalação e o marcador/trava de contenção são root e não podem ser removidos
  ou reescritos pelo watchdog não privilegiado. O estado informativo é separado.
- `/run/livedock-watchdog`: status e pedido/resultado de parada fixos, sem
  segredos.
- `livedock-watchdog-apply.service`: root, one-shot, apenas a parada fixa do
  MediaMTX e a trava de contenção root, acionado por uma path unit.
- Drop-in do MediaMTX: `ConditionPathExists=!` e guard root que rejeita estado
  ausente, corrompido, de outro host ou contido.

O serviço usa `NoNewPrivileges`, conjunto de capabilities vazio, filesystem
estrito, sem dispositivos, sem home e apenas sockets Unix/Netlink. Não há
filtro de syscalls porque o cliente systemd testado precisava de chamadas
bloqueadas; isso é uma limitação residual documentada.

## Instalação e atualização nativas

O [ciclo nativo coordenado](NATIVE-LIFECYCLE.pt-BR.md) instala watchdog e helper
no mesmo pacote assinado do Server e MediaMTX. O MediaMTX inicia somente após
Server, apply path e watchdog estarem prontos. Instalar, atualizar ou reverter
binários nunca limpa a contenção. `server/scripts/install-watchdog.sh` fica
restrito ao desenvolvimento legado. Compose não está homologado para
contenção automática.

## Retomada manual

```sh
sudo systemctl stop livedock-watchdog.service
sudo /opt/livedock/livedock-watchdog resume --confirm --reason "<incidente>"
sudo systemctl start livedock-watchdog-apply.path
```

Antes do comando, confirme o incidente e os dados atuais de autorização. O
comando verifica identidade do host, validade do estado, schema/integridade
SQLite, saúde do Server e que o MediaMTX está parado. Ele limpa o marcador,
inicia o MediaMTX, aguarda a Control API e até 60 segundos pelas pendências.
Qualquer falha recontém sem loop de reinício. Depois, confirme reprodução
autorizada e recusa da credencial revogada.

A retomada é recusada durante manutenção ou com journal ou revisão offline
pendente. Resolva o estado pendente sem apagar marcadores de contenção.

Estado ausente ou corrompido exige `--recover` somente após verificação manual.
Não é resposta automática à volta da Control API.

## Comportamento em falhas

- **Sem pendências:** a reprodução continua durante falha da Control API.
- **Pendência rotineira:** acompanhada e exibida, sem parada global.
- **Pendência crítica:** contenção após a tolerância; uma segunda leitura evita
  parar todos quando a confirmação chegou.
- **Falha de leitura do banco:** a última idade conhecida é preservada; uma
  pendência crítica conhecida pode conter. Sem evidência crítica, o estado é
  desconhecido, não “seguro”.
- **Falha de escrita/disco:** a parada ainda é tentada; marcador e guard são
  defesa em profundidade. Inspecione o host.
- **Watchdog parado/caído:** o status fica obsoleto; um marcador confirmado
  ainda bloqueia o MediaMTX, mas supervisão sem contenção não tem garantia.
  Restaure a unidade manualmente e investigue antes de retomar.
- **Mudança de relógio:** deltas monotônicos e idade máxima persistida reduzem
  o efeito; o relógio inicial e os timestamps SQLite ainda importam.
- **Saturação da fila:** limites separados de crítica/rotineira rejeitam novas
  mutações; não há descarte automático. Trate como incidente operacional.

## Riscos residuais

Um portador de dispositivo pode forçar uma parada global durante uma falha já
existente da Control API revogando o próprio dispositivo; é o trade-off
deliberado para dispositivo perdido. Toda contenção automática afeta todos os
visualizadores. O watchdog pode falhar, o relógio pode estar errado, o helper
root é um componente privilegiado fixo e 30 segundos não é um limite universal.
A aprovação de produção depende da revisão destas evidências e de uma decisão
explícita sobre esses trade-offs.

[English](MEDIA-WATCHDOG.md)

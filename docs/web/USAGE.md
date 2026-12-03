# LiveDock Web - Uso do monitoramento

**Estado:** Alpha.3C com refinamento responsivo Mobile implantado no ambiente
autorizado de desenvolvimento (`0.1.0-alpha.3.8-alpha3c`). As fases 06B, 07A,
07B e 07C permanecem integradas. A reprodução Web usa o MediaMTX 1.21.4
existente e não cria um segundo backend. HTTPS está operacional pelo reverse
proxy no ambiente de desenvolvimento.

## 1. Acesso

O LiveDock Web é servido pelo próprio LiveDock Server. A administração, o
monitoramento, a API e os endpoints de mídia compartilham a mesma origem HTTP.

O caminho homologado usa HTTPS pelo reverse proxy:

```text
https://livedock-dev.example/login
```

O túnel SSH continua disponível para administração interna. Na homologação
Alpha.3F, o Chromium aceitou o cookie `Secure` no fluxo HTTP por loopback. Outros
navegadores não foram testados; para o fluxo completo em qualquer navegador, use
o hostname HTTPS. Não exponha a porta 8080 diretamente.

O login usa a mesma conta do LiveDock Server. Administradores acessam todas as
câmeras; visualizadores acessam somente as câmeras autorizadas.

## 2. Lista e grade de câmeras

Em `/cameras`, administradores alternam entre **Lista** e **Grade**. A
preferência é local ao navegador.

- **Lista:** quatro colunas compactas — Câmera, Streams, Estado e Ações. A
  câmera mostra um ícone discreto, o nome em destaque e a quantidade de streams.
  MAIN/SUB aparecem como indicadores compactos: verde preenchido quando o
  caminho está disponível no MediaMTX, âmbar vazado quando está cadastrado mas
  a disponibilidade não foi confirmada. A consulta usa apenas a Control API,
  sem abrir conexões de vídeo.
- **Grade:** cartões compactos, sem imagens ou miniaturas, com nome, badge ativa
  inline, streams e as mesmas ações.
- O botão de endpoints abre um diálogo com os caminhos MAIN e SUB do Gateway e
  botões individuais de cópia. Nenhuma senha ou credencial upstream é exibida.
- Editar abre o formulário administrativo; o menu contextual permite
  Ativar/Desativar e Excluir. Os itens são alinhados à esquerda, ocupam toda a
  largura do menu e mantêm Excluir em cor destrutiva. O menu usa a Popover API,
  abre sobre a interface sem alterar a altura da tabela ou criar scroll interno,
  ajusta a direção conforme o espaço da viewport e fecha ao clicar fora ou
  pressionar Escape. Enter/Espaço abrem o menu; setas, Home e End percorrem os
  itens; Tab para fora fecha. A exclusão passa pela confirmação existente no
  servidor.
- **Lista** é a visualização padrão. A Grade só é usada quando selecionada e a
  escolha é preservada ao recarregar; sem preferência válida, a Lista prevalece.

O Privacy Mode permanece ativo: nenhuma imagem de câmera é capturada ou
persistida pela administração. A limpeza de chaves legadas de snapshots é
global: ocorre na inicialização de qualquer página Web, inclusive login,
administração e monitoramento, antes dos componentes da página. Somente chaves
com o prefixo `camdeck.cameras.snapshots.` são removidas; layout, volume,
seleção de câmeras e demais preferências são preservados. Se o `localStorage`
estiver indisponível, a interface continua normalmente.

A Fase 07C renomeou as preferências ativas para `livedock.monitor.v1.*` e
`livedock.cameras.view.v1.*` e o evento interno para `livedock:view-change`.
Preferências antigas com prefixo `camdeck.monitor` ou `camdeck.cameras.view` não
são importadas; a primeira visita após a migração usa os padrões e o usuário
pode reajustar. O cookie de sessão também mudou, então sessões Web abertas antes
da migração precisam de novo login. Nenhuma imagem é reintroduzida.

## 3. Tela de monitoramento

`/monitor` é uma área separada da administração.

- Em telas pequenas, o cabeçalho usa um botão hamburger e um menu lateral
  (offcanvas) com as páginas autorizadas, ícones, indicação da página atual e
  saída. O menu fecha pelo botão, pelo backdrop, por Escape ou ao escolher uma
  página; o foco retorna ao botão. Abrir o menu não interrompe a reprodução.
- A lista lateral mostra somente as câmeras autorizadas ao usuário.
- O layout define a capacidade da grade: 1, 2, 4, 6, 9 ou 12 posições.
- Em telas pequenas, o seletor de câmeras também é um offcanvas com cabeçalho e
  rodapé fixos, busca por nome, contador conciso e área rolável. A busca não
  inicia players e preserva seleções ocultadas pelo filtro. O painel fecha pelo
  botão, pelo backdrop, por Escape ou por **Concluir**.
- O seletor prioriza nome, checkbox e seleção. Caminhos técnicos, badges de
  câmera ativa e textos permanentes de privacidade saíram da apresentação
  principal. Protocolo, indicadores, privacidade e notas técnicas ficam em
  **Configurações avançadas**, fechadas por padrão e acessíveis por rolagem.
- **Selecionar todas** seleciona todo o catálogo elegível, não apenas a área
  visível. Com busca ativa, a interface avisa que a ação inclui o catálogo
  completo e oferece **Selecionar exibidas** para os resultados filtrados.
  **Limpar seleção** desmarca tudo e encerra os players.
- A barra do player mantém os rótulos no desktop e usa ícones de 44×44 CSS px no
  Mobile. O seletor é aberto por uma pílula horizontal compacta com ícone de
  câmera, rótulo, contador de selecionadas e chevron; Estatísticas, Volume e
  Tela cheia usam ícones mais leves. No Mobile a linha de status não ocupa
  espaço visual (permanece como região viva para acessibilidade) e os badges de
  estado/protocolo dos tiles ficam ocultos; a bolinha de conexão, o nome, as
  estatísticas e as mensagens de erro permanecem. O desktop mantém a linha de
  status e os badges. Erros críticos usam um alerta compacto sobre a grade; a
  live region sr-only continua disponível para leitores de tela. Escape no
  campo de busca limpa o filtro sem fechar o seletor.
- O volume permanece como slider inline no desktop e vira um popover com botão,
  slider e percentual no Mobile. Ajustar o volume não inicia áudio nem altera o
  volume global do dispositivo.
- A seleção e o layout são persistidos no navegador, por usuário, em
  `localStorage`. Nenhuma imagem é persistida.
- Câmeras desativadas aparecem como indisponíveis e não iniciam reprodução.
- Apenas câmeras selecionadas e visíveis iniciam conexão. Em telas pequenas,
  a grade rola e os blocos fora da área visível não iniciam até aparecerem.
- O botão `Estatísticas` mostra, por câmera, resolução, FPS, taxa, perdas ou
  quadros descartados, protocolo e, em WebRTC, RTT quando disponível.
- `Maximizar` exibe uma câmera e libera as demais conexões. `Restaurar grade`
  volta ao layout anterior.
- `Tela cheia` usa a Fullscreen API. Quando o navegador ou o aplicativo
  incorporado nega a permissão, o monitor usa um modo imersivo equivalente,
  com o mesmo botão de saída. `Esc` sai dos dois modos.
- O vídeo é ajustado ao quadro com `object-fit: contain`, preservando a
  proporção da origem. Barras pretas podem aparecer quando a proporção da
  câmera difere da célula da grade.

## 4. MAIN e SUB

Cada câmera pode ter dois streams independentes, com URL e credenciais
próprias. A página recebe apenas caminhos e permissões; a origem e a credencial
upstream não chegam ao navegador.

- a grade usa SUB por padrão;
- a reprodução individual e a maximização usam MAIN quando disponível;
- ao restaurar a grade, o player volta ao SUB;
- se MAIN não existir ou falhar, o SUB é usado;
- uma câmera com apenas um stream usa o disponível;
- a troca libera o player e a sessão anterior antes de abrir a nova.

As mesmas permissões valem para os dois caminhos. A revogação de acesso,
desativação da câmera e logout encerram ambos.

## 5. Protocolos

O seletor oferece:

| Opção | Comportamento |
|---|---|
| Automático | Tenta WebRTC e, se a conexão falhar antes da reprodução, alterna uma única vez para HLS. A sessão da página permanece em HLS depois disso. |
| WebRTC | Usa WHEP pelo mesmo domínio. Exige ICE/UDP entre o navegador e o MediaMTX. |
| HLS | Usa HLS.js 1.7.4 local; em navegador sem MSE, tenta HLS nativo. Maior latência, melhor tolerância a redes restritas. |

O fallback é controlado: não há ciclos infinitos entre protocolos nem duas
conexões ativas no mesmo bloco. O botão `Usar HLS` aparece quando WebRTC falha
em modo manual. Após uma falha, a reconexão usa espera exponencial e mantém
uma única conexão.

Em H265, o suporte WebRTC depende do navegador, do sistema e do decoder. No
Chromium 158 com GPU habilitada, o H265 tocou por WebRTC; em modo headless sem
GPU o navegador recusou o codec e o fallback automático abriu HLS com
`readyState=4`. Se o navegador não oferecer HEVC, use HLS explicitamente. Erros
`401`, `403` e `404` não acionam fallback, para não contornar autorização.

O MediaMTX é o único motor de distribuição. Não há transcodificação, gravação,
mosaico no servidor, FFmpeg permanente ou CDN.

## 6. Áudio

O áudio começa desativado e cada bloco tem um botão individual. Apenas uma
câmera pode ter áudio ativo por vez; ao ativar outra, a anterior é silenciada.
O volume é local, persistido no navegador e não ativa áudio sozinho. Não há
áudio bidirecional, microfone ou transcodificação; a reprodução depende da
política de autoplay e a ativação ocorre por clique do usuário.

WebRTC não transporta AAC. Quando o stream atual entrega vídeo por WebRTC mas
não entrega faixa de áudio, o botão mostra `Áudio via HLS`; ao clicar, o player
troca para o stream MAIN em HLS, que carrega o áudio AAC, e ativa o som. Se o
bloco estiver no SUB sem áudio e a câmera tiver MAIN, a troca também é feita.
Se nenhuma faixa compatível existir, o botão fica desativado como `Sem áudio`.
Áudio AAC foi homologado em HLS; PCMU/G711 foi homologado em WebRTC com uma
origem sintética. A câmera sem sinal de microfone pode apresentar faixa de áudio
silenciosa.

## 7. Picture-in-Picture

O botão `PiP` usa a API nativa do navegador. Ao entrar em PiP, as demais
conexões são liberadas. Com a aba oculta, somente o player em PiP continua; sem
PiP, todos os players são encerrados. Fechar o PiP com a aba oculta encerra a
reprodução. Ao voltar à aba, o PiP é fechado e a grade é restaurada. Logout,
expiração de sessão e revogação encerram o PiP e os players. A grade em PiP usa
o stream SUB. Navegadores sem a API mostram uma mensagem e mantêm o
monitoramento normal.

## 8. Logs administrativos

Administradores têm acesso a `/logs`, com filtros por serviço, severidade,
período, texto e limite. A página lê somente os arquivos dedicados
`/var/log/livedock/livedock-server.log` e `/var/log/mediamtx/mediamtx.log`, aplica
limite de leitura, remove credenciais e escapa o conteúdo. Visualizadores não
acessam a página. Consulte [SECURITY.md](SECURITY.md).

## 9. Autenticação da reprodução

O navegador não recebe a origem RTSP, a credencial upstream, a chave-mestra,
a senha administrativa do MediaMTX ou a senha do usuário.

O Server autentica a sessão LiveDock e cria uma credencial efêmera de reprodução,
válida por poucos minutos, vinculada ao usuário, à sessão, à câmera e ao caminho
`livedock-*`. O proxy injeta essa credencial somente na comunicação interna com
o MediaMTX. O navegador recebe URLs relativas em `/media/hls/...` e
`/media/whep/...`, sem segredo na URL.

Cada requisição de playlist, variante, segmento, sinalização WHEP, PATCH e
DELETE é validada no backend:

- sessão existente e não expirada;
- usuário existente e ativo;
- permissão de leitura na câmera;
- câmera ativa;
- caminho MediaMTX previamente cadastrado;
- CSRF nas operações WHEP;
- mesma origem nas operações de escrita.

O proxy de mídia não é um proxy HTTP genérico. Ele só encaminha para o host e
as portas MediaMTX configuradas e somente para caminhos de câmeras cadastradas.
Cookies, cabeçalhos do navegador e credenciais não são repassados ao upstream
de forma indiscriminada. O cookie de sessão HLS do MediaMTX é mantido no
servidor e não é exposto ao navegador.

## 10. Privacidade

O modo privacidade básico é habilitado por padrão:

- nenhuma gravação, thumbnail ou persistência intencional de imagens;
- página, mídia e API com `Cache-Control: no-store`;
- `Referrer-Policy: no-referrer`;
- players e conexões liberados ao ocultar a aba, sair do monitoramento ou
  fazer logout;
- sessão revogada no logout; cookies e credenciais de reprodução não são
  reutilizáveis pelo navegador.

Limitações: um navegador não impede screenshots, gravação de tela, extensões
maliciosas, ferramentas de desenvolvedor ou um sistema operacional
comprometido. Mídia já entregue e buffers locais podem permanecer por um curto
intervalo. Consulte [SECURITY.md](SECURITY.md).

## 11. Limites independentes e catálogos maiores

Os limites são independentes:

| Grandeza | Limite atual |
|---|---|
| Câmeras cadastradas no Server | sem limite específico da interface |
| Catálogo autorizado exibido no seletor | todas as câmeras autorizadas |
| Câmeras selecionadas | todo o catálogo elegível, sem limite fixo da Web |
| Players simultâneos ativos | perfil de 2, 4, 6 (padrão), 9 ou 12 |
| Capacidade visual | layouts 1, 2, 4, 6, 9 e 12 |

O seletor não limita a listagem nem a seleção às primeiras 12 câmeras. Uma
câmera na posição 30, 50 ou 100 pode ser encontrada pela busca ou pela rolagem
e selecionada. **Selecionar todas** usa o catálogo completo; **Selecionar
exibidas** usa apenas os resultados da busca; **Limpar seleção** desmarca tudo.
As câmeras ocultadas pelo filtro continuam selecionadas, e a ordem existente é
preservada ao acrescentar novas câmeras.

Em **Configurações avançadas**, o padrão é **Automático — acompanhar o layout**.
Também é possível limitar manualmente a 2, 4, 6, 9 ou 12 câmeras simultâneas.
O limite manual cria páginas adicionais e é preservado nas próximas visitas;
o antigo padrão fixo da BETA.1 não é tratado como preferência manual. Em layouts
maiores, as câmeras excedentes ficam nas páginas seguintes e só iniciam quando
a página é exibida. A paginação mantém o estado da seleção e da página, aceita
setas, swipe horizontal e os controles de página. Páginas ocultas não recebem
tokens nem abrem sessões WHEP/HLS. A rotação automática aceita de 3 a 600
segundos (atalhos de 5, 15, 30, 60 e 120), funciona também no layout de uma
câmera e pausa ao maximizar, abrir PiP, editar a grade ou ocultar a aba.

**Personalizar grade** permite arrastar câmeras, trocar posições com as setas
acessíveis, salvar, cancelar e restaurar a ordem padrão. A ordem é persistida
por identificadores e respeitada após recarregar, mudar layout ou rotacionar.

Na BETA.1, o seletor foi validado com catálogos sintéticos de 2, 12, 16, 30, 50 e 100
câmeras em harness local isolado, sem cadastrar dezenas de câmeras permanentes
no DEV. Foram exercitados busca, rolagem até a última câmera, seleção
individual, seleção em massa, limpeza, preservação da seleção sob filtro,
contador, mudança de layout, páginas parciais, fechamento/reabertura, retrato,
paisagem e viewport reduzida. Com 100 selecionadas e layout 12, no máximo 6
players e 6 sessões de mídia foram abertos; com layout 2, apenas 2. Isso não
declara suporte a 100 reproduções simultâneas.

O rodapé Web identifica a versão do Server, o projeto e o repositório, a licença
Apache-2.0 e o texto **Operação local · sem telemetria externa**. Em inglês, a
formulação equivalente é **local operation · no external telemetry**. Em telas
pequenas o rodapé empilha as informações em poucas linhas compactas.

## Instalar o LiveDock Web (PWA)

Abra o monitor por HTTPS. No navegador compatível, use **Instalar LiveDock**
em **Configurações avançadas** ou a ação de instalação do navegador. No Safari
para iPhone/iPad, use **Compartilhar → Adicionar à Tela de Início**. O ícone
abre `/monitor`. Com sessão ativa, a grade é exibida. Uma sessão expirada pede
novo login. Use **Manter a tela ligada** no monitor quando o navegador oferecer
Screen Wake Lock. O monitor tenta reativar o bloqueio ao voltar ao primeiro plano.

O PWA usa HLS/WebRTC e exige conexão com o servidor. A decodificação por hardware
depende do navegador e do dispositivo. O Android nativo oferece RTSP, Wallmount,
Kiosk básico e a proteção `FLAG_SECURE`. Para esses recursos, use o LiveDock APP.
A instalação do PWA não comprova reprodução, codecs ou desempenho. O monitor
usa o manifesto local e as políticas HTTP de cache. Respostas autenticadas e
mídia privada usam `no-store`. A aplicação opera sem Service Worker.

## 12. Compatibilidade observada

Os testes funcionais da Fase 06B usaram:

- Chromium 158 headless com GPU para H264/H265 HLS e WebRTC, pelo hostname HTTPS
  do reverse proxy;
- Chromium 158 normal para Picture-in-Picture, aba oculta e logout;
- H.264 1280x720 e H.265 704x480 em câmeras reais;
- WebRTC/WHEP e HLS com HLS.js 1.7.4;
- MediaMTX 1.21.4 com `hlsVariant: fmp4`;
- câmera com MAIN+SUB e câmera com apenas MAIN.

A grade usou `livedock-...-sub`, a maximização usou `livedock-...` e o retorno
voltou ao SUB. O fallback automático foi validado bloqueando WHEP: após a falha
de rede, o player abriu HLS e permaneceu em `readyState=4`, sem duplicar
conexões. O H265 WebRTC tocou no Chromium com GPU; sem GPU o navegador recusou
o codec e o HLS foi usado. PiP, aba oculta, fechamento do PiP, retorno à grade e
logout durante PiP passaram. Safari/HLS nativo não foi automatizado. Não há
transcodificação.

## 13. Solução de problemas

| Sintoma | Verificação |
|---|---|
| WebRTC fica em `Sinal indisponível` | A rede permite UDP na porta ICE? O navegador alcança o host do MediaMTX? Tente HLS. |
| HLS não inicia | O Server está ativo? A câmera está ativa e autorizada? O MediaMTX está reconciliado? |
| Vídeo com barras pretas | A proporção da origem difere da célula. O quadro completo é preservado. |
| Estatísticas vazias | O navegador pode não expor `getVideoPlaybackQuality` ou `getStats`; os valores aparecem após alguns segundos de reprodução. |
| Login expira durante o monitoramento | A página consulta a sessão a cada 20 s e encerra os players quando o Server responde `401`. |
| Server indisponível | Novas autenticações no MediaMTX são negadas. A página encerra os players após duas falhas de consulta. |

Consulte também [REVERSE-PROXY.md](REVERSE-PROXY.md) e
[SECURITY.md](SECURITY.md).

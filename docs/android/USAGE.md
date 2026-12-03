# LiveDock APP — guia rápido de uso

Este guia cobre o fluxo Standalone e o modo gerenciado da Fase 06. O fluxo
Standalone funciona sem LiveDock Server, conta, internet ou serviços de nuvem. O
modo gerenciado exige HTTPS e um LiveDock Server compatível. As câmeras são
acessadas pela rede local ou pela VPN já configurada.

## Cadastrar uma câmera

1. Abra o LiveDock APP. Sem sessão gerenciada, a tela inicial lista as câmeras
   Standalone.
2. Toque no ícone **Adicionar câmera**.
3. Informe o **Nome da câmera**.
4. No cartão **Stream principal (MAIN)**, informe a URL RTSP usada na reprodução
   individual e na maximização, por exemplo `rtsp://servidor:8554/main`.
5. No cartão **Stream secundário (SUB)**, informe a URL usada na grade e no
   fallback, por exemplo `rtsp://servidor:8554/sub`.
6. Se cada origem exigir autenticação, preencha **Usuário** e **Senha** no
   cartão correspondente. Use **Mostrar senha** para conferir o texto digitado.
   Os campos são opcionais.
7. Toque em **Salvar câmera**.

MAIN e SUB são independentes. A câmera pode ter apenas MAIN ou apenas SUB; pelo
menos um stream é obrigatório.

A URL não deve conter usuário ou senha embutidos. Use os campos próprios. São
aceitos endpoints de câmeras IP, NVR/DVR, Frigate, go2rtc, MediaMTX e outros
servidores RTSP compatíveis. Não há descoberta automática ou ONVIF.

Cadastrar uma câmera não abre conexão. A sessão só começa quando você abre a
câmera ou a grade.

## Editar nome, endpoint e credencial

- Para alterar apenas o nome, abra **Editar**, mude o nome e salve. A credencial
  existente é preservada.
- Alterar a URL de um stream invalida a credencial anterior daquele stream. O
  aplicativo pede uma nova senha ou a remoção da credencial. Isso evita
  reutilizar uma senha em outro destino.
- **Remover a credencial** apaga somente a credencial daquele stream.
- **Remover o stream MAIN/SUB** exclui o endpoint e a credencial, desde que
  outro stream permaneça.
- A senha armazenada nunca é exibida no campo. A tela de edição usa proteção
  contra captura de tela.

## Reproduzir

- **Standalone e Servidor:** o cabeçalho identifica o ambiente. Standalone usa o
  título **Standalone**, ícone de câmera e o subtítulo de conexão direta. O modo
  gerenciado usa o título **Servidor**, ícone de servidor, o host, o dispositivo,
  a conta, a contagem na grade e o estado de conexão.
- **Individual:** toque em **Abrir** na linha da câmera. Usa MAIN quando
  disponível; se não houver, usa SUB. Se MAIN falhar, o app tenta SUB e retorna
  a MAIN de forma controlada quando ela voltar. Use **Reconectar**, **Parar** ou
  **Voltar** na barra superior.
- **Perfil temporário MAIN/SUB:** quando uma única câmera ocupa a tela (grade de
  layout 1, câmera maximizada ou tela individual), um controle compacto mostra o
  perfil efetivo (`MAIN ⇄`/`SUB ⇄`). Um toque alterna para o outro perfil. Se só
  houver um perfil, ele aparece sem a seta e desabilitado. A escolha é temporária:
  não altera o cadastro, não é enviada ao servidor, não é persistida e é
  descartada ao trocar de câmera/página, maximizar/restaurar ou sair da
  visualização. O padrão continua SUB na grade, MAIN na câmera individual e
  maximizada, e SUB ao restaurar. Se o SUB manual não tiver áudio, o MAIN pode
  ser usado temporariamente para o áudio e o app volta ao SUB ao silenciar.
  O controle só aparece no fullscreen quando os controles transitórios estão
  visíveis.
- **Grade:** selecione até 12 câmeras e toque em **Abrir grade**. Usa SUB quando
  disponível, com fallback para MAIN. A seleção e a ordem são salvas e
  reaparecem na próxima abertura. A grade abre em layouts de 1, 2, 4, 6, 9 ou 12
  posições; use o botão de layout na barra superior.
- **Seleção de câmeras:** toque em qualquer parte da linha ou no checkbox de
  48 dp para marcar/desmarcar. A linha escolhida recebe um verde discreto do
  LiveDock. **Abrir** é uma ação separada, com ícone de reprodução e texto, e é o
  único controle que abre a câmera individual; tocar na linha ou no checkbox não
  abre a reprodução. A seleção é por identidade: a grade gerenciada guarda a
  seleção ligada ao servidor, à conta e ao dispositivo, sem reutilizá-la em
  outra identidade.
- Câmeras removidas, desativadas ou não autorizadas saem da seleção efetiva
  quando o catálogo é atualizado; as demais são preservadas, sem substituição
  automática e sem abrir uma grade vazia.
- A capacidade visual do layout é separada dos players ativos. Em **Configurações**,
  escolha Econômico (2), Leve (4), Equilibrado (6, padrão), Desempenho (9) ou
  Avançado (12). O limite por página é o menor valor entre perfil e layout.
  Quando há mais de uma página,
  setas laterais de 56 dp e um indicador `1 de 4` aparecem sobre a grade; no
  fullscreen eles acompanham os controles transitórios. As setas ficam
  desabilitadas na primeira/última página e os controles somem quando há uma só
  página. Um swipe horizontal também troca de página: da direita para a esquerda
  avança e da esquerda para a direita retorna, inclusive no fullscreen com os
  controles ocultos. Movimentos pequenos, verticais ou nas bordas do sistema não
  paginam. Trocar de página libera os players anteriores, inicia somente os da
  página atual, desliga o áudio e restaura o perfil padrão. Posições sem câmera
  ficam inativas.
- **Dois toques** em uma câmera maximizam; a câmera troca para MAIN. Dois toques
  novamente, ou **Voltar à grade**, retornam ao mosaico, ao SUB e à página
  anterior. Um toque simples não maximiza: no fullscreen ele mostra/oculta os
  controles; no modo normal ele não altera a reprodução.
- A barra superior contém voltar, layout, tela cheia e o menu de ações:
  **Atualizar**, **Parar reprodução**, **Configurações da grade**, **Estatísticas**,
  **Volume** e **Sobre**. A barra inferior contém apenas paginação e
  estatísticas; o áudio fica no ícone pequeno de cada câmera e a barra é
  ocultada quando não há paginação nem estatísticas.
- **Tela cheia** oculta a barra, a barra inferior e as barras do Android. Um
  toque simples mostra/oculta os controles; o botão de sair ou Voltar retornam à
  grade. A imagem não recebe faixa preta de overlay; o ícone de áudio da câmera
  audível permanece pequeno no canto quando os controles estão ocultos. A
  bolinha de conexão de cada câmera continua visível no fullscreen quando
  **Mostrar indicadores** está ligado; desligar a preferência remove a bolinha.
  Tela cheia não bloqueia Home, Recentes ou as configurações do Android.
- **Configurações da grade** permitem layouts horizontal e vertical
  independentes, orientação automática/vertical/horizontal, nomes, indicadores,
  estatísticas, abrir em tela cheia, abrir a grade ao iniciar e proporção da
  imagem. Padrões: tela cheia ligada, nomes desligados, estatísticas desligadas,
  indicadores ligados, proporção FIT e abertura automática ligada. Valores já
  escolhidos pelo usuário são preservados. O nome da câmera continua disponível
  para streams que não trazem identificação na imagem.
- **Abertura automática (modo gerenciado):** ao iniciar o aplicativo, se houver
  sessão válida, catálogo atualizado e uma seleção salva, a grade abre sozinha
  respeitando a preferência de tela cheia. Sem seleção válida, abre a seção
  Servidor. Sem rede, a sessão é preservada e o app mostra o estado offline.
  A abertura vale para uma nova tarefa do aplicativo, mesmo que o processo
  anterior continue em memória: fechar a tarefa pelo menu Recentes e reabrir pelo
  ícone abre a grade. Sair da grade voluntariamente, voltar do segundo plano,
  girar a tela ou abrir outra tela da mesma tarefa não reabre a grade. Se a
  abertura inicial estiver offline, a sessão é preservada, o estado **Offline**
  aparece e a grade abre sozinha quando o servidor voltar a responder, sem exigir
  o botão **Atualizar**. A recuperação usa um callback de rede com debounce e a
  sincronização periódica como fallback, sem polling agressivo. O modo Standalone
  mantém a abertura automática como evolução futura.
- Cantos arredondados são padronizados em 10 dp para cartões, campos, botões,
  painéis, etiquetas e controles sobre o vídeo.
- O login gerenciado centraliza o cartão verticalmente na área disponível e
  continua rolável quando o teclado reduz a tela.
- O áudio começa desativado. Use o ícone de alto-falante por câmera/slot;
  somente uma câmera pode ter áudio ativo por vez. O volume fica no menu
  **Volume**, em um diálogo temporário, e não ocupa uma barra permanente sobre a
  imagem. Na grade, o app permanece no SUB quando ele tem áudio; se o SUB não
  tiver áudio e a câmera tiver MAIN, o slot troca temporariamente para MAIN.
  Silenciar devolve o slot ao SUB. Na câmera individual, MAIN é preservado; se o
  usuário escolher SUB manualmente e ele não tiver faixa, MAIN pode ser usado
  temporariamente para o áudio e o app volta ao SUB ao silenciar. Se não houver
  faixa compatível, o ícone fica desativado como **Sem áudio**.
- Na câmera individual, um toque simples no vídeo mostra/oculta a barra superior,
  sem interromper a reprodução.
- **Estatísticas** são opcionais e ficam desativadas por padrão. Quando
  habilitadas, mostram perfil, codec, resolução, FPS, descartes e reconexões sem
  exibir URLs, usuários ou senhas. O painel compacto fica no canto superior
  direito, com largura limitada à tela (até 300 dp), não cobre o botão de áudio
  nem o seletor MAIN/SUB e não intercepta os gestos do vídeo; em fullscreen
  aparece apenas com os controles transitórios.
- Ao sair da grade ou da câmera, os players são liberados. Ao voltar do segundo
  plano, o app recarrega o catálogo/credenciais e retoma a reprodução. Se uma
  câmera estava maximizada, o estado é restaurado somente quando a sessão e a
  autorização continuam válidas e a reprodução não foi parada explicitamente.
- Falhas de rede usam tentativas controladas; erros de autenticação,
  autorização, revogação ou codec são mostrados sem reconexão agressiva. Um
  erro 401/403 não troca automaticamente para o outro perfil MAIN/SUB.

O player usa Media3, RTP sobre TCP e o decoder de hardware disponível. RTSPS
não é suportado nesta versão e não é convertido silenciosamente para RTSP.
H.265 depende do decoder do dispositivo; quando um perfil alternativo existe, o
app tenta esse perfil antes de encerrar com uma mensagem. Suporte universal a
H.265 não é prometido.

## Excluir

Toque em **Excluir** e confirme. A câmera, suas origens e as referências na
grade são removidas. O banco e a chave do catálogo permanecem no aplicativo.

## Conectar ao LiveDock Server (modo gerenciado)

1. Na tela Standalone, toque em **Servidor**.
2. Informe o endereço HTTPS completo, por exemplo
   `https://livedock.example`.
3. Informe o usuário e a senha da sua conta no LiveDock Server.
4. Opcionalmente ajuste o nome do dispositivo.
5. Toque em **Conectar ao LiveDock Server**.

O APP valida o certificado, registra o dispositivo e recebe apenas as câmeras
autorizadas. A senha da conta não é armazenada. Quando já existe uma sessão
gerenciada, o APP abre diretamente a seção Servidor e reutiliza a sessão e o
catálogo em cache; não é necessário entrar novamente enquanto a sessão for
válida. O token e a credencial RTSP do dispositivo ficam cifrados no Android
Keystore.

- O cabeçalho mostra o servidor, o dispositivo, o usuário e o estado da conexão
  (conectado, sincronizando, offline ou atenção). O catálogo anterior permanece
  visível quando o servidor está temporariamente indisponível; a reprodução
  continua sujeita à autorização atual do Gateway e a restauração de uma câmera
  maximizada aguarda uma sincronização ao vivo, não o cache.
- **Atualizar** sincroniza o catálogo imediatamente.
- O catálogo também sincroniza ao abrir/retornar e a cada 60 segundos enquanto o
  modo gerenciado está ativo.
- **Abrir** reproduz uma câmera; as caixas de seleção permitem a grade de até 12
  câmeras, com o perfil de desempenho e a paginação descritos acima.
- **Abrir grade** é a ação principal da tela; o botão mostra a quantidade
  selecionada.
- Se o servidor remover uma permissão ou desativar uma câmera, o player afetado é
  encerrado e as demais câmeras continuam.
- **Desconectar** apaga a sessão, o catálogo e as credenciais gerenciadas e
  retorna ao Standalone. O catálogo Standalone não é alterado.
- Se o dispositivo for revogado no servidor, o APP volta à tela de conexão.

O modo gerenciado exige HTTPS com certificado válido. Em **Servidor → menu →
Conexão de vídeo**, escolha **HTTPS (HLS)** para usar somente a porta HTTPS
ou **RTSP (TCP)** para usar também a porta de mídia do gateway. **Entenda as
diferenças** descreve latência, firewall, VPN e proxies. A escolha é salva por
instalação. O padrão segue em RTSP até homologar o novo transporte. A troca
para RTSP exige seleção explícita. RTSP convencional trafega em texto claro,
portanto use LAN confiável ou VPN. Standalone usa RTSP direto.

O Server revalida cada playlist e segmento HLS. O APP usa reprodução nativa,
mantém MAIN/SUB e libera os players ocultos. Segmentos já recebidos podem
continuar no buffer por um curto período após o bloqueio de novos segmentos.

## Sobre e privacidade

A opção **Sobre** está disponível na lista Standalone, na tela Servidor, na
grade e na câmera individual. Mostra um resumo do APP, a versão instalada, o
autor `Vitor Faustino`, a licença Apache 2.0 e o endereço planejado
`https://github.com/vitorgfaustino/livedock`. O endereço será ativado antes da
publicação pública autorizada.

As telas de conexão, reprodução individual e grade mantêm `FLAG_SECURE`. As
estatísticas opcionais não exibem URLs, usuários, senhas ou tokens.

## Wallmount e Kiosk básico

Abra a grade e selecione **Configurações da grade → Wallmount**. Para abrir a
última grade ao iniciar o APP, habilite a abertura automática e a restauração
da seleção. O modo gerenciado sincroniza o catálogo antes de reproduzir. A
grade usa tela cheia. Para definir orientação, nomes, indicadores, perfil ou
rotação, use as opções da própria grade. A rotação aceita 15, 30, 60 ou 120
segundos e pausa ao maximizar ou sair do primeiro plano.

Com o bloqueio ativo, toque em **Controles do Wallmount**. O PIN opcional
protege a saída, as configurações, o layout e a desconexão gerenciada. Configure
primeiro o bloqueio de tela do Android e escolha um PIN de 6 a 12 dígitos. Após
cinco erros, aguarde 30 segundos. Se esquecer o PIN, toque em **Recuperar** e
confirme o bloqueio de tela do Android para remover o PIN e criar outro.
Limpar dados do LiveDock pelo Android é último recurso e apaga dados locais.

**Fixar tela** usa a confirmação do Android quando disponível. Desafixe pelo
gesto ou pelos botões indicados pelo sistema antes de sair. Esse Kiosk básico
protege contra toques acidentais. A gestão corporativa do sistema exige
provisionamento à parte. Após reiniciar o tablet, desbloqueie e abra o APP para
retomar a configuração. A abertura da grade ocorre dentro do APP já iniciado.

## Limites desta fase

- MAIN/SUB implementados; a seleção automática por banda e a troca sem
  reiniciar a sessão não fazem parte desta fase.
- A recuperação do perfil preferido ocorre após estabilidade e pode causar uma
  breve interrupção quando ele ainda está indisponível; há cooldown para evitar
  oscilação.
- Layouts de 1, 2, 4, 6, 9 e 12 posições. Use até seis players por padrão.
  A capacidade real depende do dispositivo, da rede e do codec. Reduza o
  perfil se observar instabilidade.
- Ao voltar do segundo plano, a grade retoma a página atual e restaura a câmera
  maximizada quando a sessão, a autorização e a escolha do usuário continuam
  válidas. Uma parada explícita ou uma revogação não reinicia a reprodução.
- H.265 depende do decoder do dispositivo; Main10, câmeras reais e relays
  permanecem dependentes de homologação física.
- A atualização de APKs pelo LiveDock Server pertence à Alpha.3C e não está
  implementada.
- Sem painéis personalizados, rotação, grupos, ONVIF, Android TV, launcher,
  kiosk, M3U, multi-tenancy ou administração avançada de hardware.
- Um servidor gerenciado por dispositivo nesta fase.
- A homologação do modo gerenciado pela rede real depende de HTTPS/reverse proxy.
- O modo manual antigo de URL não é acessível pela tela inicial; use o cadastro
  do catálogo.

## Privacidade e segurança

- Endpoints e credenciais ficam cifrados com AES-256-GCM e uma chave do Android
  Keystore.
- Credenciais são isoladas por origem; não há fallback global.
- URLs, usuários e senhas não são gravados em logs do aplicativo.
- O RTSP do protótipo não usa TLS. Use uma VPN ou uma rede confiável para o
  tráfego sensível.
- O modo gerenciado usa HTTPS com validação de certificado; não há fallback para
  HTTP nem TrustManager permissivo.
- As telas de conexão, reprodução individual e grade usam `FLAG_SECURE`.
- Não desinstale nem limpe os dados do aplicativo para "reconectar": isso
  apagaria o catálogo e as credenciais locais.

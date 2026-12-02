# Fase 01A — Segurança do CamDeck APP

Revisão defensiva de código e dos manifests mesclados de debug e release-test
em 25/11/2026. A avaliação de aplicabilidade usa o código atual, a documentação
do Android e o grafo de dependências do build. Autenticação, captura de tela,
Keystore e transferência entre dispositivos ficam para validação em Android
autorizado.

## Manifest, permissões e fronteiras

| Superfície | Evidência nos dois manifests mesclados | Avaliação |
|---|---|---|
| `MainActivity` | Exportada com filtro `MAIN`/`LAUNCHER`. | A abertura externa mostra a UI. A entrada de URL vem do campo local. O código revisado não lê extras, dados de Intent ou deep links e não inicia conexão ao abrir. |
| `MultiActivity` | `exported=false`, sem filtros. | A tela é aberta pelo botão Grade. As URLs vêm do campo local. |
| AndroidX Startup | `InitializationProvider`, `exported=false`. | Inicializa EmojiCompat, Lifecycle e ProfileInstaller. O provider é interno e tem autoridade derivada do pacote. |
| ProfileInstaller | `ProfileInstallReceiver`, exportado, protegido por `android.permission.DUMP`. | Componente transitivo, restrito a emissores com a permissão privilegiada. O app não implementa comandos de configuração, URL ou leitura de credenciais nesse receiver. |
| Permissões | `INTERNET` declarada pelo app. `ACCESS_NETWORK_STATE` e permissão própria de dynamic receiver com proteção `signature` chegam pelo merge. | Acesso a rede e estado de conectividade. O APK não solicita `DUMP`, câmera, microfone ou armazenamento externo. |
| Serviços e arquivos | Sem serviços, FileProvider, filtros `VIEW` ou rotas administrativas no Manifest final. | Configuração e credenciais ficam no sandbox. Debug tem `debuggable=true`. O release-test não tem essa flag, mas usa a chave debug. |

Os pontos de entrada observados para configuração e reprodução são ações
locais. O protótipo não expõe dados por Intents. O resultado descreve a
superfície estática e o Manifest empacotado.

## Credenciais e armazenamento

- `CredentialStore` usa preferências privadas `homepanel_credentials` e
  alias estável `homepanel_rtsp_credentials`. A chave AES-256 é criada no
  provedor `AndroidKeyStore` para cifrar e decifrar em GCM sem padding.
  A cifragem inicializa um `Cipher` novo sem fornecer IV. Usa o IV gerado
  pelo provedor e grava `Base64(IV):Base64(ciphertext+tag)`. A
  decifragem usa tag de 128 bits. O código não solicita StrongBox,
  autenticação biométrica ou vínculo ao desbloqueio. A implementação
  física da chave e a unicidade dos IVs no dispositivo não foram medidas.
- `load()` usa o par completo e limpa as preferências se a leitura ou a
  decifragem lançar exceção. Se só um campo existe, devolve par vazio.
  `clear()` remove ciphertexts e preserva a chave. Uma chave ausente pode
  ser recriada e tornar o ciphertext anterior irrecuperável. Para chave
  invalidada que continua presente, não há recuperação explícita.
  `save()` agora sinaliza falha no ciframento ou na preparação da
  operação. `apply()` grava de forma assíncrona. URL e par cifrado
  permanecem em arquivos e operações separados, sem garantia de
  atualização atômica entre ambos.
- `homepanel` armazena URL com esquema, autoridade sem userinfo e caminho
  codificado, além da preferência TCP. Query e fragmento são descartados.
  O caminho e o destino ficam em texto aberto nesse arquivo privado.
  Um segredo embutido no caminho permanece sensível. A validação JVM
  cobre esse formato de armazenamento. A leitura dos campos e a
  construção da URI de playback continuam usando `android.net.Uri`.
- Os quatro campos de URL, usuário e senha usam `saveEnabled=false`;
  `importantForAutofill=no` permanece. A tela principal restaura o que
  foi persistido pela aplicação. Rascunhos de edição e a lista da grade
  precisam ser digitados novamente após recriação. O tipo
  `textPassword` mascara a senha na tela. IME, acessibilidade autorizada,
  capturas e memória do processo têm outros limites.
- A grade carrega um único par em `onCreate`. Com usuário salvo,
  `buildUri` aplica esse par a cada origem informada e substitui userinfo
  por slot. Isso pode enviar credenciais a destinos de outra fronteira de
  confiança. Confirmação do envio depende do servidor e da autenticação em uso.
  A tela principal também pré-preenche as credenciais ao editar o destino.
  A política de escopo por origem e a transição de instalações existentes
  precisam de decisão antes de distribuição, especialmente para grades
  com destinos independentes.
- O Manifest mantém `allowBackup=false`. `data_extraction_rules.xml`
  exclui todos os domínios declarados no esquema Android 12 para cloud
  backup e transferência entre dispositivos. A regra foi empacotada nas
  duas variantes. A aplicação efetiva por serviços de migração OEM
  permanece sujeita a testes. [Regras de backup Android](https://developer.android.com/identity/data/autobackup),
  [mudanças no Android 12](https://developer.android.com/about/versions/12/behavior-changes-12#backup-restore).

## Rede, logs e diagnósticos

RTSP usa a origem indicada na UI. A grade força RTP intercalado sobre TCP.
A tela individual seleciona TCP por padrão e permite desmarcá-lo. Nenhuma
allowlist restringe os destinos à LAN. `usesCleartextTraffic=true` mantém a
compatibilidade. TCP não cifra o controle nem o vídeo. Media3 documenta
BASIC e DIGEST para RTSP. BASIC em transporte aberto expõe credenciais a
quem possa observar a rede. DIGEST não protege os frames nem todos os
metadados. [RTSP no Media3](https://developer.android.com/media/media3/exoplayer/rtsp).

A interface aceita o prefixo `rtsps`. O app usa o mesmo `RtspMediaSource`, sem
socket TLS configurado, certificados próprios ou relaxamento de validação.
RTSPS e a política de certificados não foram homologados. O app não
implementa telemetria, publicidade, serviço de terceiros, CDN, Firebase ou
GMS obrigatório. O grafo e o Manifest foram inspecionados. O tráfego efetivo
das bibliotecas, do sistema e do OEM depende de observação em laboratório.

Os logs de conexão próprios passaram a omitir destino e URL. Os handlers de
erro registram código e classe da causa. As métricas incluem nome de decoder,
resolução, FPS, frames, durações e estado. O buffer visual tem limite e
também existe logcat. A auditoria não confirma as mensagens emitidas pelas
bibliotecas e pelo sistema em todas as condições. Diagnósticos devem ser
revisados antes de compartilhamento.

## Inventário de dados

| Dado | Entrada e processamento | Persistência e saídas |
|---|---|---|
| URL da origem | Campo individual ou lista. URI no processo, configuração do Media3 e sessão RTSP. | Última URL individual sanitizada em preferências. Lista de grade em memória. O destino é usado na rede. O log de conexão próprio omite URL. |
| Usuário e senha | Campos, userinfo e Keystore. Par em memória e autenticação RTSP conforme servidor. | Preferências armazenam ciphertext/IV. O transporte RTSP aberto pode expor dados a observadores da rede. |
| Preferências locais | Seleção TCP e última origem individual. | SharedPreferences privada. Ausência de exportador de configuração. |
| Identificadores | Os valores persistentes identificados são identificadores internos de pacote, chave e preferências. | O app não coleta serial, MAC, SSID, identificador de publicidade ou identificador de dispositivo. |
| Diagnósticos | Codecs, eventos de reprodução e tempo. | Texto em memória e logcat. Sem envio implementado no app. |
| Frames e metadados | Entrada por RTP/RTSP. Decodificação via MediaCodec e renderização em SurfaceView. | Buffers do pipeline e tela. Sem gravação do vídeo ou exportação implementada. |
| Screenshots e recentes | Captura pode ocorrer pelo sistema ou apps autorizados conforme o dispositivo. | O protótipo ainda carece de política de captura e recentes para a tela e as superfícies. |

## Insumos para Privacy Mode

O MVP exige o modo ativado por padrão. O proprietário ainda precisa definir
quais superfícies e sessões ele cobre, regras de exportação, exceções de
assistência, casting e acesso remoto. A Fase 01A endurece backup, logs e estado
dos campos como controles básicos.

- `FLAG_SECURE` é candidato para screenshots, projeção de tela e displays
  não seguros. Validar por API e fabricante e avaliar múltiplas janelas e
  Android TV. [Proteção de atividades](https://developer.android.com/security/fraud-prevention/activities).
- `Activity.setRecentsScreenshotEnabled(false)` está disponível desde
  API 33 e trata apenas recentes. Para API 31 e 32, avaliar política de
  janela e visualização em segundo plano. [Referência Activity](https://developer.android.com/reference/android/app/Activity#setRecentsScreenshotEnabled(boolean)).
- `SurfaceView.setSecure(true)` deve ser aplicada antes de anexar a
  superfície à janela. Avaliar grade, maximização, renderização e displays
  seguros em conjunto com a flag da janela. [Referência SurfaceView](https://developer.android.com/reference/android/view/SurfaceView#setSecure(boolean)).
- `HIDE_OVERLAY_WINDOWS` e `setHideOverlayWindows` podem restringir
  overlays a partir da API 31. Avaliar impacto em acessibilidade e UX.
  [Proteção contra overlays](https://developer.android.com/security/fraud-prevention/activities).
- Definir escopo de credencial por origem, revogação de sessões na TV,
  comportamento em dispositivo compartilhado, M3U com permissões por
  câmera, exportação explícita sem segredos e destinos de rede autorizados.
  Testar IMEs e formas de provisionamento compatíveis com controle remoto.
- Controles do sandbox têm a fronteira do sistema operacional. Root, SO
  comprometido, firmware malicioso e captura física ou por hardware podem
  contornar proteções da aplicação.

A tabela de achados, com estados e fases, está no
[relatório da Fase 01A](../audits/PHASE-01A-ANDROID-AUDIT.md).

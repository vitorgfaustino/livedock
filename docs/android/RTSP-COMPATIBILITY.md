# Compatibilidade RTSP

A versão efetiva do Media3 ExoPlayer RTSP nesta fase é **1.4.1**. A aplicação
usa o player existente, com a decodificação MediaCodec e as opções de
transporte RTP da 01B. TCP intercalado e UDP são opções para o vídeo RTP.
O controle RTSP da versão fixada usa TCP em claro.

| Protocolo | Autenticação | Suporte na biblioteca | Limites |
|---|---|---|---|
| RTSP | Sem usuário e senha | Sim | Transporte sem proteção de confidencialidade ou identidade do servidor |
| RTSP | Basic | Sim, por desafio `WWW-Authenticate` | Base64 é reversível. Usuário e senha ficam expostos a observadores da conexão |
| RTSP | Digest | Sim, variante MD5 legada do RFC 2069 | O vídeo, a sessão e os metadados continuam em claro. Recursos de Digest moderno, como qop e SHA-256, ficam fora do contrato desta versão |
| RTSP | Outros esquemas | Fora da implementação consultada | Desafios incompatíveis ou malformados recebem tratamento de falha quando o Media3 retorna diagnóstico específico |
| RTSPS | Qualquer | Sem TLS efetivo no código da versão fixada | O LiveDock rejeita a origem antes de abrir o socket e conserva o esquema informado |

A [documentação do Media3](https://developer.android.com/media/media3/exoplayer/rtsp)
descreve Basic e Digest. A versão fixada faz uma reapresentação após
o primeiro desafio quando há credenciais, prefere Digest dentre desafios
reconhecidos e sinaliza 401 posterior. A URI é interpretada pelo Media3
depois da validação no LiveDock. A combinação aceita pela aplicação limita
usuário e senha a 57 bytes UTF-8 somados com o separador, para conservar
uma linha Basic com o Base64 usado pela versão pinada. A versão usa
dois-pontos como delimitador após decodificar userinfo e usa arroba ao
removê-lo. O LiveDock rejeita esses casos ambíguos e rejeita aspas e barra
inversa no nome de usuário que vai no cabeçalho Digest. Espaços internos,
mais, porcentagem e dois-pontos na senha usam codificação de URI. A
compatibilidade dos caracteres é coberta pelos casos descritos no
[relatório da fase](../security/PHASE-01C-RTSP-SECURITY.md).
[Cliente](https://github.com/androidx/media/blob/1.4.1/libraries/exoplayer_rtsp/src/main/java/androidx/media3/exoplayer/rtsp/RtspClient.java),
[autenticação](https://github.com/androidx/media/blob/1.4.1/libraries/exoplayer_rtsp/src/main/java/androidx/media3/exoplayer/rtsp/RtspAuthenticationInfo.java),
[parsing](https://github.com/androidx/media/blob/1.4.1/libraries/exoplayer_rtsp/src/main/java/androidx/media3/exoplayer/rtsp/RtspMessageUtil.java).

## Limite da sessão

A política do socket limita host e porta configurados, rejeita respostas
3xx antes de o Media3 processá-las e valida cada destino enviado no canal
de controle. Requisições agregadas usam o endpoint exato. SETUP permite
o endpoint ou uma pista descendente no mesmo esquema, host e porta, com a
mesma query. Uma pista irmã, outro host, query diferente, ou outro esquema
encerra a sessão. A regra pode recusar câmeras que anunciam pistas fora
dessa estrutura ou que dependem de redirecionamento, extensão de sessão
ou requisição de controle iniciada pelo servidor. As mídias intercaladas
passam como bytes de RTP/RTCP. Este controle depende dos limites de uma
mensagem por escrita no Media3 1.4.1 e deve ser revalidado ao atualizar.
[Canal RTSP](https://github.com/androidx/media/blob/1.4.1/libraries/exoplayer_rtsp/src/main/java/androidx/media3/exoplayer/rtsp/RtspMessageChannel.java),
[resolução de pistas](https://github.com/androidx/media/blob/1.4.1/libraries/exoplayer_rtsp/src/main/java/androidx/media3/exoplayer/rtsp/RtspMediaTrack.java).

## RTSPS

O `getSocket` de `RtspClient` passa host e porta a uma `SocketFactory`
e a fábrica padrão usa `SocketFactory.getDefault()`. A API de playback
RTSP não inicia handshake TLS para o esquema RTSPS. Assim, cadeia,
validade, hostname, autoridades privadas, certificados autoassinados e
falhas de handshake ainda não formam uma funcionalidade do LiveDock. O app
bloqueia RTSPS e nunca converte automaticamente a URL para RTSP.
[Cliente](https://github.com/androidx/media/blob/1.4.1/libraries/exoplayer_rtsp/src/main/java/androidx/media3/exoplayer/rtsp/RtspClient.java),
[fábrica](https://github.com/androidx/media/blob/1.4.1/libraries/exoplayer_rtsp/src/main/java/androidx/media3/exoplayer/rtsp/RtspMediaSource.java).

A decisão da 01C manteve o Media3 1.4.1 como motor de reprodução naquela fase.
A Fase 06A atualizou para Media3 1.8.0 por suporte a Aggregation Packet H265.
RTSPS segue indisponível e sem homologação. A aplicação bloqueia o esquema
antes de abrir uma conexão e não faz downgrade para RTSP. Essa limitação
não bloqueia o MVP enquanto esses controles forem preservados.

## H.265/HEVC na Fase 01D

O Android declara `c2.allwinner.hevc.decoder` como hardware/vendor, Main 5.2,
até 1920x1072 e 16 instâncias. O Media3 1.4.1 recebeu H.265 Main 8 bits por
RTSP/TCP em uma fixture local, com VPS/SPS/PPS no SDP e em banda e início em
IDR. O tablet decodificou 854x480 e 1280x720 a 6 FPS no decoder de hardware,
com primeiro frame em 950 ms e 829 ms, respectivamente. Uma grade de três
H.264 720p mais um H.265 720p permaneceu 120 s com 0 drops, 0 erros e 0
reconexões.

A câmera H265 real da Fase 06A usa RTP Aggregation Packets e falhou no
`RtpH265Reader` 1.4.1 com `UnsupportedOperationException`. O Media3 1.8.0
implementa `processAggregationPacket` e reproduziu 704x480 em hardware,
individualmente e em grade.

Isso demonstra a stack com uma fixture conformante; **não homologa** todas as
câmeras H.265 nem o endpoint histórico que falhou na Fase 03C. A Fase 01E não
teve uma origem H.265 real autorizada; o cenário E07 permanece **NOT TESTED**. Main10, perfis
acima do declarado, parâmetros apenas fora de banda e o comportamento de cada
relay continuam sem homologação. O app mantém RTSP/TCP e não habilita fallback
permanente para software. Uma tentativa de relay HEVC por MediaMTX a partir de
MP4 em loop foi descartada porque o próprio FFmpeg do host perdeu referências;
ela não foi usada como evidência de incompatibilidade do aplicativo. Detalhes e
limitações estão em [PERFORMANCE.md](PERFORMANCE.md) e no
[relatório da Fase 01D](../audits/PHASE-01D-PERFORMANCE.md).

Em instalações com VPN, o túnel pode proteger o trecho de rede que
encaminha o tráfego RTSP. O RTSP convencional permanece em claro nos
trechos fora do túnel. O suporte a RTSPS será reavaliado em atividade
própria, com TLS efetivo, validação da cadeia e do hostname e testes de
falha de confiança.

O reference Android tablet reproduziu H.264 com RTP intercalado em origens anônima, Basic e
Digest com o release-test 01C. Os detalhes e as limitações estão na
[matriz de segurança da 01C](../security/PHASE-01C-RTSP-SECURITY.md).

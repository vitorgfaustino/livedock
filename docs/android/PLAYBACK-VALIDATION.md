# LiveDock APP: homologação do motor de reprodução

**Estado:** documento histórico das Fases 01A–02B; Alpha.3A (2026-11-27) alterou
a política de reprodução e está registrada em
[ALPHA-03A-PLAYBACK.md](../audits/ALPHA-03A-PLAYBACK.md).
**Dispositivo de referência:** reference Android tablet (referência), Android 12/API 31.
**Aplicativo histórico:** LiveDock APP `0.1.0-alpha.2` (versionCode 2), pacote
`net.homepanellite.app` nas seções antigas. A identidade atual é
`app.livedock.android` (Fase 07E) e a árvore atual é `0.1.0-alpha.3`
(versionCode 3, candidato de desenvolvimento não assinado).
**Motor:** AndroidX Media3 1.8.0 (Fase 06A), MediaCodec, RTSP/TCP, SurfaceView.

Este documento consolida a homologação do motor de reprodução das Fases 01A,
01B, 01C, 01D, 01E e do uso pelo catálogo na 02B. Ele **não** declara o MVP
completo e não substitui a homologação física da Alpha.3A.

## Alpha.3A (2026-11-27)

A Alpha.3A executou 103 testes JVM, lint com 0 erros e 102 avisos, build debug e
release não assinado. No tablet `P80T_EEA`, o APK debug autorizado foi validado
com fontes sintéticas locais (MediaMTX 1.21.4, FFmpeg, fixture HEVC do projeto e
`adb reverse`): H.264 individual/grade, H.265 individual/grade via fixture
Annex B, áudio individual/exclusivo, SUB com áudio, SUB→MAIN por áudio, retorno
ao SUB, maximizar/restaurar, falha isolada, fallback, recuperação preferencial,
segundo plano, FLAG_SECURE e 401/403 terminais sem fallback. O relay H.265 do MediaMTX não foi usado para julgar
o app por erro de referência também no decoder independente do host. Managed
físico e expiração completa do cooldown ficaram bloqueados/pendentes. O package
oficial Alpha.2 permaneceu intocado. Ver
[ALPHA-03A-PLAYBACK.md](../audits/ALPHA-03A-PLAYBACK.md).

---

## 1. Arquitetura atual

| Componente | Papel |
|---|---|
| `CameraListActivity` | Lista o catálogo, cadastra, edita, exclui e seleciona câmeras para a grade |
| `CameraEditActivity` | Edita nome, endpoint e credencial com `FLAG_SECURE` e modos explícitos |
| `MainActivity` | Reprodução individual do catálogo; preserva watchdog, reconexão e diagnóstico |
| `MultiActivity` | Grade de layouts 1/2/4/6/9/12 com até 6 players ativos e paginação; player, superfície e watchdog independentes |
| `PlaybackRecovery.kt` | Limites, decisão de recuperação, backoff e estabilidade |
| `RtspSession` / `RtspSocketPolicy` | Sessão RTSP, transporte TCP e política de destino |
| `StandaloneRepository` | Resolve endpoint e credencial por origem do catálogo SQLite v1 |
| `CredentialStore` | Fluxo manual legado, isolado do catálogo da Fase 02B |
| Media3 ExoPlayer | RTSP, RTP, MediaCodec e renderização em SurfaceView |

Cada slot tem um `ExoPlayer`, uma `SurfaceView`, um watchdog e um backoff
próprios. Não há serviço de benchmark exposto, telemetria externa, GMS
obrigatório, FFmpeg no APK ou decodificação por software como fallback
automático.

---

## 2. Protocolos e transporte

| Item | Situação |
|---|---|
| RTSP anônimo | Homologado nas fixtures |
| RTSP Basic | Homologado na Fase 01C e revalidado na 01E quando executado |
| RTSP Digest | Homologado na Fase 01C, perfil MD5 legado |
| RTP/TCP intercalado | Caminho usado nos testes |
| RTP/UDP | Não homologado nesta fase |
| RTSPS | Bloqueado antes da conexão; sem TLS efetivo no Media3 1.4.1 |
| Redirecionamentos | Rejeitados pela política de destino da 01C |

O RTSP continua em claro. Uma VPN pode proteger o trecho que ela encaminha, mas
não altera o contrato do protocolo.

---

## 3. Codecs e decoders

| Codec | Decoder | Estado |
|---|---|---|
| H.264/AVC Main 8 bits | `c2.allwinner.avc.decoder` | Homologado nas fixtures e grades |
| H.265/HEVC Main 8 bits | `c2.allwinner.hevc.decoder` | Funcional nas fixtures; câmera real não homologada |
| H.264 software | `c2.android.avc.decoder` | Não usado como fallback principal |
| H.265 software | `c2.android.hevc.decoder` | Não usado como fallback principal |

O Android declara 16 instâncias concorrentes para os decoders de hardware, mas
a evidência local mostra limites práticos de CPU, temperatura e memória antes
desse número.

---

## 4. Autenticação, credenciais e logs

- Credencial vinculada ao endpoint completo; sem fallback global.
- AES-256-GCM com IV do provedor, tag de 128 bits e AAD com versão, identidade
  e endpoint.
- Chave no Android Keystore com alias preservado; registros legados isolados.
- Basic e Digest homologados na 01C.
- 401 conclusivo suspende o slot afetado; falhas transitórias usam backoff.
- URLs persistidas sem userinfo, query ou fragment.
- Logs do LiveDock não exibem URL autenticada, usuário ou senha.
- RTSPS é rejeitado antes de abrir socket.

---

## 5. Recuperação e watchdog

| Situação | Limite |
|---|---:|
| Intervalo de verificação | 2 s |
| Sem primeiro frame | 30 s |
| Buffering após o primeiro frame | 15 s |
| Sem novos frames | 10 s |
| Estabilidade para resetar backoff | 30 s |
| Backoff | 2, 4, 8, 16 e 30 s |
| Máximo de reconexões pendentes por slot | 1 |

Cada slot mantém a própria sessão e o próprio backoff. `stopAll`, `onStop` e
`onDestroy` removem callbacks. A recuperação automática indefinida para falhas
transitórias é princípio de produto; erros conclusivos de autenticação não
reconectam em loop.

---

## 6. Ciclo de vida e recursos

> **Atualização Alpha.3A:** o comportamento abaixo é histórico. A partir da
> Alpha.3A, `onStop` libera players/decoders, `onResume` recarrega o
> catálogo/credenciais e retoma a reprodução; nada reproduz oculto em segundo
> plano. A restauração após maximizar usa stagger de 700 ms.

- `onStop` da grade executa `stopAll()` e remove `FLAG_KEEP_SCREEN_ON`.
- Maximizar mantém o player selecionado e libera os demais.
- Restaurar recria os slots liberados, sem escalonamento adicional.
- `onDestroy` remove callbacks e libera players.
- A reprodução individual não retoma automaticamente após segundo plano; o
  usuário reconecta.
- Não há retenção estática de players, superfícies ou callbacks.

A recriação de Activity e a liberação após os soaks são avaliadas na Fase 01E.
O comportamento de retomada automática configurável pertence à Fase 02.

---

## 7. Capacidade observada

Resultados da Fase 01D, H.264 Main 8 bits, 6 FPS, RTP/TCP:

| Configuração | CPU média (1 núcleo) | PSS médio | Temp. máxima | Classificação 01D |
|---|---:|---:|---:|---|
| 1x 720p6 | 18,53% | 24,2 MiB | 47,8 °C | FUNCTIONAL |
| 2x 720p6 | 27,34% (mediana) | 25,1 MiB | 49,7 °C | VALIDATED em 3x120 s |
| 3x 720p6 | 53,02% | 28,3 MiB | 55,8 °C | FUNCTIONAL |
| 4x 720p6 | 59,13% | 31,1 MiB | 58,2 °C | VALIDATED em 120 s + 10 min |
| 4x 360p6 | 49,86% | 29,3 MiB | 55,2 °C | FUNCTIONAL |
| 6x 360p6 | 63,76% | 29,6 MiB | 60,2 °C | FUNCTIONAL |
| 6x 720p6 | 84,41% | 32,1 MiB | 66,3 °C | FUNCTIONAL; máximo observado |

Fase 01E, soaks de 30 min:

| Configuração | Duração | CPU média / p95 / pico | PSS início→fim (máx.) | Temp. máxima | Drops / erros / reconex. | Classificação |
|---|---:|---:|---:|---:|---|---|
| 2x 720p6 | 1.799,3 s | 32,42% / 50,86% / 59,45% | 24,0→27,7 (28,1) MiB | 53,8 °C | 4 / 0 / 0 (22.265 acumulados) | VALIDATED 30 min |
| 4x 720p6 | 1.801,0 s | 51,84% / 67,72% / 83,56% | 30,9→36,1 (43,3) MiB | 66,1 °C | 5 / 0 / 0 (44.600 acumulados) | VALIDATED com ressalva de memória |
| 6x 360p6 | 1.799,6 s | 60,31% / 72,29% / 108,06% | 31,1→44,5 (51,7) MiB | 67,3 °C | 16 / 0 / 0 (66.861 acumulados) | FUNCTIONAL, não recomendado contínuo |

CPU de 100% = um núcleo. O reference Android tablet tem quatro núcleos; 100% de um núcleo
equivale a 25% da capacidade agregada nominal, sem representar disponibilidade
real. Os soaks de 30 min da Fase 01E estão registrados acima.

---

## 8. Testes por fase

| Fase | Cobertura | Resultado |
|---|---|---|
| 01A | Auditoria, testes JVM, lint, build | 23 testes; correções de segurança e reprodução |
| 01B | Watchdog, reconexão, ciclo de vida, T01–T13 | 11 PASS, 1 parcial, 1 bloqueado; soak de 10 min |
| 01C | Credenciais por origem, AES-GCM, Basic/Digest, RTSPS | 33 testes JVM; 17 cenários em dispositivo; 2 TLS bloqueados |
| 01D | Capacidade, resolução/FPS, H.265 sintético, restauração | 2/4 validadas; 6 máximo observado; soaks de 10 min |
| 01E | Soaks de 30 min, individual, Activity, conectividade, H.265 real | 2x/4x validados com ressalva; 6x360 FUNCTIONAL; E04/E05 PASS; E06 BLOCKED; E07 NOT TESTED |

---

## 9. Resultados da Fase 01E

| ID | Cenário | Resultado |
|---|---|---|
| E01 | 2x720p6, 30 min | VALIDATED; 4 drops (0,018%); 0 erros/reconexões; 53,8 °C |
| E02 | 4x720p6, 30 min | VALIDATED com ressalva de memória; 5 drops (0,011%); 66,1 °C |
| E03 | 6x360p6, 30 min | FUNCTIONAL; 16 drops (0,024%); PSS até 51,7 MiB; 67,3 °C; não recomendado contínuo |
| E04 | Reprodução individual | PASS em pacote isolado; Basic, HW, primeiro frame 1.577 ms; recuperação 2/4 s; credenciais não logadas |
| E05 | Recriação de Activity | PASS com limitação: players liberados, sem duplicatas; grade não retoma automaticamente |
| E06 | Perda de Wi-Fi do cliente | BLOCKED: sem rota bidirecional isolada; `adb reverse` é USB/loopback |
| E07 | H.265 real | NOT TESTED: nenhuma origem autorizada |
| E08 | Segurança | 33 testes JVM; Basic no E04; sem exposição de credenciais; controles 01C preservados |
| E09 | Liberação de recursos | PASS; PSS 28,1→23,9 MiB em 30 s; KEEP_SCREEN_ON ausente |
| E10 | Maximizar/restaurar | PASS em 2 e 4 câmeras; picos 48,9–52,9% e 66,5–69,8%; 0 drops/erros |

A elevação de PSS em E02/E03 não foi vazamento comprovado: após parar, caiu
para 29,3 MiB (E03) e 23,9 MiB (E09). Ainda assim, seis câmeras 360p6 não são
recomendadas para operação contínua até nova investigação. Os contadores de
frames incluem aquecimento/conexão inicial e a taxa usa `drops / rendered`.


## 10. Limitações ainda abertas

- Alpha.3A validou H.264/H.265/MAIN/SUB/áudio/recuperação/lifecycle/Privacy em
  hardware com fixtures sintéticas; Managed físico, Wi-Fi/VPN real, câmera real
  e expiração completa do cooldown continuam pendentes.
- H.265 com câmera real e Main10 não homologados.
- 4x/6x 1080p, 8/9/12 streams e 30 FPS em grade não testados.
- RTSP/UDP não homologado; o caminho testado é RTP/TCP.
- RTSPS indisponível e bloqueado.
- Soak de 30 min não é garantia de operação 24/7.
- Um único modelo de tablet foi testado.
- E06 real e E07 real permanecem bloqueado/não testado.
- A recriação de Activity foi testada em pacote debug isolado; a Alpha.3A
  implementa retomada no primeiro plano, ainda sem homologação física.
- 6x360p6 é FUNCTIONAL, não recomendado para operação contínua.
- Android TV, rotação, Privacy Mode completo e M3U ainda não implementados.
- O APK usa assinatura debug temporária.

## 11. Uso pelo catálogo na Fase 02B

A Fase 02B reutilizou este motor sem alterar buffers, watchdog ou políticas de
reconexão. A tela inicial `CameraListActivity` lista o catálogo, e
`CameraEditActivity` edita nome, endpoint e credencial com `FLAG_SECURE`.
`MainActivity` recebe uma câmera do catálogo e força RTSP/TCP; `MultiActivity`
recebe apenas os UUIDs selecionados e resolve cada origem.

Validação focada em 25/11/2026, com fixtures sintéticas H.264 Main 360p6,
Basic auth e `adb reverse`:

| Cenário | Resultado |
|---|---|
| Individual do catálogo | PASS; decoder de hardware; primeiro frame em 765–1.396 ms |
| Grade de 2 câmeras | PASS; primeiro frame em 640–858 ms e 647–781 ms; 0 drops no trecho curto |
| Grade de 1 câmera | PASS |
| Maximização/restauração | PASS; o outro slot foi liberado e reconectado |
| Interrupção da origem | PASS; watchdog do slot afetado, timeout de 30 s, backoff e recuperação; o outro slot seguiu estável |
| Credencial por origem | PASS; endpoint alterado removeu a associação; tentativa anônima recebeu 401 sem fallback |
| Seleção persistida | PASS após `force-stop` |

Não houve soak de 30 minutos nem rehomologação de 3/4/6 câmeras nesta fase. A
Fase 02B foi aprovada em 25/11/2026 e aguarda merge em `develop`. Os resultados
completos estão no
[relatório 02B](../audits/PHASE-02B-STANDALONE-CORE.md).

---

## 12. Próxima etapa

A próxima etapa prioritária é a **Fase 03 — MediaMTX Gateway**. Mainstream e
substream configuráveis, painéis e rotação avançados, retomada automática
configurável, avaliação de jitter, layouts de 9 e 12 câmeras, Privacy Mode,
M3U, Android TV, Launcher e Kiosk permanecem no backlog e não foram antecipados.
Este documento não declara homologação de câmeras reais, modo gerenciado ou
distribuição pública.

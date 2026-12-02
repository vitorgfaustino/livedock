# Fase 07E — Checklist de homologação física

**Estado:** executado no APK oficial `0.1.0-alpha.1` assinado com v3, no reference Android tablet
reference Android tablet, em 26/11/2026. Resultado: **homologado com ressalvas**; ver a seção 6.
O aplicativo legado `net.homepanellite.app` permaneceu instalado.

## 1. Pré-condições

- APK oficial assinado pelo proprietário, com o fingerprint
  `ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b`.
  Atendido: APK `5ec04540...`, v3, `EXPECTED_CERT_MATCH=yes`.
- `scripts/release/verify-release.sh` com `EXPECTED_CERT_MATCH=yes`.
  Atendido.
- `SHA256SUMS` e metadados da release conferidos. Atendido.
- Servidor `livedock-dev` disponível por LAN/VPN, com HTTPS válido.
  Parcial: o tablet não tinha rede ativa; foi usado túnel USB/HTTPS reversível.
- Conta de teste e câmeras autorizadas no ambiente de desenvolvimento.
  Atendido e removido ao final.
- Aplicativo legado `net.homepanellite.app` preservado e não desinstalado.
  Atendido.
- Tablet reference Android tablet com Android 12 / API 31, sem alteração de firmware.
  Atendido.

Não usar credenciais de produção. Não alterar firewall, VPN, DNS, proxy,
câmeras, virtualization host, container ou Server fora do escopo autorizado.

## 2. Instalação e identidade

| ID | Verificação | Evidência esperada |
|---|---|---|
| H01 | Instalar o novo pacote `app.livedock.android` | instalação separada; aplicativo legado continua instalado |
| H02 | Conferir `versionName 0.1.0-alpha.1`, `versionCode 1`, label LiveDock | `dumpsys package` ou tela de informações |
| H03 | Conferir assinatura do APK instalado | certificado SHA-256 oficial, não debug |
| H04 | Abrir Standalone sem dados | estado vazio e interface LiveDock |

## 3. Sessão gerenciada

| ID | Verificação | Evidência esperada |
|---|---|---|
| H05 | Login gerenciado por LAN/VPN com HTTPS válido | catálogo autorizado sincronizado |
| H06 | Fechar completamente o APP e reabrir | sessão restaurada sem novo login |
| H07 | Reiniciar o Android e abrir o APP | sessão, catálogo e seleção preservados |
| H08 | Deixar o Access Token expirar e sincronizar | renovação automática; nenhum novo login |
| H09 | Confirmar rotação do Refresh Token | sessão permanece válida após renovação |
| H10 | Derrubar Wi-Fi/VPN temporariamente | catálogo anterior permanece; sem logout |
| H11 | Reiniciar o Server temporariamente | reconexão automática; sem logout |
| H12 | Preservar seleção de câmeras após H06/H07/H11 | mesmas câmeras selecionadas, salvo remoção real |
| H13 | Revogar o dispositivo administrativamente | reprodução encerrada, sessão/catálogo/seleção limpos |
| H14 | Desconectar voluntariamente | chamada ao Server quando possível e limpeza local |

## 4. Reprodução

| ID | Verificação | Evidência esperada |
|---|---|---|
| H15 | Reprodução individual | MAIN selecionado; primeira imagem e estabilidade |
| H16 | Grade | SUB selecionado, sem usar MAIN por padrão |
| H17 | Áudio individual | áudio somente quando disponível e acionado |
| H18 | Mute e retorno ao SUB | sessão MAIN temporária liberada; grade volta ao SUB |
| H19 | Maximizar e restaurar | MAIN ao maximizar; SUB ao restaurar |
| H20 | Ausência de segredo em logs | sem URL autenticada, token, senha ou playback secret |

## 5. Privacidade e armazenamento

| ID | Verificação | Evidência esperada |
|---|---|---|
| H21 | Privacy Mode nas telas aplicáveis | telas protegidas; sem thumbnail/frame |
| H22 | `FLAG_SECURE` | `screencap`/gravação não capturam login, player ou grade |
| H23 | Instrumentação do store gerenciado | `result=PASS`; tokens/senhas ausentes em claro |
| H24 | Catálogo MAIN/SUB persistido | após reabertura/reinício, SUB continua disponível |

Comando preparado para H23, após instalação autorizada:

```bash
adb shell am instrument -w -e suite managed \
  app.livedock.android.debug.test/app.livedock.android.CredentialInstrumentation
```

## 6. Resultados da execução — 26/11/2026

**Artefato:** `livedock-app-0.1.0-alpha.1-release.apk`, 1.858.498 bytes,
SHA-256 `5ec0454005c20c25c6f748c85072afdb11c3dd30e6e79b37d1214d9eae9fd87d`.
Assinatura v3 válida; certificado oficial
`ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b`.
APK instalado byte-idêntico ao artefato verificado.

**Dispositivo:** reference Android tablet, Android 12 / API 31.
**Transporte:** o tablet estava sem rede ativa; o fluxo gerenciado foi validado
por `adb reverse` e túnel HTTPS reversível para o servidor de desenvolvimento.
O envio direto por LAN/VPN não foi executado. A configuração temporária do
Server foi restaurada e os túneis removidos ao final.

| ID | Resultado | Evidência |
|---|---|---|
| H01 | PASS | novo package instalado; `net.homepanellite.app` preservado |
| H02 | PASS | `versionName 0.1.0-alpha.1`, versionCode 1, label LiveDock |
| H03 | PASS | APK instalado com SHA-256 e certificado oficiais |
| H04 | PASS | Standalone abriu vazio, sem catálogo gerenciado |
| H05 | PASS com ressalva | login HTTPS e catálogo de 2 câmeras via túnel USB; LAN/VPN direta não testada |
| H06 | PASS | force-stop e reabertura restauraram sessão, catálogo e seleção 2/2 |
| H07 | PASS | reinício do Android restaurou sessão, catálogo e seleção 2/2 |
| H08 | PASS | expiração de Access Token forçada em dispositivo de teste; renovação automática |
| H09 | PASS | Refresh Token rotacionado e persistido |
| H10 | BLOCKED | sem Wi-Fi/VPN ativa no tablet; queda do túnel usada para testar recuperação |
| H11 | PASS | Server parado e reiniciado; catálogo anterior exibido e ressincronizado sem logout |
| H12 | PASS | seleção 2/2 preservada em H06/H07; revogação/desconexão limparam corretamente |
| H13 | PASS | dispositivo revogado; app voltou ao login e removeu sessão/catálogo |
| H14 | PASS | desconexão voluntária limpou dados locais e revogou o dispositivo no Server |
| H15 | PASS (H.264) / PARTIAL (H.265 individual) | H.264 MAIN individual 2560x1440 reproduziu; H.265 individual iniciou e estagnou na primeira tentativa |
| H16 | PASS | grade H.264 1280x720 + H.265 704x480 SUB, ~6 fps, 0 drops |
| H17 | PARTIAL | áudio MAIN AAC validado na grade (C1 16 kHz, C2 8 kHz); áudio individual não repetido isoladamente |
| H18 | PASS | mute retornou C1/C2 ao SUB; MediaMTX sem leitores MAIN |
| H19 | PASS | maximização alternou para MAIN; áudio e H.265 4K reproduziram; retorno/parada liberou players |
| H20 | PASS | logs sem URL autenticada, token, senha ou playback secret |
| H21 | PARTIAL | FLAG_SECURE ativo nas telas protegidas; especificação completa de Privacy Mode continua pendente |
| H22 | PASS | `screencap` da tela gerenciada retornou vazio; flag presente no código do player |
| H23 | PASS no debug | `ManagedSessionInstrumentation` retornou `result=PASS`; testa ciphertext, MAIN/SUB e seleção no package debug |
| H24 | PASS | SUB e seleção preservados após reabertura/reinício |

Testes adicionais:

- H.265 MAIN 4K em C2 maximizado: ~11 fps, áudio AAC 8 kHz, 5 drops em 147
  frames; funcional com ressalva de carga.
- Queda do túnel RTSP: players detectaram `buffering-30s`, reconectaram e
  voltaram a renderizar. O fallback permaneceu em MAIN após a recuperação em vez
  de retornar automaticamente ao SUB; não houve novo logout.
- Identidade visual: label LiveDock, tema grafite (`#0A0E11` e `#10161B`
  observados), ícone presente no launcher. Splash não foi capturado de forma
  confiável; portrait/landscape não foi revalidado nesta execução.
- Isolamento: Standalone permaneceu vazio enquanto o modo gerenciado exibia duas
  câmeras; a desconexão preservou o Standalone.
- Contas, dispositivos, chaves de teste e túneis foram removidos. `livedock-dev`
  foi restaurado à configuração anterior.

## 7. Encerramento

Registrar:

- data, operador e dispositivo;
- APK, SHA-256, fingerprint e versão instalada;
- resultados H01–H24 com PASS/FAIL/BLOCKED;
- logs sanitizados, sem credenciais ou URLs privadas;
- estado do aplicativo legado;
- pendências e decisão de rollback.

Não promover a release, publicar APK ou desinstalar o aplicativo legado sem
autorização específica do proprietário.

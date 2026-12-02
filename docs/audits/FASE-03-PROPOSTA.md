# Fase 03 (histórico) — Proposta de independência dos serviços Google

**Status:** documento histórico. O roadmap foi reordenado: a independência de
GMS/GSF passou para a Fase 04. Ver `docs/audits/FASE-04-PROPOSTA.md`.
**Base:** Fase 02 executada (`docs/audits/FASE-02-EXECUCAO.md`)

## 1. Objetivo

Reduzir a dependência de GMS/GSF e de conta Google, preservando o app HomePanel,
Home Assistant, câmeras RTSP/H.264/H.265 e a estabilidade do Android original.

Esta fase **não** remove firmware, não altera SELinux/verity, não faz root e não
desinstala aplicativos. A remoção de GMS/GSF é a última etapa, reversível.

## 2. O que já foi feito na Fase 02

- Play Store (`com.android.vending`) desabilitado.
- App Google/Pesquisa (`com.google.android.googlequicksearchbox`) desabilitado.
- Chromecast, mediahome, Wellbeing, Files e Bard desabilitados.
- Photos preservado por ser o visualizador padrão.
- GMS, GSF, verifier, setupwizard, WebView, Chrome, launcher, teclado e mídia
  permanecem habilitados.
- Nenhum pacote foi desinstalado.

## 3. Dependências atuais de GMS/GSF

| Dependência | Usa GMS? | Observação |
|---|---|---|
| Home Assistant companion | Sim para FCM; não para LAN/WebSocket | O app funciona local; push depende de FCM |
| Reolink | Provavelmente para push/conta | Evitar e usar RTSP nativo |
| AnyDesk | Pode usar FCM para push | Acesso remoto deve ser removido em produção |
| WebView | Atualizações via Play Store | Sem Play Store, atualização manual de APK |
| Chrome/WebAPK | Não exige GMS para abrir, mas usa conta | WebAPK de câmeras depende do Chrome |
| Play Protect/verifier | Sim | Perde verificação de apps |
| Conta Google | Sim | Sync, backup, Play, FCM |
| App HomePanel (futuro) | **Não** | Deve ser local por projeto |

## 4. Decisão recomendada

**Não desabilitar GMS/GSF até o app HomePanel e o player de câmeras estarem
homologados sem eles.** A ordem recomendada é:

1. concluir o MVP nativo (Fase 04) usando HA REST/WebSocket e RTSP local;
2. validar HA, câmeras, codecs e reconexão sem abrir apps Google;
3. remover o uso de conta Google pelo app (sem apagar a conta do usuário);
4. decidir se o WebView será atualizado manualmente;
5. somente então desabilitar `com.google.android.gsf` e
   `com.google.android.gms`, com rollback pronto.

## 5. Opções avaliadas

### Opção A — Manter GMS (menor risco)

- Mantém Play Protect, FCM, WebView updates e compatibilidade.
- Mantém processos e consumo de memória.
- Indicada se o tablet ainda for usado como tablet geral.

### Opção B — Desabilitar GMS/GSF após o MVP (recomendada para quiosque)

- Remove a maior fonte de processos persistentes.
- Perde FCM, Play Store, Play Protect, conta Google e atualizações automáticas.
- WebView e apps passam a ser atualizados manualmente por APK.
- Reversível com `pm enable` + reboot.

### Opção C — microG ou GMS alternativo

- Não recomendada nesta fase: exige signature spoofing, aumenta a superfície de
  ataque e não é necessária para um app local.
- Não será implementada sem uma fase e aprovação próprias.

## 6. Passos propostos (não executar agora)

1. **Mapa de dependências real**: abrir HA, Reolink e WebAPK sem GMS em um
   ambiente de teste; capturar crashes e funcionalidades perdidas.
2. **Atualização do WebView**: definir processo manual de APK assinado e
   compatível com Android 12/API 31.
3. **Conta**: o usuário decide se remove a conta Google do aparelho; nenhuma
   remoção automática.
4. **Desabilitar GSF e GMS** em janela separada, um por vez:
   ```bash
   adb shell pm disable-user --user 0 com.google.android.gsf
   # validar boot, launcher, HA, câmeras, WebView
   adb shell pm disable-user --user 0 com.google.android.gms
   # validar novamente
   ```
5. **Reboot controlado** e benchmark T+2/T+5/T+15, como na Fase 02.
6. **Rollback** imediato se houver crash loop, perda de WebView, HA ou câmeras.

## 7. Testes obrigatórios

- Boot completo e launcher.
- Wi-Fi e rede local.
- Home Assistant: dashboard, REST, WebSocket, reconexão.
- Câmeras: RTSP/H.264 e H.265, 1 e 4 streams.
- WebView: página local e página de teste.
- Teclado e toque.
- ADB.
- `logcat -b crash` sem crash loop.
- Verificar que GMS/GSF não voltaram após reboot.
- Medir CPU, PSS, MemAvailable, swap, zRAM, térmica e processos.

## 8. Riscos

| Risco | Impacto | Mitigação |
|---|---|---|
| App depende de FCM | Alto | usar WebSocket/local; aceitar perda de push |
| WebView sem updates | Alto | atualização manual planejada |
| Crash de apps que exigem GMS | Médio | testar antes; rollback |
| Perda de Play Protect | Médio | instalar apenas APKs conhecidos |
| Conta Google quebra | Médio | decisão do usuário; não apagar dados |
| Boot mais lento/instável | Alto | um pacote por vez; rollback |

## 9. Critérios de sucesso

- Nenhum processo GMS/GSF/Play Store em estado estável.
- HA e câmeras funcionando.
- WebView operacional.
- CPU em repouso abaixo de 5% de 4 núcleos.
- `MemAvailable` acima de 2,5 GiB.
- Sem crash loops por 24 h.
- Rollback documentado e testado.

## 10. Fora de escopo

- Root, bootloader, firmware, SELinux, verity.
- microG.
- Remoção de contas ou dados.
- Publicação externa.

## 11. Status

**Nada foi executado.** A Fase 03 depende de autorização específica e do MVP
nativo da Fase 04. A numeração é temática, não uma ordem rígida: na prática, o
MVP deve ser concluído e homologado antes de desabilitar GMS/GSF. GMS e GSF
permanecem habilitados e protegidos.

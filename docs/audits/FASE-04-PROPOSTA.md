# Fase 04 — Proposta de independência dos serviços Google

**Status:** proposta; **não autorizada e não executada**
**Ordem:** reordenada. A Fase 03 passou a ser o protótipo nativo; a independência
de GMS/GSF foi movida para a Fase 04.

**Fase 03C:** 1 câmera 720p (17,6% CPU) e 2 câmeras H.264 (29,4%) ficaram dentro
das metas; 3 câmeras fizeram 46,3% (fora da meta); o 4º endpoint é H.265 e
falhou. No retry do soak de 30 min em 2 câmeras: 29,1% CPU, PSS 31,0 MB, 0
erros/reconexões e sem throttling, mas houve interação de maximizar/restaurar.
4/6 câmeras, Birdseye e H.265 permanecem pendentes. Não iniciar a Fase 04 antes
de fechar a matriz e repetir o soak sem interação para um resultado intocado.

## 1. Objetivo

Reduzir a dependência de GMS/GSF e de conta Google, preservando o app HomePanel,
Home Assistant, câmeras RTSP/H.264/H.265 e a estabilidade do Android original.

Não remover firmware, não alterar SELinux/verity, não fazer root e não
desinstalar aplicativos. A remoção de GMS/GSF é a última etapa, reversível.

## 2. Pré-condições

1. Benchmark real de streams da Fase 03 concluído (720p/1080p, Birdseye, 2 e 4
   streams) com o protótipo nativo.
2. Home Assistant, câmeras e WebView funcionando sem abrir apps Google.
3. Plano de atualização manual do WebView definido.
4. Decisão do usuário sobre conta Google e FCM.
5. Rollback de GMS/GSF documentado e testado em dry-run.

## 3. Dependências atuais

| Dependência | Usa GMS? | Observação |
|---|---|---|
| Home Assistant companion | FCM para push; LAN/WebSocket não | O app funciona local; push pode ser perdido |
| Reolink | provavelmente push/conta | Evitar e usar RTSP nativo |
| AnyDesk | possível FCM | Deve ser removido em produção |
| WebView | updates via Play Store | Atualização manual de APK |
| Chrome/WebAPK | não exige GMS para abrir | Depende do Chrome |
| Play Protect/verifier | sim | Perde verificação de apps |
| Conta Google | sim | Sync, backup, Play, FCM |
| App HomePanel | **não** | Local por projeto |

## 4. Opções

### A — Manter GMS (menor risco)

Mantém Play Protect, FCM, updates de WebView e compatibilidade; mantém processos
e memória. Indicada se o tablet ainda for usado como tablet geral.

### B — Desabilitar GMS/GSF após homologação (recomendada para quiosque)

Remove a maior fonte de processos persistentes, mas perde FCM, Play Store, Play
Protect, conta Google e atualizações automáticas. WebView/apps passam a ser
atualizados manualmente. Reversível com `pm enable` + reboot.

### C — microG ou GMS alternativo

Não recomendada nesta fase: exige signature spoofing, aumenta a superfície de
ataque e não é necessária para um app local. Exigiria fase e aprovação próprias.

## 5. Passos propostos (não executar agora)

1. Fechar a matriz de streams da Fase 03.
2. Testar HA, câmeras e WebView sem abrir apps Google.
3. Definir atualização manual do WebView.
4. O usuário decide sobre a conta Google; nenhuma remoção automática.
5. Desabilitar `com.google.android.gsf` e depois `com.google.android.gms`, um por
   vez:
   ```bash
   adb shell pm disable-user --user 0 com.google.android.gsf
   # validar boot, launcher, HA, câmeras, WebView
   adb shell pm disable-user --user 0 com.google.android.gms
   # validar novamente
   ```
6. Reboot controlado e benchmark T+2/T+5/T+15.
7. Rollback imediato se houver crash loop, perda de WebView, HA ou câmeras.

## 6. Testes obrigatórios

- Boot completo e launcher.
- Wi-Fi e rede local.
- Home Assistant: dashboard, REST, WebSocket, reconexão.
- Câmeras: RTSP/H.264 e H.265, 1 e 4 streams.
- WebView: página local e página de teste.
- Teclado e toque.
- ADB.
- `logcat -b crash` sem crash loop.
- GMS/GSF não voltam após reboot.
- CPU, PSS, MemAvailable, swap, zRAM, térmica e processos.

## 7. Riscos

| Risco | Impacto | Mitigação |
|---|---|---|
| App depende de FCM | Alto | WebSocket/local; aceitar perda de push |
| WebView sem updates | Alto | atualização manual planejada |
| Crash de apps que exigem GMS | Médio | testar antes; rollback |
| Perda de Play Protect | Médio | instalar apenas APKs conhecidos |
| Conta Google quebra | Médio | decisão do usuário; não apagar dados |
| Boot instável | Alto | um pacote por vez; rollback |

## 8. Critérios de sucesso

- Nenhum processo GMS/GSF/Play Store em estado estável.
- HA e câmeras funcionando.
- WebView operacional.
- CPU em repouso abaixo de 5% de 4 núcleos.
- `MemAvailable` acima de 2,5 GiB.
- 24 h sem crash loop.
- Rollback documentado e testado.

## 9. Fora de escopo

- Root, bootloader, firmware, SELinux, verity.
- microG.
- Remoção de contas ou dados.
- Publicação externa.

## 10. Status

**Nada foi executado.** GMS e GSF permanecem habilitados e protegidos. A Fase 04
depende da conclusão da Fase 03 e de autorização específica.

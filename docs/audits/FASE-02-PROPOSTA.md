# Fase 02 — Proposta de otimização controlada

**Status:** histórico; a execução autorizada seguiu os Grupos A/B/C definidos no
prompt da Fase 02, não os grupos desta proposta original. Ver
`docs/audits/FASE-02-EXECUCAO.md` e `docs/audits/FASE-02-BENCHMARK.md`.
**Base:** `docs/audits/FASE-01-BASELINE.md`
**Regra:** um grupo por vez, com rollback e testes obrigatórios.

## 1. Objetivo

Reduzir processos persistentes, consumo de memória/CPU em segundo plano e
superfície de ataque, preservando:

- boot e launcher;
- Wi-Fi, toque, teclado e WebView;
- ADB para manutenção;
- reprodução H.264/H.265/MJPEG;
- Home Assistant e câmeras em rede local.

Não faz parte desta fase instalar o app dedicado, trocar launcher/teclado,
alterar firmware, root, bootloader ou SELinux.

## 2. Princípios

1. **Reversível:** somente `pm disable-user --user 0`; nunca `pm uninstall`,
   `pm clear` ou alteração de dados.
2. **Incremental:** um grupo, uma janela, uma medição.
3. **Observável:** antes/depois com PSS, CPU, swap, processos e `logcat`.
4. **Conservador:** apps de usuário e pacotes `UNKNOWN` não entram em lote
   automático.
5. **Parada imediata:** qualquer regressão de boot, rede, toque, teclado ou vídeo
   aciona rollback do grupo.

## 3. Pré-requisitos (antes de qualquer alteração)

```bash
# registrar o estado atual
adb shell pm list packages -d > reports/phase-02/antes-desabilitados.txt
adb shell pm list packages -e > reports/phase-02/antes-habilitados.txt
adb shell dumpsys meminfo > reports/phase-02/antes-meminfo.txt
adb shell dumpsys cpuinfo > reports/phase-02/antes-cpuinfo.txt
```

- Bateria acima de 50% e tablet conectado por USB.
- Acesso físico ao aparelho durante toda a janela.
- Confirmar que o ADB reconecta após um reboot (teste aprovado).
- Nenhuma conta, senha ou dado pessoal deve ser capturado.
- Criar `reports/phase-02/` somente quando a fase for autorizada.

## 4. Grupos propostos

### Grupo 1 — Baixo risco, sem função operacional

Pacotes de sistema sem uso no caso de uso, sem dependência de boot/rede/vídeo.
Benefício esperado: pequeno (estimativa de 10–30 MB de PSS no conjunto), menos
receptores de boot e menos superfície. O ganho real deve ser medido.

| # | Pacote | Motivo | Risco | Dependências | Benefício | Desativar | Rollback |
|---|---|---|---|---|---|---|---|
| 1 | `com.android.egg` | Easter egg | baixo | nenhuma | remove atividade inútil | `pm disable-user --user 0 com.android.egg` | `pm enable --user 0 com.android.egg` |
| 2 | `com.android.dreams.basic` | protetor de tela | baixo | nenhuma | menos serviço de sonho | idem | idem |
| 3 | `com.android.dreams.phototable` | protetor de tela | baixo | nenhuma | idem | idem | idem |
| 4 | `com.android.wallpaper.livepicker` | papéis animados | baixo | nenhuma | menos UI não usada | idem | idem |
| 5 | `com.android.providers.partnerbookmarks` | bookmarks de parceiro | baixo | nenhuma | menos provider | idem | idem |
| 6 | `com.android.soundrecorder` | gravador | baixo | nenhuma | menos app | idem | idem |
| 7 | `com.android.bips` | impressão | baixo | nenhuma | remove serviço de impressão | idem | idem |
| 8 | `com.android.printspooler` | impressão | baixo | nenhuma | remove spooler | idem | idem |
| 9 | `com.google.android.feedback` | feedback/telemetria | baixo | nenhuma | menos telemetria | idem | idem |
| 10 | `com.google.android.printservice.recommendation` | recomendação de impressão | baixo | nenhuma | menos serviço | idem | idem |
| 11 | `com.google.android.apps.wallpaper` | papéis do Pixel | baixo | nenhuma | menos app | idem | idem |
| 12 | `com.google.android.onetimeinitializer` | inicialização única | baixo | nenhuma | remove receiver de boot | idem | idem |
| 13 | `com.google.android.partnersetup` | setup de parceiros | baixo | nenhuma | remove receiver de boot | idem | idem |
| 14 | `com.softwinner.awlogsettings` | config. de logs OEM | baixo | nenhuma | menos UI OEM | idem | idem |

**Testes obrigatórios do Grupo 1**

1. Reiniciar (somente com aprovação da fase) e confirmar boot no launcher.
2. Abrir Configurações, Wi-Fi, teclado e Play Store.
3. Conferir `logcat -d -b crash` sem crash loop.
4. Verificar que os 14 pacotes continuam em `pm list packages -d` após o boot.
5. Medir memória/CPU e comparar com o baseline.

### Grupo 2A — Testes de fábrica

| # | Pacote | Motivo | Risco | Dependências | Benefício medido/estimado | Desativar | Rollback |
|---|---|---|---|---|---|---|---|
| 1 | `com.cghs.stresstest` | teste de estresse; `android.uid.system`; receiver de boot | médio | nenhuma conhecida | 5,0 MB PSS / 81,7 MB RSS | `pm disable-user --user 0 com.cghs.stresstest` | `pm enable --user 0 com.cghs.stresstest` |
| 2 | `com.clock.pt1.keeptesting` | teste de fábrica `PERSISTENT` | médio | nenhuma conhecida | 4,8 MB PSS / 80,3 MB RSS | idem | idem |
| 3 | `com.sktl.pcbtest` | teste de PCB; `android.uid.system` | médio | nenhuma conhecida | não residente na coleta | idem | idem |

Os três rodam com UID de sistema ou são persistentes. A desativação é reversível,
mas exige teste de boot e verificação de que nenhum menu de fábrica é usado.
Não desativar em conjunto com o Grupo 1; manter uma janela separada.

**Testes:** boot, launcher, Wi-Fi, toque, teclado, câmera frontal (se aplicável),
`logcat` sem `FATAL EXCEPTION`, e confirmar que os processos não voltam após
10 minutos.

### Grupo 2B — Atualizador OEM

| # | Pacote | Motivo | Risco | Dependências | Benefício | Desativar | Rollback |
|---|---|---|---|---|---|---|---|
| 1 | `com.teclast.update` | FOTA `PERSISTENT`; 100 MB RSS | médio | nenhuma para o app | 9,0 MB PSS / 99,7 MB RSS; remove processo persistente | `pm disable-user --user 0 com.teclast.update` | `pm enable --user 0 com.teclast.update` |

**Decisão necessária:** desativar o FOTA significa não receber atualização OEM.
Isso é coerente com "não alterar firmware", mas deve ser uma escolha explícita.
Se o FOTA for mantido, pular este grupo.

**Testes:** boot, Configurações > Atualização do sistema (pode exibir erro
esperado), ausência de crash loop, TEMP/consumo em idle.

### Grupo 3 — Google não essencial (risco médio)

Pacotes que não são necessários para boot/rede, mas têm dependência de conta ou
de GMS. Desativar em subgrupos, nunca todos de uma vez.

| # | Pacote | Motivo | Risco | Dependência | Benefício medido/estimado | Desativar | Rollback |
|---|---|---|---|---|---|---|---|
| 1 | `com.google.android.apps.wellbeing` | pico de 211 MB PSS no boot | médio | GMS/conta | 27 MB PSS estável; até 211 MB no boot | `pm disable-user --user 0 com.google.android.apps.wellbeing` | `pm enable --user 0 com.google.android.apps.wellbeing` |
| 2 | `com.google.android.apps.mediahome.launcher` | launcher TV não padrão rodando | médio | conta Google | 53–55 MB PSS / 191 MB RSS | idem | idem |
| 3 | `com.google.android.apps.nbu.files` | gerenciador alternativo | baixo | nenhuma | 40,6 MB PSS / 127 MB RSS | idem | idem |
| 4 | `com.google.android.apps.photos` | backup em nuvem | médio | conta Google | 119,6 MB PSS / 267 MB RSS | idem | idem |
| 5 | `com.google.android.verifier` | Play Protect | médio | GMS | 26,5 MB PSS (amostra de boot) | idem | idem |
| 6 | `com.google.android.gms.location.history` | histórico de localização | baixo | GMS | privacidade | idem | idem |
| 7 | `com.android.chrome` | navegador | médio | WebAPK de câmeras | 38,5 MB PSS (amostra) | idem | idem |
| 8 | `com.android.remoteprovisioner` | provisionamento remoto sem uso | baixo | nenhuma | superfície | idem | idem |
| 9 | `com.google.mainline.telemetry` | telemetria | baixo | mainline | superfície | idem | idem |
| 10 | `com.google.android.setupwizard` | setup pós-reset | médio | provisionamento | 16 MB PSS (amostra) | idem | idem |

**Atenção:** o WebAPK de câmeras depende do Chrome. Se o Chrome for desativado,
o atalho de câmeras deixa de abrir. Testar antes ou remover o WebAPK junto.

**Ordem interna sugerida:** 1, 2, 3, 5, 6, 8, 9; depois 4; por último 7 e 10.
Entre cada um, aguardar 10 min e medir.

**Testes:** boot, launcher, Wi-Fi, HA, câmera, Play Store (se ainda habilitada),
Fotos (se mantida), `logcat -b crash`, memória e CPU.

### Grupo 4 — Google core (risco alto; somente no fim)

| # | Pacote | Motivo | Risco | Dependência | Benefício | Desativar | Rollback |
|---|---|---|---|---|---|---|---|
| 1 | `com.android.vending` | Play Store + background dex2oat | alto | GMS/GSF | 173 MB PSS somando processos; picos de 175% de CPU | `pm disable-user --user 0 com.android.vending` | `pm enable --user 0 com.android.vending` |
| 2 | `com.google.android.googlequicksearchbox` | app Google (3 processos) | alto | GMS | 204 MB PSS / 610 MB RSS | idem | idem |
| 3 | `com.google.android.gsf` | framework Google | alto | GMS/Play | depende do conjunto | idem | idem |
| 4 | `com.google.android.gms` | núcleo Google | alto | GSF/Play/apps | 203 MB PSS / 390 MB RSS | idem | idem |

**Este grupo só deve ser considerado depois que:**

- o app Home Assistant e o player de câmeras funcionarem sem GMS;
- não houver dependência de Play Store para atualização;
- o usuário aceitar a perda de conta Google, Play Protect, FCM e apps Google;
- houver rollback testado e acesso físico.

**Efeitos colaterais esperados:** diálogos "Google Play Services parou",
notificações FCM ausentes, Play Store inoperante, apps que exigem GMS podem
falhar. O rollback reativa sem apagar dados.

**Ordem:** vending → googlequicksearchbox → gsf → gms. Testar após cada um; se
aparecer crash loop, reativar imediatamente.

### Grupo 5 — Apps de usuário (decisão do usuário, não automática)

| Pacote | Situação | Recomendação | Risco |
|---|---|---|---|
| `com.anydesk.anydeskandroid` + `com.anydesk.adcontrol.ad1` | acesso remoto + acessibilidade | remover/desativar em produção, salvo necessidade de suporte | alto (segurança) |
| `com.amazon.dee.app` | Alexa em nuvem | decidir; não é local | médio |
| `com.google.android.apps.bard` | Gemini em nuvem | desativar se não usar | baixo |
| `com.google.android.apps.chromecast.app` | Google Home | decidir; 71 MB PSS | médio |
| `com.google.android.contactkeys` | chaves de contato | desativar se não usar | baixo |
| `com.google.android.verifier` | Play Protect | já listado no Grupo 3 | médio |
| `com.mcu.reolink` | app de câmeras | manter; testar RTSP nativo antes | — |
| `io.homeassistant.companion.android` | HA | manter; é a base da Fase 03 | — |
| `org.chromium.webapk...` | atalho de câmeras | manter enquanto o Chrome existir | — |

Nenhum app de usuário deve ser desativado sem instrução explícita, pois pode
conter configuração e dados pessoais.

### Grupo 6 — `UNKNOWN` (não desativar agora)

| Pacote | O que fazer antes |
|---|---|
| `com.softwinner.dragonatt` | inspecionar APK/atividades e confirmar se o OEM depende dele |
| `com.softwinner.awmanager` | verificar se gerencia térmica/energia/ventilador; testar em janela isolada |
| `com.allwinnertech.packageoverride` | verificar se aplica overrides de configuração de apps |

## 5. Ordem recomendada

```text
0. Snapshot + aprovação
1. Grupo 1  (baixo risco)
2. Grupo 2A (testes de fábrica)
3. Grupo 2B (FOTA, se a decisão for não atualizar)
4. Grupo 3  (Google não essencial, subgrupos)
5. Grupo 4  (Google core, somente se o app já for independente)
6. Grupo 5  (decisão do usuário; AnyDesk primeiro por segurança)
7. Grupo 6  (investigação; sem desativação cega)
```

## 6. Medições antes/depois de cada grupo

```bash
adb shell dumpsys meminfo | grep -E 'Total RAM|Free RAM|Used RAM|ZRAM'
adb shell cat /proc/meminfo | grep -E 'MemAvailable|SwapFree'
adb shell dumpsys cpuinfo
adb shell top -b -n 1 -m 20
adb shell ps -A | wc -l
adb shell pm list packages -d
```

Janela de CPU: 3 amostras de 20 s com delta de `/proc/stat`, como na Fase 01.
Registrar também a versão dos pacotes e o estado `enabled` em
`dumpsys package <pacote>`.

## 7. Critérios de parada e rollback

Parar e reativar o grupo imediatamente se ocorrer:

- bootloop, tela preta ou launcher ausente;
- perda de Wi-Fi, toque, teclado ou ADB;
- crash loop de SystemUI, GMS, HA ou Play Store (quando mantidos);
- HA ou stream de câmera sem funcionar;
- temperatura acima de 75 °C em idle ou throttling;
- `MemAvailable` abaixo de 800 MB ou swap acima de 1 GB;
- qualquer diálogo repetitivo de "parou de funcionar".

Rollback do grupo:

```bash
for p in <pacotes do grupo>; do
  adb shell pm enable --user 0 "$p"
done
adb shell pm list packages -d   # confirmar
```

Não tentar "consertar" com root, flash, factory reset ou alteração de SELinux.

## 8. Benefício esperado (qualitativo)

| Grupo | Memória | CPU/boot | Segurança | Incerteza |
|---|---|---|---|---|
| 1 | baixa (10–30 MB PSS) | pequena | baixa | baixa |
| 2A | ~20 MB PSS | remove 2–3 processos persistentes | média | média |
| 2B | ~9 MB PSS | remove FOTA persistente | média (sem updates) | média |
| 3 | potencial de 200–400 MB PSS | menos apps em background | média | média/alta |
| 4 | potencial de várias centenas de MB | remove o maior ofensor de boot | alta | alta |
| 5 | depende do app | depende | alta (AnyDesk) | decisão do usuário |

Os valores de PSS não são somáveis entre si: há bibliotecas compartilhadas. A
única medida válida é o antes/depois do conjunto no mesmo aparelho.

## 9. O que não será feito

- Não desinstalar apps de sistema.
- Não limpar dados de apps.
- Não desativar launcher, teclado, WebView, rede, Bluetooth, SystemUI, permissões
  ou pacotes de mídia.
- Não mexer em contas, Play Store, GMS ou AnyDesk sem decisão explícita.
- Não alterar firmware, bootloader, SELinux ou verity.
- Não publicar nada.

## 10. Checklist de aprovação

- [ ] Grupo exato escolhido (1, 2A, 2B, 3, 4, 5 ou 6).
- [ ] Lista de pacotes conferida contra `classificacao-pacotes.csv`.
- [ ] Rollback escrito e testado em ensaio (sem executar no tablet).
- [ ] Janela com acesso físico e bateria > 50%.
- [ ] Testes obrigatórios aceitos.
- [ ] Responsável ciente de que o FOTA/GMS/Play podem ser perdidos.
- [ ] Frase: `AUTORIZO A FASE 02 — GRUPO <N>`.

## 11. Status

**Documento histórico.** A Fase 02 foi executada nos Grupos A/B/C definidos no
prompt de autorização, não nos grupos desta proposta original. O estado atual
está em `docs/audits/FASE-02-EXECUCAO.md` e `docs/audits/FASE-02-BENCHMARK.md`.
A Fase 03 permanece apenas proposta.

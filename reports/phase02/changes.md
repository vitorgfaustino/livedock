# Fase 02 — Alterações efetivas

## Pacotes desabilitados (7)

| Grupo | Pacote | Versão | Estado anterior | Estado final | Motivo |
|---|---|---|---|---|---|
| A | `com.android.vending` | 54.4.11-31 | habilitado (`enabled=1`) | desabilitado | Play Store e dex2oat em background |
| A | `com.google.android.googlequicksearchbox` | 17.58.16.ve.arm64 | habilitado (`enabled=0`) | desabilitado | app Google/Pesquisa/assistente, 3 processos |
| B | `com.google.android.apps.chromecast.app` | 4.29.26.1 | habilitado | desabilitado | Google Home/Chromecast, nuvem |
| B | `com.google.android.apps.mediahome.launcher` | mh.release.1.108.1007060659 | habilitado | desabilitado | launcher TV alternativo, não é o HOME |
| B | `com.google.android.apps.wellbeing` | 1.50.1015162751 | habilitado | desabilitado | Bem-estar digital, sem uso no quiosque |
| B | `com.google.android.apps.nbu.files` | 1.12582.983680946.3-release | habilitado | desabilitado | Files by Google; DocumentsUI preservado |
| B | `com.google.android.apps.bard` | 1.0.1009090390 | habilitado | desabilitado | assistente Gemini em nuvem |

## Configuração alterada (1)

| Chave | Valor original | Valor final | Rollback |
|---|---|---|---|
| `animator_duration_scale` | `null` (ausente) | `0.0` | `settings delete global animator_duration_scale` |

`window_animation_scale` e `transition_animation_scale` já estavam em `0.0` e não
foram alterados.

## Preservado (1)

| Pacote | Motivo |
|---|---|
| `com.google.android.apps.photos` | handler padrão de imagem e vídeo; desativar removeria a visualização local |

## Já desabilitados, não repetidos (8)

`com.google.android.apps.googleassistant`, `com.google.android.apps.docs`,
`com.google.android.apps.books`, `com.google.android.apps.youtube.music`,
`com.google.android.apps.youtube.kids`, `com.google.android.videos`,
`com.google.android.keep`, `com.google.android.apps.tachyon`.

## Observação pós-reboot

Após o reboot, `pm list packages` passou de 178 para 179 por causa de
`com.google.android.signature`, pacote de sistema do APEX do MediaProvider
(`/apex/com.android.mediaprovider/priv-app/SignatureGoogle`,
`firstInstallTime=1969-12-31`). Ele não foi instalado por esta fase e não foi
alterado. Por isso o estado final tem 155 habilitados (154 + 1 APEX) e 24
desabilitados.

## Não tocados

GMS, GSF, verifier, setupwizard, WebView, Gboard, Chrome, launcher3, SystemUI,
Settings, Phone, `com.teclast.update`, testes de fábrica, pacotes OEM, AnyDesk,
Photos, DocumentsUI, package installer, rede, mídia, permissões e segurança.

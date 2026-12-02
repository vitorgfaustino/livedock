#!/usr/bin/env python3
"""Classifica os pacotes inventariados na Fase 01.

Entrada:  reports/baseline/inventario-pacotes.csv
Saidas:   reports/baseline/classificacao-pacotes.csv
          reports/baseline/classificacao-pacotes.md

A classificacao e uma proposta de leitura. Nenhum pacote foi alterado.
"""
import csv
import sys
from pathlib import Path

BASE = Path(sys.argv[1] if len(sys.argv) > 1 else "reports/baseline")
INV = BASE / "inventario-pacotes.csv"
OUT_CSV = BASE / "classificacao-pacotes.csv"
OUT_MD = BASE / "classificacao-pacotes.md"

CRITICAL = """
android com.android.systemui com.android.settings com.android.phone com.android.server.telecom
com.android.providers.settings com.android.providers.telephony com.android.providers.contacts
com.android.providers.media com.google.android.providers.media.module com.google.android.photopicker
com.android.providers.downloads com.android.providers.downloads.ui com.android.providers.blockednumber
com.android.providers.userdictionary com.android.shell com.google.android.packageinstaller
com.google.android.permissioncontroller com.google.android.networkstack
com.google.android.networkstack.tethering com.google.android.networkstackconfig
com.google.android.networkstack.permissionconfig com.google.android.networkstack.tetheringconfig
com.android.wifi.resources com.android.connectivity.resources com.android.connectivity.resourcesconfig
com.android.bluetooth com.android.se com.android.keychain com.android.certinstaller
com.android.externalstorage com.google.android.documentsui com.android.mtp com.android.inputdevices
com.android.localtransport com.android.vpndialogs com.android.proxyhandler com.android.pacprocessor
com.google.android.captiveportallogin com.android.location.fused com.android.launcher3
com.google.android.inputmethod.latin com.google.android.webview
com.android.internal.systemui.navbar.gestural com.android.internal.systemui.navbar.gestural_wide_back
com.android.internal.systemui.navbar.gestural_extra_wide_back
com.android.internal.systemui.navbar.gestural_narrow_back com.android.internal.systemui.navbar.threebutton
com.android.internal.systemui.onehanded.gestural
com.google.android.overlay.modules.permissioncontroller
com.google.android.overlay.modules.permissioncontroller.forframework
com.google.android.overlay.modules.modulemetadata.forframework
com.google.android.overlay.modules.documentsui com.google.android.overlay.modules.ext.services
com.google.android.modulemetadata com.google.android.safetycenter.resources
com.google.android.packageinstaller.overlay android.auto_generated_rro_vendor__
com.google.android.ext.services com.google.android.connectivity.resources
""".split()

OPTIONAL = """
com.android.backupconfirm com.android.bluetoothmidiservice com.android.bookmarkprovider
com.android.calculator2 com.android.camera2 com.android.cameraextensions com.android.carrierconfig
com.android.companiondevicemanager com.android.cts.ctsshim com.android.cts.priv.ctsshim
com.android.deskclock com.android.dialer com.android.dynsystem com.android.emergency
com.android.hotspot2.osulogin com.android.htmlviewer com.android.managedprovisioning
com.android.mms.service com.android.musicfx com.android.nfc com.android.providers.calendar
com.android.settings.intelligence com.android.sharedstoragebackup com.android.simappdialog
com.android.smspush com.android.soundpicker com.android.storagemanager
com.android.theme.font.notoserifsource com.android.traceur com.android.wallpaper
com.android.wallpaperbackup com.android.wallpapercropper com.android.wifi.resources.pixel
com.google.android.apps.books com.google.android.apps.customization.pixel
com.google.android.apps.docs com.google.android.apps.googleassistant com.google.android.apps.kids.home
com.google.android.apps.maps com.google.android.apps.restore com.google.android.apps.searchlite.overlay
com.google.android.apps.setupwizard.searchselector com.google.android.apps.tachyon
com.google.android.apps.youtube.kids com.google.android.apps.youtube.music com.google.android.calendar
com.google.android.cellbroadcastreceiver com.google.android.cellbroadcastservice
com.google.android.configupdater com.google.android.contacts com.google.android.ext.shared
com.google.android.gm com.google.android.gmsintegration com.google.android.keep
com.google.android.marvin.talkback com.google.android.overlay.gmsconfig.common
com.google.android.overlay.gmsconfig.comms com.google.android.overlay.gmsconfig.geotz
com.google.android.overlay.gmsconfig.gsa com.google.android.overlay.gmsconfig.photos
com.google.android.overlay.gmsconfig.searchlauncherqs com.google.android.syncadapters.contacts
com.google.android.tag com.google.android.tts com.google.android.videos com.google.android.youtube
com.softwinner.fireplayer com.softwinner.screenshot com.softwinner.settingssetup
com.softwinner.theme.color com.softwinner.theme.icon.circle com.softwinner.theme.icon.square
com.softwinner.theme.icon.squircle com.softwinner.theme.icon.teardrop com.softwinner.timerswitch
io.homeassistant.companion.android com.mcu.reolink
org.chromium.webapk.a51a40e8f0d9c5615_v2
""".split()

LOW = """
com.android.bips com.android.dreams.basic com.android.dreams.phototable com.android.egg
com.android.printspooler com.android.providers.partnerbookmarks com.android.soundrecorder
com.android.wallpaper.livepicker com.google.android.apps.wallpaper com.google.android.feedback
com.google.android.onetimeinitializer com.google.android.partnersetup
com.google.android.printservice.recommendation com.softwinner.awlogsettings
com.google.android.apps.bard com.google.android.contactkeys
""".split()

REVIEW = """
com.android.chrome com.android.remoteprovisioner com.android.vending com.cghs.stresstest
com.clock.pt1.keeptesting com.google.android.apps.chromecast.app com.google.android.apps.mediahome.launcher
com.google.android.apps.nbu.files com.google.android.apps.photos com.google.android.apps.wellbeing
com.google.android.gms com.google.android.gms.location.history com.google.android.googlequicksearchbox
com.google.android.gsf com.google.android.setupwizard com.google.android.verifier
com.google.mainline.telemetry com.sktl.pcbtest com.teclast.update com.anydesk.adcontrol.ad1
com.anydesk.anydeskandroid com.amazon.dee.app
""".split()

UNKNOWN = """
com.allwinnertech.packageoverride com.softwinner.awmanager com.softwinner.dragonatt
""".split()

JUST = {
    # KEEP_CRITICAL
    "android": "Framework Android; base do sistema.",
    "com.android.systemui": "Barra de status, navegacao e interface do sistema.",
    "com.android.settings": "Aplicativo de Configuracoes; necessario para operacao e diagnostico.",
    "com.android.phone": "Processo de telefonia/radio; faz parte do boot mesmo sem SIM.",
    "com.android.server.telecom": "Servico de chamadas/telecom; dependencia do framework.",
    "com.android.launcher3": "Launcher atual (SearchLauncher). Nao substituir antes do launcher dedicado.",
    "com.google.android.inputmethod.latin": "Teclado atual (Gboard). Nao substituir antes de um teclado alternativo.",
    "com.google.android.webview": "Provedor WebView atual (151.0.7922.199); exigido por apps e componentes web.",
    "com.google.android.ext.services": "Modulo de servicos estendidos (autofill, notificacoes).",
    "com.google.android.networkstack": "Pilha de rede principal (DHCP, conectividade).",
    "com.google.android.networkstack.tethering": "Compartilhamento de rede/tethering.",
    "com.android.location.fused": "Provedor de localizacao fundido.",
    "com.android.providers.settings": "Banco de configuracoes do sistema.",
    "com.android.shell": "Shell do sistema (usado pelo ADB).",
    # LOW
    "com.android.egg": "Easter egg do Android; sem funcao operacional.",
    "com.android.dreams.basic": "Protetor de tela basico; nao usado em quiosque.",
    "com.android.dreams.phototable": "Protetor de tela de fotos; nao usado em quiosque.",
    "com.android.wallpaper.livepicker": "Seletor de papeis de parede animados.",
    "com.android.bips": "Servico de impressao embutido; impressao nao faz parte do caso de uso.",
    "com.android.printspooler": "Spooler de impressao; impressao nao faz parte do caso de uso.",
    "com.android.providers.partnerbookmarks": "Bookmarks de parceiro; nao usado.",
    "com.android.soundrecorder": "Gravador de som; nao usado.",
    "com.google.android.apps.wallpaper": "Papeis de parede do Pixel; nao usado.",
    "com.google.android.feedback": "Coleta de feedback do usuario; telemetria.",
    "com.google.android.onetimeinitializer": "Inicializacao unica de apps Google; ja cumpriu a funcao apos o setup.",
    "com.google.android.partnersetup": "Configuracao de parceiros Google em boot; ja executado.",
    "com.google.android.printservice.recommendation": "Recomendacao de servicos de impressao.",
    "com.softwinner.awlogsettings": "Tela de configuracao de logs da Allwinner; nao e necessaria em operacao.",
    "com.google.android.apps.bard": "App Gemini/Bard; assistente em nuvem, sem uso local.",
    "com.google.android.contactkeys": "Chaves de contato do Google; recurso recente sem uso previsto.",
    # REVIEW
    "com.android.vending": "Play Store. Mantem processos e dex2oat em segundo plano; necessario para atualizar apps Google.",
    "com.google.android.gms": "Google Play Services. Nucleo de varios apps Google; alto consumo e dependencia ampla.",
    "com.google.android.gsf": "Google Services Framework; acoplado ao GMS e ao Play Store.",
    "com.google.android.googlequicksearchbox": "App Google (busca/assistente/Lens); tres processos ativos.",
    "com.google.android.apps.wellbeing": "Bem-estar digital; 211 MB PSS na janela de boot, 27 MB depois. Beneficio variavel.",
    "com.google.android.apps.mediahome.launcher": "Launcher Google TV alternativo; nao e o home padrao, mas roda em segundo plano.",
    "com.google.android.apps.photos": "Google Fotos; backup em nuvem e 119 MB PSS em estado estavel.",
    "com.android.chrome": "Navegador Chrome; util para WebAPK, mas concorre com o app dedicado.",
    "com.google.android.apps.nbu.files": "Files by Google; gerenciador de arquivos alternativo.",
    "com.google.android.verifier": "Verificacao de apps (Play Protect); reduz superficie, mas depende de GMS.",
    "com.google.android.setupwizard": "Assistente de configuracao inicial; util apenas em factory reset.",
    "com.google.android.gms.location.history": "Historico de localizacao Google; privacidade e dependencia de GMS.",
    "com.google.android.apps.chromecast.app": "Google Home; controle de Chromecast, dependente de conta/nuvem.",
    "com.google.android.apps.bard": "Gemini; assistente em nuvem.",
    "com.google.mainline.telemetry": "Modulo de telemetria de mainline; sem funcao de usuario.",
    "com.android.remoteprovisioner": "Provisionamento remoto de aparelho; sem uso previsto, superficie extra.",
    "com.teclast.update": "Atualizador FOTA do fabricante (PERSISTENTE); 9 MB PSS / 100 MB RSS em estado estavel.",
    "com.cghs.stresstest": "Teste de estresse de fabrica, roda como android.uid.system e tem receiver de BOOT_COMPLETED.",
    "com.clock.pt1.keeptesting": "Teste de fabrica PERSISTENTE; 5 MB PSS / 80 MB RSS em estado estavel.",
    "com.sktl.pcbtest": "Teste de placa (PCB) de fabrica; roda como android.uid.system.",
    "com.anydesk.anydeskandroid": "Acesso remoto AnyDesk; cliente de controle remoto.",
    "com.anydesk.adcontrol.ad1": "Complemento AnyDesk com servico de acessibilidade habilitado; permite controle remoto.",
    "com.amazon.dee.app": "Alexa; assistente em nuvem, dependente de conta Amazon.",
    # UNKNOWN
    "com.softwinner.dragonatt": "Sem finalidade comprovada; declara RECOVERY, SHUTDOWN, WRITE_SETTINGS, SYSTEM_ALERT_WINDOW e MANAGE_EXTERNAL_STORAGE.",
    "com.softwinner.awmanager": "Gerenciador Allwinner sem funcao documentada; declara AWBACKGROUND_ACCESS e QUERY_ALL_PACKAGES.",
    "com.allwinnertech.packageoverride": "Pacote de override da Allwinner sem componentes/finalidade documentados.",
}

RISK = {
    "com.android.vending": "alto",
    "com.google.android.gms": "alto",
    "com.google.android.gsf": "alto",
    "com.google.android.googlequicksearchbox": "medio",
    "com.google.android.apps.wellbeing": "medio",
    "com.google.android.apps.mediahome.launcher": "medio",
    "com.google.android.apps.photos": "medio",
    "com.android.chrome": "medio",
    "com.google.android.verifier": "medio",
    "com.google.android.setupwizard": "medio",
    "com.google.android.apps.chromecast.app": "medio",
    "com.teclast.update": "medio",
    "com.cghs.stresstest": "medio",
    "com.clock.pt1.keeptesting": "medio",
    "com.sktl.pcbtest": "medio",
    "com.anydesk.anydeskandroid": "alto",
    "com.anydesk.adcontrol.ad1": "alto",
    "com.amazon.dee.app": "medio",
    "com.softwinner.dragonatt": "alto",
    "com.google.android.gms.location.history": "baixo",
    "com.google.android.apps.nbu.files": "baixo",
    "com.google.android.apps.bard": "baixo",
    "com.google.mainline.telemetry": "baixo",
    "com.android.remoteprovisioner": "baixo",
    "com.google.android.contactkeys": "baixo",
}

rows = list(csv.DictReader(open(INV)))
seen = set()
out = []
for r in rows:
    p = r["package"]
    if p in CRITICAL:
        cls = "KEEP_CRITICAL"
    elif p in OPTIONAL:
        cls = "KEEP_OPTIONAL"
    elif p in LOW:
        cls = "DISABLE_LOW_RISK"
    elif p in REVIEW:
        cls = "DISABLE_REVIEW"
    elif p in UNKNOWN:
        cls = "UNKNOWN"
    else:
        cls = "UNKNOWN"
    risk = RISK.get(p, "baixo" if cls == "DISABLE_LOW_RISK" else ("medio" if cls == "DISABLE_REVIEW" else "n/a"))
    just = JUST.get(p, "Finalidade nao comprovada nesta fase; manter e investigar." if cls == "UNKNOWN" else
                    ("Componente necessario ao funcionamento do sistema." if cls == "KEEP_CRITICAL" else
                     ("Funcionalidade secundaria; preservar inicialmente." if cls == "KEEP_OPTIONAL" else
                      "Candidato de baixo risco; validar antes de aplicar.")))
    if cls.startswith("DISABLE") or cls == "UNKNOWN":
        acao = f"pm disable-user --user 0 {p}"
        rollback = f"pm enable --user 0 {p}"
    else:
        acao = "nenhuma"
        rollback = "n/a"
    out.append({**r, "classe": cls, "risco": risk, "justificativa": just,
                "acao_sugerida": acao, "rollback": rollback})
    seen.add(p)

with open(OUT_CSV, "w", newline="") as fh:
    w = csv.DictWriter(fh, fieldnames=list(out[0].keys()))
    w.writeheader()
    w.writerows(out)

counts = {}
for r in out:
    counts[r["classe"]] = counts.get(r["classe"], 0) + 1
print("Classificacao:", counts)
print("CSV:", OUT_CSV)

with open(OUT_MD, "w") as fh:
    fh.write("# Classificacao de pacotes - Fase 01\n\n")
    fh.write("Gerado a partir de `inventario-pacotes.csv`. Nenhum pacote foi alterado.\n\n")
    fh.write("| Classe | Qtd |\n|---|---:|\n")
    for k in ("KEEP_CRITICAL", "KEEP_OPTIONAL", "DISABLE_LOW_RISK", "DISABLE_REVIEW", "UNKNOWN"):
        fh.write(f"| {k} | {counts.get(k, 0)} |\n")
    fh.write("\n## Candidatos (DISABLE_LOW_RISK / DISABLE_REVIEW / UNKNOWN)\n\n")
    fh.write("| Pacote | Classe | Risco | Estado | Justificativa |\n|---|---|---|---|---|\n")
    for r in out:
        if r["classe"].startswith("DISABLE") or r["classe"] == "UNKNOWN":
            fh.write(f"| `{r['package']}` | {r['classe']} | {r['risco']} | "
                     f"{'habilitado' if r['habilitado_user0']=='sim' else 'desabilitado'} | {r['justificativa']} |\n")
print("MD:", OUT_MD)

(() => {
  "use strict";

  const install = document.getElementById("pwa-install");
  const section = document.getElementById("pwa-install-section");
  const iosHint = document.getElementById("pwa-ios-hint");
  const standalone = window.matchMedia("(display-mode: standalone)");
  if (!install || !section || !iosHint || standalone.matches || navigator.standalone === true) return;

  const ios = /iPad|iPhone|iPod/.test(navigator.userAgent) ||
    (navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1);
  const safari = /Safari\//.test(navigator.userAgent) && !/CriOS|FxiOS|EdgiOS/.test(navigator.userAgent);
  iosHint.hidden = !(ios && safari);
  if (ios && safari) section.hidden = false;

  let prompt;
  window.addEventListener("beforeinstallprompt", (event) => {
    event.preventDefault();
    prompt = event;
    install.hidden = false;
    section.hidden = false;
  });
  install.addEventListener("click", async () => {
    if (!prompt) return;
    const event = prompt;
    prompt = null;
    install.hidden = true;
    section.hidden = true;
    try {
      await event.prompt();
    } catch (_) {
      // The browser can still offer installation through its own menu.
    }
  });
  window.addEventListener("appinstalled", () => {
    prompt = null;
    install.hidden = true;
    section.hidden = true;
    iosHint.hidden = true;
  });
})();

(() => {
  "use strict";

  const toggle = document.getElementById("nav-toggle");
  const panel = document.getElementById("site-nav");
  const closeButton = document.getElementById("nav-close");
  const backdrop = document.getElementById("nav-backdrop");
  const main = document.querySelector("main");
  const footer = document.querySelector("footer");
  if (!toggle || !panel || !closeButton || !backdrop) return;

  const mobile = window.matchMedia("(max-width: 900px)");
  let lastFocus = null;

  function isOpen() {
    return panel.classList.contains("is-open");
  }

  function focusable() {
    return Array.from(panel.querySelectorAll(
      'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
    )).filter((element) => !element.hidden && element.getClientRects().length > 0);
  }

  function open() {
    if (!mobile.matches || isOpen()) return;
    lastFocus = document.activeElement;
    document.dispatchEvent(new CustomEvent("livedock:offcanvas-open", { detail: { source: "nav" } }));
    panel.classList.add("is-open");
    backdrop.hidden = false;
    toggle.setAttribute("aria-expanded", "true");
    toggle.setAttribute("aria-label", "Fechar menu");
    toggle.title = "Fechar menu";
    document.body.classList.add("nav-open");
    if (main) main.inert = true;
    if (footer) footer.inert = true;
    closeButton.focus({ preventScroll: true });
  }

  function close(options) {
    const settings = options || {};
    if (!isOpen()) return;
    panel.classList.remove("is-open");
    backdrop.hidden = true;
    toggle.setAttribute("aria-expanded", "false");
    toggle.setAttribute("aria-label", "Abrir menu");
    toggle.title = "Abrir menu";
    document.body.classList.remove("nav-open");
    if (main) main.inert = false;
    if (footer) footer.inert = false;
    if (settings.restoreFocus !== false) {
      const target = lastFocus && lastFocus !== document.body && document.contains(lastFocus)
        ? lastFocus
        : toggle;
      target.focus({ preventScroll: true });
    }
    lastFocus = null;
  }

  toggle.addEventListener("click", () => {
    if (isOpen()) close();
    else open();
  });
  closeButton.addEventListener("click", () => close());
  backdrop.addEventListener("click", () => close());

  panel.addEventListener("click", (event) => {
    const link = event.target.closest("a[href]");
    if (link && mobile.matches) close({ restoreFocus: false });
  });

  panel.addEventListener("keydown", (event) => {
    if (event.key !== "Tab" || !isOpen()) return;
    const items = focusable();
    if (items.length === 0) {
      event.preventDefault();
      return;
    }
    const first = items[0];
    const last = items[items.length - 1];
    if (event.shiftKey && document.activeElement === first) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  });

  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || !isOpen()) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    close();
  });

  document.addEventListener("livedock:offcanvas-open", (event) => {
    if (event.detail && event.detail.source !== "nav") close({ restoreFocus: false });
  });

  const onBreakpoint = () => {
    if (!mobile.matches) close({ restoreFocus: false });
  };
  if (typeof mobile.addEventListener === "function") {
    mobile.addEventListener("change", onBreakpoint);
  } else {
    mobile.addListener(onBreakpoint);
  }
})();

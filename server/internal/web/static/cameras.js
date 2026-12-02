(() => {
  "use strict";

  const grid = document.getElementById("camera-grid");
  const listView = document.getElementById("camera-list-view");
  const gridView = document.getElementById("camera-grid-view");
  const listButton = document.getElementById("view-list");
  const gridButton = document.getElementById("view-grid");

  if (grid) {
    const userId = grid.dataset.userId || "anon";
    const viewKey = `livedock.cameras.view.v1.${userId}`;

    const setView = (view, persist) => {
      const showGrid = view === "grid";
      if (listView) listView.hidden = showGrid;
      if (gridView) gridView.hidden = !showGrid;
      if (listButton) listButton.setAttribute("aria-pressed", String(!showGrid));
      if (gridButton) gridButton.setAttribute("aria-pressed", String(showGrid));
      if (persist) {
        try { localStorage.setItem(viewKey, view); } catch (_) {}
      }
      document.dispatchEvent(new CustomEvent("livedock:view-change"));
    };

    if (listButton) listButton.addEventListener("click", () => setView("list", true));
    if (gridButton) gridButton.addEventListener("click", () => setView("grid", true));

    let savedView = "list";
    try {
      const value = localStorage.getItem(viewKey);
      if (value === "grid" || value === "list") savedView = value;
    } catch (_) {}
    setView(savedView, false);
  }

  const dialog = document.getElementById("endpoints-dialog");
  const endpointButtons = document.querySelectorAll(".endpoint-button");
  if (dialog && endpointButtons.length) {
    const title = dialog.querySelector("[data-endpoint-title]");
    const status = dialog.querySelector("[data-endpoint-status]");
    const rows = {
      main: dialog.querySelector('[data-endpoint-row="main"]'),
      sub: dialog.querySelector('[data-endpoint-row="sub"]'),
    };

    const setRow = (role, value) => {
      const row = rows[role];
      if (!row) return;
      const code = row.querySelector("code");
      const copy = row.querySelector("[data-copy-endpoint]");
      if (!value) {
        row.hidden = true;
        if (code) code.textContent = "";
        if (copy) copy.disabled = true;
        return;
      }
      row.hidden = false;
      if (code) code.textContent = value;
      if (copy) copy.disabled = false;
    };

    const open = (button) => {
      if (title) title.textContent = button.dataset.cameraName || "Câmera";
      if (status) status.textContent = "";
      setRow("main", button.dataset.mainEndpoint || "");
      setRow("sub", button.dataset.subEndpoint || "");
      if (typeof dialog.showModal === "function") dialog.showModal();
      else dialog.setAttribute("open", "");
    };

    for (const button of endpointButtons) {
      button.addEventListener("click", () => open(button));
    }

    for (const button of dialog.querySelectorAll("[data-copy-endpoint]")) {
      button.addEventListener("click", async () => {
        const row = button.closest("[data-endpoint-row]");
        const code = row ? row.querySelector("code") : null;
        const value = code ? code.textContent.trim() : "";
        if (!value) return;
        let copied = false;
        if (navigator.clipboard && window.isSecureContext) {
          try {
            await navigator.clipboard.writeText(value);
            copied = true;
          } catch (_) {
            copied = false;
          }
        }
        if (!copied) {
          try {
            const input = document.createElement("textarea");
            input.value = value;
            input.setAttribute("readonly", "");
            input.style.position = "fixed";
            input.style.opacity = "0";
            document.body.append(input);
            input.select();
            copied = document.execCommand("copy");
            input.remove();
          } catch (_) {
            copied = false;
          }
        }
        if (status) {
          status.textContent = copied
            ? "Endpoint copiado."
            : "Não foi possível copiar. Selecione o texto manualmente.";
        }
      });
    }

    const close = dialog.querySelector("[data-close-dialog]");
    if (close) close.addEventListener("click", () => {
      if (typeof dialog.close === "function") dialog.close();
      else dialog.removeAttribute("open");
    });
    dialog.addEventListener("click", (event) => {
      if (event.target !== dialog) return;
      if (typeof dialog.close === "function") dialog.close();
      else dialog.removeAttribute("open");
    });
  }

  const menus = [];
  for (const trigger of document.querySelectorAll("[popovertarget]")) {
    const menu = document.getElementById(trigger.getAttribute("popovertarget"));
    if (menu) menus.push({ trigger, menu });
  }

  if (menus.length) {
    const margin = 8;
    const gap = 6;

    const position = (menu, trigger) => {
      const anchor = trigger.getBoundingClientRect();
      const box = menu.getBoundingClientRect();
      const width = box.width || 180;
      const height = box.height || 0;
      const maxRight = window.innerWidth - margin;
      let left = anchor.right - width;
      if (left < margin) left = anchor.left;
      if (left + width > maxRight) left = Math.max(margin, maxRight - width);
      let top = anchor.bottom + gap;
      if (top + height > window.innerHeight - margin) {
        const above = anchor.top - gap - height;
        top = above >= margin
          ? above
          : Math.max(margin, window.innerHeight - margin - height);
      }
      menu.style.left = `${Math.round(left)}px`;
      menu.style.top = `${Math.round(top)}px`;
    };

    const isOpen = (menu) => {
      if (menu.getAttribute("data-fallback-open") === "true") return true;
      if (typeof menu.matches !== "function") return false;
      try {
        return menu.matches(":popover-open");
      } catch (_) {
        return false;
      }
    };

    const close = (entry) => {
      if (typeof entry.menu.hidePopover === "function" && isOpen(entry.menu)) {
        entry.menu.hidePopover();
      }
      entry.menu.removeAttribute("data-fallback-open");
      entry.trigger.setAttribute("aria-expanded", "false");
    };

    const open = (entry) => {
      for (const other of menus) {
        if (other !== entry) close(other);
      }
      if (typeof entry.menu.showPopover === "function") {
        if (!isOpen(entry.menu)) entry.menu.showPopover();
      } else {
        entry.menu.setAttribute("data-fallback-open", "true");
      }
      position(entry.menu, entry.trigger);
      entry.trigger.setAttribute("aria-expanded", "true");
    };

    for (const entry of menus) {
      entry.trigger.setAttribute("aria-haspopup", "menu");
      entry.trigger.setAttribute("aria-expanded", "false");

      if (typeof entry.menu.showPopover !== "function") {
        entry.trigger.addEventListener("click", (event) => {
          event.preventDefault();
          if (entry.menu.getAttribute("data-fallback-open") === "true") close(entry);
          else open(entry);
        });
      }

      entry.menu.addEventListener("toggle", (event) => {
        if (event.newState === "open") {
          position(entry.menu, entry.trigger);
          entry.trigger.setAttribute("aria-expanded", "true");
        } else {
          entry.trigger.setAttribute("aria-expanded", "false");
        }
      });

      entry.trigger.addEventListener("keydown", (event) => {
        if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
        event.preventDefault();
        open(entry);
        const items = Array.from(entry.menu.querySelectorAll(".menu-item"));
        const target = event.key === "ArrowDown" ? items[0] : items[items.length - 1];
        if (target) target.focus();
      });

      entry.menu.addEventListener("keydown", (event) => {
        const items = Array.from(entry.menu.querySelectorAll(".menu-item"));
        const index = items.indexOf(document.activeElement);
        if (event.key === "ArrowDown" || event.key === "ArrowUp") {
          event.preventDefault();
          const step = event.key === "ArrowDown" ? 1 : -1;
          const next = index < 0
            ? (step > 0 ? 0 : items.length - 1)
            : (index + step + items.length) % items.length;
          if (items[next]) items[next].focus();
          return;
        }
        if (event.key === "Home" || event.key === "End") {
          event.preventDefault();
          const target = event.key === "Home" ? items[0] : items[items.length - 1];
          if (target) target.focus();
          return;
        }
        if (event.key !== "Escape") return;
        event.preventDefault();
        close(entry);
        entry.trigger.focus();
      });

      entry.menu.addEventListener("focusout", (event) => {
        const next = event.relatedTarget;
        if (next && (entry.menu.contains(next) || entry.trigger.contains(next))) return;
        close(entry);
      });
    }

    document.addEventListener("click", (event) => {
      for (const entry of menus) {
        if (!isOpen(entry.menu)) continue;
        if (entry.menu.contains(event.target) || entry.trigger.contains(event.target)) continue;
        close(entry);
      }
    });

    document.addEventListener("keydown", (event) => {
      if (event.key !== "Escape") return;
      for (const entry of menus) {
        if (!isOpen(entry.menu)) continue;
        close(entry);
        entry.trigger.focus();
      }
    });

    document.addEventListener("livedock:view-change", () => {
      for (const entry of menus) close(entry);
    });

    window.addEventListener("resize", () => {
      for (const entry of menus) {
        if (isOpen(entry.menu)) position(entry.menu, entry.trigger);
      }
    });

    window.addEventListener("scroll", (event) => {
      for (const entry of menus) {
        if (isOpen(entry.menu) && !entry.menu.contains(event.target)) close(entry);
      }
    }, true);
  }
})();

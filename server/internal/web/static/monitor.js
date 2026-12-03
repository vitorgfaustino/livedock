(() => {
  "use strict";

  const grid = document.getElementById("monitor-grid");
  if (!grid) return;

  const stage = document.getElementById("monitor-stage");
  const empty = document.getElementById("stage-empty");
  const statusEl = document.getElementById("stage-status");
  const stageAlert = document.getElementById("stage-alert");
  const panel = document.getElementById("monitor-panel");
  const panelToggle = document.getElementById("panel-toggle");
  const panelClose = document.getElementById("panel-close");
  const fullscreenButton = document.getElementById("fullscreen-button");
  const statsButton = document.getElementById("stats-button");
  const indicatorsToggle = document.getElementById("indicators-toggle");
  const pagePrev = document.getElementById("page-prev");
  const pageNext = document.getElementById("page-next");
  const pageIndicator = document.getElementById("page-indicator");
  const protocolInputs = [...document.querySelectorAll('input[name="protocol"]')];
  const performanceSelect = document.getElementById("performance-select");
  const performanceHint = document.getElementById("performance-hint");
  const rotationToggle = document.getElementById("rotation-toggle");
  const rotationInput = document.getElementById("rotation-input");
  const rotationControls = document.getElementById("rotation-controls");
  const rotationChips = Array.from(document.querySelectorAll("#rotation-controls .chip"));
  const showNamesToggle = document.getElementById("show-names-toggle");
  const fitModeSelect = document.getElementById("fit-mode-select");
  const customizeGrid = document.getElementById("customize-grid");
  const gridEditActions = document.getElementById("grid-edit-actions");
  const gridEditSave = document.getElementById("grid-edit-save");
  const gridEditCancel = document.getElementById("grid-edit-cancel");
  const gridEditReset = document.getElementById("grid-edit-reset");
  const gridEditNote = document.getElementById("grid-edit-note");
  const gridEditBanner = document.getElementById("grid-edit-banner");
  const gridEditCount = document.getElementById("grid-edit-count");
  const wakeLockToggle = document.getElementById("wake-lock-toggle");
  const wakeLockRow = document.getElementById("wake-lock-row");
  const wakeLockStatus = document.getElementById("wake-lock-status");
  const volumeRange = document.getElementById("volume-range");
  const volumeToggle = document.getElementById("volume-toggle");
  const volumePanel = document.getElementById("volume-panel");
  const volumeOutput = document.getElementById("volume-output");
  const cameraSearch = document.getElementById("camera-search");
  const cameraSummary = document.getElementById("camera-summary");
  const cameraFilterEmpty = document.getElementById("camera-filter-empty");
  const panelDone = document.getElementById("panel-done");
  const panelBackdrop = document.getElementById("panel-backdrop");
  const panelSelectionCount = document.getElementById("panel-selection-count");
  const panelSelectedCount = document.getElementById("panel-selected-count");
  const selectAllButton = document.getElementById("select-all");
  const selectResultsButton = document.getElementById("select-results");
  const clearSelectionButton = document.getElementById("clear-selection");
  const cameraBulkNote = document.getElementById("camera-bulk-note");
  const layoutButtons = Array.from(document.querySelectorAll(".layout-option"));
  const checkboxes = Array.from(document.querySelectorAll('input[data-camera-id]'));
  const cameraChoices = document.getElementById("camera-choices");
  const selector = window.LiveDockSelector;
  const orderOps = window.LiveDockOrder;
  const fitOps = window.LiveDockFit;

  const csrf = grid.dataset.csrf;
  const userId = grid.dataset.userId;
  const storageKey = `livedock.monitor.v2.${userId}`;
  const legacyStorageKey = `livedock.monitor.v1.${userId}`;
  const layouts = new Set([1, 2, 4, 6, 9, 12]);
  const protocols = new Set(["auto", "webrtc", "hls"]);
  let allowedProtocols = { auto: true, hls: grid.dataset.allowHls !== "false", webrtc: grid.dataset.allowWebrtc !== "false" };
  const performanceLimits = new Set([0, 2, 4, 6, 9, 12]);
  const minRotation = 3;
  const maxRotation = 600;
  const pagination = window.LiveDockPagination;
  const cameraMap = new Map();

  for (const box of checkboxes) {
    const mainPath = box.dataset.cameraMainPath || box.dataset.cameraPath || "";
    const subPath = box.dataset.cameraSubPath || mainPath;
    cameraMap.set(box.value, {
      id: box.value,
      name: box.dataset.cameraName || "Câmera",
      path: mainPath,
      mainPath: mainPath,
      subPath: subPath,
      enabled: box.dataset.cameraEnabled === "true",
    });
  }

  let state = {
    layout: 2,
    protocol: "auto",
    selected: [],
    stats: false,
    indicators: true,
    showNames: true,
    fitMode: "contain",
    volume: 0.7,
    page: 0,
    activeLimit: 0,
    rotationSeconds: 0,
    rotationValue: 30,
    keepScreenOn: false,
  };
  let limitExplicit = false;
  try {
    const saved = JSON.parse(
      localStorage.getItem(storageKey) || localStorage.getItem(legacyStorageKey) || "null"
    );
    if (saved && layouts.has(Number(saved.layout)) && protocols.has(saved.protocol) && Array.isArray(saved.selected)) {
      state.layout = Number(saved.layout);
      state.protocol = saved.protocol;
      const seen = new Set();
      for (const id of saved.selected) {
        const camera = cameraMap.get(id);
        if (!camera || !camera.enabled || seen.has(id)) continue;
        seen.add(id);
        state.selected.push(id);
      }
      state.stats = saved.stats === true;
      state.indicators = saved.indicators !== false;
      state.showNames = saved.showNames !== false;
      if (["contain", "auto", "cover"].includes(saved.fitMode)) state.fitMode = saved.fitMode;
      state.volume = typeof saved.volume === "number" ? Math.min(1, Math.max(0, saved.volume)) : 0.7;
      state.page = Number.isInteger(saved.page) && saved.page >= 0 ? saved.page : 0;
      // v1 always persisted the old fixed default (6). Only an explicit v2
      // choice is treated as a manual limit; v1 migrates to automatic.
      limitExplicit = saved.limitExplicit === true && performanceLimits.has(Number(saved.activeLimit));
      state.activeLimit = limitExplicit ? Number(saved.activeLimit) : 0;
      const rotation = Number(saved.rotationSeconds);
      if (Number.isFinite(rotation) && rotation >= minRotation && rotation <= maxRotation) {
        state.rotationSeconds = rotation;
        state.rotationValue = rotation;
      }
      const rotationValue = Number(saved.rotationValue);
      if (Number.isFinite(rotationValue) && rotationValue >= minRotation && rotationValue <= maxRotation) {
        state.rotationValue = rotationValue;
      }
      state.keepScreenOn = saved.keepScreenOn === true;
    }
  } catch (_) {
    // Private browsing or a corrupt value: use defaults.
  }
  state.page = pagination.clampPage(
    state.page,
    pagination.pageCount(state.selected.length, state.layout, state.activeLimit)
  );

  const tiles = new Map();
  const players = new Map();
  const liveState = new Map();
  const pendingStarts = new Set();
  let startTimer = 0;
  let rotationTimer = 0;
  let pageActivatedAt = performance.now();
  let pageLiveAt = 0;
  let pageKey = "";
  let editingGrid = false;
  let editSnapshot = [];
  let screenLock = null;
  let requestingScreenLock = false;
  let visibilityPaused = document.hidden;
  let pollFailures = 0;
  let pollTimer = 0;
  let polling = false;
  let monitorStopped = false;
  let playbackSuspended = false;
  const deniedCameras = new Set();
  let audioCameraId = "";
  let pipCameraId = "";
  let lastPageChangeAt = 0;
  let controlsTimer = 0;
  let swipeStart = null;

  function persist() {
    try {
      localStorage.setItem(storageKey, JSON.stringify({
        ...state,
        limitExplicit,
      }));
    } catch (_) {
      // Persistence is optional; recording stays off.
    }
  }

  function setControlLabel(button, text, ariaLabel) {
    if (!button) return;
    const label = button.querySelector(".tile-control-label, .control-label");
    if (label) label.textContent = text;
    button.setAttribute("aria-label", ariaLabel || text);
  }

  function tileIcon(markup) {
    const span = document.createElement("span");
    span.className = "tile-control-icon";
    span.setAttribute("aria-hidden", "true");
    span.innerHTML = `<svg viewBox="0 0 24 24">${markup}</svg>`;
    return span;
  }

  function tileLabel(text) {
    const span = document.createElement("span");
    span.className = "tile-control-label";
    span.textContent = text;
    return span;
  }

  function tileNote() {
    const span = document.createElement("span");
    span.className = "tile-control-note";
    span.setAttribute("aria-hidden", "true");
    span.hidden = true;
    return span;
  }

  function selectedCameras() {
    return state.selected.map((id) => cameraMap.get(id)).filter(Boolean);
  }

  function pageSize() {
    return pagination.pageSize(state.layout, state.activeLimit);
  }

  function pageCount() {
    return pagination.pageCount(state.selected.length, state.layout, state.activeLimit);
  }

  function clampPage() {
    state.page = pagination.clampPage(state.page, pageCount());
  }

  function currentPageCameras() {
    return pagination.pageCameras(state.selected, state.layout, state.activeLimit, state.page)
      .map((id) => cameraMap.get(id))
      .filter(Boolean);
  }

  function setStatus(text, options) {
    if ((monitorStopped || playbackSuspended) && !options?.monitor) return;
    if (statusEl && statusEl.textContent !== text) statusEl.textContent = text;
    if (!stageAlert) return;
    if (options && options.alert) {
      stageAlert.textContent = text;
      stageAlert.hidden = false;
    } else {
      stageAlert.hidden = true;
      stageAlert.textContent = "";
    }
  }

  function updateStageStatus() {
    if (monitorStopped || playbackSuspended) return;
    if (state.selected.length === 0) {
      setStatus("Selecione uma câmera para iniciar.");
      return;
    }
    let live = 0;
    for (const value of liveState.values()) if (value === "live") live++;
    const protocol = state.protocol === "auto" ? "Automático" : state.protocol === "webrtc" ? "WebRTC" : "HLS";
    const limit = state.activeLimit ? ` · limite ${state.activeLimit}` : "";
    setStatus(
      `${live}/${currentPageCameras().length} ao vivo · layout ${state.layout} · ` +
      `${state.page + 1}/${pageCount()} · ${protocol}${limit}`
    );
  }

  function updateEmpty() {
    if (empty) empty.hidden = state.selected.length > 0;
  }

  function updatePageControls() {
    scheduleRotation();
    if (!pagePrev || !pageNext || !pageIndicator) return;
    const count = pageCount();
    const visible = count > 1 && !grid.classList.contains("is-maximized") && !pipCameraId;
    pagePrev.hidden = !visible;
    pageNext.hidden = !visible;
    pageIndicator.hidden = !visible;
    if (!visible) return;
    pagePrev.disabled = state.page <= 0;
    pageNext.disabled = state.page >= count - 1;
    pageIndicator.textContent = `${state.page + 1} de ${count}`;
  }

  function rotationPaused() {
    return !state.rotationSeconds || document.hidden || monitorStopped || playbackSuspended || pipCameraId ||
      editingGrid || panel?.classList.contains("is-open") ||
      grid.classList.contains("is-maximized") || pageCount() < 2;
  }

  function scheduleRotation() {
    clearTimeout(rotationTimer);
    rotationTimer = 0;
    if (rotationPaused()) return;
    rotationTimer = setTimeout(rotationTick, 250);
  }

  function rotationTick() {
    rotationTimer = 0;
    if (rotationPaused()) return;
    const now = performance.now();
    const cameras = currentPageCameras();
    const live = cameras.some((camera) => liveState.get(camera.id) === "live");
    if (live && !pageLiveAt) pageLiveAt = now;
    const interval = Math.max(minRotation, Math.min(maxRotation, state.rotationSeconds)) * 1000;
    if (live && now - pageLiveAt < interval) {
      rotationTimer = setTimeout(rotationTick, Math.min(1000, interval - (now - pageLiveAt)));
      return;
    }
    if (!live && now - pageActivatedAt < 8000) {
      rotationTimer = setTimeout(rotationTick, 1000);
      return;
    }
    const next = pagination.nextPlayablePage(state.selected, state.layout, state.activeLimit, state.page,
      (id) => cameraMap.get(id)?.enabled && !deniedCameras.has(id));
    if (next === null || next === state.page) {
      rotationTimer = setTimeout(rotationTick, 1000);
      return;
    }
    state.page = next;
    pageActivatedAt = now;
    pageLiveAt = 0;
    persist();
    render();
    updateStageStatus();
  }

  function setPerformanceLimit(limit) {
    if (!performanceLimits.has(limit) || limit === state.activeLimit) return;
    const anchor = pipCameraId || grid.querySelector(".camera-tile.is-maximized")?.dataset.cameraId || currentPageCameras()[0]?.id;
    state.activeLimit = limit;
    limitExplicit = limit > 0;
    state.page = pagination.pageForCamera(state.selected, anchor, state.layout, limit);
    persist();
    render();
    updatePerformanceHint();
  }

  function updatePerformanceHint() {
    if (!performanceHint) return;
    if (!state.activeLimit) {
      performanceHint.hidden = true;
      performanceHint.textContent = "";
      return;
    }
    const size = pageSize();
    const pages = pageCount();
    performanceHint.hidden = false;
    performanceHint.textContent = state.layout > size
      ? `Limite manual de ${size} câmeras por página; o layout ${state.layout} usa ${pages} páginas.`
      : `Limite manual de ${size} câmeras simultâneas.`;
  }

  function changePage(delta) {
    if (grid.classList.contains("is-maximized") || pipCameraId) return;
    const count = pageCount();
    if (count <= 1) return;
    const target = Math.min(Math.max(0, state.page + delta), count - 1);
    if (target === state.page) return;
    const now = performance.now();
    if (now - lastPageChangeAt < 350) return;
    lastPageChangeAt = now;
    state.page = target;
    pageActivatedAt = now;
    pageLiveAt = 0;
    persist();
    render();
    updateStageStatus();
    revealControls();
  }

  function setLayout(layout, announce) {
    if (!layouts.has(layout)) return;
    const firstVisible = currentPageCameras()[0]?.id;
    state.layout = layout;
    if (firstVisible) {
      state.page = pagination.pageForCamera(
        state.selected,
        firstVisible,
        layout,
        state.activeLimit
      );
    }
    clampPage();
    grid.dataset.layout = String(layout);
    for (const button of layoutButtons) {
      button.setAttribute("aria-pressed", String(Number(button.dataset.layout) === layout));
    }
    if (layout !== 1 && !grid.classList.contains("is-maximized")) {
      for (const player of players.values()) player.setStreamRole("sub");
    }
    persist();
    render();
    updatePageControls();
    updateProfileControls();
    if (announce) updateStageStatus();
  }

  function setProtocol(protocol) {
    if (!protocols.has(protocol) || !allowedProtocols[protocol] || protocol === state.protocol) return;
    state.protocol = protocol;
    for (const input of protocolInputs) input.checked = input.value === protocol;
    persist();
    for (const player of players.values()) player.restart();
    updateStageStatus();
  }

  function setIndicators(enabled) {
    state.indicators = enabled;
    if (indicatorsToggle) indicatorsToggle.checked = enabled;
    grid.classList.toggle("hide-indicators", !enabled);
    persist();
  }

  function setShowNames(enabled) {
    state.showNames = enabled;
    if (showNamesToggle) showNamesToggle.checked = enabled;
    grid.classList.toggle("hide-names", !enabled);
    persist();
  }

  function applyFitToTile(tile, video) {
    if (!tile || !video) return;
    const containerAspect = tile.clientWidth / Math.max(1, tile.clientHeight);
    const videoAspect = video.videoWidth && video.videoHeight ? video.videoWidth / video.videoHeight : 0;
    video.style.objectFit = fitOps.resolve(state.fitMode, containerAspect, videoAspect);
  }

  function applyFitMode() {
    for (const entry of tiles.values()) applyFitToTile(entry.tile, entry.video);
  }

  function setFitMode(mode) {
    if (!["contain", "auto", "cover"].includes(mode)) return;
    state.fitMode = mode;
    if (fitModeSelect) fitModeSelect.value = mode;
    applyFitMode();
    persist();
  }

  function setRotation(enabled, value) {
    const parsed = Math.round(Number(value));
    const seconds = Number.isFinite(parsed) ? Math.max(minRotation, Math.min(maxRotation, parsed)) : 30;
    state.rotationValue = seconds;
    state.rotationSeconds = enabled ? seconds : 0;
    if (rotationToggle) rotationToggle.checked = enabled;
    if (rotationInput) rotationInput.value = String(seconds);
    for (const chip of rotationChips) {
      chip.setAttribute("aria-pressed", String(enabled && Number(chip.dataset.seconds) === seconds));
    }
    if (rotationControls) {
      rotationControls.hidden = !enabled;
      rotationControls.classList.toggle("is-disabled", !enabled);
      rotationControls.querySelectorAll("input,button").forEach((element) => {
        element.disabled = !enabled;
      });
    }
    persist();
    scheduleRotation();
  }

  function setStats(enabled) {
    state.stats = enabled;
    statsButton.setAttribute("aria-pressed", String(enabled));
    setControlLabel(
      statsButton,
      enabled ? "Ocultar estatísticas" : "Estatísticas",
      enabled ? "Ocultar estatísticas" : "Mostrar estatísticas"
    );
    statsButton.title = enabled ? "Ocultar estatísticas" : "Mostrar estatísticas";
    for (const entry of tiles.values()) entry.stats.hidden = !enabled;
    for (const player of players.values()) {
      if (enabled) player.startStats();
      else player.stopStats();
      player.renderStats();
    }
    persist();
  }

  let filteredCameraCount = checkboxes.length;
  let cameraFilterActive = false;

  function eligibleCameraIds() {
    return checkboxes
      .filter((box) => cameraMap.get(box.value)?.enabled)
      .map((box) => box.value);
  }

  function visibleEligibleCameraIds() {
    return checkboxes
      .filter((box) => {
        const label = box.closest(".camera-choice");
        return cameraMap.get(box.value)?.enabled && label && !label.hidden;
      })
      .map((box) => box.value);
  }

  function updatePanelToggleLabel() {
    if (!panelToggle) return;
    const open = panel.classList.contains("is-open");
    const count = state.selected.length;
    const action = open ? "Fechar" : "Abrir";
    const suffix = count > 0 ? ` · ${selector.selectionLabel(count)}` : "";
    panelToggle.setAttribute("aria-label", `${action} seleção de câmeras${suffix}`);
    panelToggle.title = `${action} seleção de câmeras${suffix}`;
  }

  function updateSelectorSummary() {
    if (cameraSummary) {
      const nextSummary = selector.catalogSummary(
        checkboxes.length,
        filteredCameraCount,
        cameraFilterActive
      );
      if (cameraSummary.textContent !== nextSummary) cameraSummary.textContent = nextSummary;
    }
    if (panelSelectionCount) {
      panelSelectionCount.textContent = selector.selectionLabel(state.selected.length);
    }
    if (panelSelectedCount) {
      panelSelectedCount.textContent = String(state.selected.length);
      panelSelectedCount.hidden = state.selected.length === 0;
    }
    const selected = new Set(state.selected);
    const eligible = eligibleCameraIds();
    if (cameraBulkNote) {
      cameraBulkNote.hidden = !cameraFilterActive;
      cameraBulkNote.textContent = cameraFilterActive
        ? `“Selecionar todas” inclui ${eligible.length === 1 ? "a câmera elegível" : `as ${eligible.length} câmeras elegíveis`} do catálogo autorizado.`
        : "";
    }
    const visibleEligible = visibleEligibleCameraIds();
    if (selectAllButton) {
      selectAllButton.disabled = eligible.length === 0 || eligible.every((id) => selected.has(id));
    }
    if (selectResultsButton) {
      selectResultsButton.hidden = !cameraFilterActive;
      selectResultsButton.disabled = visibleEligible.length === 0 ||
        visibleEligible.every((id) => selected.has(id));
    }
    if (clearSelectionButton) clearSelectionButton.disabled = state.selected.length === 0;
    updatePanelToggleLabel();
  }

  function syncCameraSelection() {
    const selected = new Set(state.selected);
    for (const box of checkboxes) {
      const isSelected = selected.has(box.value);
      const camera = cameraMap.get(box.value);
      const enabled = Boolean(camera && camera.enabled);
      box.checked = isSelected;
      box.disabled = !enabled && !isSelected;
      const label = box.closest(".camera-choice");
      if (label) {
        label.classList.toggle("is-disabled", !enabled);
        const unavailable = label.querySelector(".camera-unavailable");
        if (unavailable) unavailable.hidden = enabled;
      }
    }
    updateSelectorSummary();
    if (editingGrid) renderCameraOrder();
  }

  function applyCameraFilter() {
    const query = cameraSearch ? cameraSearch.value : "";
    const matches = new Set(
      selector.filterCameras(
        checkboxes.map((box) => ({ id: box.value, name: box.dataset.cameraName || "" })),
        query
      ).map((camera) => camera.id)
    );
    let visible = 0;
    for (const box of checkboxes) {
      const show = matches.has(box.value);
      const label = box.closest(".camera-choice");
      if (label) label.hidden = !show;
      if (show) visible += 1;
    }
    filteredCameraCount = visible;
    cameraFilterActive = Boolean(query.trim());
    if (cameraFilterEmpty) cameraFilterEmpty.hidden = visible > 0 || checkboxes.length === 0;
    updateSelectorSummary();
  }

  function selectCamera(id, checked) {
    const camera = cameraMap.get(id);
    if (!camera) {
      syncCameraSelection();
      return;
    }
    if (checked && !camera.enabled) {
      setStatus("Essa câmera está indisponível.", { alert: true });
      syncCameraSelection();
      return;
    }
    const result = selector.toggleSelection(state.selected, id, checked);
    if (!result.changed) {
      syncCameraSelection();
      return;
    }
    state.selected = result.selected;
    clampPage();
    persist();
    render();
    updateStageStatus();
  }

  function applyBulkSelection(cameraIds, message) {
    const next = selector.mergeSelection(state.selected, cameraIds, eligibleCameraIds());
    if (next.length === state.selected.length) {
      syncCameraSelection();
      setStatus(message);
      return;
    }
    state.selected = next;
    clampPage();
    persist();
    render();
    setStatus(message);
  }

  function selectAllCameras() {
    applyBulkSelection(
      eligibleCameraIds(),
      "Todas as câmeras autorizadas foram selecionadas."
    );
  }

  function selectVisibleCameras() {
    applyBulkSelection(
      visibleEligibleCameraIds(),
      "As câmeras exibidas pela busca foram selecionadas."
    );
  }

  function clearSelection() {
    if (state.selected.length === 0) {
      setStatus("Nenhuma câmera está selecionada.");
      return;
    }
    state.selected = [];
    state.page = 0;
    persist();
    render();
    setStatus("Seleção limpa.");
    renderCameraOrder();
  }

  function cameraLabel(id) {
    return checkboxes.find((box) => box.value === id)?.closest(".camera-choice") || null;
  }

  function renderCameraOrder() {
    if (!cameraChoices) return;
    const catalog = checkboxes.map((box) => box.value);
    const order = editingGrid
      ? [...state.selected, ...catalog.filter((id) => !state.selected.includes(id))]
      : catalog;
    for (const id of order) {
      const label = cameraLabel(id);
      if (label) cameraChoices.append(label);
    }
    for (const box of checkboxes) {
      const label = box.closest(".camera-choice");
      if (!label) continue;
      const selected = state.selected.includes(box.value);
      label.draggable = editingGrid && selected;
      label.classList.toggle("is-editing", editingGrid && selected);
      const oldHandle = label.querySelector(".camera-drag-handle");
      if (oldHandle) oldHandle.remove();
      const old = label.querySelector(".camera-order-controls");
      if (old) old.remove();
      if (!editingGrid || !selected) continue;
      const handle = document.createElement("span");
      handle.className = "camera-drag-handle";
      handle.setAttribute("aria-hidden", "true");
      handle.innerHTML = '<svg viewBox="0 0 24 24"><circle cx="8" cy="6" r="1.5"/><circle cx="16" cy="6" r="1.5"/><circle cx="8" cy="12" r="1.5"/><circle cx="16" cy="12" r="1.5"/><circle cx="8" cy="18" r="1.5"/><circle cx="16" cy="18" r="1.5"/></svg>';
      label.prepend(handle);
      const controls = document.createElement("span");
      controls.className = "camera-order-controls";
      const up = document.createElement("button");
      up.type = "button";
      up.textContent = "↑";
      up.setAttribute("aria-label", `Mover ${box.dataset.cameraName || "câmera"} para cima`);
      up.disabled = state.selected.indexOf(box.value) === 0;
      up.addEventListener("click", (event) => {
        event.preventDefault();
        event.stopPropagation();
        moveGridCamera(box.value, -1);
      });
      const down = document.createElement("button");
      down.type = "button";
      down.textContent = "↓";
      down.setAttribute("aria-label", `Mover ${box.dataset.cameraName || "câmera"} para baixo`);
      down.disabled = state.selected.indexOf(box.value) === state.selected.length - 1;
      down.addEventListener("click", (event) => {
        event.preventDefault();
        event.stopPropagation();
        moveGridCamera(box.value, 1);
      });
      controls.append(up, down);
      label.append(controls);
    }
  }

  function moveGridCamera(id, delta) {
    const index = state.selected.indexOf(id);
    const target = index + delta;
    if (index < 0 || target < 0 || target >= state.selected.length) return;
    state.selected = orderOps.move(state.selected, id, delta);
    renderCameraOrder();
    syncCameraSelection();
    updateEditUi();
  }

  function dropGridCamera(sourceId, targetId) {
    if (sourceId === targetId) return;
    state.selected = orderOps.swap(state.selected, sourceId, targetId);
    renderCameraOrder();
    reorderCurrentTiles();
    syncCameraSelection();
    updateEditUi();
  }

  function enterGridEdit() {
    if (editingGrid) return;
    editSnapshot = [...state.selected];
    editingGrid = true;
    if (customizeGrid) customizeGrid.hidden = true;
    if (gridEditActions) gridEditActions.hidden = false;
    if (gridEditNote) gridEditNote.hidden = false;
    renderCameraOrder();
    updateEditUi();
    scheduleRotation();
    setStatus("Modo de personalização. Arraste ou use as setas para reordenar.");
  }

  function leaveGridEdit(save) {
    if (!editingGrid) return;
    const anchor = currentPageCameras()[0]?.id;
    if (!save) state.selected = [...editSnapshot];
    editingGrid = false;
    editSnapshot = [];
    if (customizeGrid) customizeGrid.hidden = false;
    if (gridEditActions) gridEditActions.hidden = true;
    if (gridEditNote) gridEditNote.hidden = true;
    renderCameraOrder();
    syncCameraSelection();
    updateEditUi();
    if (save) {
      if (anchor) {
        state.page = pagination.pageForCamera(state.selected, anchor, state.layout, state.activeLimit);
      }
      clampPage();
      persist();
      render();
      setStatus("Ordem da grade salva.");
    } else {
      render();
      setStatus("Personalização cancelada.");
    }
    scheduleRotation();
  }

  function resetGridOrder() {
    const catalog = checkboxes.map((box) => box.value);
    state.selected = catalog.filter((id) => state.selected.includes(id));
    renderCameraOrder();
    syncCameraSelection();
    updateEditUi();
  }

  function updateEditUi() {
    grid.classList.toggle("is-editing-grid", editingGrid);
    if (gridEditBanner) gridEditBanner.hidden = !editingGrid;
    if (gridEditCount) gridEditCount.textContent = `${state.selected.length} câmeras`;
    for (const [id, entry] of tiles) {
      const position = state.selected.indexOf(id) + 1;
      if (entry.positionBadge) entry.positionBadge.textContent = position > 0 ? String(position) : "";
      entry.tile.draggable = editingGrid;
      entry.maximize.disabled = editingGrid;
      entry.pip.disabled = editingGrid;
      entry.profile.disabled = editingGrid;
      entry.audio.disabled = editingGrid || entry.audio.disabled;
    }
    if (!editingGrid) {
      updateProfileControls();
      for (const player of players.values()) player.updateAudioControls();
    }
  }

  function reorderCurrentTiles() {
    const order = new Map(currentPageCameras().map((camera, index) => [camera.id, index]));
    const ordered = [...tiles.values()].sort((a, b) =>
      (order.get(a.tile.dataset.cameraId) ?? 999) - (order.get(b.tile.dataset.cameraId) ?? 999));
    for (const entry of ordered) grid.append(entry.tile);
    updateEditUi();
  }

  function moveTileOnPage(sourceId, targetId) {
    if (!editingGrid || sourceId === targetId) return;
    const pageIds = new Set(currentPageCameras().map((camera) => camera.id));
    if (!pageIds.has(sourceId) || !pageIds.has(targetId)) return;
    state.selected = orderOps.swap(state.selected, sourceId, targetId);
    renderCameraOrder();
    reorderCurrentTiles();
    syncCameraSelection();
    updateEditUi();
  }

  grid.addEventListener("dragstart", (event) => {
    if (!editingGrid) return;
    const tile = event.target.closest?.(".camera-tile");
    if (!tile) return;
    event.dataTransfer.setData("text/plain", tile.dataset.cameraId);
    event.dataTransfer.effectAllowed = "move";
    tile.classList.add("is-moving");
  });
  grid.addEventListener("dragover", (event) => {
    if (!editingGrid) return;
    const tile = event.target.closest?.(".camera-tile");
    if (!tile) return;
    event.preventDefault();
    event.dataTransfer.dropEffect = "move";
    for (const entry of tiles.values()) entry.tile.classList.toggle("is-drop-target", entry.tile === tile);
  });
  grid.addEventListener("dragleave", (event) => {
    const tile = event.target.closest?.(".camera-tile");
    if (tile) tile.classList.remove("is-drop-target");
  });
  grid.addEventListener("drop", (event) => {
    if (!editingGrid) return;
    const tile = event.target.closest?.(".camera-tile");
    if (!tile) return;
    event.preventDefault();
    const source = event.dataTransfer.getData("text/plain");
    const target = tile.dataset.cameraId;
    for (const entry of tiles.values()) entry.tile.classList.remove("is-drop-target", "is-moving");
    if (source && target) moveTileOnPage(source, target);
  });
  grid.addEventListener("dragend", () => {
    for (const entry of tiles.values()) entry.tile.classList.remove("is-drop-target", "is-moving");
  });

  function createTile(camera) {
    const tile = document.createElement("article");
    tile.className = "camera-tile";
    tile.dataset.cameraId = camera.id;
    tile.setAttribute("aria-label", `Câmera ${camera.name}`);

    const video = document.createElement("video");
    video.muted = true;
    video.autoplay = true;
    video.playsInline = true;
    video.setAttribute("playsinline", "");
    video.setAttribute("muted", "");
    video.width = 1280;
    video.height = 720;
    video.setAttribute("aria-label", `Vídeo de ${camera.name}`);

    const shade = document.createElement("div");
    shade.className = "tile-shade";

    const top = document.createElement("div");
    top.className = "tile-top";
    const name = document.createElement("p");
    name.className = "tile-name";
    name.textContent = camera.name;
    const badges = document.createElement("div");
    badges.className = "tile-badges";
    const stateBadge = document.createElement("span");
    stateBadge.className = "tile-badge";
    stateBadge.dataset.state = "loading";
    stateBadge.textContent = "conectando";
    const dot = document.createElement("span");
    dot.className = "tile-dot";
    dot.dataset.state = "loading";
    dot.setAttribute("aria-hidden", "true");
    const protocolBadge = document.createElement("span");
    protocolBadge.className = "tile-badge";
    protocolBadge.textContent = state.protocol === "hls" ? "HLS" : state.protocol === "webrtc" ? "WebRTC" : "Auto";
    const positionBadge = document.createElement("span");
    positionBadge.className = "tile-position";
    positionBadge.setAttribute("aria-label", "Posição na grade");
    badges.append(positionBadge, stateBadge, protocolBadge);
    top.append(name, badges);

    const controls = document.createElement("div");
    controls.className = "tile-controls";
    const profile = document.createElement("button");
    profile.type = "button";
    profile.className = "tile-profile";
    profile.textContent = "SUB ⇄";
    profile.addEventListener("click", () => toggleProfile(camera.id));
    const maximize = document.createElement("button");
    maximize.type = "button";
    maximize.dataset.maximized = "false";
    maximize.setAttribute("aria-pressed", "false");
    maximize.append(
      tileIcon(
        '<path class="maximize-open" d="M9 4H4v5M15 4h5v5M9 20H4v-5M15 20h5v-5"/>' +
        '<path class="maximize-close" d="M4 9h5V4M20 9h-5V4M4 15h5v5M20 15h-5v5"/>'
      ),
      tileLabel("Maximizar")
    );
    maximize.title = "Maximizar câmera";
    setControlLabel(maximize, "Maximizar", "Maximizar câmera");
    maximize.addEventListener("click", () => toggleMaximize(camera.id));
    const pip = document.createElement("button");
    pip.type = "button";
    pip.dataset.active = "false";
    pip.setAttribute("aria-pressed", "false");
    pip.append(
      tileIcon('<rect x="3" y="5" width="18" height="14" rx="2"/><rect x="12" y="12" width="7" height="5" rx="1"/>'),
      tileLabel("PiP")
    );
    pip.title = "Abrir Picture-in-Picture";
    setControlLabel(pip, "PiP", "Abrir Picture-in-Picture");
    pip.addEventListener("click", () => togglePip(camera.id));
    const audio = document.createElement("button");
    audio.type = "button";
    audio.disabled = true;
    audio.dataset.audioState = "unavailable";
    const audioNote = tileNote();
    audio.append(
      tileIcon(
        '<path d="M4 9.5h3.5L12 5.5v13L7.5 14.5H4z"/>' +
        '<path class="audio-waves" d="M15.5 9a4.2 4.2 0 0 1 0 6M18 6.5a7.5 7.5 0 0 1 0 11"/>' +
        '<path class="audio-slash" d="M15 9l6 6M21 9l-6 6"/>'
      ),
      tileLabel("Sem áudio"),
      audioNote
    );
    audio.title = "Sem áudio disponível";
    setControlLabel(audio, "Sem áudio", "Sem áudio disponível");
    audio.addEventListener("click", () => toggleAudio(camera.id));
    controls.append(profile, maximize, pip, audio);

    const stats = document.createElement("p");
    stats.className = "tile-stats";
    stats.hidden = !state.stats;

    let lastMaximizeGestureAt = 0;
    let lastTapAt = 0;
    let lastTapX = 0;
    let lastTapY = 0;
    const maximizeFromGesture = () => {
      const now = performance.now();
      if (now - lastMaximizeGestureAt < 450) return;
      lastMaximizeGestureAt = now;
      toggleMaximize(camera.id);
    };
    video.addEventListener("dblclick", (event) => {
      event.preventDefault();
      maximizeFromGesture();
    });
    video.addEventListener("pointerup", (event) => {
      if (event.pointerType === "mouse" || event.button !== 0) return;
      const now = performance.now();
      if (
        now - lastTapAt < 320 &&
        Math.hypot(event.clientX - lastTapX, event.clientY - lastTapY) < 30
      ) {
        event.preventDefault();
        lastTapAt = 0;
        maximizeFromGesture();
        return;
      }
      lastTapAt = now;
      lastTapX = event.clientX;
      lastTapY = event.clientY;
    });

    const stateLayer = document.createElement("div");
    stateLayer.className = "tile-state";
    stateLayer.dataset.kind = "loading";
    const editHandle = document.createElement("span");
    editHandle.className = "tile-edit-handle";
    editHandle.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="8" cy="6" r="1.5"/><circle cx="16" cy="6" r="1.5"/><circle cx="8" cy="12" r="1.5"/><circle cx="16" cy="12" r="1.5"/><circle cx="8" cy="18" r="1.5"/><circle cx="16" cy="18" r="1.5"/></svg> Arrastar';
    editHandle.setAttribute("aria-hidden", "true");

    video.addEventListener("loadedmetadata", () => applyFitToTile(tile, video));
    tile.append(video, shade, top, controls, stats, stateLayer, dot, editHandle);
    return {
      tile, video, stateLayer, stateBadge, dot, protocolBadge, positionBadge,
      profile, maximize, pip, audio, audioNote, stats,
    };
  }

  function render() {
    syncCameraSelection();
    const pageCameras = currentPageCameras();
    const nextPageKey = `${state.layout}|${state.page}|${pageCameras.map((camera) => camera.id).join(",")}`;
    if (nextPageKey !== pageKey) {
      pageKey = nextPageKey;
      pageActivatedAt = performance.now();
      pageLiveAt = 0;
    }
    grid.classList.toggle("hide-names", !state.showNames);
    const wanted = new Set(pageCameras.map((camera) => camera.id));
    for (const [id, entry] of tiles) {
      if (!wanted.has(id)) {
        stopPlayer(id, true);
        if (observer) observer.unobserve(entry.tile);
        entry.tile.remove();
        tiles.delete(id);
      }
    }
    for (const camera of pageCameras) {
      let entry = tiles.get(camera.id);
      if (!entry) {
        entry = createTile(camera);
        tiles.set(camera.id, entry);
        const player = new TilePlayer(camera, entry);
        players.set(camera.id, player);
        setTileState(entry, "loading", "Aguardando a grade", "A câmera inicia quando entra na área visível.");
      }
      grid.append(entry.tile);
    }
    if (grid.classList.contains("is-maximized") && !grid.querySelector(".camera-tile.is-maximized")) {
      grid.classList.remove("is-maximized");
    }
    updateEmpty();
    observeTiles();
    updatePageControls();
    updateProfileControls();
    updatePerformanceHint();
    applyFitMode();
    updateEditUi();
    updateStageStatus();
    syncWakeLock();
  }

  function setTileState(entry, kind, title, message, actions) {
    entry.stateLayer.replaceChildren();
    entry.stateLayer.dataset.kind = kind;
    entry.stateLayer.hidden = false;
    if (kind === "loading") {
      const spinner = document.createElement("div");
      spinner.className = "spinner";
      spinner.setAttribute("aria-hidden", "true");
      entry.stateLayer.append(spinner);
    }
    const heading = document.createElement("strong");
    heading.textContent = title;
    entry.stateLayer.append(heading);
    if (message) {
      const paragraph = document.createElement("p");
      paragraph.textContent = message;
      entry.stateLayer.append(paragraph);
    }
    if (actions && actions.length) {
      const row = document.createElement("div");
      row.className = "tile-state-actions";
      for (const action of actions) {
        const button = document.createElement("button");
        button.type = "button";
        button.textContent = action.label;
        button.addEventListener("click", action.run);
        row.append(button);
      }
      entry.stateLayer.append(row);
    }
  }

  function markState(cameraId, value) {
    liveState.set(cameraId, value);
    const entry = tiles.get(cameraId);
    if (entry) {
      entry.stateBadge.dataset.state = value;
      entry.stateBadge.textContent = value === "live" ? "ao vivo" : value === "error" ? "indisponível" : "conectando";
      if (entry.dot) entry.dot.dataset.state = value;
    }
    updateStageStatus();
  }

  class TilePlayer {
    constructor(camera, entry) {
      this.camera = camera;
      this.entry = entry;
      this.video = entry.video;
      this.active = false;
      this.hidden = false;
      this.attempts = 0;
      this.lockedHLS = false;
      this.currentProtocol = "";
      this.streamRole = "sub";
      this.preferredRole = "sub";
      this.audioHLS = false;
      this.fallbackTried = false;
      this.path = camera.subPath || camera.mainPath || camera.path;
      this.hasAudio = false;
      this.audioWanted = false;
      this.audioAttemptedHLS = false;
      this.audioProbeStarted = false;
      this.audioProbeTimer = 0;
      this.transportGeneration = 0;
      this.pc = null;
      this.hls = null;
      this.whepLocation = "";
      this.retryTimer = 0;
      this.watchdogTimer = 0;
      this.liveTimer = 0;
      this.statsTimer = 0;
      this.lastFrameAt = 0;
      this.frameCallback = 0;
      this.nativeHLS = false;
      this.frames = 0;
      this.lastFrames = 0;
      this.lastFramesAt = performance.now();
      this.fps = 0;
      this.bitrate = 0;
      this.lastBytes = 0;
      this.lastBytesAt = 0;
      this.hlsBytes = 0;
      this.hlsNominal = 0;
      this.whepBytes = 0;
      this.rtt = 0;
      this.loss = 0;
      this.dropped = 0;
      this.lastWidth = 0;
      this.lastHeight = 0;
      this.videoHandlers = {
        playing: () => this.markLive(),
        waiting: () => {
          if (this.currentProtocol) this.armWatchdog();
        },
        error: () => {
          if (this.active && this.currentProtocol === "hls" && this.nativeHLS) {
            this.fail("Falha de mídia HLS no navegador.");
          }
        },
        enterpictureinpicture: () => {
          if (!this.canPlay()) {
            document.exitPictureInPicture().catch(() => {});
            return;
          }
          pipCameraId = this.camera.id;
          stopOthers(this.camera.id, true);
          this.active = true;
          this.video.play().catch(() => {});
          this.setPipControl(true);
          updatePageControls();
          setStatus("Picture-in-Picture ativo. As demais conexões foram liberadas.");
        },
        leavepictureinpicture: () => {
          if (pipCameraId === this.camera.id) pipCameraId = "";
          this.setPipControl(false);
          updatePageControls();
          if (!this.canPlay()) return;
          if (document.hidden) {
            stopAll(true);
            setStatus("Picture-in-Picture encerrado; reprodução interrompida.");
          } else {
            setStatus("Picture-in-Picture encerrado. Retomando a grade…");
            startVisibleTiles();
          }
        },
      };
      for (const [type, handler] of Object.entries(this.videoHandlers)) this.video.addEventListener(type, handler);
    }

    canPlay() {
      return !monitorStopped && !playbackSuspended && !deniedCameras.has(this.camera.id) && this.camera.enabled;
    }

    setPipControl(active) {
      const label = active ? "Sair do Picture-in-Picture" : "Abrir Picture-in-Picture";
      this.entry.pip.dataset.active = String(active);
      this.entry.pip.setAttribute("aria-pressed", String(active));
      this.entry.pip.title = label;
      setControlLabel(this.entry.pip, active ? "Sair do PiP" : "PiP", label);
    }

    start() {
      if (this.active || !this.canPlay() || visibilityPaused) return;
      if (pipCameraId && pipCameraId !== this.camera.id) return;
      if (!this.path) this.path = this.camera.subPath || this.camera.mainPath || this.camera.path;
      this.active = true;
      this.attempts = 0;
      this.startStats();
      this.connect();
    }

    restart() {
      if (!this.active) return;
      this.stopTransport(true);
      this.attempts = 0;
      this.connect();
    }

    setStreamRole(role) {
      this.preferredRole = role;
      this.fallbackTried = false;
      const changed = this.applyStreamRole(
        this.audioWanted && this.audioAttemptedHLS ? "main" : role
      );
      updateProfileControls();
      return changed;
    }

    applyStreamRole(role) {
      const path = role === "main"
        ? (this.camera.mainPath || this.camera.subPath)
        : (this.camera.subPath || this.camera.mainPath);
      if (!path) return false;
      if (this.path === path) {
        this.streamRole = role;
        updateProfileControls();
        return false;
      }
      const wasActive = this.active;
      this.stopTransport(true);
      this.streamRole = role;
      this.path = path;
      this.attempts = 0;
      this.hasAudio = false;
      updateProfileControls();
      if (wasActive) {
        this.connect();
        return true;
      }
      return false;
    }

    stop(release) {
      this.active = false;
      clearTimeout(this.retryTimer);
      this.retryTimer = 0;
      this.stopStats();
      this.stopTransport(release);
      this.entry.stateLayer.hidden = true;
      this.entry.stats.hidden = true;
      markState(this.camera.id, "idle");
    }

    stopTransport(release) {
      this.transportGeneration++;
      clearTimeout(this.retryTimer);
      this.retryTimer = 0;
      clearTimeout(this.watchdogTimer);
      clearTimeout(this.liveTimer);
      clearTimeout(this.audioProbeTimer);
      this.watchdogTimer = 0;
      this.liveTimer = 0;
      this.audioProbeTimer = 0;
      this.audioProbeStarted = false;
      this.hasAudio = false;
      if (this.frameCallback && this.video.cancelVideoFrameCallback) {
        this.video.cancelVideoFrameCallback(this.frameCallback);
      }
      this.frameCallback = 0;
      if (this.hls) {
        try { this.hls.destroy(); } catch (_) {}
        this.hls = null;
      }
      if (this.pc) {
        const pc = this.pc;
        this.pc = null;
        try { pc.close(); } catch (_) {}
      }
      if (this.whepLocation) {
        const location = this.whepLocation;
        this.whepLocation = "";
        if (release) this.releaseWHEP(location);
      }
      if (this.nativeHLS) {
        this.nativeHLS = false;
        this.video.pause();
        this.video.removeAttribute("src");
        this.video.load();
      }
      if (this.video.srcObject) this.video.srcObject = null;
      this.video.pause();
      this.video.muted = true;
      this.currentProtocol = "";
      this.updateAudioControls();
    }

    releaseWHEP(location) {
      fetch(location, {
        method: "DELETE",
        headers: { "X-CSRF-Token": csrf },
        credentials: "same-origin",
        keepalive: true,
        cache: "no-store",
      }).catch(() => {});
    }

    connect() {
      if (!this.active || this.hidden || !this.canPlay()) return;
      clearTimeout(this.retryTimer);
      this.retryTimer = 0;
      this.fps = 0;
      this.bitrate = 0;
      this.lastBytes = 0;
      this.lastBytesAt = 0;
      this.hlsBytes = 0;
      this.hlsNominal = 0;
      this.rtt = 0;
      this.loss = 0;
      this.dropped = 0;
      this.lastWidth = 0;
      this.lastHeight = 0;
      if (!this.camera.enabled) {
        this.showUnavailable("Câmera desativada pelo administrador.");
        return;
      }
      if (!this.path) {
        this.showUnavailable("Nenhum stream disponível para esta câmera.");
        return;
      }
      let protocol = state.protocol;
      if (protocol === "auto") {
        const preferHLS = this.lockedHLS || !window.RTCPeerConnection || !allowedProtocols.webrtc;
        protocol = preferHLS && allowedProtocols.hls ? "hls" : "webrtc";
      }
      if (this.audioHLS && allowedProtocols.hls) protocol = "hls";
      if (protocol === "webrtc" && !window.RTCPeerConnection) {
        this.stopTransport(true);
        markState(this.camera.id, "error");
        setTileState(this.entry, "error", "WebRTC não suportado", "Este navegador não oferece WebRTC.", allowedProtocols.hls ? [{
          label: "Usar HLS",
          run: () => { this.lockedHLS = true; this.connect(); },
        }] : []);
        return;
      }
      this.entry.protocolBadge.textContent = protocol === "hls" ? "HLS" : "WebRTC";
      markState(this.camera.id, "loading");
      setTileState(this.entry, "loading", protocol === "hls" ? "Conectando por HLS" : "Conectando por WebRTC", "Aguardando o primeiro quadro.");
      if (protocol === "hls") {
        this.startHLS();
      } else {
        this.startWHEP();
      }
    }

    resetMediaElement() {
      this.video.pause();
      if (this.video.srcObject) this.video.srcObject = null;
      this.video.removeAttribute("src");
      this.video.load();
    }

    async startWHEP() {
      this.stopTransport(false);
      this.resetMediaElement();
      this.currentProtocol = "webrtc";
      const pc = new RTCPeerConnection({ iceServers: [] });
      this.pc = pc;
      const remote = new MediaStream();
      this.video.srcObject = remote;
      pc.addTransceiver("video", { direction: "recvonly" });
      pc.addTransceiver("audio", { direction: "recvonly" });
      pc.ontrack = (event) => {
        if (this.pc !== pc) return;
        if (event.track.kind === "audio") {
          // Track presence is not proof of audio delivery. A SUB stream can
          // expose a muted track; wait for packets/unmute before offering audio.
          this.hasAudio = !event.track.muted;
          event.track.enabled = this.audioWanted;
          event.track.addEventListener("unmute", () => {
            if (this.pc !== pc) return;
            this.hasAudio = true;
            this.updateAudioControls();
            if (this.audioWanted) this.enableAudioIfAvailable();
          }, { once: true });
          this.updateAudioControls();
        }
        if (event.streams && event.streams[0]) this.video.srcObject = event.streams[0];
        else remote.addTrack(event.track);
        this.playVideo();
      };
      pc.onconnectionstatechange = () => {
        if (this.pc !== pc) return;
        if (pc.connectionState === "failed") {
          this.handleFailure(new Error("WebRTC failed"));
        } else if (pc.connectionState === "disconnected") {
          setTimeout(() => {
            if (this.pc === pc && pc.connectionState === "disconnected") this.handleFailure(new Error("WebRTC disconnected"));
          }, 4000);
        }
      };
      try {
        const offer = await pc.createOffer();
        await pc.setLocalDescription(offer);
        await waitForICE(pc, 2500);
        if (this.pc !== pc) return;
        const response = await fetch(`/media/whep/${encodeURIComponent(this.path)}`, {
          method: "POST",
          headers: { "Content-Type": "application/sdp", "X-CSRF-Token": csrf },
          body: pc.localDescription.sdp,
          credentials: "same-origin",
          cache: "no-store",
        });
        if (!response.ok) {
          const error = new Error(`WHEP ${response.status}`);
          error.status = response.status;
          throw error;
        }
        const location = response.headers.get("Location");
        if (!location) throw new Error("WHEP sem Location");
        if (this.pc !== pc) {
          this.releaseWHEP(location);
          return;
        }
        this.whepLocation = location;
        const answer = await response.text();
        if (this.pc !== pc) return;
        await pc.setRemoteDescription({ type: "answer", sdp: answer });
        if (this.pc !== pc) return;
        this.playVideo();
        this.armWatchdog();
      } catch (error) {
        if (this.pc !== pc) return;
        this.handleFailure(error);
      }
    }

    startHLS() {
      this.stopTransport(false);
      this.resetMediaElement();
      this.currentProtocol = "hls";
      const url = `/media/hls/${encodeURIComponent(this.path)}/index.m3u8`;
      if (!window.Hls || !window.Hls.isSupported()) {
        if (this.video.canPlayType("application/vnd.apple.mpegurl")) {
          this.nativeHLS = true;
          this.video.src = url;
          this.playVideo();
          this.armWatchdog();
          return;
        }
        this.stopTransport(true);
        markState(this.camera.id, "error");
        setTileState(this.entry, "error", "HLS não suportado", "Este navegador não reproduz HLS neste modo. Use WebRTC.", [{
          label: "Usar WebRTC",
          run: () => {
            this.lockedHLS = false;
            this.connect();
          },
        }]);
        return;
      }
      const hls = new window.Hls({
        lowLatencyMode: false,
        enableWorker: true,
        backBufferLength: 10,
        maxBufferLength: 12,
        liveSyncDurationCount: 3,
        manifestLoadingTimeOut: 12000,
        levelLoadingTimeOut: 12000,
        fragLoadingTimeOut: 20000,
      });
      this.hls = hls;
      hls.on(window.Hls.Events.MANIFEST_PARSED, () => {
        if (this.hls !== hls) return;
        this.hasAudio ||= Boolean(hls.audioTracks && hls.audioTracks.length);
        this.updateAudioControls();
        this.playVideo();
        this.armWatchdog();
      });
      hls.on(window.Hls.Events.FRAG_LOADED, (_event, data) => {
        if (this.hls !== hls) return;
        const bytes = (data && data.payload && data.payload.length)
          || (data && data.frag && data.frag.stats && data.frag.stats.loaded)
          || 0;
        this.hlsBytes += bytes;
      });
      hls.on(window.Hls.Events.ERROR, (_event, data) => {
        if (!data.fatal || this.hls !== hls) return;
        if ([401, 403].includes(data.response?.code)) {
          this.deny("Acesso negado ou câmera removida. O fallback não contorna autorização.");
          return;
        }
        this.fail("O sinal HLS foi interrompido.");
      });
      hls.loadSource(url);
      hls.attachMedia(this.video);
    }

    handleFailure(error) {
      if (!this.active) return;
      if (error && [401, 403, 404].includes(error.status)) {
        this.deny("Acesso negado ou câmera removida. O fallback não contorna autorização.");
        return;
      }
      if (state.protocol === "auto" && allowedProtocols.hls && !this.lockedHLS) {
        this.lockedHLS = true;
        this.attempts = 0;
        this.stopTransport(true);
        setTileState(this.entry, "loading", "Tentando HLS", "WebRTC indisponível; alternando uma única vez para HLS.");
        this.retryTimer = setTimeout(() => this.connect(), 250);
        return;
      }
      this.fail("Não foi possível conectar. Verifique a câmera e a rede.", true);
    }

    deny(message) {
      deniedCameras.add(this.camera.id);
      this.active = false;
      this.stopStats();
      this.stopTransport(true);
      this.disableAudio();
      if (document.pictureInPictureElement === this.video) {
        document.exitPictureInPicture().catch(() => {});
      }
      markState(this.camera.id, "error");
      setTileState(this.entry, "error", "Acesso negado", message, []);
    }

    fail(message, allowHLS) {
      if (!this.active) return;
      if (this.audioHLS) {
        this.disableAudio();
        return;
      }
      const alternate = this.streamRole === "sub" ? "main" : "sub";
      const alternatePath = alternate === "main" ? this.camera.mainPath : this.camera.subPath;
      if (!this.fallbackTried && alternatePath && alternatePath !== this.path) {
        this.fallbackTried = true;
        this.applyStreamRole(alternate);
        return;
      }
      this.stopTransport(true);
      this.attempts += 1;
      const delay = Math.min(30000, 1500 * Math.pow(1.55, Math.min(this.attempts, 8)));
      markState(this.camera.id, "error");
      const actions = [{
        label: "Tentar agora",
        run: () => {
          clearTimeout(this.retryTimer);
          this.attempts = 0;
          this.fallbackTried = false;
          if (this.streamRole !== this.preferredRole) {
            this.applyStreamRole(this.preferredRole);
          } else {
            this.connect();
          }
        },
      }];
      if (allowHLS && allowedProtocols.hls && state.protocol !== "hls") {
        actions.unshift({
          label: "Usar HLS",
          run: () => {
            this.lockedHLS = true;
            this.attempts = 0;
            this.connect();
          },
        });
      }
      setTileState(this.entry, "error", "Sinal indisponível", `${message} Nova tentativa automática em ${Math.round(delay / 1000)} s.`, actions);
      this.retryTimer = setTimeout(() => this.connect(), delay);
    }

    showUnavailable(message) {
      this.active = false;
      this.stopStats();
      this.stopTransport(true);
      this.disableAudio();
      if (document.pictureInPictureElement === this.video) {
        document.exitPictureInPicture().catch(() => {});
      }
      markState(this.camera.id, "error");
      setTileState(this.entry, "error", "Câmera indisponível", message, []);
    }

    playVideo() {
      const generation = this.transportGeneration;
      this.video.play().catch(() => {
        if (this.active && this.transportGeneration === generation) this.showAutoplay();
      });
    }

    showAutoplay() {
      const generation = this.transportGeneration;
      setTileState(this.entry, "error", "Pronto para reproduzir", "O navegador bloqueou a reprodução automática.", [{
        label: "Iniciar vídeo",
        run: () => {
          if (!this.active || this.transportGeneration !== generation) return;
          this.video.play().then(() => {
            if (this.transportGeneration === generation) this.markLive();
          }).catch(() => {});
        },
      }]);
    }

    armWatchdog() {
      clearTimeout(this.watchdogTimer);
      if (!this.active) return;
      this.lastFrameAt = performance.now();
      if (this.video.requestVideoFrameCallback) {
        const generation = this.transportGeneration;
        const tick = () => {
          if (!this.active || this.transportGeneration !== generation) return;
          this.lastFrameAt = performance.now();
          this.frames += 1;
          this.frameCallback = this.video.requestVideoFrameCallback(tick);
        };
        if (this.frameCallback && this.video.cancelVideoFrameCallback) this.video.cancelVideoFrameCallback(this.frameCallback);
        this.frameCallback = this.video.requestVideoFrameCallback(tick);
      }
      this.watchdogTimer = setTimeout(() => this.checkFrames(), 13000);
    }

    checkFrames() {
      if (!this.active) return;
      const stale = this.video.requestVideoFrameCallback
        ? performance.now() - this.lastFrameAt > 12000
        : this.video.readyState < 2;
      if (stale) {
        this.fail("A origem não está entregando vídeo.", true);
        return;
      }
      this.watchdogTimer = setTimeout(() => this.checkFrames(), 6000);
    }

    startStats() {
      this.stopStats();
      if (state.stats) {
        this.statsTimer = setInterval(() => this.pollStats(), 2000);
      }
      this.renderStats();
    }

    stopStats() {
      clearInterval(this.statsTimer);
      this.statsTimer = 0;
    }

    async pollStats() {
      if (!this.active) return;
      const now = performance.now();
      const elapsed = Math.max(0.001, (now - this.lastFramesAt) / 1000);
      const computedFPS = (this.frames - this.lastFrames) / elapsed;
      this.lastFrames = this.frames;
      this.lastFramesAt = now;
      if (computedFPS > 0) this.fps = Math.round(computedFPS);
      try {
        const quality = this.video.getVideoPlaybackQuality ? this.video.getVideoPlaybackQuality() : null;
        if (quality) this.dropped = quality.droppedVideoFrames || 0;
      } catch (_) {}
      if (this.currentProtocol === "hls") {
        this.hlsNominal = this.hls && this.hls.levels && this.hls.levels[this.hls.currentLevel]
          ? this.hls.levels[this.hls.currentLevel].bitrate : 0;
        const delta = this.hlsBytes - this.lastBytes;
        this.lastBytes = this.hlsBytes;
        if (this.lastBytesAt) {
          this.bitrate = Math.max(0, Math.round((delta * 8) / Math.max(0.5, (now - this.lastBytesAt) / 1000)));
        }
        this.lastBytesAt = now;
      } else if (this.currentProtocol === "webrtc" && this.pc) {
        const pc = this.pc;
        try {
          const report = await pc.getStats();
          if (this.pc !== pc || !this.active || !state.stats) return;
          let bytes = 0;
          let audioBytes = 0;
          let audioPackets = 0;
          report.forEach((stat) => {
            if (stat.type === "inbound-rtp" && (stat.kind === "video" || stat.mediaType === "video")) {
              bytes = stat.bytesReceived || 0;
              if (stat.framesPerSecond) this.fps = Math.round(stat.framesPerSecond);
              if (stat.packetsLost) this.loss = stat.packetsLost;
              if (stat.frameWidth && this.video.videoWidth === 0) this.lastWidth = stat.frameWidth;
              if (stat.frameHeight && this.video.videoHeight === 0) this.lastHeight = stat.frameHeight;
            }
            if (stat.type === "inbound-rtp" && (stat.kind === "audio" || stat.mediaType === "audio")) {
              audioBytes = stat.bytesReceived || 0;
              audioPackets = stat.packetsReceived || 0;
            }
            if (stat.type === "candidate-pair" && stat.state === "succeeded" && stat.nominated && stat.currentRoundTripTime) {
              this.rtt = stat.currentRoundTripTime;
            }
          });
          if (audioBytes > 0 && audioPackets > 0) {
            if (!this.hasAudio) {
              this.hasAudio = true;
              this.updateAudioControls();
              if (this.audioWanted) this.enableAudioIfAvailable();
            }
          }
          if (this.lastBytesAt && bytes >= this.lastBytes) {
            this.bitrate = Math.round(((bytes - this.lastBytes) * 8) / Math.max(0.5, (now - this.lastBytesAt) / 1000));
          }
          this.lastBytes = bytes;
          this.lastBytesAt = now;
        } catch (_) {}
      }
      this.renderStats();
    }

    renderStats() {
      const element = this.entry.stats;
      if (!element) return;
      if (!this.active || !state.stats) {
        element.hidden = true;
        return;
      }
      element.hidden = false;
      const width = this.video.videoWidth || this.lastWidth || 0;
      const height = this.video.videoHeight || this.lastHeight || 0;
      const resolution = width && height ? `${width}×${height}` : "—";
      const fps = this.fps ? `${this.fps} fps` : "— fps";
      const bitrate = this.bitrate ? formatBitrate(this.bitrate) : this.hlsNominal ? `${formatBitrate(this.hlsNominal)} nominal` : "—";
      const lost = this.loss > 0 ? `${this.loss} perdidos` : `${this.dropped} descartados`;
      const proto = this.currentProtocol === "webrtc" ? "WebRTC" : this.currentProtocol === "hls" ? "HLS" : "—";
      const rtt = this.rtt > 0 ? ` · ${Math.round(this.rtt * 1000)} ms` : "";
      element.textContent = `${resolution} · ${fps}\n${bitrate} · ${lost}\n${proto}${rtt}`;
    }

    markLive() {
      if (!this.active || !this.currentProtocol) return;
      this.entry.stateLayer.hidden = true;
      markState(this.camera.id, "live");
      if (!pageLiveAt && currentPageCameras().some((camera) => camera.id === this.camera.id)) {
        pageLiveAt = performance.now();
        scheduleRotation();
      }
      this.detectAudio();
      if (this.audioWanted) this.enableAudioIfAvailable();
      clearTimeout(this.liveTimer);
      this.liveTimer = setTimeout(() => { this.attempts = 0; }, 5000);
    }

    detectAudio() {
      if (this.currentProtocol === "hls" && this.hls) {
        this.hasAudio ||= Boolean(this.hls.audioTracks && this.hls.audioTracks.length);
      } else if (this.currentProtocol === "webrtc" && this.pc) {
        if (!this.hasAudio && !this.audioProbeStarted) {
          this.audioProbeStarted = true;
          const pc = this.pc;
          this.audioProbeTimer = setTimeout(() => {
            if (this.pc !== pc) return;
            this.audioProbeTimer = 0;
            this.updateAudioControls();
          }, 3100);
        }
      } else if (this.video.audioTracks) {
        this.hasAudio = this.video.audioTracks.length > 0;
      }
      if (!this.hasAudio && this.audioWanted && this.audioAttemptedHLS) {
        this.disableAudio();
        return;
      }
      this.updateAudioControls();
    }

    updateAudioControls() {
      const button = this.entry.audio;
      if (!button) return;
      const active = audioCameraId === this.camera.id && this.audioWanted;
      const note = this.entry.audioNote;
      if (!this.hasAudio) {
        const probing = this.audioProbeTimer !== 0;
        const canTry = allowedProtocols.hls && !probing && !this.audioAttemptedHLS && this.active &&
          (this.currentProtocol === "webrtc" ||
            (this.streamRole === "sub" && this.camera.mainPath && this.camera.mainPath !== this.path));
        const audioState = probing ? "probing" : canTry ? "hls" : "unavailable";
        const label = probing ? "Verificando áudio…" : canTry ? "Áudio via HLS" : "Sem áudio";
        button.dataset.audioState = audioState;
        button.disabled = probing || !canTry;
        button.setAttribute("aria-pressed", "false");
        setControlLabel(button, label, label);
        button.title = canTry
          ? "Tentar obter áudio pelo stream MAIN via HLS"
          : "Este stream não expõe áudio compatível";
        if (note) {
          note.textContent = probing ? "…" : canTry ? "HLS" : "";
          note.hidden = !note.textContent;
        }
        return;
      }
      button.disabled = false;
      button.dataset.audioState = active ? "active" : "available";
      button.setAttribute("aria-pressed", String(active));
      const label = active ? "Silenciar" : "Ativar áudio";
      setControlLabel(button, label, active ? "Silenciar áudio" : "Ativar áudio");
      button.title = active ? "Silenciar áudio" : "Ativar áudio";
      if (note) {
        note.textContent = "";
        note.hidden = true;
      }
    }

    tryAudio() {
      if (!this.active || !allowedProtocols.hls) return;
      this.audioWanted = true;
      this.audioAttemptedHLS = true;
      this.audioHLS = true;
      const switchMain = this.streamRole === "sub" &&
        this.camera.mainPath && this.camera.mainPath !== this.path;
      if (switchMain) {
        setTileState(this.entry, "loading", "Tentando áudio no MAIN", "Abrindo o stream MAIN via HLS para obter a faixa de áudio.");
        const started = this.applyStreamRole("main");
        if (!started && !this.currentProtocol) this.connect();
      } else if (this.currentProtocol === "webrtc") {
        setTileState(this.entry, "loading", "Tentando áudio via HLS", "WebRTC não oferece a faixa de áudio; alternando para HLS.");
        this.restart();
      } else {
        this.updateAudioControls();
      }
    }

    enableAudioIfAvailable() {
      if (!this.hasAudio || audioCameraId !== this.camera.id) return;
      this.audioWanted = true;
      this.video.muted = false;
      this.video.volume = state.volume;
      if (this.pc) {
        try {
          for (const receiver of this.pc.getReceivers()) {
            if (receiver.track && receiver.track.kind === "audio") receiver.track.enabled = true;
          }
        } catch (_) {}
      }
      this.playVideo();
      this.updateAudioControls();
    }

    disableAudio() {
      const restoreTransport = this.audioHLS;
      this.audioHLS = false;
      this.audioAttemptedHLS = false;
      this.audioWanted = false;
      if (audioCameraId === this.camera.id) audioCameraId = "";
      this.video.muted = true;
      if (this.pc) {
        try {
          for (const receiver of this.pc.getReceivers()) {
            if (receiver.track && receiver.track.kind === "audio") receiver.track.enabled = false;
          }
        } catch (_) {}
      }
      if (restoreTransport) {
        this.fallbackTried = false;
        if (!this.applyStreamRole(this.preferredRole) && this.active) this.restart();
      }
      this.updateAudioControls();
    }
  }

  function waitForICE(pc, timeout) {
    if (pc.iceGatheringState === "complete") return Promise.resolve();
    return new Promise((resolve) => {
      const timer = setTimeout(done, timeout);
      function done() {
        clearTimeout(timer);
        pc.removeEventListener("icegatheringstatechange", check);
        resolve();
      }
      function check() {
        if (pc.iceGatheringState === "complete") done();
      }
      pc.addEventListener("icegatheringstatechange", check);
    });
  }

  function stopPlayer(cameraId, release) {
    pendingStarts.delete(cameraId);
    const player = players.get(cameraId);
    if (player) {
      player.stop(release);
      for (const [type, handler] of Object.entries(player.videoHandlers)) player.video.removeEventListener(type, handler);
      if (document.pictureInPictureElement === player.video) {
        player.setPipControl(false);
        document.exitPictureInPicture().catch(() => {});
      }
      players.delete(cameraId);
    }
    liveState.delete(cameraId);
    if (audioCameraId === cameraId) audioCameraId = "";
    if (pipCameraId === cameraId) pipCameraId = "";
  }

  function stopOthers(keepId, release) {
    for (const id of Array.from(players.keys())) {
      if (id !== keepId) stopPlayer(id, release);
    }
  }

  function updateAudioButtons() {
    for (const player of players.values()) player.updateAudioControls();
  }

  function toggleAudio(cameraId) {
    if (editingGrid) return;
    const player = players.get(cameraId);
    if (!player) return;
    if (audioCameraId === cameraId && player.audioWanted) {
      player.disableAudio();
      audioCameraId = "";
      updateAudioButtons();
      return;
    }
    for (const [id, other] of players) {
      if (id !== cameraId) other.disableAudio();
    }
    if (!player.hasAudio) {
      if (player.currentProtocol === "webrtc" ||
          (player.streamRole === "sub" && player.camera.mainPath && player.camera.mainPath !== player.path)) {
        audioCameraId = cameraId;
        player.tryAudio();
        updateAudioButtons();
        return;
      }
      setStatus("Este stream não expõe áudio compatível.", { alert: true });
      audioCameraId = "";
      updateAudioButtons();
      return;
    }
    audioCameraId = cameraId;
    player.enableAudioIfAvailable();
    updateAudioButtons();
  }

  async function togglePip(cameraId) {
    if (editingGrid) return;
    if (document.pictureInPictureElement) {
      try { await document.exitPictureInPicture(); } catch (_) {}
      return;
    }
    const player = players.get(cameraId);
    const entry = tiles.get(cameraId);
    if (!player?.canPlay() || !entry) return;
    if (!document.pictureInPictureEnabled || typeof entry.video.requestPictureInPicture !== "function") {
      setStatus("Picture-in-Picture não é suportado por este navegador.", { alert: true });
      return;
    }
    try {
      await entry.video.requestPictureInPicture();
    } catch (_) {
      setStatus("Não foi possível abrir o Picture-in-Picture.", { alert: true });
    }
  }

  function toggleProfile(cameraId) {
    if (editingGrid) return;
    const player = players.get(cameraId);
    if (!player) return;
    player.fallbackTried = false;
    player.setStreamRole(player.streamRole === "main" ? "sub" : "main");
    updateProfileControls();
    updateStageStatus();
  }

  function updateProfileControls() {
    for (const [id, entry] of tiles) {
      const player = players.get(id);
      const eligible = state.layout === 1 || entry.tile.classList.contains("is-maximized");
      if (!eligible) {
        entry.profile.hidden = true;
        continue;
      }
      entry.profile.hidden = false;
      const role = (player?.streamRole || "sub").toUpperCase();
      const camera = cameraMap.get(id);
      const hasBoth = Boolean(
        camera &&
        camera.mainPath &&
        camera.subPath &&
        camera.mainPath !== camera.subPath
      );
      entry.profile.textContent = hasBoth ? `${role} ⇄` : role;
      entry.profile.disabled = !hasBoth;
      entry.profile.title = hasBoth
        ? `${role} em reprodução. Alternar para ${role === "MAIN" ? "SUB — econômico" : "MAIN — alta qualidade"}.`
        : `${role} — único perfil disponível.`;
      entry.profile.setAttribute(
        "aria-label",
        hasBoth
          ? `Perfil ${role}. Alternar MAIN — alta qualidade ou SUB — econômico.`
          : `Perfil ${role}. Único perfil disponível.`
      );
    }
  }

  function toggleMaximize(cameraId) {
    if (editingGrid) return;
    if (pipCameraId) {
      setStatus("Saia do Picture-in-Picture para alterar a grade.", { alert: true });
      return;
    }
    const tile = tiles.get(cameraId)?.tile;
    if (!tile) return;
    const maximizing = !tile.classList.contains("is-maximized");
    for (const [id, entry] of tiles) {
      const isTarget = id === cameraId;
      entry.tile.classList.toggle("is-maximized", maximizing && isTarget);
      if (maximizing && !isTarget) {
        stopPlayer(id, true);
      }
    }
    grid.classList.toggle("is-maximized", maximizing);
    const player = players.get(cameraId);
    if (maximizing && player?.canPlay()) {
      const wasActive = player.active;
      player.active = true;
      const started = player.setStreamRole("main");
      if (!started && !wasActive) player.connect();
    }
    for (const [id, entry] of tiles) {
      if (id !== cameraId) continue;
      entry.maximize.dataset.maximized = String(maximizing);
      entry.maximize.setAttribute("aria-pressed", String(maximizing));
      entry.maximize.title = maximizing ? "Restaurar a grade" : "Maximizar câmera";
      setControlLabel(
        entry.maximize,
        maximizing ? "Restaurar" : "Maximizar",
        maximizing ? "Restaurar a grade" : "Maximizar câmera"
      );
    }
    if (!maximizing) {
      for (const camera of currentPageCameras()) {
        let restored = players.get(camera.id);
        if (!restored) {
          const entry = tiles.get(camera.id);
          if (entry) {
            restored = new TilePlayer(camera, entry);
            players.set(camera.id, restored);
          }
        }
        if (restored) restored.setStreamRole("sub");
      }
      startVisibleTiles();
    }
    updatePageControls();
    updateProfileControls();
    setStatus(maximizing ? "Câmera maximizada. As demais conexões foram liberadas." : "Grade restaurada.");
  }

  function closeMaximized() {
    for (const [id, entry] of tiles) {
      if (!entry.tile.classList.contains("is-maximized")) continue;
      entry.maximize.click();
      return;
    }
  }

  function formatBitrate(bitsPerSecond) {
    if (!bitsPerSecond || bitsPerSecond <= 0) return "—";
    if (bitsPerSecond >= 1000000) return `${(bitsPerSecond / 1000000).toFixed(1)} Mbps`;
    return `${Math.round(bitsPerSecond / 1000)} kbps`;
  }

  function isOnScreen(element) {
    const rect = element.getBoundingClientRect();
    return rect.bottom > 0 && rect.top < window.innerHeight && rect.right > 0 && rect.left < window.innerWidth;
  }

  function ensurePlayers() {
    for (const camera of currentPageCameras()) {
      if (players.has(camera.id)) continue;
      const entry = tiles.get(camera.id);
      if (entry && tileEligible(camera.id, entry)) players.set(camera.id, new TilePlayer(camera, entry));
    }
  }

  function tileEligible(id, entry) {
    return (!pipCameraId || pipCameraId === id) &&
      (!grid.classList.contains("is-maximized") || entry.tile.classList.contains("is-maximized"));
  }

  function queueStart(id) {
    const player = players.get(id);
    if (!player || player.active || !player.canPlay() || visibilityPaused) return;
    pendingStarts.add(id);
    if (!startTimer) startTimer = setTimeout(startNextTile, 0);
  }

  function startNextTile() {
    startTimer = 0;
    for (const id of pendingStarts) {
      pendingStarts.delete(id);
      const entry = tiles.get(id);
      if (!entry || !tileEligible(id, entry) || !isOnScreen(entry.tile)) continue;
      players.get(id)?.start();
      break;
    }
    if (pendingStarts.size) startTimer = setTimeout(startNextTile, 120);
  }

  function startVisibleTiles() {
    if (visibilityPaused) return;
    ensurePlayers();
    for (const [id, entry] of tiles) {
      if (tileEligible(id, entry) && isOnScreen(entry.tile)) queueStart(id);
    }
  }

  const observer = "IntersectionObserver" in window ? new IntersectionObserver((entries) => {
    for (const entry of entries) {
      if (!entry.isIntersecting || visibilityPaused) continue;
      queueStart(entry.target.dataset.cameraId);
    }
  }, { root: stage, rootMargin: "160px" }) : null;

  function observeTiles() {
    if (!observer) {
      startVisibleTiles();
      return;
    }
    for (const entry of tiles.values()) observer.observe(entry.tile);
  }

  function stopAll(release) {
    clearTimeout(startTimer);
    startTimer = 0;
    pendingStarts.clear();
    for (const id of Array.from(players.keys())) stopPlayer(id, release);
    for (const [id, entry] of tiles) {
      entry.stateLayer.hidden = true;
      markState(id, "idle");
    }
  }

  function shutdown(release) {
    monitorStopped = true;
    clearInterval(pollTimer);
    clearTimeout(rotationTimer);
    pipCameraId = "";
    audioCameraId = "";
    stopAll(release);
    syncWakeLock();
  }

  function wantsWakeLock() {
    return state.keepScreenOn && state.selected.length > 0 && !document.hidden && !monitorStopped && !playbackSuspended;
  }

  async function syncWakeLock() {
    if (!wakeLockToggle || !navigator.wakeLock) return;
    if (!wantsWakeLock()) {
      wakeLockStatus.hidden = true;
      const lock = screenLock;
      screenLock = null;
      if (lock) await lock.release().catch(() => {});
      return;
    }
    if (screenLock || requestingScreenLock) return;
    requestingScreenLock = true;
    try {
      const lock = await navigator.wakeLock.request("screen");
      if (!wantsWakeLock()) {
        await lock.release();
        return;
      }
      screenLock = lock;
      wakeLockStatus.hidden = true;
      lock.addEventListener("release", () => {
        if (screenLock !== lock) return;
        screenLock = null;
        if (wantsWakeLock()) {
          wakeLockStatus.textContent = "O sistema liberou o bloqueio de tela.";
          wakeLockStatus.hidden = false;
        }
      });
    } catch (_) {
      if (wantsWakeLock()) {
        wakeLockStatus.textContent = "O navegador não conseguiu manter a tela ligada.";
        wakeLockStatus.hidden = false;
      }
    } finally {
      requestingScreenLock = false;
    }
  }

  function panelFocusable() {
    return Array.from(panel.querySelectorAll(
      'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
    )).filter((element) => !element.hidden && element.getClientRects().length > 0);
  }

  function openPanel() {
    if (!panel || !panelToggle || panel.classList.contains("is-open")) return;
    closeVolume({ restoreFocus: false });
    document.dispatchEvent(new CustomEvent("livedock:offcanvas-open", { detail: { source: "panel" } }));
    panel.classList.add("is-open");
    scheduleRotation();
    panelToggle.setAttribute("aria-expanded", "true");
    updatePanelToggleLabel();
    if (panelBackdrop) panelBackdrop.hidden = false;
    document.body.classList.add("panel-open");
    if (stage) stage.inert = true;
    panelClose.focus({ preventScroll: true });
  }

  function closePanel(options) {
    const settings = options || {};
    if (!panel || !panel.classList.contains("is-open")) return;
    panel.classList.remove("is-open");
    scheduleRotation();
    panelToggle.setAttribute("aria-expanded", "false");
    updatePanelToggleLabel();
    if (panelBackdrop) panelBackdrop.hidden = true;
    document.body.classList.remove("panel-open");
    if (stage) stage.inert = false;
    if (settings.restoreFocus !== false) panelToggle.focus({ preventScroll: true });
  }

  function updateVolumeVisual() {
    const percent = Math.round(state.volume * 100);
    if (volumeRange) {
      volumeRange.value = String(state.volume);
      volumeRange.style.setProperty("--volume-fill", `${state.volume * 100}%`);
    }
    if (volumeOutput) volumeOutput.textContent = `${percent}%`;
    if (volumeToggle) {
      volumeToggle.setAttribute("aria-label", `Ajustar volume: ${percent}%`);
      volumeToggle.title = `Ajustar volume: ${percent}%`;
      volumeToggle.dataset.level = state.volume === 0 ? "muted" : state.volume < 0.5 ? "low" : "high";
    }
  }

  function setVolume(value) {
    state.volume = Math.min(1, Math.max(0, Number(value) || 0));
    updateVolumeVisual();
    const player = players.get(audioCameraId);
    if (player) player.video.volume = state.volume;
    persist();
  }

  function openVolume() {
    if (!volumePanel || !volumeToggle) return;
    volumePanel.classList.add("is-open");
    volumeToggle.setAttribute("aria-expanded", "true");
    updateVolumeVisual();
    if (volumeRange) volumeRange.focus({ preventScroll: true });
  }

  function closeVolume(options) {
    const settings = options || {};
    if (!volumePanel || !volumePanel.classList.contains("is-open")) return;
    volumePanel.classList.remove("is-open");
    volumeToggle.setAttribute("aria-expanded", "false");
    if (settings.restoreFocus !== false) volumeToggle.focus({ preventScroll: true });
  }

  function syncControls() {
    grid.dataset.layout = String(state.layout);
    for (const button of layoutButtons) {
      button.setAttribute("aria-pressed", String(Number(button.dataset.layout) === state.layout));
    }
    syncProtocolOptions();
    if (performanceSelect) performanceSelect.value = String(state.activeLimit);
    updatePerformanceHint();
    setRotation(state.rotationSeconds > 0, state.rotationSeconds || state.rotationValue);
    if (showNamesToggle) showNamesToggle.checked = state.showNames;
    if (fitModeSelect) fitModeSelect.value = state.fitMode;
    grid.classList.toggle("hide-names", !state.showNames);
    if (wakeLockToggle && navigator.wakeLock) {
      wakeLockRow.hidden = false;
      wakeLockToggle.checked = state.keepScreenOn;
    }
    updateVolumeVisual();
    if (statsButton) {
      statsButton.setAttribute("aria-pressed", String(state.stats));
      setControlLabel(
        statsButton,
        state.stats ? "Ocultar estatísticas" : "Estatísticas",
        state.stats ? "Ocultar estatísticas" : "Mostrar estatísticas"
      );
      statsButton.title = state.stats ? "Ocultar estatísticas" : "Mostrar estatísticas";
    }
    if (indicatorsToggle) indicatorsToggle.checked = state.indicators;
    grid.classList.toggle("hide-indicators", !state.indicators);
    updatePageControls();
  }

  function syncProtocolOptions() {
    if (!allowedProtocols[state.protocol]) state.protocol = "auto";
    for (const input of protocolInputs) {
      input.checked = input.value === state.protocol;
      input.disabled = !allowedProtocols[input.value];
      input.closest(".protocol-option")?.classList.toggle("is-disabled", input.disabled);
    }
  }

  for (const button of layoutButtons) {
    button.addEventListener("click", () => setLayout(Number(button.dataset.layout), true));
  }
  if (pagePrev) pagePrev.addEventListener("click", () => changePage(-1));
  if (pageNext) pageNext.addEventListener("click", () => changePage(1));
  for (const input of protocolInputs) {
    input.addEventListener("change", () => {
      if (input.checked) setProtocol(input.value);
    });
  }
  performanceSelect?.addEventListener("change", () => setPerformanceLimit(Number(performanceSelect.value)));
  rotationToggle?.addEventListener("change", () => {
    setRotation(rotationToggle.checked, rotationInput?.value || state.rotationValue);
  });
  rotationInput?.addEventListener("change", () => {
    setRotation(state.rotationSeconds > 0, rotationInput.value);
  });
  for (const chip of rotationChips) {
    chip.addEventListener("click", () => {
      setRotation(true, chip.dataset.seconds);
    });
  }
  showNamesToggle?.addEventListener("change", () => setShowNames(showNamesToggle.checked));
  fitModeSelect?.addEventListener("change", () => setFitMode(fitModeSelect.value));
  customizeGrid?.addEventListener("click", enterGridEdit);
  gridEditSave?.addEventListener("click", () => leaveGridEdit(true));
  gridEditCancel?.addEventListener("click", () => leaveGridEdit(false));
  gridEditReset?.addEventListener("click", resetGridOrder);
  wakeLockToggle?.addEventListener("change", () => {
    state.keepScreenOn = wakeLockToggle.checked;
    persist();
    syncWakeLock();
  });
  if (statsButton) statsButton.addEventListener("click", () => setStats(!state.stats));
  if (indicatorsToggle) {
    indicatorsToggle.addEventListener("change", () => setIndicators(indicatorsToggle.checked));
  }
  if (volumeRange) {
    volumeRange.addEventListener("input", () => setVolume(volumeRange.value));
  }
  if (volumeToggle) {
    volumeToggle.addEventListener("click", () => {
      if (volumePanel && volumePanel.classList.contains("is-open")) closeVolume();
      else openVolume();
    });
  }
  for (const box of checkboxes) {
    box.addEventListener("change", () => selectCamera(box.value, box.checked));
    const label = box.closest(".camera-choice");
    if (!label) continue;
    label.addEventListener("dragstart", (event) => {
      if (!editingGrid || !state.selected.includes(box.value)) {
        event.preventDefault();
        return;
      }
      event.dataTransfer.setData("text/plain", box.value);
      event.dataTransfer.effectAllowed = "move";
      label.classList.add("is-dragging");
    });
    label.addEventListener("dragend", () => {
      label.classList.remove("is-dragging");
      for (const other of checkboxes) other.closest(".camera-choice")?.classList.remove("is-drop-target");
    });
    label.addEventListener("dragover", (event) => {
      if (!editingGrid || !state.selected.includes(box.value)) return;
      event.preventDefault();
      event.dataTransfer.dropEffect = "move";
      label.classList.add("is-drop-target");
    });
    label.addEventListener("dragleave", () => label.classList.remove("is-drop-target"));
    label.addEventListener("drop", (event) => {
      if (!editingGrid) return;
      event.preventDefault();
      label.classList.remove("is-drop-target");
      const source = event.dataTransfer.getData("text/plain");
      if (source) dropGridCamera(source, box.value);
    });
  }
  if (cameraSearch) cameraSearch.addEventListener("input", applyCameraFilter);
  if (selectAllButton) selectAllButton.addEventListener("click", selectAllCameras);
  if (selectResultsButton) selectResultsButton.addEventListener("click", selectVisibleCameras);
  if (clearSelectionButton) clearSelectionButton.addEventListener("click", clearSelection);

  if (panelToggle) {
    panelToggle.addEventListener("click", () => {
      if (panel.classList.contains("is-open")) closePanel();
      else openPanel();
    });
  }
  if (panelClose) panelClose.addEventListener("click", () => closePanel());
  if (panelDone) panelDone.addEventListener("click", () => closePanel());
  if (panelBackdrop) panelBackdrop.addEventListener("click", () => closePanel());

  panel.addEventListener("keydown", (event) => {
    if (event.key !== "Tab" || !panel.classList.contains("is-open")) return;
    const items = panelFocusable();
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

  document.addEventListener("livedock:offcanvas-open", (event) => {
    if (event.detail && event.detail.source !== "panel") {
      closePanel({ restoreFocus: false });
      closeVolume({ restoreFocus: false });
    }
  });

  document.addEventListener("pointerdown", (event) => {
    if (!volumePanel || !volumePanel.classList.contains("is-open")) return;
    if (event.target.closest("#stage-volume")) return;
    closeVolume({ restoreFocus: false });
  });

  window.addEventListener("resize", () => {
    applyFitMode();
    if (!window.matchMedia("(max-width: 900px)").matches) {
      closePanel({ restoreFocus: false });
      closeVolume({ restoreFocus: false });
    }
  });

  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape") return;
    if (volumePanel && volumePanel.classList.contains("is-open")) {
      event.preventDefault();
      closeVolume();
      return;
    }
    if (document.body.classList.contains("monitor-immersive")) {
      leaveFullscreen();
      return;
    }
    if (panel.classList.contains("is-open")) {
      if (cameraSearch && document.activeElement === cameraSearch && cameraSearch.value) {
        event.preventDefault();
        cameraSearch.value = "";
        applyCameraFilter();
        return;
      }
      closePanel();
      return;
    }
    closeMaximized();
  });

  function fullscreenActive() {
    return Boolean(document.fullscreenElement) ||
      document.body.classList.contains("monitor-immersive");
  }

  function revealControls() {
    if (!fullscreenActive()) return;
    stage.classList.add("controls-visible");
    clearTimeout(controlsTimer);
    controlsTimer = setTimeout(() => {
      if (fullscreenActive()) stage.classList.remove("controls-visible");
    }, 4000);
  }

  function hideControls() {
    clearTimeout(controlsTimer);
    stage.classList.remove("controls-visible");
  }

  function updateFullscreenLabel() {
    if (!fullscreenButton) return;
    const active = Boolean(document.fullscreenElement) || document.body.classList.contains("monitor-immersive");
    setControlLabel(
      fullscreenButton,
      active ? "Sair da tela cheia" : "Tela cheia",
      active ? "Sair da tela cheia" : "Entrar em tela cheia"
    );
    fullscreenButton.setAttribute("aria-pressed", String(active));
    fullscreenButton.title = active ? "Sair da tela cheia" : "Entrar em tela cheia";
  }

  function clearStageSelection() {
    const selection = window.getSelection ? window.getSelection() : null;
    if (!selection || selection.isCollapsed || selection.rangeCount === 0) return;
    // Leaving fullscreen must not retain a page-wide highlight.
    selection.removeAllRanges();
  }

  function settleFullscreenExit() {
    // Chrome can keep the stage focused and page text selected after leaving
    // fullscreen, which highlights the whole interface. Clear the selection
    // and hand focus back to the fullscreen control.
    clearStageSelection();
    if (document.activeElement === stage) {
      (fullscreenButton || panelToggle)?.focus({ preventScroll: true });
    }
  }

  function leaveFullscreen() {
    if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
    document.body.classList.remove("monitor-immersive");
    hideControls();
    updateFullscreenLabel();
    settleFullscreenExit();
  }

  if (fullscreenButton) {
    fullscreenButton.addEventListener("click", async () => {
      if (document.fullscreenElement || document.body.classList.contains("monitor-immersive")) {
        leaveFullscreen();
        return;
      }
      try {
        await stage.requestFullscreen();
      } catch (_) {
        // Embedded browsers and iOS may deny the element fullscreen API.
        // Use a page-level immersive mode with the same controls.
        document.body.classList.add("monitor-immersive");
      }
      updateFullscreenLabel();
      revealControls();
    });
    document.addEventListener("fullscreenchange", () => {
      updateFullscreenLabel();
      if (fullscreenActive()) {
        revealControls();
      } else {
        hideControls();
        settleFullscreenExit();
      }
    });
  }

  stage.tabIndex = 0;
  stage.addEventListener("mousemove", revealControls);
  stage.addEventListener("pointerdown", (event) => {
    revealControls();
    if (!event.target.closest("button,input,select,textarea,a,[contenteditable]")) {
      stage.focus({ preventScroll: true });
    }
    if (event.pointerType === "mouse" || event.button !== 0) {
      swipeStart = null;
      return;
    }
    if (event.target.closest("button,input,select,textarea,a,[contenteditable]")) {
      swipeStart = null;
      return;
    }
    if (grid.classList.contains("is-maximized") || pipCameraId) {
      swipeStart = null;
      return;
    }
    swipeStart = { x: event.clientX, y: event.clientY, at: performance.now(), id: event.pointerId };
  });
  stage.addEventListener("pointerup", (event) => {
    if (!swipeStart || swipeStart.id !== event.pointerId) return;
    const dx = event.clientX - swipeStart.x;
    const dy = event.clientY - swipeStart.y;
    const elapsed = performance.now() - swipeStart.at;
    swipeStart = null;
    const direction = pagination.swipeDirection(dx, dy, elapsed, 60);
    if (direction !== 0) changePage(direction);
  });
  stage.addEventListener("pointercancel", () => { swipeStart = null; });
  stage.addEventListener("keydown", (event) => {
    if (event.target !== stage) return;
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    if (event.key === "ArrowLeft") {
      event.preventDefault();
      changePage(-1);
    } else if (event.key === "ArrowRight") {
      event.preventDefault();
      changePage(1);
    }
  });

  for (const form of document.querySelectorAll('form[action="/logout"]')) {
    form.addEventListener("submit", () => shutdown(true));
  }

  document.addEventListener("visibilitychange", () => {
    if (monitorStopped) return;
    if (document.hidden) {
      visibilityPaused = true;
      if (document.pictureInPictureElement && pipCameraId) {
        stopOthers(pipCameraId, true);
        setStatus("Aba oculta. Mantendo apenas o Picture-in-Picture.");
      } else {
        stopAll(true);
        setStatus("Reprodução pausada enquanto a aba está oculta.");
      }
    } else {
      visibilityPaused = false;
      if (document.pictureInPictureElement) {
        document.exitPictureInPicture().catch(() => {});
      }
      pipCameraId = "";
      if (!playbackSuspended) setStatus("Retomando o monitoramento…");
      poll();
      setTimeout(startVisibleTiles, 250);
    }
    scheduleRotation();
    syncWakeLock();
  });
  window.addEventListener("pagehide", () => shutdown(true));
  window.addEventListener("pageshow", (event) => {
    if (event.persisted) window.location.reload();
  });

  async function poll() {
    if (document.hidden || monitorStopped || polling) return;
    polling = true;
    try {
      await pollMonitor();
    } finally {
      polling = false;
    }
  }

  function transientPollFailure() {
    pollFailures++;
    if (pollFailures >= 2) {
      playbackSuspended = true;
      stopAll(true);
      scheduleRotation();
      syncWakeLock();
      setStatus("Server indisponível. Reprodução encerrada por segurança.", { alert: true, monitor: true });
    } else {
      setStatus("Não foi possível confirmar a sessão. Tentando novamente.", { alert: true });
    }
  }

  async function pollMonitor() {
    let response;
    try {
      response = await fetch("/api/v1/monitor/cameras", {
        credentials: "same-origin",
        cache: "no-store",
      });
    } catch (_) {
      if (!monitorStopped) transientPollFailure();
      return;
    }
    if (monitorStopped) return;
    if (response.status === 401) {
      shutdown(true);
      window.location.assign("/login?expired=1");
      return;
    }
    if (response.status === 403) {
      shutdown(true);
      setStatus("Acesso ao monitor negado. A reprodução foi encerrada.", { alert: true, monitor: true });
      return;
    }
    if (!response.ok) {
      transientPollFailure();
      return;
    }
    let payload;
    try {
      payload = await response.json();
    } catch (_) {
      if (!monitorStopped) transientPollFailure();
      return;
    }
    if (monitorStopped) return;
    if (!Array.isArray(payload?.cameras) || payload.cameras.some((camera) => typeof camera?.id !== "string")) {
      transientPollFailure();
      return;
    }
    const recovered = playbackSuspended;
    pollFailures = 0;
    playbackSuspended = false;
    const allowed = new Map(payload.cameras.map((camera) => [camera.id, camera]));
    const media = payload.protocols;
    if (media && (media.hls !== allowedProtocols.hls || media.webrtc !== allowedProtocols.webrtc)) {
      allowedProtocols = { auto: true, hls: media.hls === true, webrtc: media.webrtc === true };
      syncProtocolOptions();
      stopAll(true);
      deniedCameras.clear();
      startVisibleTiles();
    }
    let changed = false;
    for (const box of checkboxes) {
      const camera = allowed.get(box.value);
      const enabled = Boolean(camera && camera.enabled);
      const local = cameraMap.get(box.value);
      if (!local) continue;
      const wasEnabled = local.enabled;
      local.enabled = enabled;
      if (!wasEnabled && enabled) deniedCameras.delete(box.value);
      if (camera) {
        local.mainPath = camera.main_path || local.mainPath;
        local.subPath = camera.sub_path || local.subPath;
        local.path = local.mainPath || local.subPath || local.path;
      }
      const player = players.get(box.value);
      if (player) {
        player.camera = local;
        if (player.streamRole === "main") player.path = local.mainPath || local.subPath || player.path;
        else player.path = local.subPath || local.mainPath || player.path;
      }
      if (wasEnabled !== enabled) {
        const label = box.closest(".camera-choice");
        if (label) {
          label.classList.toggle("is-disabled", !enabled);
          const unavailable = label.querySelector(".camera-unavailable");
          if (unavailable) unavailable.hidden = enabled;
        }
        changed = true;
      }
    }
    syncCameraSelection();
    for (const id of [...state.selected]) {
      const camera = cameraMap.get(id);
      if (!allowed.has(id)) {
        state.selected = state.selected.filter((selectedId) => selectedId !== id);
        stopPlayer(id, true);
        changed = true;
        continue;
      }
      if (!camera || !camera.enabled) {
        const player = players.get(id);
        if (player) player.showUnavailable("Câmera desativada pelo administrador.");
        changed = true;
      }
    }
    if (changed || recovered) {
      updateEmpty();
      startVisibleTiles();
      scheduleRotation();
      syncWakeLock();
    }
    updateStageStatus();
  }

  syncControls();
  updateFullscreenLabel();
  applyCameraFilter();
  syncCameraSelection();
  renderCameraOrder();
  render();
  startVisibleTiles();
  pollTimer = setInterval(poll, 20000);
  if (new URLSearchParams(location.search).has("debug")) {
    window.__livedock = {
      players,
      tiles,
      state,
      audioState: () => ({ audioCameraId, pipCameraId }),
    };
  }
})();

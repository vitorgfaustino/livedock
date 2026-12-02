(function (root) {
  "use strict";

  function normalizeName(value) {
    return String(value == null ? "" : value)
      .normalize("NFD")
      .replace(/[\u0300-\u036f]/g, "")
      .toLocaleLowerCase("pt-BR")
      .trim();
  }

  function filterCameras(cameras, query) {
    const list = Array.isArray(cameras) ? cameras : [];
    const wanted = normalizeName(query);
    if (!wanted) return list.slice();
    return list.filter((camera) => normalizeName(camera && camera.name).includes(wanted));
  }

  function toggleSelection(selected, cameraId, checked, maxSelected) {
    const list = Array.isArray(selected) ? selected.slice() : [];
    const limit = Number.isFinite(maxSelected) && maxSelected > 0 ? maxSelected : Infinity;
    const index = list.indexOf(cameraId);
    if (!checked) {
      if (index < 0) return { selected: list, changed: false, reason: "" };
      list.splice(index, 1);
      return { selected: list, changed: true, reason: "" };
    }
    if (index >= 0) return { selected: list, changed: false, reason: "" };
    if (list.length >= limit) return { selected: list, changed: false, reason: "limit" };
    list.push(cameraId);
    return { selected: list, changed: true, reason: "" };
  }

  function mergeSelection(selected, cameraIds, eligibleIds) {
    const list = Array.isArray(selected) ? selected.slice() : [];
    const allowed = Array.isArray(eligibleIds) ? new Set(eligibleIds) : null;
    const seen = new Set(list);
    for (const id of Array.isArray(cameraIds) ? cameraIds : []) {
      if (seen.has(id)) continue;
      if (allowed && !allowed.has(id)) continue;
      seen.add(id);
      list.push(id);
    }
    return list;
  }

  function plural(count, singular, pluralForm) {
    return `${count} ${count === 1 ? singular : pluralForm}`;
  }

  function catalogSummary(total, visible, filtering) {
    if (filtering) {
      return `${plural(visible, "câmera exibida", "câmeras exibidas")} de ` +
        `${plural(total, "autorizada", "autorizadas")}`;
    }
    return plural(total, "câmera autorizada", "câmeras autorizadas");
  }

  function selectionLabel(selected) {
    return plural(selected, "selecionada", "selecionadas");
  }

  const api = {
    normalizeName,
    filterCameras,
    toggleSelection,
    mergeSelection,
    catalogSummary,
    selectionLabel,
  };
  if (typeof module !== "undefined" && module.exports) {
    module.exports = api;
  } else {
    root.LiveDockSelector = api;
  }
})(typeof globalThis !== "undefined" ? globalThis : this);

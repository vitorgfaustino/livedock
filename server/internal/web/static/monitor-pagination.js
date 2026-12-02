(function (root) {
  "use strict";

  function pageSize(layout, activeLimit) {
    const limit = Number.isFinite(activeLimit) && activeLimit > 0 ? activeLimit : 6;
    return Math.max(1, Math.min(Number(layout) || 1, limit));
  }

  function pageCount(selectedCount, layout, activeLimit) {
    const count = Math.max(0, Number(selectedCount) || 0);
    return Math.max(1, Math.ceil(count / pageSize(layout, activeLimit)));
  }

  function clampPage(page, count) {
    const max = Math.max(1, Number(count) || 1);
    return Math.min(Math.max(0, Number(page) || 0), max - 1);
  }

  function pageCameras(selected, layout, activeLimit, page) {
    const size = pageSize(layout, activeLimit);
    const count = pageCount(Array.isArray(selected) ? selected.length : 0, layout, activeLimit);
    const index = clampPage(page, count);
    return selected.slice(index * size, index * size + size);
  }

  function pageForCamera(selected, cameraId, layout, activeLimit) {
    const index = selected.indexOf(cameraId);
    if (index < 0) return 0;
    return Math.floor(index / pageSize(layout, activeLimit));
  }

  function swipeDirection(dx, dy, elapsedMs, minimumDistance) {
    const distance = Number.isFinite(minimumDistance) ? minimumDistance : 60;
    if (!Number.isFinite(elapsedMs) || elapsedMs <= 0 || elapsedMs > 900) return 0;
    if (Math.abs(dx) < distance) return 0;
    if (Math.abs(dx) < Math.abs(dy) * 1.5) return 0;
    return dx < 0 ? 1 : -1;
  }

  const api = { pageSize, pageCount, clampPage, pageCameras, pageForCamera, swipeDirection };
  if (typeof module !== "undefined" && module.exports) {
    module.exports = api;
  } else {
    root.LiveDockPagination = api;
  }
})(typeof globalThis !== "undefined" ? globalThis : this);

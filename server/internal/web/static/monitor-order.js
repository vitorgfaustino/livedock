(function (root) {
  "use strict";

  // Direct position swap: A,B,C,D with A over D becomes D,B,C,A.
  function swap(list, sourceId, targetId) {
    const next = Array.isArray(list) ? list.slice() : [];
    const from = next.indexOf(sourceId);
    const to = next.indexOf(targetId);
    if (from < 0 || to < 0 || from === to) return next;
    [next[from], next[to]] = [next[to], next[from]];
    return next;
  }

  // Arrow movement keeps the remaining cameras in their relative order.
  function move(list, id, delta) {
    const next = Array.isArray(list) ? list.slice() : [];
    const from = next.indexOf(id);
    const to = from + Number(delta || 0);
    if (from < 0 || to < 0 || to >= next.length) return next;
    next.splice(from, 1);
    next.splice(to, 0, id);
    return next;
  }

  const api = { swap, move };
  if (typeof module !== "undefined" && module.exports) module.exports = api;
  else root.LiveDockOrder = api;
})(typeof globalThis !== "undefined" ? globalThis : this);

(() => {
  "use strict";
  const LEGACY_SNAPSHOT_PREFIX = "camdeck.cameras.snapshots.";
  try {
    const stale = [];
    for (let index = 0; index < localStorage.length; index += 1) {
      const key = localStorage.key(index);
      if (key && key.startsWith(LEGACY_SNAPSHOT_PREFIX)) stale.push(key);
    }
    for (const key of stale) localStorage.removeItem(key);
  } catch (_) {
    // localStorage can be unavailable in hardened/private contexts.
  }
})();

(function (root) {
  "use strict";

  // Automatic keeps the full field of view unless the crop is conservative.
  const AUTO_CROP_LIMIT = 0.08;

  function resolve(mode, containerAspect, videoAspect) {
    if (mode === "cover") return "cover";
    if (mode !== "auto") return "contain";
    const container = Number(containerAspect);
    const video = Number(videoAspect);
    if (!(container > 0) || !(video > 0)) return "contain";
    return Math.abs(container / video - 1) <= AUTO_CROP_LIMIT ? "cover" : "contain";
  }

  const api = { resolve, AUTO_CROP_LIMIT };
  if (typeof module !== "undefined" && module.exports) module.exports = api;
  else root.LiveDockFit = api;
})(typeof globalThis !== "undefined" ? globalThis : this);

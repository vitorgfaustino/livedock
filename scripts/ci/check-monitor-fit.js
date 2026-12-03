#!/usr/bin/env node
"use strict";
const assert = require("node:assert/strict");
const fit = require("../../server/internal/web/static/monitor-fit.js");

const sixteenNine = 16 / 9;
const sixteenTen = 16 / 10;
const twentyOneNine = 21 / 9;
const fourThree = 4 / 3;
const nineSixteen = 9 / 16;
const sevenOhFourBy480 = 704 / 480;
const sixFortyBy480 = 640 / 480;
const portrait360By640 = 360 / 640;

// Explicit modes never depend on the source or container ratio.
for (const container of [sixteenNine, sixteenTen, twentyOneNine, fourThree, nineSixteen, 0.5, 3]) {
  assert.equal(fit.resolve("contain", container, sixteenNine), "contain");
  assert.equal(fit.resolve("cover", container, sixteenNine), "cover");
}
assert.equal(fit.resolve("contain", 0, 0), "contain");
assert.equal(fit.resolve("cover", 0, 0), "cover");

// Automatic only crops within the documented limit.
assert.equal(fit.resolve("auto", sixteenNine, sixteenNine), "cover");
const withinLimit = sixteenNine * (1 + fit.AUTO_CROP_LIMIT) - 0.001;
const beyondLimit = sixteenNine * (1 + fit.AUTO_CROP_LIMIT) + 0.001;
assert.equal(fit.resolve("auto", withinLimit, sixteenNine), "cover");
assert.equal(fit.resolve("auto", beyondLimit, sixteenNine), "contain");
assert.equal(fit.resolve("auto", sixteenTen, sixteenNine), "contain");
assert.equal(fit.resolve("auto", twentyOneNine, sixteenNine), "contain");
assert.equal(fit.resolve("auto", fourThree, sixteenNine), "contain");
assert.equal(fit.resolve("auto", sixteenNine, fourThree), "contain");
assert.equal(fit.resolve("auto", nineSixteen, nineSixteen), "cover");
assert.equal(fit.resolve("auto", 0.6, nineSixteen), "cover");
assert.equal(fit.resolve("auto", 0.75, nineSixteen), "contain");
assert.equal(fit.resolve("auto", sevenOhFourBy480, sevenOhFourBy480), "cover");
assert.equal(fit.resolve("auto", sixteenNine, sevenOhFourBy480), "contain");
assert.equal(fit.resolve("auto", sixFortyBy480, sixFortyBy480), "cover");
assert.equal(fit.resolve("auto", sixteenNine, sixFortyBy480), "contain");
assert.equal(fit.resolve("auto", portrait360By640, portrait360By640), "cover");
assert.equal(fit.resolve("auto", sixteenNine, portrait360By640), "contain");

// Unknown modes and missing metadata fall back to the full image.
assert.equal(fit.resolve("auto", 0, sixteenNine), "contain");
assert.equal(fit.resolve("auto", sixteenNine, 0), "contain");
assert.equal(fit.resolve("auto", NaN, sixteenNine), "contain");
assert.equal(fit.resolve("nonsense", sixteenNine, sixteenNine), "contain");

// object-fit must never stretch the frame.
for (const mode of ["contain", "auto", "cover"]) {
  for (const container of [sixteenNine, sixteenTen, twentyOneNine, fourThree, nineSixteen, 0.5, 3]) {
    assert.notEqual(fit.resolve(mode, container, sixteenNine), "fill");
  }
}

console.log("Monitor fit tests passed: contain/cover, automatic crop limit, 16:9, 21:9, 16:10, 4:3, 704x480, 640x480 and portrait sources.");

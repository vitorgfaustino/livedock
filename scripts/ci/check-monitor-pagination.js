#!/usr/bin/env node
"use strict";

const assert = require("assert");
const pagination = require("../../server/internal/web/static/monitor-pagination.js");

assert.strictEqual(pagination.pageSize(1, 6), 1);
assert.strictEqual(pagination.pageSize(2, 6), 2);
assert.strictEqual(pagination.pageSize(4, 6), 4);
assert.strictEqual(pagination.pageSize(6, 6), 6);
assert.strictEqual(pagination.pageSize(9, 6), 6);
assert.strictEqual(pagination.pageSize(12, 6), 6);
assert.strictEqual(pagination.pageSize(12, 0), 12);
assert.strictEqual(pagination.pageSize(9, 0), 9);
assert.strictEqual(pagination.pageSize(9, undefined), 9);
assert.strictEqual(pagination.pageSize(12, 12), 12);

for (const [selected, layout, expected] of [
  [4, 1, 4],
  [4, 2, 2],
  [6, 2, 3],
  [8, 4, 2],
  [12, 4, 3],
  [12, 6, 2],
  [12, 9, 2],
  [12, 12, 2],
  [1, 1, 1],
  [0, 4, 1],
  [30, 1, 30],
  [30, 2, 15],
  [30, 4, 8],
  [30, 6, 5],
  [30, 9, 5],
  [30, 12, 5],
  [12, 2, 6],
  [12, 12, 2],
  [16, 4, 4],
  [16, 6, 3],
  [50, 2, 25],
  [50, 12, 9],
  [100, 1, 100],
  [100, 2, 50],
  [100, 12, 17]
]) {
  assert.strictEqual(
    pagination.pageCount(selected, layout, 6),
    expected,
    `${selected} cameras in layout ${layout}`
  );
}

const selected = Array.from({ length: 12 }, (_, index) => `cam-${index + 1}`);
for (const limit of [2, 4, 6, 9, 12]) {
  assert.deepStrictEqual(pagination.pageCameras(selected, 12, limit, 0), selected.slice(0, limit));
  assert.strictEqual(pagination.pageCount(selected.length, 12, limit), Math.ceil(12 / limit));
}
assert.strictEqual(pagination.pageCount(12, 12, 0), 1);
assert.strictEqual(pagination.pageCount(12, 9, 0), 2);
assert.deepStrictEqual(pagination.pageCameras(selected, 12, 0, 0), selected);
assert.deepStrictEqual(pagination.pageCameras(selected, 9, 9, 1), selected.slice(9));
assert.strictEqual(pagination.nextPlayablePage(selected, 4, 6, 0, (id) => id === "cam-12"), 2);
assert.strictEqual(pagination.nextPlayablePage(selected, 4, 6, 2, (id) => id === "cam-1"), 0);
assert.strictEqual(pagination.nextPlayablePage(selected, 4, 6, 0, (id) => id === "cam-1"), null);
assert.deepStrictEqual(pagination.pageCameras(selected, 4, 6, 0), [
  "cam-1", "cam-2", "cam-3", "cam-4"
]);
assert.deepStrictEqual(pagination.pageCameras(selected, 4, 6, 2), [
  "cam-9", "cam-10", "cam-11", "cam-12"
]);
assert.deepStrictEqual(pagination.pageCameras(selected.slice(0, 3), 2, 6, 1), ["cam-3"]);
assert.deepStrictEqual(pagination.pageCameras([], 4, 6, 9), []);

const thirty = Array.from({ length: 30 }, (_, index) => `cam-${index + 1}`);
assert.deepStrictEqual(pagination.pageCameras(thirty, 4, 6, 7), [
  "cam-29", "cam-30"
]);
assert.deepStrictEqual(pagination.pageCameras(thirty, 12, 6, 4), [
  "cam-25", "cam-26", "cam-27", "cam-28", "cam-29", "cam-30"
]);
assert.strictEqual(pagination.pageForCamera(thirty, "cam-30", 1, 6), 29);

assert.strictEqual(pagination.clampPage(9, 2), 1);
assert.strictEqual(pagination.clampPage(-2, 2), 0);
assert.strictEqual(pagination.clampPage(0, 1), 0);

const layoutChangeSelection = ["a", "b", "c", "d"];
assert.strictEqual(pagination.pageForCamera(layoutChangeSelection, "c", 1, 6), 2);
assert.strictEqual(pagination.pageForCamera(layoutChangeSelection, "c", 2, 6), 1);
assert.strictEqual(pagination.pageForCamera(layoutChangeSelection, "missing", 2, 6), 0);

assert.strictEqual(pagination.swipeDirection(-180, 10, 200, 60), 1);
assert.strictEqual(pagination.swipeDirection(180, 10, 200, 60), -1);
assert.strictEqual(pagination.swipeDirection(100, 100, 200, 60), 0);
assert.strictEqual(pagination.swipeDirection(-30, 0, 200, 60), 0);
assert.strictEqual(pagination.swipeDirection(-180, 0, 1200, 60), 0);
assert.strictEqual(pagination.swipeDirection(0, -180, 200, 60), 0);

console.log("Monitor pagination tests passed: cameras, layouts, partial pages, layout changes and swipe direction.");

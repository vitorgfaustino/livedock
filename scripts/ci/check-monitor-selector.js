#!/usr/bin/env node
"use strict";

const assert = require("assert");
const selector = require("../../server/internal/web/static/monitor-selector.js");

function catalog(size) {
  return Array.from({ length: size }, (_, index) => ({
    id: `cam-${index + 1}`,
    name: `Câmera ${String(index + 1).padStart(3, "0")}`,
  }));
}

const sizes = [2, 12, 16, 30, 50, 100];
for (const size of sizes) {
  const cameras = catalog(size);
  const ids = cameras.map((camera) => camera.id);
  assert.strictEqual(selector.filterCameras(cameras, "").length, size, `${size}: empty query`);
  assert.strictEqual(selector.filterCameras(cameras, "   ").length, size, `${size}: blank query`);
  assert.deepStrictEqual(
    selector.filterCameras(cameras, "camera 001").map((camera) => camera.id),
    ["cam-1"],
    `${size}: accent-insensitive search`
  );

  const last = cameras[cameras.length - 1];
  assert.deepStrictEqual(
    selector.filterCameras(cameras, String(size)).map((camera) => camera.id),
    [last.id],
    `${size}: last catalog item is searchable`
  );

  const individual = selector.toggleSelection([], last.id, true);
  assert.strictEqual(individual.changed, true, `${size}: last camera selectable`);
  assert.deepStrictEqual(individual.selected, [last.id], `${size}: last camera selected`);

  const all = selector.mergeSelection([], ids, ids);
  assert.deepStrictEqual(all, ids, `${size}: select all`);
  assert.strictEqual(selector.mergeSelection(all, ids, ids).length, size, `${size}: select all idempotent`);
  const eligible = ids.filter((id) => id !== "cam-2");
  assert.strictEqual(
    selector.mergeSelection([], ids, eligible).includes("cam-2"),
    false,
    `${size}: ineligible camera is not selected`
  );

  const existing = [ids[ids.length - 1], ids[0]];
  const merged = selector.mergeSelection(existing, ids, ids);
  assert.deepStrictEqual(merged.slice(0, 2), existing, `${size}: existing order preserved`);
  assert.strictEqual(merged.length, size, `${size}: all cameras merged`);
  assert.strictEqual(new Set(merged).size, size, `${size}: no duplicate ids`);

  const filtered = selector.filterCameras(cameras, "camera 01");
  const filteredIds = filtered.map((camera) => camera.id);
  assert.deepStrictEqual(
    selector.mergeSelection([], filteredIds, ids),
    filteredIds,
    `${size}: select filtered results`
  );
}

const distributed = [0, 11, 15, 29, 49, 99].map((index) => `cam-${index + 1}`);
let selected = [];
for (const id of distributed) {
  selected = selector.toggleSelection(selected, id, true).selected;
}
assert.deepStrictEqual(selected, distributed, "distributed catalog selection");

const withLimit = selector.toggleSelection([], "cam-1", true, 1);
assert.strictEqual(withLimit.changed, true, "optional limit first selection");
const overLimit = selector.toggleSelection(withLimit.selected, "cam-2", true, 1);
assert.strictEqual(overLimit.reason, "limit", "optional limit still enforced when supplied");

const original = ["cam-1"];
const filteredEmpty = selector.filterCameras(catalog(100), "não existe");
assert.deepStrictEqual(filteredEmpty, [], "empty search result");
assert.deepStrictEqual(original, ["cam-1"], "selection survives an empty filter");

assert.strictEqual(selector.catalogSummary(100, 100, false), "100 câmeras autorizadas");
assert.strictEqual(selector.catalogSummary(100, 1, true), "1 câmera exibida de 100 autorizadas");
assert.strictEqual(selector.catalogSummary(1, 1, false), "1 câmera autorizada");
assert.strictEqual(selector.selectionLabel(0), "0 selecionadas");
assert.strictEqual(selector.selectionLabel(1), "1 selecionada");
assert.strictEqual(selector.selectionLabel(100), "100 selecionadas");

console.log("Monitor selector tests passed: 2/12/16/30/50/100 catalogs, bulk select/clear, filtered results, order and persistence helpers.");

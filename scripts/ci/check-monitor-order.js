#!/usr/bin/env node
"use strict";
const assert = require("node:assert/strict");
const order = require("../../server/internal/web/static/monitor-order.js");

const base = ["A", "B", "C", "D"];

assert.deepEqual(order.swap(base, "A", "D"), ["D", "B", "C", "A"]);
assert.deepEqual(order.swap(base, "D", "A"), ["D", "B", "C", "A"]);
assert.deepEqual(order.swap(base, "A", "B"), ["B", "A", "C", "D"]);
assert.deepEqual(order.swap(base, "B", "A"), ["B", "A", "C", "D"]);
assert.deepEqual(order.swap(base, "B", "C"), ["A", "C", "B", "D"]);
assert.deepEqual(order.swap(base, "C", "B"), ["A", "C", "B", "D"]);
assert.deepEqual(order.swap(base, "A", "A"), base);

const nine = Array.from({ length: 9 }, (_, index) => `cam-${index + 1}`);
assert.deepEqual(order.swap(nine, "cam-1", "cam-9").slice(0, 2), ["cam-9", "cam-2"]);
assert.equal(order.swap(nine, "cam-1", "cam-9").at(-1), "cam-1");
const twelve = Array.from({ length: 12 }, (_, index) => `cam-${index + 1}`);
const swapped = order.swap(twelve, "cam-4", "cam-11");
assert.equal(swapped[3], "cam-11");
assert.equal(swapped[10], "cam-4");
assert.deepEqual(swapped.filter((id) => id !== "cam-4" && id !== "cam-11"), twelve.filter((id) => id !== "cam-4" && id !== "cam-11"));

assert.deepEqual(order.move(base, "B", 1), ["A", "C", "B", "D"]);
assert.deepEqual(order.move(base, "B", -1), ["B", "A", "C", "D"]);
assert.deepEqual(order.move(base, "A", -1), base);

console.log("Monitor order tests passed: directional swaps, non-adjacent swaps, 9/12 grids and arrow moves.");

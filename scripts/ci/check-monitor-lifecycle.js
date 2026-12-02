#!/usr/bin/env node
"use strict";

const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const directory = path.join(__dirname, "../../server/internal/web/static");
const source = fs.readFileSync(path.join(directory, "monitor.js"), "utf8");

class Element {
  constructor() {
    const classes = new Set();
    this.classList = {
      contains: (name) => classes.has(name),
      add: (name) => classes.add(name),
      remove: (name) => classes.delete(name),
      toggle: (name, on) => on ? classes.add(name) : classes.delete(name),
    };
    this.handlers = new Map();
    this.dataset = {};
    this.attributes = new Map();
    this.textContent = "";
    this.value = "";
    this.muted = true;
  }
  addEventListener(name, handler) {
    if (!this.handlers.has(name)) this.handlers.set(name, new Set());
    this.handlers.get(name).add(handler);
  }
  removeEventListener(name, handler) { this.handlers.get(name)?.delete(handler); }
  emit(name, event = {}) { for (const handler of this.handlers.get(name) || []) handler(event); }
  setAttribute(name, value) { this.attributes.set(name, value); }
  removeAttribute(name) { this.attributes.delete(name); }
  querySelector() { return null; }
  closest() { return null; }
  getBoundingClientRect() { return { top: 0, bottom: 0 }; }
  append() {}
  replaceChildren() {}
  focus() {}
  pause() {}
  load() {}
  play() { return Promise.resolve(); }
}

function harness() {
  const elements = new Map([
    "monitor-grid", "monitor-stage", "stage-empty", "stage-status", "stage-alert", "monitor-panel",
    "panel-toggle", "panel-close", "camera-search", "panel-backdrop", "protocol-select",
    "volume-toggle", "volume-panel",
  ].map((id) => [id, new Element()]));
  const box = new Element();
  box.value = "one";
  box.dataset = { cameraEnabled: "true", cameraMainPath: "cam", cameraSubPath: "cam-sub" };
  const document = new Element();
  document.body = new Element();
  document.getElementById = (id) => elements.get(id) || null;
  document.querySelectorAll = (selector) => selector === "input[data-camera-id]" ? [box] : [];
  document.createElement = () => new Element();
  let pipExits = 0;
  document.exitPictureInPicture = async () => {
    const video = document.pictureInPictureElement;
    document.pictureInPictureElement = null;
    pipExits++;
    video?.emit("leavepictureinpicture");
  };
  const window = new Element();
  window.matchMedia = () => ({ matches: false });
  window.LiveDockPagination = require(path.join(directory, "monitor-pagination.js"));
  window.LiveDockSelector = require(path.join(directory, "monitor-selector.js"));
  let location = "";
  window.location = { assign: (url) => { location = url; } };
  let id = 0;
  const timeouts = new Map();
  const intervals = new Map();
  const polls = [];
  const requests = [];
  const context = {
    document, window, location: { search: "" }, URLSearchParams,
    localStorage: { getItem: () => null, setItem: () => {} },
    performance: { now: () => 100 },
    setTimeout: (fn, ms) => { timeouts.set(++id, { fn, ms }); return id; },
    clearTimeout: (id) => timeouts.delete(id),
    setInterval: (fn, ms) => { intervals.set(++id, { fn, ms }); return id; },
    clearInterval: (id) => intervals.delete(id),
    fetch: async (url, options) => {
      requests.push([url, options?.method]);
      if (url === "/api/v1/monitor/cameras") {
        assert.ok(polls.length, "unexpected monitor poll");
        return polls.shift();
      }
      return { ok: true };
    },
  };
  const hook = '  if (new URLSearchParams(location.search).has("debug")) {';
  assert.ok(source.includes(hook));
  vm.runInNewContext(source.replace(hook, `  window.fixture = {
    TilePlayer, cameraMap, players, tiles, state, poll, stopPlayer, toggleAudio, toggleProfile,
    setStatus, audioState: () => ({ audioCameraId, pipCameraId }),
  };\n${hook}`), context);
  const fixture = window.fixture;
  function player() {
    const entry = Object.fromEntries([
      "tile", "video", "stateLayer", "stateBadge", "audio", "audioNote", "pip", "profile", "stats",
    ].map((key) => [key, new Element()]));
    const newPlayer = new fixture.TilePlayer(fixture.cameraMap.get("one"), entry);
    fixture.state.selected = ["one"];
    fixture.tiles.set("one", entry);
    fixture.players.set("one", newPlayer);
    return newPlayer;
  }
  function response(status, cameras = []) {
    polls.push({ status, ok: status === 200, json: async () => ({ cameras }) });
  }
  return { fixture, document, window, player, response, requests, intervals, timeouts, elements,
    location: () => location, pipExits: () => pipExits };
}

async function main() {
  {
    const h = harness();
    const p = h.player();
    p.active = true;
    p.whepLocation = "/fixture-session";
    h.document.pictureInPictureElement = p.video;
    h.response(403);
    await h.fixture.poll();
    assert.equal(p.active, false);
    assert.equal(h.pipExits(), 1);
    assert.equal(h.intervals.size, 0);
    assert.equal(h.location(), "");
    assert.match(h.elements.get("stage-alert").textContent, /Acesso ao monitor negado/);
    assert.ok(h.requests.some(([url, method]) => url === "/fixture-session" && method === "DELETE"));
    assert.equal(p.video.handlers.get("playing").size, 0);
    h.fixture.setStatus("interação na grade");
    h.document.emit("visibilitychange");
    await h.fixture.poll();
    assert.equal(h.requests.filter(([url]) => url === "/api/v1/monitor/cameras").length, 1);
    assert.equal(p.canPlay(), false);
    assert.match(h.elements.get("stage-status").textContent, /Acesso ao monitor negado/);
  }
  {
    const h = harness();
    const p = h.player();
    p.active = true;
    h.response(503);
    await h.fixture.poll();
    assert.equal(p.active, true);
    h.response(502);
    await h.fixture.poll();
    assert.equal(p.active, false);
    assert.equal(p.canPlay(), false);
    h.response(200, [{ id: "one", enabled: true }]);
    await h.fixture.poll();
    assert.equal(p.canPlay(), true);
    assert.equal(h.elements.get("stage-alert").hidden, true);
    h.response(401);
    await h.fixture.poll();
    assert.equal(h.location(), "/login?expired=1");
  }
  {
    const h = harness();
    const p = h.player();
    p.active = true;
    p.currentProtocol = "webrtc";
    p.handleFailure({ status: 403 });
    p.start();
    h.fixture.toggleProfile("one");
    assert.equal(p.active, false);
    assert.equal(p.canPlay(), false);
    assert.equal(h.timeouts.size, 0);
    assert.equal(h.intervals.size, 1);
    h.response(200);
    await h.fixture.poll();
    assert.equal(p.canPlay(), false);
    h.response(200, [{ id: "one", enabled: true }]);
    await h.fixture.poll();
    assert.equal(p.canPlay(), true);
  }
  {
    const h = harness();
    const p = h.player();
    p.active = true;
    p.pc = { close() {} };
    p.currentProtocol = "webrtc";
    p.video.emit("playing");
    const probe = p.audioProbeTimer;
    assert.ok(probe);
    assert.equal(p.entry.audio.dataset.audioState, "probing");
    p.video.emit("waiting");
    p.video.emit("playing");
    assert.equal(p.audioProbeTimer, probe);
    assert.equal([...h.timeouts.values()].filter(({ ms }) => ms === 3100).length, 1);
    const expire = h.timeouts.get(probe).fn;
    h.timeouts.delete(probe);
    expire();
    p.video.emit("playing");
    assert.equal(p.audioProbeTimer, 0);
    assert.equal(p.entry.audio.dataset.audioState, "hls");
    p.hasAudio = true;
    h.fixture.toggleAudio("one");
    p.video.emit("playing");
    assert.equal(p.entry.audio.dataset.audioState, "active");
    assert.equal(p.video.muted, false);
    assert.equal(h.fixture.audioState().audioCameraId, "one");

    h.fixture.state.stats = true;
    let finishStats;
    p.pc.getStats = () => new Promise((resolve) => { finishStats = resolve; });
    const pending = p.pollStats();
    p.stopTransport(true);
    p.pc = { close() {} };
    p.currentProtocol = "webrtc";
    p.video.emit("playing");
    const nextProbe = p.audioProbeTimer;
    finishStats(new Map([["audio", { type: "inbound-rtp", kind: "audio", bytesReceived: 1, packetsReceived: 1 }]]));
    expire();
    await pending;
    assert.equal(p.hasAudio, false);
    assert.equal(p.audioProbeTimer, nextProbe);
    assert.equal(p.entry.audio.dataset.audioState, "probing");
    assert.equal(p.video.muted, true);
    h.fixture.stopPlayer("one", true);
    assert.equal(h.timeouts.size, 0);
    assert.equal(p.video.handlers.get("waiting").size, 0);
  }
  {
    const h = harness();
    const panel = h.elements.get("monitor-panel");
    const input = h.elements.get("camera-search");
    panel.classList.add("is-open");
    input.value = "cam";
    h.document.activeElement = input;
    h.document.emit("keydown", { key: "Escape", preventDefault() {} });
    assert.equal(input.value, "");
    assert.equal(panel.classList.contains("is-open"), true);
    h.elements.get("panel-backdrop").emit("click");
    assert.equal(panel.classList.contains("is-open"), false);
    const volume = h.elements.get("volume-panel");
    volume.classList.add("is-open");
    h.window.emit("resize");
    assert.equal(volume.classList.contains("is-open"), false);
    assert.equal(h.elements.get("volume-toggle").attributes.get("aria-expanded"), "false");
  }
  console.log("Monitor lifecycle checks passed: 401/403, transient recovery, camera scope, PiP, detached listeners, rebuffer/probe, stale stats, Escape and volume resize.");
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});

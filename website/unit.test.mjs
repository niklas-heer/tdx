import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { diff, press, sample, screen, start, tap, tasks, visible } from "./public/tdx.js";
import worker from "./worker.mjs";

const now = new Date(2026, 11, 30, 23, 30); // Due dates cross the year.
const run = (...keys) => {
  const state = start(sample(now), now);
  for (const key of keys) press(state, key);
  return state;
};
const titles = (state) => visible(state).map((i) => tasks(state.text)[i].title);
const text = (rows) => rows.map((row) => row.spans.map(([part]) => part).join(""));

test("checking a task changes one character and undo restores it", () => {
  const before = sample(now);
  const state = run("j", "space");
  const differences = [...before].flatMap((c, i) => (c === state.text[i] ? [] : [[c, state.text[i]]]));
  assert.deepEqual(differences, [[" ", "x"]]);
  assert.equal(state.text.length, before.length);
  assert.match(state.text, /- \[x\] Rotate keys/);
  press(state, "u");
  assert.equal(state.text, before);
  assert.deepEqual(press(state, "u"), { type: "nothing" });
});

test("counts, gg and G move as in tdx and stop at the ends", () => {
  assert.equal(run("3", "j").selected, 3);
  assert.equal(run("3", "j", "2", "k").selected, 1);
  assert.equal(run("G").selected, 7);
  assert.equal(run("G", "g", "g").selected, 0);
  assert.equal(run("9", "9", "j", "j").selected, 7);
  assert.equal(run("k").selected, 0);
});

test("filters narrow the list, combine, clear and leave the file alone", () => {
  const p1 = run("p", "space");
  assert.deepEqual(titles(p1), ["Fix login loop !p1 #api", "Post the notes !p1 @due(2027-01-04)"]);
  assert.equal(p1.text, sample(now));
  const api = run("t", "space", "p", "j", "j", "enter");
  assert.deepEqual(titles(api), ["Cache the feed !p3 #api"]);
  assert.equal(api.selected, 2, "A visible task is selected");
  press(api, "p");
  press(api, "c");
  press(api, "esc");
  assert.equal(titles(api).length, 2);
  const due = (...keys) => titles(run("D", ...keys, "space")).length;
  assert.deepEqual([due(), due("j"), due("j", "j"), due("j", "j", "j")], [1, 1, 2, 3]);
  const none = run("t", "j", "j", "space", "p", "j", "j", "space");
  assert.match(text(screen(none, 72, 16, "1").rows)[1], /No todos match current filters/);
  assert.equal(press(none, "space"), null);
});

test("keys outside the demo, quitting and reopening keep the file", () => {
  const state = run("space");
  const saved = state.text;
  for (const key of ["d", "n", "e", "m", "s", "/", ":"]) assert.equal(press(state, key).type, "elsewhere");
  press(state, "esc");
  assert.equal(press(state, "space"), null);
  assert.match(text(screen(state, 72, 16, "1").rows).at(-1), /^\$ /);
  assert.equal(press(state, "enter").type, "open");
  assert.equal(state.text, saved);
  assert.equal(tap(state, 0).done, false);
});

test("rows never exceed the terminal", () => {
  for (const columns of [30, 36, 44, 72])
    for (const keys of [[], ["t"], ["p"], ["D"], ["?"], ["t", "space", "p", "space"]])
      for (const { rows, over } of [screen(run(...keys), columns, 14, "0.15.3")])
        for (const line of text([...rows, ...over])) assert.ok([...line].length <= columns, line);
});

test("the diff is the one Git prints", () => {
  const folder = mkdtempSync(join(tmpdir(), "tdx-site-"));
  try {
    const git = (...args) => execFileSync("git", ["-C", folder, ...args], { encoding: "utf8" });
    const before = sample(now);
    writeFileSync(join(folder, "todo.md"), before);
    git("init", "-q");
    git("add", "todo.md");
    assert.deepEqual(diff(before, before), []);
    for (const keys of [["space"], ["space", "j", "space"], ["space", "G", "space"], ["2", "j", "space", "j", "j", "space"]]) {
      const { text: after } = run(...keys);
      writeFileSync(join(folder, "todo.md"), after);
      const real = git("-c", "core.abbrev=7", "diff", "--no-ext-diff", "--no-color", "--src-prefix=a/", "--dst-prefix=b/")
        .replace(/\n$/, "")
        .split("\n")
        .filter((line) => !line.startsWith("index "));
      assert.deepEqual(diff(before, after).map(([line]) => line), real);
    }
  } finally {
    rmSync(folder, { recursive: true, force: true });
  }
});

test("only fixed, empty, same-origin POSTs reach the private counters", async () => {
  const origin = "https://tdx.nheer.io";
  const calls = [];
  const env = {
    COUNTERS: { record: async (action) => calls.push(action) > 0 },
    EVENT_LIMIT: { limit: async () => ({ success: true }) },
  };
  const send = async (action, headers = {}, options = {}) =>
    (
      await worker.fetch(
        new Request(origin + "/_events/" + action, {
          method: "POST",
          headers: { Origin: origin, "Sec-Fetch-Site": "same-origin", "X-Site-Event": "1", ...headers },
          ...options,
        }),
        env,
      )
    ).status;
  for (const headers of [
    { DNT: "1" },
    { "Sec-GPC": "1" },
    { Origin: "https://example.org" },
    { "Sec-Fetch-Site": "same-site" },
    { "User-Agent": "HeadlessChrome" },
    { "X-Site-Event": "0" },
  ])
    assert.equal(await send("view", headers), 204);
  assert.equal(await send("toggle", {}, { body: "private text" }), 204);
  assert.equal(await send("view?task=test"), 404);
  for (const action of ["other", "toggle/1", "", "constructor"]) assert.equal(await send(action), 404);
  assert.equal(await send("view", {}, { method: "GET" }), 405);
  assert.deepEqual(calls, []);
  const actions = ["view", "toggle", "filter", "undo", "install", "github", "video"];
  for (const action of actions) assert.equal(await send(action), 204);
  assert.deepEqual(calls, actions);
  env.EVENT_LIMIT.limit = async () => ({ success: false });
  assert.equal(await send("view"), 204);
  assert.deepEqual(calls, actions);
  env.EVENT_LIMIT.limit = async () => {
    throw Error("unavailable");
  };
  assert.equal(await send("view"), 503);
});

test("the production configuration needs a Worker name and keeps it out of Git", () => {
  const configure = (name) =>
    spawnSync(process.execPath, [new URL("config.mjs", import.meta.url).pathname], {
      env: { ...process.env, COUNTER_SERVICE: name },
    }).status;
  assert.notEqual(configure(""), 0);
  assert.notEqual(configure("https://example.org"), 0);
  assert.equal(configure("example-counters"), 0);
  const file = new URL(".wrangler/production.json", import.meta.url);
  const config = JSON.parse(readFileSync(file, "utf8"));
  rmSync(file);
  assert.deepEqual(config.services, [{ binding: "COUNTERS", service: "example-counters", entrypoint: "TdxMetrics" }]);
  assert.equal(config.main, "../worker.mjs");
  assert.equal(config.assets.directory, "../../dist/website");
  assert.equal(config.ratelimits[0].namespace_id, "16122041");
  assert.equal(config.workers_dev, false);
  assert.deepEqual(config.routes, [{ pattern: "tdx.nheer.io", custom_domain: true }]);
});

// Press the same keys in the website's demo and in a real tdx, and compare the
// screen text and the file after each one. Needs tmux and a tdx binary:
//   node website/parity.mjs [path/to/tdx]
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { press, sample, screen, start, visible } from "./public/tdx.js";

const binary = resolve(process.argv[2] ?? "tdx");
const version = execFileSync(binary, ["--version"], { encoding: "utf8" }).trim().replace(/^tdx v/, "");
const home = mkdtempSync(join(tmpdir(), "tdx-parity-"));
const socket = "tdx-parity-" + process.pid;
const tmux = (...args) => execFileSync("tmux", ["-L", socket, "-f", "/dev/null", ...args], { encoding: "utf8" });
const pause = (ms) => new Promise((done) => setTimeout(done, ms));
const names = { space: "Space", enter: "Enter", esc: "Escape", down: "Down", up: "Up" };
const keys = [
  "j", "space", "j", "j", "space", "u", "3", "j", "2", "k", "G", "g", "g", "enter", "k",
  "t", "j", "k", "space", "down", "space", "t", "c", "esc",
  "p", "enter", "j", "space", "k", "p", "space", "D", "j", "j", "space", "k", "D", "c", "esc",
  "t", "j", "j", "space", "p", "j", "j", "space", "t", "c", "esc", "p", "c", "esc",
  "?", "?", "u", "up", "up", "up", "esc",
];

const text = (rows) => rows.map((row) => row.spans.map(([part]) => part).join(""));
// tmux draws some emoji and every tab stop in its own way; compare the words.
const clean = (lines) => lines.map((line) => line.replace(/[\t ]+/g, " ").trimEnd()).join("\n").trimEnd();

let compared = 0;
try {
  mkdirSync(join(home, "config/tdx"), { recursive: true });
  writeFileSync(join(home, "config/tdx/config.toml"), "");
  // The colors, columns and rows of tmux itself do not matter here.
  for (const [columns, height] of [[72, 16], [44, 13], [36, 13]]) {
    const state = start(sample(new Date()));
    const file = join(home, "todo.md");
    writeFileSync(file, state.text);
    tmux(
      "new-session", "-d", "-x", String(columns), "-y", String(height), "-c", home,
      "env", "HOME=" + home, "XDG_CONFIG_HOME=" + join(home, "config"), "PS1=$ ", "ENV=", "TERM=screen-256color", "/bin/sh",
    );
    await pause(300);
    // A function keeps the long path to the binary out of the prompt line.
    tmux("send-keys", `tdx() { '${binary}' "$@"; }; clear`, "Enter");
    await pause(300);
    tmux("send-keys", "tdx todo.md", "Enter");
    await pause(1200);
    let apart = false;
    for (const key of ["", ...keys]) {
      if (key) {
        const selected = state.selected;
        tmux("send-keys", names[key] ?? key);
        press(state, key);
        // The one intended difference: tdx keeps a task selected that a new
        // filter hides, the demo selects a visible one. Meet at the top as
        // soon as both show a list again.
        apart ||= key !== "u" && !visible(state).includes(selected);
        if (apart && state.mode === "list" && visible(state).length) {
          apart = false;
          await pause(150); // Escape and g in one go would arrive as Alt+g.
          tmux("send-keys", "g", "g");
          press(state, "g");
          press(state, "g");
        }
      }
      if (apart && visible(state).length) continue;
      const { rows, over, at } = screen(state, columns, height, version);
      const expected = text(rows);
      text(over).forEach((line, i) => {
        expected[at + i] = line + expected[at + i].slice(line.length);
      });
      let actual = "";
      for (let n = 0; n < 40; n++) {
        await pause(50);
        actual = clean(tmux("capture-pane", "-p").split("\n"));
        if (actual === clean(expected) && readFileSync(file, "utf8") === state.text) break;
      }
      assert.equal(clean(expected), actual, `Screen after "${key}" at ${columns} columns`);
      assert.equal(state.text, readFileSync(file, "utf8"), `File after "${key}"`);
      compared++;
    }
    tmux("kill-session");
  }
  console.log(`The demo matched tdx ${version} on ${compared} screens.`);
} finally {
  try {
    execFileSync("tmux", ["-L", socket, "kill-server"], { stdio: "ignore" });
  } catch {
    // Already gone.
  }
  rmSync(home, { recursive: true, force: true });
}

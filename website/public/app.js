// Connects the demo in tdx.js to the page. The list stays in this tab.
import { diff, ELSEWHERE, plain, press, sample, screen, start, tap, tasks, visible } from "./tdx.js";

// Only these fixed names are counted, each at most once per page load.
const counted = new Set();
async function count(action) {
  if (
    location.origin !== "https://tdx.nheer.io" ||
    navigator.webdriver ||
    navigator.globalPrivacyControl ||
    navigator.doNotTrack === "1" ||
    counted.has(action)
  )
    return;
  counted.add(action);
  try {
    await fetch("/_events/" + action, {
      method: "POST",
      headers: { "X-Site-Event": "1" },
      credentials: "omit",
      referrerPolicy: "no-referrer",
      redirect: "error",
      keepalive: true,
    });
  } catch {
    // The page works the same without counting.
  }
}
function countView() {
  if (document.visibilityState !== "visible") return;
  count("view");
  document.removeEventListener("visibilitychange", countView);
}
document.addEventListener("visibilitychange", countView);
countView();
for (const link of document.querySelectorAll("a[data-count]"))
  link.addEventListener("click", () => count(link.dataset.count));

const el = (id) => document.getElementById(id);
const terminal = el("terminal");
const version = document.body.dataset.version;
const original = sample(new Date());
let state = start(original);

// --- Drawing ---

function span(text, name = "") {
  const node = document.createElement("span");
  node.textContent = text;
  if (name) node.className = name;
  return node;
}

function line(spans, name = "row") {
  const node = document.createElement("div");
  node.className = name;
  node.append(...spans.map(([text, style]) => span(text, style)));
  return node;
}

let columns = 60;
let height = 16;
function measure() {
  const probe = span("0".repeat(50));
  el("screen").append(line([]), probe);
  const cell = probe.getBoundingClientRect().width / 50;
  probe.remove();
  columns = Math.max(20, Math.floor(el("screen").clientWidth / cell + 0.01));
  height = matchMedia("(min-width: 60rem)").matches ? 16 : 13;
}

function drawFile(changed = []) {
  const current = state.mode === "quit" ? null : tasks(state.text)[state.selected];
  const shown = visible(state).includes(state.selected);
  el("file").replaceChildren(
    ...state.text.trimEnd().split("\n").map((text, index) => {
      const box = /^(- \[)(x)(\].*)$/.exec(text);
      const node = line(box ? [[box[1], ""], [box[2], "x"], [box[3], ""]] : [[text || " ", text[0] === "#" ? "heading" : ""]]);
      node.classList.toggle("here", shown && index === current?.line);
      node.classList.toggle("changed", changed.includes(index));
      return node;
    }),
  );
}

function draw(changed) {
  const view = screen(state, columns, height, version);
  el("screen").replaceChildren(
    ...view.rows.map((row) => {
      const node = line(row.spans);
      if (row.task !== undefined) node.dataset.task = row.task;
      return node;
    }),
  );
  el("over").replaceChildren(
    ...view.over.map((row) => {
      const node = line(row.spans);
      if (row.option !== undefined) node.dataset.option = row.option;
      return node;
    }),
  );
  el("over").style.setProperty("--at", view.at);
  drawFile(changed);

  const task = visible(state).includes(state.selected) ? tasks(state.text)[state.selected] : null;
  el("box").textContent = task?.done ? "[✓]" : "[ ]";
  el("box").className = task?.done ? "done" : "";
  el("task").textContent = task ? plain(task.title) : "No task matches";
  el("big").disabled = !task;
  el("big").setAttribute("aria-label", task ? `${task.done ? "Uncheck" : "Check"} “${plain(task.title)}”` : "No task matches");

  const filter = ["tags", "priorities", "due"].includes(state.mode);
  el("space").textContent = filter ? "choose" : "check";
  for (const button of document.querySelectorAll("[data-when]"))
    button.hidden = (button.dataset.when === "filter") !== filter;

  const changes = diff(original, state.text);
  el("diff").replaceChildren(
    line([["$ ", "dim"], ["git diff todo.md", ""]]),
    ...(changes.length
      ? changes.map(([text, style]) => line([[text, style]]))
      : [line([["Nothing yet. Check a box above.", "dim"]])]),
  );
}

// --- What happened, in words ---

function message(event) {
  if (event.type === "toggle") {
    const place = `Line ${event.line + 1}, “${plain(event.title)}”,`;
    return event.done ? `Saved. ${place} has its x.` : `Saved. ${place} is open again.`;
  }
  if (event.type === "filter" || event.type === "clear")
    return event.on
      ? `Showing ${visible(state).length} of ${tasks(state.text).length} tasks. The file stays the same.`
      : "Showing every task again.";
  if (event.type === "undo") return "Undone. The file is back to what it was.";
  if (event.type === "nothing") return "Nothing to undo yet.";
  if (event.type === "quit") return "You left tdx and the file keeps your changes. Press Enter to open it again.";
  if (event.type === "open") return "tdx is open again.";
  if (event.type === "elsewhere") return `In tdx, ${event.key} ${ELSEWHERE[event.key]}. This demo moves, checks, filters and undoes.`;
  return "";
}

function spoken() {
  // The drawn help is hidden from screen readers, so say the keys instead.
  if (state.mode === "help")
    return `Help is open. ${el("keys-help").textContent.trim().replace(/\s+/g, " ")} Press Escape to close help.`;
  if (state.mode === "list") {
    const task = tasks(state.text)[state.selected];
    const shown = visible(state);
    return shown.includes(state.selected)
      ? `${plain(task.title)}, ${task.done ? "done" : "open"}, ${shown.indexOf(state.selected) + 1} of ${shown.length}`
      : "";
  }
  // The chosen row of the filter list, without its drawn marks.
  const row = el("over").querySelector(`[data-option="${state.cursor}"]`);
  return row ? row.textContent.replace(/[│→[\]]/g, "").replace(/[✓●]/, "on:").trim() : "";
}

function apply(event, before) {
  if (!event) return false;
  const old = before.split("\n");
  draw(state.text.split("\n").flatMap((text, i) => (text === old[i] ? [] : [i])));
  if (event.type === "toggle" || event.type === "undo") count(event.type);
  if (event.type === "filter" && event.on) count("filter");
  const words = message(event);
  if (words) el("say").textContent = words;
  el("announce").textContent = words ? "" : spoken();
  return true;
}
const send = (key) => {
  const before = state.text;
  return apply(press(state, key), before);
};

// --- Keyboard and touch ---

const KEYS = { " ": "space", Enter: "enter", Escape: "esc", ArrowDown: "down", ArrowUp: "up" };
terminal.addEventListener("keydown", (event) => {
  // Browser shortcuts and Tab keep their usual meaning.
  if (event.ctrlKey || event.metaKey || event.altKey || event.key === "Tab") return;
  const key = KEYS[event.key] ?? event.key;
  // Holding space must not flip a box back and forth.
  if (event.repeat && !["j", "k", "down", "up"].includes(key)) {
    event.preventDefault();
    return;
  }
  if (send(key) || ["space", "down", "up"].includes(key)) event.preventDefault();
});

terminal.addEventListener("click", (event) => {
  if (String(getSelection())) return;
  const before = state.text;
  const { task } = event.target.closest("[data-task]")?.dataset ?? {};
  const { option } = event.target.closest("[data-option]")?.dataset ?? {};
  if (state.mode === "quit") send("enter");
  else if (option !== undefined) {
    state.cursor = Number(option);
    send("space");
  } else if (state.mode !== "list") send("esc");
  else if (task !== undefined) apply(tap(state, Number(task)), before);
});

function back(button, event) {
  // After a click the keys work at once. A button pressed from the keyboard
  // keeps focus unless it has just been replaced.
  if (event.detail > 0 || button.hidden || button.disabled) terminal.focus({ preventScroll: true });
}
for (const button of document.querySelectorAll("[data-key]"))
  button.addEventListener("click", (event) => {
    if (state.mode === "quit") send("enter");
    if (state.mode === "help") send("esc");
    send(button.dataset.key);
    back(button, event);
  });
el("big").addEventListener("click", (event) => {
  if (state.mode === "quit") send("enter");
  else if (state.mode !== "list") send("esc");
  send("space");
  back(el("big"), event);
});
el("reset").addEventListener("click", (event) => {
  state = start(original);
  draw();
  el("announce").textContent = "";
  el("say").textContent = "Back to the first version of the file.";
  back(el("reset"), event);
});

// --- Install commands ---

for (const button of document.querySelectorAll("[data-copy]"))
  button.addEventListener("click", async () => {
    const command = button.previousElementSibling;
    count("install");
    try {
      await navigator.clipboard.writeText(command.textContent);
      button.textContent = "Copied";
      el("copied").textContent = "Command copied.";
      setTimeout(() => {
        button.textContent = "Copy";
        el("copied").textContent = "";
      }, 2200);
    } catch {
      getSelection().selectAllChildren(command);
      el("copied").textContent = "Command selected. Use your device’s Copy action.";
    }
  });

measure();
draw();
document.fonts.ready.then(() => {
  measure();
  draw();
});
let wide = innerWidth;
addEventListener("resize", () => {
  if (innerWidth === wide) return; // A phone's address bar changes only the height.
  wide = innerWidth;
  measure();
  draw();
});
// A link to #demo with a keyboard nearby: the keys work without a click. The
// browser clears the focus when it jumps to #demo, so this waits for that.
if (location.hash === "#demo" && matchMedia("(hover: hover) and (pointer: fine)").matches) {
  const focus = () => requestAnimationFrame(() => setTimeout(() => {
    if (document.activeElement === document.body) terminal.focus({ preventScroll: true });
  }));
  if (document.readyState === "complete") focus();
  else addEventListener("load", focus, { once: true });
}

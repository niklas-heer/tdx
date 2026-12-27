// The part of tdx that the website's demo needs. It has no access to the page:
// press() takes a key, screen() returns the terminal's rows.
// Follows internal/tui/update.go, view.go and render.go. Compare with a real
// tdx through website/parity.mjs after changing it.

const TASK = /^(\s*[-*] \[)([ xX])(\] )(.*)$/;
export const DUE = [
  ["overdue", "Overdue", "Past due date"],
  ["today", "Today", "Due today"],
  ["week", "This Week", "Due within 7 days"],
  ["all", "Has Due Date", "Any due date set"],
];
const MODES = { t: "tags", p: "priorities", D: "due" };

// What the shortcuts outside the demo do in tdx.
export const ELSEWHERE = {
  n: "adds a task below this one",
  N: "adds a task at the end of the file",
  e: "edits the task",
  d: "deletes the task",
  c: "copies the task",
  m: "moves the task",
  s: "lists your sections",
  S: "shows all sections",
  r: "opens a recent file",
  "/": "searches your tasks",
  ":": "opens the command palette",
};

export function day(date, offset = 0) {
  const d = new Date(date.getFullYear(), date.getMonth(), date.getDate() + offset);
  const two = (n) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}`;
}

export const sample = (now) => `# Release 2.0

## API
- [ ] Fix login loop !p1 #api
- [ ] Rotate keys !p2 @due(${day(now, -1)})
- [ ] Cache the feed !p3 #api
- [x] Tag the beta #release

## Website
- [ ] New screenshots !p2 #web
- [ ] Check links #web @due(${day(now)})
- [ ] Post the notes !p1 @due(${day(now, 5)})
- [x] Pick a date #release
`;

const session = { selected: 0, tags: [], priorities: [], due: "", mode: "list", cursor: 0, count: "", g: false };

export function start(text, now = new Date()) {
  return { ...session, tags: [], priorities: [], text, history: [], now };
}

// FindTags in internal/markdown/tags.go. A # inside a word, a web address, a
// link destination or a code span does not start a tag.
const TAG = /#[\p{L}\p{M}\p{N}_-]+/gu;
const INSIDE = /[\p{L}\p{M}\p{N}/_\-.?=&%#+]$/u;
const ADDRESS = /\]\((?:[^()]|\([^()]*\))*\)|(?:\w[\w+.-]*:\/\/|www\.)[^\t\n\f\r <>]+/g;
const MARK = /!p\d+|@due\(\d{4}-\d{2}-\d{2}\)/g;
const ranges = (text, pattern) => [...text.matchAll(pattern)].map((m) => [m.index, m.index + m[0].length]);

/** Code spans lie between two runs of equally many backticks. */
function codeSpans(text) {
  const runs = ranges(text, /`+/g);
  const spans = [];
  for (let i = 0; i < runs.length; i++) {
    const [from, to] = runs[i];
    const end = runs.findIndex(([a, b], j) => j > i && b - a === to - from);
    if (end < 0) continue;
    spans.push([from, runs[end][1]]);
    i = end;
  }
  return spans;
}

function findTags(text) {
  if (!text.includes("#")) return [];
  const excluded = [...codeSpans(text), ...ranges(text, ADDRESS)];
  return ranges(text, TAG).filter(
    ([at]) => !INSIDE.test(text.slice(0, at)) && !excluded.some(([from, to]) => at >= from && at < to),
  );
}

/** Splits a title so that every second part is a tag, a priority or a due date. */
function parts(title) {
  const found = [...findTags(title), ...ranges(title, MARK)].sort(([a], [b]) => a - b);
  const split = [];
  let last = 0;
  for (const [from, to] of found) {
    split.push(title.slice(last, from), title.slice(from, to));
    last = to;
  }
  return [...split, title.slice(last)];
}

export function tasks(text) {
  const found = [];
  text.split("\n").forEach((line, index) => {
    const match = TASK.exec(line);
    if (!match) return;
    const title = match[4];
    found.push({
      line: index,
      title,
      done: match[2] !== " ",
      tags: findTags(title).map(([from, to]) => title.slice(from + 1, to)),
      priority: Number(/!p(\d+)/.exec(title)?.[1] ?? 0),
      due: /@due\(([\d-]+)\)/.exec(title)?.[1] ?? "",
    });
  });
  return found;
}

/** A task's words without its tag, priority and date. */
export const plain = (title) =>
  parts(title).filter((_, i) => i % 2 === 0).join(" ").replace(/\s+/g, " ").trim();

function matchesDue(state, due) {
  if (!state.due) return true;
  if (!due) return false;
  const today = day(state.now);
  if (state.due === "overdue") return due < today;
  if (state.due === "today") return due === today;
  if (state.due === "week") return due >= today && due <= day(state.now, 7);
  return true;
}

/** Positions of the tasks that the filters leave on screen. */
export function visible(state) {
  const chosen = state.tags.map((tag) => tag.toLowerCase());
  return tasks(state.text).flatMap((task, i) =>
    (!chosen.length || task.tags.some((tag) => chosen.includes(tag.toLowerCase()))) &&
    (!state.priorities.length || state.priorities.includes(task.priority)) &&
    matchesDue(state, task.due)
      ? [i]
      : [],
  );
}

export const filtered = (state) => Boolean(state.tags.length || state.priorities.length || state.due);

/** The choices in the open filter list. */
export function options(state) {
  const all = tasks(state.text);
  if (state.mode === "tags") return [...new Set(all.flatMap((t) => t.tags))].sort();
  if (state.mode === "priorities")
    return [...new Set(all.map((t) => t.priority))].filter(Boolean).sort((a, b) => a - b);
  if (state.mode === "due") return DUE.map(([value]) => value);
  return [];
}

// adjustSelectionForFilter in tdx: when the selected task is hidden, select the
// nearest visible one, or the first task when none is visible.
function settle(state) {
  const shown = visible(state);
  if (shown.includes(state.selected)) return;
  state.selected = shown.reduce(
    (best, i) => (Math.abs(i - state.selected) < Math.abs(best - state.selected) ? i : best),
    shown[0] ?? 0,
  );
}

function choose(state) {
  const value = options(state)[state.cursor];
  if (value === undefined) return null;
  if (state.mode === "due") state.due = state.due === value ? "" : value;
  else {
    const list = state[state.mode];
    state[state.mode] = list.includes(value) ? list.filter((v) => v !== value) : [...list, value];
  }
  state.mode = "list";
  settle(state);
  return { type: "filter", on: filtered(state) };
}

function pressFilter(state, key) {
  if (key === "space" || key === "enter") return choose(state);
  if (key === "esc") state.mode = "list";
  else if (key === "c") {
    state[state.mode] = state.mode === "due" ? "" : [];
    settle(state);
    return { type: "clear", on: filtered(state) };
  } else if (key === "j" || key === "down")
    state.cursor = Math.min(state.cursor + 1, Math.max(0, options(state).length - 1));
  else if (key === "k" || key === "up") state.cursor = Math.max(state.cursor - 1, 0);
  else return null;
  return { type: "view" };
}

/** Change `state` as tdx does for `key` and say what happened, or return null. */
export function press(state, key) {
  if (state.mode === "quit") {
    if (key !== "enter") return null;
    Object.assign(state, session, { tags: [], priorities: [], history: [], selected: state.selected });
    return { type: "open" };
  }
  if (state.mode === "help") {
    if (key !== "?" && key !== "esc") return null;
    state.mode = "list";
    return { type: "view" };
  }
  if (state.mode !== "list") return pressFilter(state, key);

  if (/^[1-9]$/.test(key) || (key === "0" && state.count)) {
    state.count += key;
    return { type: "count" };
  }
  const count = Number(state.count || 1);
  state.count = "";
  const second = state.g;
  state.g = false;

  const shown = visible(state);
  const at = shown.indexOf(state.selected);
  const go = (position) => {
    if (shown.length) state.selected = shown[Math.max(0, Math.min(position, shown.length - 1))];
    return { type: "move" };
  };

  if (key === "j" || key === "down") return go(at + count);
  if (key === "k" || key === "up") return go(at - count);
  if (key === "G") return go(shown.length - 1);
  if (key === "g") {
    if (second) return go(0);
    state.g = true;
    return { type: "count" };
  }
  if (key === "space" || key === "enter") {
    if (at < 0) return null;
    const task = tasks(state.text)[state.selected];
    state.history = [...state.history, state.text].slice(-100);
    const lines = state.text.split("\n");
    lines[task.line] = lines[task.line].replace(TASK, (_, a, box, b, rest) => a + (box === " " ? "x" : " ") + b + rest);
    state.text = lines.join("\n");
    return { type: "toggle", line: task.line, done: !task.done, title: task.title };
  }
  if (key === "u") {
    if (!state.history.length) return { type: "nothing" };
    state.text = state.history.pop();
    settle(state);
    return { type: "undo" };
  }
  if (key === "?") {
    state.mode = "help";
    return { type: "view" };
  }
  if (key in MODES) {
    state.mode = MODES[key];
    state.cursor = 0;
    return { type: "view" };
  }
  if (key === "esc") {
    state.mode = "quit";
    return { type: "quit" };
  }
  return key in ELSEWHERE ? { type: "elsewhere", key } : null;
}

/** Select and check a task, as a tap does. */
export function tap(state, index) {
  if (state.mode !== "list") return null;
  state.selected = index;
  return press(state, "space");
}

// --- The screen. A row is a list of [text, class] pairs. ---

const WIDE = /\p{Emoji_Presentation}/u;
export const width = (text) => [...text].reduce((n, c) => n + (WIDE.test(c) ? 2 : 1), 0);

function truncate(row, columns) {
  if (row.reduce((n, [text]) => n + width(text), 0) <= columns) return row;
  const cut = [];
  let left = columns - 1;
  for (const [text, name] of row) {
    let part = "";
    for (const c of text) {
      if (width(c) > left) {
        left = 0;
        break;
      }
      left -= width(c);
      part += c;
    }
    cut.push([part, name]);
    if (left <= 0) break;
  }
  return [...cut, ["…", ""]];
}

function title(state, task) {
  const today = day(state.now);
  return parts(task.title).flatMap((part, i) => {
    if (!part) return [];
    if (i % 2 === 0) return [[part, task.done && i === 0 ? "violet" : ""]];
    if (part[0] === "#") return [[part, "tag"]];
    if (part[0] === "!") return [[part, { "!p1": "red", "!p2": "violet" }[part] ?? "dim"]];
    const due = part.slice(5, -1);
    return [[part, due <= today ? "cyan" : due <= day(state.now, 3) ? "blue" : "dim"]];
  });
}

function wrap(spans, columns) {
  if (columns <= 10 || spans.reduce((n, [text]) => n + width(text), 0) <= columns) return [spans];
  const rows = [[]];
  let used = 0;
  for (const [text, name] of spans)
    for (const word of text.split(" ").filter(Boolean)) {
      if (used && used + 1 + width(word) > columns) {
        rows.push([]);
        used = 0;
      }
      rows.at(-1).push([(used ? " " : "") + word, name]);
      used += width(word) + (used ? 1 : 0);
    }
  return rows;
}

function list(state, columns) {
  const all = tasks(state.text);
  const shown = visible(state);
  if (!shown.length) {
    const active = [
      state.tags.length && "tags: #" + state.tags.join(" #"),
      state.priorities.length && "priorities: " + state.priorities.map((p) => "p" + p).join(" "),
      state.due && "due: " + state.due,
    ].filter(Boolean);
    return [
      "  No todos match current filters.",
      "  Active: " + active.join(", "),
      "  Press 't' (tags), 'p' (priority), or ':filter-done' to adjust filters.",
    ].map((text) => ({ spans: [[text, "dim"]] }));
  }
  const at = Math.max(0, shown.indexOf(state.selected));
  return shown.flatMap((index, i) => {
    const task = all[index];
    const offset = i - at;
    const number = (offset === 0 ? "0" : offset > 0 ? "+" + offset : String(offset)).padStart(3);
    const prefix = [
      [number, "dim"],
      index === state.selected ? [" ➜ ", "blue"] : ["   ", ""],
      task.done ? ["[✓]", "violet box"] : ["[ ]", "dim box"],
      [" ", ""],
    ];
    return wrap(title(state, task), columns - 10).map((spans, row) => ({
      spans: row ? [[" ".repeat(10), ""], ...spans] : [...prefix, ...spans],
      task: index,
    }));
  });
}

const HELP = [
  ["NAVIGATION", [["j", "Down"], ["k", "Up"], ["5j", "Jump 5 down"], ["s", "Sections / projects"], ["S", "Show all sections"], ["/", "Search"], ["t", "Filter tags"], ["p", "Filter priority"], ["D", "Filter due date"]]],
  ["EDITING", [["␣", "Toggle"], ["n", "New after"], ["N", "New at end"], ["e", "Edit"], ["d", "Delete"], ["c", "Copy"], ["m", "Move"], ["Tab", "Indent"], ["S-Tab", "Outdent"]]],
  ["OTHER", [["u", "Undo"], ["r", "Recent files"], [":", "Commands"], ["?", "Help"], ["esc", "Quit"]]],
];

function help(version) {
  const sizes = HELP.map(([name, entries]) => {
    const key = Math.max(...entries.map(([k]) => k.length));
    const text = Math.max(...entries.map(([, d]) => d.length));
    return [key, Math.max(key + 2 + text, name.length) + 2];
  });
  const rows = [[], [["  ", ""], ["tdx", "blue"], [" v" + version, "dim"]], []];
  rows.push([
    ["  ", ""],
    ...HELP.flatMap(([name], i) => {
      const room = sizes[i][1] - name.length;
      const left = Math.floor(room / 2);
      return [[" ".repeat(left), ""], [name, "blue"], [" ".repeat(room - left), ""]];
    }),
  ]);
  for (let n = 0; n < 9; n++)
    rows.push([
      ["  ", ""],
      ...HELP.flatMap(([, entries], i) => {
        const [key, total] = sizes[i];
        if (!entries[n]) return [[" ".repeat(total), ""]];
        return [
          [entries[n][0].padEnd(key + 2), "blue"],
          [entries[n][1].padEnd(total - key - 2), ""],
        ];
      }),
    ]);
  rows.push([], [["  Press ", "dim"], ["?", "blue"], [" or ", "dim"], ["esc", "blue"], [" to close help", "dim"]]);
  return rows.map((spans) => ({ spans }));
}

const HINTS = [["?", " help  "], ["s", " sections  "], [":", " cmd  "], ["n", " new  "], ["␣", " toggle  "], ["esc", " quit"]];

function status(state) {
  const mode = {
    tags: [" 🏷  TAGS ", "Select tags to filter todos"],
    priorities: [" ⚡  PRIORITY ", "Select priorities to filter todos"],
    due: [" 📅  DUE DATE ", "Select due date filter"],
  }[state.mode];
  if (mode) return [[mode[0], "chip"], ["  ", ""], [mode[1], "dim"]];
  const chips = [
    state.tags.length && "🏷  #" + state.tags.join(" #"),
    state.priorities.length && "⚡ " + state.priorities.map((p) => "p" + p).join(" "),
    state.due && "📅 " + state.due,
    "↩ WRAP",
  ].filter(Boolean);
  return [[` ${chips.join(" │ ")} `, "chip"], ["  ", ""], ...HINTS.flatMap(([key, text]) => [[key, "blue"], [text, "dim"]])];
}

function overlay(state) {
  const rows = options(state).map((value, i) => {
    const here = i === state.cursor;
    const on = state.mode === "due" ? state.due === value : state[state.mode].includes(value);
    const mark = state.mode === "due" ? "●" : "✓";
    const start = [here ? ["→ ", "blue"] : ["  ", ""], on ? [`[${mark}] `, "green"] : ["[ ] ", "dim"]];
    if (state.mode === "tags") start.push(["#" + value, "blue"]);
    else if (state.mode === "priorities") start.push(["!p" + value, { 1: "red", 2: "violet" }[value] ?? "dim"]);
    else start.push([DUE[i][1], here ? "blue" : ""], [" " + DUE[i][2], "dim"]);
    return { spans: start, option: i };
  });
  rows.push({ spans: [] }, { spans: [[`space ${state.mode === "due" ? "select" : "toggle"}  c clear  esc done`, "dim"]] });
  const length = (row) => row.spans.reduce((n, [text]) => n + width(text), 0);
  const inner = Math.max(...rows.map(length));
  const edge = "─".repeat(inner + 2);
  return [
    { spans: [["┌" + edge + "┐", "blue"]] },
    ...rows.map((row) => ({
      ...row,
      spans: [["│ ", "blue"], ...row.spans, [" ".repeat(inner - length(row)), ""], [" │", "blue"]],
    })),
    { spans: [["└" + edge + "┘", "blue"]] },
  ];
}

/**
 * Everything the terminal shows: `rows`, starting with the prompt line, and
 * the open filter list, drawn over them from row `at`.
 */
export function screen(state, columns, height, version) {
  const fit = (rows) => rows.map((row) => ({ ...row, spans: truncate(row.spans, columns) }));
  const prompt = { spans: [["$ tdx todo.md", ""]] };
  if (state.mode === "help") {
    let rows = help(version);
    if (rows.length > height - 1) rows = [...rows.slice(0, height - 2), rows.at(-1)];
    while (rows.length < height - 1) rows.push({ spans: [] });
    return { rows: fit([prompt, ...rows]), over: [], at: 0 };
  }
  const body = list(state, columns);
  // Long lists scroll in tdx. The sample is short, so the demo grows instead.
  while (body.length < height - 2) body.push({ spans: [] });
  const last = state.mode === "quit" ? [["$ ", ""], [" ", "cursor"]] : status(state);
  const rows = fit([prompt, ...body, { spans: last }]);
  const over = Object.values(MODES).includes(state.mode) ? fit(overlay(state)) : [];
  return { rows, over, at: rows.length - 1 - over.length };
}

/** What Git shows for the visitor's edits. Only the boxes can differ. */
export function diff(before, after) {
  const [a, b] = [before, after].map((text) => text.replace(/\n$/, "").split("\n"));
  const changed = a.flatMap((line, i) => (line === b[i] ? [] : [i]));
  if (!changed.length) return [];
  const rows = [["diff --git a/todo.md b/todo.md", "bold"], ["--- a/todo.md", "bold"], ["+++ b/todo.md", "bold"]];
  const hunks = [];
  for (const i of changed) {
    const from = Math.max(0, i - 3);
    const to = Math.min(a.length, i + 4);
    if (hunks.length && from <= hunks.at(-1)[1]) hunks.at(-1)[1] = to;
    else hunks.push([from, to]);
  }
  for (const [from, to] of hunks) {
    rows.push([`@@ -${from + 1},${to - from} +${from + 1},${to - from} @@`, "cyan"]);
    for (let i = from; i < to; ) {
      if (a[i] === b[i]) {
        rows.push([" " + a[i++], ""]);
        continue;
      }
      let end = i;
      while (end < to && a[end] !== b[end]) end++;
      for (let n = i; n < end; n++) rows.push(["-" + a[n], "red"]);
      for (let n = i; n < end; n++) rows.push(["+" + b[n], "green"]);
      i = end;
    }
  }
  return rows;
}

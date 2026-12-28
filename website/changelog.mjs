// Data for the changelog page, newest release first.
// Strings are plain text; the only markup is `code` and [text](https://...).
export default [
  {
    version: "1.0.1",
    date: "2026-12-28",
    title: "Security updates for the build tools",
    changed: [
      "tdx itself is unchanged. This release only updates two libraries used to build tdx and to run an experiment, because of security advisories. Neither is part of the `tdx` program.",
    ],
  },
  {
    version: "1.0.0",
    date: "2026-12-27",
    title: "Stable, with safer keys and files",
    before: [
      "tdx no longer reads a `#` in code, links, web addresses or `C#` as a tag, and letters of every script count. This also changes `list --tag` and the `tags` field in JSON.",
      "`read-only: true` now works next to other frontmatter keys, such as `title`. A script that writes to such a file gets an error until you remove the setting.",
    ],
    new: [
      "Files, commands, flags, exit codes, JSON fields and settings now stay compatible in every 1.x release.",
      "This website has a changelog. Choose your version to see what is new for you.",
      "A file's frontmatter accepts `manual-save`, the newer name of `read-only`.",
    ],
    fixed: [
      "Keys act on the task you marked. After a filtered search or `Shift+Tab`, `d` could delete a different one.",
      "When another program changes the file, the cursor stays on the same task, even if tasks move or share their text.",
      "Undoing a restored version, `:force-save` and switching files no longer write to a read-only file.",
      "`10j` moves ten tasks. The zero used to be dropped.",
      "`u` always undoes a real change.",
      "`Tab` and `Shift+Tab` work in manual-save mode.",
      "A file change while the section list is open no longer crashes tdx.",
      "Due dates no longer shift in time zones where the clock changes at midnight.",
      "tdx is built with Go 1.27.5, which fixes a security problem in reading JSON ([GO-2026-7038](https://pkg.go.dev/vuln/GO-2026-7038)).",
    ],
  },
  {
    version: "0.15.6",
    date: "2026-12-27",
    title: "Due date colors follow your local calendar",
    fixed: [
      "Due date colors now use your local day instead of the UTC day. West of UTC, a task due tomorrow could turn the urgent color in the evening.",
      "The due-soon color now covers the next three days. Before, a task four days away could get it too.",
      "Thanks to [@draarivpatel-ui](https://github.com/draarivpatel-ui) for finding and fixing this in [#36](https://github.com/niklas-heer/tdx/pull/36).",
    ],
  },
  {
    version: "0.15.5",
    date: "2026-12-25",
    title: "Editing a task keeps its Markdown",
    fixed: [
      "Editing a task with `e` now keeps bold text, links, images and code. Before, saving even a small fix could remove that formatting from the file.",
      "The edit box shows the task as it is written in the file, so you can edit the Markdown itself.",
      "Thanks to [@draarivpatel-ui](https://github.com/draarivpatel-ui) for finding and fixing this in [#35](https://github.com/niklas-heer/tdx/pull/35).",
    ],
  },
  {
    version: "0.15.4",
    date: "2026-12-16",
    title: "Filter menus follow your cursor",
    fixed: [
      "The tag (`t`) and priority (`p`) menus now scroll with the cursor. Before, moving past the eighth option hid the one that `Space` would toggle.",
      "Your selection stays visible when you shrink the terminal or focus a section.",
    ],
  },
  {
    version: "0.15.3",
    date: "2026-12-11",
    title: "Homebrew release process",
    changed: [
      "tdx itself is unchanged. This release only changes how new versions reach the Homebrew formula.",
    ],
  },
  {
    version: "0.15.2",
    date: "2026-12-06",
    title: "Security update for version history",
    security: [
      "tdx now uses a fixed version of `klauspost/compress`, the library that compresses your saved file versions. The update covers advisory [GHSA-fpmh-frq8-7rj8](https://github.com/advisories/GHSA-fpmh-frq8-7rj8), and tdx works as before.",
    ],
  },
  {
    version: "0.15.1",
    date: "2026-12-05",
    title: "Safer files, edits and settings",
    before: [
      "Commands such as `tdx add` now refuse to change a file with `read-only: true` in its frontmatter, the settings block at the top.",
      "tdx no longer saves over a file you have no write permission for.",
      "Quitting with unsaved changes now shows a warning first. Press the quit key again to leave without saving, or any other key to stay.",
      "Scripts may see new failures: tdx exits with an error when it cannot open a file, and `add` and `edit` reject empty text.",
    ],
    new: [
      "On Arch Linux and Omarchy you can install tdx from the signed [nheer pacman repository](https://github.com/niklas-heer/arch-repo).",
    ],
    fixed: [
      "When another program changes your file, tdx no longer replaces your unsaved edits or crashes an open search.",
      "You can no longer switch files while a save conflict is open. Before, `:force-save` could write one file's content into another.",
      "`e` now edits only the title of a task. Before, separate notes below the task were copied into the title.",
      "Command-line flags now win over a file's frontmatter. Before, `read-only: false` in a file cancelled `--manual-save`.",
      "Saving a theme keeps your other `config.toml` settings, except comments. tdx also warns you when it cannot read that file.",
      "`tdx last` opens the file you used most recently and skips deleted files. Before, a file you opened often could come first.",
      "Undo keeps your section focus and folds when the headings have not changed.",
      "Commands that change different files at the same time no longer fail on the shared version history.",
      "Copying with `wl-copy` or `xclip` now reports success, and wrapped lines keep their colors and links.",
      "Zsh completion loads by itself when you save it as `_tdx` in a Zsh completions folder (one listed in `$fpath`).",
    ],
    security: [
      "Only your user account can now read the version history and the recent files list. tdx also corrects the permissions of existing files.",
    ],
  },
  {
    version: "0.15.0",
    date: "2026-11-09",
    title: "Saved views and safer scripting",
    before: [
      "The install script now checks every download against a checksum list. It cannot install 0.14.0 or older, because those releases have no such list.",
    ],
    new: [
      "Save your current filters and section as a named view with `:save-view`, and open it again with `:views`. Views never change your Markdown file.",
      "Set `restore = true` under `[views]` in `config.toml` to reopen the last view when you start tdx.",
      "`tdx list` can filter with `--priority`, `--due` and `--section`, together with `--status` and `--tag`.",
      "`tdx done` and `tdx undone` set a task to a fixed state, so a script can safely run them twice.",
      "Scripts can pass `--if-revision` to stop a change when the file is no longer the version they read. Get that version with `tdx revision` or `tdx list --with-revision`.",
      "`tdx completion` prints completion scripts for Bash, Zsh and Fish.",
      "Releases come with checksums and signed build provenance, so you can check where a download was built.",
    ],
    changed: [
      "Read-only mode in the app is now called manual save: `--manual-save`, `:manual-save` and the `manual_save` setting. The old names still work.",
      "Adding, editing, moving and sorting tasks now change only the affected lines. Link definitions, tables and line endings elsewhere stay as they were.",
      "tdx shows an error when it cannot make an edit safely, for example when you rearrange tasks inside a blockquote.",
    ],
    fixed: [
      "Moving or sorting a parent task now takes its subtasks and notes along. Before, moving a parent down could delete it and its subtasks from the file.",
      "`c` now copies on Linux and Windows too, and shows an error when no clipboard tool is available. Before, copying only worked on macOS.",
      "The selected task stays visible when you switch modes or resize the terminal.",
      "Task numbers stay correct when a file contains quoted examples that look like checkboxes.",
    ],
  },
  {
    version: "0.14.0",
    date: "2026-09-05",
    title: "Sections, JSON output and Unicode input",
    before: [
      "The install script now installs to `~/.local/bin` instead of `/usr/local/bin`. If you have an older copy, run `command -v tdx` to see which one your shell starts.",
    ],
    new: [
      "Press `s` to browse the headings in your file as sections. You can focus, fold, rename and create them, and `S` shows all tasks again.",
      "`tdx list --json` prints your tasks as JSON for scripts. Filter them with `--status` and `--tag`, which also work without `--json`.",
      "`--file` opens a file with any name, including one without `.md`.",
      "Put `--` before task text that starts with a dash.",
    ],
    fixed: [
      "You can type umlauts and other non-English characters in tasks, search and commands, which tdx used to ignore. Thanks to [@abteilung](https://github.com/abteilung) for fixing this in [#16](https://github.com/niklas-heer/tdx/pull/16).",
      "Checking off a task no longer reformats the rest of the file.",
      "Tables, HTML blocks and line breaks in paragraphs survive other edits too. Before, saving could turn a table into a single line of text.",
      "If another editor changes the file while you are typing, tdx now reports the conflict when you save.",
      "Cancelling an add, edit or move no longer removes an older undo step when the undo list is full.",
      "The tag and priority menus update after edits, undo and reload.",
      "Pressing `Enter` quickly in search or the command palette uses what you just typed.",
    ],
  },
  {
    version: "0.13.1",
    date: "2026-07-16",
    title: "Updated libraries",
    changed: [
      "tdx works the same as in 0.13.0. This release updates the libraries it is built with and the way it is released.",
    ],
  },
  {
    version: "0.13.0",
    date: "2026-07-16",
    title: "Version history for your files",
    new: [
      "tdx now keeps earlier versions of your files. Run `:versions` to compare them with the current file and restore one.",
      "Thanks to [@gchiesa](https://github.com/gchiesa) for building the version history in [#11](https://github.com/niklas-heer/tdx/pull/11).",
      "tdx keeps the latest 100 versions of each file. Change that with `max_versions` under `[versioning]` in `config.toml`.",
      "When a save conflicts with a change on disk, tdx shows how the two versions differ. Open that comparison again with `:diff`.",
    ],
    fixed: [
      "tdx no longer drops your new tasks when the file changed on disk before you saved. Use `:force-save` to keep your version or `:reload` to take the one on disk.",
      "Plain web addresses, email addresses and HTML tags inside tasks now survive a save. Before, saving removed them from the file.",
    ],
  },
  {
    version: "0.12.0",
    date: "2025-12-02",
    title: "One config file and a default todo file",
    before: [
      "tdx no longer reads `config.yaml`. Move those settings to the `[defaults]` and `[recent]` sections of `~/.config/tdx/config.toml`.",
      "Move `max_visible` from `[display]` to `[defaults]`, or tdx ignores it.",
    ],
    new: [
      "`tdx last` opens the file at the top of your recent files list.",
      "Set `file` under `[defaults]` to choose which file tdx opens. A path such as `~/todos.md` gives you one central list.",
      "Tags, priorities and due dates each have their own theme colors, which you can set in custom themes.",
      "There are three new themes: `catppuccin-latte` (light), `catppuccin-frappe` and `catppuccin-macchiato`.",
    ],
  },
  {
    version: "0.11.2",
    date: "2025-12-02",
    title: "New tags show up in the tag filter",
    fixed: [
      "Tags you add while tdx is open now appear in the tag filter (`t`). Before, you had to restart tdx to see them.",
    ],
  },
  {
    version: "0.11.1",
    date: "2025-11-30",
    title: "Due dates respect your time zone",
    fixed: [
      "Overdue, today and due soon now follow your local time zone. Before, a due date could count for the wrong day.",
      "Pressing `n` in an empty file now shows the input field.",
    ],
  },
  {
    version: "0.11.0",
    date: "2025-11-29",
    title: "Due dates",
    new: [
      "Add `@due(YYYY-MM-DD)` to a task to give it a due date.",
      "Colors show how urgent a task is: red for overdue, orange for today, yellow for the next three days and dim for later.",
      "Press `D` to show only tasks that are overdue, due today, due within a week or have any due date.",
      "`:sort-due` puts the earliest due dates first.",
      "You can also filter with `:filter-due`, `:filter-overdue`, `:filter-today` and `:filter-week`.",
    ],
  },
  {
    version: "0.10.0",
    date: "2025-11-27",
    title: "Priorities and a theme picker",
    before: [
      "The tag filter moved from `f` to `t`.",
      "`:sort` is now called `:sort-done`.",
      "tdx no longer uses a `[colors]` section in `config.toml`. Put your colors in a theme file in `~/.config/tdx/themes/` instead.",
    ],
    new: [
      "Mark a task with `!p1`, `!p2`, `!p3` and so on to give it a priority. Each level has its own color.",
      "Press `p` to filter by priority, or run `:sort-priority` to put the most important tasks first within each section.",
      "`:theme` opens a theme picker that previews each theme as you move through the list. `Enter` saves your choice and `Esc` goes back.",
      "Add your own themes as `.toml` files in `~/.config/tdx/themes/`.",
    ],
    changed: [
      "tdx now fits the number of visible tasks to the height of your terminal.",
      "tdx tells you when no tasks match your filters.",
    ],
  },
  {
    version: "0.9.1",
    date: "2025-11-26",
    title: "Crash fix for checking all tasks",
    fixed: [
      "`:check-all` and `:uncheck-all` no longer crash tdx right after you add a task.",
    ],
  },
  {
    version: "0.9.0",
    date: "2025-11-26",
    title: "Nested tasks",
    new: [
      "Press `Tab` to make a task a subtask of the one above it, and `Shift+Tab` to move it back out.",
      "`n` adds a new task at the same level as the one under your cursor.",
      "You can install tdx with Nix: `nix profile install github:niklas-heer/tdx`. Thanks to [@Winston-cs](https://github.com/Winston-cs) for adding this in [#6](https://github.com/niklas-heer/tdx/pull/6).",
    ],
    changed: [
      "Deleting a parent task keeps its subtasks and moves them up one level. Before, they were deleted with it.",
    ],
    fixed: [
      "Turning `:filter-done` off after `:check-all` shows all tasks again. In longer lists, some stayed hidden.",
    ],
  },
  {
    version: "0.8.1",
    date: "2025-11-25",
    title: "Cursor fix after deleting",
    changed: [
      "Every new release now updates the Homebrew formula automatically.",
    ],
    fixed: [
      "Deleting a task while a filter is on no longer leaves the cursor on a hidden task.",
    ],
  },
  {
    version: "0.8.0",
    date: "2025-11-25",
    title: "Recent files and a global config",
    before: [
      "The `persist` setting in a file's frontmatter no longer works. Use `read-only: true` instead of `persist: false`.",
      "`n` now adds a task below the cursor. Use `N` to add one at the end of the file, as `n` did before.",
      "Long lines now wrap by default. Set `word-wrap: false` to turn that off.",
    ],
    new: [
      "Press `r` to switch to a file you opened recently. tdx puts the cursor back where it was if the file has not changed.",
      "`tdx recent` lists those files, `tdx recent 1` opens the first and `tdx recent clear` empties the list.",
      "Set defaults for all your files in `~/.config/tdx/config.yaml`. Settings in a file's frontmatter come first.",
      "Press `gg` to jump to the first task and `G` to jump to the last.",
    ],
    fixed: [
      "Links in tasks show up as clickable text again. In 0.7.0 they were cut off, and editing such a task garbled its text.",
      "Inline code now survives when you edit a task.",
      "The edit box now wraps long text.",
      "Links stay clickable when a long line wraps.",
      "Cancelling a move with `Esc` puts the cursor back where it was.",
      "tdx starts on the first task you can see when a filter hides others.",
    ],
  },
  {
    version: "0.7.0",
    date: "2025-11-24",
    title: "Tags, headings and settings per file",
    before: [
      "Session-only mode is now called read-only mode. Use `-r` or `--read-only` instead of `-s` or `--session-only`.",
      "`:read-only` replaces `:disable-persist` and `:enable-persist`.",
    ],
    new: [
      "Add tags such as `#work` to your tasks and press `f` to filter by them.",
      "Show the headings from your file between tasks with `--show-headings` or `:show-headings`.",
      "Put settings such as `filter-done`, `max-visible` and `show-headings` in YAML frontmatter at the top of a file.",
      "tdx picks up changes that other programs make to the open file. `:reload` reads it again and `:force-save` writes your version.",
      "Limit how many tasks you see with `--max-visible` or `:set-max-visible`.",
    ],
    changed: [
      "Moving a task across a heading now places it in the next section. Before, it swapped places with a task there.",
    ],
    fixed: [
      "Saving keeps headings, paragraphs and frontmatter. Versions 0.4.0 to 0.6.0 removed everything except the first heading and your tasks.",
      "Moving or deleting tasks while completed tasks are hidden now affects the task you selected.",
    ],
  },
  {
    version: "0.6.0",
    date: "2025-11-24",
    title: "Command palette and checklists",
    new: [
      "Press `:` to open the command palette. Type to search the commands and press `Tab` to complete one.",
      "Use a file as a reusable checklist with `:check-all` and `:uncheck-all`.",
      "`:filter-done` hides completed tasks, `:clear-done` deletes them and `:sort` moves them to the end.",
      "Start tdx with `-s` to try changes without saving them. Run `:save` when you want to keep them.",
      "`:wrap` wraps long lines, and `:line-numbers` shows or hides the relative line numbers.",
    ],
  },
  {
    version: "0.5.0",
    date: "2025-11-23",
    title: "Search and themes",
    new: [
      "Press `/` to search your tasks. The list narrows as you type and highlights the matching letters.",
      "Choose one of ten themes in `~/.config/tdx/config.toml`, including Tokyo Night, Dracula, Nord and Gruvbox. You can also set your own colors.",
      "Set `max_visible` to limit how many tasks you see at once. tdx shows how many more are above and below.",
      "Change the check mark and the cursor symbol with `check_symbol` and `select_marker`.",
    ],
  },
  {
    version: "0.4.2",
    date: "2025-11-22",
    title: "Faster drawing",
    changed: [
      "tdx draws your list faster: a list of 50 tasks takes about a third less time.",
    ],
  },
  {
    version: "0.4.1",
    date: "2025-11-22",
    title: "Version number only",
    changed: ["tdx is unchanged from 0.4.0 apart from the version number."],
  },
  {
    version: "0.4.0",
    date: "2025-11-22",
    title: "Paste into tasks",
    before: [
      "Saving now removes everything in the file except the first top-level heading and your tasks. Version 0.7.0 stops this.",
      "`q` no longer quits tdx. Press `Esc` instead.",
    ],
    new: [
      "Paste text while you add or edit a task with `Cmd+V` on macOS. `Ctrl+V` and `Ctrl+Y` also paste there.",
    ],
    changed: [
      "Saved files have no blank lines between tasks and end with a newline.",
    ],
  },
  {
    version: "0.3.2",
    date: "2025-11-22",
    title: "Homebrew update script",
    changed: [
      "tdx itself is unchanged. This release fixes the script that updates the Homebrew formula.",
    ],
  },
  {
    version: "0.3.1",
    date: "2025-11-22",
    title: "First downloads of the Go version",
    changed: [
      "tdx works the same as in 0.3.0. This is the first release of the Go version that you can download, because it fixes the Windows build.",
    ],
  },
  {
    version: "0.3.0",
    date: "2025-11-22",
    title: "tdx rewritten in Go",
    before: [
      "Downloads for Intel and AMD computers now end in `amd64` instead of `x64`.",
      "tdx no longer checks for new versions when it starts.",
    ],
    new: [
      "Links in tasks show only their text, and you can click them in terminals that support links.",
    ],
    changed: [
      "tdx is now written in Go instead of TypeScript. It starts faster, and the program shrinks from at least 60 MB to under 5 MB.",
    ],
  },
  {
    version: "0.2.4",
    date: "2025-11-21",
    title: "Back to a single file",
    fixed: [
      "tdx is one file again and no longer needs `yoga.wasm`, a layout file, next to it.",
    ],
  },
  {
    version: "0.2.3",
    date: "2025-11-21",
    title: "Documentation only",
    changed: ["tdx itself is unchanged. This release only updates the README."],
  },
  {
    version: "0.2.2",
    date: "2025-11-21",
    title: "Missing file added to the downloads",
    changed: ["tdx now has an MIT license."],
    fixed: [
      "Downloads are now zip files that include `yoga.wasm`, a layout file that tdx needs and earlier downloads lacked.",
    ],
  },
  {
    version: "0.2.1",
    date: "2025-11-21",
    title: "Homebrew and an install script",
    new: [
      "Install tdx with Homebrew or with a one-line install script.",
      "tdx checks for a new version once a day and tells you how to update. Set `TDX_NO_UPDATE_CHECK=1` to turn that off.",
      "`tdx --version` shows which version you have.",
    ],
  },
  {
    version: "0.2.0",
    date: "2025-11-21",
    title: "First release",
    new: [
      "Run `tdx` to manage the tasks in `todo.md`, a plain Markdown file in your current folder. Pass a path to use another file.",
      "Move with `j` and `k`, and check off a task with `Space` or `Enter`.",
      "Add a task with `n`, edit with `e`, delete with `d` and undo with `u`.",
      "Type a number first to jump further, for example `5j` for five tasks down. The list shows these distances.",
      "Press `m` to move a task and `c` to copy its text. Copying works on macOS.",
      "Use `tdx list`, `tdx add`, `tdx toggle`, `tdx edit` and `tdx delete` in scripts.",
      "Press `?` to see all keys.",
    ],
  },
];

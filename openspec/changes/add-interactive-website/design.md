## Context
The sibling Focal website already uses a static assets Worker, a generated production configuration and a private counter service. tdx follows that arrangement so both sites are operated the same way.

## Goals / Non-Goals
- Goals: a faithful, small part of tdx that works by keyboard and touch; a page that is complete when counting fails; one source for the version number.
- Non-Goals: compiling tdx to WebAssembly, changing the Go application, editing or adding tasks in the browser, replacing the GitHub Pages installer, deploying from CI.

## Decisions
- Reimplement the needed part of the TUI in `website/public/tdx.js`, a module without page access. It follows `internal/tui/update.go`, `view.go` and `render.go`. Alternative: the real program as WebAssembly, rejected because its terminal, SQLite and file layers do not run in a browser and the download would be many megabytes.
- Compare that module with a real tdx binary in tmux (`website/parity.mjs`): the same keys must give the same screen text and the same file. This check needs a local binary, so it stays outside the browser tests.
- Keys outside the demo say what they do in tdx and change nothing. `Tab` always leaves the terminal, so keyboard visitors are never trapped.
- Due dates in the sample are relative to the visitor's day, so the due-date filters always have something to show.
- Count each action at most once per page load. The request names one of `view`, `toggle`, `filter`, `undo`, `install`, `github`, `video` in its path and has no body. The Worker repeats every check, limits the rate (namespace `16122041`) and calls `COUNTERS.record(action)` on the `TdxMetrics` entrypoint.
- The counter Worker's name comes from `COUNTER_SERVICE` at deploy time and is written to an ignored file. It is never committed.

## Risks / Trade-offs
- The demo can drift from tdx. The parity check is run when the TUI's look or keys change.
- Counting can be unavailable. The page ignores every counting failure.
- The GitHub Pages address still shows the older page. It stays because the installer is served there.

## Migration Plan
Deploy the counter Worker first, then this site. To undo, roll back the `tdx` Worker to an earlier version in Cloudflare.

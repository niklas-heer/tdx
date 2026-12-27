# tdx.nheer.io

The website is a static page with a [small tdx that runs in the browser](https://tdx.nheer.io/#demo). Visitors check tasks in a terminal and watch `todo.md` change beside it. A Cloudflare Worker named `tdx` serves the page.

## Build and test

You need Node.js 22 or newer. `mise run site` builds the page in `dist/website`. It reads the version from `tdx.toml`.

The browser checks need Playwright and axe-core. Install them once, then run everything:

```sh
npm install --prefix website --no-save --package-lock=false playwright@1.63.0 axe-core@4.10.3
website/node_modules/.bin/playwright install chromium webkit
mise run test:site
```

- `unit.test.mjs` checks the demo's behavior, compares its diff with Git's, and tests the Worker and the generated configuration.
- `changelog.test.mjs` checks the changelog page and its data.
- `browser.test.cjs` gives the built files to Chromium under the live site's content security policy. It uses the demo by keyboard and by touch, checks ten widths, light and dark colors, accessibility, the copied commands and the exact requests a visit would send. It also checks the changelog: ten widths, anchors, keyboard use, accessibility, and that it works without JavaScript and sends no counts. The touch part also runs in WebKit when it can start. Add `--shots DIR` to save screenshots.

To look at the page, serve the folder, for example with `python3 -m http.server -d dist/website`. There the changelog is at `/changelog.html`; Cloudflare serves it at `/changelog`.

## The demo

`public/tdx.js` holds the demo's behavior and screens. `public/app.js` connects it to the page. The demo follows tdx's code in `internal/tui`: the same symbols, default theme, status bar and filter lists.

It offers `j`, `k`, arrows, counts such as `10j`, `gg`, `G`, Space, Enter, `t`, `p`, `D`, `u`, `?` and Esc. Other tdx keys explain what they do in tdx. The differences from tdx are:

- A tap checks a task. tdx itself has no mouse or touch input.
- Tab leaves the terminal, so keyboard visitors can reach the rest of the page. In tdx it indents a task.
- Dim text is a little lighter than tdx's, so that it stays readable at this size.

After a change to the look or keys of tdx, compare the demo with the real program. This needs tmux and takes about 30 seconds:

```sh
mise run build
node website/parity.mjs ./tdx
```

It presses the same keys in both and stops at the first screen or file that differs.

## Changelog

`changelog.mjs` lists every release, newest first. `build.mjs` turns it into the page at `/changelog`. Add an entry for each release. The build fails when the newest entry does not match the version in `tdx.toml`, when versions or dates are out of order, or when a backtick or bracket is not closed.

Text is plain, with only `` `code` `` and `[text](https://...)`. A line that starts with "Thanks to " gets no checkbox. `public/changelog.js` adds the version picker, the position marker and the copy button. The page works without it.

## Daily totals

The home page can report seven fixed actions, each at most once per page load. The changelog counts nothing.

| Action | Counted when |
| --- | --- |
| `view` | the page is visible |
| `toggle` | a task is checked or unchecked |
| `filter` | a tag, priority or due-date filter is turned on |
| `undo` | a change is undone |
| `install` | an install command is copied, or the Windows download link is clicked |
| `github` | another link to the repository is clicked |
| `video` | the YouTube link is clicked |

A request has the action's name in its path and no body. Tasks, filters, page addresses, cookies and visitor IDs are never sent. The page sends nothing for automated browsers, local previews, Do Not Track or Global Privacy Control.

Only `/_events/*` runs the Worker. It checks the request again, limits the rate and passes the name through a private service binding to the `TdxMetrics` entrypoint, which adds one to that day's total. The page works the same when counting fails.

## Deploy

1. Deploy the private counter Worker with its `TdxMetrics` entrypoint first. Its `record(action)` method takes one of the seven names and returns `true` when it has counted it.
2. Check that the GitHub release for the version in `tdx.toml` exists, because the page links to it.
3. Run `mise run test:site`.
4. Sign in to Cloudflare with Wrangler, set `COUNTER_SERVICE` to the counter Worker's name and run `mise run deploy-site`. This writes the production configuration to `website/.wrangler/production.json`, which Git ignores, and deploys it with Wrangler 4.171.0. The first deployment creates the domain `tdx.nheer.io`.
5. Run `node website/browser.test.cjs --live`. It sends no counts.

To undo a deployment, open the `tdx` Worker in Cloudflare, choose the last good version under **Deployments** and roll back.

## Assets

JetBrains Mono 2.304 is served unmodified with its [license](public/fonts/OFL.txt). `public/social.png` is a 1200 × 630 screenshot of the page with the first task checked. Take a new one when the headline or the demo changes.

## Why
People who hear about tdx can only read about it or watch a video before they install it. Niklas approved a public page at https://tdx.nheer.io/#demo (2026-12-16) where a visitor checks a task in tdx's own interface and watches the Markdown file change.

## What Changes
- Add a static website in `website/`, served by a Cloudflare Worker named `tdx` on the custom domain `tdx.nheer.io`, without a `workers.dev` address.
- Show a terminal with tdx's default look and shortcuts beside a live `todo.md`. Keyboard and touch can move, check tasks, filter by tag, priority and due date, undo and start over.
- Link the video (https://youtu.be/Z2-yN1zXzK4), installation, the GitHub repository and https://nheer.io/?v=1.
- Keep daily totals of seven fixed actions through a private counter Worker, with no visitor data and with privacy signals respected.
- Add mise tasks and a deploy guide for the website. The Go application does not change.

## Impact
- Affected specs: project-website (new)
- Affected code: `website/`, `mise.toml`, `.gitignore`, the link in `README.md`
- Needed from outside this repository: the private counter Worker with a `TdxMetrics` entrypoint. Deployment is a separate, manual step.
- Unchanged: `docs/`, which serves the installer and the older page on GitHub Pages.

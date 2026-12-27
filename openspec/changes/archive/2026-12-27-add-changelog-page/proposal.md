## Why

Release notes were spread over GitHub releases, `docs/releases/` and a growing list in the README. Someone on an older version could not see what had changed since, or whether an upgrade needed anything from them.

## What changes

- Add `/changelog` to tdx.nheer.io with every release since 0.2.0, from one data file.
- Replace the README list with a link, and turn the old GitHub Pages site into a link to tdx.nheer.io. The install script stays at its address.
- Bring the README, the release guide and the browser demo in line with tdx.

## Impact

Every release needs an entry in `website/changelog.mjs`. The website build checks it.

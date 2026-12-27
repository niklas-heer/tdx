# Releasing tdx

tdx follows [semantic versioning](https://semver.org/). A change that breaks existing files, commands, flags, exit codes, JSON fields or settings needs a new major version; the [1.0.0 notes](docs/releases/1.0.0.md) list what stays stable. GitHub shows the [latest release](https://github.com/niklas-heer/tdx/releases/latest).

## 1. Prepare the release

Make these changes in one pull request:

1. Set the new `version` in `tdx.toml`. No script increments it.
2. Write the release notes in `docs/releases/<version>.md`. The workflow publishes this file as the GitHub release text.
3. Add the release as the first entry in `website/changelog.mjs`, with its release date. The website build fails when the newest entry does not match the version in `tdx.toml`.
4. Update README.md and the website if features, keys or commands changed.
5. Run `mise run test:site`. CI does not test the website. [website/README.md](website/README.md) describes the setup.

Merge the pull request and wait for CI on `main` to pass.

To look at the release binaries first, run `mise run release-artifacts`. It needs Docker and writes them to `dist/`.

## 2. Publish

```bash
git switch main
git pull --ff-only
mise run release
```

The script stops unless the checkout is clean, on `main` and equal to `origin/main`, and the tag is new. It then runs `mise run check`, asks for confirmation and pushes the tag `v<version>`.

The tag starts [the release workflow](.github/workflows/release.yml), which:

1. runs the same portable and native checks as CI on the tagged commit,
2. checks that the tag matches `tdx.toml`,
3. builds the five binaries with Dagger,
4. adds `SHA256SUMS` and the signed build provenance in `provenance.json`,
5. creates the GitHub release with the notes from `docs/releases/`,
6. opens a pull request that updates the Homebrew formula.

If that file does not exist, the workflow generates notes from the commits through OpenRouter. That needs the `OPENROUTER_API_KEY` secret, and nobody reviews the text before it is published.

## 3. Check the release

- GitHub marks the release as the latest.
- It has five binaries, `SHA256SUMS` and `provenance.json`.
- A downloaded binary reports the new version with `tdx --version`.
- `gh attestation verify <binary> --repo niklas-heer/tdx` succeeds.
- The [install command](README.md#quick-install-script) installs the new version. It uses the latest release unless `TDX_VERSION` is set.

## 4. Update Homebrew and Arch Linux

The workflow opens a pull request from `update/tdx-<version>` in [niklas-heer/homebrew-tap](https://github.com/niklas-heer/homebrew-tap/pulls). Compare its version and four checksums with `SHA256SUMS`, then merge it. Homebrew users get the release only after the merge.

If only the Homebrew job failed, re-run that job. It updates the same branch and reuses an open pull request. Do not re-run the job that created the GitHub release.

To update the formula by hand, run this with a checkout of the tap, then open a pull request there:

```bash
TAP_REPO=/path/to/homebrew-tap mise run update-homebrew -- <version>
```

The Arch Linux package updates on its own schedule: an hourly workflow in [niklas-heer/arch-repo](https://github.com/niklas-heer/arch-repo/pulls) opens a pull request there. Merge that one too.

## 5. Deploy the website

Deploy [tdx.nheer.io](https://tdx.nheer.io/) after the GitHub release exists, because the site shows the new version and links to it. The site is a Cloudflare Worker, and no workflow deploys it. From the released commit, with Wrangler signed in to Cloudflare, run:

```bash
COUNTER_SERVICE=<counter Worker name> mise run deploy-site
node website/browser.test.cjs --live
```

[website/README.md](website/README.md#deploy) explains the counter Worker and how to roll back.

## GitHub Pages

GitHub Pages must keep serving the `docs/` folder of `main` at `https://niklas-heer.github.io/tdx/`. The published install command downloads `docs/install.sh` from there. Every merge to `main` that changes `docs/` updates it.

- Keep `docs/install.sh` byte-identical to `scripts/install.sh`. After a change, run `cp scripts/install.sh docs/install.sh`.
- `docs/index.html` only sends visitors to tdx.nheer.io.

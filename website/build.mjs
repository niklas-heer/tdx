// Build the static site in dist/website from website/ and tdx.toml.
import { cpSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { page } from "./changelog-page.mjs";
import releases from "./changelog.mjs";

const at = (path) => fileURLToPath(new URL(path, import.meta.url));
const version = /^version = "([\d.]+)"$/m.exec(readFileSync(at("../tdx.toml"), "utf8"))?.[1];
if (!version) throw Error("tdx.toml has no version");
const read = (name) => readFileSync(at(`public/${name}`), "utf8");
// Both pages are rendered before the old build is removed.
const pages = {
  "index.html": read("index.html").replaceAll("{{version}}", version),
  "changelog.html": page(read("changelog.html"), releases, version), // Cloudflare serves it at /changelog.
};
const out = at("../dist/website");
rmSync(out, { recursive: true, force: true });
cpSync(at("public"), out, { recursive: true });
for (const [name, html] of Object.entries(pages)) writeFileSync(`${out}/${name}`, html);
console.log(`Built the website for tdx ${version} in dist/website with ${releases.length} releases`);

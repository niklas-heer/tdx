// Build the static site in dist/website from website/ and tdx.toml.
import { cpSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

const at = (path) => fileURLToPath(new URL(path, import.meta.url));
const version = /^version = "([\d.]+)"$/m.exec(readFileSync(at("../tdx.toml"), "utf8"))?.[1];
if (!version) throw Error("tdx.toml has no version");
const out = at("../dist/website");
rmSync(out, { recursive: true, force: true });
cpSync(at("public"), out, { recursive: true });
for (const page of ["index.html"])
  writeFileSync(`${out}/${page}`, readFileSync(`${out}/${page}`, "utf8").replaceAll("{{version}}", version));
console.log(`Built the website for tdx ${version} in dist/website`);

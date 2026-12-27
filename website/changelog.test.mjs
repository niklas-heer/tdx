import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { check, inline, page } from "./changelog-page.mjs";
import releases from "./changelog.mjs";

const at = (path) => fileURLToPath(new URL(path, import.meta.url));
const template = readFileSync(at("public/changelog.html"), "utf8");
const version = /^version = "(.+)"$/m.exec(readFileSync(at("../tdx.toml"), "utf8"))[1];
const entry = (version, date, more = {}) => ({ version, date, title: "A title", fixed: ["A fix."], ...more });
const two = [entry("0.10.0", "2026-02-02"), entry("0.9.1", "2026-02-02")];

test("text is escaped, and code and links become HTML", () => {
  assert.equal(inline(`<b> & "it's"`), "&lt;b&gt; &amp; &quot;it&#39;s&quot;");
  assert.equal(inline("Run `a <b> [x](https://c.d)` now"), "Run <code>a &lt;b&gt; [x](https://c.d)</code> now");
  assert.equal(
    inline('See [the `x` & "y"](https://example.com/?a=1&b=2).'),
    'See <a href="https://example.com/?a=1&amp;b=2">the <code>x</code> &amp; &quot;y&quot;</a>.',
  );
  // Replacement patterns in the text stay text.
  assert.match(page(template, [entry("1.0.0", "2026-01-01", { title: "$& $1 {{index}}" })], "1.0.0"), /\$&amp; \$1 \{\{index\}\}/);
});

test("unclosed markup and links that are not https fail", () => {
  for (const text of ["an `open code", "a [link", "a link]", "[a](http://b.c)", "[a](javascript:alert(1))", "[a] (https://b.c)", "``"])
    assert.throws(() => inline(text), /unbalanced/, text);
});

test("the list must be complete, in order and up to date", () => {
  check(two, "0.10.0");
  const fails = (list, message, version = "0.10.0") => assert.throws(() => check(list, version), message);
  fails(two, /starts with 0\.10\.0, but tdx\.toml has 0\.11\.0\. Add the entry for 0\.11\.0/, "0.11.0");
  fails([], /no releases/);
  fails([two[1], two[0]], /0\.10\.0: it must be older than the entry above it, 0\.9\.1/, "0.9.1");
  fails([two[0], two[0]], /must be older/);
  fails([two[0], entry("0.9.1", "2026-02-03")], /0\.9\.1: 2026-02-03 is later than 0\.10\.0/);
  fails([entry("0.10.0", "2026-02-30")], /not a date/);
  fails([entry("0.10", "2026-02-02")], /must look like/);
  fails([entry("0.10.0", "2026-02-02", { title: " " })], /empty/);
  fails([entry("0.10.0", "2026-02-02", { fixed: undefined })], /"fixed" must be a list/);
  fails([{ version: "0.10.0", date: "2026-02-02", title: "A title" }], /no changes/);
  fails([entry("0.10.0", "2026-02-02", { fixes: ["x"] })], /unknown field "fixes"/);
  fails([entry("0.10.0", "2026-02-02", { new: ["An `open line"] })], /0\.10\.0: unbalanced ` in "An `open line"/);
});

test("the page has every release once, newest first", () => {
  const html = page(template, releases, version);
  const ids = [...html.matchAll(/<article [^>]*id="v([^"]+)"/g)].map((m) => m[1]);
  assert.deepEqual(ids, releases.map((release) => release.version));
  for (const { version, date } of releases) {
    assert.equal(html.split(`<li><a href="#v${version}">`).length, 2, `${version} is in the version list`);
    assert.equal(html.split(`<option>${version}</option>`).length, 2);
    assert.ok(html.includes(`<time datetime="${date}">`));
    const link = version === "0.3.0" ? "compare/v0.2.4...v0.3.0" : `releases/tag/v${version}`;
    assert.equal(html.split(`href="https://github.com/niklas-heer/tdx/${link}"`).length, 2);
  }
  assert.equal(html.split('<div class="before term">').length - 1, releases.filter((release) => release.before).length);
  assert.doesNotMatch(html, /\{\{|undefined|<script(?! src="\/)|<style| style=| on\w+=|app\.js|data-count/);
});

test("every released version has an entry", (t) => {
  let tags;
  try {
    tags = execFileSync("git", ["tag", "--list", "v*"], { cwd: at(".."), encoding: "utf8" });
  } catch {
    return t.skip("Git is not available");
  }
  const listed = new Set(releases.map((release) => "v" + release.version));
  const missing = tags.split("\n").filter((tag) => /^v\d+\.\d+\.\d+$/.test(tag) && !listed.has(tag));
  assert.deepEqual(missing, []);
});

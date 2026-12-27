// Run after 'mise run site'. Pass --live to check the deployed site, or
// --shots DIR to save screenshots of the local one.
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { chromium, webkit } = require("playwright");

const origin = "https://tdx.nheer.io";
const root = path.join(__dirname, "../dist/website");
const live = process.argv.includes("--live");
const shots = process.argv.includes("--shots") ? process.argv[process.argv.indexOf("--shots") + 1] : null;
const types = {
  ".html": "text/html",
  ".css": "text/css",
  ".js": "text/javascript",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".woff2": "font/woff2",
};

async function open(browser, options = {}, address = "/") {
  const context = await browser.newContext({ reducedMotion: "reduce", ...options });
  const page = await context.newPage();
  page.errors = [];
  page.on("pageerror", (e) => page.errors.push(e.message));
  page.on("console", (m) => m.type() === "error" && page.errors.push(m.text()));
  page.on("request", (r) => {
    const url = new URL(r.url());
    assert.equal(url.origin, origin);
    assert.ok(!url.pathname.startsWith("/_events/"), "Browser tests must never send live counts");
  });
  if (!live) {
    const policy = fs.readFileSync(path.join(root, "_headers"), "utf8").match(/Content-Security-Policy: (.*)/)[1];
    await page.route(origin + "/**", (route) => {
      const name = new URL(route.request().url()).pathname;
      // Cloudflare serves changelog.html at /changelog.
      const file = path.join(root, { "/": "index.html", "/changelog": "changelog.html" }[name] ?? name);
      return route.fulfill({
        body: fs.readFileSync(file),
        headers: { "content-type": types[path.extname(file)], "content-security-policy": policy },
      });
    });
  }
  if (options.before) await page.addInitScript(options.before, options.argument);
  const response = await page.goto(origin + address);
  assert.equal(response.status(), 200);
  await page.evaluate(() => document.fonts.ready);
  return page;
}
async function close(page) {
  assert.deepEqual(page.errors, []);
  await page.context().close();
}
const file = (page) => page.locator("#file .row").allTextContents();
const list = (page) => page.locator("#screen [data-task]").allTextContents();
const say = (page) => page.innerText("#say");
// Playwright's screenshots in WebKit add a style that the page's policy refuses.
const shot = async (page, name, options) =>
  shots && !name.startsWith("safari") && page.screenshot({ path: path.join(shots, name + ".png"), ...options });

async function keyboard(browser) {
  const page = await open(browser, { viewport: { width: 1440, height: 900 } }, "/#demo");
  await page.waitForFunction(() => document.activeElement.id === "terminal");
  assert.equal(await page.evaluate(() => scrollY), 0);
  await shot(page, "desktop-1");
  const before = await file(page);
  await page.keyboard.press("j");
  assert.match(await page.locator("#announce").textContent(), /^Rotate keys, open, 2 of 8$/);
  await page.keyboard.press("Space");
  const after = await file(page);
  assert.deepEqual(
    after.filter((line, i) => line !== before[i]),
    [before[4].replace("[ ]", "[x]")],
  );
  assert.equal(await page.evaluate(() => scrollY), 0, "Space does not scroll the page");
  assert.match(await say(page), /^Saved\. Line 5, “Rotate keys”, has its x\.$/);
  assert.equal(await page.innerText("#box"), "[✓]");
  assert.deepEqual(await page.locator("#diff .red, #diff .green").allTextContents(), ["-" + before[4], "+" + after[4]]);
  await shot(page, "desktop-2");

  await page.keyboard.press("t");
  await page.keyboard.press("j");
  assert.equal(await page.locator("#announce").textContent(), "#release");
  await shot(page, "desktop-3");
  await page.keyboard.press("Enter");
  assert.equal((await list(page)).length, 2);
  assert.match(await page.innerText("#screen"), /🏷 {2}#release/u);
  assert.match(await say(page), /^Showing 2 of 8 tasks/);
  assert.deepEqual(await file(page), after, "A filter leaves the file alone");
  for (const key of ["t", "c", "Escape"]) await page.keyboard.press(key);
  assert.equal((await list(page)).length, 8);
  await page.keyboard.press("u");
  assert.deepEqual(await file(page), before);

  await page.keyboard.press("n");
  assert.match(await say(page), /^In tdx, n adds a task/);
  await page.keyboard.press("?");
  assert.match(await page.innerText("#screen"), /NAVIGATION/);
  assert.match(await page.locator("#announce").textContent(), /^Help is open\. j and k move, space checks .* Press Escape to close help\.$/);
  await page.keyboard.press("Escape");
  // Leaving tdx and the terminal.
  await page.keyboard.press("Escape");
  assert.match(await say(page), /^You left tdx/);
  await page.keyboard.press("Enter");
  assert.equal((await list(page)).length, 8);
  await page.keyboard.press("Tab");
  assert.equal(await page.evaluate(() => document.activeElement.dataset.key), "k");
  // A focused button keeps working from the keyboard, also when it is replaced.
  await page.focus('[data-key="space"]');
  await page.keyboard.press("Enter");
  assert.equal(await page.evaluate(() => document.activeElement.dataset.key), "space");
  assert.notDeepEqual(await file(page), before);
  await page.focus('[data-key="t"]');
  await page.keyboard.press("Enter");
  assert.equal(await page.evaluate(() => document.activeElement.id), "terminal");
  await page.keyboard.press("Escape");
  await page.click("#reset");
  assert.deepEqual(await file(page), before);
  await page.click("#big");
  assert.match(await say(page), /“Fix login loop”, has its x/);
  // Space held down checks the box once.
  for (let n = 0; n < 3; n++) await page.keyboard.down("Space");
  await page.keyboard.up("Space");
  assert.match(await say(page), /is open again/);
  await close(page);
}

async function touch(browser, name, options) {
  const page = await open(browser, { hasTouch: true, ...options }, "/#demo");
  const before = await file(page);
  const height = page.viewportSize().height;
  const reach = await page.locator(".keys").boundingBox();
  assert.ok(reach.y >= 0 && reach.y + reach.height <= height, "File, terminal and keys fit on the screen");
  await page.locator('[data-task="4"]').tap();
  assert.match(await say(page), /“New screenshots”, has its x/);
  await page.locator('[data-key="p"]').tap();
  await shot(page, name + "-1");
  await page.locator('[data-option="0"]').tap();
  assert.equal((await list(page)).length, 2);
  await page.locator('[data-key="p"]').tap();
  await page.locator('[data-key="c"]').tap();
  await page.locator('[data-key="esc"]').tap();
  await page.locator('[data-key="D"]').tap();
  await page.locator('[data-key="j"]').tap();
  await page.locator('[data-key="space"]').tap();
  assert.equal((await list(page)).length, 1);
  await page.locator('[data-key="u"]').tap();
  assert.deepEqual(await file(page), before);
  await page.locator("#reset").tap();
  assert.equal((await list(page)).length, 8);
  for (const button of await page.locator("button:visible").all())
    assert.ok((await button.boundingBox()).height >= 40, "Touch targets are large enough");
  await shot(page, name + "-2", { fullPage: true });
  await close(page);
}

async function layout(browser) {
  const page = await open(browser, { permissions: ["clipboard-read", "clipboard-write"] });
  for (const width of [320, 360, 390, 640, 768, 960, 1024, 1280, 1440, 1920]) {
    await page.setViewportSize({ width, height: 900 });
    await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))));
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), width);
    for (const key of ["t", "Escape", "p", "Escape", "D", "Escape", "?", "Escape"]) {
      await page.press("#terminal", key);
      assert.deepEqual(
        await page.evaluate(() => {
          const right = document.getElementById("screen").getBoundingClientRect().right + 2;
          return [...document.querySelectorAll("#screen .row > :last-child, #over .row > :last-child")]
            .filter((e) => e.getBoundingClientRect().right > right)
            .map((e) => e.parentElement.textContent);
        }),
        [],
        `Every terminal row ends in the terminal at ${width} after ${key}`,
      );
    }
    assert.deepEqual(
      await page.evaluate(() =>
        [...document.querySelectorAll("h1, h2, p, table, .command, .keys, header, header nav, .poster")]
          .filter((e) => !e.matches(".sr") && e.scrollWidth > e.clientWidth + 1)
          .map((e) => e.className || e.textContent),
      ),
      [],
      "Nothing is cut off at " + width,
    );
  }
  await page.setViewportSize({ width: 1280, height: 720 });
  const keys = await page.locator(".keys").boundingBox();
  assert.ok(keys.y + keys.height <= 720, "The whole demo fits on a laptop");

  for (const button of await page.locator("[data-copy]").all()) {
    await button.click();
    const command = await button.locator("xpath=preceding-sibling::pre").textContent();
    assert.equal(await page.evaluate(() => navigator.clipboard.readText()), command);
  }
  const links = await page.locator("a").evaluateAll((all) => all.map((a) => a.href));
  for (const link of ["https://nheer.io/?v=1", "https://youtu.be/Z2-yN1zXzK4", "https://github.com/niklas-heer/tdx"])
    assert.ok(links.includes(link), link);
  assert.ok(links.some((link) => /\/changelog#v\d+\.\d+\.\d+$/.test(link)));
  assert.ok(links.includes(origin + "/changelog"));
  assert.equal(await page.locator("link[rel=canonical]").getAttribute("href"), origin + "/");
  await close(page);
}

async function accessibility(browser) {
  const axe = fs.readFileSync(require.resolve("axe-core/axe.min.js"), "utf8");
  for (const colorScheme of ["light", "dark"])
    for (const width of [390, 1440]) {
      const page = await open(browser, { colorScheme, viewport: { width, height: 900 } });
      await page.evaluate(axe);
      for (const keys of [[], ["Space"], ["p"], ["?"]]) {
        for (const key of keys) await page.press("#terminal", key);
        const { violations } = await page.evaluate(() => window.axe.run());
        assert.deepEqual(
          violations.flatMap((v) => v.nodes.map((n) => `${colorScheme} ${v.id}: ${n.target} ${n.failureSummary}`)),
          [],
        );
        if (keys.includes("p")) await page.press("#terminal", "Escape");
      }
      await close(page);
    }
}

// The changelog. The request check in open() also proves that it sends no counts.
async function changelog(browser) {
  const page = await open(browser, { permissions: ["clipboard-read", "clipboard-write"] }, "/changelog");
  const versions = await page.locator(".release").evaluateAll((all) => all.map((e) => e.id.slice(1)));
  const newest = versions[0];
  assert.deepEqual(
    await page.locator("#list a").evaluateAll((all) => all.map((a) => a.hash)),
    versions.map((version) => "#v" + version),
  );
  assert.equal(await page.locator("link[rel=canonical]").getAttribute("href"), origin + "/changelog");
  assert.equal(await page.locator('script[src="/app.js"], [data-count]').count(), 0);
  assert.equal(await page.locator('a[href="https://github.com/niklas-heer/tdx/releases.atom"]').count(), 1);
  const anchors = await page.locator('a[href^="#"]').evaluateAll((all) => all.map((a) => a.hash.slice(1)));
  for (const id of new Set(anchors)) assert.equal(await page.locator(`[id="${id}"]`).count(), 1, "#" + id);

  for (const width of [320, 360, 390, 640, 768, 960, 1024, 1200, 1280, 1440, 1920]) {
    await page.setViewportSize({ width, height: 900 });
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), width);
    assert.deepEqual(
      await page.evaluate(() =>
        [...document.querySelectorAll("h1, h2, h3, p, li, pre, .command, header, header nav")]
          .filter((e) => !e.matches(".sr") && e.scrollWidth > e.clientWidth + 1)
          .map((e) => e.className || e.textContent),
      ),
      [],
      "Nothing is cut off at " + width,
    );
    // A jump puts the version at the top, with nothing over it.
    for (const version of [newest, "0.15.0", "0.12.0", "0.7.0"]) {
      await page.evaluate((hash) => (location.hash = hash), "v" + version);
      const { y, seen } = await page.evaluate((id) => {
        const heading = document.getElementById(id).querySelector("h2");
        const { left, top } = heading.querySelector(".number").getBoundingClientRect();
        return { y: top, seen: heading.contains(document.elementFromPoint(left + 20, top + 10)) };
      }, "v" + version);
      assert.ok(y >= 0 && y < 260 && seen, `v${version} is in view at ${width}: ${y}`);
    }
  }

  // The version list by keyboard, with the arrow following the page.
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.locator('#list a[href="#v0.12.0"]').focus();
  assert.notEqual(await page.evaluate(() => getComputedStyle(document.activeElement).outlineStyle), "none");
  await page.keyboard.press("Enter");
  assert.equal(new URL(page.url()).hash, "#v0.12.0");
  await page.waitForFunction(() => document.querySelector("#list [aria-current]").hash === "#v0.12.0");
  const marked = (version) =>
    page.waitForFunction((hash) => document.querySelector("#list [aria-current]").hash === hash, "#v" + version);
  await page.goBack(); // To the last jump above.
  await marked("0.7.0");
  await page.goForward();
  await marked("0.12.0");
  // A lower window must not leave the arrow outside the list.
  await page.click('#list a[href="#v0.4.0"]');
  await marked("0.4.0");
  await page.setViewportSize({ width: 1440, height: 500 });
  await page.waitForFunction(() => {
    const [row, box] = ["#list [aria-current]", "#list"].map((q) => document.querySelector(q).getBoundingClientRect());
    return row.top >= box.top && row.bottom <= box.bottom;
  }, null, { timeout: 5000 });
  await marked("0.4.0");
  await page.setViewportSize({ width: 1440, height: 900 });
  // Short releases, and those too near the end to reach the top.
  for (const version of ["0.15.3", "0.9.1", "0.2.1", "0.2.0", "0.12.0"]) {
    await page.click(`#list a[href="#v${version}"]`);
    await marked(version);
  }
  const rows = await page.locator("#list a").evaluateAll((all) => all.map((a) => a.getBoundingClientRect().height));
  assert.ok(Math.min(...rows) >= 24, "Versions are easy to hit");
  await page.keyboard.press("Tab"); // The browser goes on from the version it jumped to.
  assert.equal(await page.evaluate(() => document.activeElement.closest(".release")?.id), "v0.12.0");

  // Newer versions become open boxes, and the notes to read are linked.
  const answer = page.locator("#answer");
  await page.selectOption("#have", "0.13.0");
  assert.equal(await page.locator("#list .open").count(), versions.indexOf("0.13.0"));
  assert.match(await answer.innerText(), new RegExp(`^${versions.indexOf("0.13.0")} newer versions\\. Before you upgrade, read `));
  const notes = await page.evaluate(() =>
    [...document.querySelectorAll(".release.open")].filter((e) => e.querySelector(".before")).map((e) => "#" + e.id),
  );
  assert.deepEqual(await answer.locator("a").evaluateAll((all) => all.map((a) => a.hash)), notes);
  assert.equal(await page.locator("#list .state").count(), versions.indexOf("0.13.0") + 1);
  assert.match(await page.locator('#list a[href="#v0.13.0"]').textContent(), /\(your version\)$/);
  // The choice still counts after a visit to another page.
  await page.goto(origin + "/404.html");
  await page.goBack();
  await page.waitForFunction(
    () => document.querySelector("#have").value === "0.13.0" && document.querySelector("#answer").textContent,
  );
  assert.equal(await page.locator("#v0\\.13\\.0 .have").innerText(), "You have this version");
  await page.selectOption("#have", versions.at(-1));
  assert.match(await answer.innerText(), new RegExp(`^${versions.length - 1} newer versions`));
  await page.selectOption("#have", versions[1]);
  assert.match(await answer.innerText(), /^1 newer version\. /);
  await page.selectOption("#have", newest);
  assert.equal(await answer.innerText(), "You have the latest version.");
  await page.selectOption("#have", "");
  assert.equal(await answer.innerText(), "");
  assert.equal(await page.locator(".open, .have").count(), 0);

  // The skip link goes past the header.
  await page.focus(".skip");
  await page.keyboard.press("Enter");
  await page.keyboard.press("Tab");
  assert.equal(await page.evaluate(() => Boolean(document.activeElement.closest("header"))), false);

  await page.click("#copy");
  assert.equal(
    await page.evaluate(() => navigator.clipboard.readText()),
    "brew update\nbrew upgrade niklas-heer/tap/tdx",
  );
  await close(page);

  const axe = fs.readFileSync(require.resolve("axe-core/axe.min.js"), "utf8");
  for (const colorScheme of ["light", "dark"])
    for (const width of [390, 768, 1440]) {
      const page = await open(browser, { colorScheme, viewport: { width, height: 900 } }, "/changelog");
      await page.evaluate(axe);
      for (const version of ["", "0.9.0"]) {
        await page.selectOption("#have", version);
        const { violations } = await page.evaluate(() => window.axe.run());
        assert.deepEqual(
          violations.flatMap((v) => v.nodes.map((n) => `${colorScheme} ${v.id}: ${n.target} ${n.failureSummary}`)),
          [],
        );
      }
      await page.selectOption("#have", "");
      await shot(page, `changelog-${width}-${colorScheme}`);
      await page.evaluate(() => (location.hash = "v0.12.0"));
      await shot(page, `changelog-${width}-${colorScheme}-middle`);
      await close(page);
    }

  // Without JavaScript nothing is missing, and no control is left without a use.
  const plain = await (await browser.newContext({ javaScriptEnabled: false, reducedMotion: "reduce" })).newPage();
  const html = live
    ? await (await plain.request.get(origin + "/changelog")).text()
    : fs.readFileSync(path.join(root, "changelog.html"), "utf8");
  await plain.route(origin + "/**", (route) => {
    const name = new URL(route.request().url()).pathname;
    if (name === "/changelog") return route.fulfill({ body: html, contentType: "text/html" });
    if (live) return route.continue();
    return route.fulfill({ body: fs.readFileSync(path.join(root, name)), contentType: types[path.extname(name)] });
  });
  await plain.goto(origin + "/changelog#v0.12.0");
  assert.equal(await plain.locator(".release:visible").count(), versions.length);
  assert.equal(await plain.locator("#list a:visible").count(), versions.length);
  assert.ok(await plain.locator("#hint").isVisible());
  assert.equal(await plain.locator("button:visible, select:visible").count(), 0);
  assert.ok(await plain.locator("#v0\\.12\\.0").evaluate((e) => Math.abs(e.getBoundingClientRect().top) < 2));
  await plain.context().close();
}

// Emulate a visible visit offline. Every request fails, so this also checks
// the demo during a counter outage and exactly what would leave the page.
async function counters(browser) {
  for (const mode of ["normal", "dnt", "gpc", "automated"]) {
    const page = await open(browser, {
      argument: mode,
      before: (mode) => {
        Object.defineProperties(navigator, {
          webdriver: { value: mode === "automated" },
          doNotTrack: { value: mode === "dnt" ? "1" : null },
          globalPrivacyControl: { value: mode === "gpc" },
        });
        window.events = [];
        window.fetch = async (path, init) => {
          window.events.push([path, init]);
          throw Error("offline");
        };
        navigator.clipboard.writeText = async () => {
          throw Error("blocked");
        };
        document.addEventListener("click", (e) => {
          if (e.target.closest('a[href^="https:"]')) e.preventDefault();
        });
      },
    });
    const names = () => page.evaluate(() => window.events.map(([path]) => path));
    const sent = (list) => (mode === "normal" ? list.map((name) => "/_events/" + name) : []);
    // Looking around, an empty undo and an unchanged filter are not counted.
    for (const key of ["j", "u", "t", "Escape", "p", "c", "Escape", "?", "Escape", "n"]) await page.press("#terminal", key);
    assert.deepEqual(await names(), sent(["view"]));
    for (let n = 0; n < 2; n++)
      for (const key of ["Space", "t", "Space", "u"]) await page.press("#terminal", key);
    for (const button of await page.locator("[data-copy]").all()) await button.click();
    assert.equal(
      await page.evaluate(() => getSelection().toString()),
      "curl -fsSL https://niklas-heer.github.io/tdx/install.sh | bash",
    );
    for (const kind of ["install", "github", "video"])
      for (const link of await page.locator(`[data-count="${kind}"]`).all()) await link.click();
    const all = ["view", "toggle", "filter", "undo", "install", "github", "video"];
    assert.deepEqual(await names(), sent(all));
    for (const [, init] of await page.evaluate(() => window.events))
      assert.deepEqual(init, {
        method: "POST",
        headers: { "X-Site-Event": "1" },
        credentials: "omit",
        referrerPolicy: "no-referrer",
        redirect: "error",
        keepalive: true,
      });
    await close(page);
  }
}

(async () => {
  if (shots) fs.mkdirSync(shots, { recursive: true });
  // Without this, Linux rounds the font's width up, and the terminal rows wrap earlier.
  const browser = await chromium.launch({ args: ["--font-render-hinting=none"] });
  try {
    await keyboard(browser);
    await touch(browser, "phone", { viewport: { width: 390, height: 740 }, isMobile: true });
    await layout(browser);
    await accessibility(browser);
    await changelog(browser);
    // Only the local tests emulate visitors with counting enabled.
    if (live) {
      const page = await open(browser);
      assert.equal((await page.request.get(origin + "/missing-check/")).status(), 404);
      await close(page);
    } else await counters(browser);
  } finally {
    await browser.close();
  }
  // Safari's engine, when Playwright has it and the system can start it.
  const safari = await webkit.launch().catch(() => null);
  if (safari)
    try {
      await touch(safari, "safari", { viewport: { width: 390, height: 740 }, isMobile: true });
    } finally {
      await safari.close();
    }
  else console.log("Skipped WebKit: it is not installed or cannot start here.");
  console.log("Keyboard, touch, layout, accessibility and changelog passed", live ? origin : "locally");
  console.log(live ? "Live 404 passed. No counts sent." : "Counter checks passed.");
})().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});

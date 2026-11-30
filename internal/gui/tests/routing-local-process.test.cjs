// #8119: local programs that use the same HTTP library have separate Routing
// nodes named by the process behind each connection. The library remains the
// agent name and the process is the node's small line, so a Go-http-client,
// python-httpx or node caller can finally be told apart. The API is faked.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(__dirname, "../assets");

function fixture() {
  const now = Date.now(), at = (s) => new Date(now - s * 1000).toISOString();
  const seat = { id: "ds", provider: "deepseek", name: "DeepSeek", who: "key", kind: "key", model: "deepseek-v4" };
  const req = (id, process) => ({
    id,
    seq: id,
    time: at(5 - id),
    agent: "go-http-client",
    ...(process ? { process } : {}),
    model: "deepseek-v4",
    provider: "deepseek",
    order: [seat],
    tries: [{ id: seat.id, model: "deepseek-v4", start: at(4), done: false }],
    done: false,
    status: 0,
  });
  return [req(1, "gallop.exe"), req(2, "mailer.exe"), req(3, "")];
}

function serve(lang) {
  return async (route) => {
    const url = new URL(route.request().url());
    const json = (data) => route.fulfill({ json: data });
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:"${lang}",theme:"light",web:true};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return json({ agents: [{ id: "go-http-client", name: "Go-http-client", fields: [] }], profiles: [], settings: { lang, theme: "light" } });
    if (url.pathname === "/api/gateway/trace") {
      if (url.searchParams.has("wait") || Number(url.searchParams.get("after"))) return new Promise(() => {});
      return json({ mine: true, now: new Date().toISOString(), seq: 3, totals: { requests: 3, rerouted: 0, errors: 0 }, routes: fixture() });
    }
    if (url.pathname === "/api/gateway/history") return json({ cut: false, days: [], routes: [] });
    if (url.pathname === "/api/caller-keys") return json({ keys: [], accountNames: {} });
    if (url.pathname === "/api/groups") return json({ groups: [] });
    if (url.pathname === "/api/providers") return json({ providers: [], gateway: { running: true, window: true } });
    if (url.pathname === "/api/usage/quotas") return json([]);
    if (url.pathname.startsWith("/api/window/")) return route.fulfill({ status: 204 });
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    return route.fulfill({ body: await fs.readFile(file), contentType });
  };
}

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const width of [1100, 420]) {
    test(`${engine} ${width}: local library callers are drawn by process`, async (t) => {
      const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
      t.after(() => browser.close());
      const errors = [];
      const page = await browser.newPage({ viewport: { width, height: 900 }, reducedMotion: "reduce" });
      page.setDefaultTimeout(5000);
      page.setDefaultNavigationTimeout(60000);
      page.on("pageerror", (e) => errors.push(e.message));
      await page.route("**/*", serve("en"));
      await page.goto("http://magpie.test/?view=routing");
      await page.waitForFunction(() => document.querySelectorAll(".rt-src").length === 3);
      const nodes = await page.locator(".rt-src").evaluateAll((es) => es.map((e) => ({
        name: e.querySelector("b").textContent,
        sub: e.querySelector("small").textContent,
        title: e.title,
        hue: e.style.getPropertyValue("--agent").trim(),
      })));
      assert.deepEqual(nodes.map((n) => n.name), ["Go-http-client", "Go-http-client", "Go-http-client"], JSON.stringify(nodes));
      assert.deepEqual(nodes.map((n) => n.sub).sort(), ["deepseek-v4", "gallop.exe", "mailer.exe"], JSON.stringify(nodes));
      const of = (sub) => nodes.find((n) => n.sub === sub);
      assert.match(of("gallop.exe").title, /^Go-http-client · gallop\.exe\ndeepseek-v4/);
      assert.match(of("mailer.exe").title, /^Go-http-client · mailer\.exe\ndeepseek-v4/);
      assert.equal(new Set(nodes.map((n) => n.hue)).size, 3, "each local process its own colour: " + nodes.map((n) => n.hue));
      await page.locator(".rt-req").nth(2).waitFor();
      const rows = await page.locator(".rt-req").evaluateAll((es) => es.map((e) => e.title));
      assert(rows.some((s) => /Go-http-client · gallop\.exe · deepseek-v4 →/m.test(s)), JSON.stringify(rows));
      assert(rows.some((s) => /Go-http-client · mailer\.exe · deepseek-v4 →/m.test(s)), JSON.stringify(rows));
      const fit = await page.evaluate(() => ({ client: document.documentElement.clientWidth, scroll: document.documentElement.scrollWidth }));
      assert(fit.scroll <= fit.client + 1, `the page overflows at ${width}: ${JSON.stringify(fit)}`);
      assert.deepEqual(errors, []);
    });
  }

  test(`${engine}: the tray panel keeps local processes apart`, async (t) => {
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
    t.after(() => browser.close());
    const ctx = await browser.newContext({ viewport: { width: 360, height: 560 }, reducedMotion: "no-preference" });
    await ctx.addInitScript(() => { try { localStorage.setItem("magpie.panelTab", "routing"); } catch {} });
    const page = await ctx.newPage();
    const errors = [];
    page.on("pageerror", (e) => errors.push(e.message));
    page.setDefaultTimeout(5000);
    page.setDefaultNavigationTimeout(60000);
    await page.route("**/*", serve("en"));
    await page.goto("http://magpie.test/?mode=panel");
    await page.locator("#panelRouting .pr-req").nth(2).waitFor();
    const who = await page.locator("#panelRouting .pr-who").allTextContents();
    assert.deepEqual(who.slice().sort(), ["Go-http-client", "Go-http-client · gallop.exe", "Go-http-client · mailer.exe"], JSON.stringify(who));
    await page.waitForFunction(() => document.querySelectorAll("#panelRouting .ps-ag").length === 3);
    const on = await page.locator("#panelRouting .ps-ag .ps-name").evaluateAll((es) => es.map((e) => e.querySelector("small")?.textContent || ""));
    assert.deepEqual(on.slice().sort(), ["", "gallop.exe", "mailer.exe"], JSON.stringify(on));
    assert.deepEqual(errors, []);
  });
}

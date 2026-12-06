const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(process.env.MAGPIE_ASSETS || path.join(__dirname, "../assets"));
const card = { id: "g00000000001", title: "Previous result", author: "Someone", members: ["a/x"], routing: "order", rules: 0, version: 1, here: 1 };

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const lang of (process.env.LANGS || "en,zh,zh-TW,ja,de").split(",")) {
    test(`${engine} ${lang}: a failed new gallery search replaces terminal results with its error`, async (t) => {
      const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
      const page = await (await browser.newContext({ viewport: { width: 1024, height: 720 }, reducedMotion: "reduce" })).newPage();
      t.after(() => browser.close());
      page.setDefaultTimeout(10000);
      const errors = [];
      page.on("pageerror", (e) => { if (!/^ResizeObserver loop/.test(e.message)) errors.push(e.message); });
      await page.route("**/*", async (r) => {
        const url = new URL(r.request().url());
        const json = (data, status = 200) => r.fulfill({ status, json: data });
        if (url.pathname === "/boot.js") return r.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:${JSON.stringify(lang)},theme:"light",web:false};` });
        if (url.pathname === "/wails/runtime.js") return r.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
        if (url.pathname === "/api/state") return json({ agents: [], profiles: [], settings: { lang, theme: "light" } });
        if (url.pathname === "/api/plugins") return json({ plugins: [] });
        if (url.pathname === "/api/gateway/trace") {
          if (url.searchParams.get("wait")) return new Promise(() => {});
          return json({ mine: true, now: new Date().toISOString(), seq: 1, totals: { requests: 0, rerouted: 0, errors: 0 }, routes: [] });
        }
        if (url.pathname === "/api/gateway/history") return json({ cut: false, days: [], routes: [] });
        if (url.pathname === "/api/groups") return json({ models: [], pools: [], deciders: [], found: true, groups: [], links: {}, from: {} });
        if (url.pathname === "/api/groups/community") {
          const ask = JSON.parse(r.request().postData() || "{}");
          if (ask.q === "broken") return json({ error: "gallery offline" }, 502);
          return json({ groups: ask.q === "empty" ? [] : [card], more: false });
        }
        if (url.pathname === "/api/providers") return json({ providers: [], presets: [], excluded: [], gateway: { running: true, window: true, url: "http://127.0.0.1:3999" } });
        if (url.pathname.startsWith("/api/")) return json({});
        const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
        const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
        return r.fulfill({ body: await fs.readFile(file), contentType });
      });
      await page.goto("http://magpie.test/?view=gallery");
      const view = page.locator("#view-gallery");
      const search = view.locator(".rt-gal-q");
      const cards = view.locator(".rt-gal-card");
      const note = view.locator(".rt-gal-none");
      await cards.first().waitFor();
      const wanted = await page.evaluate(() => t("Couldn't reach usemagpie.ai: {error}", { error: "gallery offline" }));
      const query = async (q) => {
        const response = page.waitForResponse((r) => r.url().endsWith("/api/groups/community") && JSON.parse(r.request().postData() || "{}").q === q);
        await search.fill(q);
        await response;
        await page.waitForFunction(() => !document.querySelector("#view-gallery .rt-gal-body.busy"));
      };
      for (const before of ["cards", "empty"]) {
        await query(before);
        if (before === "cards") await cards.first().waitFor();
        else await note.waitFor();
        await query("broken");
        assert.equal(await note.count(), 1, `${before}: request error was hidden`);
        assert.equal(await note.textContent(), wanted, `${before}: failure was shown as an empty search`);
        assert.equal(await cards.count(), 0, `${before}: stale cards stayed under the failed query`);
      }
      await query("recovered");
      await cards.first().waitFor();
      assert.equal(await note.count(), 0, "the old request error survived a successful search");
      assert.deepEqual(errors, []);
    });
  }
}

// Run with Node's test runner and Playwright on the module path; see README.md.
// #8523: connecting Codex through its ChatGPT sign-in writes
// model_catalog_json into ~/.codex/config.toml, which other clients using
// the same Codex home read too. The switch asks before that write, and
// Cancel sends no connect request. The API is faked here.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(__dirname, "../assets");
const options = [
  { value: "gpt-5.4", label: "GPT-5.4" },
  { value: "relay/m1", label: "m1", ref: "relay/m1", note: "Relay · via magpie" },
];
const fresh = () => ({
  agents: [{
    id: "codex",
    name: "Codex",
    icon: "generic",
    path: "~/.codex/config.toml",
    sharesConfigOnConnect: true,
    fields: [{ key: "model", label: "model", value: "gpt-5.4", options }],
  }],
  profiles: [],
});

function server(lang, posts, guide = false) {
  let cur = fresh();
  if (guide) cur.served = 1;
  const reply = (route) => route.fulfill({ json: { ...cur, settings: { lang, theme: "light", guideHidden: !guide } } });
  return async (route) => {
    const url = new URL(route.request().url());
    const json = (data) => route.fulfill({ json: data });
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:"${lang}",theme:"light",web:true};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return reply(route);
    if (url.pathname === "/api/agents/connect/codex") {
      posts.push(url.pathname);
      cur = JSON.parse(JSON.stringify(cur));
      cur.agents[0].wired = true;
      cur.agents[0].fields[0].value = "relay/m1";
      delete cur.agents[0].sharesConfigOnConnect;
      return reply(route);
    }
    if (url.pathname === "/api/usage/quotas") return json([]);
    if (url.pathname === "/api/groups") return json({ groups: [] });
    if (url.pathname === "/api/plugins") return json({ plugins: [] });
    if (url.pathname === "/api/agents/cli") return json({ agents: {}, pending: false });
    if (url.pathname === "/api/providers") return json({ providers: [], presets: [], excluded: [], gateway: { running: true, window: true } });
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    await route.fulfill({ body: await fs.readFile(file), contentType });
  };
}

const words = {
  en: {
    cancel: "Cancel",
    go: "Connect anyway",
    ask: "Write the shared Codex config?",
  },
  zh: {
    cancel: "取消",
    go: "仍然接入",
    ask: "写入共享的 Codex 配置？",
  },
};
const row = '.row.agent[data-id="codex"]';

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const lang of ["en", "zh"]) {
    const w = words[lang];
    test(`${engine} ${lang}: shared Codex config asks before connect`, async (t) => {
      const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
      t.after(() => browser.close());
      const page = await (await browser.newContext({ viewport: { width: 980, height: 520 }, reducedMotion: "reduce" })).newPage();
      page.setDefaultTimeout(5000);
      page.setDefaultNavigationTimeout(60000);
      const errors = [], posts = [], dialogs = [];
      page.on("pageerror", (e) => errors.push(e.message));
      page.on("dialog", (d) => { dialogs.push(d.message()); d.dismiss(); });
      await page.route("**/*", server(lang, posts));
      await page.goto("http://magpie.test/?view=agents");

      const sw = page.locator(`${row} .ag-conn`);
      await sw.waitFor();
      const missing = await page.evaluate(() => {
        const keys = [
          "Write the shared Codex config?",
          "Connecting {agent} adds magpie's models to {path}, which other clients using this Codex home also read. They can show models that magpie serves and that they cannot run",
          "Connect anyway",
        ];
        return Object.fromEntries(["zh", "zh-TW", "ja", "de"].map((lang) => [lang, keys.filter((k) => !I18N[lang][k])]));
      });
      assert.deepEqual(missing, { zh: [], "zh-TW": [], ja: [], de: [] }, "every string has every translation");

      // Cancel sends nothing and changes nothing
      await sw.click();
      const ask = page.locator(".editor.shared-config-ask");
      await ask.waitFor();
      assert.ok((await ask.textContent()).includes(w.ask));
      assert.match(await ask.textContent(), /config\.toml/);
      assert.deepEqual(posts, [], "the ask comes before the connect request");
      assert.equal(await sw.getAttribute("aria-checked"), "false");
      await ask.locator(".bar button", { hasText: w.cancel }).click();
      await ask.waitFor({ state: "detached" });
      assert.deepEqual(posts, [], "Cancel writes nothing");
      assert.equal(await sw.getAttribute("aria-checked"), "false");

      // Continue is the only path that posts
      await sw.click();
      const again = page.locator(".editor.shared-config-ask");
      await again.waitFor();
      assert.deepEqual(posts, [], "asking again still writes nothing");
      await again.locator(".bar button", { hasText: w.go }).click();
      await again.waitFor({ state: "detached" });
      await page.waitForFunction((r) => document.querySelector(r + " .ag-conn")?.getAttribute("aria-checked") === "true", row);
      assert.deepEqual(posts, ["/api/agents/connect/codex"]);
      assert.deepEqual(dialogs, [], "no native dialog");
      assert.deepEqual(errors, []);
    });
  }
}

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  test(`${engine}: the Get started connect asks before shared Codex config`, async (t) => {
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
    t.after(() => browser.close());
    const page = await (await browser.newContext({ viewport: { width: 1000, height: 700 }, reducedMotion: "reduce" })).newPage();
    page.setDefaultTimeout(5000);
    page.setDefaultNavigationTimeout(60000);
    const errors = [], posts = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.route("**/*", server("en", posts, true));
    await page.goto("http://magpie.test/");

    await page.locator('.guide-agent[data-id="codex"]').click();
    const ask = page.locator(".editor.shared-config-ask");
    await ask.waitFor();
    assert.deepEqual(posts, [], "the guide asks before its connect");
    await ask.getByRole("button", { name: "Cancel", exact: true }).click();
    await ask.waitFor({ state: "detached" });
    assert.deepEqual(posts, [], "Cancel from the guide writes nothing");

    await page.locator('.guide-agent[data-id="codex"]').click();
    await page.locator(".editor.shared-config-ask").getByRole("button", { name: "Connect anyway", exact: true }).click();
    await page.waitForFunction((r) => document.querySelector(r + " .ag-conn")?.getAttribute("aria-checked") === "true", row);
    assert.deepEqual(posts, ["/api/agents/connect/codex"]);
    assert.deepEqual(errors, []);
  });
}

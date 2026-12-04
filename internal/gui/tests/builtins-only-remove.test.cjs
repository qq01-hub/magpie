// Run with Node's test runner and Playwright on the module path; see README.md.
// A built-in subscription's only account, signed in through magpie and in use,
// can be removed from the Providers editor. Copilot, ChatGPT API and Gemini
// all forget the account through login/forget, leaving the vendor's own files
// alone. Chromium and WebKit, every language.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(__dirname, "../assets");
const USER = "me@example.com";
const specs = [
  ["copilot", "GitHub Copilot", "githubcopilot"],
  ["chatgpt-api", "ChatGPT API", "openai"],
  ["gemini", "Gemini CLI", "geminicli-color"],
];

const provider = ([id, name, icon]) => ({
  id, name, icon, chat: "", responses: "", anthropic: "", catalog: "",
  models: [{ id: "model", name: "model", on: true }], agents: [], fallback: [], headers: {}, keyList: [],
  account: { agent: id, agentName: name, user: USER, plan: "Pro", logins: [{ user: USER, plan: "Pro", active: true, on: true }] },
});

function serve(lang, posts) {
  const providers = { providers: specs.map(provider), presets: [], excluded: [], gateway: { running: true, window: true } };
  const state = { agents: [], profiles: [], settings: { lang, theme: "light" } };
  return async (route) => {
    const url = new URL(route.request().url());
    const json = (data) => route.fulfill({ json: data });
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:"${lang}",theme:"light",web:true};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return json(state);
    if (url.pathname === "/api/providers") return json(providers);
    if (url.pathname === "/api/groups") return json({ groups: [] });
    if (url.pathname === "/api/login/usage") return json({});
    if (url.pathname.startsWith("/api/login/") && route.request().method() === "POST") {
      posts.push({ path: url.pathname, body: route.request().postDataJSON() });
      return json(providers);
    }
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    try { await route.fulfill({ body: await fs.readFile(file), contentType }); } catch { await route.fulfill({ status: 404, body: "" }); }
  };
}

const words = { en: "Remove", zh: "移除", "zh-TW": "移除", ja: "削除", de: "Entfernen" };
const langs = Object.keys(words);

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const lang of langs) {
    test(`${engine} ${lang}: built-in's only in-use account has Remove`, async (t) => {
      const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: process.env.PLAYWRIGHT_CHANNEL || "chromium" }));
      t.after(() => browser.close());
      const posts = [];
      const page = await (await browser.newContext({ viewport: { width: 900, height: 760 }, reducedMotion: "reduce" })).newPage();
      page.setDefaultTimeout(5000);
      page.setDefaultNavigationTimeout(60000);
      const errors = [];
      page.on("pageerror", (e) => errors.push(e.message));
      await page.route("**/*", serve(lang, posts));
      await page.goto("http://magpie.test/?view=providers");
      for (const [id, name] of specs) {
        await page.locator(`#providers .row[data-id="${id}"]`).click();
        const row = page.locator(".editor .accts .acc").first();
        await row.waitFor();
        if (await row.locator(".acc-more[aria-expanded=false]").count()) await row.locator(".acc-more").click();
        const remove = row.getByRole("button", { name: words[lang], exact: true });
        assert.equal(await remove.count(), 1, `${name} only account has Remove`);
        await remove.click();
        assert.deepEqual(posts, [], "Remove waits for confirmation");
        await page.locator("dialog.action-confirm[open] button").last().click();
        for (let i = 0; i < 50 && !posts.length; i++) await page.waitForTimeout(50);
        assert.deepEqual(posts, [{ path: "/api/login/forget", body: { agent: id, user: USER } }]);
        posts.length = 0;
        await page.keyboard.press("Escape");
        await page.locator(".editor").waitFor({ state: "detached" });
      }
      assert.deepEqual(errors, []);
    });
  }
}

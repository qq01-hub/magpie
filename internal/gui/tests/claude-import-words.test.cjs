// Run with Node's test runner and Playwright on the module path; see README.md.
// liukaybee on X: the Claude import sheet said "…认证文件（JSON）或 Claude
// Code's .credentials.json or claude-swap's export。", its {own} passed in
// English. Both lines are in the reader's language in every language, and
// the sheet says a setup-token can be pasted too.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(__dirname, "../assets");

function serve(lang, posted) {
  const providers = { providers: posted ? [{ id: "claude", name: "Claude", models: [], agents: [], fallback: [], headers: {}, keyList: [],
    account: { agent: "claude", agentName: "Claude Code", user: "old@example.com", logins: [{ user: "old@example.com", active: true, on: true }] } }] : [],
    presets: [], excluded: [], gateway: { running: true, window: true } };
  return async (route) => {
    const url = new URL(route.request().url());
    const json = (data) => route.fulfill({ json: data });
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:"${lang}",theme:"light",web:true};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return json({ agents: [], profiles: [], settings: { lang, theme: "light" } });
    if (url.pathname === "/api/providers") return json(providers);
    if (url.pathname === "/api/signin/import" && posted) {
      posted.push(route.request().postDataJSON());
      return json({ providers, results: [{ user: "new@example.com", status: "added" }] });
    }
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    await route.fulfill({ body: await fs.readFile(file).catch(() => ""), contentType });
  };
}

const warning = {
  en: "With a refresh token, first use renews the sign-in and the source must sign in again. Setup-tokens are never renewed; the source keeps working.",
  zh: "有刷新令牌的登录在首次使用时会续期，原工具需要重新登录；setup-token 从不续期，原工具仍可使用",
  "zh-TW": "有重新整理權杖的登入在首次使用時會續期，原工具需要重新登入；setup-token 從不續期，原工具仍可使用",
  ja: "更新トークンがあるログインは初回使用時に更新され、元のツールで再ログインが必要です。setup-token は更新されず、元のツールも引き続き使えます",
  de: "Mit einem Refresh-Token wird die Anmeldung beim ersten Einsatz erneuert und das Quellprogramm muss sich neu anmelden. Setup-Tokens werden nie erneuert; das Quellprogramm funktioniert weiter.",
};
for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const lang of Object.keys(warning)) for (const width of lang === "en" ? [380, 900] : [380]) {
    test(`${engine} ${lang} ${width}px: Claude import distinguishes setup-token reuse from refresh-token sign-out`, async (t) => {
      const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
      t.after(() => browser.close());
      const page = await browser.newPage({ viewport: { width, height: 760 }, reducedMotion: "reduce" });
      page.setDefaultTimeout(5000);
      page.setDefaultNavigationTimeout(60000);
      const posted = [], errors = [];
      page.on("pageerror", (e) => errors.push(e.message));
      await page.route("**/*", serve(lang, posted));
      await page.goto("http://magpie.test/?view=providers");
      await page.locator(".row.provider", { hasText: "Claude" }).click();
      const label = await page.evaluate(() => t("Import accounts from a file…"));
      await page.locator(".editor .accts .acc.add").filter({ hasText: label }).click();
      const box = page.locator(".signing.import"), note = box.locator(".tt > .s").nth(1);
      assert.equal(await note.innerText(), warning[lang], "the warning must distinguish a setup-token from a renewable sign-in");
      assert.equal(await box.locator(".import-access-only").count(), 0, "Claude does not offer Codex's access-only option");
      const setup = "sk-ant-oat01-fixture-setup-only";
      await box.locator("textarea").fill(setup);
      assert.equal(await note.innerText(), warning[lang]);
      if (process.env.ARTIFACT_DIR) {
        await fs.mkdir(process.env.ARTIFACT_DIR, { recursive: true });
        await note.scrollIntoViewIfNeeded();
        await page.screenshot({ path: path.join(process.env.ARTIFACT_DIR, `${engine}-${lang}-${width}-claude-import.png`), fullPage: true });
      }
      await box.locator("button.primary").click();
      await box.locator(".results").waitFor();
      assert.deepEqual(posted, [{ agent: "claude", files: [setup] }]);
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), false);
      assert.deepEqual(errors, []);
    });
  }
}

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  test(`${engine}: the Claude import sheet's words are the reader's own`, async (t) => {
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
    t.after(() => browser.close());
    for (const lang of ["en", "zh", "zh-TW", "ja", "de"]) {
      const page = await browser.newPage();
      const errors = [];
      page.on("pageerror", (e) => errors.push(e.message));
      await page.route("**/*", serve(lang));
      await page.goto("http://magpie.test/?view=providers");
      await page.waitForFunction(() => typeof importSay === "function");
      const say = await page.evaluate(() => { const s = importSay("claude"); return { from: s.from, intro: s.intro }; });
      if (lang === "en") {
        assert.match(say.from, /Claude Code's \.credentials\.json or claude-swap's export/);
        assert.match(say.intro, /setup-token/);
      } else {
        for (const s of [say.from, say.intro]) assert.doesNotMatch(s, /Claude Code's|claude-swap's|'s export/, `${lang}: ${s}`);
        assert.match(say.intro, /claude setup-token/, lang);
      }
      assert.deepEqual(errors, [], lang);
      await page.close();
    }
  });
}

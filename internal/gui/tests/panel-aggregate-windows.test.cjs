// 托盘聚合应展示全部共享窗口，第三项之后也保留，单个账号独有的窗口不参与聚合
// 使用完整静态页面和本地 API fixture，不启动客户端或接触真实配置
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = process.env.MAGPIE_ASSETS || path.resolve(__dirname, "../assets");
const cycleWords = {
  en: ["5 hours", "7 days"], zh: ["5 小时", "7 天"],
  "zh-TW": ["5 小時", "7 天"], ja: ["5 時間", "7 日"], de: ["5 Stunden", "7 Tage"],
};
const usedWords = { en: "{n} used", zh: "已用 {n}", "zh-TW": "已用 {n}", ja: "使用済み {n}", de: "{n} verbraucht" };
const at = (hours) => new Date(Date.now() + hours * 36e5).toISOString();
const pool = (pool, name, used, hours) => ({ name, pool, used, resetsAt: at(hours) });
function account(user, [g5, g7, c5, c7, argon]) {
  return {
    provider: "antigravity", name: "Antigravity", icon: "antigravity-color", user, plan: "Google AI Pro",
    windows: [
      { name: "Gemini 3 Flash", family: "Gemini", pool: "Gemini", used: g5, resetsAt: at(2) },
      { name: "Claude Sonnet 4.6", family: "Claude", pool: "Claude & GPT", used: c5, resetsAt: at(3) },
      { name: "Gemini 4 Argon", family: "Gemini", pool: "Gemini 4 Argon", used: argon, resetsAt: at(150) },
      pool("Gemini", "5 hours", g5, 2), pool("Gemini", "7 days", g7, 100),
      pool("Claude & GPT", "5 hours", c5, 3), pool("Claude & GPT", "7 days", c7, 90),
      pool("Gemini 4 Argon", "7 days", argon, 150),
    ],
  };
}
const quotas = [
  account("ada@example.com", [0, 0, 10, 30, 0]),
  account("bob@example.com", [4, 1, 40, 50, 10.3]),
  account("cy@example.com", [4.7, 2.9, 50, 57.1, 20]),
];
quotas[0].windows.push(pool("Gemini 4 Argon", "5 hours", 17, 4));

function serve(lang) {
  const settings = { theme: "light", lang, tray: "panel", quotaLeft: false, currency: "usd" };
  return async (route) => {
    const url = new URL(route.request().url());
    if (url.origin !== "http://magpie.test") return route.abort();
    const json = (data) => route.fulfill({ json: data });
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = ${JSON.stringify({ lang, theme: "light", web: false })};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return json({ agents: [], profiles: [], settings });
    if (url.pathname === "/api/settings") return json(settings);
    if (url.pathname === "/api/providers") return json({ providers: [], presets: [], excluded: [], gateway: { running: true, window: true } });
    if (url.pathname === "/api/usage/quotas") return json(quotas);
    if (url.pathname === "/api/groups") return json({ groups: [], models: [] });
    if (url.pathname === "/api/plugins") return json({ plugins: [] });
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    try { await route.fulfill({ body: await fs.readFile(file), contentType }); }
    catch { await route.fulfill({ status: 404, body: "" }); }
  };
}

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const [lang, [five, week]] of Object.entries(cycleWords)) {
    for (const width of [440, 360]) {
      test(`${engine} ${lang} ${width}px: the tray aggregate shows every shared window`, async (t) => {
        const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
        t.after(() => browser.close());
        const page = await browser.newPage({ viewport: { width, height: 720 }, reducedMotion: "reduce" });
        page.setDefaultTimeout(5000);
        page.setDefaultNavigationTimeout(60000);
        const errors = [];
        page.on("pageerror", (error) => errors.push(error.message));
        await page.route("**/*", serve(lang));
        await page.addInitScript(() => localStorage.setItem("magpie.panelTab", "usage"));
        await page.goto("http://magpie.test/?mode=panel");
        const all = page.locator(".pq-group .pq-all");
        await all.locator(".quota-all-w").first().waitFor();
        const names = await all.locator(".quota-all-name").allTextContents();
        assert.deepEqual(names, [
          `Gemini · ${five}`, `Gemini · ${week}`,
          `Claude & GPT · ${five}`, `Claude & GPT · ${week}`, `Gemini 4 Argon · ${week}`,
        ], "all five shared windows appear in order, with no account-only window");
        const values = await all.locator(".quota-all-n").allTextContents();
        assert.deepEqual(values, ["2.9%", "1.3%", "33.3%", "45.7%", "10.1%"].map((n) => usedWords[lang].replace("{n}", n)), "each shown window keeps its three-account mean");
        const layout = await all.evaluate((box) => {
          const bounds = box.getBoundingClientRect();
          const windows = [...box.querySelectorAll(".quota-all-w")].map((item) => item.getBoundingClientRect());
          const view = document.querySelector("#view-agents");
          return {
            inside: windows.every((item) => item.left >= bounds.left && item.right <= bounds.right + 0.5),
            readable: windows.every((item) => item.width >= 80 && item.height > 0),
            cardOverflow: box.scrollWidth > box.clientWidth + 1,
            viewOverflow: view.scrollWidth > view.clientWidth + 1,
            documentOverflow: document.documentElement.scrollWidth > innerWidth + 1,
          };
        });
        assert.deepEqual(layout, { inside: true, readable: true, cardOverflow: false, viewOverflow: false, documentOverflow: false });
        const fold = all.locator(".quota-all-fold");
        const before = await page.locator(".pq-group .pq-card").count();
        assert(before > 0);
        await fold.click();
        assert.equal(await page.locator(".pq-group .pq-card").count(), 0, "fold still hides account cards");
        assert.deepEqual(await all.locator(".quota-all-name").allTextContents(), names, "fold keeps every shared window");
        await all.locator(".quota-all-fold").click();
        assert.equal(await page.locator(".pq-group .pq-card").count(), before, "unfold restores account cards");
        assert.deepEqual(errors, []);
        if (process.env.ARTIFACT_DIR) {
          await fs.mkdir(process.env.ARTIFACT_DIR, { recursive: true });
          await page.screenshot({ path: path.join(process.env.ARTIFACT_DIR, `panel-aggregate-${engine}-${lang}-${width}.png`), fullPage: true });
        }
      });
    }
  }
}

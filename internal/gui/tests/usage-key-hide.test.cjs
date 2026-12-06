const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(__dirname, "../assets");

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  test(`${engine}: a hidden key survives renaming and namesakes hide independently`, async (t) => {
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
    t.after(() => browser.close());
    for (const lang of ["en", "zh", "zh-TW", "ja", "de"]) {
      await t.test(lang, async () => {
        const quotas = [
          { provider: "relay", name: "Relay", key: "primary-id", user: "Main", balance: "$2.00", windows: [] },
          { provider: "relay", name: "Relay", key: "backup-id", user: "Main", balance: "$0.50", windows: [] },
        ];
        let hidden = [];
        const settings = () => ({ lang, theme: "light", usageCardsHidden: hidden });
        const page = await browser.newPage({ viewport: { width: 1100, height: 900 }, reducedMotion: "reduce" });
        page.setDefaultTimeout(10000);
        page.setDefaultNavigationTimeout(60000);
        const errors = [];
        page.on("pageerror", (e) => errors.push(e.message));
        await page.route("**/*", async (route) => {
          const req = route.request(), url = new URL(req.url());
          const json = (data) => route.fulfill({ json: data });
          if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:${JSON.stringify(lang)},theme:"light"};` });
          if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
          if (url.pathname === "/api/state") return json({ agents: [], clients: [], profiles: [], settings: settings() });
          if (url.pathname === "/api/settings") return json(settings());
          if (url.pathname === "/api/usage/arrange") {
            hidden = JSON.parse(req.postData()).cardsHidden;
            return json(settings());
          }
          if (url.pathname === "/api/usage/quotas") return json(quotas);
          if (url.pathname === "/api/usage") return json({ calls: 0, series: [], agents: [], models: [] });
          if (url.pathname === "/api/providers") return json({ providers: [], presets: [], excluded: [], models: [], gateway: { running: false } });
          if (url.pathname === "/api/sessions") return json({ sessions: [], dirs: [] });
          if (url.pathname === "/api/groups") return json({ groups: [], models: [] });
          if (url.pathname.startsWith("/api/")) return json({});
          const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
          const body = await fs.readFile(file).catch(() => null);
          const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
          return body ? route.fulfill({ body, contentType }) : route.fulfill({ status: 404, body: "" });
        });
        const open = async () => {
          await page.goto("http://magpie.test/?view=usage");
          await page.locator("#subscriptionUsage .subscription-account").first().waitFor({ timeout: 30000 });
        };
        await open();
        const accounts = page.locator('#subscriptionUsage [data-provider="relay"] .subscription-account');
        assert.equal(await accounts.count(), 2);
        await accounts.nth(1).click({ button: "right" });
        const saved = page.waitForResponse((r) => new URL(r.url()).pathname === "/api/usage/arrange");
        await page.locator(".row-menu .rm-item").first().click();
        await saved;
        assert.deepEqual(hidden, ["relay|backup-id|balance"], "the clicked namesake hides by its own fingerprint");
        assert.equal(await accounts.count(), 1);

        quotas[1].user = "Build";
        await open();
        assert.equal(await accounts.count(), 1, "renaming leaves the same key hidden");
        await page.locator("#quotaHid .us-hidline").click();
        const unhidden = page.waitForResponse((r) => new URL(r.url()).pathname === "/api/usage/arrange");
        await page.locator("#quotaHid .us-unhide").click();
        await unhidden;
        assert.deepEqual(hidden, []);

        hidden = ["relay|Build|balance", "relay|backup-id|balance"];
        await open();
        assert.equal(await accounts.count(), 1, "legacy and stable entries both hide the card");
        await page.locator("#quotaHid .us-hidline").click();
        const legacyUnhidden = page.waitForResponse((r) => new URL(r.url()).pathname === "/api/usage/arrange");
        await page.locator("#quotaHid .us-unhide").click();
        await legacyUnhidden;
        assert.deepEqual(hidden, [], "unhide clears both saved formats");
        assert.deepEqual(errors, []);
        await page.close();
      });
    }
  });
}

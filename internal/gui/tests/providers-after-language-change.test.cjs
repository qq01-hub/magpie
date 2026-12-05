// Run with Node's test runner and Playwright on the module path; see README.md.
// The providers list is read behind Routing, for Providers to draw from at
// once (#123): providersBehind says so, and only drawing Providers clears it.
// A language picked in Settings dropped the list (providers = null) and left
// the flag, so the first opening of Providers after it threw out of show(),
// before the page asked for its list; a second opening was fine. Here the
// window opens in English, Routing is opened, the language is switched from
// Settings, and Providers must open and be read the first time.
const assert = require("node:assert/strict");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");
const pages = require("./app-pages.cjs");

// app-pages.cjs's fake API, its settings kept as the app keeps them: a save
// is read back by the next ask for the settings or the state
function server(ctl) {
  const base = pages.server("en", { folds: true });
  let saved = null;
  const read = (path) => new Promise((done) => base({ request: () => ({ url: () => "http://magpie.test" + path, method: () => "GET" }), fulfill: done }));
  return async (route) => {
    const req = route.request(), url = new URL(req.url());
    if (url.pathname === "/api/providers" && !url.searchParams.has("last") && ctl.holdNextProviders) {
      ctl.holdNextProviders = false;
      ctl.providerRequested();
      await ctl.providerGate;
    }
    if (url.pathname === "/api/settings") {
      if (req.method() === "POST") saved = { ...(saved || {}), ...JSON.parse(req.postData() || "{}") };
      return route.fulfill({ json: saved || (await read("/api/settings")).json });
    }
    if (url.pathname === "/api/state" && saved) {
      const state = (await read("/api/state")).json;
      return route.fulfill({ json: { ...state, settings: { ...state.settings, ...saved } } });
    }
    return base(route);
  };
}

const settled = (page) => page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  test(engine + ": Providers opens after Routing and a language picked in Settings", async (t) => {
    assert(["chromium", "webkit"].includes(engine), "BROWSER must be chromium or webkit");
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
    t.after(() => browser.close());
    const ctx = await browser.newContext({ viewport: { width: 1280, height: 800 }, reducedMotion: "reduce" });
    t.after(() => ctx.close());
    const page = await ctx.newPage();
    page.setDefaultTimeout(8000);
    const errors = [];
    let providersStarted;
    let releaseProviders;
    const ctl = {
      holdNextProviders: false,
      providerRequested: () => providersStarted(),
      providerGate: new Promise((resolve) => { releaseProviders = resolve; }),
    };
    const providerRequest = new Promise((resolve) => { providersStarted = resolve; });
    page.on("pageerror", (e) => errors.push(e.message));
    await page.route("**/*", server(ctl));
    await page.goto("http://magpie.test/");
    await page.locator("#nav button.on").waitFor();
    // Open Providers once so its row renderer and shared editor helpers are ready.
    await page.locator('#nav button[data-view="providers"]').first().click();
    await page.locator("#view-providers").waitFor({ state: "visible" });
    await page.waitForFunction(() => providers !== null && advMod.done === true);
    // the list is read behind Routing: Providers will draw from it at once (#123)
    ctl.holdNextProviders = true;
    await page.locator('#nav button[data-view="routing"]').first().click();
    await page.locator("#view-routing").waitFor({ state: "visible" });
    await providerRequest;
    releaseProviders();
    await page.waitForFunction(() => providersBehind === true);
    await page.locator("#prefs").click();
    await page.locator("#view-settings .row").first().waitFor();
    await page.locator("#setTab-general").press("Enter");
    await page.locator("#langPick").click();
    await page.locator(".proto-menu .pm-item", { hasText: /^简体中文$/ }).first().click();
    await page.waitForFunction(() => locale === "zh");
    await settled(page);
    assert.deepEqual(await page.evaluate(() => ({ behind: providersBehind, loaded: providers !== null })), { behind: true, loaded: false });
    // the first opening after it: nothing throws, and the page is asked for its list
    await page.locator('#nav button[data-view="providers"]').first().click();
    await page.locator("#view-providers").waitFor({ state: "visible" });
    await page.waitForFunction(() => providers !== null, null, { timeout: 2000 }).catch(() => {});
    assert.deepEqual(errors, [], "show() drew the providers from a list it had dropped");
    assert.ok(await page.evaluate(() => providers !== null), "the page was never asked for its list");
  });
}

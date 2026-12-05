// Run with Node's test runner and Playwright on the module path; see README.md.
// A language picked in Settings reached the header and the Agents page only.
// The other pages were drawn again only for a change in what they read
// (Library's load("open"), #3099; the Usage page's tabs, #4064), and the
// language isn't in that, so plugin pages kept the words they were drawn with
// until the app was started again. Here the pages are drawn in English, the
// language is switched from Settings as a reader does it, and every page is
// opened again and must say the new language wherever a fresh start in it
// would.
const assert = require("node:assert/strict");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");
const pages = require("./app-pages.cjs");

// app-pages.cjs's fake API, its settings kept as the app keeps them: a save
// is read back by the next ask for the settings or the state
function server() {
  const base = pages.server("en", { folds: true });
  let saved = null;
  const builtins = ["gateway", "groups", "library", "redact", "routing", "sessions", "usage"].map((id) => ({ id, on: true }));
  const read = (path) => new Promise((done) => base({ request: () => ({ url: () => "http://magpie.test" + path, method: () => "GET" }), fulfill: done }));
  return async (route) => {
    const req = route.request(), url = new URL(req.url());
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: 'window.bootPrefs = {lang:"en",theme:"light",web:false,featuresOff:[]};' });
    if (url.pathname === "/api/state") {
      const state = (await read("/api/state")).json;
      return route.fulfill({ json: { ...state, settings: { ...state.settings, builtins } } });
    }
    if (url.pathname === "/api/groups") return route.fulfill({ json: { groups: [{ id: "test-group", name: "Test group", members: [], ready: true }], models: [], pools: [], templates: [], found: true } });
    if (url.pathname === "/api/settings") {
      if (req.method() === "POST") saved = { ...(saved || {}), ...JSON.parse(req.postData() || "{}") };
      const settings = saved || (await read("/api/settings")).json;
      return route.fulfill({ json: { ...settings, builtins } });
    }
    if (url.pathname === "/api/state" && saved) {
      const state = (await read("/api/state")).json;
      return route.fulfill({ json: { ...state, settings: { ...state.settings, ...saved } } });
    }
    return base(route);
  };
}

// the words of the elements under `root` that the page's dictionary has in
// its language, but that are shown in English
function englishLeft(root) {
  let n = 0;
  for (const el of document.querySelectorAll(root + " *")) {
    if (["SCRIPT", "STYLE", "SVG"].includes(el.tagName)) continue;
    const words = [];
    for (const node of el.childNodes) if (node.nodeType === 3) words.push(node.nodeValue);
    for (const a of ["aria-label", "title", "placeholder"]) words.push(el.getAttribute(a) || "");
    for (const w of words) {
      const s = w.replace(/\s+/g, " ").trim();
      if (s.length > 2 && /[A-Za-z]{3}/.test(s) && t(s) !== s && s !== "magpie" && s !== "ID") n++;
    }
  }
  return n;
}

const settled = (page) => page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));
// englishLeft runs in the page: its source goes in as text
const leftIn = (page, root) => page.evaluate(`(${englishLeft.toString()})(${JSON.stringify(root)})`);
const untilNone = (page, root) => page.waitForFunction(`(${englishLeft.toString()})(${JSON.stringify(root)}) === 0`, null, { timeout: 4000 }).catch(() => {});
const open = async (page, view, ready) => {
  await page.locator(`#nav button[data-view="${view}"]`).first().click();
  await page.locator(ready).first().waitFor();
  await settled(page);
};

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  test(engine + ": a language picked in Settings reaches the pages drawn before it", async (t) => {
    assert(["chromium", "webkit"].includes(engine), "BROWSER must be chromium or webkit");
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
    t.after(() => browser.close());
    const ctx = await browser.newContext({ viewport: { width: 1280, height: 800 }, reducedMotion: "reduce" });
    t.after(() => ctx.close());
    const page = await ctx.newPage();
    page.setDefaultTimeout(8000);
    const errors = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.route("**/*", server());
    await page.goto("http://magpie.test/");
    await page.locator("#nav button.on").waitFor();
    // Draw every affected page in English before changing the preference.
    await open(page, "usage", "#subscriptionUsage .subscription-card .subscription-head .quota-more");
    await page.locator(":is(#usageTab .opt, .nav-s):visible").nth(1).click();
    await page.locator("#ledSpeed .led-spd tbody tr").first().waitFor();
    await open(page, "library", "#view-library .lib-body .row-head");
    await open(page, "gateway", "#gateway");
    await open(page, "groups", "#view-groups .rt-gnew");
    await open(page, "masking", "#view-masking .msk-bar");
    await open(page, "artifacts", "#view-artifacts .art-empty, #view-artifacts .art-list");
    await open(page, "sessions", "#view-sessions .sm-head");
    await open(page, "plugins", "#view-plugins .pm-card");
    // Settings › General › Language, as a reader picks it
    await page.locator("#prefs").click();
    await page.locator("#view-settings .row").first().waitFor();
    await page.locator("#setTab-general").press("Enter");
    await page.locator("#langPick").click();
    await page.locator(".proto-menu .pm-item", { hasText: /^简体中文$/ }).first().click();
    await page.waitForFunction(() => locale === "zh" && document.documentElement.lang === "zh-CN");
    await settled(page);
    // Each is opened again in the new language. Count only English strings
    // which have a Chinese translation in that page's own dictionary.
    const left = {};
    const check = async (view, ready, root) => {
      await open(page, view, ready);
      await untilNone(page, root);
      left[view] = await leftIn(page, root);
    };
    await check("usage", "#ledSpeed .led-spd tbody tr", "#usageTab, #period, #ledStatus, #ledMetric, #ledSpeed");
    await page.locator(":is(#usageTab .opt, .nav-s):visible").nth(0).click();
    await page.locator("#subscriptionUsage .subscription-card").first().waitFor();
    await untilNone(page, "#quotaHead, #stats, #quotaView");
    left.allowances = await leftIn(page, "#quotaHead, #stats, #quotaView, #subscriptionUsage");
    await check("library", "#view-library .lib-body .row-head", "#view-library");
    await check("gateway", "#gateway", "#view-gateway");
    await check("groups", "#view-groups .rt-gnew", "#view-groups");
    await check("masking", "#view-masking .msk-bar", "#view-masking");
    await check("artifacts", "#view-artifacts .art-empty, #view-artifacts .art-list", "#view-artifacts");
    await check("sessions", "#view-sessions .sm-head", "#view-sessions");
    await check("plugins", "#view-plugins .pm-card", "#view-plugins");
    assert.deepEqual(left, { usage: 0, allowances: 0, library: 0, gateway: 0, groups: 0, masking: 0, artifacts: 0, sessions: 0, plugins: 0 }, "plugin pages retained words from their previous language");
    assert.deepEqual(errors, []);
  });
}

// Run with Node's test runner and Playwright on the module path; see README.md.
// StepFun's step-5 models return reasoning in a field common Chat
// Completions clients don't read (#8408). The provider editor offers the
// official API's compatibility request under Advanced, ticked by default,
// and leaves other providers alone.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(__dirname, "../assets");
const base = {
  icon: "generic", chat: "", responses: "", anthropic: "", catalog: "",
  models: [{ id: "step-5", name: "step-5", on: true }], agents: [], fallback: [], headers: {},
  key: { set: true, masked: "sk-…sft" }, keyList: [], balanceToken: { takes: false, set: false }, proxy: "", searches: false,
};
const stepfun = {
  ...base, id: "stepfun", name: "StepFun", chat: "https://api.stepfun.com/v1",
  takesStepFunReasoningFormat: true, stepFunReasoningFormatOff: false,
};
const cliOff = {
  ...base, id: "stepfun-off", name: "StepFun Off", chat: "https://api.stepfun.ai/v1",
  takesStepFunReasoningFormat: true, stepFunReasoningFormatOff: true,
};
const relay = { ...base, id: "relay", name: "Other Relay", chat: "https://relay.example.com/v1", stepFunReasoningFormatOff: false };

function serve(lang, posts) {
  const providers = { providers: [stepfun, cliOff, relay], presets: [], excluded: [], gateway: { running: true, window: true } };
  const state = { agents: [], profiles: [], settings: { lang, theme: "light" } };
  return async (route) => {
    const url = new URL(route.request().url());
    const json = (data) => route.fulfill({ json: data });
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:"${lang}",theme:"light",web:true};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return json(state);
    if (url.pathname === "/api/providers") return json(providers);
    if (url.pathname === "/api/groups") return json({ groups: [] });
    if (url.pathname.startsWith("/api/provider/") && route.request().method() === "POST") {
      posts.push({ action: url.pathname.slice("/api/provider/".length), body: route.request().postDataJSON() });
      return json(providers);
    }
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    await route.fulfill({ body: await fs.readFile(file), contentType });
  };
}

const strings = ["StepFun reasoning compatibility", "Off: StepFun's generic reasoning field is left as it comes."];

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const lang of ["en", "zh", "zh-TW", "ja", "de"]) {
    for (const width of [1100, 420]) {
      const open = async (t, id) => {
        const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
        let page;
        t.after(async () => {
          if (process.env.ARTIFACT_DIR && page) {
            await fs.mkdir(process.env.ARTIFACT_DIR, { recursive: true });
            await page.screenshot({ path: path.join(process.env.ARTIFACT_DIR, `${engine}-${lang}-${width}-${id}-stepfun-reasoning.png`), fullPage: true });
          }
          await browser.close();
        });
        page = await (await browser.newContext({ viewport: { width, height: 760 }, reducedMotion: "reduce" })).newPage();
        page.setDefaultTimeout(5000);
        page.setDefaultNavigationTimeout(60000);
        const errors = [];
        page.on("pageerror", (e) => errors.push(e.message));
        const posts = [];
        await page.route("**/*", serve(lang, posts));
        await page.goto("http://magpie.test/?view=providers");
        const w = await page.evaluate(([lang, ks]) => Object.fromEntries(ks.map((k) => [k, (I18N[lang] || {})[k] || k])), [lang, [...strings, "Save"]]);
        await page.locator(`.row.provider[data-id="${id}"]`).click();
        await page.locator(".editor .bar").waitFor();
        return { page, errors, posts, w };
      };
      const adv = (page) => page.locator(".editor details.advanced");
      const unfold = async (page) => {
        await adv(page).waitFor({ state: "attached" });
        if (!(await adv(page).evaluate((d) => d.open))) await adv(page).locator(":scope > summary").click();
      };
      const row = (page) => page.locator(".editor label.tick.stepfun-reasoning");
      const box = (page) => row(page).locator("input[type=checkbox]");
      const save = async (page, posts, w) => {
        const n = posts.length;
        await page.locator(".editor .bar").getByRole("button", { name: w.Save, exact: true }).click();
        for (let i = 0; i < 50 && posts.length === n; i++) await page.waitForTimeout(50);
        return posts.at(-1);
      };

      test(`${engine} ${lang} ${width}: StepFun reasoning compatibility is on by default and can be saved off`, async (t) => {
        const { page, errors, posts, w } = await open(t, "stepfun");
        if (lang !== "en") {
          const missing = await page.evaluate(([lang, ks]) => ks.filter((k) => !(I18N[lang] || {})[k]), [lang, strings]);
          assert.deepEqual(missing, [], `every string has its ${lang}`);
        }
        assert.equal(await adv(page).evaluate((d) => d.open), false, "Advanced stays folded while it is as by default");
        await unfold(page);
        assert.equal(await row(page).isVisible(), true);
        assert.equal(await row(page).innerText().then((s) => s.trim()), w[strings[0]]);
        assert.equal(await box(page).isChecked(), true, "ticked by default");
        assert.ok(await page.locator(".editor", { hasText: w[strings[1]] }).count() > 0, "the note is shown");
        assert.equal(await page.locator(".editor select").count(), 0, "no native select");
        await box(page).scrollIntoViewIfNeeded();
        const r = await row(page).boundingBox();
        assert.ok(r.width > 60 && r.x >= 0 && r.x + r.width <= width, `the row fits: ${JSON.stringify(r)}`);
        assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), true, "no sideways scroll");
        await box(page).uncheck();
        const saved = await save(page, posts, w);
        assert.equal(saved.action, "save");
        assert.equal(saved.body.id, "stepfun");
        assert.equal(saved.body.stepFunReasoningFormatOff, true);
        assert.deepEqual(errors, []);
      });

      test(`${engine} ${lang} ${width}: one set off from the CLI opens unticked with Advanced open`, async (t) => {
        const { page, errors, posts, w } = await open(t, "stepfun-off");
        assert.equal(await adv(page).evaluate((d) => d.open), true, "Advanced opens with it set");
        assert.equal(await box(page).isChecked(), false, "the saved off shows as off");
        await box(page).check();
        const saved = await save(page, posts, w);
        assert.equal(saved.body.id, "stepfun-off");
        assert.equal(saved.body.stepFunReasoningFormatOff, false);
        assert.deepEqual(errors, []);
      });

      test(`${engine} ${lang} ${width}: another provider has no row and its Save sends none`, async (t) => {
        const { page, errors, posts, w } = await open(t, "relay");
        await unfold(page);
        assert.equal(await row(page).count(), 0);
        assert.equal(await page.locator(".editor", { hasText: w[strings[0]] }).count(), 0);
        const saved = await save(page, posts, w);
        assert.equal(saved.action, "save");
        assert.equal("stepFunReasoningFormatOff" in saved.body, false, `its Save sends none: ${JSON.stringify(saved.body)}`);
        assert.deepEqual(errors, []);
      });
    }
  }
}

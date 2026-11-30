// Run with the validation runner: node --test internal/gui/tests/library-instructions-conflict.test.cjs
// A draft is based on the revision the page read. If another magpie writes
// that set before Save, the server refuses it; the page keeps the draft and
// shows the newer saved text, so it can be used, merged by hand, or replaced
// only through an explicit overwrite.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(__dirname, "../assets");
const HOME = "/Users/stale";
const view = "#view-library";
const baseline = "# Baseline";
const firstSaved = "# Newer CLI revision";
const secondSaved = "# Another CLI revision";

function library(state) {
  const sets = state.sets || [{ id: "default", name: "", active: true, text: state.text, revision: state.revision }];
  return {
    dir: `${HOME}/.magpie/library`, backups: `${HOME}/.magpie/backups`, home: HOME,
    agents: [],
    instructions: {
      shared: sets.find((x) => x.active)?.text || "",
      sets,
      agents: [],
    },
    foundServers: [], projects: [], foundSkills: [], skills: [], servers: [],
  };
}

function server(lang, state, sent) {
  return async (route) => {
    const url = new URL(route.request().url());
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:"${lang}",theme:"light",web:true};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return route.fulfill({ json: { agents: [], profiles: [], settings: { lang, theme: "light" } } });
    if (url.pathname === "/api/plugins") return route.fulfill({ json: { plugins: [] } });
    if (url.pathname === "/api/library" || url.pathname === "/api/library/glance") {
      if (state.failNextRefresh) {
        state.failNextRefresh = false;
        return route.fulfill({ status: 500, json: { error: "the refresh failed once" } });
      }
      return route.fulfill({ json: library(state) });
    }
    if (url.pathname === "/api/library/instructions/save") {
      const body = route.request().postDataJSON();
      sent.push(body);
      if (body.activate === "work") {
        state.sets[1] = { ...state.sets[1], text: "# Newer work CLI revision", revision: "rev-work-2" };
        return route.fulfill({ status: 409, json: { error: "instructions changed after the draft was read: work", code: "instructions_changed", sets: ["work"] } });
      }
      if (!body.overwrite?.includes("default")) {
        if (state.mutate) {
          state.text = state.mutations.shift();
          state.revision = "rev-" + (sent.length + 1);
          state.mutate = false;
          state.failNextRefresh = state.mutations.length === 1;
          return route.fulfill({ status: 409, json: { error: "instructions changed after the draft was read: default", code: "instructions_changed", sets: ["default"] } });
        }
        return route.fulfill({ status: 409, json: { error: "instructions changed after the draft was read: default", code: "instructions_changed", sets: ["default"] } });
      }
      state.text = body.texts.default;
      state.revision = "rev-" + (sent.length + 1);
      return route.fulfill({ json: { ...library(state), result: { changed: [] } } });
    }
    if (url.pathname.startsWith("/api/library/")) {
      sent.push(route.request().postDataJSON());
      return route.fulfill({ json: { ...library(state), result: { changed: [] } } });
    }
    if (url.pathname === "/api/usage/quotas") return route.fulfill({ json: [] });
    if (url.pathname === "/api/groups") return route.fulfill({ json: { groups: [] } });
    if (url.pathname === "/api/providers") return route.fulfill({ json: { providers: [], gateway: { running: true } } });
    if (url.pathname.startsWith("/api/")) return route.fulfill({ json: {} });
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    await route.fulfill({ body: await fs.readFile(file), contentType });
  };
}

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  test(engine + ": a stale instructions draft cannot overwrite a newer CLI save", async (t) => {
    assert(["chromium", "webkit"].includes(engine), "BROWSER must be chromium or webkit");
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
    const errors = [];
    t.after(async () => {
      if (errors.length) console.log(errors);
      await browser.close();
    });

    for (const lang of ["en", "zh"]) {
      await t.test(lang, async () => {
        const state = { text: baseline, revision: "rev-baseline", mutate: false, failNextRefresh: false, mutations: [firstSaved, secondSaved] };
        const sent = [];
        const ctx = await browser.newContext({ viewport: { width: 980, height: 860 }, reducedMotion: "reduce" });
        await ctx.addInitScript(() => { try { localStorage.setItem("magpie.libTab", "instructions"); } catch {} });
        const page = await ctx.newPage();
        page.setDefaultTimeout(5000);
        page.setDefaultNavigationTimeout(60000);
        page.on("pageerror", (e) => errors.push(e.message));
        await page.route("**/*", server(lang, state, sent));
        await page.goto("http://magpie.test/");
        await page.locator('button[data-view="library"]').click();

        await page.locator(`${view} .lib-set`).first().click();
        const ta = page.locator(`${view} textarea[data-lib="set:default"]`);
        await ta.waitFor();
        await ta.fill(baseline + "\nUI draft from the baseline");
        state.mutate = true;
        await page.locator(`${view} button`, { hasText: lang === "en" ? "Save" : "保存" }).click();

        const conflict = page.locator(`${view} [data-lib="conflict:default"]`);
        await conflict.waitFor();
        assert.equal(sent[0].revisions.default, "rev-baseline", "the draft's revision was not sent");
        assert.equal(await ta.inputValue(), baseline + "\nUI draft from the baseline", "the stale draft was lost");
        assert.equal(await conflict.locator('[data-lib="saved:default"]').count(), 0, "the saved text appeared after its refresh failed");
        await conflict.getByRole("button").click();
        await conflict.locator('[data-lib="saved:default"]').waitFor();
        assert.equal(await conflict.locator('[data-lib="saved:default"]').textContent(), firstSaved, "the newer saved text is not shown");

        await conflict.locator('[data-lib="use-saved:default"]').click();
        assert.equal(await ta.inputValue(), firstSaved, "Use saved did not reload the saved text");
        assert.equal(await conflict.count(), 0, "the resolved conflict stayed on the page");

        await ta.fill("Second draft");
        state.mutate = true;
        await page.locator(`${view} button`, { hasText: lang === "en" ? "Save" : "保存" }).click();
        await conflict.waitFor();
        assert.equal(sent[1].revisions.default, "rev-2", "the next draft did not use the reloaded revision");

        const merged = "Second draft\n" + secondSaved;
        await ta.fill(merged);
        await conflict.locator('[data-lib="overwrite:default"]').click();
        await page.waitForFunction(() => !document.querySelector('[data-lib="conflict:default"]'));
        assert(sent[2].overwrite.includes("default"), "the explicit overwrite was not sent");
        assert.equal(state.text, merged, "the merged draft was not stored");
        await ctx.close();
      });
    }
    for (const lang of ["en", "zh"]) {
      await t.test(engine + " " + lang + ": switching sets sends the draft revision", async () => {
        const state = { sets: [
          { id: "default", name: "", active: true, text: baseline, revision: "rev-baseline" },
          { id: "work", name: "Work", active: false, text: "# Work baseline", revision: "rev-work" },
        ] };
        const sent = [];
        const ctx = await browser.newContext({ viewport: { width: 980, height: 860 }, reducedMotion: "reduce" });
        await ctx.addInitScript(() => { try { localStorage.setItem("magpie.libTab", "instructions"); } catch {} });
        const page = await ctx.newPage();
        page.setDefaultTimeout(5000);
        page.setDefaultNavigationTimeout(60000);
        page.on("pageerror", (e) => errors.push(e.message));
        await page.route("**/*", server(lang, state, sent));
        await page.goto("http://magpie.test/");
        await page.locator('button[data-view="library"]').click();

        await page.locator(`${view} .lib-set`).nth(1).click();
        const ta = page.locator(`${view} textarea[data-lib="set:work"]`);
        await ta.waitFor();
        const draft = "# Work baseline\nDraft before switching";
        await ta.fill(draft);
        await page.locator(`${view} .lib-use`).click();
        await page.locator(`${view} [data-lib="conflict:work"]`).waitFor();

        assert.equal(sent[0].activate, "work", "switching sets did not include the draft");
        assert.equal(sent[0].texts.work, draft, "the activation lost the draft");
        assert.equal(sent[0].revisions?.work, "rev-work", "the activation did not send the draft's revision");
        assert.equal(await ta.inputValue(), draft, "the activation conflict lost the draft");
        await ctx.close();
      });
    }
    assert.deepEqual(errors, []);
  });
}

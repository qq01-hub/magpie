// Run with Node's test runner and Playwright on the module path; see README.md.
// sunset3279 on Discord: Library › Skills shows which skills Claude Code
// runs only when the user types /name, as their SKILL.md's
// disable-model-invocation says (manual, from /api/library). A quiet tag on
// the name, with a tooltip naming the command, on a library skill and on
// one an agent has of its own; none on the others. Five languages, narrow
// and wide, including long names whose tags must remain readable (#5512)
// The API is faked
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(__dirname, "../assets");
const HOME = "/Users/me";
const agent = (id, name, icon) => ({ id, name, icon, skills: `${HOME}/.${id}/skills`, mcp: `${HOME}/.${id}/mcp.json` });
const local = (name, manual) => ({ name, kind: "local", description: "d", agents: ["claude"], ...(manual ? { manual } : {}) });
const longName = "production-deployment-and-release-verification-for-every-supported-agent";

function server(lang, state, posts) {
  return async (route) => {
    const req = route.request();
    const url = new URL(req.url());
    const json = (data) => route.fulfill({ json: data });
    if (req.method() === "POST" && url.pathname !== "/api/update/using") posts.push(url.pathname);
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:"${lang}",theme:"light",web:true};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return json({ agents: [], profiles: [], settings: { lang, theme: "light" } });
    if (url.pathname === "/api/library") return json(state.lib);
    if (url.pathname === "/api/library/skill") return json({ path: `${HOME}/.magpie/library/${longName}/SKILL.md`, file: "SKILL.md", files: ["SKILL.md"], text: state.text || "# Deployment verification\nRead the release checklist" });
    if (url.pathname === "/api/library/skills/save") {
      state.text = req.postDataJSON().text;
      return json(state.lib);
    }
    if (url.pathname === "/api/providers") return json({ providers: [], presets: [], excluded: [], gateway: { running: true, window: true }, plugins: [] });
    if (url.pathname === "/api/groups") return json({ groups: [], pools: [] });
    if (url.pathname === "/api/usage/quotas") return json([]);
    if (url.pathname.startsWith("/api/")) return json({});
    if (url.host !== "magpie.test") return route.fulfill({ status: 404, body: "" });
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    try { await route.fulfill({ body: await fs.readFile(file), contentType }); } catch { await route.fulfill({ status: 404, body: "" }); }
  };
}

const L = { en: "Manual only", zh: "仅手动", "zh-TW": "僅手動", ja: "手動のみ", de: "Nur manuell" };
const E = { en: "Edit", zh: "编辑", "zh-TW": "編輯", ja: "編集", de: "Bearbeiten" };

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  test(engine + ": a skill only /name runs is marked", async (t) => {
    assert(["chromium", "webkit"].includes(engine), "BROWSER must be chromium or webkit");
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: process.env.PLAYWRIGHT_CHANNEL || "chromium" }));
    t.after(() => browser.close());
    for (const lang of Object.keys(L)) for (const width of [400, 420, 641, 1180]) {
      await t.test(lang + " " + width, async () => {
        const state = {
          lib: {
            dir: `${HOME}/.magpie/library`, backups: `${HOME}/.magpie/backups`, home: HOME,
            agents: [agent("claude", "Claude Code", "claudecode-color"), agent("codex", "Codex", "openai")],
            instructions: { agents: [], sets: [] }, servers: [], foundServers: [], projects: [], problems: [],
            skills: [local("deploy", true), local("lint"), { ...local(longName, true), edited: true },
              { ...local(longName + "-source", true), kind: "github", source: "https://github.com/example/release", edited: true, behind: ["codex"], bundle: "Release", offHere: true, check: { status: "update" } }],
            foundSkills: [
              { name: "release", description: "Cut a release", agents: ["claude"], manual: true },
              { name: "notes", description: "Notes", agents: ["claude"] },
              { name: longName + "-found", description: "Long manual skill", agents: ["claude"], manual: true },
            ],
          },
        };
        const posts = [];
        const ctx = await browser.newContext({ viewport: { width, height: 760 }, reducedMotion: "reduce" });
        await ctx.addInitScript(() => { try { localStorage.setItem("magpie.libTab", "skills"); } catch {} });
        const page = await ctx.newPage();
        page.setDefaultTimeout(5000);
        page.setDefaultNavigationTimeout(60000);
        const errors = [];
        page.on("pageerror", (e) => errors.push(e.message));
        await page.route("**/*", server(lang, state, posts));
        await page.goto("http://magpie.test/");
        await page.locator('button[data-view="library"]').click();
        await page.locator("#view-library .lib-row.lib-skill").first().waitFor();
        await page.locator("#view-library .lib-row.lib-found").first().waitFor();
        const marked = (sel) => page.locator(sel).evaluateAll((rows) => rows.map((r) => {
          const m = r.querySelector(".name .lib-manual");
          return [r.querySelector(".name").firstChild.textContent, m ? m.textContent : null, m?.title || ""];
        }));
        const lib = await marked("#view-library .lib-row.lib-skill");
        const found = await marked("#view-library .lib-row.lib-found");
        const tag = (rows, name) => rows.find(([n]) => n === name);
        assert.equal(tag(lib, "deploy")[1], L[lang]);
        assert.match(tag(lib, "deploy")[2], /\/deploy\b/);
        assert.match(tag(lib, "deploy")[2], /disable-model-invocation/);
        assert.equal(tag(lib, "lint")[1], null);
        assert.equal(tag(found, "release")[1], L[lang]);
        assert.match(tag(found, "release")[2], /\/release\b/);
        assert.equal(tag(found, "notes")[1], null);
        if (lang !== "en") assert.doesNotMatch(tag(found, "release")[2], /runs it only/, "the tooltip is translated");
        // A tag can lie inside the row but outside its name's clipping box
        // Both the stored and agent-owned skill must show every tag in full
        for (const m of await page.locator("#view-library .name .lib-tag").all()) {
          const b = await m.boundingBox();
          const r = await m.evaluate((e) => e.closest(".lib-row").getBoundingClientRect().toJSON());
          assert.ok(b && b.x >= r.x - 0.5 && b.x + b.width <= r.x + r.width + 0.5 && b.y >= r.y - 0.5 && b.y + b.height <= r.y + r.height + 0.5,
            `${await m.textContent()} is clipped by its row at ${width}px`);
          const n = await m.evaluate((e) => e.closest(".name").getBoundingClientRect().toJSON());
          assert.ok(b.x >= n.x - 0.5 && b.x + b.width <= n.x + n.width + 0.5 && b.y >= n.y - 0.5 && b.y + b.height <= n.y + n.height + 0.5,
            `${await m.textContent()} is clipped by its name at ${width}px`);
        }
        const longRow = page.locator("#view-library .lib-skill").filter({ has: page.locator(".name > span", { hasText: new RegExp("^" + longName + "$") }) });
        const rowScroll = await longRow.evaluate((e) => [e.scrollLeft, e.scrollTop]);
        if (process.env.ARTIFACT_DIR && ["zh", "de"].includes(lang) && width === 420) {
          await page.screenshot({ path: path.join(process.env.ARTIFACT_DIR, `skill-tags-${engine}-${lang}-${width}.png`), fullPage: true });
        }
        await longRow.locator(".lib-manual").click();
        assert.deepEqual(await longRow.evaluate((e) => [e.scrollLeft, e.scrollTop]), rowScroll, "opening the reader scrolled the skill row");
        await page.locator("#modal .lib-skillfile .lib-mdview").filter({ hasText: "Read the release checklist" }).waitFor();
        const modal = page.locator("#modal .lib-skillfile");
        await modal.locator(".bar").getByRole("button", { name: E[lang], exact: true }).click();
        const savedText = "# Deployment verification\nSaved from the tagged skill";
        await modal.locator("textarea.lib-skilltext").fill(savedText);
        await modal.locator(".bar button.primary").click();
        await modal.locator(".lib-mdview").filter({ hasText: "Saved from the tagged skill" }).waitFor();
        await page.keyboard.press("Escape");
        await page.locator("#modal .lib-skillfile").waitFor({ state: "hidden" });
        await longRow.locator(".lib-manual").click();
        await modal.locator(".lib-mdview").filter({ hasText: "Saved from the tagged skill" }).waitFor();
        await page.keyboard.press("Escape");
        await modal.waitFor({ state: "hidden" });
        assert.deepEqual(posts, ["/api/library/skills/save"]);
        assert.equal(state.text, savedText);
        assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "the page scrolls sideways");
        assert.deepEqual(errors, []);
        await ctx.close();
      });
    }
  });
  test(engine + ": tagged skill lists follow resize, wheel scrolling and reopening", async (t) => {
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: process.env.PLAYWRIGHT_CHANNEL || "chromium" }));
    t.after(() => browser.close());
    const ctx = await browser.newContext({ viewport: { width: 1180, height: 760 }, reducedMotion: "reduce" });
    await ctx.addInitScript(() => {
      localStorage.setItem("magpie.libTab", "skills");
      localStorage.setItem("magpie.sort.libSkills", "az");
      const Native = window.ResizeObserver;
      window.skillSizeChecks = { watched: new Set(), calls: 0 };
      window.ResizeObserver = class extends Native {
        constructor(callback) {
          super((entries, observer) => {
            if (entries.some(({ target }) => target.matches(".lib-skill"))) window.skillSizeChecks.calls++;
            callback(entries, observer);
          });
          this.rows = new Set();
        }
        observe(target, options) {
          if (target.matches(".lib-skill")) { this.rows.add(target); window.skillSizeChecks.watched.add(target); }
          return super.observe(target, options);
        }
        unobserve(target) {
          this.rows.delete(target); window.skillSizeChecks.watched.delete(target);
          return super.unobserve(target);
        }
        disconnect() {
          for (const target of this.rows) window.skillSizeChecks.watched.delete(target);
          this.rows.clear();
          return super.disconnect();
        }
      };
    });
    const state = { lib: {
      dir: `${HOME}/.magpie/library`, home: HOME, agents: [agent("claude", "Claude Code", "claudecode-color")],
      instructions: { agents: [], sets: [] }, servers: [], foundServers: [], projects: [], foundSkills: [],
      skills: Array.from({ length: 150 }, (_, i) => ({ ...local(`${longName}-${String(i).padStart(3, "0")}`, true), edited: true, source: `${HOME}/skills/${i}`, offHere: i % 2 === 0 })),
    } };
    state.lib.skillGroups = [
      { name: "Release", skills: state.lib.skills.slice(0, 75).map((s) => s.name) },
      { name: "Review", skills: state.lib.skills.slice(75).map((s) => s.name) },
    ];
    const page = await ctx.newPage(), errors = [], posts = [];
    page.setDefaultTimeout(10000);
    page.setDefaultNavigationTimeout(60000);
    page.on("pageerror", (e) => errors.push(e.message));
    await page.route("**/*", server("en", state, posts));
    await page.goto("http://magpie.test/");
    await page.locator('button[data-view="library"]').click();
    const view = page.locator("#view-library");
    await page.waitForFunction(() => document.querySelectorAll("#view-library .lib-vl > .lib-skill").length === 150);
    const frames = () => page.evaluate(async () => { for (let i = 0; i < 8; i++) await new Promise(requestAnimationFrame); });
    for (const width of [420, 400, 641, 1180]) {
      await page.setViewportSize({ width, height: 760 });
      await frames();
      const calls = await page.evaluate(() => window.skillSizeChecks.calls);
      await frames();
      assert.equal(await page.evaluate(() => window.skillSizeChecks.calls), calls, "the row observers never settled");
      const layout = await view.locator(".lib-vl").evaluate((list) => {
        const rows = [...list.querySelectorAll(":scope > .lib-skill")];
        return { pads: [...list.querySelectorAll(".lib-vpad")].map((e) => e.offsetHeight),
          clipped: rows.some((r) => [...r.querySelectorAll(".name .lib-tag")].some((tag) => {
            const a = tag.getBoundingClientRect(), b = r.getBoundingClientRect();
            return a.left < b.left || a.right > b.right || a.top < b.top || a.bottom > b.bottom;
          })) };
      });
      assert.deepEqual(layout.pads, [0, 0], "the fully drawn list still reserved space");
      assert.equal(layout.clipped, false, "a resized long list clips a tag");
      const box = await view.boundingBox();
      await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
      await page.mouse.wheel(0, 30000);
      await page.waitForFunction((name) => {
        const n = [...document.querySelectorAll("#view-library .lib-nametext")].find((e) => e.textContent === name);
        const row = n?.closest(".lib-skill").getBoundingClientRect(), view = document.querySelector("#view-library").getBoundingClientRect();
        return row && row.top < view.bottom && row.bottom > view.top;
      }, `${longName}-149`);
    }
    const kept = await view.locator(".lib-skill").last().elementHandle();
    await view.locator("input.lib-skillq").fill(`${longName}-149`);
    await page.waitForFunction(() => document.querySelectorAll("#view-library .lib-vl > .lib-skill").length === 1);
    assert.equal(await kept.evaluate((row) => row === document.querySelector("#view-library .lib-vl > .lib-skill")), true, "filtering replaced the retained row");
    const filtered = await view.locator(".lib-vl").evaluate((list) => {
      const row = list.querySelector(".lib-skill");
      return { pads: [...list.querySelectorAll(".lib-vpad")].map((e) => e.offsetHeight), gap: row.getBoundingClientRect().top - list.getBoundingClientRect().top };
    });
    assert.deepEqual(filtered.pads, [0, 0]);
    assert.ok(Math.abs(filtered.gap) <= 1, "filtering left a gap above the retained row");
    await view.locator("input.lib-skillq").fill("");
    await page.waitForFunction(() => document.querySelectorAll("#view-library .lib-vl > .lib-skill").length === 150);
    const sorting = view.locator('.sortby[data-sort="libSkills"] .opt');
    await sorting.nth(0).click();
    const group = view.locator('.lib-group[data-group="my:Release"]');
    await group.locator(".lib-grouphead").click();
    await page.waitForFunction(() => document.querySelectorAll('#view-library .lib-group[data-group="my:Release"] .lib-vl > .lib-skill').length === 75);
    const foldedRow = await group.locator(".lib-skill").first().elementHandle();
    await group.locator(".lib-grouphead").click();
    await group.locator(".lib-vl").waitFor({ state: "detached" });
    await group.locator(".lib-grouphead").click();
    await page.waitForFunction(() => document.querySelectorAll('#view-library .lib-group[data-group="my:Release"] .lib-vl > .lib-skill').length === 75);
    assert.equal(await foldedRow.evaluate((row) => row === document.querySelector('#view-library .lib-group[data-group="my:Release"] .lib-vl > .lib-skill')), true, "folding replaced the retained row");
    await frames();
    assert.deepEqual(await group.locator(".lib-vpad").evaluateAll((pads) => pads.map((p) => p.offsetHeight)), [0, 0], "reopening a group left reserved space");
    await sorting.nth(1).click();
    await page.waitForFunction(() => document.querySelectorAll("#view-library .lib-vl > .lib-skill").length === 150);
    await page.locator('button[data-view="providers"]').click();
    assert.equal(await page.evaluate(() => window.skillSizeChecks.watched.size), 0, "closed Library kept observing its rows");
    await page.locator('button[data-view="library"]').click();
    await page.waitForFunction(() => window.skillSizeChecks.watched.size > 0);
    await view.locator(".lib-skill").first().waitFor();
    assert.deepEqual(posts, []);
    assert.deepEqual(errors, []);
    await ctx.close();
  });
  test(engine + ": skill lists recover after a failed import and ignore a visit left while loading", async (t) => {
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: process.env.PLAYWRIGHT_CHANNEL || "chromium" }));
    t.after(() => browser.close());
    for (const step of ["failed import", "delayed import", "delayed library"]) await t.test(step, async () => {
      const ctx = await browser.newContext({ viewport: { width: 420, height: 760 }, reducedMotion: "reduce" });
      t.after(() => ctx.close());
      await ctx.addInitScript(() => localStorage.setItem("magpie.libTab", "skills"));
      const state = { lib: {
        dir: `${HOME}/.magpie/library`, home: HOME, agents: [agent("claude", "Claude Code", "claudecode-color")],
        instructions: { agents: [], sets: [] }, servers: [], foundServers: [], projects: [], foundSkills: [],
        skills: [{ ...local(longName, true), edited: true }],
      } };
      const page = await ctx.newPage(), errors = [], posts = [];
      page.setDefaultTimeout(10000);
      page.setDefaultNavigationTimeout(60000);
      page.on("pageerror", (e) => errors.push(e.message));
      const serve = server("en", state, posts);
      let release, reached;
      const held = new Promise((resolve) => { release = resolve; });
      const started = new Promise((resolve) => { reached = resolve; });
      let first = true;
      await page.route("**/*", async (route) => {
        const u = new URL(route.request().url());
        if (first && (step === "delayed library" ? u.pathname === "/api/library" : u.pathname.endsWith("/skill-list.js"))) {
          first = false;
          reached();
          if (step === "failed import") return route.abort("failed");
          await held;
        }
        return serve(route);
      });
      await page.goto("http://magpie.test/");
      await page.locator('button[data-view="library"]').click();
      await started;
      if (step === "failed import") {
        await page.waitForFunction(() => document.querySelector("#status")?.classList.contains("err") || document.querySelector("#view-library .slot-error"));
        assert.equal(await page.locator("#view-library .slot-error").count(), 0, "a recoverable import broke the page hook");
      }
      await page.locator('button[data-view="providers"]').click();
      if (step !== "failed import") {
        await page.evaluate(() => {
          window.hiddenLibraryChanges = 0;
          new MutationObserver(() => window.hiddenLibraryChanges++).observe(document.querySelector("#view-library"), { childList: true, subtree: true });
        });
        release();
        // A fetch after the held response gives both import and API continuations
        // a turn before we inspect the page that the user has already left
        await page.evaluate(async () => { await fetch("/api/library"); for (let i = 0; i < 8; i++) await new Promise(requestAnimationFrame); });
        assert.equal(await page.evaluate(() => window.hiddenLibraryChanges), 0, "the previous visit rendered the hidden Library");
      }
      await page.locator('button[data-view="library"]').click();
      await page.locator("#view-library .lib-skill .lib-manual").waitFor();
      assert.equal(await page.locator("#view-library .slot-error").count(), 0);
      assert.deepEqual(errors, []);
      assert.deepEqual(posts, []);
      await ctx.close();
    });
  });
}

// Run with Node's test runner and Playwright on the module path; see README.md.
// Routing names the routing groups and providers a request meets. Each name
// that still has a settings page is a link to it: the stage's group headings,
// a route's provider heading, the request row's group and answering provider,
// and the provider headings under Accounts and keys. A dashed underline says
// it can be opened and turns solid under the pointer. Opening one marks the
// group card or provider editor (rt-found). Following a link must not select
// its request, fold the stage heading it sits in, or take the group filter.
// A group or provider no longer in the current lists stays plain text. Every
// language, Chromium and WebKit, wide and a phone's width. The API is faked.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");
const { provPrefsProviders } = require("./reader.cjs");

const assets = path.resolve(__dirname, "../assets");
const LANGS = ["en", "zh", "zh-TW", "ja", "de"];
const now = new Date().toISOString();
const model = "gpt-6-astra";
const seat = (provider, name, who) => ({
  id: `${provider}#${who}`,
  provider,
  name,
  who,
  kind: "key",
  model,
  routing: "",
});
const alpha = seat("alpha", "Alpha Provider", "alpha-key");
const beta = seat("beta", "Beta Provider", "beta-key");
const ghost = seat("ghost", "Ghost Provider", "ghost-key");
const nested = { id: "nested", name: "Nested Group", ref: "group/nested-ref", routing: "order" };
const team = {
  id: "team",
  name: "Routing Alpha",
  ref: "group/team-ref",
  routing: "order",
  members: [`alpha/${model}`],
  memberInfo: [{ id: `alpha/${model}`, ready: true, provider: "alpha", name: "Alpha Provider" }],
  subs: [nested],
};
const attempt = (w, extra = {}) => ({
  id: w.id,
  model,
  start: now,
  done: true,
  status: 200,
  ms: 900,
  ...extra,
});
const route = (id, agent, asked, provider, order, extra = {}) => ({
  id,
  seq: id,
  time: now,
  agent,
  model: asked,
  provider,
  done: true,
  status: 200,
  ms: 900,
  tokens: 1200,
  order,
  tries: [attempt(order[0])],
  ...extra,
});
const routes = [
  route(1, "codex", "group/team-ref", "alpha", [{ ...alpha, via: ["nested"] }], {
    group: {
      id: "team",
      name: "Routing Alpha",
      ref: "group/team-ref",
      routing: "order",
      members: [`alpha/${model}`],
      subs: [nested],
    },
  }),
  route(2, "pi", model, "beta", [beta]),
  route(3, "opencode", "group/missing-ref", "ghost", [ghost], {
    group: {
      id: "missing",
      name: "Missing Group",
      ref: "group/missing-ref",
      routing: "order",
      members: [`ghost/${model}`],
    },
  }),
];

function serve(lang) {
  const providers = provPrefsProviders(["alpha", "beta"], {
    alpha: "Alpha Provider",
    beta: "Beta Provider",
  });
  return async (request) => {
    const url = new URL(request.request().url());
    const json = (data) => request.fulfill({ json: data });
    if (url.pathname === "/boot.js") {
      return request.fulfill({
        contentType: "text/javascript",
        body: `window.bootPrefs={lang:${JSON.stringify(lang)},theme:"light",web:true};`,
      });
    }
    if (url.pathname === "/wails/runtime.js") {
      return request.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    }
    if (url.pathname === "/api/state") {
      return json({
        agents: [
          { id: "codex", name: "Codex", path: "/test/codex.json", fields: [] },
          { id: "pi", name: "Pi", path: "/test/pi.json", fields: [] },
          { id: "opencode", name: "OpenCode", path: "/test/opencode.json", fields: [] },
        ],
        profiles: [],
        settings: { lang, theme: "light" },
      });
    }
    if (url.pathname === "/api/gateway/trace") {
      if (url.searchParams.get("wait")) return new Promise(() => {});
      return json({
        mine: true,
        now,
        seq: routes.length,
        totals: { requests: routes.length, rerouted: 0, errors: 0 },
        routes,
      });
    }
    if (url.pathname === "/api/gateway/history") return json({ cut: false, days: [], routes: [] });
    if (url.pathname === "/api/groups") {
      return json({ groups: [team, nested], pools: [], models: [], deciders: [] });
    }
    if (url.pathname === "/api/providers") return json(providers);
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = {
      ".html": "text/html",
      ".js": "text/javascript",
      ".css": "text/css",
      ".svg": "image/svg+xml",
      ".png": "image/png",
    }[path.extname(file)];
    try {
      await request.fulfill({ body: await fs.readFile(file), contentType });
    } catch {
      await request.fulfill({ status: 404, body: "" });
    }
  };
}

async function backToRouting(page) {
  await page.evaluate(() => window.show("routing"));
  await page.locator("#view-routing").waitFor({ state: "visible" });
}

async function closeProvider(page) {
  const cancel = page.locator("#modal:not([hidden]) .editor .ed-cancel");
  if (await cancel.count()) await cancel.click();
  await page.locator("#modal:not([hidden]) .editor").waitFor({ state: "detached" }).catch(() => {});
  await backToRouting(page);
}

const decoration = (locator) => locator.evaluate((e) => getComputedStyle(e).textDecorationStyle);

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  test(`${engine}: Routing names open their group or provider without taking another control`, async (t) => {
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
    t.after(() => browser.close());
    for (const lang of LANGS) {
      for (const width of [1100, 420]) {
        await t.test(`${lang} ${width}px`, async () => {
          const context = await browser.newContext({ viewport: { width, height: 900 }, reducedMotion: "reduce" });
          try {
            const page = await context.newPage();
            page.setDefaultTimeout(8000);
            page.setDefaultNavigationTimeout(60000);
            const errors = [];
            page.on("pageerror", (error) => errors.push(error.message));
            await page.route("**/*", serve(lang));
            await page.goto("http://magpie.test/?view=routing");
            await page.locator(".rt-req").nth(2).waitFor({ timeout: 15000 });
            await page.locator(".rt-sub").first().waitFor({ timeout: 15000 });
            await page.locator('.rt-prov .rt-entity-link[data-provider-id="alpha"]').waitFor({ timeout: 15000 });

            // A group heading opens its card. It is a link, not the fold.
            const stageGroup = page.locator(".rt-accts > li.rt-sub", {
              has: page.locator("b", { hasText: "Routing Alpha" }),
            });
            const stageGroupLink = stageGroup.locator('b[data-group-id="team"]');
            await stageGroupLink.waitFor();
            const expanded = await stageGroup.getAttribute("aria-expanded");
            assert.equal(await stageGroupLink.getAttribute("role"), "link");
            assert.equal(await stageGroupLink.getAttribute("tabindex"), "0");
            assert.equal(await decoration(stageGroupLink), "dashed");
            await stageGroupLink.hover();
            assert.equal(await decoration(stageGroupLink), "solid");
            await stageGroupLink.click();
            const groupsView = page.locator("#view-groups");
            await groupsView.waitFor({ state: "visible" });
            const teamCard = groupsView.locator('.rt-group[data-id="team"].rt-found');
            await teamCard.waitFor();
            assert.equal(await groupsView.locator(".rt-gfilter").isVisible(), true);

            // The destination filter still works after arriving by a link.
            const filter = groupsView.locator(".rt-gfilter");
            await filter.fill("Routing Alpha");
            await groupsView.locator('.rt-group[data-id="team"]').waitFor({ state: "visible" });
            await page.waitForFunction(() => {
              const row = document.querySelector('#view-groups .rt-group[data-id="nested"]');
              return !row || row.getClientRects().length === 0;
            });
            await filter.fill("");
            await groupsView.locator('.rt-group[data-id="nested"]').waitFor({ state: "visible" });

            // Back to Routing with the origin focused and the fold as it was.
            const back = groupsView.locator(".rt-gback");
            await back.click();
            await page.locator("#view-routing").waitFor({ state: "visible" });
            assert.equal(
              await page.evaluate(() => document.activeElement?.matches('.rt-accts > li.rt-sub b[data-group-id="team"]')),
              true,
              "the stage group has the keyboard again",
            );
            assert.equal(
              await page.locator(".rt-accts > li.rt-sub", {
                has: page.locator("b", { hasText: "Routing Alpha" }),
              }).getAttribute("aria-expanded"),
              expanded,
              "following the group link did not fold it",
            );

            // The request's group opens the same card and leaves the request
            // selected as it was.
            const groupRow = page.locator(".rt-req", {
              has: page.locator('.asked .m', { hasText: "group/team-ref" }),
            });
            const groupLink = groupRow.locator('.asked .rt-entity-link[data-group-id="team"]');
            await groupLink.waitFor();
            assert.equal(await groupRow.getAttribute("aria-pressed"), "false");
            await groupLink.click();
            await groupsView.waitFor({ state: "visible" });
            await groupsView.locator('.rt-group[data-id="team"].rt-found').waitFor();
            await groupsView.locator(".rt-gback").click();
            await page.locator("#view-routing").waitFor({ state: "visible" });
            assert.equal(
              await page.locator(".rt-req", {
                has: page.locator('.asked .m', { hasText: "group/team-ref" }),
              }).getAttribute("aria-pressed"),
              "false",
              "the link did not select its request",
            );

            // A provider heading on the stage opens its editor and marks it.
            const stageProvider = page.locator(".rt-sub", {
              has: page.locator('b[data-provider-id="beta"]'),
            }).locator('b[data-provider-id="beta"]');
            await stageProvider.waitFor();
            await stageProvider.click();
            const betaEditor = page.locator('#modal:not([hidden]) .editor[data-provider="beta"].rt-found');
            await betaEditor.waitFor();
            assert.equal((await betaEditor.locator(".ehead b").textContent()).trim(), "Beta Provider");
            await closeProvider(page);

            // The answering provider on a request row opens its own editor,
            // without selecting that row.
            const alphaRow = page.locator(".rt-req", {
              has: page.locator('.asked .m', { hasText: "group/team-ref" }),
            });
            const answerLink = alphaRow.locator('.to .rt-entity-link[data-provider-id="alpha"]');
            await answerLink.waitFor();
            await answerLink.click();
            const alphaEditor = page.locator('#modal:not([hidden]) .editor[data-provider="alpha"].rt-found');
            await alphaEditor.waitFor();
            assert.equal((await alphaEditor.locator(".ehead b").textContent()).trim(), "Alpha Provider");
            await closeProvider(page);
            assert.equal(await alphaRow.getAttribute("aria-pressed"), "false", "the answer link did not select its request");

            // The provider heading under Accounts and keys is the same way.
            const actHead = page.locator(".rt-prov", {
              has: page.locator('b[data-provider-id="alpha"]'),
            }).locator('b[data-provider-id="alpha"]');
            await actHead.click();
            await page.locator('#modal:not([hidden]) .editor[data-provider="alpha"].rt-found').waitFor();
            await closeProvider(page);

            // A plain request click still selects it, and the request row's
            // keyboard remains that of a button.
            const betaRow = page.locator(".rt-req", {
              has: page.locator(".said", { hasText: "Beta Provider" }),
            });
            await betaRow.locator(".at").click();
            await page.waitForFunction(() => document.querySelector(".rt-req[aria-pressed=true] .said")?.textContent.includes("Beta Provider"));
            const ghostRow = page.locator(".rt-req", {
              has: page.locator('.asked .m', { hasText: "group/missing-ref" }),
            });
            await ghostRow.focus();
            await page.keyboard.press("Enter");
            await page.waitForFunction(() => document.querySelector(".rt-req[aria-pressed=true] .asked .m")?.textContent === "group/missing-ref");

            // Missing objects stay text. Their row remains selectable.
            assert.equal(await ghostRow.locator(".asked .m.rt-entity-link").count(), 0);
            assert.equal(await ghostRow.locator('.to .rt-entity-link[data-provider-id="ghost"]').count(), 0);
            assert.equal(await page.locator('.rt-prov b[data-provider-id="ghost"]').count(), 0);
            assert.equal(await page.locator('.rt-sub b[data-group-id="missing"]').count(), 0);
            assert.equal(await page.locator('.rt-sub b[data-provider-id="ghost"]').count(), 0);
            await ghostRow.locator(".asked .m").click();
            assert.equal(await page.locator("#view-routing").isVisible(), true, "missing group stays on Routing");
            assert.equal(await ghostRow.getAttribute("aria-pressed"), "true");

            assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), true);
            assert.deepEqual(errors, []);
          } finally {
            await context.close();
          }
        });
      }
    }
  });
}

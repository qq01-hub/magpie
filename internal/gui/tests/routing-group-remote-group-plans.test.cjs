// Run with Node's test runner and Playwright on the module path; see README.md.
// Issue #8903: a routing group member that is a Remote magpie's own routing
// group (office/group/astra) gets a quota line per provider the remote told
// in magpie_cards (memberInfo.cards array), using nearest-parent matching for
// relays and deduplicating providers shared with other members. A remote
// routing group whose providers all have bars is omitted from the remaining
// members line; one with an unread/unbarred provider stays on it. A remote
// too old to tell magpie_cards (or one that told none) shows no quota line
// and stays on the members line: unknown stays unknown.
// Every language, Chromium and WebKit, wide and a phone's width.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(process.env.MAGPIE_ROUTING_ASSETS || path.join(__dirname, "../assets"));
const models = [
  { id: "office/group/astra", name: "Astra", providerName: "Office", icon: "generic" },
  { id: "office/codex/gpt-6", name: "GPT-6", providerName: "Office", icon: "generic" },
  { id: "office/group/partial", name: "Partial Group", providerName: "Office", icon: "generic" },
  { id: "office/group/old", name: "Old Group", providerName: "Office", icon: "generic" },
  { id: "office/group/empty", name: "Empty Group", providerName: "Office", icon: "generic" },
];
const groups = [
  {
    // all told providers have quota bars, and office/codex is shared with a direct member
    id: "astra", name: "Astra Mix", routing: "order", ready: true,
    members: ["office/group/astra", "office/codex/gpt-6"],
    memberInfo: [
      { id: "office/group/astra", ready: true, provider: "office", name: "Office", model: "group/astra", cards: ["office/codex", "office/home/claude", "office/relay/strata"] },
      { id: "office/codex/gpt-6", ready: true, provider: "office", name: "Office", model: "codex/gpt-6", cards: ["office/codex"] },
    ],
  },
  {
    // partial: codex has a bar while kiro couldn't be read; old/empty have no cards told
    id: "part", name: "Partial Mix", routing: "order", ready: true,
    members: ["office/group/partial", "office/group/old", "office/group/empty"],
    memberInfo: [
      { id: "office/group/partial", ready: true, provider: "office", name: "Office", model: "group/partial", cards: ["office/codex", "office/kiro"] },
      { id: "office/group/old", ready: true, provider: "office", name: "Office", model: "group/old" },
      { id: "office/group/empty", ready: true, provider: "office", name: "Office", model: "group/empty" },
    ],
  },
  {
    // remote too old to tell magpie_cards: no quota line at all
    id: "oldonly", name: "Old Only", routing: "order", ready: true,
    members: ["office/group/old"],
    memberInfo: [
      { id: "office/group/old", ready: true, provider: "office", name: "Office", model: "group/old" },
    ],
  },
];
const at = (days) => new Date(Date.now() + days * 864e5).toISOString();
const remote = (provider, name, more) => ({ provider, name, from: "Office", kind: "subscription", icon: "generic", readAt: new Date().toISOString(), ...more });
const quotas = [
  remote("office/codex", "ChatGPT · Office", { plan: "Plus", user: "a@remote.example",
    windows: [{ name: "5 hours", used: 20, resetsAt: at(0.1) }, { name: "7 days", used: 75, resetsAt: at(3) }] }),
  ...[10, 30].map((used, i) => remote("office/home/claude", "Claude · Home · Office", { plan: "Max", user: `${"bc"[i]}@remote.example`,
    windows: [{ name: "7 days", used, resetsAt: at(5) }] })),
  remote("office/relay", "Relay · Office", { kind: "plan", windows: [{ name: "Credits", amount: 300, limit: 1000, unit: "credits", resetsAt: at(20) }] }),
  remote("office/kiro", "Kiro · Office", { user: "k@remote.example", error: "401 Unauthorized", windows: [] }),
  remote("office/~groups", "Routing groups · Office", { error: "remote magpie doesn't tell which providers its routing groups use, so their quotas aren't shown; update magpie on that computer (group/old)", windows: [] }),
  remote("office", "Office", { error: "nothing read on that magpie yet; refresh to have it read", windows: [] }),
];
const expect = {
  "office/codex": ["ChatGPT · Office", 25],
  "office/home/claude": ["Claude · Home · Office", 80],
  "office/relay": ["Relay · Office", 70],
};
const words = {
  en: { "office/codex": "7d 25% left", "office/home/claude": "7d 80% left", "office/relay": "700 / 1,000 credits left", accounts: "2 accounts" },
  zh: { "office/codex": "7d 剩余 25%", "office/home/claude": "7d 剩余 80%", "office/relay": "剩余 700 / 1,000 积分", accounts: "2 个账号" },
  "zh-TW": { "office/codex": "7d 剩餘 25%", "office/home/claude": "7d 剩餘 80%", "office/relay": "剩餘 700 / 1,000 積分", accounts: "2 個帳號" },
  ja: { "office/codex": "7d 残り 25%", "office/home/claude": "7d 残り 80%", "office/relay": "残り 700 / 1,000 クレジット", accounts: "2 個のアカウント" },
  de: { "office/codex": "7d 25% übrig", "office/home/claude": "7d 80% übrig", "office/relay": "700 / 1,000 Credits übrig", accounts: "2 Konten" },
};

function serve(lang, web) {
  const state = { agents: [{ id: "claude", name: "Claude Code", path: "/test/claude", fields: [] }], profiles: [], settings: { lang, theme: "light" } };
  return async (r) => {
    const url = new URL(r.request().url());
    const json = (data) => r.fulfill({ json: data });
    if (url.pathname === "/boot.js") return r.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:"${lang}",theme:"light",web:${web}};` });
    if (url.pathname === "/wails/runtime.js") return r.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return json(state);
    if (url.pathname === "/api/plugins") return json({ plugins: [] });
    if (url.pathname === "/api/gateway/trace") {
      if (url.searchParams.get("wait")) return new Promise(() => {});
      return json({ mine: true, now: new Date().toISOString(), seq: 0, totals: { requests: 0, rerouted: 0, errors: 0 }, routes: [] });
    }
    if (url.pathname === "/api/gateway/history") return json({ cut: false, days: [], routes: [] });
    if (url.pathname === "/api/groups") return json({ models, pools: [], deciders: [], found: true, groups, templates: [] });
    if (url.pathname === "/api/usage/quotas") return json(quotas);
    if (url.pathname === "/api/providers") return json({ providers: [], presets: [], excluded: [], gateway: { running: true, window: true, url: "http://127.0.0.1:3999" } });
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    await r.fulfill({ body: await fs.readFile(file), contentType });
  };
}

const boot = 15000;

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const lang of Object.keys(words)) {
    for (const { width, web } of [{ width: 1280, web: false }, { width: 420, web: true }]) {
      const w = words[lang];
      test(`${engine} ${lang} ${width}px: a Remote routing group member shows each told provider's bar and keeps untold groups bare`, async (t) => {
        const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
        t.after(() => browser.close());
        const page = await (await browser.newContext({ viewport: { width, height: 760 }, reducedMotion: "reduce" })).newPage();
        page.setDefaultTimeout(5000);
        page.setDefaultNavigationTimeout(60000);
        const errors = [];
        page.on("pageerror", (e) => errors.push(e.message));
        await page.route("**/*", serve(lang, web));
        await page.goto("http://magpie.test/?view=groups");
        await page.locator('#view-groups .rt-group[data-id="astra"]').waitFor({ timeout: boot });
        await page.waitForFunction(() => document.querySelectorAll('#view-groups .rt-group[data-id="astra"] .rt-gquota').length >= 3, null, { timeout: boot });

        const readBars = (gid) => page.$$eval(`#view-groups .rt-group[data-id="${gid}"] .rt-gquota`, (ls) => ls.map((l) => {
          const box = (e) => { const r = e.getBoundingClientRect(); return { x: r.left, r: r.right, w: r.width }; };
          const bar = l.querySelector(".rt-pbar"), i = bar?.querySelector("i");
          return { p: l.dataset.provider, name: l.querySelector(".pv")?.textContent, fig: l.querySelector(".fig")?.textContent, title: l.title, bar: bar && box(bar), i: i && box(i), over: l.scrollWidth - l.clientWidth };
        }));

        // astra: one bar per told provider, codex deduplicated across Astra + direct member
        const astraBars = await readBars("astra");
        assert.deepEqual(astraBars.map((g) => g.p), ["office/codex", "office/home/claude", "office/relay"]);
        for (const g of astraBars) {
          assert.equal(g.name, expect[g.p][0], `${g.p}: named as on Usage`);
          assert.equal(g.fig, w[g.p], `${g.p}: what is left`);
          const filled = (100 * g.i.w) / g.bar.w;
          assert.ok(Math.abs(filled - expect[g.p][1]) <= 2, `${g.p}: ${expect[g.p][1]}% filled (${filled.toFixed(1)}%)`);
          assert.ok(g.over <= 0, `${g.p}: nothing spills (${g.over}px)`);
        }
        const xs = astraBars.map((g) => g.bar.x), ws = astraBars.map((g) => g.bar.w);
        assert.ok(Math.max(...xs) - Math.min(...xs) <= 0.5, `bars align (${xs.join(", ")})`);
        assert.ok(Math.max(...ws) - Math.min(...ws) <= 0.5, `bars equal width (${ws.join(", ")})`);
        assert.ok(astraBars.find((g) => g.p === "office/home/claude").title.includes(w.accounts));
        // every member of astra is accounted for by bars: no visible members line while plans are shown
        const astraVisibleMembers = await page.$$eval('#view-groups .rt-group[data-id="astra"] .main > .mem:not(.rt-gquota)', (ms) => ms.filter((m) => m.offsetParent && m.querySelector(".mbr")).length);
        assert.equal(astraVisibleMembers, 0, "astra has no remaining members line when all told providers have bars");

        // part: codex bar is drawn, kiro/old/empty have no bars, and all three members stay visible
        const partBars = await readBars("part");
        assert.deepEqual(partBars.map((g) => g.p), ["office/codex"]);
        const partMem = await page.$$eval('#view-groups .rt-group[data-id="part"] .main > .mem:not(.rt-gquota)', (ms) => ms.filter((m) => m.offsetParent && m.querySelector(".mbr")).map((m) => m.textContent).join(" "));
        for (const m of ["Partial Group", "Old Group", "Empty Group"]) {
          assert.ok(partMem.includes(m), `${m} stays on members line: ${partMem}`);
        }

        // oldonly: remote too old to tell magpie_cards shows zero bars and keeps the member visible
        const oldBars = await readBars("oldonly");
        assert.deepEqual(oldBars, []);
        const oldMem = await page.$$eval('#view-groups .rt-group[data-id="oldonly"] .main > .mem:not(.rt-gquota)', (ms) => ms.filter((m) => m.offsetParent && m.querySelector(".mbr")).map((m) => m.textContent).join(" "));
        assert.ok(oldMem.includes("Old Group"), `Old Group stays visible: ${oldMem}`);

        // no account emails anywhere on the cards or tooltips
        const said = await page.$eval("#view-groups", (c) =>
          [c.innerText, ...[...c.querySelectorAll("[title]")].map((e) => e.title), ...[...c.querySelectorAll("[aria-label]")].map((e) => e.getAttribute("aria-label"))].join("\n"));
        assert.ok(!/@remote\.example/.test(said), `remote account leaked: ${said.match(/\S*@\S*/)?.[0]}`);

        // Hide plans restores Astra on the members line and hides all bars
        const toggle = page.locator("#view-groups .rt-gplans");
        await toggle.click();
        const astraFull = await page.$$eval('#view-groups .rt-group[data-id="astra"] .main > .mem:not(.rt-gquota)', (ms) => ms.filter((m) => m.offsetParent && m.querySelector(".mbr")).map((m) => m.textContent).join(" "));
        assert.ok(astraFull.includes("Astra") && astraFull.includes("GPT-6"), `Hide plans restores members: ${astraFull}`);
        assert.equal(await page.locator('#view-groups .rt-group[data-id="astra"] .rt-gquota').first().isVisible(), false);

        const pageOver = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
        assert.ok(pageOver <= 0, `no sideways scroll (${pageOver}px)`);
        assert.deepEqual(errors, []);
      });
    }
  }
}

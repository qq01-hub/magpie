// Run with Node's test runner and Playwright on the module path; see README.md.
// #8909: when every magpie model is hidden for a wired Claude Code (or Claude
// Desktop), its tier, subagent, auto mode and advisor options become empty,
// yet the Tiers section and tray/Desktop squares must stay so current values
// can still be seen, cleared back to default/Same as model/Not set, or set by
// typing a model id. Unwired agents with empty options still render none of
// these entries. No click scrolls the page, and narrow viewports do not
// overflow. No backend: the API is faked here.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(__dirname, "../assets");
const tiers = ["opus", "sonnet", "haiku", "fable"];
const levels = ["low", "medium", "high"].map((value) => ({ value }));
const ownClaude = [
  { value: "opus", label: "Opus", group: "Claude Code", direct: "Anthropic" },
  { value: "sonnet", label: "Sonnet", group: "Claude Code", direct: "Anthropic" },
];
const hiddenModels = { shown: 0, listed: 2, by: [], names: [] };

const claudeHidden = (id, { wsl, haiku = "", wired = true } = {}) => ({
  id,
  name: "Claude Code",
  path: wsl ? "\\\\wsl.localhost\\Ubuntu\\home\\me\\.claude\\settings.json" : "/test/settings.json",
  icon: "claudecode-color",
  wired,
  ...(wsl ? { wsl } : {}),
  models: hiddenModels,
  fields: [
    { key: "model", label: "model", value: wired ? "magpie/v/glm" : "opus", options: ownClaude },
    { key: "effort", label: "effort", value: "high", options: levels },
    ...tiers.map((tier) => ({ key: tier, label: tier, value: tier === "haiku" ? haiku : "", options: [] })),
    ...tiers.map((tier) => ({ key: tier + "_effort", label: tier + " effort", value: "", options: wired ? levels : [] })),
    { key: "subagent", label: "subagents", value: "", options: [] },
    { key: "subagent_effort", label: "subagent effort", value: "", options: wired ? levels : [] },
    { key: "auto_mode", label: "auto mode", value: "", options: [] },
    { key: "advisor", label: "advisor model", value: "", options: [] },
  ],
});

const desktopHidden = ({ haiku = "", wired = true } = {}) => ({
  id: "claude-desktop",
  name: "Claude Desktop",
  path: "/test/claude_desktop_config.json",
  icon: "claude-color",
  wired,
  models: hiddenModels,
  fields: [
    { key: "provider", label: "provider", value: wired ? "magpie" : "", options: [{ value: "magpie", label: "magpie", icon: "magpie" }] },
    ...tiers.map((tier) => ({ key: tier, label: tier, value: tier === "haiku" ? haiku : "", options: [] })),
    { key: "subagent_model", label: "subagent model", value: "", options: [] },
    { key: "subagent_effort", label: "subagent effort", value: "", options: wired ? levels : [] },
  ],
});

const WSL = "claude@wsl:Ubuntu";
const freshWired = () => ({
  agents: [
    claudeHidden("claude", { haiku: "magpie/v/flash" }),
    claudeHidden(WSL, { wsl: "Ubuntu" }),
    desktopHidden({ haiku: "magpie/v/flash" }),
  ],
  profiles: [],
});
const freshUnwired = () => ({
  agents: [
    claudeHidden("claude", { wired: false }),
    desktopHidden({ wired: false }),
  ],
  profiles: [],
});

function server(lang, initial, sets) {
  let cur = initial();
  return async (route) => {
    const req = route.request(), url = new URL(req.url());
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:"${lang}",theme:"light",web:true};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return route.fulfill({ json: { ...cur, settings: { lang, theme: "light", guideHidden: true } } });
    if (url.pathname === "/api/set") {
      const body = req.postDataJSON();
      sets.push(body);
      cur = JSON.parse(JSON.stringify(cur));
      cur.agents.find((a) => a.id === body.agent).fields.find((f) => f.key === body.field).value = body.value;
      return route.fulfill({ json: { ...cur, settings: { lang, theme: "light", guideHidden: true } } });
    }
    if (url.pathname === "/api/window/fit") return route.fulfill({ status: 204 });
    if (url.pathname === "/api/usage/quotas") return route.fulfill({ json: [] });
    if (url.pathname === "/api/groups") return route.fulfill({ json: { groups: [] } });
    if (url.pathname === "/api/agents/cli") return route.fulfill({ json: { agents: {}, pending: false } });
    if (url.pathname === "/api/providers") return route.fulfill({ json: { providers: [], gateway: { running: true } } });
    if (url.pathname === "/api/plugins") return route.fulfill({ json: { plugins: [] } });
    if (url.pathname.startsWith("/api/")) return route.fulfill({ json: {} });
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    await route.fulfill({ body: await fs.readFile(file), contentType });
  };
}

const W = {
  en: {
    tiers: "Tiers",
    same: "Same as model",
    sameBtn: "same as model",
    notSet: "Not set",
    current: "current value",
    typed: "use as typed",
    ownPick: "Claude Code's own pick",
    def: "Default",
    off: "Off",
  },
  zh: {
    tiers: "档位",
    same: "同主模型",
    sameBtn: "同主模型",
    notSet: "未设置",
    current: "当前值",
    typed: "按输入使用",
    ownPick: "由 Claude Code 自己挑选",
    def: "默认",
    off: "关闭",
  },
  "zh-TW": {
    tiers: "檔位",
    same: "同主模型",
    sameBtn: "同主模型",
    notSet: "未設定",
    current: "目前值",
    typed: "按輸入使用",
    ownPick: "由 Claude Code 自己挑選",
    def: "預設",
    off: "關閉",
  },
  ja: {
    tiers: "階層",
    same: "モデルと同じ",
    sameBtn: "モデルと同じ",
    notSet: "未設定",
    current: "現在の値",
    typed: "入力どおりに使用",
    ownPick: "Claude Code が自分で選ぶ",
    def: "デフォルト",
    off: "オフ",
  },
  de: {
    tiers: "Stufen",
    same: "Wie Modell",
    sameBtn: "wie Modell",
    notSet: "Nicht festgelegt",
    current: "aktueller Wert",
    typed: "wie eingegeben verwenden",
    ownPick: "wählt Claude Code selbst",
    def: "Standard",
    off: "Aus",
  },
};

const row = (id) => `.row.agent[data-id="${id}"]`;

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const lang of ["en", "zh", "zh-TW", "ja", "de"]) {
    for (const width of [1100, 560]) {
      test(`${engine} ${lang} ${width}px: wired Claude Code and Claude Desktop keep Tiers entries when all models are hidden`, async (t) => {
        const w = W[lang];
        const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
        const page = await browser.newPage({ viewport: { width, height: 800 } });
        page.setDefaultTimeout(5000);
        page.setDefaultNavigationTimeout(60000);
        const errors = [], sets = [];
        page.on("pageerror", (e) => errors.push(e.message));
        await page.route("**/*", server(lang, freshWired, sets));
        t.after(() => browser.close());
        await page.goto("http://magpie.test/");
        await page.locator(row("claude")).waitFor();

        // Local Claude Code: Tiers block stays with all 4 tiers, their efforts, Subagents, Auto mode, Advisor
        await page.locator(`${row("claude")} .ag-link`).click();
        await page.locator(`${row("claude")} .ag-exp`).waitFor();
        const headings = await page.locator(`${row("claude")} .ag-exp .ag-k`).allTextContents();
        assert.ok(headings.includes(w.tiers), `missing Tiers section: ${JSON.stringify(headings)}`);
        const picks = await page.locator(`${row("claude")} .ag-exp .field.ag-pick`).evaluateAll((es) => es.map((e) => e.dataset.key));
        assert.deepEqual(picks, ["opus", "sonnet", "haiku", "fable", "subagent", "auto_mode", "advisor"]);
        const effs = await page.locator(`${row("claude")} .ag-exp .field.ag-eff`).evaluateAll((es) => es.map((e) => e.dataset.key));
        assert.deepEqual(effs, ["opus_effort", "sonnet_effort", "haiku_effort", "fable_effort", "subagent_effort"]);
        assert.equal(await page.locator(`${row("claude")} .field.extra[data-key="tiers"]`).count(), 0);
        assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "narrow Agents view overflows");

        // Clearing a previously set tier back to "Same as model" works with empty options
        const haikuBtn = page.locator(`${row("claude")} .ag-exp .field.ag-pick[data-key="haiku"]`);
        assert.equal(await haikuBtn.locator(".v").textContent(), "magpie/v/flash");
        const y = await page.evaluate(() => scrollY);
        await haikuBtn.click();
        await page.locator("#pop:not([hidden]) #list li").first().waitFor();
        assert.equal(await page.evaluate(() => scrollY), y, "opening picker scrolled the page");
        const haikuRows = await page.locator("#pop #list li[data-i]").evaluateAll((es) => es.map((e) => [e.querySelector(".v")?.textContent, e.querySelector(".n")?.textContent || ""]));
        assert.equal(haikuRows[0][0], w.same);
        assert.deepEqual(haikuRows[1], ["magpie/v/flash", w.current]);
        await page.locator("#pop #list li[data-i]").first().click();
        await page.waitForFunction(() => document.querySelector('.row.agent[data-id="claude"] .ag-exp .field[data-key="haiku"] .v.empty'));
        assert.deepEqual(sets.at(-1), { agent: "claude", field: "haiku", value: "" });
        assert.equal(await haikuBtn.locator(".v").textContent(), w.sameBtn);

        // Typing a custom/hidden model id works in tiers, subagents, auto mode and advisor
        for (const [key, typed, resetText] of [
          ["opus", "magpie/v/glm", w.same],
          ["subagent", "magpie/v/flash", w.ownPick],
          ["auto_mode", "magpie/v/flash", w.def],
          ["advisor", "magpie/v/flash", w.off],
        ]) {
          const btn = page.locator(`${row("claude")} .ag-exp .field.ag-pick[data-key="${key}"]`);
          await btn.click();
          await page.locator("#pop:not([hidden]) #q").waitFor();
          await page.locator("#pop #q").fill(typed);
          const customRow = page.locator("#pop #list li.custom[data-i]");
          await customRow.waitFor();
          assert.equal(await customRow.locator(".v").textContent(), typed);
          assert.equal(await customRow.locator(".n").textContent(), w.typed);
          await customRow.click();
          await page.waitForFunction((k) => document.querySelector(`.row.agent[data-id="claude"] .ag-exp .field[data-key="${k}"] .v:not(.empty)`), key);
          assert.deepEqual(sets.at(-1), { agent: "claude", field: key, value: typed });

          await btn.click();
          await page.locator("#pop:not([hidden]) #list li[data-i]").first().waitFor();
          assert.equal(await page.locator("#pop #list li[data-i]").first().locator(".v").textContent(), resetText);
          await page.locator("#pop #list li[data-i]").first().click();
          await page.waitForFunction((k) => document.querySelector(`.row.agent[data-id="claude"] .ag-exp .field[data-key="${k}"] .v.empty`), key);
          assert.deepEqual(sets.at(-1), { agent: "claude", field: key, value: "" });
        }

        // WSL Claude Code with every tier unset and options empty also keeps all Tiers rows
        await page.locator(`${row(WSL)} .ag-link`).click();
        await page.locator(`${row(WSL)} .ag-exp`).waitFor();
        const wslPicks = await page.locator(`${row(WSL)} .ag-exp .field.ag-pick`).evaluateAll((es) => es.map((e) => e.dataset.key));
        assert.deepEqual(wslPicks, ["opus", "sonnet", "haiku", "fable", "subagent", "auto_mode", "advisor"]);

        // Claude Desktop keeps its Tiers and Subagent model squares when all models are hidden
        await page.locator(`${row("claude-desktop")} .ag-link`).click();
        await page.locator(`${row("claude-desktop")} .ag-exp`).waitFor();
        const cdTiers = page.locator(`${row("claude-desktop")} .ag-exp .field.extra[data-key="tiers"]`);
        const cdSub = page.locator(`${row("claude-desktop")} .ag-exp .field.extra[data-key="subagent_model"]`);
        assert.equal(await cdTiers.count(), 1, "Claude Desktop tiers square missing");
        assert.equal(await cdSub.count(), 1, "Claude Desktop subagent_model square missing");

        await cdTiers.click();
        await page.locator("#pop:not([hidden]) #list li[data-i]").first().waitFor();
        const cdMenuRows = await page.locator("#pop #list li[data-i]").evaluateAll((es) => es.map((e) => e.querySelector(".v")?.textContent));
        assert.deepEqual(cdMenuRows, tiers);
        await page.locator("#pop #list li[data-i]").nth(2).click();
        await page.locator("#pop:not([hidden]) #list li[data-i]").nth(1).waitFor();
        const cdHaiku = await page.locator("#pop #list li[data-i]").evaluateAll((es) => es.map((e) => [e.querySelector(".v")?.textContent, e.querySelector(".n")?.textContent || ""]));
        assert.equal(cdHaiku[0][0], w.notSet);
        assert.deepEqual(cdHaiku[1], ["magpie/v/flash", w.current]);
        await page.locator("#pop #list li[data-i]").first().click();
        await page.waitForFunction(() => !document.querySelector('.row.agent[data-id="claude-desktop"] .ag-exp .field.extra.set[data-key="tiers"]'));
        assert.deepEqual(sets.at(-1), { agent: "claude-desktop", field: "haiku", value: "" });

        await cdSub.click();
        await page.locator("#pop:not([hidden]) #q").waitFor();
        await page.locator("#pop #q").fill("magpie/v/glm");
        await page.locator("#pop #list li.custom[data-i]").click();
        await page.waitForFunction(() => document.querySelector('.row.agent[data-id="claude-desktop"] .ag-exp .field.extra.set[data-key="subagent_model"]'));
        assert.deepEqual(sets.at(-1), { agent: "claude-desktop", field: "subagent_model", value: "magpie/v/glm" });

        assert.equal(await page.locator("select").count(), 0);
        assert.deepEqual(errors, []);
      });
    }

    test(`${engine} ${lang}: tray panel keeps Claude Code and Claude Desktop tier squares when all models are hidden`, async (t) => {
      const w = W[lang];
      const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
      const page = await browser.newPage({ viewport: { width: 420, height: 700 } });
      page.setDefaultTimeout(5000);
      page.setDefaultNavigationTimeout(60000);
      const errors = [], sets = [];
      page.on("pageerror", (e) => errors.push(e.message));
      await page.route("**/*", server(lang, freshWired, sets));
      t.after(() => browser.close());
      await page.goto("http://magpie.test/?mode=panel");
      await page.locator(row("claude")).waitFor();

      // Open Claude Code row in tray panel
      await page.locator(row("claude")).click();
      const ccTiers = page.locator(`${row("claude")} .ag-open .field.extra[data-key="tiers"]`);
      await ccTiers.waitFor();
      assert.equal(await page.locator(`${row("claude")} .ag-open .field.extra[data-key="subagent"]`).count(), 1);
      assert.equal(await page.locator(`${row("claude")} .ag-open .field.extra[data-key="auto_mode"]`).count(), 1);
      assert.equal(await page.locator(`${row("claude")} .ag-open .field.extra[data-key="advisor"]`).count(), 1);

      await ccTiers.click();
      await page.locator("#pop:not([hidden]) #list li[data-i]").first().waitFor();
      await page.locator("#pop #list li[data-i]", { hasText: /^haiku/ }).first().click();
      await page.locator("#pop:not([hidden]) #list li[data-i]").nth(1).waitFor();
      const haikuRows = await page.locator("#pop #list li[data-i]").evaluateAll((es) => es.map((e) => [e.querySelector(".v")?.textContent, e.querySelector(".n")?.textContent || ""]));
      assert.equal(haikuRows[0][0], w.same);
      assert.deepEqual(haikuRows[1], ["magpie/v/flash", w.current]);
      await page.locator("#pop #list li[data-i]").first().click();
      await page.waitForFunction(() => !document.querySelector('.row.agent[data-id="claude"] .ag-open .field.extra.set[data-key="tiers"]'));
      assert.deepEqual(sets.at(-1), { agent: "claude", field: "haiku", value: "" });

      // Open Claude Desktop row in tray panel
      await page.locator(row("claude-desktop")).click();
      await page.locator(`${row("claude-desktop")} .ag-open .field.extra[data-key="tiers"]`).waitFor();
      assert.equal(await page.locator(`${row("claude-desktop")} .ag-open .field.extra[data-key="subagent_model"]`).count(), 1);
      assert.deepEqual(errors, []);
    });
  }

  test(`${engine}: unwired Claude Code and Claude Desktop with empty options show no tier entries`, async (t) => {
    const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
    const page = await browser.newPage({ viewport: { width: 1100, height: 700 } });
    page.setDefaultTimeout(5000);
    page.setDefaultNavigationTimeout(60000);
    const errors = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.route("**/*", server("en", freshUnwired, []));
    t.after(() => browser.close());

    for (const url of ["http://magpie.test/", "http://magpie.test/?mode=panel"]) {
      await page.goto(url);
      await page.locator(row("claude")).waitFor();
      if (url.includes("mode=panel")) {
        await page.locator(row("claude")).click();
        await page.locator(row("claude-desktop")).click();
      }
      for (const key of ["tiers", "subagent", "subagent_model", "auto_mode", "advisor"]) {
        assert.equal(await page.locator(`[data-key="${key}"]`).count(), 0, `${url}: unexpected ${key}`);
      }
    }
    assert.deepEqual(errors, []);
  });
}

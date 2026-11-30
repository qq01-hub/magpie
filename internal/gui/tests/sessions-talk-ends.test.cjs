// Run with Node's test runner and Playwright on the module path; see README.md.
// A long session opens with its first and latest turns already shown. Its
// middle is a closed details block, read in parts only after the user opens
// it; the latest reply stays one navigation click away. A short session is
// shown whole. Chromium and WebKit, English and Chinese, wide and narrow.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(process.env.MAGPIE_ASSETS || path.join(__dirname, "../assets"));
const at = (min) => new Date(Date.now() - min * 60e3).toISOString();
const PART = (turn) => [
  { role: "user", kind: "text", text: `ask ${turn}` },
  { role: "assistant", kind: "tool_use", name: "bash", text: JSON.stringify({ command: `run ${turn}` }) },
  { role: "assistant", kind: "text", text: `answer ${turn}` },
];
const ALL = Array.from({ length: 12 }, (_, i) => PART(i)).flat();
const EDGES = { parts: [...ALL.slice(0, 9), ...ALL.slice(27)], cut: true, turns: 12, gap: { from: 9, to: 27, turns: 6 } };
const INITIAL = EDGES;
const MIDDLE_ONE = { parts: ALL.slice(9, 18), cut: true, from: 9 };
const MIDDLE_TWO = { parts: ALL.slice(18, 27), from: 18 };
const SHORT = { parts: [...PART(0), ...PART(1)], turns: 2 };
const WORDS = {
  en: { nav: "Sessions", six: "Show 6 hidden turns", three: "Show 3 hidden turns", middle: "Middle of the conversation", more: "Read more of the middle" },
  zh: { nav: "会话", six: "显示中间隐藏的 6 轮", three: "显示中间隐藏的 3 轮", middle: "会话中间部分", more: "继续读取中间部分" },
};

function serve(lang, asked) {
  const s = (id, title) => ({ agent: "pi", id, cwd: "/work/pi", title, start: at(10), last: at(5), models: [], size: 4096, messages: 12, deletable: true, transcript: true });
  const state = { asked: true, all: true, found: [], gateway: false };
  return async (route) => {
    const url = new URL(route.request().url());
    const json = (data) => route.fulfill({ json: data });
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: `window.bootPrefs = {lang:${JSON.stringify(lang)},theme:"light",web:false};` });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return json({ agents: [], profiles: [], settings: { lang, theme: "light" } });
    if (url.pathname === "/api/plugins") return json({ plugins: [] });
    if (url.pathname === "/api/groups") return json({ groups: [] });
    if (url.pathname === "/api/providers") return json({ providers: [], presets: [], excluded: [], gateway: { running: true, window: true } });
    if (url.pathname === "/api/sessions/reads") return json(state);
    if (url.pathname === "/api/sessions/manage") {
      return json({ agents: [{ agent: "pi", count: 2, deletable: true, name: "Pi", icon: "pi" }], agent: "pi", sessions: [s("long", "Long one"), s("short", "Short one")], terminal: false, trash: [], trashDir: "~/trash", reads: state });
    }
    if (url.pathname === "/api/sessions/search" || url.pathname === "/api/sessions/said") return json({ hits: [], searched: 1, indexed: 1, total: 2 });
    if (url.pathname === "/api/sessions/transcript") {
      const id = url.searchParams.get("id");
      const after = Number(url.searchParams.get("after") || 0);
      const before = Number(url.searchParams.get("before") || 0);
      const middle = url.searchParams.get("middle") === "1";
      const ends = url.searchParams.get("ends") === "1";
      asked.push({ id, ends, middle, after, before });
      if (id === "short") return json(SHORT);
      if (!middle) return json(INITIAL);
      if (after === 9 && before === 27) return json(MIDDLE_ONE);
      if (after === 18 && before === 27) return json(MIDDLE_TWO);
      return json({ parts: [] });
    }
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    const body = await fs.readFile(file).catch(() => null);
    await (body ? route.fulfill({ body, contentType }) : route.fulfill({ status: 404, body: "" }));
  };
}

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const lang of ["en", "zh"]) {
    for (const width of [1100, 390]) {
      test(`${engine} ${lang} ${width}: a long session opens at both ends and unfolds its middle in order`, async (t) => {
        const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
        t.after(() => browser.close());
        const page = await (await browser.newContext({ viewport: { width, height: 760 } })).newPage();
        page.setDefaultTimeout(5000);
        page.setDefaultNavigationTimeout(60000);
        const errors = [];
        page.on("pageerror", (e) => errors.push(e.message));
        const asked = [];
        const w = WORDS[lang];
        await page.route("**/*", serve(lang, asked));
        await page.goto("http://magpie.test/?view=providers");
        await page.locator("#nav").getByRole("button", { name: w.nav, exact: true }).click();
        const view = page.locator("#view-sessions");
        const open = async (id) => {
          const row = view.locator(`.row.sm-sess[data-id="${id}"]`);
          await row.waitFor();
          await row.locator(".who").click();
          await view.locator(".sess-detail .sess-talk-btn").click();
          await page.locator(".sess-sheet .sess-talk .sess-ask").first().waitFor();
          return page.locator(".sess-sheet .sess-talk");
        };
        const close = async () => {
          await page.keyboard.press("Escape");
          await page.locator(".sess-sheet").waitFor({ state: "detached" });
        };
        const says = (text) => page.waitForFunction((want) => document.querySelector(".sess-sheet .sess-turns")?.textContent.trim() === want, text)
          .catch(async () => assert.fail(`header says ${JSON.stringify(await page.locator(".sess-sheet .sess-turns").textContent())}, not ${JSON.stringify(text)}`));

        const talk = await open("long");
        await talk.getByText("ask 0", { exact: true }).waitFor();
        await talk.getByText("answer 11", { exact: true }).waitFor();
        assert.deepEqual(asked[0], { id: "long", ends: true, middle: false, after: 0, before: 0 });
        assert.equal(await talk.getByText("ask 3", { exact: true }).count(), 0, "the middle starts closed");
        const gap = talk.locator(":scope > .sess-gap");
        assert.equal(await gap.count(), 1);
        assert.equal(await gap.locator(":scope > summary").textContent().then((x) => x.includes(w.six)), true);
        await says("1 / 12");

        await page.locator(".sess-nav[data-nav=bottom]").click();
        await says("12 / 12");
        await page.locator(".sess-nav[data-nav=top]").click();
        await says("1 / 12");

        const beforeTop = await gap.locator(":scope > summary").evaluate((x) => x.getBoundingClientRect().top);
        await gap.locator(":scope > summary").click();
        await talk.getByText("ask 3", { exact: true }).waitFor();
        assert.deepEqual(asked[1], { id: "long", ends: false, middle: true, after: 9, before: 27 });
        assert.equal(await gap.evaluate((x) => x.open), true);
        const afterTop = await gap.locator(":scope > summary").evaluate((x) => x.getBoundingClientRect().top);
        assert(Math.abs(afterTop - beforeTop) <= 2, `the middle moved ${afterTop - beforeTop}px when it opened`);
        const remainingName = await gap.locator(":scope > summary").textContent();
        assert(remainingName.includes(w.three), `the remaining turns are named ${JSON.stringify(remainingName)}, not ${JSON.stringify(w.three)}`);

        await gap.getByRole("button", { name: w.more, exact: true }).click();
        await talk.getByText("ask 6", { exact: true }).waitFor();
        assert.deepEqual(asked[2], { id: "long", ends: false, middle: true, after: 18, before: 27 });
        assert.equal(await gap.evaluate((x) => x.open), true);
        assert.equal(await gap.locator(":scope > summary").textContent().then((x) => x.includes(w.middle)), true);
        const asks = await talk.locator(".sess-ask .cx-t").allTextContents();
        assert.deepEqual(asks.map((x) => x.trim()), Array.from({ length: 12 }, (_, i) => `ask ${i}`));
        for (const summary of await talk.locator("details.sess-steps > summary").all()) await summary.click();
        assert.equal(await talk.locator(".cx-part").count(), ALL.length, "every part appears once");
        await gap.locator(":scope > summary").click();
        assert.equal(await gap.evaluate((x) => x.open), false);
        await gap.locator(":scope > summary").click();
        assert.equal(await gap.evaluate((x) => x.open), true);
        assert.equal(asked.length, 3, "closing and reopening reads nothing again");
        await close();

        const short = await open("short");
        assert.equal(await short.locator(".sess-gap").count(), 0);
        await short.getByText("answer 1", { exact: true }).waitFor();
        assert.deepEqual(asked[3], { id: "short", ends: true, middle: false, after: 0, before: 0 });
        assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
        assert.deepEqual(errors, []);
      });
    }
  }
}

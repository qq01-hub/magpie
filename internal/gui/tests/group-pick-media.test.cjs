const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");

const assets = path.resolve(__dirname, "../assets");
const model = (id, name, serves) => ({ id, name, serves, provider: id.split("/")[0], providerName: id.startsWith("a/") ? "First" : "Second", icon: "generic" });
const models = [model("a/chat", "Chat")];
const media = [model("a/BAAI/bge-m3", "Embedding A", "embedding"), model("b/bge-m3", "Embedding B", "embedding"),
  model("b/rerank:high", "Reranker", "rerank"), model("a/tts-1", "Speaker", "speech"), model("b/whisper-1", "Transcriber", "transcription")];
const words = {
  en: { edit: "Edit", save: "Save", add: "Add another model", kinds: ["Embedding models", "Rerank models", "Text to speech", "Speech to text"] },
  zh: { edit: "编辑", save: "保存", add: "再添加一个模型", kinds: ["嵌入模型", "重排序模型", "文字转语音", "语音转文字"] },
  "zh-TW": { edit: "編輯", save: "儲存", add: "再新增一個模型", kinds: ["嵌入模型", "重排序模型", "文字轉語音", "語音轉文字"] },
  ja: { edit: "編集", save: "保存", add: "モデルを追加", kinds: ["埋め込みモデル", "リランクモデル", "テキストから音声", "音声からテキスト"] },
  de: { edit: "Bearbeiten", save: "Speichern", add: "Weiteres Modell hinzufügen", kinds: ["Embedding-Modelle", "Rerank-Modelle", "Text zu Sprache", "Sprache zu Text"] },
};

function serve(lang, posts) {
  let members = ["a/chat"];
  const groups = () => ({ models, media, drawers: [model("a/image", "Image")], deciders: [model("a/judge", "Judge")], pools: [],
    groups: [{ id: "g", name: "G", members, off: [], routing: "order", ready: true,
      memberInfo: members.map((id) => ({ id, ready: true, provider: id.split("/")[0], model: id.slice(2), name: id.startsWith("a/") ? "First" : "Second" })) }] });
  return async (r) => {
    const req = r.request(), url = new URL(req.url()), json = (data) => r.fulfill({ json: data });
    if (url.pathname === "/boot.js") return r.fulfill({ contentType: "text/javascript", body: `window.bootPrefs={lang:"${lang}",theme:"light",web:true};` });
    if (url.pathname === "/api/state") return json({ agents: [], profiles: [], settings: { lang, theme: "light" } });
    if (url.pathname === "/api/plugins") return json({ plugins: [] });
    if (url.pathname === "/api/gateway/trace") {
      if (url.searchParams.get("wait")) return new Promise(() => {});
      return json({ mine: true, now: new Date().toISOString(), seq: 1, totals: { requests: 0, rerouted: 0, errors: 0 }, routes: [] });
    }
    if (url.pathname === "/api/gateway/history") return json({ cut: false, days: [], routes: [] });
    if (url.pathname === "/api/groups") return json(groups());
    if (url.pathname === "/api/groups/save") { const body = req.postDataJSON(); posts.push({ path: url.pathname, body }); members = body.members; return json(groups()); }
    if (url.pathname === "/api/provider/test") { posts.push({ path: url.pathname, body: req.postDataJSON() }); return json({ results: [{ ok: true, ms: 1 }] }); }
    if (url.pathname === "/api/providers") return json({ providers: [], presets: [], excluded: [], gateway: { running: true, window: true } });
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    await r.fulfill({ body: await fs.readFile(file), contentType });
  };
}

for (const engine of (process.env.BROWSER ? [process.env.BROWSER] : ["chromium", "webkit"])) {
  for (const lang of ["en", "zh", "zh-TW", "ja", "de"]) {
    for (const width of [1100, 440]) {
      test(`${engine} ${lang} ${width}: routing groups pick and save the other APIs with literal model IDs`, async (t) => {
        const browser = await (engine === "webkit" ? webkit.launch() : chromium.launch({ channel: "chromium" }));
        t.after(() => browser.close());
        const page = await browser.newPage({ viewport: { width, height: 1000 }, reducedMotion: "reduce" });
        page.setDefaultTimeout(5000);
        page.setDefaultNavigationTimeout(60000);
        const errors = [], posts = [], w = words[lang];
        page.on("pageerror", (e) => errors.push(e.message));
        await page.route("**/*", serve(lang, posts));
        await page.goto("http://magpie.test/?view=groups");
        // The translated edit and add labels come from the real locale, while
        // stable native controls locate the same actions in every language
        const card = page.locator('.rt-group[data-id="g"]');
        await card.waitFor();
        await card.getByRole("button", { name: w.edit, exact: true }).click();
        const ed = page.locator(".rt-gedit"), rows = ed.locator(".fbl").first().locator(".fbrow");
        await ed.locator("button.rt-gadd").first().click();
        const pop = page.locator("#pop"), opt = (name) => pop.locator("li").filter({ has: page.locator(".v", { hasText: new RegExp(`^${name}$`) }) }).first();
        await opt("Embedding A").waitFor();
        for (const [name, kind] of [["Embedding A", w.kinds[0]], ["Embedding B", w.kinds[0]], ["Reranker", w.kinds[1]], ["Speaker", w.kinds[2]], ["Transcriber", w.kinds[3]]]) {
          assert((await opt(name).locator(".n").textContent()).includes(kind), `${name} must say which API it serves`);
          await opt(name).click();
        }
        assert.equal(await opt("Judge").count(), 0, "a chat group must not offer decision-only members");
        await page.keyboard.press("Escape");
        await pop.waitFor({ state: "hidden" });
        assert.equal(await rows.count(), 6);
        assert.equal(await rows.first().locator(".rt-fixed").count(), 1, "the chat member keeps reasoning");
        for (let i = 1; i < 6; i++) assert.equal(await rows.nth(i).locator(".rt-fixed").count(), 0, "other APIs take no chat reasoning");
        await rows.nth(3).locator(".rt-mtest").click();
        await page.waitForFunction(() => document.querySelector('.rt-mtest[data-test="b/rerank:high"] .tdot.ok'));
        assert.deepEqual(posts.find((p) => p.path === "/api/provider/test").body, { id: "b", test: ["rerank:high"] });
        if (process.env.ARTIFACT_DIR && width === 440 && lang === "zh") {
          await fs.mkdir(process.env.ARTIFACT_DIR, { recursive: true });
          await page.screenshot({ path: path.join(process.env.ARTIFACT_DIR, `${engine}-${lang}-${width}-media-group.png`), fullPage: true });
        }
        await ed.locator("button.primary").filter({ hasText: w.save }).click();
        await ed.waitFor({ state: "detached" });
        assert.deepEqual(posts.find((p) => p.path === "/api/groups/save").body.members, ["a/chat", ...media.map((m) => m.id)]);
        await card.getByRole("button", { name: w.edit, exact: true }).click();
        assert.equal(await rows.count(), 6, "saved media members remain visible on reopening");
        assert.equal(await rows.locator(".rt-fixed").count(), 1);
        assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), false);
        assert.deepEqual(errors, []);
      });
    }
  }
}

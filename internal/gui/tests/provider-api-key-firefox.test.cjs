// A provider editor enters the page with its API key box already visible
// (conglinyizhi: Firefox 153 opens its password manager as soon as that
// password box comes into the DOM). The key must start as a text input
// whose text is visually masked, and Show/Hide must keep the value.
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { test } = require("node:test");
const { firefox } = require("playwright");

const assets = path.resolve(__dirname, "../assets");
const relay = {
  id: "relay", name: "Relay", preset: "relay", icon: "generic",
  chat: "https://relay.example.com/v1", responses: "", anthropic: "", catalog: "",
  models: [{ id: "gpt-5.1", name: "gpt-5.1", on: true }], agents: [], fallback: [], headers: {},
  key: { set: true, masked: "sk-…saved" }, keyList: [],
  balanceToken: { takes: false, set: false }, proxy: "",
};

function serve() {
  const providers = {
    providers: [relay],
    presets: [{ id: "relay", name: "Relay", icon: "generic", chat: relay.chat, added: true }],
    excluded: [], gateway: { running: true, window: true },
  };
  const state = { agents: [], profiles: [], settings: { lang: "en", theme: "light" } };
  return async (route) => {
    const url = new URL(route.request().url());
    const json = (data) => route.fulfill({ json: data });
    if (url.pathname === "/boot.js") return route.fulfill({ contentType: "text/javascript", body: 'window.bootPrefs = {lang:"en",theme:"light",web:true};' });
    if (url.pathname === "/wails/runtime.js") return route.fulfill({ contentType: "text/javascript", body: "export const Window = {};" });
    if (url.pathname === "/api/state") return json(state);
    if (url.pathname === "/api/providers") return json(providers);
    if (url.pathname === "/api/provider/key") return json({ key: "sk-saved" });
    if (url.pathname === "/api/groups") return json({ groups: [] });
    if (url.pathname.startsWith("/api/")) return json({});
    const file = path.join(assets, url.pathname === "/" ? "index.html" : url.pathname);
    const contentType = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png" }[path.extname(file)];
    await route.fulfill({ body: await fs.readFile(file), contentType });
  };
}

test("firefox: a provider API key enters the DOM as masked text", async (t) => {
  const browser = await firefox.launch();
  t.after(() => browser.close());
  const page = await (await browser.newContext({ viewport: { width: 900, height: 760 }, reducedMotion: "reduce" })).newPage();
  page.setDefaultTimeout(5000);
  page.setDefaultNavigationTimeout(60000);
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.route("**/*", serve());
  await page.goto("http://magpie.test/?view=providers");
  await page.locator(".row.provider", { hasText: "Relay" }).click();

  const ed = page.locator(".editor");
  const key = ed.locator("input[data-secret]").first();
  await key.waitFor();
  assert.equal(await key.getAttribute("type"), "text", "Firefox never sees a password-typed input enter the DOM");
  assert.equal(await key.getAttribute("autocomplete"), "off");
  await key.fill("sk-local");
  const masked = await key.evaluate((e) => {
    const s = getComputedStyle(e);
    return s.color === "rgba(0, 0, 0, 0)" || s.webkitTextSecurity === "disc";
  });
  assert.ok(masked, "the key's text is masked while it is hidden");

  const eye = ed.getByRole("button", { name: "Show", exact: true });
  await eye.click();
  assert.equal(await key.getAttribute("data-secret-shown"), "true");
  assert.equal(await key.inputValue(), "sk-local");
  await ed.getByRole("button", { name: "Hide", exact: true }).click();
  assert.equal(await key.getAttribute("data-secret-shown"), null);
  assert.equal(await key.inputValue(), "sk-local");
  assert.deepEqual(errors, []);
});

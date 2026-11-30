// A provider editor enters the page with its API key box already visible
// (conglinyizhi: Firefox 153 opens its password manager as soon as that
// password box comes into the DOM). The key must start as a text input
// whose text is natively masked or whose real field is hidden until Show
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
    if (url.pathname === "/api/import/local-fixture") return json({ provider: { name: "Imported Relay", chat: relay.chat, key: "sk-import-fixture" } });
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
  await key.waitFor({ state: "attached" });
  assert.equal(await key.getAttribute("type"), "text", "Firefox never sees a password-typed input enter the DOM");
  assert.equal(await key.getAttribute("autocomplete"), "off");
  const masking = await page.evaluate(() => CSS.supports("-webkit-text-security", "disc"));
  if (masking) assert.equal(await key.evaluate((e) => getComputedStyle(e).webkitTextSecurity), "disc");
  else assert.equal(await key.isVisible(), false, "unsupported masking hides the real field");

  const eye = ed.getByRole("button", { name: "Show", exact: true });
  await eye.click();
  await key.waitFor();
  await key.fill("sk-local");
  assert.equal(await key.getAttribute("data-secret-shown"), "true");
  assert.equal(await key.inputValue(), "sk-local");
  await ed.getByRole("button", { name: "Hide", exact: true }).click();
  assert.equal(await key.getAttribute("data-secret-shown"), null);
  assert.equal(await key.inputValue(), "sk-local");
  assert.deepEqual(errors, []);
});

for (const surface of ["editor", "another", "import"]) {
  test(`firefox: unsupported masking keeps ${surface} keys out of selection and accessible text`, async (t) => {
    const browser = await firefox.launch();
    t.after(() => browser.close());
    const page = await browser.newPage({ viewport: { width: 900, height: 760 }, reducedMotion: "reduce" });
    page.setDefaultTimeout(5000);
    page.setDefaultNavigationTimeout(60000);
    const errors = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.addInitScript(() => {
      const supports = CSS.supports.bind(CSS);
      CSS.supports = (property, ...args) => property === "-webkit-text-security" ? false : supports(property, ...args);
    });
    await page.route("**/*", serve());
    await page.goto("http://magpie.test/?view=providers" + (surface === "import" ? "&import=local-fixture" : ""));
    if (surface !== "import") await page.locator(".row.provider", { hasText: "Relay" }).click();
    if (surface === "another") await page.getByRole("button", { name: "Add another key", exact: true }).click();
    const ed = page.locator(surface === "another" ? ".acc.adding" : ".editor");
    const key = ed.locator("input[data-secret]").first();
    await key.waitFor({ state: "attached" });
    assert.equal(await key.getAttribute("type"), "text");
    assert.equal(await key.isVisible(), false);
    const show = ed.getByRole("button", { name: "Show", exact: true });
    await show.focus();
    await show.press("Enter");
    await key.waitFor();
    assert.equal(await key.evaluate((e) => e === document.activeElement), true);
    await key.fill("sk-keyboard-fixture");
    await ed.getByRole("button", { name: "Hide", exact: true }).press("Enter");
    await key.waitFor({ state: "hidden" });
    assert.equal(await show.evaluate((e) => e === document.activeElement), true);
    assert.ok(!(await ed.ariaSnapshot()).includes("sk-keyboard-fixture"));
    assert.ok(!(await ed.evaluate((e) => {
      const range = document.createRange();
      range.selectNodeContents(e);
      const selection = getSelection();
      selection.removeAllRanges();
      selection.addRange(range);
      return selection.toString();
    })).includes("sk-keyboard-fixture"));
    await show.press("Space");
    await key.waitFor();
    assert.equal(await key.inputValue(), "sk-keyboard-fixture");
    assert.deepEqual(errors, []);
  });
}

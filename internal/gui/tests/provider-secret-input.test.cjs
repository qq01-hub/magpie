// Run without a browser. The DOM properties and focus handoff here cover
// the fallback; provider-api-key-firefox.test.cjs checks the rendered page
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const { test } = require("node:test");

function controls(masking) {
  const source = fs.readFileSync(path.join(__dirname, "../assets/app.js"), "utf8");
  const start = source.indexOf("function secretInput(");
  const end = source.indexOf("// keep: leaving the page", start);
  const document = { activeElement: null };
  const element = (tag, cls, text) => ({
    tagName: tag.toUpperCase(), dataset: {}, hidden: false, textContent: text || "",
    attributes: {},
    setAttribute(k, v) { this.attributes[k] = v; },
    focus() { if (!this.hidden) document.activeElement = this; },
  });
  const context = vm.createContext({
    CSS: { supports: () => masking },
    el: element, t: (s) => s, NO_SCROLL: { preventScroll: true }, draft: {},
    api: async () => ({ key: "sk-saved-fixture" }), statusErr: () => {},
    input: (value, placeholder) => Object.assign(element("input"), { type: "text", value, placeholder, autocomplete: "off" }),
  });
  const toggle = fs.readFileSync(path.join(__dirname, "../assets/secretinput.js"), "utf8");
  vm.runInContext(toggle.replace("export async function", "async function"), context);
  // Only the module loader is replaced; the controls and saved-key path run
  vm.runInContext(source.slice(start, end).replace('import("./secretinput.js")', 'Promise.resolve({ toggleSecret })'), context);
  return Object.assign(context, { document });
}

test("an unsupported mask hides the real input before it reaches the page", () => {
  const { secretInput } = controls(false);
  const key = secretInput("sk-local-fixture", "paste an API key");
  assert.equal(key.hidden, true, "a raw text key must be absent from selection and the accessibility tree");
  assert.equal(key.type, "text");
  assert.equal(key.value, "sk-local-fixture");
});

for (const masking of [false, true]) {
  test(`Show and Hide preserve a draft and transfer focus with masking=${masking}`, async () => {
    const { secretInput, secretButton, document } = controls(masking);
    const key = secretInput("sk-local-fixture", "paste an API key");
    const eye = secretButton(key);
    assert.equal(eye.textContent, "Show");
    eye.focus();
    assert.equal(document.activeElement, eye, "a keyboard user can reach Show while the input is hidden");
    await eye.onclick();
    assert.equal(key.hidden, false);
    assert.equal(key.dataset.secretShown, "true");
    assert.equal(eye.textContent, "Hide");
    assert.equal(document.activeElement, key);
    key.value = "sk-edited-fixture";
    await eye.onclick();
    assert.equal(key.hidden, !masking);
    assert.equal(key.dataset.secretShown, undefined);
    assert.equal(eye.textContent, "Show");
    assert.equal(key.value, "sk-edited-fixture");
    if (!masking) assert.equal(document.activeElement, eye, "hiding the focused field must leave focus on Show");
    await eye.onclick();
    assert.equal(key.value, "sk-edited-fixture");
  });
}

test("a refused saved-key read keeps the key hidden and lets Show retry", async () => {
  const page = controls(false);
  const key = page.secretInput("", "saved key");
  let refused = true;
  page.api = async () => {
    if (refused) throw new Error("local read refused");
    return { key: "sk-saved-fixture" };
  };
  const eye = page.secretButton(key, { id: "relay", key: { set: true } });
  await eye.onclick();
  assert.equal(key.hidden, true);
  assert.equal(eye.textContent, "Show");
  assert.equal(key.value, "");
  refused = false;
  await eye.onclick();
  assert.equal(key.hidden, false);
  assert.equal(key.value, "sk-saved-fixture");
});

test("Hide forgets a saved key but keeps a typed replacement", async () => {
  const page = controls(false);
  const key = page.secretInput("", "saved key");
  const eye = page.secretButton(key, { id: "relay", key: { set: true } });
  await eye.onclick();
  assert.equal(key.value, "sk-saved-fixture");
  await eye.onclick();
  assert.equal(key.value, "");
  await eye.onclick();
  key.value = page.draft.key = "sk-replacement-fixture";
  await eye.onclick();
  assert.equal(key.value, "sk-replacement-fixture");
  await eye.onclick();
  assert.equal(key.value, "sk-replacement-fixture");
});

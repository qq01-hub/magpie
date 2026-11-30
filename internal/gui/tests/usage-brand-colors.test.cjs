// Run with `node --test internal/gui/tests/usage-brand-colors.test.cjs`; no
// browser is needed. Usage categories follow the bundled logo's brand colour,
// so changing the metric or the ranking does not recolour a known provider.
// Model-only groups keep ranked series colours, and unknown or unsafe logo
// names fall back to those colours through the CSS variable's second argument.
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const { test } = require("node:test");

const assets = path.resolve(__dirname, "../assets");
const app = fs.readFileSync(process.env.MAGPIE_APP_JS || path.join(assets, "app.js"), "utf8").replace(/\r\n/g, "\n");
const css = fs.readFileSync(path.join(assets, "app.css"), "utf8");

function functionAt(header) {
  const start = app.indexOf(header);
  assert.notEqual(start, -1, `app.js no longer has ${header}`);
  const end = app.indexOf("\n}\n", start);
  assert.notEqual(end, -1, `${header} is not closed at the left margin`);
  return app.slice(start, end + 2);
}

const shown = app.match(/^const LED_SHOWN = \d+;/m);
assert.ok(shown, "app.js no longer has LED_SHOWN");
const context = vm.createContext({
  CSS: { escape: (value) => value.replace(/[^a-zA-Z0-9_-]/g, (char) => `\\${char}`) },
});
vm.runInContext([
  "const ledValue = (metric, x) => +x[metric] || 0;",
  "const ledRankValue = (metric, x) => ledValue(metric, x);",
  "const allTokens = (x) => +x.tokens || 0;",
  "const ledMean = () => false;",
  shown[0],
  functionAt("function ledCategories("),
].filter(Boolean).join("\n"), context, { filename: "usage-brand-colors.js" });

// values cross the vm realm boundary, so copy them into this one before deep equality
const plain = (value) => JSON.parse(JSON.stringify(value));
const categories = (rows, split, metric) => plain(context.ledCategories({ by: { [split]: rows } }, split, metric));
const colors = (rows, split, metric) => Object.fromEntries(categories(rows, split, metric).top.map((x) => [x.id, x.color]));

test("a known logo keeps its brand colour when a metric changes the ranking", () => {
  const rows = [
    { id: "claude", icon: "claude-color", tokens: 10, calls: 30 },
    { id: "deepseek", icon: "deepseek-color", tokens: 30, calls: 20 },
    { id: "codex", icon: "codex-color", tokens: 20, calls: 10 },
  ];
  const byTokens = colors(rows, "provider", "tokens");
  const byCalls = colors(rows, "provider", "calls");
  assert.deepEqual(byTokens, {
    deepseek: "var(--usage-deepseek-color, var(--c1))",
    codex: "var(--usage-codex-color, var(--c2))",
    claude: "var(--usage-claude-color, var(--c3))",
  });
  assert.deepEqual(byCalls, {
    claude: "var(--usage-claude-color, var(--c1))",
    deepseek: "var(--usage-deepseek-color, var(--c2))",
    codex: "var(--usage-codex-color, var(--c3))",
  });
});

test("model-only groups never borrow a provider's brand; model-at-provider groups do", () => {
  const rows = [{ id: "claude-opus", icon: "claude-color", tokens: 1 }];
  assert.equal(colors(rows, "model", "tokens")["claude-opus"], "var(--usage-, var(--c1))");
  assert.equal(colors(rows, "modelAt", "tokens")["claude-opus"], "var(--usage-claude-color, var(--c1))");
});

test("unknown logos and unsafe names keep ranked fallbacks, while the local session is neutral", () => {
  const rows = [
    { id: "future", icon: "future-brand", tokens: 3 },
    { id: "unsafe", icon: "../brand", tokens: 2 },
    { id: "session-unknown", icon: "future-brand", tokens: 1 },
  ];
  const got = colors(rows, "agent", "tokens");
  assert.equal(got.future, "var(--usage-future-brand, var(--c1))");
  assert.match(got.unsafe, /^var\(--usage-.*, var\(--c2\)\)$/);
  assert.doesNotMatch(got.unsafe, /\.\.\/brand/);
  assert.equal(got["session-unknown"], "var(--usage-local, var(--c3))");
});

test("every brand variable has a light token and colorblind mode clears it", () => {
  for (const name of ["claude-color", "claudecode-color", "codex-color", "deepseek-color", "gemini-color", "qwen-color", "zhipu-color", "minimax-color", "mistral-color", "openai", "kimi", "grok", "xai", "local"]) {
    assert.match(css, new RegExp(`--usage-${name}:\\s*(?:#|var\\()`), `${name} has no light colour`);
    assert.match(css, new RegExp(`--usage-${name}:\\s*initial`), `${name} is not cleared in colorblind mode`);
  }
});

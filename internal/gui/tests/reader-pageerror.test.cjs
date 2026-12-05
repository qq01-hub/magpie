const assert = require("node:assert/strict");
const { EventEmitter } = require("node:events");
const { test } = require("node:test");
const { recordNavigationErrors } = require("./reader.cjs");

for (const engine of ["webkit", "chromium"]) {
  test(`${engine}: WebKit cut-off API pageerrors are filtered only in WebKit`, () => {
    const page = new EventEmitter();
    const errors = [];
    recordNavigationErrors(page, engine, errors);

    page.emit("pageerror", { message: "Fetch API cannot load http://magpie.test/api/settings due to access control checks" });
    page.emit("pageerror", { message: "Fetch API cannot load http://magpie.test/api/settings: failed" });

    const cutOff = "Fetch API cannot load http://magpie.test/api/settings due to access control checks";
    const failed = "Fetch API cannot load http://magpie.test/api/settings: failed";
    assert.deepEqual(errors, engine === "webkit" ? [failed] : [cutOff, failed]);
  });
}

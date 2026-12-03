// Library skills at the desktop minimum width: a source row must keep all of
// its text inside the virtual row, and found-skill actions must stay together
// on the row's right edge (#8883)
const assert = require("node:assert/strict");
const { test } = require("node:test");
const { chromium, webkit } = require("playwright");
const { open } = require("./skills-win-fixture.cjs");

for (const [name, engine] of [["chromium", chromium], ["webkit", webkit]]) {
  test(`${name}: skill rows and found actions fit at 560px`, { timeout: 120000 }, async () => {
    const browser = await engine.launch();
    try {
      const { ctx, page, errors } = await open(browser, "zh", 560, {});
      try {
        const result = await page.evaluate(() => {
          const skill = document.querySelector("#view-library .lib-vl > .row.lib-skill.src");
          const skillBox = skill?.getBoundingClientRect();
          const nameBox = skill?.querySelector(":scope > .who > .name")?.getBoundingClientRect();
          const whoBox = skill?.querySelector(":scope > .who")?.getBoundingClientRect();
          const srcBox = skill?.querySelector(":scope > .who > .lib-src")?.getBoundingClientRect();
          const found = [...document.querySelectorAll("#view-library .lib-list > .row.lib-found")].slice(0, 2);
          const foundRows = found.map((row) => {
            const box = row.getBoundingClientRect();
            const action = row.querySelector(":scope > button.action")?.getBoundingClientRect();
            const remove = row.querySelector(":scope > button.lib-icon.danger")?.getBoundingClientRect();
            return { box: [box.x, box.y, box.width, box.height], action: action && [action.x, action.y, action.width, action.height], remove: remove && [remove.x, remove.y, remove.width, remove.height] };
          });
          return {
            skill: skillBox && [skillBox.y, skillBox.height],
            name: nameBox && [nameBox.y, nameBox.height],
            who: whoBox && [whoBox.y, whoBox.height],
            src: srcBox && [srcBox.y, srcBox.height],
            found: foundRows,
          };
        });
        assert(result.skill && result.name && result.who && result.src, "a source skill row is drawn");
        const [rowY, rowH] = result.skill;
        assert(result.name[0] >= rowY - 0.5, `skill name starts inside its row: ${JSON.stringify(result)}`);
        assert(result.who[0] + result.who[1] <= rowY + rowH + 0.5, `skill text stays inside its row: ${JSON.stringify(result)}`);
        assert(result.src[0] + result.src[1] <= rowY + rowH + 0.5, `skill source stays inside its row: ${JSON.stringify(result)}`);
        assert.equal(result.found.length, 2, "two found skills are listed");
        for (const row of result.found) {
          assert(row.action && row.remove, `found row has both actions: ${JSON.stringify(result)}`);
          assert(Math.abs(row.action[1] - row.remove[1]) <= 0.5, `found actions share a line: ${JSON.stringify(result)}`);
          assert(row.action[1] >= row.box[1] - 0.5 && row.action[1] + row.action[3] <= row.box[1] + row.box[3] + 0.5, `found actions stay in row: ${JSON.stringify(result)}`);
        }
        assert.deepEqual(errors, []);
      } finally {
        await ctx.close();
      }
    } finally {
      await browser.close();
    }
  });
}

// The update pill's occasional actions stay off the core script budget
window.skipUpdate = async function (v) {
  $("#update").hidden = true;
  try {
    const ns = await writingPrefs(api("settings/update-skip", { version: v }));
    prefs = ns;
    if (state) state.settings = ns;
    if (v) status(t("Update hidden for 3 days; Settings still has it"), "ok", 3000);
  } catch (e) {
    statusErr(e);
  }
  renderUpdateBadge();
  if (view === "settings" && prefs) renderSettings();
};

// A web page waits for the version it restarted into before reloading
window.backAsNew = async function (was) {
  if (!web) return;
  for (let i = 0; i < 180; i++) {
    await new Promise((r) => setTimeout(r, 1000));
    const u = await fetch("/api/update").then((r) => (r.ok ? r.json() : null)).catch(() => null);
    if (u && u.current !== was) return location.reload();
  }
};

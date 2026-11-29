// Installed narrowed as Discover is (WJaunita45604 on X): the same strip of
// kinds and the same Origin menu, over what is installed. Each plugin is
// put where Discover puts it: its card's kind and origin (kindOf, srcOf),
// and for one the market doesn't list, the same read from what it is: its
// chips' kind, a git one on GitHub, a @magpie-community package the
// community's, else another author's. plugins.js imports this when its
// page is first drawn, so it weighs nothing on the core; until then the
// list is drawn whole. st holds the picks; the strip and the menu show
// only where there are two or more to pick from.
window.pmInstalled = function ({ es, st, everything, entryOf, kindOf, srcOf, name, isGit, ORDER, SOURCES, kindStrip, originButton, drawBody }) {
  const card = new Map();
  for (const l of everything(() => true)) { const e = entryOf(l.package); if (e && !card.has(e)) card.set(e, l); }
  const sorted = es.map((e) => {
    const l = card.get(e);
    if (l) return { e, kind: kindOf(l), src: srcOf(l) };
    const kind = e.middleware || e.isMiddleware || e.gateway || e.isGateway ? "mw" : e.agent || e.isAgent ? "ag" : e.tools?.length && !e.providers?.length ? "tl" : e.page && !e.providers?.length ? "pg" : "pv";
    return { e, kind, src: isGit(e.spec) ? "gh" : name(e.spec).startsWith("@magpie-community/") ? "ours" : "third" };
  });
  const kinds = ORDER.filter((k) => sorted.some((x) => x.kind === k));
  const srcs = SOURCES.map(([v]) => v).filter((v) => v && sorted.some((x) => x.src === v));
  if (!kinds.includes(st.kind) || kinds.length < 2) st.kind = "";
  if (!srcs.includes(st.src) || srcs.length < 2) st.src = "";
  const base = sorted.filter((x) => !st.src || x.src === st.src);
  const shown = base.filter((x) => !st.kind || x.kind === st.kind).map((x) => x.e);
  let none = null;
  if (!shown.length) {
    // a pick that leaves nothing says so, with the way back
    none = el("div", "pm-ghnone");
    const every = el("button", "text", t("Show all"));
    every.type = "button";
    every.onclick = () => { st.kind = st.src = ""; drawBody(); };
    none.append(el("span", "", t("No plugin matches")), every);
  }
  return {
    shown, none,
    strip: kinds.length > 1 ? kindStrip(kinds, (k) => base.filter((x) => !k || x.kind === k).length, st.kind, (k) => { st.kind = k; drawBody(); }) : null,
    pop: srcs.length > 1 ? originButton(st.src, null, (v) => { st.src = v; drawBody(); }) : null,
  };
};

// The page's API reads do not constrain the hooks or service its package runs
// Say their local-file access on the same line, before it is enabled too
window.pmPageLine = function (p, names) {
  const d = el("div", "sub pm-mw pm-page");
  const reads = (p.reads || []).map((r) => t(names[r] || r));
  const pages = { sessions: "Sessions", library: "Library", routing: "Routing", usage: "Usage" };
  const page = p.replaces && t(pages[p.replaces] || p.replaces);
  const hosted = p.hooks || p.service;
  if (hosted) d.classList.add("wraps");
  const base = page
    ? reads.length
      ? t("Takes the place of the {page} page, and can read {reads}", { page, reads: reads.join(t(", ")) })
      : hosted ? t("Takes the place of the {page} page", { page })
        : t("Takes the place of the {page} page, and reads nothing of magpie's", { page })
    : reads.length
      ? t("Adds a page to the sidebar, which can read {reads}", { reads: reads.join(t(", ")) })
      : t(hosted ? "Adds a page to the sidebar" : "Adds a page to the sidebar, which reads nothing of magpie's");
  const access = hosted && t(p.hooks && p.service
    ? "runs hooks and a local service that can read local files, including your agents' sessions"
    : p.hooks ? "runs hooks that can read local files, including your agents' sessions"
      : "runs a local service that can read local files, including your agents' sessions");
  d.textContent = d.title = access ? t("{page}; {access}", { page: base, access }) : base;
  return d;
};

// what a failed install left in plugins/ that no plugin is installed as:
// Bun installs each again with every plugin, and one it can't install
// failed them all (agency-agents, CHENGJIAHEGOXIS on X). Each can be
// removed here, below Installed's list, empty or not.
window.pmLeftovers = function (body, mine, logo, act, busy) {
  const ls = mine?.leftovers || [];
  if (!ls.length) return;
  const box = el("section", "pm-sec pm-leftovers");
  const h = el("div", "pm-sechead");
  h.append(el("h3", "", t("Not used by any plugin")));
  const list = el("div", "list pm-list");
  for (const x of ls) {
    const r = el("div", "row pm-row");
    r.dataset.leftover = x.name;
    const who = el("div", "who");
    const nm = el("div", "name");
    nm.append(el("span", "", x.name));
    if (x.version) nm.append(el("span", "pm-ver", "v" + x.version));
    who.append(nm);
    const val = el("div", "val");
    const key = "leftover:" + x.name;
    const rm = el("button", "text quiet", busy.get(key) === "leftover" ? t("Removing…") : t("Remove"));
    rm.title = x.spec;
    rm.disabled = busy.size > 0;
    rm.onclick = () => act(key, "leftover", { spec: x.name });
    val.append(rm);
    r.append(logo("", false), who, val);
    list.append(r);
  }
  box.append(h, list);
  body.append(box);
};

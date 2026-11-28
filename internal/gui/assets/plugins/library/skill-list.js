// Skills lists load with the Library page, outside the core scripts
export function skillLists(page, el) {
  // A list of items of estimated heights ({ key, h, make }) drawn in two goes:
  // the rows near the page's view at once, with room kept above and below
  // for the rest, and then the rest while the page is idle, a few rows at
  // a time, each kept once drawn. A scroll builds nothing and takes nothing
  // away, so it only paints what's there — unless it outruns the filling,
  // when what's left is drawn at once rather than a view a frame. A row
  // still wanted after a change (a filter, a fold) is kept as it is.
  const lists = new Set();
  let active = false;
  let listFrame = 0;
  function syncLists() {
    cancelAnimationFrame(listFrame);
    listFrame = 0;
    if (!active || page.hidden) return;
    let vp = null;
    for (const w of lists) {
      if (!w.el.isConnected) { w.dispose(); lists.delete(w); continue; } // its page is gone; one drawn again comes back
      if (!w.full()) w.sync(vp ||= page.getBoundingClientRect());
    }
  }
  const queueLists = () => { if (!listFrame) listFrame = requestAnimationFrame(syncLists); };
  // and while the page scrolls, its lists say so (library.css, .scrolling)
  let still = 0, sizing = 0;
  const settled = () => { still = 0; for (const w of lists) w.el.classList.remove("scrolling"); };
  function wireLists() {
    page.addEventListener("scroll", () => {
      if (!active) return;
      queueLists();
      if (!still) for (const w of lists) w.el.classList.add("scrolling");
      clearTimeout(still);
      still = setTimeout(settled, 150);
    }, { passive: true });
    // and while the window is resized, the page says so (.lib-resizing): a
    // chip's slide is not run as the hand closes up, which in WebKit was
    // most of each step's time with thousands of chips (lexrus on X)
    window.addEventListener("resize", () => {
      if (!active) return;
      queueLists();
      if (!sizing) page.classList.add("lib-resizing");
      clearTimeout(sizing);
      sizing = setTimeout(() => { sizing = 0; page.classList.remove("lib-resizing"); }, 600);
    });
  }

  // The filling: one list's next few rows per idle moment, the lists in turn.
  const FILL = 20;
  const filling = new Set();
  let fillTask = 0;
  const idle = window.requestIdleCallback
    ? (f) => requestIdleCallback(f, { timeout: 200 })
    : (f) => setTimeout(f, 24);
  function queueFill(w) {
    filling.add(w);
    if (!fillTask) fillTask = idle(fillSome);
  }
  function fillSome() {
    fillTask = 0;
    for (const w of filling) {
      if (!w.el.isConnected || w.full()) { filling.delete(w); continue; }
      w.grow(FILL);
      if (w.full()) filling.delete(w);
      break;
    }
    if (filling.size) fillTask = idle(fillSome);
  }

  function windowed() {
    const box = el("div", "lib-vl");
    const above = el("div", "lib-vpad"), below = el("div", "lib-vpad");
    box.append(above, below);
    let items = [], tops = [0], from = 0, to = 0;
    let live = new Map(); // key → its row, for the items from…to
    // placed: drawn where the view is since the items were set. A list set
    // before its page was in the window (render) has only its first rows,
    // and its first look at the view is a placing, not a scroll that
    // outran the filling: taken for one, it drew every row at once, all
    // 150 skills before the tab's first frame (gandli on X)
    let placed = false;
    const w = { el: box, shown: false };
    const rowItems = new WeakMap(), heights = new WeakMap();
    // Tags can wrap in a narrow window. Keep the reservation in step with
    // the real rows, including a resize after the list was filled (#5512)
    const sizes = new ResizeObserver((entries) => {
      let changed = false;
      for (const entry of entries) {
        const it = rowItems.get(entry.target);
        const h = entry.borderBoxSize?.[0]?.blockSize || entry.target.offsetHeight;
        heights.set(entry.target, h);
        if (it && h && it.h !== h) { it.h = h; changed = true; }
      }
      if (changed) { measure(); pads(); queueLists(); }
    });
    w.dispose = () => sizes.disconnect();
    w.resume = () => { for (const n of live.values()) sizes.observe(n); };
    const measure = () => {
      tops = [0];
      for (const it of items) tops.push(tops[tops.length - 1] + it.h);
    };
    // the first item whose bottom is below y
    const at = (y) => {
      let lo = 0, hi = items.length;
      while (lo < hi) { const mid = (lo + hi) >> 1; if (tops[mid + 1] > y) hi = mid; else lo = mid + 1; }
      return lo;
    };
    const node = (i) => {
      const it = items[i];
      let n = live.get(it.key);
      if (!n) n = it.make();
      sizes.observe(n);
      rowItems.set(n, it);
      n.classList.toggle("first", i === 0);
      return n;
    };
    const pads = () => {
      above.style.height = tops[from] + "px";
      below.style.height = tops[items.length] - tops[to] + "px";
    };
    // draw items a…b around those drawn (a ≤ from, b ≥ to), or afresh,
    // keeping the rows of those already drawn
    function show(a, b, fresh) {
      if (!fresh && a === from && b === to) return;
      if (!fresh && a <= from && b >= to && from < to) {
        if (a < from) {
          const f = document.createDocumentFragment();
          const made = [];
          for (let i = a; i < from; i++) { const n = node(i); made.push([items[i].key, n]); f.append(n); }
          above.after(f);
          for (const [k, n] of made) live.set(k, n);
        }
        if (b > to) {
          const f = document.createDocumentFragment();
          for (let i = to; i < b; i++) { const n = node(i); live.set(items[i].key, n); f.append(n); }
          below.before(f);
        }
      } else {
        const next = new Map(), rows = [];
        for (let i = a; i < b; i++) { const n = node(i); next.set(items[i].key, n); rows.push(n); }
        for (const [k, n] of live) if (next.get(k) !== n) { sizes.unobserve(n); n.remove(); }
        live = next;
        // rows kept stay where they are; the others go in between them
        let prev = above;
        for (const n of rows) {
          if (prev.nextSibling !== n) prev.after(n);
          prev = n;
        }
      }
      from = a; to = b;
      pads();
    }
    w.full = () => from === 0 && to === items.length;
    // n more rows, below what's drawn first, then above it
    w.grow = (n) => {
      const b = Math.min(items.length, to + n);
      show(Math.max(0, from - (n - (b - to))), b);
    };
    w.set = (next) => {
      lists.add(w);
      items = next;
      for (const it of items) it.h = heights.get(live.get(it.key)) || it.h;
      measure();
      // placed, what's near the view; until then the first rows, enough for one
      placed = false;
      if (box.isConnected && !page.hidden) w.sync(page.getBoundingClientRect(), true);
      else show(0, Math.min(items.length, 12), true);
      if (!w.full()) queueFill(w);
    };
    w.sync = (vp, fresh) => {
      w.shown = true;
      lists.add(w);
      const r = box.getBoundingClientRect();
      const total = tops[items.length];
      if (!total) { show(0, 0, fresh); return; }
      const k = r.height ? r.height / total : 1; // the page may be zoomed
      const view = vp.height / k;
      const top = (vp.top - r.top) / k, bottom = (vp.bottom - r.top) / k;
      // the rows in view and half a view about it
      const a = top - view / 2 > total ? items.length : at(Math.max(0, top - view / 2));
      const b = bottom + view / 2 < 0 ? 0 : Math.min(items.length, at(bottom + view / 2) + 1);
      if (fresh || !placed) { placed = true; show(a, Math.max(a, b), true); return; }
      // a scroll past what's filled in: the rest, now
      if (from === to || (a < b && (a < from || b > to))) show(0, items.length, from === to);
    };
    lists.add(w);
    return w;
  }

  wireLists();
  return {
    create: windowed,
    sync: syncLists,
    resume() {
      active = true;
      for (const w of lists) { w.resume(); if (!w.full()) queueFill(w); }
      queueLists();
    },
    pause() {
      active = false;
      cancelAnimationFrame(listFrame); listFrame = 0;
      if (fillTask) { if (window.cancelIdleCallback) cancelIdleCallback(fillTask); else clearTimeout(fillTask); }
      fillTask = 0; filling.clear();
      clearTimeout(still); settled();
      clearTimeout(sizing); sizing = 0; page.classList.remove("lib-resizing");
      for (const w of lists) w.dispose();
    },
  };
}

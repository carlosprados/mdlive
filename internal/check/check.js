// mdlive's browser check: measures the page as the reader gets it. Each
// function returns findings; Go turns them into errors that name the fix.
window.__mdliveCheck = (() => {
  const rgba = (c) => {
    const m = c && c.match(/rgba?\(([^)]+)\)/);
    if (!m) return null;
    const p = m[1].split(/[\s,\/]+/).filter(Boolean).map(Number);
    return [p[0], p[1], p[2], p.length > 3 ? p[3] : 1];
  };
  const over = (fg, bg) => {
    const a = fg[3];
    return [0, 1, 2].map((i) => fg[i] * a + bg[i] * (1 - a)).concat(1);
  };
  const lum = (c) => {
    const f = (v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); };
    return 0.2126 * f(c[0]) + 0.7152 * f(c[1]) + 0.0722 * f(c[2]);
  };
  const ratio = (a, b) => {
    const x = lum(a), y = lum(b);
    return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
  };
  const hex = (c) => "#" + c.slice(0, 3).map((v) => Math.round(v).toString(16).padStart(2, "0")).join("").toUpperCase();

  // The ground under el: background colours composited from el up to the
  // page. null where a picture or gradient lies under it: not measurable.
  const ground = (el) => {
    const layers = [];
    for (let e = el; e; e = e.parentElement) {
      const cs = getComputedStyle(e);
      if (cs.backgroundImage && cs.backgroundImage !== "none") return null;
      const c = rgba(cs.backgroundColor);
      if (c && c[3] > 0) {
        layers.push(c);
        if (c[3] >= 1) break;
      }
    }
    let bg = [255, 255, 255, 1];
    for (let i = layers.length - 1; i >= 0; i--) bg = over(layers[i], bg);
    return bg;
  };

  const opacity = (el) => {
    let o = 1;
    for (let e = el; e; e = e.parentElement) o *= Number(getComputedStyle(e).opacity);
    return o;
  };

  const heading = (el) => {
    let found = "";
    for (const h of document.querySelectorAll("main h1, main h2, main h3, main h4")) {
      if (h.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING) found = h.textContent.trim();
    }
    return found;
  };

  const shown = (el) => el.getClientRects().length > 0 && getComputedStyle(el).visibility !== "hidden";

  const skip = "svg, script, style, noscript, .visually-hidden, .sr-only, [aria-hidden=true], #mdlive-error";

  // contrast measures the words under root, the whole page by default.
  function contrast(root) {
    root = root || document.body;
    const out = new Map();
    for (const el of root.querySelectorAll("*")) {
      if (el.closest(skip) || !shown(el)) continue;
      let text = [...el.childNodes].filter((n) => n.nodeType === 3).map((n) => n.textContent).join("").trim();
      // A control's words are not its text nodes: a select shows its chosen
      // option (whose own box is never on screen), an input its value. A
      // chart's menu drew its choice near black on a dark ground, unmeasured.
      if (el.tagName === "SELECT") text = el.selectedIndex >= 0 ? el.options[el.selectedIndex].text.trim() : "";
      else if (el.tagName === "INPUT" && /^(text|number|search|email|url|tel|)$/.test(el.type)) text = (el.value || el.placeholder || "").trim();
      if (!text) continue;
      const cs = getComputedStyle(el);
      const bg = ground(el);
      const fg0 = rgba(cs.color);
      if (!bg || !fg0) continue;
      const o = opacity(el);
      if (o === 0) continue;
      const fg = over([fg0[0], fg0[1], fg0[2], fg0[3] * o], bg);
      const size = parseFloat(cs.fontSize), bold = Number(cs.fontWeight) >= 700;
      const need = size >= 24 || (size >= 18.66 && bold) ? 3 : 4.5;
      const r = ratio(fg, bg);
      if (r + 0.005 >= need) continue;
      const key = hex(fg) + " on " + hex(bg);
      const f = out.get(key) || { fg: hex(fg), bg: hex(bg), ratio: Math.round(r * 100) / 100, need, count: 0, sample: text.slice(0, 60), heading: heading(el), code: !!el.closest("pre, code") };
      f.count++;
      out.set(key, f);
    }
    // A chart's words: axes and legends lie on the page's ground, but a
    // label set on a mark (a slice's 25 %, a bar's value) lies on the mark's
    // colour, which the brand chose for the series, not for text.
    // A scene's own words (a packet's label, a count, a badge) lie on the
    // pill scene.js draws under them, on the diagram.
    const figSel = '[data-mdlive-block="vega-lite"], [data-mdlive-block="scene"]';
    const figs = (root.matches && root.matches(figSel) ? [root] : []).concat([...root.querySelectorAll(figSel)]);
    for (const fig of figs) {
      const page = ground(fig);
      if (!page) continue;
      const words = fig.dataset.mdliveBlock === "scene" ? ".mdlive-overlay text" : "svg text";
      for (const t of fig.querySelectorAll(words)) {
        const text = t.textContent.trim();
        if (!text || !shown(t)) continue;
        const cs = getComputedStyle(t);
        const fill = rgba(cs.fill);
        if (!fill) continue;
        const b = t.getBoundingClientRect();
        if (b.width * b.height < 1) continue;
        const x = b.left + b.width / 2, y = b.top + b.height / 2;
        let bg = page;
        for (const e of document.elementsFromPoint(x, y)) {
          if (e === t || t.contains(e)) continue;
          if (!fig.contains(e) || !e.closest("svg")) break;
          if (!e.matches("path, rect, circle, ellipse, polygon")) continue;
          const s = getComputedStyle(e);
          const c = rgba(s.fill);
          if (!c || c[3] === 0 || s.fill === "none") continue;
          bg = over([c[0], c[1], c[2], c[3] * Number(s.fillOpacity) * opacity(e)], page);
          break;
        }
        // Vega hides a label that would overlap another with opacity 0.
        const alpha = fill[3] * Number(cs.fillOpacity) * opacity(t);
        if (alpha === 0) continue;
        const fg = over([fill[0], fill[1], fill[2], alpha], bg);
        const size = parseFloat(cs.fontSize), bold = Number(cs.fontWeight) >= 700;
        const need = size >= 24 || (size >= 18.66 && bold) ? 3 : 4.5;
        const r = ratio(fg, bg);
        if (r + 0.005 >= need) continue;
        const key = "chart " + hex(fg) + " on " + hex(bg);
        const f = out.get(key) || { fg: hex(fg), bg: hex(bg), ratio: Math.round(r * 100) / 100, need, count: 0, sample: text.slice(0, 60), heading: heading(fig), code: false, chart: fig.dataset.mdliveName || "a chart" };
        f.count++;
        out.set(key, f);
      }
    }
    return [...out.values()];
  }

  // steps puts every stepped block (a scene, a terminal, a stepped chart)
  // on each of its steps, as a click leaves it, and measures its words
  // there: a label drawn on step 4 is on no screen the page opens at.
  function steps() {
    const s = window.__mdliveSteppers, out = [];
    if (!s) return out;
    for (let i = 0; i < s.count(); i++) {
      const fig = document.querySelectorAll("[data-mdlive-steps]")[i];
      for (let k = 1; k <= s.steps(i); k++) {
        s.show(i, k);
        for (const f of contrast(fig)) out.push(Object.assign(f, { step: k, chart: s.name(i) }));
      }
    }
    s.page();
    return out;
  }

  function blocks() {
    const out = [];
    for (const fig of document.querySelectorAll("[data-mdlive-block]")) {
      const name = fig.dataset.mdliveName || fig.dataset.mdliveBlock;
      if (fig.dataset.mdliveError) { out.push({ name, why: "did not draw: " + fig.dataset.mdliveError }); continue; }
      const svgs = [...fig.querySelectorAll("svg")].filter((s) => shown(s) && !s.parentElement.closest("svg"));
      const svg = svgs[0];
      if (!svg) { out.push({ name, why: "drew nothing: no picture on the page" }); continue; }
      const r = svg.getBoundingClientRect();
      if (r.width * r.height < 1) { out.push({ name, why: "drew nothing: its picture has no area" }); continue; }
      if (fig.dataset.mdliveBlock === "plotly") {
        // The plot is a WebGL canvas; the SVG over it holds only the legend
        // and the hover labels.
        const gl = [...fig.querySelectorAll("canvas")].some((c) => {
          const b = c.getBoundingClientRect();
          return b.width * b.height > 0;
        });
        if (!gl) out.push({ name, why: "drew nothing: no 3D picture on the page" });
      }
      if (fig.dataset.mdliveBlock === "vega-lite") {
        const marks = [...svg.querySelectorAll(".role-mark > *")].filter((m) => {
          const b = m.getBoundingClientRect();
          return b.width * b.height > 0;
        });
        if (marks.length === 0) out.push({ name, why: "drew axes and no marks: its data has no rows the chart can plot" });
      }
    }
    // A table of three rows or more is made sortable by mdlive's script;
    // one that is not means the script did not run.
    for (const t of document.querySelectorAll("main table")) {
      const rows = t.tBodies[0] ? t.tBodies[0].rows.length : 0;
      if (t.tHead && rows >= 4 && !t.dataset.mdliveSortable && !t.querySelector("[rowspan], [colspan]")) {
        out.push({ name: "the table under \"" + heading(t) + "\"", why: "did not become sortable", table: true });
      }
    }
    return out;
  }

  function fonts() {
    const out = [];
    for (const f of document.fonts) if (f.status === "error") out.push(f.family + " " + f.weight + " " + f.style);
    return out;
  }

  function overflow() {
    const vw = document.documentElement.clientWidth;
    if (document.documentElement.scrollWidth <= vw + 1) return [];
    const out = [];
    const scrolls = (e) => /(auto|scroll|hidden|clip)/.test(getComputedStyle(e).overflowX);
    for (const el of document.body.querySelectorAll("*")) {
      if (!shown(el) || el.closest("script, style")) continue;
      const r = el.getBoundingClientRect();
      if (r.right <= vw + 1) continue;
      let inside = false;
      for (let p = el.parentElement; p && p !== document.body; p = p.parentElement) {
        if (scrolls(p) || p.getBoundingClientRect().right > vw + 1) { inside = true; break; }
      }
      if (inside) continue;
      const what = el.closest("[data-mdlive-name]");
      out.push({
        tag: el.tagName.toLowerCase() + (el.className && typeof el.className === "string" ? "." + el.className.trim().split(/\s+/)[0] : ""),
        width: Math.round(r.width), right: Math.round(r.right), viewport: vw,
        name: what ? what.dataset.mdliveName : "", heading: heading(el),
        sample: (el.textContent || "").trim().slice(0, 50),
        fixed: !!(el.style && (el.style.width || el.style.minWidth)),
      });
      if (out.length >= 5) break;
    }
    return out;
  }

  // ready: charts and 3D plots drawn (or failed), faces loaded.
  async function ready() {
    await document.fonts.ready;
    const charts = [...document.querySelectorAll('[data-mdlive-block="vega-lite"], [data-mdlive-block="plotly"]')];
    return charts.every((f) => f.dataset.mdliveDrawn === "1" || f.dataset.mdliveError);
  }

  // settle: two frames, so that size observers have run and marked what
  // they are redrawing.
  function settle() {
    return new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))));
  }

  function dark() { return document.body.classList.contains("quarto-dark"); }

  // toggle switches theme and clears the charts' drawn marks, so ready()
  // waits for the redraw.
  function toggle() {
    document.querySelectorAll('[data-mdlive-block="vega-lite"], [data-mdlive-block="plotly"]').forEach((f) => { f.dataset.mdliveDrawn = ""; });
    const t = document.querySelector(".quarto-color-scheme-toggle");
    if (!t) return false;
    t.click();
    return true;
  }

  return { contrast, steps, blocks, fonts, overflow, ready, settle, dark, toggle };
})();
true

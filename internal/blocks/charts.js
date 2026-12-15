<script>
// mdlive: draw every chart block, and draw it again when the reader switches
// theme. A chart drawn once keeps the colours it was drawn with: a white chart
// in a dark page.
(function () {
  var views = [], gen = 0;
  var themes = JSON.parse(document.getElementById("mdlive-vega-config").textContent);
  function dark() { return document.body.classList.contains("quarto-dark"); }
  function draw() {
    var isDark = dark(), mine = ++gen;
    // A control's value (a param with bind) is the reader's choice: a draw
    // in the other theme starts from it, not from the spec's value.
    views.forEach(function (v) {
      var fig = v.fig, chosen = {};
      (v.spec.params || []).forEach(function (p) {
        if (p.bind && !p.select) {
          try { chosen[p.name] = v.view.signal(p.name); } catch (e) { /* not a signal: left as written */ }
        }
      });
      fig.mdliveParams = chosen;
      // A brush or a click selection is the reader's too: the redraw in the
      // other theme would drop it. Vega's own state carries both.
      // Only the selections: each one's store (what it holds) and, for a
      // brush, the pixel extent it is drawn at. The rest of the state carries
      // the old draw's internals and breaks the new one.
      var stores = [], boxes = [];
      (function walk(sp) {
        if (!sp || typeof sp !== "object") return;
        (sp.params || []).forEach(function (p) {
          if (!p.select || p.bind === "scales") return;
          stores.push(p.name + "_store");
          if ((p.select.type || p.select) === "interval") boxes.push(p.name + "_x", p.name + "_y");
        });
        ["layer", "hconcat", "vconcat", "concat"].forEach(function (k) { (sp[k] || []).forEach(walk); });
        walk(sp.spec);
      })(v.spec);
      var has = function (l) { return function (n) { return l.indexOf(n) >= 0; }; };
      try { fig.mdliveState = stores.length ? v.view.getState({ data: has(stores), signals: has(boxes), recurse: true }) : null; } catch (e) { fig.mdliveState = null; }
      v.finalize();
    });
    views = [];
    document.querySelectorAll('[data-mdlive-block="vega-lite"]').forEach(function (fig) {
      var el = fig.querySelector(".mdlive-view");
      var spec = JSON.parse(fig.querySelector('script[type="application/json"]').textContent);
      var chosen = fig.mdliveParams || {};
      (spec.params || []).forEach(function (p) {
        if (Object.prototype.hasOwnProperty.call(chosen, p.name)) p.value = chosen[p.name];
        // A stepped chart draws at the step it is on (scene.js sets it).
        if (p.name === "step" && fig.mdliveStep != null) p.value = fig.mdliveStep;
      });
      var opts = {
        actions: false, renderer: "svg",
        config: themes[isDark ? "dark" : "light"],
        tooltip: { theme: isDark ? "dark" : "light" }
      };
      vegaEmbed(el, spec, opts).then(function (r) {
        // A switch while this one drew: the newer draw owns the element.
        if (mine !== gen) { r.finalize(); return; }
        r.fig = fig;
        views.push(r);
        fig.mdliveView = r.view;
        if (fig.mdliveState) { try { r.view.setState(fig.mdliveState); } catch (e) { /* a spec that changed shape: start clean */ } }
        // Its height as written, before a slide grows it (a concat or a
        // facet has no single height: it keeps its size).
        try { fig.mdliveBase = r.view.height(); } catch (e) { fig.mdliveBase = 0; }
        grow(fig);
        fig.dataset.mdliveDrawn = "1";
      }).catch(function (e) {
        fig.dataset.mdliveError = String(e);
        el.textContent = "mdlive: " + fig.dataset.mdliveName + " did not draw: " + e;
        console.error("mdlive:", fig.dataset.mdliveName, e);
      });
    });
  }
  // A slide with room left grows its chart (see present.js).
  function grow(fig) {
    var v = fig.mdliveView;
    if (!v || !fig.mdliveBase) return;
    v.height(fig.mdliveBase + (+fig.dataset.mdliveGrow || 0)).runAsync();
  }
  var last = null;
  function maybe() {
    var d = dark();
    if (d !== last) { last = d; draw(); }
  }
  function start() {
    // Vega measures its labels when it draws: drawn before the brand's faces
    // load, they are laid out for the fallback face and overlap or clip.
    (document.fonts ? document.fonts.ready : Promise.resolve()).then(maybe);
    new MutationObserver(maybe).observe(document.body, { attributes: true, attributeFilter: ["class"] });
    document.querySelectorAll('[data-mdlive-block="vega-lite"]').forEach(function (fig) {
      fig.addEventListener("mdlive-grow", function () { grow(fig); });
    });
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();
})();
</script>
<style>
.mdlive-chart { margin: 1.5rem 0; }
.mdlive-chart .mdlive-view { width: 100%; }
.mdlive-chart figcaption { margin-top: .5rem; font-size: .9em; }
/* A chart wider than a phone scrolls in its own box, not the page. */
.mdlive-chart .mdlive-view { overflow-x: auto; }
/* A chart's controls (a param's bind) in the brand, not the browser's blue. */
.mdlive-chart .vega-bind input, .mdlive-chart .vega-bind select { accent-color: var(--mdlive-brand); }
.mdlive-chart .vega-bind select, .mdlive-chart .vega-bind input:not([type=range]):not([type=checkbox]):not([type=radio]) {
  color: var(--mdlive-text); background-color: var(--mdlive-surface); border: 1px solid var(--mdlive-rule); border-radius: 4px; padding: .1rem .3rem;
}
.mdlive-chart .vega-bind { display: flex; flex-wrap: wrap; gap: .5rem; align-items: center; margin-top: .5rem; }
</style>

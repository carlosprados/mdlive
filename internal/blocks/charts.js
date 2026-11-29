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
    views.forEach(function (v) { v.finalize(); });
    views = [];
    document.querySelectorAll('[data-mdlive-block="vega-lite"]').forEach(function (fig) {
      var el = fig.querySelector(".mdlive-view");
      var spec = JSON.parse(fig.querySelector('script[type="application/json"]').textContent);
      var opts = {
        actions: false, renderer: "svg",
        config: themes[isDark ? "dark" : "light"],
        tooltip: { theme: isDark ? "dark" : "light" }
      };
      vegaEmbed(el, spec, opts).then(function (r) {
        // A switch while this one drew: the newer draw owns the element.
        if (mine !== gen) { r.finalize(); return; }
        views.push(r);
        fig.dataset.mdliveDrawn = "1";
      }).catch(function (e) {
        fig.dataset.mdliveError = String(e);
        el.textContent = "mdlive: " + fig.dataset.mdliveName + " did not draw: " + e;
        console.error("mdlive:", fig.dataset.mdliveName, e);
      });
    });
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
</style>

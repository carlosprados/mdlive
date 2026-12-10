<script>
// mdlive: draw every 3D block, and draw it again in the other theme's colours
// when the reader switches, keeping the camera the reader turned to.
(function () {
  var cfg = JSON.parse(document.getElementById("mdlive-plotly-config").textContent);
  // Under this width a colour bar beside the scene takes a fifth of it and
  // the scene is cropped: the bar goes under it and the camera draws back.
  var NARROW = 600;
  function dark() { return document.body.classList.contains("quarto-dark"); }
  // The page's language for the toolbar, hover dates and month names.
  if (cfg.locale) Plotly.register(Object.assign({ moduleType: "locale" }, cfg.locale));

  // fresh draws from nothing: react leaves the old colour bar's labels
  // behind when the bar changes orientation.
  function drawOne(fig, fresh) {
    var el = fig.querySelector(".mdlive-view");
    var spec = JSON.parse(fig.querySelector('script[type="application/json"]').textContent);
    var layout = spec.layout || {};
    var narrow = el.clientWidth < NARROW;
    el.mdliveNarrow = narrow;
    if (!layout.template) layout.template = cfg[dark() ? "dark" : "light"];
    if (!layout.separators) layout.separators = cfg.separators;
    // The box is the figure's height: resize fits the plot to its box, and
    // a box held at 480 px drew a scene asked for at 260 at 480, so a slide
    // with a line above it ran off the screen and no height could fix it.
    // A slide with room left grows the figure (see present.js).
    fig.mdliveBase = fig.mdliveBase || layout.height;
    layout.height = height(fig);
    el.style.height = layout.height + "px";
    // The width too is ours, the box's: a relayout wrote the slide's 1120
    // into the layout, and back on the page the plot kept it, wider than
    // the column, with the page scrolling sideways. Hidden, Plotly sizes it
    // and watch draws it anew once shown.
    layout.width = el.clientWidth || undefined;
    if (narrow) {
      layout.margin = Object.assign({ l: 0, r: 0, t: 10, b: 0 }, layout.margin);
      spec.data.forEach(function (t) {
        // A trace's own scale shows unless turned off; a marker's only when
        // asked for.
        var scales = [];
        if (t.type !== "scatter3d" && t.showscale !== false) scales.push(t);
        if (t.marker && (t.marker.colorbar || t.marker.showscale)) scales.push(t.marker);
        scales.forEach(function (o) {
          var cb = o.colorbar;
          if (!cb || !cb.orientation) {
            o.colorbar = Object.assign({}, cb, { orientation: "h", y: 0, yanchor: "top", thickness: 12,
              title: Object.assign({}, cb && cb.title, { side: "top" }) });
          }
        });
      });
    }
    // Each scene: the reader's camera if they turned it, else the figure's,
    // else one drawn back far enough that the whole scene fits.
    var shown = el._fullLayout;
    Object.keys(layout).concat(["scene"]).forEach(function (k) {
      if (!/^scene\d*$/.test(k)) return;
      var sc = layout[k] = Object.assign({}, layout[k]);
      if (shown && shown[k] && el.mdliveTurned) sc.camera = JSON.parse(JSON.stringify(shown[k].camera));
      // On a phone the scene is also moved right: seen from this corner the
      // z axis stands at its left edge, and its title fell past the box.
      else if (!sc.camera) sc.camera = narrow ? { eye: { x: 2.4, y: 2.4, z: 1.7 }, center: { x: 0.12, y: -0.12, z: -0.1 } }
        : { eye: { x: 1.6, y: 1.6, z: 1.1 } };
      // On a phone an axis drawn short (z of a surface, flattened to the
      // data's proportions) piled eight labels into 70 px, and the closer
      // camera put them past the box's left edge. Four marks at most, unless
      // the author chose them.
      if (narrow) ["xaxis", "yaxis", "zaxis"].forEach(function (a) {
        var ax = sc[a] = Object.assign({}, sc[a]);
        if (ax.nticks == null && ax.tickvals == null && ax.dtick == null) ax.nticks = 4;
      });
    });
    fig.dataset.mdliveDrawn = "";
    if (fresh) { Plotly.purge(el); el.mdliveListening = false; }
    var config = Object.assign({}, spec.config);
    if (cfg.locale && !config.locale) config.locale = cfg.locale.name;
    return Plotly.react(el, spec.data, layout, config).then(function () {
      // Without WebGL Plotly writes a notice in place of the plot and
      // resolves anyway.
      if (!el.querySelector("canvas")) throw new Error("no WebGL: this browser cannot draw 3D");
    }).then(function () {
      if (!el.mdliveListening) {
        el.mdliveListening = true;
        el.on("plotly_relayout", function (e) {
          if (Object.keys(e).some(function (k) { return /^scene\d*\.camera/.test(k); })) el.mdliveTurned = true;
        });
      }
      if (!el.mdliveWatched) {
        el.mdliveWatched = true;
        watch(fig, el);
      }
      fig.dataset.mdliveDrawn = "1";
    }).catch(function (e) {
      fig.dataset.mdliveError = String(e);
      console.error("mdlive:", fig.dataset.mdliveName, e);
    });
  }

  // A plot is drawn at its box's width and follows it: Plotly's own
  // "responsive" follows only the window, a beat late. Crossing NARROW lays
  // the figure out again; any other change only resizes it.
  function watch(fig, el) {
    var width = el.clientWidth;
    new ResizeObserver(function () {
      if (el.clientWidth === width) return;
      var was = width;
      width = el.clientWidth;
      if (width === 0) return; // hidden: another slide, drawn when shown
      // Drawn while hidden (the page opened on another slide), Plotly could
      // not measure its labels and left the colour bar's out: draw anew.
      if (was === 0 || (width < NARROW) !== el.mdliveNarrow) { drawOne(fig, true); return; }
      fig.dataset.mdliveDrawn = "";
      Plotly.relayout(el, { width: width }).then(function () { fig.dataset.mdliveDrawn = "1"; });
    }).observe(el);
  }

  function height(fig) { return fig.mdliveBase + (+fig.dataset.mdliveGrow || 0); }
  function grow(fig) {
    var el = fig.querySelector(".mdlive-view");
    if (!fig.mdliveBase || !el._fullLayout) return;
    el.style.height = height(fig) + "px";
    Plotly.relayout(el, { height: height(fig), width: el.clientWidth || undefined });
  }

  function draw() {
    document.querySelectorAll('[data-mdlive-block="plotly"]').forEach(function (f) { drawOne(f, false); });
  }
  var last = null;
  function maybe() {
    var d = dark();
    if (d !== last) { last = d; draw(); }
  }
  function start() {
    (document.fonts ? document.fonts.ready : Promise.resolve()).then(maybe);
    new MutationObserver(maybe).observe(document.body, { attributes: true, attributeFilter: ["class"] });
    document.querySelectorAll('[data-mdlive-block="plotly"]').forEach(function (fig) {
      fig.addEventListener("mdlive-grow", function () { grow(fig); });
    });
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();
})();
</script>
<style>
.mdlive-plot { margin: 1.5rem 0; }
.mdlive-plot .mdlive-view { width: 100%; }
/* Plotly's toolbar is for a pointer: not on a printed slide or a video. */
body.mdlive-capture .mdlive-plot .modebar-container { display: none; }
.mdlive-plot figcaption { margin-top: .5rem; font-size: .9em; }
</style>

<script>
// mdlive: the page as slides. The title block is the first slide, a # section
// its cover, each ## section one slide; mdbrand's syntax, so one source makes
// the PDF deck and this. Nothing is moved: the slide is the page's own
// elements, shown one set at a time, so every block keeps its brand, its
// theme and its state. The slide is laid out at 1280 × 720 and zoomed to the
// screen, so it reads the same on a laptop and on a projector.
(function () {
  var cfg = JSON.parse(document.getElementById("mdlive-present-config").textContent);
  var W = 1280, H = 720;
  var main, slides = [], at = 0, step = 0, on = false, full = false, ui, button;

  function isSection(el, level) {
    return el.tagName === "SECTION" && el.classList.contains("level" + level);
  }
  function titleOf(el) {
    var h = el.querySelector("h1, h2, .title");
    return h ? h.textContent.trim() : "";
  }

  // parts marks what a slide switches on: main's children, and a # section's.
  function collect() {
    main = document.querySelector("main");
    if (!main) return;
    slides = [];
    var first = [];
    [].forEach.call(main.children, function (c) {
      c.setAttribute("data-mdlive-part", "");
      if (c.tagName !== "SECTION" && c.tagName !== "SCRIPT" && c.tagName !== "STYLE") first.push(c);
    });
    if (first.length) slides.push({ kind: "first", show: first, body: first, title: titleOf(first[0]) || document.title });
    [].forEach.call(main.children, function (c) {
      if (isSection(c, 1)) {
        var own = [].filter.call(c.children, function (x) { return !isSection(x, 2); });
        own.forEach(function (x) { x.setAttribute("data-mdlive-part", ""); });
        slides.push({ kind: "cover", show: [c].concat(own), body: own, title: titleOf(c) });
        [].forEach.call(c.children, function (s) {
          if (isSection(s, 2)) {
            s.setAttribute("data-mdlive-part", "");
            slides.push({ kind: "slide", show: [c, s], body: [s], title: titleOf(s) });
          }
        });
      } else if (isSection(c, 2)) {
        slides.push({ kind: "slide", show: [c], body: [c], title: titleOf(c) });
      }
    });
    slides.forEach(steps);
  }

  // steps numbers what a slide reveals click by click: what follows a pause
  // (. . .), and each point after the first of an incremental list. An
  // element waits for the first step that reveals it.
  function steps(s) {
    var n = 0, mark = function (el, k) { if (!el.hasAttribute("data-mdlive-step")) el.setAttribute("data-mdlive-step", k); };
    s.body.forEach(function (root) {
      var found = [].slice.call(root.querySelectorAll(".mdlive-pause, .incremental li"));
      if (root.matches(".mdlive-pause")) found.unshift(root);
      found.forEach(function (f) {
        if (f.tagName === "LI") {
          if (f.parentElement.firstElementChild === f) return;
          mark(f, ++n);
          return;
        }
        var k = ++n;
        // What follows the pause, at its level and at every level above it
        // inside the slide; never past it, into the next slide.
        for (var el = f; el && el !== root; el = el.parentElement) {
          for (var sib = el.nextElementSibling; sib; sib = sib.nextElementSibling) mark(sib, k);
        }
        // A slide of several elements (a cover, the title slide): the ones
        // after this one wait too.
        s.body.slice(s.body.indexOf(root) + 1).forEach(function (b) { mark(b, k); });
      });
    });
    s.steps = n;
  }

  function fit() {
    var z = Math.min(innerWidth / W, innerHeight / H);
    main.style.zoom = z;
    main.style.left = (innerWidth - W * z) / 2 / z + "px";
    main.style.top = (innerHeight - H * z) / 2 / z + "px";
  }

  function show() {
    var s = slides[at];
    document.querySelectorAll(".mdlive-on").forEach(function (el) { el.classList.remove("mdlive-on"); });
    s.show.forEach(function (el) { el.classList.add("mdlive-on"); });
    main.classList.toggle("mdlive-cover", s.kind === "cover");
    main.classList.toggle("mdlive-first", s.kind === "first");
    document.querySelectorAll("[data-mdlive-step]").forEach(function (el) {
      el.classList.toggle("mdlive-later", +el.getAttribute("data-mdlive-step") > step);
    });
    main.scrollTop = 0;
    ui.textContent = (at + 1) + " / " + slides.length;
    history.replaceState(null, "", "#slide-" + (at + 1));
    // Charts follow the window's size; a slide's box is not the column's.
    requestAnimationFrame(function () { dispatchEvent(new Event("resize")); });
  }

  function go(i, k) {
    at = Math.max(0, Math.min(slides.length - 1, i));
    step = k === "last" ? slides[at].steps : Math.max(0, Math.min(slides[at].steps, k || 0));
    show();
  }
  function next() {
    if (step < slides[at].steps) { step++; show(); } else if (at < slides.length - 1) go(at + 1, 0);
  }
  function prev() {
    if (step > 0) { step--; show(); } else if (at > 0) go(at - 1, "last");
  }

  function enter(i, fullscreen) {
    if (!slides.length) return;
    on = true;
    document.body.classList.add("mdlive-present");
    if (fullscreen && document.documentElement.requestFullscreen) {
      document.documentElement.requestFullscreen().then(function () { full = true; }, function () {});
    }
    fit();
    go(i || 0, 0);
  }
  function exit() {
    if (!on) return;
    on = false;
    var back = slides[at].body[0];
    document.body.classList.remove("mdlive-present");
    document.querySelectorAll(".mdlive-on, .mdlive-later").forEach(function (el) { el.classList.remove("mdlive-on", "mdlive-later"); });
    main.classList.remove("mdlive-cover", "mdlive-first");
    main.style.zoom = main.style.left = main.style.top = "";
    history.replaceState(null, "", location.pathname + location.search);
    if (full && document.fullscreenElement) document.exitFullscreen();
    full = false;
    if (back) back.scrollIntoView();
    dispatchEvent(new Event("resize"));
  }

  function typing(e) {
    var t = e.target;
    return t && (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName));
  }
  function key(e) {
    if (e.ctrlKey || e.metaKey || e.altKey || typing(e)) return;
    if (!on) {
      if (e.key === "p" || e.key === "P") { e.preventDefault(); enter(0, true); }
      return;
    }
    switch (e.key) {
      case "ArrowRight": case "ArrowDown": case "PageDown": case " ": case "Enter": case "n":
        e.preventDefault(); next(); break;
      case "ArrowLeft": case "ArrowUp": case "PageUp": case "Backspace":
        e.preventDefault(); prev(); break;
      case "Home": e.preventDefault(); go(0, 0); break;
      case "End": e.preventDefault(); go(slides.length - 1, 0); break;
      case "Escape": e.preventDefault(); exit(); break;
      case "t": case "T":
        var sw = document.querySelector(".quarto-color-scheme-toggle");
        if (sw) { e.preventDefault(); sw.click(); }
        break;
    }
  }

  function start() {
    collect();
    if (!slides.length) return;
    ui = document.createElement("div");
    ui.className = "mdlive-present-count";
    ui.setAttribute("aria-live", "polite");
    document.body.appendChild(ui);
    button = document.createElement("button");
    button.type = "button";
    button.className = "mdlive-present-button";
    button.textContent = "▶ " + cfg.words.present;
    button.title = cfg.words.key;
    button.addEventListener("click", function () { enter(0, true); });
    document.body.appendChild(button);
    addEventListener("keydown", key);
    addEventListener("resize", function () { if (on) fit(); });
    document.addEventListener("fullscreenchange", function () {
      // Esc in full screen leaves it before the page sees the key.
      if (!document.fullscreenElement && full) { full = false; exit(); }
    });
    var m = /^#slide-(\d+)$/.exec(location.hash);
    // serve reloads on every save: stay on the slide. After the faces load,
    // when the blocks draw, so they draw once at the page's width first.
    if (m) (document.fonts ? document.fonts.ready : Promise.resolve()).then(function () {
      requestAnimationFrame(function () { enter(+m[1] - 1, false); });
    });
  }
  // For the browser check: the slides, shown one by one with every step.
  window.__mdlivePresent = {
    deck: cfg.deck,
    count: function () { return slides.length; },
    title: function (i) { return slides[i] && slides[i].title; },
    show: function (i) { if (!on) enter(i, false); go(i, "last"); return true; },
    exit: function () { exit(); return true; }
  };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();
})();
</script>
<style>
/* A speaker's notes never show on the page or on a slide; a pause is a mark. */
.notes, .mdlive-pause { display: none !important; }
.columns { display: flex; flex-wrap: wrap; gap: 0 2rem; }
.columns > .column { flex: 1 1 18rem; min-width: 0; }

.mdlive-present-button {
  position: fixed; right: 1rem; bottom: 1rem; z-index: 1000;
  font: inherit; font-size: .85rem; padding: .3rem .7rem; cursor: pointer;
  color: var(--mdlive-brand); background: var(--bs-body-bg);
  border: 1px solid var(--mdlive-brand-rule); border-radius: .4rem;
}
.mdlive-present-button:focus-visible { outline: 2px solid var(--mdlive-brand); outline-offset: 2px; }
@media (max-width: 600px) { .mdlive-present-button { display: none; } }
.mdlive-present-count { display: none; }

body.mdlive-present { overflow: hidden; }
/* The slide covers the screen with its own ground; only what floats over it
   goes. Not every child of body: Plotly measures its labels in an svg it
   hangs there, and hidden, it measured nothing and dropped them. */
body.mdlive-present #quarto-content > :not(main),
body.mdlive-present #quarto-back-to-top,
body.mdlive-present .mdlive-present-button { display: none !important; }
body.mdlive-present main {
  position: fixed; z-index: 1000; margin: 0; box-sizing: border-box;
  width: 1280px; height: 720px; max-width: none; padding: 48px 80px;
  overflow-y: auto; overflow-x: hidden; background: var(--bs-body-bg);
  font-size: 26px; line-height: 1.4;
}
body.mdlive-present main [data-mdlive-part]:not(.mdlive-on) { display: none !important; }
body.mdlive-present main .mdlive-later { visibility: hidden; }
body.mdlive-present main h2 { font-size: 1.7em; margin: 0 0 .7em; }
body.mdlive-present main h1 { font-size: 2.4em; }
/* A section's cover and the title slide sit in the middle of the screen. */
body.mdlive-present main.mdlive-cover, body.mdlive-present main.mdlive-first {
  display: flex; flex-direction: column; justify-content: center;
}
body.mdlive-present main.mdlive-cover h1 { border: 0; margin: 0; }
body.mdlive-present main.mdlive-first #title-block-header { border: 0; margin: 0; }
body.mdlive-present main.mdlive-first .title { font-size: 2.6em; }
body.mdlive-present .mdlive-present-count {
  display: block; position: fixed; right: 1rem; bottom: .6rem; z-index: 1001;
  font-size: .85rem; color: var(--mdlive-muted);
}
</style>

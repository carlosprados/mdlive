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
  // A slide's text size, and the smallest a slide may shrink to so that it
  // fits: 18 px of 1280 still reads from the back of a room.
  var SIZE = 26, FLOOR = 18;
  var lastAt = -1, lastStep = -1;
  var main, slides = [], at = 0, step = 0, on = false, full = false, leaving = false, ui, button, moreMark, lessMark;
  var speaker = null; // the speaker's window, once S opened it
  var jotsRead = false; // the notes jotted earlier in this talk, read from serve
  var turned = false; // presenting because the phone was turned on its side
  var blank = null, typed = "", typedAt = 0, laser = false, bar, veil, dot, jump, trail, trace = [], tracing = false;
  var ov = null, ovAt = 0, help = null;
  var ink = null, drawing = false, strokes = {}, pen = null; // D: drawing on the slide
  // serve --share: a page opened with ?follow follows the speaker's slides;
  // the speaker's page, served, says where it is (see serve.FollowPath).
  var follower = /[?&]follow(=|&|$)/.test(location.search);
  var leading = location.protocol.indexOf("http") === 0 && !follower;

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
    slides.forEach(function (s) { s.notes = notesOf(s); s.text = textOf(s); s.jots = []; });
  }

  // steps numbers what a slide reveals click by click: what follows a pause
  // (. . .), and each point after the first of an incremental list. An
  // element waits for the first step that reveals it.
  function steps(s) {
    var n = 0, byIndex = {}, mark = function (el, k) { if (!el.hasAttribute("data-mdlive-step")) el.setAttribute("data-mdlive-step", k); };
    s.body.forEach(function (root) {
      var found = [].slice.call(root.querySelectorAll(".mdlive-pause, .incremental li, .mdlive-lines, .fragment, [data-mdlive-steps]"));
      if (root.matches(".mdlive-pause")) found.unshift(root);
      found.forEach(function (f) {
        if (f.matches(".fragment")) {
          // reveal's fragments: one click each, or one for all that share a
          // fragment-index.
          var ix = f.getAttribute("data-fragment-index"), k;
          if (ix !== null) { if (!(ix in byIndex)) byIndex[ix] = ++n; k = byIndex[ix]; } else k = ++n;
          f.setAttribute("data-mdlive-frag", k);
          if (!/(^|\s)(fade-out|semi-fade-out|strike|highlight[\w-]*|grow|shrink)(\s|$)/.test(f.className)) f.classList.add("mdlive-appear");
          return;
        }
        if (f.hasAttribute("data-mdlive-steps")) {
          // A scene, a terminal, a stepped chart: a click per step (scene.js).
          f.mdliveAt = [];
          for (var j = +f.getAttribute("data-mdlive-steps"); j > 0; j--) f.mdliveAt.push(++n);
          return;
        }
        if (f.matches(".mdlive-lines")) {
          // Each group of lines after the first is one more step.
          f.mdliveGroups = groups(f.getAttribute("data-lines"));
          f.mdliveAt = f.mdliveGroups.slice(1).map(function () { return ++n; });
          return;
        }
        if (f.tagName === "LI") {
          if (f.parentElement.firstElementChild === f) return;
          mark(f, ++n);
          return;
        }
        var k = ++n;
        // What follows the pause, at its level and at every level above it
        // inside the slide; never past it, into the next slide, and never
        // past the next pause at that level, which reveals what follows it:
        // A . . . B . . . C showed B and C on the first click, and the second
        // click showed nothing, since a mark is never overwritten.
        var upTo = function (sib) { return sib && !sib.matches(".mdlive-pause"); };
        for (var el = f; el && el !== root; el = el.parentElement) {
          for (var sib = el.nextElementSibling; upTo(sib); sib = sib.nextElementSibling) mark(sib, k);
        }
        // A slide of several elements (a cover, the title slide): the ones
        // after this one wait too.
        var rest = s.body.slice(s.body.indexOf(root) + 1);
        for (var i = 0; i < rest.length && upTo(rest[i]); i++) mark(rest[i], k);
      });
    });
    s.steps = n;
  }

  // notesOf is a slide's ::: notes, as HTML, for the speaker's window.
  function notesOf(s) {
    var out = [];
    s.body.forEach(function (b) {
      if (b.matches(".notes")) out.push(b.innerHTML);
      b.querySelectorAll(".notes").forEach(function (n) { out.push(n.innerHTML); });
    });
    return out.join("");
  }
  // textOf is the start of what a slide says, for "next" in the speaker's
  // window: enough to know what comes, not a picture of it.
  function textOf(s) {
    var parts = [];
    s.body.forEach(function (b) {
      [b].concat([].slice.call(b.querySelectorAll("p, li"))).forEach(function (el) {
        if (!el.matches("p, li") || el.closest(".notes") || (el.matches("p") && el.closest("li"))) return;
        var t = el.textContent.trim().replace(/\s+/g, " ");
        if (t) parts.push(t);
      });
    });
    var t = parts.join(" · ");
    return t.length > 200 ? t.slice(0, 200) + "…" : t;
  }

  // groups reads "1-3|5|7-9" as the lines each step lights: an empty group
  // (a leading |) lights them all.
  function groups(spec) {
    return (spec || "").split("|").map(function (g) {
      var on = {};
      g.split(",").forEach(function (r) {
        var m = /^\s*(\d+)\s*(?:-\s*(\d+))?\s*$/.exec(r);
        if (!m) return;
        for (var i = +m[1]; i <= +(m[2] || m[1]); i++) on[i] = true;
      });
      return Object.keys(on).length ? on : null;
    });
  }
  // light dims the lines of each stepped block that this step does not
  // light; on the page every line reads.
  function light() {
    document.querySelectorAll(".mdlive-lines").forEach(function (box) {
      var g = null;
      if (on && box.mdliveGroups) {
        var k = box.mdliveAt.filter(function (a) { return a <= step; }).length;
        g = box.mdliveGroups[k];
      }
      var lines = box.querySelectorAll("pre code > span");
      [].forEach.call(lines, function (l, i) {
        l.classList.toggle("mdlive-dim", !!g && !g[i + 1]);
      });
    });
  }

  function fit() {
    var z = Math.min(innerWidth / W, innerHeight / H);
    main.style.zoom = z;
    main.style.left = (innerWidth - W * z) / 2 / z + "px";
    main.style.top = (innerHeight - H * z) / 2 / z + "px";
  }

  // natural is the slide's height as laid out, without what figures grew by
  // to fill it: the figures' growth is ours, not the author's.
  function natural() {
    main.style.height = "auto";
    var h = main.offsetHeight;
    main.style.height = "";
    return h - grown().reduce(function (a, f) { return a + (+f.dataset.mdliveGrow || 0); }, 0);
  }
  function over() {
    return natural() - slack() - H > 1 || main.scrollWidth - main.clientWidth > 1;
  }
  // A 3D scene at the height mdlive gave it (data-mdlive-fit) gives back
  // down to FIT on a slide before the text shrinks: a line above a scene at
  // 480 ran the slide 12 px off the screen.
  var FIT = 320;
  function fitFloor(f) { return f.hasAttribute("data-mdlive-fit") && f.mdliveBase > FIT ? FIT - f.mdliveBase : 0; }
  function slack() { return figures().reduce(function (a, f) { return a - fitFloor(f); }, 0); }
  // shrink sets the slide's text as large as fits, down to FLOOR. Steps not
  // yet shown keep their room, so the size holds for the whole slide; the
  // figures keep theirs, only the text gives way.
  function shrink() {
    var fs = SIZE;
    tail.style.height = "0px"; // ours, not the slide's: paginate sets it again
    main.style.fontSize = "";
    while (over() && fs > FLOOR) main.style.fontSize = --fs + "px";
    slides[at].size = fs;
    more();
  }
  // A chart sized for the page's column looks small on a slide with room
  // left: the charts in the slide's flow (not in a column) share that room.
  // Each block grows its own drawing (Vega's height, Plotly's layout) on
  // mdlive-grow; D2 and Mermaid keep their size, their labels are measured.
  function figures() {
    return [].filter.call(main.querySelectorAll('[data-mdlive-block="vega-lite"], [data-mdlive-block="plotly"]'), function (f) {
      return f.getClientRects().length && !f.closest(".column");
    });
  }
  function grown() { return [].slice.call(main.querySelectorAll("[data-mdlive-grow]")); }
  function setGrow(f, px) {
    var was = +f.dataset.mdliveGrow || 0;
    if (Math.abs(px - was) < 4) return;
    if (Math.round(px) !== 0) f.dataset.mdliveGrow = Math.round(px); else delete f.dataset.mdliveGrow;
    f.dispatchEvent(new Event("mdlive-grow"));
  }
  function grow() {
    var fs = figures(), mine = on && slides[at].kind === "slide";
    grown().forEach(function (f) { if (!mine || fs.indexOf(f) < 0) setGrow(f, 0); });
    if (!mine || !fs.length) return;
    // 8 px short of the bottom: a chart's own rounding must not overflow.
    // Text shrunk to fit leaves no room to grow into, only to give back.
    var room = H - 8 - natural(), full = slides[at].size === SIZE;
    fs.forEach(function (f) {
      var px = full ? room / fs.length : Math.min(0, room / fs.length);
      setGrow(f, Math.max(fitFloor(f), px));
    });
  }

  // more marks a slide that goes on below the screen, even at FLOOR, and
  // one scrolled down that has more above: the top is out of sight too.
  function more() {
    moreMark.hidden = !on || pageAt() >= pages.length - 1;
    lessMark.hidden = !on || main.scrollTop <= 2;
  }

  // A clicker has no scroll: a step's click pages through what is below.
  // The pages are cut once, when the slide is shown, and both directions
  // walk the same list: computed from wherever the screen was, forward and
  // back showed different pages. A page starts where a row, a paragraph or
  // an item begins, never across one; a table's row goes under its header,
  // which sticks on top. The last page starts clean too, with room left
  // below (tail), rather than repeating the rows before it. A unit taller
  // than most of the screen (a long code block) falls back to a stride.
  var UNITS = "tr, li, p, pre, figure, img, blockquote, h2, h3, h4, h5, h6, dt, dd, .callout, [data-mdlive-block]";
  // PAD leaves the top of a page clear for ▴.
  var STUCK = 6, PAD = 28, pages = [0], tail;
  function paginate() {
    pages = [0];
    tail.style.height = "0px";
    var view = main.clientHeight;
    var end = main.scrollHeight - parseFloat(getComputedStyle(main).paddingBottom);
    if (!on || end - view <= 2) return;
    // Rectangles are on the screen's scale, scrollTop on the slide's.
    var box = main.getBoundingClientRect(), k = box.height / main.offsetHeight || 1, s0 = main.scrollTop;
    var units = [], tables = [];
    main.querySelectorAll("table").forEach(function (t) {
      var r = t.getBoundingClientRect();
      if (r.height && t.tHead) tables.push({ top: (r.top - box.top) / k + s0, bottom: (r.bottom - box.top) / k + s0 });
    });
    main.querySelectorAll(UNITS).forEach(function (el) {
      if (el.tagName !== "TR" && el.closest("tr")) return; // the row is the unit
      var r = el.getBoundingClientRect();
      if (!r.height) return; // on another slide
      var top = (r.top - box.top) / k + s0, h = el.tagName === "TR" && el.closest("table").tHead;
      var sticky = !!h && !h.contains(el);
      units.push({ el: el, top: top, bottom: top + r.height / k, sticky: sticky,
        // The header covers the top of the screen, STUCK px above its edge.
        cover: sticky ? h.getBoundingClientRect().height / k - STUCK : PAD });
    });
    for (var y = 0; y + view < end - 2 && pages.length < 100;) {
      var edge = y + view, cut = null;
      units.forEach(function (u) {
        // The innermost cut: a row inside its table, an item inside its list.
        if (u.top < edge && u.bottom > edge + 1 && (!cut || u.top > cut.top)) cut = u;
      });
      var b = cut ? cut.top - cut.cover : edge - PAD;
      // Unless a row goes under its header, the margin above the page must
      // not cut what is there: a unit it cuts starts the page instead, and
      // the last rows of a table with a header (it would show stuck and
      // cut) end above it.
      for (var n = 0; n < 5 && !(cut && cut.sticky); n++) {
        var was = b;
        tables.forEach(function (t) { if (t.top < b && t.bottom > b && t.bottom <= edge) b = t.bottom; });
        units.forEach(function (u) {
          // Flush with it: a margin would cut the one before, and so on up.
          if (!u.sticky && u.top < b - 1 && u.bottom > b + 3 && !(cut && u.el.contains(cut.el))) b = Math.min(b, u.top - 2);
        });
        if (b === was) break;
      }
      if (b < y + view * 0.4) b = y + view - 96;
      pages.push(b);
      y = b;
    }
    var room = pages[pages.length - 1] - (main.scrollHeight - view);
    if (room > 0) tail.style.height = Math.ceil(room) + "px";
  }
  // pageAt is the page on the screen: the last that starts at or above it.
  function pageAt() {
    var i = 0;
    while (i + 1 < pages.length && pages[i + 1] <= main.scrollTop + 2) i++;
    return i;
  }
  function down() { return pageAt() < pages.length - 1; }
  // page goes to the next page, or back to the start of this one when the
  // wheel left it halfway, then to the one before.
  function page(d) {
    var i = pageAt();
    main.scrollTop = d > 0 ? pages[i + 1] : main.scrollTop > pages[i] + 2 ? pages[i] : pages[Math.max(0, i - 1)];
    more();
  }

  // follow brings what the step just revealed into the screen, the first of
  // it before the rest, when the slide runs past it even shrunk.
  // Coming back from the next slide, the slide opens at its end, where it
  // was left: fit and the charts' redraw call follow again after go.
  var toEnd = false;
  function follow() {
    if (toEnd) { main.scrollTop = pages[pages.length - 1]; return; }
    if (step === 0) { main.scrollTop = 0; return; }
    var box = main.getBoundingClientRect(), k = box.height / main.offsetHeight || 1;
    var top = Infinity, bottom = -Infinity, pad = 24 * k;
    main.querySelectorAll('[data-mdlive-step="' + step + '"], [data-mdlive-frag="' + step + '"]').forEach(function (el) {
      var r = el.getBoundingClientRect();
      if (!r.height) return; // on another slide
      top = Math.min(top, r.top);
      bottom = Math.max(bottom, r.bottom);
    });
    if (top === Infinity) return;
    var by = 0;
    if (bottom > box.bottom - pad) by = Math.min(bottom - box.bottom + pad, top - box.top - pad);
    else if (top < box.top + pad) by = top - box.top - pad;
    // Rectangles are on the screen's scale, scrollTop on the slide's.
    if (by) main.scrollTop += by / k;
  }

  // backdrop gives the slide the background its heading asked for, in
  // reveal's syntax: ## Title {background-color="#0b3d91"} or
  // {background-image="photo.jpg" background-opacity="0.5"}.
  function backdrop() {
    var s = on && slides[at], sec = s ? (s.kind === "slide" ? s.body[0] : s.kind === "cover" ? s.show[0] : null) : null;
    var get = function (a) { return sec && sec.getAttribute("data-background-" + a); };
    var color = get("color"), img = get("image"), st = main.style;
    main.classList.toggle("mdlive-bg", !!(color || img));
    st.setProperty("--mdlive-bg-color", color || "");
    st.setProperty("--mdlive-bg-image", img ? 'url("' + img.replace(/"/g, "%22") + '")' : "none");
    st.setProperty("--mdlive-bg-size", get("size") || "cover");
    st.setProperty("--mdlive-bg-position", get("position") || "center");
    st.setProperty("--mdlive-bg-opacity", get("opacity") || "1");
    // On a colour the words take white or near black, whichever reads
    // more: a colour is measured, so the text never sinks into it. On a
    // picture they keep the theme's (the check warns, see check.go).
    var fg = color && !img ? inkOn(color) : "";
    // The brand's art (slides.art) on the title and section slides, bled
    // to the right edge as mdbrand's decks have it; a slide's own picture
    // wins. The words keep the rest: at most 45% of the slide goes to it.
    // In the light theme the slide takes the brand's dark, the ground the
    // art was made to fade into.
    var art = document.getElementById("mdlive-art");
    var withArt = !!(art && s && (s.kind === "first" || s.kind === "cover") && !img);
    main.classList.toggle("mdlive-art", withArt);
    if (withArt) {
      st.setProperty("--mdlive-art", 'url("' + art.getAttribute("data-background-image").replace(/"/g, "%22") + '")');
      st.setProperty("--mdlive-art-w", Math.round(Math.min(H * (+art.getAttribute("data-aspect") || 0.5), W * 0.45)) + "px");
      var g = art.getAttribute("data-ground");
      if (g && !color && !document.body.classList.contains("quarto-dark")) {
        main.classList.add("mdlive-bg");
        st.setProperty("--mdlive-bg-color", g);
        fg = inkOn(g);
      }
    }
    main.classList.toggle("mdlive-bg-ink", !!fg);
    st.setProperty("--mdlive-bg-fg", fg);
    // The count floats over the slide, outside it: on a ground of the
    // slide's own it takes the slide's words' colour, or it sinks.
    if (ui) ui.style.color = fg;
  }
  // inkOn, not ink: ink is the drawing canvas (D), and a var of that name
  // replaced the function once start() ran, so a slide with a
  // background colour threw and the talk stopped on it.
  function inkOn(color) {
    var probe = document.createElement("i");
    probe.style.color = color;
    document.body.appendChild(probe);
    var m = /rgba?\((\d+),\s*(\d+),\s*(\d+)/.exec(getComputedStyle(probe).color);
    probe.remove();
    if (!m) return "";
    var lum = function (c) { c /= 255; return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4); };
    var L = 0.2126 * lum(+m[1]) + 0.7152 * lum(+m[2]) + 0.0722 * lum(+m[3]);
    var white = 1.05 / (L + 0.05), dark = (L + 0.05) / (0.0144 + 0.05); // #1a1a1a's luminance
    return white >= dark ? "#ffffff" : "#1a1a1a";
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
    document.querySelectorAll("[data-mdlive-frag]").forEach(function (el) {
      var k = +el.getAttribute("data-mdlive-frag");
      el.classList.toggle("mdlive-past", k <= step);
      el.classList.toggle("mdlive-now", k === step);
    });
    light();
    if (window.__mdliveSteppers) __mdliveSteppers.present(s.body, step, at === lastAt && step === lastStep + 1);
    lastAt = at; lastStep = step;
    backdrop();
    shrink();
    grow();
    paginate();
    follow();
    more();
    ui.textContent = (at + 1) + " / " + slides.length;
    stepsLeft();
    bar.style.width = (slides.length > 1 ? at / (slides.length - 1) * 100 : 100) + "%";
    tell();
    share();
    paint();
    history.replaceState(null, "", "#slide-" + (at + 1));
    // Charts follow the window's size; a slide's box is not the column's.
    // Redrawn, a chart may change height: fit the text again.
    requestAnimationFrame(function () {
      dispatchEvent(new Event("resize"));
      requestAnimationFrame(function () { if (on) { shrink(); grow(); paginate(); follow(); more(); } toEnd = false; });
    });
  }

  function go(i, k) {
    at = Math.max(0, Math.min(slides.length - 1, i));
    step = k === "last" ? slides[at].steps : Math.max(0, Math.min(slides[at].steps, k || 0));
    toEnd = k === "last";
    main.scrollTop = 0;
    show();
  }
  // stepsLeft marks a slide with clicks still to come beside its number,
  // one dot per part, the shown ones filled (●●○): a visitor who had to
  // click twice with nothing to say so took the slide for broken. Gone on
  // the last part; past MAXDOTS parts, a count.
  var MAXDOTS = 9;
  function stepsLeft() {
    var n = slides[at].steps;
    if (!n || step >= n) return;
    var d = document.createElement("span");
    d.className = "mdlive-present-steps";
    d.setAttribute("aria-hidden", "true");
    d.textContent = n + 1 > MAXDOTS ? (step + 1) + "/" + (n + 1)
      : new Array(step + 2).join("\u25CF") + new Array(n - step + 1).join("\u25CB");
    ui.insertBefore(d, ui.firstChild);
  }
  function next() {
    toEnd = false;
    if (step < slides[at].steps) { step++; show(); }
    else if (down()) page(1);
    else if (at < slides.length - 1) go(at + 1, 0);
  }
  function prev() {
    toEnd = false;
    if (step > 0) { step--; show(); }
    else if (main.scrollTop > 0) page(-1);
    else if (at > 0) go(at - 1, "last");
  }

  function enter(i) {
    if (!slides.length) return;
    on = true;
    document.body.classList.add("mdlive-present");
    fit();
    go(i || 0, 0);
  }
  function exit() {
    if (!on) return;
    on = false;
    turned = false;
    var back = slides[at].body[0];
    document.body.classList.remove("mdlive-present");
    document.querySelectorAll(".mdlive-on, .mdlive-later, .mdlive-past, .mdlive-now").forEach(function (el) { el.classList.remove("mdlive-on", "mdlive-later", "mdlive-past", "mdlive-now"); });
    main.classList.remove("mdlive-cover", "mdlive-first");
    main.style.zoom = main.style.left = main.style.top = main.style.fontSize = "";
    moreMark.hidden = lessMark.hidden = true;
    tail.style.height = "0px";
    pages = [0];
    if (ov) ov.hidden = true;
    light();
    lastAt = lastStep = -1;
    if (window.__mdliveSteppers) __mdliveSteppers.page();
    backdrop();
    setBlank(null);
    setLaser(false);
    setDraw(false);
    grow(); // back to the page's size
    history.replaceState(null, "", location.pathname + location.search);
    if (document.fullscreenElement) { leaving = true; document.exitFullscreen(); }
    if (back) back.scrollIntoView();
    dispatchEvent(new Event("resize"));
    tell();
    share();
  }
  // Slides show in the window; F fills the screen with them and back.
  function toggleFull() {
    if (document.fullscreenElement) { leaving = true; document.exitFullscreen(); }
    else if (document.documentElement.requestFullscreen) {
      document.documentElement.requestFullscreen().then(function () { full = true; }, function () {});
    }
  }

  // The speaker's window: this slide's notes, what comes next, the time.
  // Its own document, written here, talking by postMessage, so it works from
  // disk as from serve, and finds a reloaded page again on its own.
  function openSpeaker() {
    if (!on) enter(0);
    var w = window.open("", "mdlive-speaker", "popup,width=1000,height=680");
    if (!w) return; // blocked
    speaker = w;
    var fresh = false;
    try { fresh = !w.document.getElementById("mdlive-speaker"); } catch (e) { /* the window of an earlier load */ }
    if (fresh) { w.document.open(); w.document.write(speakerPage()); w.document.close(); }
    w.focus();
    tell();
    readJots();
  }
  function share() {
    if (!leading || !window.__mdliveServed) return;
    fetch("_mdlive/follow", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ on: on, slide: at, step: step }) }).then(function (r) {
      if (r.status === 403 || r.status === 404) leading = false; // not ours to lead
    }, function () { /* the server went: serve was stopped */ });
  }
  function tell() {
    if (!speaker || speaker.closed) return;
    var s = slides[at], nx = slides[at + 1], cs = getComputedStyle(document.body);
    speaker.postMessage({ mdlive: "slide", on: on, i: at + 1, n: slides.length, step: step, steps: s.steps, duration: cfg.duration || 0,
      title: s.title, notes: s.notes, next: nx ? nx.title : "", nextText: nx ? nx.text : "",
      jots: s.jots, canJot: !!window.__mdliveServed,
      colors: { bg: cs.backgroundColor, fg: cs.color,
        brand: cs.getPropertyValue("--mdlive-brand").trim(), muted: cs.getPropertyValue("--mdlive-muted").trim() } }, "*");
  }
  function heard(e) {
    var d = e.data;
    if (!d || typeof d !== "object") return;
    // A speaker's window announces itself every second: after serve reloads
    // the page, this is how the new page finds it.
    // Nothing else of that window may be read: from disk, a reload makes it
    // another origin's.
    if (d.mdlive === "hello" && e.source) {
      if (speaker !== e.source) { speaker = e.source; tell(); readJots(); }
    } else if (d.mdlive === "jot" && e.source === speaker && typeof d.text === "string") {
      jot(d.text);
    } else if (d.mdlive === "key" && e.source === speaker && typeof d.key === "string") {
      if (d.key !== "f" && d.key !== "F" && d.key !== "s" && d.key !== "S") act(d.key);
    }
  }
  // bareTitle is a slide's title as its source writes it: without the
  // number Quarto puts before a numbered section's, so that mdlive notes
  // finds the slide in the source by it.
  function bareTitle(s) {
    var el = s.kind === "cover" ? s.show[0] : s.kind === "slide" ? s.body[0] : null;
    var h = el && el.querySelector("h1, h2");
    if (!h) return s.title;
    var c = h.cloneNode(true);
    c.querySelectorAll(".header-section-number, .anchorjs-link").forEach(function (x) { x.remove(); });
    return c.textContent.trim();
  }
  // jot keeps a note the speaker wrote on this slide: serve writes it beside
  // the source (see talknotes), never into it, so the room's screen does
  // not reload. From disk there is nowhere to write it.
  function jot(text) {
    text = text.trim();
    if (!text) return;
    var s = slides[at], i = at;
    function answer(ok) { if (speaker && !speaker.closed) speaker.postMessage({ mdlive: "jotted", ok: ok, text: text }, "*"); }
    if (!window.__mdliveServed) { answer(false); return; }
    fetch("_mdlive/notes", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ slide: i + 1, title: bareTitle(s), step: step, text: text }) }).then(function (r) {
      if (!r.ok) { answer(false); return; }
      s.jots.push(text);
      answer(true);
      if (at === i) tell();
    }, function () { answer(false); });
  }
  // readJots puts the notes kept in this talk back on their slides, after
  // serve reloaded the page: by number, or by title if the slides moved.
  function readJots() {
    if (jotsRead || !window.__mdliveServed) return;
    jotsRead = true;
    fetch("_mdlive/notes").then(function (r) { return r.status === 200 ? r.json() : []; }).then(function (list) {
      list.forEach(function (n) {
        var i = n.slide - 1;
        if (!slides[i] || bareTitle(slides[i]) !== n.title) {
          i = -1;
          slides.forEach(function (s, k) { if (i < 0 && bareTitle(s) === n.title) i = k; });
        }
        if (i >= 0) slides[i].jots.push(n.text);
      });
      tell();
    }, function () { jotsRead = false; });
  }
  function speakerPage() {
    var W = JSON.stringify(cfg.words);
    return '<!doctype html><html lang="' + (document.documentElement.lang || "en") + '"><head><meta charset="utf-8">' +
      '<title>' + cfg.words.speaker + ' · ' + document.title.replace(/</g, "&lt;") + '</title><style>' +
      ':root{--bg:#16181b;--fg:#e8e8e8;--muted:#9aa0a6;--brand:#6ea8fe}' +
      '*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--fg);font:20px/1.45 system-ui,sans-serif;height:100vh;display:grid;grid-template-rows:auto 1fr auto}' +
      'header{display:flex;gap:1.5rem;align-items:baseline;padding:.8rem 1.4rem;border-bottom:1px solid var(--muted)}' +
      '#count{font-size:1.6rem;font-weight:600;color:var(--brand)}#step{color:var(--muted)}' +
      '#timer{margin-left:auto;font-size:1.6rem;font-variant-numeric:tabular-nums}#clock{color:var(--muted);font-variant-numeric:tabular-nums}' +
      '#pace{font-variant-numeric:tabular-nums;color:var(--muted)}#pace.behind,#timer.over{color:#e5534b}#pace.ahead{color:#57ab5a}' +
      'button{font:inherit;font-size:.8rem;color:var(--fg);background:none;border:1px solid var(--muted);border-radius:.3rem;padding:.15rem .6rem;cursor:pointer}' +
      'main{padding:1rem 1.4rem;overflow:auto}h1{font-size:1.2rem;color:var(--muted);font-weight:500;margin:0 0 .6rem}' +
      '#notes{font-size:1.5rem}#notes p{margin:0 0 .7em}#notes.none{color:var(--muted);font-style:italic;font-size:1.1rem}' +
      'footer{padding:.8rem 1.4rem;border-top:1px solid var(--muted);color:var(--muted)}#next b{color:var(--fg)}' +
      '#jots{margin:1rem 0 0;padding:.6rem 0 0 1.2rem;border-top:1px dashed var(--muted);font-size:1.1rem}#jots:empty{display:none}#jots li{margin:.2em 0}' +
      '#jotbox{display:flex;gap:.6rem;align-items:flex-start;margin-top:.8rem}#jot{flex:1;font:inherit;font-size:1.05rem;color:var(--fg);background:transparent;' +
      'border:1px solid var(--muted);border-radius:.3rem;padding:.35rem .5rem;resize:vertical;min-height:2.4em}#jot:focus{outline:2px solid var(--brand);border-color:var(--brand)}' +
      '#jotsay{color:var(--muted);font-size:.85rem;min-width:9rem}#jotsay.bad{color:#e5534b}' +
      '</style></head><body id="mdlive-speaker"><header><span id="count">–</span><span id="step"></span>' +
      '<span id="timer">0:00</span><span id="pace"></span><button id="reset" type="button"></button><span id="clock"></span></header>' +
      '<main><h1 id="title"></h1><div id="notes"></div><ul id="jots"></ul>' +
      '<div id="jotbox"><textarea id="jot" rows="2"></textarea><span id="jotsay"></span></div></main><footer id="next"></footer><script>(' + speakerScript + ')(' + W + ');<\/script></body></html>';
  }
  // Runs in the speaker's window, not here: it shares nothing but messages.
  function speakerScript(W) {
    var t0 = null, last = null, $ = function (id) { return document.getElementById(id); };
    var esc = function (s) { return String(s).replace(/[&<>]/g, function (c) { return { "&": "&amp;", "<": "&lt;", ">": "&gt;" }[c]; }); };
    $("reset").textContent = W.reset;
    $("reset").onclick = function () { t0 = Date.now(); tick(); };
    function tick() {
      var now = new Date();
      $("clock").textContent = now.toLocaleTimeString(document.documentElement.lang, { hour: "2-digit", minute: "2-digit" });
      var s = t0 ? Math.floor((Date.now() - t0) / 1000) : 0;
      $("timer").textContent = clock(s);
      pace(s);
    }
    function clock(s) {
      s = Math.round(Math.abs(s));
      var h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60, ss = s % 60;
      return (h ? h + ":" + (m < 10 ? "0" : "") : "") + m + ":" + (ss < 10 ? "0" : "") + ss;
    }
    // With a duration, the time this slide should start at is its share of
    // the talk: behind or ahead of it shows, within half a minute is on time.
    function pace(s) {
      var p = $("pace"), d = last;
      if (!d || !d.on || !d.duration) { p.textContent = ""; $("timer").className = ""; return; }
      var total = d.duration * 60, due = total * (d.i - 1) / d.n, late = s - due;
      $("timer").className = s > total ? "over" : "";
      p.className = late > 30 ? "behind" : late < -30 ? "ahead" : "";
      p.textContent = W.target + " " + clock(total) + " · " +
        (late > 30 ? W.behind + " " + clock(late) : late < -30 ? W.ahead + " " + clock(late) : W.onTime);
    }
    addEventListener("message", function (e) {
      var d = e.data;
      if (d && d.mdlive === "jotted" && e.source === opener) {
        $("jotsay").className = d.ok ? "" : "bad";
        $("jotsay").textContent = d.ok ? W.jotted : W.jotFail;
        if (!d.ok && !$("jot").value) $("jot").value = d.text; // not lost: try again
        return;
      }
      if (!d || d.mdlive !== "slide" || e.source !== opener) return;
      if (!last || last.i !== d.i) $("jotsay").textContent = ""; // "kept" was the last slide's
      last = d;
      var r = document.documentElement.style;
      ["bg", "fg", "muted", "brand"].forEach(function (k) { if (d.colors[k]) r.setProperty("--" + k, d.colors[k]); });
      if (!d.on) {
        $("count").textContent = "–"; $("step").textContent = ""; $("title").textContent = "";
        $("notes").className = "none"; $("notes").textContent = W.closed; $("next").textContent = "";
        return;
      }
      if (!t0) t0 = Date.now();
      $("count").textContent = d.i + " / " + d.n;
      $("step").textContent = d.steps ? W.step + " " + d.step + "/" + d.steps : "";
      $("title").textContent = d.title;
      if (d.notes) { $("notes").className = ""; $("notes").innerHTML = d.notes; }
      else { $("notes").className = "none"; $("notes").textContent = W.none; }
      $("jots").innerHTML = (d.jots || []).map(function (t) { return "<li>" + esc(t) + "</li>"; }).join("");
      $("jot").disabled = !d.canJot;
      $("jot").placeholder = d.canJot ? W.jot : W.jotOff;
      $("next").innerHTML = d.next || d.nextText ? W.next + ": <b>" + esc(d.next) + "</b> " + esc(d.nextText) : W.last;
      tick();
    });
    // The note box takes the keys while it has the focus: an F typed in a
    // note must not fill the screen. Enter keeps the note and, like Esc,
    // gives the keys back to the slides; Shift+Enter is a new line.
    $("jot").addEventListener("keydown", function (e) {
      e.stopPropagation();
      if (e.key === "Escape") { e.preventDefault(); $("jot").blur(); return; }
      if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
        e.preventDefault();
        var t = $("jot").value.trim();
        if (!t || !opener || opener.closed) return;
        $("jot").value = "";
        $("jot").blur();
        $("jotsay").className = ""; $("jotsay").textContent = "…";
        opener.postMessage({ mdlive: "jot", text: t }, "*");
      }
    });
    addEventListener("keydown", function (e) {
      if (e.ctrlKey || e.metaKey || e.altKey || !opener || opener.closed) return;
      if ((e.key === "a" || e.key === "A") && !$("jot").disabled) { e.preventDefault(); $("jot").focus(); return; }
      e.preventDefault();
      opener.postMessage({ mdlive: "key", key: e.key }, "*");
    });
    function hello() { if (opener && !opener.closed) opener.postMessage({ mdlive: "hello" }, "*"); }
    hello();
    setInterval(hello, 1000);
    setInterval(tick, 1000);
    tick();
  }

  function typing(e) {
    var t = e.target;
    return t && (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName));
  }
  // B (or .) pauses the slides on a neon scene in the brand's colours
  // (pause.js), W (or ,) blacks the screen: the room looks at the speaker.
  // A clicker's "blank" button sends one of them.
  function setBlank(c) {
    blank = c;
    veil.hidden = !c;
    if (window.__mdlivePause) __mdlivePause.stop();
    if (c === "scene" && window.__mdlivePause && cfg.pause) __mdlivePause.start(veil, cfg.pause);
    else if (c) veil.style.background = c === "scene" ? "#000" : c;
  }
  // D draws on the slide with a mouse, a pen or a finger; C wipes the
  // slide. Strokes belong to their slide and are kept in its own
  // coordinates, so they stay put on a resize and come back with it.
  function setDraw(v) {
    drawing = v;
    if (v) setLaser(false);
    document.body.classList.toggle("mdlive-drawing", v);
    paint();
  }
  function toSlide(e) {
    var r = main.getBoundingClientRect();
    return { x: (e.clientX - r.left) / r.width, y: (e.clientY - r.top) / r.height };
  }
  function paint() {
    var dpr = devicePixelRatio || 1, c = ink.getContext("2d");
    if (ink.width !== innerWidth * dpr || ink.height !== innerHeight * dpr) {
      ink.width = innerWidth * dpr;
      ink.height = innerHeight * dpr;
    }
    c.setTransform(dpr, 0, 0, dpr, 0, 0);
    c.clearRect(0, 0, innerWidth, innerHeight);
    if (!on) return;
    var r = main.getBoundingClientRect();
    c.lineCap = c.lineJoin = "round";
    c.strokeStyle = getComputedStyle(document.body).getPropertyValue("--mdlive-brand").trim() || "#e5534b";
    c.lineWidth = Math.max(2, 4 * r.width / W);
    (strokes[at] || []).forEach(function (line) {
      c.beginPath();
      line.forEach(function (p, i) {
        var x = r.left + p.x * r.width, y = r.top + p.y * r.height;
        if (i) c.lineTo(x, y); else c.moveTo(x, y);
      });
      if (line.length === 1) c.lineTo(r.left + line[0].x * r.width + 0.1, r.top + line[0].y * r.height);
      c.stroke();
    });
  }

  // L turns the pointer into a dot the back of the room can see.
  function setLaser(v) {
    laser = v;
    if (v && drawing) setDraw(false);
    document.body.classList.toggle("mdlive-laser", v);
    if (!v) { dot.hidden = true; trace = []; }
    trail.hidden = !v;
  }
  // The dot leaves a trail that fades in TRAIL ms: the eye follows a stroke
  // across a projected slide better than a point that jumps.
  var TRAIL = 350;
  function drawTrail() {
    var now = performance.now(), dpr = devicePixelRatio || 1;
    trace = trace.filter(function (p) { return now - p.t < TRAIL; });
    if (trail.width !== innerWidth * dpr || trail.height !== innerHeight * dpr) {
      trail.width = innerWidth * dpr;
      trail.height = innerHeight * dpr;
    }
    var c = trail.getContext("2d");
    c.setTransform(dpr, 0, 0, dpr, 0, 0);
    c.clearRect(0, 0, innerWidth, innerHeight);
    c.lineCap = "round";
    for (var i = 1; i < trace.length; i++) {
      var a = 1 - (now - trace[i].t) / TRAIL;
      c.strokeStyle = "rgba(255, 42, 42, " + (a * 0.8) + ")";
      c.lineWidth = 2 + a * 12;
      c.beginPath();
      c.moveTo(trace[i - 1].x, trace[i - 1].y);
      c.lineTo(trace[i].x, trace[i].y);
      c.stroke();
    }
    tracing = trace.length > 0;
    if (tracing) requestAnimationFrame(drawTrail);
  }
  // Digits then Enter go to that slide, as in a question on slide 12.
  function digit(k) {
    var now = Date.now();
    if (now - typedAt > 2000) typed = "";
    typed = (typed + k).slice(-3);
    typedAt = now;
    jump.textContent = "→ " + typed;
    jump.hidden = false;
    clearTimeout(digit.t);
    digit.t = setTimeout(function () { typed = ""; jump.hidden = true; }, 2000);
  }

  // O shows every slide as a card: arrows pick one, Enter or a click goes.
  function overview(show) {
    if (!ov) {
      ov = document.createElement("div");
      ov.className = "mdlive-present-overview";
      ov.setAttribute("role", "dialog");
      ov.setAttribute("aria-label", cfg.words.overview);
      slides.forEach(function (s, i) {
        var c = document.createElement("button");
        c.type = "button";
        c.className = "mdlive-ov-card mdlive-ov-" + s.kind;
        var n = document.createElement("span");
        n.className = "mdlive-ov-n";
        n.textContent = i + 1;
        var t = document.createElement("span");
        t.className = "mdlive-ov-t";
        t.textContent = s.title;
        c.appendChild(n);
        c.appendChild(t);
        c.addEventListener("click", function () { overview(false); go(i, 0); });
        ov.appendChild(c);
      });
      document.body.appendChild(ov);
    }
    ov.hidden = !show;
    if (show) { ovAt = at; pick(0); }
  }
  function pick(d) {
    var cards = ov.children;
    ovAt = Math.max(0, Math.min(cards.length - 1, ovAt + d));
    [].forEach.call(cards, function (c, i) { c.classList.toggle("mdlive-ov-at", i === ovAt); });
    cards[ovAt].scrollIntoView({ block: "nearest" });
  }
  // Cards per row, as the grid laid them out.
  function perRow() {
    var cards = ov.children, top = cards[0].offsetTop, n = 0;
    while (n < cards.length && cards[n].offsetTop === top) n++;
    return Math.max(1, n);
  }
  function overviewKey(k) {
    switch (k) {
      case "ArrowRight": pick(1); break;
      case "ArrowLeft": pick(-1); break;
      case "ArrowDown": pick(perRow()); break;
      case "ArrowUp": pick(-perRow()); break;
      case "Home": pick(-ovAt); break;
      case "End": pick(slides.length); break;
      case "Enter": case " ": overview(false); go(ovAt, 0); break;
      case "Escape": case "o": case "O": overview(false); break;
    }
    return true;
  }

  // ? lists the keys; any key closes it.
  function toggleHelp(show) {
    if (!help) {
      help = document.createElement("div");
      help.className = "mdlive-present-help";
      help.setAttribute("role", "dialog");
      help.setAttribute("aria-label", cfg.words.helpTitle);
      var box = document.createElement("div"), h = document.createElement("h2"), dl = document.createElement("dl");
      h.textContent = cfg.words.helpTitle;
      cfg.words.help.forEach(function (row) {
        var dt = document.createElement("dt"), dd = document.createElement("dd");
        row[0].split(" ").forEach(function (k) {
          var kb = document.createElement("kbd");
          kb.textContent = k;
          dt.appendChild(kb);
        });
        dd.textContent = row[1];
        dl.appendChild(dt);
        dl.appendChild(dd);
      });
      box.appendChild(h);
      box.appendChild(dl);
      help.appendChild(box);
      help.addEventListener("click", function () { toggleHelp(false); });
      document.body.appendChild(help);
    }
    help.hidden = !show;
  }

  // act does what a key says, pressed here or in the speaker's window.
  function act(k) {
    if (help && !help.hidden) { toggleHelp(false); return true; }
    if (k === "?") { toggleHelp(true); return true; }
    if (on && ov && !ov.hidden) return overviewKey(k);
    if (!on) {
      if (k === "p" || k === "P") { enter(0); return true; }
      if (k === "s" || k === "S") { openSpeaker(); return true; }
      return false;
    }
    if (blank) {
      // Any key brings the slide back; the blanking keys toggle.
      if (/^[bBwW.,]$/.test(k) && (blank === "scene") === /^[bB.]$/.test(k)) { setBlank(null); return true; }
      if (!/^[bBwW.,]$/.test(k)) { setBlank(null); return true; }
    }
    if (/^[0-9]$/.test(k)) { digit(k); return true; }
    if (k === "Enter" && typed) {
      var n = +typed;
      typed = ""; jump.hidden = true;
      if (n >= 1) go(n - 1, 0);
      return true;
    }
    switch (k) {
      case "b": case "B": case ".": setBlank("scene"); return true;
      case "w": case "W": case ",": setBlank("#000"); return true;
      case "l": case "L": setLaser(!laser); return true;
      case "o": case "O": overview(true); return true;
      case "d": case "D": setDraw(!drawing); return true;
      case "c": case "C": delete strokes[at]; paint(); return true;
      case "ArrowRight": case "ArrowDown": case "PageDown": case " ": case "Enter": case "n":
        next(); return true;
      case "ArrowLeft": case "ArrowUp": case "PageUp": case "Backspace":
        prev(); return true;
      case "Home": go(0, 0); return true;
      case "End": go(slides.length - 1, 0); return true;
      case "Escape": exit(); return true;
      case "f": case "F": toggleFull(); return true;
      case "s": case "S": openSpeaker(); return true;
      case "t": case "T":
        var sw = document.querySelector(".quarto-color-scheme-toggle");
        if (!sw) return false;
        sw.click();
        setTimeout(function () { backdrop(); tell(); }, 50); // the art's ground and the speaker's window follow the theme
        return true;
    }
    return false;
  }
  function key(e) {
    if (e.ctrlKey || e.metaKey || e.altKey || typing(e)) return;
    if (act(e.key)) e.preventDefault();
  }

  // A finger swiped across the slide is a click: left goes on, right back.
  // Up and down stay the browser's, to scroll a long slide; and whatever
  // already takes a drag keeps it — a scene turns, a chart brushes, a wide
  // table or a listing scrolls sideways.
  function swipe() {
    var t0 = null;
    function takesDrag(el) {
      for (; el && el !== document.body; el = el.parentElement) {
        if (el.matches(".mdlive-plot, .vega-embed, input, select, textarea, button, a")) return true;
        if (el.scrollWidth > el.clientWidth + 1 && /auto|scroll/.test(getComputedStyle(el).overflowX)) return true;
      }
      return false;
    }
    addEventListener("touchstart", function (e) {
      t0 = null;
      if (!on || drawing || e.touches.length !== 1 || (ov && !ov.hidden) || takesDrag(e.target)) return;
      t0 = { x: e.touches[0].clientX, y: e.touches[0].clientY, t: Date.now() };
    }, { passive: true });
    addEventListener("touchend", function (e) {
      // Turned on its side, a phone shows the slides in the window; full
      // screen asks for a touch, so the first one on the slides fills it.
      if (on && turned && !document.fullscreenElement && document.documentElement.requestFullscreen) {
        document.documentElement.requestFullscreen().then(function () { full = true; }, function () {});
      }
      if (!t0 || !on) return;
      var dx = e.changedTouches[0].clientX - t0.x, dy = e.changedTouches[0].clientY - t0.y, dt = Date.now() - t0.t;
      t0 = null;
      if (dt > 800 || Math.abs(dx) < 60 || Math.abs(dx) < 2 * Math.abs(dy)) return;
      if (blank) { setBlank(null); return; }
      if (dx < 0) next(); else prev();
    }, { passive: true });
  }

  // sideways: a phone or tablet turned on its side presents a talk, from
  // the slide being read; turned upright again, back to the page. Only a
  // talk (style: slides): a report turned to read a wide table stays a page.
  function sideways() {
    if (!cfg.deck || !window.matchMedia) return;
    var side = matchMedia("(orientation: landscape) and (pointer: coarse)");
    function change() {
      if (side.matches && !on) { enter(reading()); turned = true; }
      else if (!side.matches && on && turned) exit();
    }
    if (side.addEventListener) side.addEventListener("change", change); else side.addListener(change);
    // Opened already on its side, and not on a slide by its address.
    if (side.matches && !/^#slide-\d+$/.test(location.hash)) {
      (document.fonts ? document.fonts.ready : Promise.resolve()).then(function () {
        requestAnimationFrame(function () { if (!on) change(); });
      });
    }
  }
  // reading is the slide whose start is the last above a third of the
  // window: the one the reader is on.
  function reading() {
    var k = 0;
    slides.forEach(function (s, i) {
      var el = s.kind === "cover" ? s.show[0] : s.body[0];
      if (el && el.getBoundingClientRect().top <= innerHeight / 3) k = i;
    });
    return k;
  }

  function start() {
    collect();
    if (!slides.length) return;
    ui = document.createElement("div");
    ui.className = "mdlive-present-count";
    ui.setAttribute("aria-live", "polite");
    document.body.appendChild(ui);
    moreMark = document.createElement("div");
    moreMark.className = "mdlive-present-more";
    moreMark.textContent = "▾";
    moreMark.hidden = true;
    moreMark.setAttribute("aria-hidden", "true");
    document.body.appendChild(moreMark);
    lessMark = document.createElement("div");
    lessMark.className = "mdlive-present-more mdlive-present-less";
    lessMark.textContent = "▴";
    lessMark.hidden = true;
    lessMark.setAttribute("aria-hidden", "true");
    document.body.appendChild(lessMark);
    tail = document.createElement("div");
    tail.className = "mdlive-present-tail";
    tail.setAttribute("aria-hidden", "true");
    main.appendChild(tail);
    main.addEventListener("scroll", function () { if (on) more(); });
    bar = document.createElement("div");
    bar.className = "mdlive-present-bar";
    veil = document.createElement("div");
    veil.className = "mdlive-present-veil";
    veil.hidden = true;
    dot = document.createElement("div");
    dot.className = "mdlive-present-laser";
    dot.hidden = true;
    trail = document.createElement("canvas");
    trail.className = "mdlive-present-trail";
    trail.hidden = true;
    ink = document.createElement("canvas");
    ink.className = "mdlive-present-ink";
    ink.setAttribute("aria-hidden", "true");
    document.body.appendChild(ink);
    ink.addEventListener("pointerdown", function (e) {
      if (!drawing) return;
      e.preventDefault();
      try { ink.setPointerCapture(e.pointerId); } catch (x) { /* a pointer already gone */ }
      pen = [toSlide(e)];
      (strokes[at] = strokes[at] || []).push(pen);
      paint();
    });
    ink.addEventListener("pointermove", function (e) {
      if (!pen) return;
      pen.push(toSlide(e));
      paint();
    });
    ["pointerup", "pointercancel"].forEach(function (t) { ink.addEventListener(t, function () { pen = null; }); });
    jump = document.createElement("div");
    jump.className = "mdlive-present-jump";
    jump.hidden = true;
    [bar, veil, trail, dot, jump].forEach(function (el) { el.setAttribute("aria-hidden", "true"); document.body.appendChild(el); });
    addEventListener("mousemove", function (e) {
      if (!laser) return;
      dot.hidden = false;
      dot.style.left = e.clientX + "px";
      dot.style.top = e.clientY + "px";
      trace.push({ x: e.clientX, y: e.clientY, t: performance.now() });
      if (!tracing) { tracing = true; requestAnimationFrame(drawTrail); }
    });
    button = document.createElement("button");
    button.type = "button";
    button.className = "mdlive-present-button";
    button.textContent = "▶ " + cfg.words.present;
    button.title = cfg.words.key;
    button.addEventListener("click", function () { enter(0); });
    document.body.appendChild(button);
    // A tablet has no Esc: the way back to the page, shown to touch only.
    var close = document.createElement("button");
    close.type = "button";
    close.className = "mdlive-present-close";
    close.textContent = "\u2715";
    close.setAttribute("aria-label", cfg.words.close);
    close.addEventListener("click", function () { exit(); });
    document.body.appendChild(close);
    swipe();
    sideways();
    addEventListener("keydown", key);
    addEventListener("resize", function () { if (on) { fit(); paint(); } });
    addEventListener("message", heard);
    document.addEventListener("fullscreenchange", function () {
      if (document.fullscreenElement) return;
      // Esc in full screen leaves it before the page sees the key: it means
      // leave the slides too. F, or leaving them, only leaves full screen.
      if (full && !leaving) exit();
      full = leaving = false;
    });
    if (follower) {
      addEventListener("mdlive-follow", function (e) {
        var d = e.detail;
        if (!d || !d.on || typeof d.slide !== "number") return;
        if (!on) enter(d.slide);
        go(d.slide, d.step);
      });
    }
    var m = /^#slide-(\d+)$/.exec(location.hash);
    if (follower && !m) m = [null, "1"]; // a follower opens on the slides
    // serve reloads on every save: stay on the slide. After the faces load,
    // when the blocks draw, so they draw once at the page's width first.
    if (m) (document.fonts ? document.fonts.ready : Promise.resolve()).then(function () {
      requestAnimationFrame(function () { if (!on) enter(+m[1] - 1); });
    });
  }
  // For the browser check: the slides, shown one by one with every step.
  window.__mdlivePresent = {
    deck: cfg.deck,
    count: function () { return slides.length; },
    title: function (i) { return slides[i] && slides[i].title; },
    // The steps of slide i that reveal nothing: a click that does nothing
    // reads as a broken page (two pauses once showed all on the first click
    // and left the second empty).
    empty: function (i) {
      var s = slides[i], got = {}, out = [];
      if (!s) return out;
      s.body.forEach(function (b) {
        [b].concat([].slice.call(b.querySelectorAll("[data-mdlive-step], [data-mdlive-frag], .mdlive-lines, [data-mdlive-steps]"))).forEach(function (el) {
          if (el.hasAttribute("data-mdlive-step")) got[el.getAttribute("data-mdlive-step")] = true;
          if (el.hasAttribute("data-mdlive-frag")) got[el.getAttribute("data-mdlive-frag")] = true;
          (el.mdliveAt || []).forEach(function (k) { got[k] = true; });
        });
      });
      for (var k = 1; k <= s.steps; k++) if (!got[k]) out.push(k);
      return out;
    },
    show: function (i) { if (!on) enter(i); go(i, "last"); return true; },
    // For the video: slide i at step k, as the k-th click leaves it.
    steps: function (i) { return slides[i] ? slides[i].steps : 0; },
    step: function (i, k) { if (!on) enter(i); go(i, k); return true; },
    // For a video's subtitles: a slide's notes as text, a paragraph a line.
    notes: function (i) {
      var d = document.createElement("div");
      d.innerHTML = slides[i] ? slides[i].notes : "";
      var ps = Array.prototype.map.call(d.querySelectorAll("p, li"), function (e) { return e.textContent.trim(); }).filter(Boolean);
      return ps.length ? ps.join("\n") : d.textContent.trim();
    },
    // The slide shown, its text fitted again after its charts drew.
    fit: function () {
      shrink();
      var f = { size: slides[at].size, of: SIZE, floor: FLOOR,
        down: Math.round(main.scrollHeight - main.clientHeight),
        right: Math.round(main.scrollWidth - main.clientWidth) };
      paginate(); // after measuring: its tail is ours, not the slide's
      f.pages = pages.length;
      return f;
    },
    exit: function () { exit(); return true; },
    // cuts walks the pages of the slide shown and measures what paginate
    // promises: no line, row or item cut at the top of a page, and no row
    // half under its table's stuck header. A unit taller than most of the
    // screen pages by stride and is left out. Each cut: its page and text.
    cuts: function () {
      var out = [], s0 = main.scrollTop, view = main.clientHeight;
      for (var j = 1; j < pages.length; j++) {
        main.scrollTop = pages[j];
        var box = main.getBoundingClientRect(), k = box.height / main.offsetHeight || 1;
        main.querySelectorAll(UNITS).forEach(function (el) {
          if (el.tagName !== "TR" && el.closest("tr")) return;
          var r = el.getBoundingClientRect();
          if (!r.height || r.height / k > view * 0.6) return;
          // Inside a figure taller than the screen, a cut is the only way
          // to show it; a label inside a drawing is not a line of text.
          var whole = el.parentElement && el.parentElement.closest("figure, [data-mdlive-block]");
          if (whole && whole.getBoundingClientRect().height / k > view * 0.6) return;
          if (el.closest("svg")) return;
          // Only the innermost: a list cut between its items is right.
          if (el.querySelector(UNITS.replace(/, /g, ",").split(",").filter(function (u) { return u !== "img"; }).join(","))) return;
          var line = box.top, h = el.tagName === "TR" && el.closest("table").tHead;
          if (h && !h.contains(el)) {
            // The cells stick, not the thead: its own box stays where it was.
            var hr = (h.querySelector("th, td") || h).getBoundingClientRect();
            if (hr.bottom > box.top && hr.top < box.bottom) line = Math.max(line, hr.bottom);
          }
          if (r.top < line - 1 && r.bottom > line + 3) out.push({ page: j + 1, text: (el.textContent || el.tagName).trim().replace(/\s+/g, " ").slice(0, 50) });
        });
      }
      main.scrollTop = s0;
      return out;
    },
    // For the slides' PDF: the j-th page of the slide shown, without the
    // marks and counters that only make sense on a live screen.
    page: function (j) {
      document.body.classList.add("mdlive-capture");
      main.scrollTop = pages[Math.max(0, Math.min(pages.length - 1, j))];
      more();
      return true;
    }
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
.mdlive-present-close { display: none; }
@media (pointer: coarse) {
  body.mdlive-present .mdlive-present-close {
    display: block; position: fixed; top: .6rem; right: .6rem; z-index: 1003;
    width: 2.6rem; height: 2.6rem; font: inherit; font-size: 1.1rem; cursor: pointer;
    color: var(--mdlive-brand); background: var(--bs-body-bg);
    border: 1px solid var(--mdlive-brand-rule); border-radius: 50%;
  }
}
body.mdlive-capture .mdlive-present-close { display: none !important; }
.mdlive-present-count { display: none; }

body.mdlive-present { overflow: hidden; }
/* The slide covers the screen with its own ground; only what floats over it
   goes. Not every child of body: Plotly measures its labels in an svg it
   hangs there, and hidden, it measured nothing and dropped them. */
body.mdlive-present #quarto-content > :not(main),
body.mdlive-present #quarto-back-to-top,
body.mdlive-present .quarto-color-scheme-toggle-container,
body.mdlive-present .mdlive-present-button { display: none !important; }
body.mdlive-present main {
  position: fixed; z-index: 1000; margin: 0; box-sizing: border-box;
  width: 1280px; height: 720px; max-width: none; padding: 48px 80px;
  overflow-y: auto; overflow-x: hidden; background: var(--bs-body-bg);
  font-size: 26px; line-height: 1.4;
  /* No scroll bar on a projected slide: ▾ says there is more. */
  scrollbar-width: none;
}
body.mdlive-present main::-webkit-scrollbar { display: none; }
body.mdlive-present main [data-mdlive-part]:not(.mdlive-on) { display: none !important; }
body.mdlive-present main .mdlive-later { visibility: hidden; }
/* Headings in px: a slide's text shrinks to fit, its title stays the size
   of every other slide's. */
body.mdlive-present main h2 { font-size: 44px; margin: 0 0 18px; }
body.mdlive-present main h1 { font-size: 62px; }
/* A section's cover and the title slide sit in the middle of the screen;
   safe: one taller than the screen starts at its top, not above it, where
   no scroll reaches. */
body.mdlive-present main.mdlive-cover, body.mdlive-present main.mdlive-first {
  display: flex; flex-direction: column; justify-content: safe center;
}
.mdlive-present-more { display: none; }
.mdlive-present-tail { display: none; }
body.mdlive-capture .mdlive-present-more, body.mdlive-capture .mdlive-present-count,
body.mdlive-capture .mdlive-present-bar, body.mdlive-capture .mdlive-present-button { display: none !important; }
body.mdlive-present .mdlive-present-tail { display: block; }
/* A slide's own background (backdrop in the script). */
body.mdlive-present main.mdlive-bg { background: var(--mdlive-bg-color, var(--bs-body-bg)); }
body.mdlive-present main.mdlive-bg::before {
  content: ""; position: absolute; inset: 0; z-index: -1; pointer-events: none;
  background-image: var(--mdlive-bg-image); background-size: var(--mdlive-bg-size);
  background-position: var(--mdlive-bg-position); background-repeat: no-repeat;
  opacity: var(--mdlive-bg-opacity);
}
body.mdlive-present main.mdlive-bg-ink, body.mdlive-present main.mdlive-bg-ink :is(h1, h2, h3, h4, .title, .subtitle, p, li, a, td, th, figcaption, span) {
  color: var(--mdlive-bg-fg) !important;
}
body.mdlive-present main.mdlive-bg-ink :is(h1, h2) { border-color: var(--mdlive-bg-fg) !important; }
/* The brand's art on the title and section slides (backdrop in the script). */
body.mdlive-present main.mdlive-art { padding-right: calc(var(--mdlive-art-w) + 40px); }
body.mdlive-present main.mdlive-art::after {
  content: ""; position: absolute; top: 0; right: 0; height: 720px; width: var(--mdlive-art-w);
  z-index: -1; pointer-events: none;
  background: var(--mdlive-art) right center / cover no-repeat;
}
/* reveal's fragments, on a slide only: the page shows every one plainly. */
:root { --mdlive-hl-red: #c62828; --mdlive-hl-green: #1b7f3b; --mdlive-hl-blue: #0b5cad; }
body.quarto-dark { --mdlive-hl-red: #ff7b72; --mdlive-hl-green: #7ee787; --mdlive-hl-blue: #79c0ff; }
body.mdlive-present .fragment { transition: opacity .3s, color .3s, transform .3s; }
body.mdlive-present .fragment.mdlive-appear:not(.mdlive-past) { opacity: 0; visibility: hidden; }
body.mdlive-present .fragment.fade-up.mdlive-appear:not(.mdlive-past) { transform: translateY(20px); }
body.mdlive-present .fragment.fade-out.mdlive-past { opacity: 0; }
body.mdlive-present .fragment.semi-fade-out.mdlive-past { opacity: .4; }
body.mdlive-present .fragment.strike.mdlive-past { text-decoration: line-through; }
body.mdlive-present .fragment.grow.mdlive-past { transform: scale(1.15); }
body.mdlive-present .fragment.shrink.mdlive-past { transform: scale(.85); }
body.mdlive-present .fragment.grow, body.mdlive-present .fragment.shrink { display: inline-block; }
body.mdlive-present .fragment.highlight.mdlive-past, body.mdlive-present .fragment.highlight-current.mdlive-now { color: var(--mdlive-brand); }
body.mdlive-present .fragment.highlight-red.mdlive-past, body.mdlive-present .fragment.highlight-current-red.mdlive-now { color: var(--mdlive-hl-red); }
body.mdlive-present .fragment.highlight-green.mdlive-past, body.mdlive-present .fragment.highlight-current-green.mdlive-now { color: var(--mdlive-hl-green); }
body.mdlive-present .fragment.highlight-blue.mdlive-past, body.mdlive-present .fragment.highlight-current-blue.mdlive-now { color: var(--mdlive-hl-blue); }
/* Lines a step does not light fade back; the lit ones read as before. */
body.mdlive-present .mdlive-lines pre code > span { transition: opacity .2s; }
body.mdlive-present .mdlive-lines pre code > span.mdlive-dim { opacity: .3; }
/* The brand's logo opens the title slide at a projector's size. */
body.mdlive-present main.mdlive-first .mdlive-logo { margin: 0 0 40px; }
body.mdlive-present main.mdlive-first .mdlive-logo img { height: 80px; }

.mdlive-present-overview, .mdlive-present-help { display: none; }
body.mdlive-present .mdlive-present-overview:not([hidden]) {
  display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 14px;
  align-content: start; position: fixed; inset: 0; z-index: 1005; overflow-y: auto;
  padding: 32px; background: var(--bs-body-bg);
}
.mdlive-ov-card {
  all: unset; box-sizing: border-box; cursor: pointer; display: flex; flex-direction: column; gap: 6px;
  min-height: 110px; padding: 14px 16px; border-radius: 8px;
  border: 1px solid var(--mdlive-brand-rule); color: var(--bs-body-color);
}
.mdlive-ov-card.mdlive-ov-cover, .mdlive-ov-card.mdlive-ov-first { border-left: 6px solid var(--mdlive-brand); }
.mdlive-ov-card.mdlive-ov-at, .mdlive-ov-card:focus-visible { outline: 3px solid var(--mdlive-brand); outline-offset: 2px; }
.mdlive-ov-n { font-size: .85rem; color: var(--mdlive-muted); font-variant-numeric: tabular-nums; }
.mdlive-ov-t { font-size: 1.1rem; line-height: 1.3; }
.mdlive-present-help:not([hidden]) {
  display: flex; align-items: center; justify-content: center;
  position: fixed; inset: 0; z-index: 1006; background: rgba(0, 0, 0, .55);
}
.mdlive-present-help > div {
  max-width: 34rem; max-height: 90vh; overflow-y: auto; padding: 1.5rem 2rem; border-radius: 10px;
  background: var(--bs-body-bg); color: var(--bs-body-color); border: 1px solid var(--mdlive-brand-rule);
}
.mdlive-present-help h2 { font-size: 1.3rem; margin: 0 0 1rem; border: 0; }
.mdlive-present-help dl { display: grid; grid-template-columns: auto 1fr; gap: .45rem 1.2rem; margin: 0; }
.mdlive-present-help dt { text-align: right; white-space: nowrap; }
.mdlive-present-help dd { margin: 0; }
.mdlive-present-help kbd {
  display: inline-block; min-width: 1.6em; margin-left: .25em; padding: .1em .45em; text-align: center;
  font: inherit; font-size: .85em; border-radius: 4px;
  border: 1px solid var(--mdlive-brand-rule); color: var(--mdlive-brand); background: none;
}
.mdlive-present-ink { display: none; }
body.mdlive-present .mdlive-present-ink {
  display: block; position: fixed; inset: 0; width: 100vw; height: 100vh; z-index: 1002; pointer-events: none;
}
body.mdlive-present.mdlive-drawing .mdlive-present-ink { pointer-events: auto; cursor: crosshair; touch-action: none; }
.mdlive-present-bar, .mdlive-present-veil, .mdlive-present-laser, .mdlive-present-jump, .mdlive-present-trail { display: none; }
body.mdlive-present .mdlive-present-trail:not([hidden]) {
  display: block; position: fixed; inset: 0; width: 100vw; height: 100vh; z-index: 1004; pointer-events: none;
}
body.mdlive-present .mdlive-present-bar {
  display: block; position: fixed; left: 0; bottom: 0; height: 4px; z-index: 1001;
  background: var(--mdlive-brand); transition: width .2s;
}
body.mdlive-present .mdlive-present-veil:not([hidden]) { display: block; position: fixed; inset: 0; z-index: 1003; }
body.mdlive-present.mdlive-laser, body.mdlive-present.mdlive-laser * { cursor: none !important; }
/* Red whatever the brand: a pointer is read as a pointer, not as a colour. */
body.mdlive-present .mdlive-present-laser:not([hidden]) {
  display: block; position: fixed; z-index: 1004; pointer-events: none;
  width: 18px; height: 18px; margin: -9px 0 0 -9px; border-radius: 50%;
  background: #ff2a2a; box-shadow: 0 0 10px 4px rgba(255, 42, 42, .6);
}
body.mdlive-present .mdlive-present-jump:not([hidden]) {
  display: block; position: fixed; left: 1rem; bottom: .6rem; z-index: 1001;
  font-size: 1.2rem; color: var(--mdlive-brand); font-variant-numeric: tabular-nums;
}
body.mdlive-present .mdlive-present-more:not([hidden]) {
  display: block; position: fixed; left: 50%; bottom: .3rem; z-index: 1001;
  transform: translateX(-50%); font-size: 1.4rem; line-height: 1;
  color: var(--mdlive-brand); pointer-events: none;
}
body.mdlive-present .mdlive-present-less:not([hidden]) { top: .3rem; bottom: auto; }
/* A long table's header stays on top while its rows scroll, so a page of
   rows still says what each column is. Its box must not scroll on its own
   for that: a slide too wide shrinks its text instead (shrink). */
body.mdlive-present .mdlive-table { overflow: visible; }
body.mdlive-present main thead th {
  /* Sticky holds inside the slide's padding: -48px is the screen's edge.
     6 px more: Chrome leaves a sliver at the cell's top uncovered, and
     the rows scrolling under showed through it (STUCK in the script). */
  position: sticky; top: -54px; z-index: 1;
  background: var(--mdlive-bg-color, var(--bs-body-bg));
  box-shadow: inset 0 -1px 0 var(--bs-border-color);
}
body.mdlive-present main.mdlive-cover h1 { border: 0; margin: 0; }
body.mdlive-present main.mdlive-first #title-block-header { border: 0; margin: 0; }
body.mdlive-present main.mdlive-first .title { font-size: 68px; }
body.mdlive-present .mdlive-present-count {
  display: block; position: fixed; right: 1rem; bottom: .6rem; z-index: 1001;
  font-size: .85rem; color: var(--mdlive-muted);
}
.mdlive-present-steps { margin-right: .8em; letter-spacing: .15em; font-size: .7rem; color: var(--mdlive-brand); }
</style>

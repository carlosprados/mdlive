<script>
// mdlive: blocks a click steps through. A scene (a D2 diagram told step by
// step), a terminal replayed command by command, a chart with steps=N. In a
// talk each step is a click (present.js counts them); on the page a small
// bar steps, plays and rewinds them. Every step's end is a state computed
// from the steps before it, so back, a theme switch, the check and the video
// all land on the same picture; only the way there moves.
(function () {
  var cfg = JSON.parse(document.getElementById("mdlive-steppers-config").textContent);
  var W = cfg.words;
  var NS = "http://www.w3.org/2000/svg";
  var reduce = window.matchMedia ? matchMedia("(prefers-reduced-motion: reduce)") : { matches: false };
  var all = [];
  // calm skips the motion and lands on the step's end: the reader asked for
  // no motion, or a screenshot is being taken.
  // A capture lands each step at its end, unless it films the motion
  // (__mdliveFilm, a slow-down factor: the video plays the frames faster).
  function calm() { return reduce.matches || (document.body.classList.contains("mdlive-capture") && !window.__mdliveFilm) || !!window.__mdliveCalm; }
  function film() { return +window.__mdliveFilm || 1; }
  function dark() { return document.body.classList.contains("quarto-dark"); }
  function el(tag, attrs, parent) {
    var e = document.createElementNS(NS, tag);
    for (var k in attrs) e.setAttribute(k, attrs[k]);
    if (parent) parent.appendChild(e);
    return e;
  }
  function wait(ms, run) { return new Promise(function (ok) { setTimeout(ok, calm() ? 0 : ms); }).then(function () { return run && run.alive(); }); }

  // ---- a scene ----
  function Scene(fig) {
    var play = JSON.parse(fig.querySelector('script[type="application/json"]').textContent);
    // tempo divides every duration of the step playing: the scene's speed
    // times the step's own. CSS fades read it too.
    var tempo = 1;
    function setTempo(st) { tempo = (play.speed || 1) * (st && st.speed || 1) / film(); fig.style.setProperty("--mdlive-tempo", tempo); }
    function pause(ms, run) { return wait(ms / tempo, run); }
    var say = fig.querySelector(".mdlive-scene-say"), log = fig.querySelector(".mdlive-scene-log");
    var steps = play.steps, hidden0 = play.hidden || [];
    // The state after k steps: what lasts (shown, states, counts, log, board,
    // zoom, the token) folded from the first step; what a step only shows
    // while it is on (focus, badges, words, packets) from step k alone.
    function state(k) {
      var s = { gone: {}, states: {}, counts: {}, log: [], board: 0, zoom: null, at: null, step: k > 0 ? steps[k - 1] : null };
      hidden0.forEach(function (c) { s.gone[c] = true; });
      for (var i = 0; i < k; i++) {
        var st = steps[i];
        if (st.board != null) { s.board = st.board; s.zoom = null; }
        (st.show || []).forEach(function (c) { delete s.gone[c]; });
        (st.hide || []).forEach(function (c) { s.gone[c] = true; });
        for (var c in st.state || {}) { if (st.state[c] === "ok" && s.states[c]) delete s.states[c]; else s.states[c] = st.state[c]; }
        if (st.count) count(s.counts, st.count, Math.max(1, st.repeat || 1));
        if (st.log) s.log.push(st.log);
        if (st.zoomSet) s.zoom = st.zoom && st.zoom.length ? st.zoom : null;
        if (st.at) s.at = st.at;
      }
      return s;
    }
    function count(counts, c, times) {
      if (c.clear) { delete counts[c.on]; return; }
      var was = counts[c.on] || { value: 0 };
      var v = c.value != null ? c.value : was.value + (c.add || 0) * times;
      counts[c.on] = { label: c.label || was.label || "", value: v, of: c.of || was.of || 0 };
    }
    // The stage the reader sees: the theme's, the state's board.
    function stage(s) {
      var st = fig.querySelector(dark() ? ".mdlive-dark.mdlive-scene-stage" : ".mdlive-light.mdlive-scene-stage");
      var boards = st.querySelectorAll(".mdlive-board");
      var b = boards[s.board] || boards[0];
      fig.querySelectorAll(".mdlive-board").forEach(function (x) { x.hidden = x.getAttribute("data-board") !== b.getAttribute("data-board"); });
      var svg = b.querySelector("svg.d2-svg");
      if (!svg.mdliveParts) {
        svg.mdliveParts = {};
        [].forEach.call(svg.children, function (g) {
          if (g.tagName.toLowerCase() === "g" && g.getAttribute("class") && g.getAttribute("class").indexOf(" ") < 0) {
            g.classList.add("mdlive-part");
            svg.mdliveParts[g.getAttribute("class").replace(" mdlive-part", "")] = g;
          }
        });
        svg.mdliveBox = svg.getAttribute("viewBox");
        svg.mdliveLayer = el("g", { "class": "mdlive-overlay" }, svg);
      }
      return svg;
    }
    function part(svg, c) { return svg.mdliveParts[c]; }
    function box(svg, c) {
      var g = part(svg, c);
      if (!g) return null;
      var shape = g.querySelector(".shape") || g;
      try { return shape.getBBox(); } catch (e) { return null; }
    }
    // scale is screen px per unit of the diagram, whatever zooms it (the
    // column, a slide, the camera): a pill is 13 px on the screen at any.
    // A slide is read from across a room: what a scene draws is 40 % larger.
    function scale(svg) {
      var m = svg.getScreenCTM(), k = document.body.classList.contains("mdlive-present") ? 1.4 : 1;
      return m && m.a > 0 ? m.a / k : 1;
    }
    // A pill of words at x, y (its centre), in the page's text on its
    // surface: drawn on any shape, it reads.
    function pill(layer, svg, x, y, text, tone) {
      var u = 1 / scale(svg), fs = 13 * u;
      var g = el("g", { "class": "mdlive-pill" + (tone ? " mdlive-tone-" + tone : "") }, layer);
      var t = el("text", { x: x, y: y + fs * 0.35, "font-size": fs, "text-anchor": "middle" }, g);
      t.textContent = text;
      var w = Math.max(t.getComputedTextLength ? t.getComputedTextLength() : text.length * fs * 0.6, fs) + 12 * u, h = fs + 8 * u;
      g.insertBefore(el("rect", { x: x - w / 2, y: y - h / 2, width: w, height: h, rx: h / 2 }), t);
      return g;
    }
    function apply(k, keepPackets) {
      var s = state(k), svg = stage(s), st = s.step || {};
      fig.mdliveState = s;
      var gone = function (c) {
        if (s.gone[c]) return true;
        var e = play.edges[c];
        return !!(e && (s.gone[e.s] || s.gone[e.d]));
      };
      var focus = st.focus && st.focus.length ? st.focus.slice() : null;
      if (focus) (st.packets || []).forEach(function (p) { focus = focus.concat(p.nodes, p.hops.map(function (h) { return h.e; })); });
      svg.classList.toggle("mdlive-dimmed", !!focus);
      for (var c in svg.mdliveParts) {
        var g = svg.mdliveParts[c];
        g.classList.toggle("mdlive-gone", gone(c));
        g.classList.toggle("mdlive-focus", !!focus && focus.indexOf(c) >= 0);
        g.classList.toggle("mdlive-dim", (st.dim || []).indexOf(c) >= 0);
        g.classList.toggle("mdlive-lit", (st.highlight || []).indexOf(c) >= 0);
        ["down", "degraded", "off", "ok"].forEach(function (x) { g.classList.toggle("mdlive-s-" + x, s.states[c] === x); });
      }
      zoomTo(svg, s.zoom, false);
      var layer = svg.mdliveLayer;
      while (layer.firstChild) layer.removeChild(layer.firstChild);
      // A hidden part is only transparent and still measures: a mark on it
      // would float over nothing.
      for (var d in s.states) {
        var b = s.states[d] === "down" && !gone(d) && box(svg, d);
        if (b) mark(layer, svg, b.x + b.width, b.y, "✕", "ko");
      }
      if (s.at && !gone(s.at)) ring(layer, svg, box(svg, s.at));
      for (var n in s.counts) {
        var cb = !gone(n) && box(svg, n), cn = s.counts[n];
        if (cb) pill(layer, svg, cb.x + cb.width / 2, cb.y - 16 / scale(svg), countText(cn), cn.of && cn.value >= cn.of ? "ko" : "count");
      }
      (st.badges || []).forEach(function (bd) {
        var bb = !gone(bd.on) && box(svg, bd.on);
        if (bb) pill(layer, svg, bb.x + bb.width / 2, bb.y + bb.height + 16 / scale(svg), bd.text, "badge");
      });
      if (!keepPackets) (st.packets || []).forEach(function (p) { rest(layer, svg, p); });
      say.textContent = st.say || "";
      say.hidden = !st.say;
      log.innerHTML = "";
      s.log.slice(-4).forEach(function (line, i, a) {
        var li = document.createElement("div");
        li.textContent = line;
        if (i === a.length - 1 && st.log) li.className = "mdlive-new";
        log.appendChild(li);
      });
      log.hidden = !s.log.length;
      return svg;
    }
    function countText(cn) { return (cn.label ? cn.label + " " : "") + cn.value + (cn.of ? "/" + cn.of : ""); }
    // mark is a symbol in a disc: drawn, not written, so it is a graphic
    // (3:1 on its disc), not text in a 14 px face.
    var SYMBOLS = { "\u2715": "M-3.5-3.5L3.5 3.5M3.5-3.5L-3.5 3.5", "\u2713": "M-4 0L-1.2 3L4-3.5", "\u21A9": "M3.5-3.5V0.5Q3.5 3-0.5 3H-3.5M-1.5 0.8L-3.8 3L-1.5 5.2" };
    function mark(layer, svg, x, y, sym, tone) {
      var u = 1 / scale(svg), g = el("g", { "class": "mdlive-mark mdlive-tone-" + tone, transform: "translate(" + x + " " + y + ") scale(" + u + ")" }, layer);
      el("circle", { cx: 0, cy: 0, r: 11 }, g);
      el("path", { d: SYMBOLS[sym] || SYMBOLS["\u2715"] }, g);
      return g;
    }
    function ring(layer, svg, b) {
      if (!b) return null;
      var u = 1 / scale(svg), p = 6 * u;
      return el("rect", { "class": "mdlive-ring", x: b.x - p, y: b.y - p, width: b.width + 2 * p, height: b.height + 2 * p, rx: 8 * u }, layer);
    }
    // The path a hop travels, as points along d2's own curve.
    function hopPath(svg, h) {
      var g = part(svg, h.e), p = g && g.querySelector("path.connection");
      if (!p) return null;
      var len = p.getTotalLength();
      return { len: len, at: function (t) { return p.getPointAtLength(h.back ? len * (1 - t) : len * t); } };
    }
    function reversed(p) {
      return { hops: p.hops.slice().reverse().map(function (h) { return { e: h.e, back: !h.back }; }), nodes: p.nodes.slice().reverse() };
    }
    // Where a packet rests once its step is over, as a static mark.
    function rest(layer, svg, p) {
      var last = p.nodes[p.nodes.length - 1], first = p.nodes[0];
      var bl = box(svg, last), bf = box(svg, first);
      // At the shape's corner: on its middle it hid the shape's name.
      if (p.outcome === "blocked" && bl) mark(layer, svg, bl.x + bl.width, bl.y, "✕", "ko");
      else if (p.outcome === "rejected" && bf) mark(layer, svg, bf.x + bf.width, bf.y, "↩", "ko");
      else if (p.reply && bf) mark(layer, svg, bf.x + bf.width, bf.y, "✓", "ok");
      else if (p.outcome === "ok" && bl) mark(layer, svg, bl.x + bl.width, bl.y, "✓", "ok");
    }
    // travel moves a dot with its label along hops, label by label.
    function travel(svg, hops, labels, tone, speed, run) {
      var layer = svg.mdliveLayer, u = 1 / scale(svg);
      var g = el("g", { "class": "mdlive-packet mdlive-tone-" + tone }, layer);
      var dot = el("circle", { r: 7 * u, cx: 0, cy: 0 }, g), tag = null;
      var i = 0;
      function hop() {
        if (i >= hops.length || !run.alive()) return Promise.resolve(g);
        var path = hopPath(svg, hops[i]);
        if (tag) { layer.removeChild(tag); tag = null; }
        if (!path) { i++; return hop(); }
        var text = labels && labels[i];
        var dur = Math.max(450, Math.min(1300, path.len * 2.2)) / speed / tempo, t0 = null;
        return new Promise(function (done) {
          function frame(now) {
            if (!run.alive()) { done(); return; }
            if (t0 === null) t0 = now;
            var t = Math.min(1, (now - t0) / dur), e = t < .5 ? 2 * t * t : 1 - Math.pow(-2 * t + 2, 2) / 2;
            var pt = path.at(e);
            dot.setAttribute("cx", pt.x); dot.setAttribute("cy", pt.y);
            if (text) {
              if (tag) layer.removeChild(tag);
              tag = pill(layer, svg, pt.x, pt.y - 20 * u, text, "packet");
            }
            if (t < 1) requestAnimationFrame(frame); else done();
          }
          requestAnimationFrame(frame);
        }).then(function () { i++; return hop(); });
      }
      return hop().then(function () {
        if (tag) { layer.removeChild(tag); tag = null; }
        return g;
      });
    }
    function packet(svg, p, speed, run) {
      return travel(svg, p.hops, p.labels, "go", speed, run).then(function (g) {
        if (!run.alive()) return;
        if (p.outcome === "blocked") { g.setAttribute("class", "mdlive-packet mdlive-tone-ko mdlive-fade"); return pause(450, run); }
        if (p.outcome === "rejected") {
          g.parentNode.removeChild(g);
          var r = reversed(p);
          return travel(svg, r.hops, null, "ko", speed * 1.3, run).then(function (h) { h.parentNode && h.parentNode.removeChild(h); });
        }
        g.setAttribute("class", "mdlive-packet mdlive-tone-ok");
        if (p.reply) {
          return pause(250, run).then(function () {
            g.parentNode && g.parentNode.removeChild(g);
            var r = reversed(p), back = r.hops.map(function () { return p.reply; });
            return travel(svg, r.hops, back, "ok", speed, run).then(function (h) { h.parentNode && h.parentNode.removeChild(h); });
          });
        }
        return pause(300, run).then(function () { g.parentNode && g.parentNode.removeChild(g); });
      });
    }
    // zoomTo frames the parts named (the whole diagram for none), kept to
    // the box's shape so nothing is stretched.
    function zoomTo(svg, parts, animate, run) {
      var vb0 = svg.mdliveBox.split(/[\s,]+/).map(Number), target = vb0;
      if (parts && parts.length) {
        var x0 = Infinity, y0 = Infinity, x1 = -Infinity, y1 = -Infinity;
        parts.forEach(function (c) {
          var g = part(svg, c), b;
          try { b = g && g.getBBox(); } catch (e) { b = null; }
          if (!b) return;
          x0 = Math.min(x0, b.x); y0 = Math.min(y0, b.y); x1 = Math.max(x1, b.x + b.width); y1 = Math.max(y1, b.y + b.height);
        });
        if (x0 < Infinity) {
          var pad = 40, w = x1 - x0 + 2 * pad, h = y1 - y0 + 2 * pad, ar = vb0[2] / vb0[3];
          if (w / h > ar) h = w / ar; else w = h * ar;
          var cx = (x0 + x1) / 2, cy = (y0 + y1) / 2;
          target = [cx - w / 2, cy - h / 2, w, h];
          if (w > vb0[2]) target = vb0;
        }
      }
      var from = (svg.getAttribute("viewBox") || "").split(/[\s,]+/).map(Number);
      var same = from.length === 4 && from.every(function (f, i) { return Math.abs(f - target[i]) < 0.5; });
      if (!animate || calm() || same || from.length !== 4) { svg.setAttribute("viewBox", target.join(" ")); return Promise.resolve(); }
      var t0 = null;
      return new Promise(function (done) {
        function frame(now) {
          if (!run.alive()) { done(); return; }
          if (t0 === null) t0 = now;
          var t = Math.min(1, (now - t0) / (700 / tempo)), e = t < .5 ? 2 * t * t : 1 - Math.pow(-2 * t + 2, 2) / 2;
          svg.setAttribute("viewBox", from.map(function (f, i) { return f + (target[i] - f) * e; }).join(" "));
          if (t < 1) requestAnimationFrame(frame); else done();
        }
        requestAnimationFrame(frame);
      });
    }
    // animate runs step k from the state of k - 1 and ends on apply(k).
    function animate(k, run) {
      var before = state(k - 1), st = steps[k - 1];
      setTempo(st);
      var svg = apply(k - 1);
      var zoom = null;
      if (st.zoomSet) zoom = st.zoom && st.zoom.length ? st.zoom : null; else zoom = before.zoom;
      if (st.board != null && st.board !== before.board) {
        svg = apply(k, true);
        svg.parentElement.classList.add("mdlive-board-in");
        setTimeout(function () { svg.parentElement.classList.remove("mdlive-board-in"); }, 500 / tempo);
        return Promise.resolve(run.alive() && runPackets(svg, st, before, run));
      }
      var moveAt = st.at && before.at && st.at !== before.at ? [before.at, st.at] : null;
      return zoomTo(svg, zoom, true, run).then(function () {
        if (!run.alive()) return;
        svg = apply(k, true);
        // The token walks from where it was, if a connection joins them.
        if (moveAt) {
          var layer = svg.mdliveLayer, r = layer.querySelector(".mdlive-ring");
          if (r) r.style.opacity = "0";
          var hop = hopBetween(moveAt[0], moveAt[1]);
          if (hop) return travel(svg, [hop], null, "go", 1, run).then(function (g) { g.parentNode && g.parentNode.removeChild(g); if (r) r.style.opacity = ""; return runPackets(svg, st, before, run); });
          if (r) r.style.opacity = "";
        }
        return runPackets(svg, st, before, run);
      });
    }
    function hopBetween(a, b) {
      for (var c in play.edges) {
        var e = play.edges[c];
        if (e.s === a && e.d === b) return { e: c };
        if (e.s === b && e.d === a) return { e: c, back: true };
      }
      return null;
    }
    function runPackets(svg, st, before, run) {
      var ps = st.packets || [], times = Math.max(1, st.repeat || 1), speed = times > 1 ? 2.6 : 1;
      if (!ps.length) return;
      var counts = JSON.parse(JSON.stringify(before.counts)), n = 0;
      var cpill = function () {
        if (!st.count) return;
        var old = svg.mdliveLayer.querySelectorAll(".mdlive-tone-count, .mdlive-pill.mdlive-tone-ko");
        [].forEach.call(old, function (o) { o.parentNode.removeChild(o); });
        for (var c in counts) {
          var b = box(svg, c), cn = counts[c];
          if (b) pill(svg.mdliveLayer, svg, b.x + b.width / 2, b.y - 16 / scale(svg), countText(cn), cn.of && cn.value >= cn.of ? "ko" : "count");
        }
      };
      if (st.count) cpill();
      function once() {
        var chain = Promise.resolve();
        ps.forEach(function (p) { chain = chain.then(function () { return run.alive() && packet(svg, p, speed, run); }); });
        return chain.then(function () {
          if (st.count) { count(counts, st.count, 1); cpill(); }
          n++;
          if (n < times && run.alive()) return pause(120, run).then(once);
        });
      }
      return once();
    }
    // On the page a scene opens at its start, unless parts wait hidden for
    // a later step: then its start is a near-empty box, and it opens at its
    // end, the whole diagram, with the bar to tell it again.
    return {
      n: steps.length, start: hidden0.length ? "end" : 0, speed: play.speed || 1,
      apply: function (k) { apply(k); },
      animate: function (k, run) { return animate(k, run).then(function () { if (run.alive()) apply(k); }); }
    };
  }

  // ---- a terminal ----
  function Terminal(fig) {
    var t = JSON.parse(fig.querySelector('script[type="application/json"]').textContent);
    var screen = fig.querySelector(".mdlive-terminal-screen");
    function line(text, cls) {
      var d = document.createElement("span");
      if (cls) d.className = cls;
      d.textContent = text;
      screen.appendChild(d);
      return d;
    }
    function draw(k, typing) {
      screen.textContent = "";
      t.head.forEach(function (l) { line(l + "\n"); });
      for (var i = 0; i < k; i++) {
        var e = t.entries[i];
        line(t.prompt, "mdlive-terminal-prompt");
        if (i === k - 1 && typing) return line("");
        line(e.cmd + "\n");
        e.out.forEach(function (l) { line(l + "\n"); });
      }
      line(t.prompt, "mdlive-terminal-prompt");
      line(" ", "mdlive-terminal-cursor");
      return null;
    }
    return {
      n: t.entries.length, start: "end", speed: t.speed || 1,
      apply: function (k) { draw(k, false); screen.scrollTop = screen.scrollHeight; },
      animate: function (k, run) {
        var e = t.entries[k - 1], cmd = draw(k, true), i = 0;
        var cur = line(" ", "mdlive-terminal-cursor");
        var sp = (t.speed || 1) / film(), per = Math.min(45, 1400 / Math.max(1, e.cmd.length)) / sp;
        return new Promise(function (done) {
          (function type() {
            if (!run.alive()) return done();
            cmd.textContent = e.cmd.slice(0, ++i);
            screen.scrollTop = screen.scrollHeight;
            if (i < e.cmd.length) setTimeout(type, per); else done();
          })();
        }).then(function () { return wait(250 / sp, run); }).then(function () {
          if (!run.alive()) return;
          cur.parentNode.removeChild(cur);
          cmd.textContent = e.cmd + "\n";
          var j = 0;
          return new Promise(function (done) {
            (function out() {
              if (!run.alive() || j >= e.out.length) return done();
              line(e.out[j++] + "\n");
              screen.scrollTop = screen.scrollHeight;
              setTimeout(out, 70 / sp);
            })();
          });
        }).then(function () { if (run.alive()) { draw(k, false); screen.scrollTop = screen.scrollHeight; } });
      }
    };
  }

  // ---- a chart with steps=N: its param step is the click ----
  function Chart(fig) {
    function set(k) {
      fig.mdliveStep = k;
      var v = fig.mdliveView;
      if (v) { try { v.signal("step", k).runAsync(); } catch (e) { /* drawn again with it */ } }
    }
    return { n: +fig.getAttribute("data-mdlive-steps"), start: "end", apply: set, animate: function (k) { set(k); return Promise.resolve(); } };
  }

  // ---- stepping, on the page and in a talk ----
  function make(fig) {
    var impl = fig.classList.contains("mdlive-scene") ? Scene(fig) : fig.classList.contains("mdlive-terminal") ? Terminal(fig) : Chart(fig);
    var s = { fig: fig, impl: impl, n: impl.n, k: 0, gen: 0, playing: false, speed: impl.speed || 1 };
    s.home = impl.start === "end" ? impl.n : 0;
    s.go = function (k, moving) {
      k = Math.max(0, Math.min(s.n, k));
      var mine = ++s.gen, run = { alive: function () { return mine === s.gen; } };
      var from = s.k;
      s.k = k;
      bar(s);
      if (moving && k === from + 1 && !calm()) {
        fig.classList.add("mdlive-moving");
        return impl.animate(k, run).then(function () { if (run.alive()) fig.classList.remove("mdlive-moving"); });
      }
      fig.classList.remove("mdlive-moving");
      // A jump lands at once: a fade would leave a screenshot, the check or
      // a step back half way.
      fig.classList.add("mdlive-calm");
      impl.apply(k);
      void fig.offsetWidth;
      fig.classList.remove("mdlive-calm");
      return Promise.resolve();
    };
    fig.mdliveStepper = s;
    ui(s);
    s.go(s.home);
    return s;
  }
  function button(text, title, act) {
    var b = document.createElement("button");
    b.type = "button";
    b.textContent = text;
    b.title = title;
    b.setAttribute("aria-label", title);
    b.addEventListener("click", act);
    return b;
  }
  // ui is the page's bar: first, back, where, next, play.
  function ui(s) {
    var d = document.createElement("div");
    d.className = "mdlive-stepper";
    s.where = document.createElement("span");
    s.playB = button("▶", W.play, function () { toggle(s); });
    d.appendChild(button("⏮", W.first, function () { stop(s); s.go(0); }));
    d.appendChild(button("‹", W.back, function () { stop(s); s.go(s.k - 1); }));
    d.appendChild(s.where);
    d.appendChild(button("›", W.next, function () { stop(s); s.go(s.k + 1, true); }));
    d.appendChild(s.playB);
    var cap = s.fig.querySelector("figcaption");
    s.fig.insertBefore(d, cap || s.fig.querySelector('script[type="application/json"]'));
  }
  function bar(s) {
    if (s.where) s.where.textContent = W.step + " " + s.k + " / " + s.n;
  }
  function stop(s) {
    s.playing = false;
    if (s.playB) { s.playB.textContent = "▶"; s.playB.title = W.play; s.playB.setAttribute("aria-label", W.play); }
  }
  // toggle plays the steps in a loop, a pause between them, from the first.
  function toggle(s) {
    if (s.playing) { stop(s); return; }
    s.playing = true;
    s.playB.textContent = "⏸"; s.playB.title = W.pause; s.playB.setAttribute("aria-label", W.pause);
    var mine = ++s.gen;
    var loop = function () {
      if (!s.playing) return;
      if (s.k >= s.n) { setTimeout(function () { if (s.playing) { s.go(0); setTimeout(loop, 900 / s.speed); } }, 2600 / s.speed); return; }
      s.go(s.k + 1, true).then(function () { if (s.playing) setTimeout(loop, 1700 / s.speed); });
    };
    if (s.k >= s.n) s.go(0);
    void mine;
    setTimeout(loop, 400);
  }

  function start() {
    document.querySelectorAll("[data-mdlive-steps]").forEach(function (f) { all.push(make(f)); });
    // A theme switch draws the other stage: put the same step on it.
    var last = dark();
    new MutationObserver(function () {
      var d = dark();
      if (d === last) return;
      last = d;
      all.forEach(function (s) { if (s.fig.classList.contains("mdlive-scene")) { s.gen++; s.impl.apply(s.k); } });
    }).observe(document.body, { attributes: true, attributeFilter: ["class"] });
  }

  // For present.js: the steppers on the slide shown take its clicks; the
  // rest wait at their start, and the page takes them back after the talk.
  // For the check and the video: every stepper, step by step, calm.
  window.__mdliveSteppers = {
    present: function (roots, step, forward) {
      all.forEach(function (s) {
        stop(s);
        var mine = roots.some(function (r) { return r === s.fig || r.contains(s.fig); });
        var k = mine && s.fig.mdliveAt ? s.fig.mdliveAt.filter(function (a) { return a <= step; }).length : 0;
        if (k !== s.k || !mine) s.go(k, forward && mine);
      });
    },
    page: function () { all.forEach(function (s) { stop(s); s.go(s.home); }); },
    count: function () { return all.length; },
    name: function (i) { return all[i] ? all[i].fig.getAttribute("data-mdlive-name") : ""; },
    steps: function (i) { return all[i] ? all[i].n : 0; },
    show: function (i, k) { window.__mdliveCalm = true; all[i].go(k); window.__mdliveCalm = false; return true; }
  };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();
})();
</script>
<style>
.mdlive-scene .mdlive-board[hidden] { display: none !important; }
/* On a slide a scene is what the room looks at: as wide as the slide, up to
   400 px tall of its 720, its shape kept. On the page it keeps d2's size. */
body.mdlive-present .mdlive-scene .mdlive-board > svg { width: min(100%, calc(var(--mdlive-ar, 2) * 400px)) !important; height: auto !important; }
.mdlive-scene .mdlive-part { transition: opacity calc(.35s / var(--mdlive-tempo, 1)) ease; }
.mdlive-calm .mdlive-part, .mdlive-calm .mdlive-fade { transition: none !important; }
.mdlive-scene .mdlive-gone { opacity: 0 !important; pointer-events: none; }
.mdlive-scene svg.mdlive-dimmed .mdlive-part:not(.mdlive-focus), .mdlive-scene .mdlive-part.mdlive-dim { opacity: .18; }
.mdlive-scene .mdlive-lit .shape > :first-child, .mdlive-scene .mdlive-lit path.connection { stroke: var(--mdlive-word-accent) !important; stroke-width: 4px !important; }
.mdlive-scene .mdlive-s-down .shape > :first-child { stroke: var(--mdlive-word-ko) !important; stroke-dasharray: 8 5; stroke-width: 3px !important; }
.mdlive-scene .mdlive-s-down { opacity: .55; }
.mdlive-scene .mdlive-s-degraded .shape > :first-child { stroke: var(--mdlive-word-accent) !important; stroke-dasharray: 8 5; stroke-width: 3px !important; }
.mdlive-scene .mdlive-s-off { opacity: .2; }
.mdlive-scene .mdlive-s-ok .shape > :first-child { stroke: var(--mdlive-word-ok) !important; stroke-width: 4px !important; }
.mdlive-scene .mdlive-pill rect { fill: var(--mdlive-surface); stroke: var(--mdlive-rule); stroke-width: 1.5px; vector-effect: non-scaling-stroke; }
.mdlive-scene .mdlive-pill text { fill: var(--mdlive-text); font-family: inherit; font-weight: 600; }
.mdlive-scene .mdlive-tone-packet rect { stroke: var(--mdlive-brand); }
.mdlive-scene .mdlive-tone-badge rect { stroke: var(--mdlive-word-accent); stroke-width: 2px; }
.mdlive-scene .mdlive-tone-count rect { stroke: var(--mdlive-word-accent); stroke-width: 2px; }
.mdlive-scene .mdlive-pill.mdlive-tone-ko rect { stroke: var(--mdlive-word-ko); stroke-width: 2.5px; }
.mdlive-scene .mdlive-pill.mdlive-tone-ko rect { stroke-width: 3px; }
.mdlive-scene .mdlive-packet circle { stroke: var(--mdlive-ground); stroke-width: 2px; vector-effect: non-scaling-stroke; }
.mdlive-scene .mdlive-tone-go circle { fill: var(--mdlive-brand); }
.mdlive-scene .mdlive-tone-ok circle { fill: var(--mdlive-word-ok); }
.mdlive-scene .mdlive-tone-ko circle { fill: var(--mdlive-word-ko); }
.mdlive-scene .mdlive-fade { transition: opacity calc(.6s / var(--mdlive-tempo, 1)) ease calc(.3s / var(--mdlive-tempo, 1)); opacity: .35; }
.mdlive-scene .mdlive-mark path { fill: none; stroke: var(--mdlive-ground); stroke-width: 2.6px; stroke-linecap: round; stroke-linejoin: round; }
.mdlive-scene .mdlive-ring { fill: none; stroke: var(--mdlive-word-accent); stroke-width: 3px; vector-effect: non-scaling-stroke; }
.mdlive-scene .mdlive-board-in { animation: mdlive-board-in calc(.45s / var(--mdlive-tempo, 1)) ease; }
@keyframes mdlive-board-in { from { opacity: .2; } to { opacity: 1; } }
.mdlive-scene-say { text-align: center; font-weight: 600; margin: .4rem 0 0; min-height: 1.5em; }
.mdlive-scene-say[hidden] { display: block !important; visibility: hidden; }
.mdlive-scene-log { font-family: var(--bs-font-monospace, monospace); font-size: .82em; margin: .4rem auto 0; max-width: 46rem; border-left: 3px solid var(--mdlive-rule); padding: .2rem .7rem; color: var(--mdlive-text); background: var(--mdlive-surface); }
.mdlive-scene-log .mdlive-new { font-weight: 700; }
.mdlive-stepper { display: flex; gap: .3rem; align-items: center; justify-content: center; margin: .4rem 0; font-size: .85em; }
.mdlive-stepper button { color: var(--mdlive-text); background: var(--mdlive-surface); border: 1px solid var(--mdlive-rule); border-radius: 4px; padding: .1rem .55rem; line-height: 1.5; cursor: pointer; min-width: 2.2rem; }
.mdlive-stepper span { min-width: 6.5rem; text-align: center; color: var(--mdlive-text); font-variant-numeric: tabular-nums; }
body.mdlive-present .mdlive-stepper, body.mdlive-capture .mdlive-stepper { display: none; }
.mdlive-terminal { margin: 1.5rem 0; }
.mdlive-terminal-bar { display: flex; gap: .4rem; align-items: center; background: #2b2f36; border-radius: 8px 8px 0 0; padding: .45rem .7rem; }
.mdlive-terminal-bar span { width: .75rem; height: .75rem; border-radius: 50%; background: #5c6370; }
.mdlive-terminal-bar b { margin-left: .5rem; color: #d7dae0; font-weight: 600; font-size: .8em; }
.mdlive-terminal-screen { margin: 0; background: #16181d; color: #e6e6e6; border-radius: 0 0 8px 8px; padding: .8rem 1rem; font-size: .88em; line-height: 1.45; white-space: pre-wrap; overflow-x: auto; }
.mdlive-terminal-prompt { color: #7ee2a8; font-weight: 700; }
.mdlive-terminal-cursor { background: #e6e6e6; animation: mdlive-blink 1s steps(1) infinite; }
@keyframes mdlive-blink { 50% { background: transparent; } }
.mdlive-terminal figcaption { margin-top: .5rem; font-size: .9em; text-align: center; }
@media (prefers-reduced-motion: reduce) { .mdlive-scene .mdlive-part, .mdlive-scene .mdlive-fade { transition: none; } .mdlive-terminal-cursor, .mdlive-scene .mdlive-board-in { animation: none; } }
</style>

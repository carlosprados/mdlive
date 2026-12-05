<script>
// mdlive: the slides' pause screen (B): a neon scene in the brand's colours
// while the room looks at the speaker, instead of a flat black. Canvas 2D
// by hand, no library and no network, like the rest of the page. Seven
// scenes, one picked at random each time; a long pause fades to another
// every few minutes. A screen that asks for less motion gets a still frame.
(function () {
  "use strict";
  var EVERY = 3 * 60000, FADE = 4000;
  var BG, PAL, pointer = { x: -1e4, y: -1e4 };
  var rnd = function (a, b) { return a + Math.random() * (b - a); };
  var pick = function (a) { return a[Math.floor(Math.random() * a.length)]; };
  var hex = function (h) { var n = parseInt(h.slice(1), 16); return [n >> 16, (n >> 8) & 255, n & 255]; };
  var rgba = function (h, a) { var c = hex(h); return "rgba(" + c[0] + "," + c[1] + "," + c[2] + "," + a + ")"; };
  var mix = function (h1, h2, t, a) {
    var p = hex(h1), q = hex(h2);
    return "rgba(" + p.map(function (v, i) { return Math.round(v + (q[i] - v) * t); }).join(",") + "," + (a === undefined ? 1 : a) + ")";
  };
  // along walks the palette continuously: u in [0, 1).
  var along = function (u, a) {
    var s = ((u % 1) + 1) % 1 * PAL.length, i = Math.floor(s);
    return mix(PAL[i], PAL[(i + 1) % PAL.length], s - i, a);
  };

  // Each scene: make(w, h) -> { draw(ctx, t, dt) }, w and h in CSS px, dt in ms.
  var SCENES = {
    constellation: function (w, h) {
      var n = Math.min(170, Math.round(w * h / 12000)), D = 150, P = D * 1.6;
      var ps = Array.from({ length: n }, function () {
        return { x: rnd(0, w), y: rnd(0, h), vx: rnd(-.18, .18), vy: rnd(-.18, .18), c: pick(PAL), r: rnd(1, 2.4), ph: rnd(0, 6.3) };
      });
      return { draw: function (ctx, t, dt) {
        var k = dt / 16, i, j, a, b, dx, dy, d2;
        ctx.fillStyle = BG; ctx.fillRect(0, 0, w, h);
        ps.forEach(function (p) {
          p.x += p.vx * k; p.y += p.vy * k;
          if (p.x < 0 || p.x > w) p.vx *= -1;
          if (p.y < 0 || p.y > h) p.vy *= -1;
        });
        ctx.lineWidth = 1;
        for (i = 0; i < n; i++) {
          a = ps[i];
          for (j = i + 1; j < n; j++) {
            b = ps[j]; dx = a.x - b.x; dy = a.y - b.y; d2 = dx * dx + dy * dy;
            if (d2 < D * D) {
              ctx.strokeStyle = rgba(a.c, (1 - Math.sqrt(d2) / D) * .45);
              ctx.beginPath(); ctx.moveTo(a.x, a.y); ctx.lineTo(b.x, b.y); ctx.stroke();
            }
          }
          dx = a.x - pointer.x; dy = a.y - pointer.y; d2 = dx * dx + dy * dy;
          if (d2 < P * P) {
            ctx.strokeStyle = rgba(a.c, (1 - Math.sqrt(d2) / P) * .7);
            ctx.beginPath(); ctx.moveTo(a.x, a.y); ctx.lineTo(pointer.x, pointer.y); ctx.stroke();
          }
        }
        ctx.shadowBlur = 10;
        ps.forEach(function (p) {
          ctx.shadowColor = p.c;
          ctx.fillStyle = rgba(p.c, .65 + .35 * Math.sin(t * .0015 + p.ph));
          ctx.beginPath(); ctx.arc(p.x, p.y, p.r, 0, 6.2832); ctx.fill();
        });
        ctx.shadowBlur = 0;
      } };
    },

    flow: function (w, h) {
      var n = Math.min(1400, Math.round(w * h / 1500)), BINS = 24, first = true;
      var spawn = function (p) { p.x = rnd(0, w); p.y = rnd(0, h); p.life = rnd(120, 420); return p; };
      var ps = Array.from({ length: n }, function () { return spawn({}); });
      var segs = Array.from({ length: BINS }, function () { return []; });
      return { draw: function (ctx, t, dt) {
        var k = dt / 16, f = .0016, s = t * .00005;
        if (first) { ctx.fillStyle = BG; ctx.fillRect(0, 0, w, h); first = false; }
        ctx.fillStyle = rgba(BG, .045); ctx.fillRect(0, 0, w, h);
        ps.forEach(function (p) {
          var a = (Math.sin(p.x * f + s) + Math.cos(p.y * f * 1.3 - s * 1.4) + Math.sin((p.x - p.y) * f * .6 + s * .7)) * 1.6;
          var nx = p.x + Math.cos(a) * 1.1 * k, ny = p.y + Math.sin(a) * 1.1 * k;
          var bin = Math.floor((((a / 6.2832 + t * .00002) % 1) + 1) % 1 * BINS);
          segs[bin].push(p.x, p.y, nx, ny);
          p.x = nx; p.y = ny; p.life -= k;
          if (p.life < 0 || nx < 0 || nx > w || ny < 0 || ny > h) spawn(p);
        });
        ctx.lineWidth = 1.2;
        segs.forEach(function (sg, i) {
          if (!sg.length) return;
          ctx.strokeStyle = along(i / BINS, .55);
          ctx.beginPath();
          for (var j = 0; j < sg.length; j += 4) { ctx.moveTo(sg[j], sg[j + 1]); ctx.lineTo(sg[j + 2], sg[j + 3]); }
          ctx.stroke(); sg.length = 0;
        });
      } };
    },

    horizon: function (w, h) {
      var hz = h * .68, cx = w / 2, R = Math.min(w, h) * .2, skyFill;
      var stars = Array.from({ length: 160 }, function () {
        return { x: rnd(0, w), y: rnd(0, hz - 40), r: rnd(.5, 1.6), c: pick([PAL[3], PAL[0], PAL[1]]), ph: rnd(0, 6.3) };
      });
      var sun = document.createElement("canvas"); sun.width = sun.height = Math.ceil(R * 2);
      var sc = sun.getContext("2d");
      return { draw: function (ctx, t) {
        if (!skyFill) {
          skyFill = ctx.createLinearGradient(0, 0, 0, hz);
          skyFill.addColorStop(0, BG); skyFill.addColorStop(.75, mix(BG, PAL[0], .06)); skyFill.addColorStop(1, mix(BG, PAL[0], .14));
        }
        ctx.fillStyle = skyFill; ctx.fillRect(0, 0, w, hz);
        stars.forEach(function (s) {
          ctx.fillStyle = rgba(s.c, .25 + .35 * (1 + Math.sin(t * .0008 + s.ph)) / 2);
          ctx.beginPath(); ctx.arc(s.x, s.y, s.r, 0, 6.2832); ctx.fill();
        });
        // The sun, its bands sliding down.
        sc.globalCompositeOperation = "source-over"; sc.clearRect(0, 0, sun.width, sun.height);
        var g = sc.createLinearGradient(0, 0, 0, 2 * R);
        g.addColorStop(0, PAL[1]); g.addColorStop(1, PAL[0]);
        sc.fillStyle = g; sc.beginPath(); sc.arc(R, R, R, 0, 6.2832); sc.fill();
        sc.globalCompositeOperation = "destination-out";
        var off = (t * .006) % 26, i, y;
        for (i = 0; i < 9; i++) {
          y = R * .9 + i * 26 - off;
          if (y > R * .85) sc.fillRect(0, y, 2 * R, Math.max(1, (y - R * .85) / 8));
        }
        var glow = ctx.createRadialGradient(cx, hz - R * .2, R * .5, cx, hz - R * .2, R * 1.8);
        glow.addColorStop(0, rgba(PAL[1], .22)); glow.addColorStop(1, rgba(PAL[1], 0));
        ctx.fillStyle = glow; ctx.fillRect(0, 0, w, hz);
        ctx.drawImage(sun, cx - R, hz - R * 1.15);
        ctx.fillStyle = BG; ctx.fillRect(0, hz, w, h - hz);
        // The ground: a perspective grid coming toward the room.
        ctx.lineWidth = 1.4;
        ctx.strokeStyle = rgba(PAL[0], .45);
        for (i = -40; i <= 40; i++) {
          ctx.beginPath(); ctx.moveTo(cx + i * 6, hz); ctx.lineTo(cx + i * 170, h); ctx.stroke();
        }
        var frac = (t * .00035) % 1, d;
        for (i = 0; i < 40; i++) {
          d = i + 1 - frac; y = hz + (h - hz) * 1.2 / d;
          if (y > h) continue;
          ctx.strokeStyle = rgba(PAL[0], Math.min(.9, 1.4 / d));
          ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(w, y); ctx.stroke();
        }
        ctx.shadowBlur = 18; ctx.shadowColor = PAL[2]; ctx.strokeStyle = PAL[2]; ctx.lineWidth = 2.5;
        ctx.beginPath(); ctx.moveTo(0, hz); ctx.lineTo(w, hz); ctx.stroke(); ctx.shadowBlur = 0;
      } };
    },

    harmonograph: function (w, h) {
      var A = Math.min(w, h) * .21, p, T, prev, hue, first = true;
      var reset = function () {
        var base = pick([[2, 3], [3, 4], [3, 2], [1, 3], [2, 5], [4, 5], [1, 2]]);
        p = [0, 1, 2, 3].map(function (i) { return { f: base[i % 2] + rnd(-.012, .012), ph: rnd(0, 6.3), d: rnd(.0012, .0026) }; });
        T = 0; prev = null; hue = Math.random();
      };
      reset();
      var at = function (T) {
        var e = function (i) { return Math.sin(p[i].f * T + p[i].ph) * Math.exp(-p[i].d * T); };
        return [w / 2 + A * (e(0) + e(1)), h / 2 + A * (e(2) + e(3))];
      };
      return { draw: function (ctx, t, dt) {
        if (first) { ctx.fillStyle = BG; ctx.fillRect(0, 0, w, h); first = false; }
        ctx.fillStyle = rgba(BG, .012); ctx.fillRect(0, 0, w, h);
        ctx.lineWidth = 1.1; ctx.shadowBlur = 6;
        var steps = Math.round(10 * dt / 16), q;
        ctx.beginPath();
        for (var i = 0; i < steps; i++) {
          T += .018; q = at(T);
          if (prev) { ctx.moveTo(prev[0], prev[1]); ctx.lineTo(q[0], q[1]); }
          prev = q;
        }
        var c = along(hue + T / 900, .7);
        ctx.strokeStyle = c; ctx.shadowColor = c; ctx.stroke(); ctx.shadowBlur = 0;
        if (T > 1500) { reset(); ctx.fillStyle = BG; ctx.fillRect(0, 0, w, h); }
      } };
    },

    aurora: function (w, h) {
      var layers = Array.from({ length: 5 }, function (_, i) {
        return { base: h * rnd(.25, .55), thick: h * rnd(.18, .34), c: PAL[i % PAL.length],
          waves: Array.from({ length: 3 }, function () { return { f: rnd(.0015, .006), s: rnd(-.00025, .00025), a: h * rnd(.02, .08) }; }) };
      });
      var stars = Array.from({ length: 120 }, function () { return [rnd(0, w), rnd(0, h), rnd(.4, 1.3)]; });
      return { draw: function (ctx, t) {
        ctx.globalCompositeOperation = "source-over";
        ctx.fillStyle = BG; ctx.fillRect(0, 0, w, h);
        ctx.fillStyle = rgba(PAL[3], .35);
        stars.forEach(function (s) { ctx.beginPath(); ctx.arc(s[0], s[1], s[2], 0, 6.2832); ctx.fill(); });
        ctx.globalCompositeOperation = "lighter";
        layers.forEach(function (L) {
          var y = function (x) { return L.base + L.waves.reduce(function (s, v) { return s + Math.sin(x * v.f + t * v.s) * v.a; }, 0); };
          var th = function (x) { return L.thick * (.6 + .4 * Math.sin(x * .002 + t * .0002 + L.base)); };
          var x;
          // Past both edges, so no band ends in a visible notch.
          ctx.beginPath(); ctx.moveTo(-14, y(-14));
          for (x = 0; x <= w + 14; x += 14) ctx.lineTo(x, y(x));
          for (x -= 14; x >= -14; x -= 14) ctx.lineTo(x, y(x) + th(x));
          ctx.closePath();
          var top = L.base - h * .2, g = ctx.createLinearGradient(0, top, 0, top + L.thick + h * .4);
          g.addColorStop(0, rgba(L.c, 0)); g.addColorStop(.35, rgba(L.c, .22)); g.addColorStop(1, rgba(L.c, 0));
          ctx.fillStyle = g; ctx.fill();
        });
        ctx.globalCompositeOperation = "source-over";
      } };
    },

    drops: function (w, h) {
      var drops = [], nextAt = 0;
      return { draw: function (ctx, t) {
        if (t > nextAt) {
          drops.push({ x: rnd(w * .05, w * .95), y: rnd(h * .1, h * .9), t0: t, c: pick(PAL), max: rnd(180, 360) });
          nextAt = t + rnd(500, 1400);
        }
        ctx.fillStyle = BG; ctx.fillRect(0, 0, w, h);
        ctx.lineWidth = 1.3;
        for (var i = drops.length - 1; i >= 0; i--) {
          var d = drops[i], age = (t - d.t0) * .045;
          if (age > d.max + 90) { drops.splice(i, 1); continue; }
          for (var k = 0; k < 4; k++) {
            var r = age - k * 28;
            if (r <= 0 || r > d.max) continue;
            ctx.strokeStyle = rgba(d.c, (1 - r / d.max) * .7 * (1 - k * .2));
            ctx.beginPath(); ctx.ellipse(d.x, d.y, r, r * .42, 0, 0, 6.2832); ctx.stroke();
          }
        }
      } };
    },

    journey: function (w, h) {
      var n = 520, cx = w / 2, cy = h / 2, F = Math.max(w, h) * .5, first = true;
      var spawn = function (s, z) { s.x = rnd(-1, 1); s.y = rnd(-1, 1); s.z = z === undefined ? rnd(.2, 1) : z; s.c = pick(PAL); s.px = null; return s; };
      var st = Array.from({ length: n }, function () { return spawn({}); });
      return { draw: function (ctx, t, dt) {
        if (first) { ctx.fillStyle = BG; ctx.fillRect(0, 0, w, h); first = false; }
        ctx.fillStyle = rgba(BG, .22); ctx.fillRect(0, 0, w, h);
        var rot = t * .00003, cr = Math.cos(rot), sr = Math.sin(rot);
        ctx.lineWidth = 1.4;
        st.forEach(function (s) {
          s.z -= .00009 * dt;
          var x = (s.x * cr - s.y * sr) / s.z * F + cx, y = (s.x * sr + s.y * cr) / s.z * F + cy;
          if (s.z < .02 || x < -50 || x > w + 50 || y < -50 || y > h + 50) { spawn(s, 1); return; }
          if (s.px !== null) {
            ctx.strokeStyle = rgba(s.c, Math.min(1, (1 - s.z) * 1.3));
            ctx.beginPath(); ctx.moveTo(s.px, s.py); ctx.lineTo(x, y); ctx.stroke();
          }
          s.px = x; s.py = y;
        });
      } };
    }
  };
  var KEYS = Object.keys(SCENES);

  var hud = null, ticker = 0, host = null, layers = [], front = 0, current = null, since = 0, raf = 0, last = 0, fading = 0, W = 0, H = 0;
  var still = matchMedia("(prefers-reduced-motion: reduce)").matches;

  function size() {
    var dpr = Math.min(devicePixelRatio || 1, 1.5);
    W = innerWidth; H = innerHeight;
    layers.forEach(function (L) {
      L.cv.width = Math.round(W * dpr); L.cv.height = Math.round(H * dpr);
      L.ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      if (L.key) L.scene = SCENES[L.key](W, H);
    });
    if (still) freeze();
  }
  // freeze draws a still frame: a scene with trails needs a few seconds of
  // them to show what it is.
  function freeze() {
    layers.forEach(function (L) {
      if (!L.scene) return;
      for (var t = 0; t < 3000; t += 16) L.scene.draw(L.ctx, t, 16);
    });
  }
  function show(key) {
    clearTimeout(fading);
    var old = layers[front], neu = layers[1 - front];
    neu.key = key; neu.scene = SCENES[key](W, H);
    neu.cv.style.transition = "none"; neu.cv.style.opacity = 0; neu.cv.style.zIndex = 2;
    old.cv.style.zIndex = 1;
    neu.cv.getBoundingClientRect();
    neu.cv.style.transition = "opacity " + FADE + "ms"; neu.cv.style.opacity = 1;
    fading = setTimeout(function () { old.scene = null; old.key = null; old.cv.style.opacity = 0; }, FADE + 200);
    front = 1 - front; current = key; since = performance.now();
    if (still) { neu.cv.style.transition = "none"; freeze(); }
  }
  function loop(now) {
    var dt = Math.min(now - last, 50);
    last = now;
    if (now - since > EVERY) show(pick(KEYS.filter(function (k) { return k !== current; })));
    layers.forEach(function (L) { if (L.scene) L.scene.draw(L.ctx, now, dt); });
    raf = requestAnimationFrame(loop);
  }
  function move(e) { pointer.x = e.clientX; pointer.y = e.clientY; }

  window.__mdlivePause = {
    // start fills el (the veil) with a scene in cfg's colours, and the logo
    // the page shows on its dark ground, at the corner.
    start: function (el, cfg) {
      this.stop();
      host = el; BG = cfg.bg; PAL = cfg.pal;
      host.style.background = BG;
      layers = [0, 1].map(function () {
        var cv = document.createElement("canvas");
        cv.className = "mdlive-pause-canvas";
        host.appendChild(cv);
        return { cv: cv, ctx: cv.getContext("2d"), key: null, scene: null };
      });
      var logo = document.querySelector(".mdlive-logo img.mdlive-dark");
      if (logo) {
        var img = logo.cloneNode();
        img.classList.add("mdlive-pause-logo");
        host.appendChild(img);
      }
      // The time and the day at the centre, haloed in the brand's colours,
      // dated in the page's language: a pause tells the room how long.
      hud = document.createElement("div");
      hud.className = "mdlive-pause-hud";
      hud.style.setProperty("--mdlive-glow1", rgba(PAL[0], .55));
      hud.style.setProperty("--mdlive-glow2", rgba(PAL[2], .35));
      hud.innerHTML = '<div class="mdlive-pause-clock"></div><div class="mdlive-pause-date"></div>';
      host.appendChild(hud);
      var lang = document.documentElement.lang || undefined;
      var tick = function () {
        var d = new Date();
        hud.firstChild.textContent = d.toLocaleTimeString(lang, { hour: "2-digit", minute: "2-digit" });
        hud.lastChild.textContent = d.toLocaleDateString(lang, { weekday: "long", day: "numeric", month: "long" });
      };
      tick();
      ticker = setInterval(tick, 1000);
      size();
      show(pick(KEYS));
      host.addEventListener("pointermove", move);
      addEventListener("resize", size);
      if (!still) { last = performance.now(); raf = requestAnimationFrame(loop); }
    },
    stop: function () {
      cancelAnimationFrame(raf); clearTimeout(fading); clearInterval(ticker);
      if (host) {
        host.removeEventListener("pointermove", move);
        host.querySelectorAll(".mdlive-pause-canvas, .mdlive-pause-logo, .mdlive-pause-hud").forEach(function (n) { n.remove(); });
      }
      removeEventListener("resize", size);
      host = null; layers = []; current = null; pointer.x = pointer.y = -1e4;
    }
  };
})();
</script>
<style>
.mdlive-pause-canvas { position: absolute; inset: 0; width: 100%; height: 100%; opacity: 0; }
.mdlive-pause-hud { position: absolute; inset: 0; display: grid; place-content: center; text-align: center; pointer-events: none; z-index: 3; color: #e6edf7; }
.mdlive-pause-clock { font-size: clamp(56px, 9vw, 140px); font-weight: 200; letter-spacing: .08em; line-height: 1.1;
  font-variant-numeric: tabular-nums; text-shadow: 0 0 14px var(--mdlive-glow1), 0 0 48px var(--mdlive-glow2); }
.mdlive-pause-date { margin-top: .4em; font-size: clamp(14px, 1.4vw, 22px); letter-spacing: .3em; text-transform: uppercase;
  color: #c9d1d9; text-shadow: 0 0 3px #000, 0 0 8px #000, 0 0 16px #000, 0 0 28px #000; }
.mdlive-pause-logo { position: absolute; right: 2.2rem; bottom: 1.8rem; height: 44px; width: auto; z-index: 3; opacity: .92; }
</style>

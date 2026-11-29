<script>
// mdlive: every table of three rows or more sorts by any column, and one of
// more than ten rows gets a search box. The table is the one Quarto wrote;
// this only reorders and hides its rows, so a page whose script failed still
// reads every row.
(function () {
  var cfg = JSON.parse(document.getElementById("mdlive-table-config").textContent);
  var T = cfg.words;
  var collator = new Intl.Collator(cfg.lang || undefined, { numeric: true, sensitivity: "base" });
  var fold = function (s) { return s.normalize("NFD").replace(/[̀-ͯ]/g, "").toLowerCase(); };

  // num reads a cell as the page's language writes numbers: "1.234,5 €" in
  // Spanish. A unit or a sign after the number is allowed, words are not.
  function num(s) {
    s = s.replace(/[\s  ]/g, "").replace(/^[−–]/, "-");
    if (cfg.thousands.trim()) s = s.split(cfg.thousands).join("");
    if (cfg.decimal !== ".") s = s.split(cfg.decimal).join(".");
    var m = s.match(/^([-+]?)[$€£]?(\d+(?:\.\d+)?|\.\d+)(?:%|‰|€|\$|£|[A-Za-zµ°/²³]{1,8})?$/);
    return m ? parseFloat(m[1] + m[2]) : NaN;
  }
  var blank = function (s) { return s === "" || s === "—" || s === "–" || s === "-"; };

  function enhance(table) {
    var head = table.tHead && table.tHead.rows[table.tHead.rows.length - 1];
    var body = table.tBodies[0];
    if (!head || !body || table.tBodies.length > 1) return;
    var rows = [].slice.call(body.rows);
    // A spanning cell ties rows together; reordering would tear it.
    if (rows.some(function (r) { return [].some.call(r.cells, function (c) { return c.rowSpan > 1 || c.colSpan > 1; }); })) return;
    // A total row (its first cell all bold: mdbrand's **Total**) stays last.
    var total = null, last = rows[rows.length - 1];
    if (last && last.cells[0]) {
      var c0 = last.cells[0], strong = c0.querySelector("strong, b");
      if (strong && strong.textContent.trim() !== "" && strong.textContent.trim() === c0.textContent.trim()) total = rows.pop();
    }
    if (rows.length < 3) return;
    var text = rows.map(function (r) { return [].map.call(r.cells, function (c) { return c.textContent.trim(); }); });
    var hay = text.map(function (t) { return fold(t.join(" ")); });
    var ncol = head.cells.length;
    var numeric = [];
    for (var c = 0; c < ncol; c++) {
      var vals = text.map(function (t) { return t[c] || ""; }).filter(function (v) { return !blank(v); });
      numeric[c] = vals.length > 0 && vals.every(function (v) { return !isNaN(num(v)); });
    }

    var q = van.state(""), col = van.state(-1), dir = van.state(0), shown = van.state(rows.length);

    [].forEach.call(head.cells, function (th, i) {
      var b = van.tags.button({ type: "button", class: "mdlive-sort", onclick: function () {
        // ascending, descending, then the source's order
        if (col.val !== i) { col.val = i; dir.val = 1; }
        else if (dir.val === 1) dir.val = -1;
        else { dir.val = 0; col.val = -1; }
      } });
      while (th.firstChild) b.appendChild(th.firstChild);
      th.appendChild(b);
      van.derive(function () {
        var s = col.val === i ? (dir.val === 1 ? "ascending" : "descending") : "none";
        th.setAttribute("aria-sort", s);
        b.title = T.sort + " " + b.textContent.trim();
      });
    });

    van.derive(function () {
      var c = col.val, d = dir.val, order = rows.map(function (_, k) { return k; });
      if (c >= 0) {
        order.sort(function (a, b) {
          var x = text[a][c] || "", y = text[b][c] || "";
          // An empty cell goes last whichever way the column runs.
          if (blank(x) || blank(y)) return blank(x) - blank(y) || a - b;
          var r = numeric[c] ? num(x) - num(y) : collator.compare(x, y);
          return r * d || a - b;
        });
      }
      order.forEach(function (k) { body.appendChild(rows[k]); });
      if (total) body.appendChild(total);
    });

    if (rows.length > 10) {
      van.derive(function () {
        var words = fold(q.val).split(/\s+/).filter(Boolean), n = 0;
        rows.forEach(function (r, k) {
          var hit = words.every(function (w) { return hay[k].indexOf(w) >= 0; });
          r.hidden = !hit;
          n += hit;
        });
        // A total of every row, beside a few of them, would mislead.
        if (total) total.hidden = words.length > 0;
        shown.val = n;
      });
      var input = van.tags.input({
        type: "search", class: "form-control form-control-sm mdlive-search",
        placeholder: T.search, "aria-label": T.search,
        oninput: function (e) { q.val = e.target.value; }
      });
      var bar = van.tags.div({ class: "mdlive-table-bar" }, input,
        van.tags.span({ class: "mdlive-count", "aria-live": "polite" },
          function () { return T.rows.replace("{n}", shown.val).replace("{m}", rows.length); }));
      var box = table.closest(".mdlive-table") || table;
      box.parentNode.insertBefore(bar, box);
    }
    table.dataset.mdliveSortable = "1";
  }

  function start() { document.querySelectorAll("main table").forEach(enhance); }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();
})();
</script>
<style>
.mdlive-sort { all: unset; cursor: pointer; display: inline; }
.mdlive-sort:focus-visible { outline: 2px solid var(--mdlive-brand); outline-offset: 2px; }
th[aria-sort] .mdlive-sort::after { content: "\2195"; margin-left: .3em; color: var(--mdlive-muted); font-weight: normal; }
th[aria-sort=ascending] .mdlive-sort::after { content: "\2191"; color: var(--mdlive-brand); }
th[aria-sort=descending] .mdlive-sort::after { content: "\2193"; color: var(--mdlive-brand); }
.mdlive-table-bar { display: flex; gap: .75rem; align-items: center; margin: 1rem 0 .5rem; flex-wrap: wrap; }
.mdlive-search { max-width: 18rem; }
.mdlive-count { color: var(--mdlive-muted); font-size: .9em; }
</style>

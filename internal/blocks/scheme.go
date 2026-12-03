package blocks

// SchemeScript remembers the theme the reader chose and opens every mdlive
// page in it. Quarto remembers it only over HTTP: from disk (file://) it
// keeps it in a variable, so a reload, serve's on every save, or the next
// page went back to dark. A reader who never chose gets the default.
// It runs at the end of the body, after Quarto's own theme script has set
// the default and before any chart draws, so nothing is drawn twice.
const SchemeScript = `<script>
(function () {
  var KEY = "mdlive-scheme";
  function dark() { return document.body.classList.contains("quarto-dark"); }
  var want = null;
  // Storage may be off (a private window, a policy): the page then opens in
  // its default, as before.
  try { want = localStorage.getItem(KEY); } catch (e) { /* no storage */ }
  if ((want === "dark" || want === "light") && (want === "dark") !== dark() && window.quartoToggleColorScheme) {
    window.quartoToggleColorScheme();
  }
  var last = dark();
  new MutationObserver(function () {
    if (dark() === last) return;
    last = dark();
    try { localStorage.setItem(KEY, last ? "dark" : "light"); } catch (e) { /* no storage */ }
  }).observe(document.body, { attributes: true, attributeFilter: ["class"] });
})();
</script>
`

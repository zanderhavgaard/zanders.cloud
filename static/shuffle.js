// The "change theme" link on every page. Without JavaScript it goes to the next theme in turn
// (its href); with it, to a random one other than this. Also remembers this theme, so the
// front page's random pick can avoid showing it again straight away, and the last few themes, for
// "Recently visited" in the gallery. None of it leaves the browser.
(function () {
  var root = document.documentElement;
  var themes = (root.dataset.themes || "").split(" ").filter(Boolean);
  var current = root.dataset.theme;
  try {
    localStorage.setItem("zc-theme", current);
    var visits = (localStorage.getItem("zc-visits") || "").split(" ").filter(function (t) { return t && t !== current; });
    localStorage.setItem("zc-visits", [current].concat(visits).slice(0, 5).join(" "));
  } catch (e) {}

  document.addEventListener("click", function (e) {
    var link = e.target.closest("[data-shuffle]");
    // Leave modified clicks (new tab, new window) to the browser.
    if (!link || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    var pool = themes.filter(function (t) { return t !== current; });
    if (!pool.length) return;
    e.preventDefault();
    location.href = "/" + pool[Math.floor(Math.random() * pool.length)] + "/";
  });
})();

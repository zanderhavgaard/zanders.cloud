// The gallery's search, favourites, recent visits and big preview. Without this it's a long list of
// links with small previews, which works too.
(function () {
  var $ = function (s) { return document.querySelector(s); };
  var all = [].slice.call(document.querySelectorAll(".services li"));
  var byTheme = {};
  all.forEach(function (li) { byTheme[li.dataset.theme] = li; });
  function name(li) { return li.querySelector("h3 a").textContent; }
  function load(key) {
    try { return (localStorage.getItem(key) || "").split(" ").filter(function (t) { return byTheme[t]; }); } catch (e) { return []; }
  }
  // A row of links to themes; hidden when there are none.
  function row(box, themes) {
    var ul = box.querySelector("ul");
    ul.textContent = "";
    themes.forEach(function (t) {
      var li = document.createElement("li"), a = document.createElement("a");
      a.href = "/" + t + "/";
      a.textContent = name(byTheme[t]);
      a.title = t;
      li.appendChild(a);
      ul.appendChild(li);
    });
    box.hidden = !themes.length;
  }

  // The big preview follows the mouse and the keyboard. A new iframe each time, because changing the
  // src of one adds to the browser's history and breaks its Back button.
  var look = $("#look"), big = look.querySelector(".preview"), room = matchMedia("(hover: hover) and (min-width: 1100px)");
  var shown = null, timer = 0;
  function show(li, now) {
    if (!li || li === shown || !room.matches) return;
    clearTimeout(timer);
    timer = setTimeout(function () {
      if (shown) shown.classList.remove("on");
      shown = li;
      li.classList.add("on");
      var t = li.dataset.theme, f = li.querySelector("iframe").cloneNode();
      f.loading = "eager";
      big.textContent = "";
      big.appendChild(f);
      look.querySelector("h2").textContent = name(li);
      look.querySelector(".theme").textContent = t;
      look.querySelector(".zrn").textContent = "zrn:theme:cph-homelab-1:0042:" + t;
    }, now ? 0 : 120);
  }
  all.forEach(function (li) {
    li.addEventListener("mouseenter", function () { show(li); });
    li.addEventListener("mouseleave", function () { clearTimeout(timer); });
    li.addEventListener("focusin", function () { show(li); });
  });

  // Favourites.
  var pins = load("zc-pins");
  function star(li, button) {
    var on = pins.indexOf(li.dataset.theme) >= 0;
    button.setAttribute("aria-pressed", String(on));
    button.textContent = on ? "\u2605" : "\u2606";
  }
  all.forEach(function (li) {
    var button = document.createElement("button");
    button.type = "button";
    button.className = "star";
    button.setAttribute("aria-label", "Favourite: " + name(li));
    button.addEventListener("click", function () {
      var t = li.dataset.theme, i = pins.indexOf(t);
      if (i < 0) pins.push(t); else pins.splice(i, 1);
      try { localStorage.setItem("zc-pins", pins.join(" ")); } catch (e) {}
      star(li, button);
      row($("#pins"), pins);
    });
    star(li, button);
    li.appendChild(button);
  });

  // Also when coming back with the Back button, which may show this page as it was left.
  function refresh() { row($("#recent"), load("zc-visits")); }
  addEventListener("pageshow", refresh);
  refresh();
  row($("#pins"), pins);

  // The search. Every word has to be somewhere in a service's name, theme, description, category or words.
  var form = $("#find"), input = $("#search"), found = $("#found");
  form.hidden = false;
  all.forEach(function (li) {
    li.hay = [li.querySelector(".what").textContent, li.dataset.words, li.closest("section").querySelector("h2").textContent].join(" ").toLowerCase();
  });
  function matches() { return all.filter(function (li) { return !li.hidden; }); }
  function search() {
    var typed = input.value.trim(), words = typed.toLowerCase().split(/\s+/).filter(Boolean);
    all.forEach(function (li) { li.hidden = !words.every(function (w) { return li.hay.indexOf(w) >= 0; }); });
    [].forEach.call(document.querySelectorAll(".services section"), function (s) { s.hidden = !s.querySelector("li:not([hidden])"); });
    var n = matches().length;
    if (!typed) found.textContent = "";
    else if (!n) found.textContent = "No services match \u201c" + typed + "\u201d. Have you tried another region?";
    else found.textContent = (/^dns$/i.test(typed) ? "It was DNS. " : "") + n + (n === 1 ? " service matches. Press Enter to launch it." : " services match. Press Enter to launch the first.");
    show(matches()[0], true);
  }
  input.addEventListener("input", search);
  form.addEventListener("submit", function (e) {
    e.preventDefault();
    var first = matches()[0];
    if (input.value.trim() && first) location.href = "/" + first.dataset.theme + "/";
  });
  addEventListener("keydown", function (e) {
    if (e.key === "Escape") [].forEach.call(document.querySelectorAll(".menu[open]"), function (m) { m.open = false; });
    if (e.key !== "/" || e.ctrlKey || e.metaKey || e.altKey || /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName)) return;
    e.preventDefault();
    input.focus();
  });
  search();

  // The menus in the top bar: one open at a time, and closed by clicking elsewhere.
  document.addEventListener("click", function (e) {
    [].forEach.call(document.querySelectorAll(".menu[open]"), function (m) { if (!m.contains(e.target)) m.open = false; });
  });

  // Dark mode. The mode itself is set in _gallery.html, before the page is first drawn.
  var root = document.documentElement, mode = $("#mode");
  function dark() { return root.dataset.mode === "dark"; }
  mode.hidden = false;
  mode.setAttribute("aria-pressed", String(dark()));
  mode.addEventListener("click", function () {
    root.dataset.mode = dark() ? "light" : "dark";
    mode.setAttribute("aria-pressed", String(dark()));
    try { localStorage.setItem("zc-mode", root.dataset.mode); } catch (e) {}
  });

  // The gateway.
  var nat = $("#nat"), tries = 0, excuses = [
    "DependencyViolation: the gateway is in use by another gateway.",
    "DependencyViolation: the other gateway is in use by this one.",
    "Deleted. A new one has been created to replace it.",
    "Your support plan does not include deleting things."
  ];
  nat.hidden = false;
  nat.addEventListener("click", function () { $("#nope").textContent = excuses[tries++ % excuses.length]; });

  // Copying needs a browser that allows it.
  var copy = $("#copy");
  if (navigator.clipboard) {
    copy.hidden = false;
    copy.addEventListener("click", function () {
      navigator.clipboard.writeText($("#curl").textContent).then(
        function () { copy.textContent = "Copied"; },
        function () { copy.textContent = "Couldn't copy"; });
      setTimeout(function () { copy.textContent = "Copy"; }, 2000);
    });
  }
})();

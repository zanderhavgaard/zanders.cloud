// Moves in on the part of the photograph that the section being read is about, in jumps, the way
// a machine from 2019 would.
(function () {
  var photo = document.getElementById("photo");
  var sections = Array.from(document.querySelectorAll("section[data-view]"));
  var still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  var JUMPS = 9, EVERY = 85; // ms
  var now = [0, 0, 1600], current = null, timer = 0;

  function show(v) {
    now = v;
    photo.setAttribute("viewBox", [v[0], v[1], v[2], v[2] * 0.625].join(" "));
    [["zm", 1600 / v[2] * 100], ["ns", v[1]], ["ew", v[0]]].forEach(function (r) {
      document.getElementById(r[0]).textContent = String(Math.round(r[1])).padStart(4, "0");
    });
  }

  function enhance(to) {
    clearInterval(timer);
    if (still) return show(to);
    var from = now, n = 0;
    timer = setInterval(function () {
      n++;
      var t = n / JUMPS;
      // The width changes by the same factor in every jump, and the corner keeps up with it.
      var w = from[2] * Math.pow(to[2] / from[2], t);
      var k = Math.abs(to[2] - from[2]) < 1 ? t : (w - from[2]) / (to[2] - from[2]);
      show(n >= JUMPS ? to : [from[0] + (to[0] - from[0]) * k, from[1] + (to[1] - from[1]) * k, w]);
      if (n >= JUMPS) clearInterval(timer);
    }, EVERY);
  }

  function look() {
    var line = innerHeight * 0.62, pick = sections[0];
    sections.forEach(function (s) { if (s.getBoundingClientRect().top < line) pick = s; });
    if (pick === current) return;
    if (current) current.classList.remove("on");
    current = pick;
    pick.classList.add("on");
    enhance(pick.dataset.view.split(" ").map(Number));
  }

  addEventListener("scroll", look, { passive: true });
  addEventListener("resize", look);
  look();
})();

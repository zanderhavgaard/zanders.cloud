// The road, the traveller who keeps up with your scrolling, the doors, the ring, and the fire.
(function () {
  var NS = "http://www.w3.org/2000/svg", root = document.documentElement;
  var map = document.getElementById("map");
  var still = matchMedia("(prefers-reduced-motion: reduce)").matches;

  // The road: a smooth line through every visible .way marker, from top to bottom.
  var road = document.createElementNS(NS, "svg"), lines = {};
  road.id = "road";
  road.setAttribute("aria-hidden", "true");
  ["edge", "bed", "trod"].forEach(function (c) {
    lines[c] = document.createElementNS(NS, "path");
    lines[c].setAttribute("class", c);
    road.appendChild(lines[c]);
  });
  map.appendChild(road);

  var walker = document.createElement("button");
  walker.id = "walker";
  walker.type = "button";
  walker.setAttribute("aria-label", "Put the ring on");
  walker.setAttribute("aria-pressed", "false");
  walker.innerHTML = '<svg viewBox="0 0 64 76" aria-hidden="true"><path d="M22 60 v9 M38 60 v9" stroke="#e9b98a" stroke-width="7"/><path d="M18 72 h13 M34 72 h13" stroke="#7a4a22" stroke-width="7" stroke-linecap="round"/><path d="M8 30 q-6 14 0 24 l12 2 V28 Z" fill="#7a4a22"/><path d="M5 36 h-3 M1 30 v20" stroke="#3b3f45" stroke-width="3"/><path d="M18 26 Q30 20 42 26 L50 62 H12 Z" fill="#2d6b34"/><path d="M30 26 L42 26 L50 62 H34 Z" fill="#225428"/><path d="M42 40 l12 4" stroke="#e9b98a" stroke-width="6" stroke-linecap="round"/><path d="M55 20 V72" stroke="#5b3420" stroke-width="4" stroke-linecap="round"/><circle cx="31" cy="17" r="11" fill="#f3c79a"/><path d="M19 18 q-3 -14 9 -16 q14 -2 15 10 q-6 -5 -11 -3 q-6 0 -7 9 Z" fill="#5b3420" stroke="#5b3420" stroke-width="3" stroke-linejoin="round"/><circle cx="37" cy="17" r="1.8" fill="#17100f"/><circle cx="31" cy="29" r="4" fill="none" stroke="#ffc928" stroke-width="2.5"/></svg><span aria-hidden="true">What have I got in my pocket?</span>';
  map.appendChild(walker);

  var table = [], first = 0, last = 1, at = null, frame = 0;
  function survey() {
    var o = map.getBoundingClientRect();
    var pts = [].filter.call(map.querySelectorAll(".way"), function (w) { return w.offsetParent; }).map(function (w) {
      var r = w.getBoundingClientRect();
      return [r.left - o.left, r.top - o.top];
    }).sort(function (a, b) { return a[1] - b[1]; });
    if (pts.length < 2) return;
    var d = "M" + pts[0];
    for (var i = 1; i < pts.length; i++) {
      var a = pts[i - 1], b = pts[i], mid = (a[1] + b[1]) / 2;
      d += "C" + [a[0], mid, b[0], mid, b[0], b[1]].join(" ");
    }
    for (var c in lines) lines[c].setAttribute("d", d);
    var total = lines.bed.getTotalLength();
    table = [];
    for (var l = 0; l < total; l += 8) { var p = lines.bed.getPointAtLength(l); table.push([p.x, p.y, l]); }
    first = pts[0][1];
    last = pts[pts.length - 1][1];
    at = null;
    walk();
  }
  // From one end of the road to the other, as the page goes from top to bottom.
  function goal() {
    var max = root.scrollHeight - innerHeight;
    var y = first + (last - first) * (max > 0 ? Math.min(1, Math.max(0, scrollY / max)) : 0);
    var lo = 0, hi = table.length - 1;
    while (lo < hi) { var m = (lo + hi) >> 1; if (table[m][1] < y) lo = m + 1; else hi = m; }
    return lo;
  }
  function walk() {
    cancelAnimationFrame(frame);
    if (!table.length) return;
    var to = goal();
    if (at === null || still || Math.abs(to - at) < 0.5) at = to;
    else {
      at += (to - at) * 0.14;
      frame = requestAnimationFrame(walk);
    }
    var i = Math.round(at), p = table[i], q = table[Math.min(table.length - 1, i + 4)];
    if (q[0] !== p[0] && to !== i) walker.classList.toggle("left", (q[0] < p[0]) === (to >= at));
    walker.classList.toggle("off", i > 6);
    walker.style.transform = "translate(" + p[0] + "px," + (p[1] - (still || to === at ? 0 : Math.abs(Math.sin(at / 2)) * 5)) + "px)";
    // Red dashes as far as the traveller has come, then one gap for the rest.
    lines.trod.setAttribute("stroke-dasharray", new Array(Math.floor(p[2] / 24) + 1).join("14 10 ") + "0 99999");
  }
  new ResizeObserver(survey).observe(map);
  addEventListener("scroll", walk, { passive: true });

  // The ring makes you invisible, except to the one you'd rather not meet.
  var eye = document.createElement("div");
  eye.id = "eye";
  eye.innerHTML = '<svg viewBox="0 0 400 200" aria-hidden="true"><path d="M4 100 Q200 -86 396 100 Q200 286 4 100 Z" fill="#c22a0c"/><path d="M40 100 Q200 -50 360 100 Q200 250 40 100 Z" fill="#ff7a1f"/><path d="M96 100 Q200 4 304 100 Q200 196 96 100 Z" fill="#ffd34d"/><path d="M200 26 Q226 100 200 174 Q174 100 200 26 Z" fill="#0a0606"/></svg><p role="status"></p>';
  document.body.appendChild(eye);
  function wear(on) {
    if (root.classList.contains("worn") === on) return;
    root.classList.toggle("worn", on);
    walker.setAttribute("aria-pressed", String(on));
    eye.querySelector("p").textContent = on ? "It sees you. Take it off!" : "";
  }
  walker.addEventListener("click", function (e) { e.stopPropagation(); wear(!root.classList.contains("worn")); });
  document.addEventListener("click", function () { wear(false); });
  addEventListener("keydown", function (e) { if (e.key === "Escape") wear(false); });

  // The doors.
  var form = document.getElementById("speak"), word = document.getElementById("word");
  var reply = document.getElementById("reply"), gateway = document.getElementById("gateway"), inside = document.getElementById("inside");
  var button = form.querySelector("button"), tries = 0;
  var wrong = ["The doors don't move. Read the sign again, slowly.", "Nothing. Something in the lake looks interested.", "Still shut. The password is right there in the heading."];
  form.hidden = false;
  form.addEventListener("submit", function (e) {
    e.preventDefault();
    if (gateway.classList.contains("ajar")) {
      gateway.classList.remove("ajar");
      setTimeout(function () { if (!gateway.classList.contains("ajar")) inside.hidden = true; }, still ? 0 : 1600);
      button.textContent = "Speak";
      word.value = "";
      reply.textContent = "Good idea.";
      return;
    }
    var said = word.value.trim().toLowerCase().replace(/[^a-z0-9 ]/g, "");
    if (/^(friend|mellon|ven)$/.test(said)) {
      inside.hidden = false;
      gateway.classList.add("ajar");
      button.textContent = "Close them";
      reply.textContent = "The doors swing open. The last visitors left a note.";
    } else if (!said) reply.textContent = "You say nothing. The doors say nothing back.";
    else if (/^(admin|root|password|hunter2|1234*5*6*)$/.test(said)) reply.textContent = "These doors are older than that password, but only just.";
    else reply.textContent = wrong[tries++ % wrong.length];
  });

  // Into the fire, and then shuffle.js as usual.
  var ring = document.getElementById("ring"), gone = false;
  ring.addEventListener("click", function (e) {
    if (gone || still || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    e.stopPropagation();
    if (ring.classList.contains("falling")) return;
    var band = ring.querySelector("svg"), a = band.getBoundingClientRect(), b = document.getElementById("crater").getBoundingClientRect();
    ring.classList.add("falling");
    band.style.transform = "translate(" + (b.left - a.left - a.width / 2) + "px," + (b.top - a.top - a.height / 2) + "px) rotate(300deg) scale(0.12)";
    setTimeout(function () { gone = true; ring.click(); gone = false; }, 1250);
  });
  addEventListener("pageshow", function (e) {
    if (e.persisted) { ring.classList.remove("falling"); ring.querySelector("svg").style.transform = ""; }
  });
})();

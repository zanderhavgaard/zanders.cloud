// Grows the bonsai: first the one in the page, from the pot up, and then, one by one, new ones
// that are never the same, the way the cbonsai program does it. Shaking it drops some leaves.
(function () {
  var pre = document.getElementById("tree");
  var W = 60, H = 26, SOIL = 17, FOOT = 29; // the trunk starts on row SOIL, around column FOOT
  var seasons = ["spring", "summer", "autumn", "moonlight"], season = 0;
  var still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  var run = 0; // whatever is animating stops when this moves on

  var first = pre.textContent.split("\n");
  var cells = [];
  pre.textContent = "";
  for (var y = 0; y < H; y++) {
    for (var x = 0; x < W; x++) {
      var i = document.createElement("i");
      i.textContent = " ";
      pre.append(i);
      cells.push(i);
    }
    pre.append("\n");
  }

  function put(x, y, ch, fallen) {
    if (x < 0 || y < 0 || x >= W || y >= H) return;
    var c = cells[y * W + x];
    c.textContent = ch;
    c.className = ch === "&" ? (fallen ? "leaf fallen" : "leaf") : "";
  }

  // Draws steps, [x, y, character] in the order they grow, in about the given time.
  function grow(steps, ms) {
    var mine = ++run, start = performance.now(), n = 0;
    cells.forEach(function (c) { c.textContent = " "; c.className = ""; });
    (function frame(now) {
      if (mine !== run) return;
      var upTo = still ? steps.length : Math.min(steps.length, Math.ceil(steps.length * Math.max(0, now - start) / ms));
      for (; n < upTo; n++) put(steps[n][0], steps[n][1], steps[n][2]);
      if (n < steps.length) requestAnimationFrame(frame);
    })(start);
  }

  // The tree in the page, ordered by how far each character is from the pot; leaves come late.
  function pageTree() {
    var steps = [];
    first.forEach(function (line, y) {
      Array.from(line).forEach(function (ch, x) {
        if (ch !== " ") steps.push([x, y, ch, Math.hypot((x - FOOT) / 2, SOIL - y) + (ch === "&" ? 7 : 0) + Math.random()]);
      });
    });
    return steps.sort(function (a, b) { return a[3] - b[3]; });
  }

  function dice(n) { return Math.floor(Math.random() * n); }
  function one(s) { return s[dice(s.length)]; }

  // A random tree. Branches wander, split off more branches, and end in leaves.
  function randomTree() {
    var steps = [], EVERY = 5, side = dice(2);

    function move(kind, age, life) {
      var d = dice(10);
      if (kind === "trunk") {
        if (age <= 2 || life < 4) return [dice(3) - 1, 0];
        if (age < EVERY * 3) return [d < 1 ? -2 : d < 4 ? -1 : d < 6 ? 0 : d < 9 ? 1 : 2, age % 2 ? 0 : -1];
        return [dice(3) - 1, d > 2 ? -1 : 0];
      }
      if (kind === "left" || kind === "right") {
        var out = d < 2 ? 2 : d < 6 ? 1 : d < 9 ? 0 : -1;
        d = dice(10);
        return [kind === "left" ? -out : out, d < 2 ? -1 : d < 8 ? 0 : 1];
      }
      if (kind === "dying") return [dice(7) - 3, d < 2 ? -1 : d < 9 ? 0 : 1];
      return [dice(3) - 1, d < 3 ? -1 : d < 7 ? 0 : 1];
    }

    function look(kind, dx, dy) {
      if (kind === "trunk") return dy === 0 ? one("/~") : dx < 0 ? one("\\|") : dx > 0 ? one("|/") : one("/|\\");
      if (kind === "left") return dy > 0 ? "\\" : dy === 0 ? one("\\_") : dx < 0 ? "\\" : one("/|");
      if (kind === "right") return dy > 0 ? "/" : dy === 0 ? one("_/") : dx > 0 ? "/" : one("\\|");
      return "&";
    }

    function branch(x, y, kind, life) {
      var whole = life, rest = EVERY;
      while (life-- > 0 && steps.length < 2500) {
        var d = move(kind, whole - life, life);
        if (d[1] > 0 && y > SOIL - 3) d[1] = 0;
        if (life < 3) branch(x, y, "dead", life);
        else if (kind !== "dying" && kind !== "dead" && life < EVERY + 2) branch(x, y, "dying", life);
        else if (kind === "trunk" && (dice(3) === 0 || life % EVERY === 0)) {
          if (dice(8) === 0 && life > 7) {
            rest = EVERY * 2;
            branch(x, y, "trunk", life + dice(5) - 2);
          } else if (rest <= 0) {
            rest = EVERY * 2;
            branch(x, y, side++ % 2 ? "left" : "right", life + EVERY);
          }
        }
        rest--;
        x += d[0];
        y += d[1];
        if (x > 16 && x < W && y >= 0 && y <= SOIL) steps.push([x, y, look(kind, d[0], d[1])]);
      }
    }

    [[-3, "/"], [-2, "/"], [-1, "~"], [0, "~"], [1, "~"], [2, "\\"]].forEach(function (s) { steps.push([FOOT + s[0], SOIL, s[1]]); });
    branch(FOOT, SOIL - 1, "trunk", 30);
    return steps;
  }

  // Leaves on the finished tree, not counting ones that something grew over later.
  function leaves(steps) {
    var seen = {};
    steps.forEach(function (s) { seen[s[0] + "," + s[1]] = s[2] === "&"; });
    return Object.values(seen).filter(Boolean).length;
  }

  function newTree() {
    var best = randomTree();
    for (var n = 0; n < 12 && leaves(best) < 130; n++) {
      var t = randomTree();
      if (leaves(t) > leaves(best)) best = t;
    }
    return best;
  }

  function shake() {
    var mine = run;
    cells.forEach(function (c, at) {
      if (c.className !== "leaf" || Math.random() > 0.3) return;
      var x = at % W, y = Math.floor(at / W), floor = 22 + dice(4), under = null;
      function settle() { put(x, floor, "&", true); }
      function fall() {
        if (mine !== run) return;
        if (under) { under[0].textContent = under[1]; under[0].className = under[2]; }
        y++;
        x = Math.max(0, Math.min(W - 1, x + dice(3) - 1));
        if (y >= floor) return settle();
        var c = cells[y * W + x];
        under = [c, c.textContent, c.className];
        // Passing behind the tree, not through it, or two falling leaves would copy each other.
        if (c.textContent === " ") put(x, y, "&", true);
        else under = null;
        setTimeout(fall, 60 + dice(50));
      }
      put(x, y, " ");
      if (still) settle();
      else setTimeout(fall, dice(700));
    });
  }

  document.getElementById("grow").addEventListener("click", function () {
    pre.classList.remove.apply(pre.classList, seasons);
    pre.classList.add(seasons[season++ % seasons.length]);
    grow(newTree(), 4500);
  });
  document.getElementById("shake").addEventListener("click", shake);
  document.querySelector(".care").hidden = false;
  grow(pageTree(), 3500);
})();

// The shot, the rebuilds, and the meeting.
(function () {
  var $ = function (id) { return document.getElementById(id); };
  var root = document.documentElement, scene = $("scene"), log = $("log"), aim = $("aim"), fire = $("fire"), after = $("after");
  var still = matchMedia("(prefers-reduced-motion: reduce)").matches;

  // The crawl ends by itself. Doing anything at all ends it sooner.
  var signs = ["pointerdown", "keydown", "wheel", "touchmove", "scroll"];
  function skip() {
    root.classList.remove("crawling");
    signs.forEach(function (s) { removeEventListener(s, skip); });
  }
  signs.forEach(function (s) { addEventListener(s, skip, { passive: true }); });
  $("skip").addEventListener("click", skip);
  $("crawl").addEventListener("animationend", function (e) { if (e.target === this) skip(); });

  var computer = true, misses = 0, version = 1;
  var tags = ["Port 2, open to 0.0.0.0/0", "Version 2. Same port.", "Version 3. Guess."];
  var ends = [
    ["It's gone.", "Status page updated: all systems operational, because there are no systems.", "Rebuild it, same port"],
    ["Gone again.", "It wasn't even finished. The port was, though.", "Rebuild it as a planet"],
    ["That was a planet.", "Same port. Procurement has stopped answering.", "Roll back to version 1"]
  ];
  var missed = [
    "Missed. The computer has logged it as a success.",
    "Missed again. The computer suggests more of the same.",
    "Missed. Maybe switch the computer off?"
  ];

  function aiming(on) {
    computer = on;
    aim.textContent = "Targeting computer: " + (on ? "on" : "off");
  }
  aim.addEventListener("click", function () {
    aiming(!computer);
    log.textContent = computer ? "Targeting computer on. It feels very sure of itself." : "Targeting computer off. Somebody asks if you're all right.";
  });
  function middle(el) {
    var r = el.getBoundingClientRect();
    return [r.left + r.width / 2, r.top + r.height / 2];
  }
  fire.addEventListener("click", function () {
    var hit = !computer, from = middle($("shot")), to = middle($("port"));
    var off = hit ? 0 : scene.querySelector(".target").offsetWidth * 0.13;
    var x = to[0] - from[0] - off, y = to[1] - from[1] - off;
    fire.disabled = aim.disabled = true;
    log.textContent = "Torpedo away.";
    $("shot").animate([
      { opacity: 1, transform: "none" },
      { opacity: 1, transform: "translate(" + x + "px," + y + "px) scale(" + (hit ? 0.5 : 1) + ")", offset: 0.9 },
      { opacity: 0, transform: "translate(" + x + "px," + y + "px) scale(" + (hit ? 0.2 : 3) + ")" }
    ], { duration: still ? 1 : 800, easing: "ease-in" }).onfinish = function () {
      if (hit) return boom();
      fire.disabled = aim.disabled = false;
      log.textContent = missed[Math.min(misses++, missed.length - 1)];
      fire.focus({ preventScroll: true });
    };
  });
  function boom() {
    var end = ends[version - 1];
    scene.classList.add("boom");
    log.textContent = "Port closed.";
    setTimeout(function () {
      $("gone").textContent = end[0];
      $("why").textContent = end[1];
      $("rebuild").textContent = end[2];
      after.hidden = false;
      $("gone").focus({ preventScroll: true });
    }, still ? 0 : 900);
  }
  $("rebuild").addEventListener("click", function () {
    version = version % 3 + 1;
    scene.dataset.v = version;
    scene.classList.remove("boom");
    after.hidden = true;
    $("tag").textContent = tags[version - 1];
    aiming(true);
    fire.disabled = aim.disabled = false;
    log.textContent = "Company policy has switched the targeting computer back on.";
    aim.focus({ preventScroll: true });
  });
  $("desk").hidden = false;

  // It's a blameless meeting, unless it was you.
  var meeting = $("meeting"), them = $("them"), boss = $("boss"), dns = $("dns");
  var was = [them.innerHTML, boss.innerHTML];
  dns.hidden = false;
  dns.addEventListener("click", function () {
    var saved = meeting.classList.toggle("dns");
    if (saved) {
      them.textContent = "Yes. DNS. It was DNS. Thank you.";
      boss.textContent = "It is always DNS. You may continue breathing.";
    } else {
      them.innerHTML = was[0];
      boss.innerHTML = was[1];
    }
    dns.textContent = saved ? "Admit it was the port" : "Blame DNS";
  });
})();

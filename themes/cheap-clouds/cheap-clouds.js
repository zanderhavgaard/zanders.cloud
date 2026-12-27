// Leasing, polling, the music, the button you shouldn't press, and the one that makes it all stop.
(function () {
  var root = document.documentElement, $ = function (id) { return document.getElementById(id); };
  var still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  var each = function (sel, f) { [].forEach.call(document.querySelectorAll(sel), f); };

  // The deals.
  var sold = 0, total = document.querySelectorAll(".lease").length;
  var thanks = ["Congratulations! It's your problem now.", "Sold! No refunds. No returns. No runbook.", "A fine choice! The last customer cried.", "Yours for 36 months! The cat has filed the paperwork somewhere."];
  each(".lease", function (b) {
    b.hidden = false;
    b.setAttribute("aria-label", "Lease it: " + b.parentNode.querySelector("h3").textContent);
    b.addEventListener("click", function () {
      var li = b.parentNode, on = li.classList.toggle("leased");
      sold += on ? 1 : -1;
      b.textContent = on ? "Give it back" : "LEASE IT!";
      b.setAttribute("aria-label", b.textContent + ": " + li.querySelector("h3").textContent);
      $("deal").textContent = !on ? "Returned! There is an exit fee. It's bigger than the lease." : sold === total ? "EVERYTHING leased! You are now a cloud provider. Sorry!" : thanks[(sold - 1) % thanks.length];
    });
  });

  // The poll.
  var votes = document.querySelector(".votes"), cast = 0;
  votes.hidden = false;
  votes.addEventListener("click", function (e) {
    if (e.target.tagName !== "BUTTON") return;
    cast++;
    $("poll").textContent = cast < 3 ? "Thank you! Still 100% yes." : "You can stop voting now. It was DNS.";
  });

  // The music: a square wave and sixteen steps.
  var Audio = window.AudioContext || window.webkitAudioContext, sound = null, beat = 0, step = 0;
  var tune = [60, 64, 67, 72, 71, 67, 64, 67, 65, 69, 72, 77, 74, 71, 67, 62], bass = [36, 36, 41, 43];
  function note(midi, length, type, loud) {
    var o = sound.createOscillator(), g = sound.createGain(), t = sound.currentTime;
    o.type = type;
    o.frequency.value = 440 * Math.pow(2, (midi - 69) / 12);
    g.gain.setValueAtTime(loud, t);
    g.gain.exponentialRampToValueAtTime(0.0001, t + length);
    o.connect(g).connect(sound.destination);
    o.start(t);
    o.stop(t + length);
  }
  function hush() {
    clearInterval(beat);
    beat = 0;
    $("music").textContent = "\u266b Play the music \u266b";
  }
  if (Audio) {
    $("music").hidden = false;
    $("music").addEventListener("click", function () {
      if (beat) { hush(); return; }
      sound = sound || new Audio();
      sound.resume();
      step = 0;
      beat = setInterval(function () {
        note(tune[step % 16], 0.16, "square", 0.05);
        if (step % 2 === 0) note(bass[(step >> 2) % 4] + (step % 4 ? 12 : 0), 0.2, "triangle", 0.12);
        step++;
      }, 170);
      $("music").textContent = "MAKE IT STOP!!";
    });
  }

  // The mouse, and whatever comes off it.
  var bits = ["\u2605", "$", "!", "\u2601", "0 kr."], colours = ["#ff0", "#ff4fd8", "#3cff3c", "#00e0ff", "#fff"], last = 0, dropped = 0;
  if (!still) addEventListener("pointermove", function (e) {
    if (e.pointerType !== "mouse" || root.classList.contains("boring") || e.timeStamp - last < 70) return;
    last = e.timeStamp;
    var s = document.createElement("span");
    s.className = "bit";
    s.setAttribute("aria-hidden", "true");
    s.textContent = bits[dropped % bits.length];
    s.style.cssText = "left:" + (e.clientX + 12) + "px;top:" + (e.clientY + 14) + "px;color:" + colours[dropped++ % colours.length];
    s.addEventListener("animationend", function () { s.remove(); });
    document.body.appendChild(s);
  });

  // Pressed it.
  var party = $("party"), over = 0, presses = 0;
  var scolding = ["YOU PRESSED IT!", "It says DO NOT", "The cat is furious", "Again?!"];
  function stop() {
    clearTimeout(over);
    root.classList.remove("party");
    party.textContent = "DO NOT PRESS!";
    each(".drop", function (d) { d.remove(); });
  }
  party.hidden = false;
  party.addEventListener("click", function () {
    stop();
    party.textContent = scolding[presses++ % scolding.length];
    over = setTimeout(stop, 7000);
    if (still) return;
    // Around the middle of the window, not of the page, or the top of it would swing off the screen.
    document.querySelector("main").style.transformOrigin = "50% " + (scrollY + innerHeight / 2) + "px";
    root.classList.add("party");
    var cat = document.querySelector(".cam svg");
    for (var i = 0; i < 16; i++) {
      var d = cat.cloneNode(true);
      d.setAttribute("class", "drop");
      d.removeAttribute("role");
      d.removeAttribute("aria-label");
      d.setAttribute("aria-hidden", "true");
      d.style.left = "calc(" + (i * 37 % 100) + "vw - 40px)";
      d.style.animationDelay = i * 0.2 + "s";
      document.body.appendChild(d);
    }
  });

  // For when somebody important walks past.
  var boring = $("boring"), memo = document.createElement("p");
  memo.id = "approved";
  memo.setAttribute("role", "status");
  document.querySelector("header").appendChild(memo);
  boring.hidden = false;
  boring.addEventListener("click", function () {
    var on = root.classList.toggle("boring");
    boring.setAttribute("aria-pressed", String(on));
    boring.textContent = on ? "They're gone" : "Manager mode";
    memo.textContent = on ? "This page has been reviewed and approved by Procurement." : "";
    if (on) { stop(); if (beat) hush(); }
  });
})();

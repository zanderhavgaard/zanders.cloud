// The d20: a 1 keeps you here, a 20 lets you choose, and anything else is shuffle.js as usual.
(function () {
  var die = document.getElementById("die"), pip = document.getElementById("pip");
  var result = document.getElementById("result");
  var still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  var rolling = false, decided = false;

  function d20() { return 1 + Math.floor(Math.random() * 20); }
  function land(n) {
    pip.textContent = n;
    die.classList.remove("rolling");
    rolling = false;
    if (n === 1) { result.textContent = "Natural 1. You trip over the cat and stay right here."; return; }
    result.textContent = n === 20 ? "Natural 20! Take your pick." : n + ". That'll do.";
    setTimeout(function () {
      if (n === 20) { location.href = "/themes/"; return; }
      decided = true;
      die.click();
      decided = false;
    }, 1100);
  }

  die.addEventListener("click", function (e) {
    if (decided || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    e.stopPropagation();
    if (rolling) return;
    rolling = true;
    result.textContent = "";
    if (still) { land(d20()); return; }
    die.classList.add("rolling");
    var spin = setInterval(function () { pip.textContent = d20(); }, 70);
    setTimeout(function () { clearInterval(spin); land(d20()); }, 900);
  });
})();

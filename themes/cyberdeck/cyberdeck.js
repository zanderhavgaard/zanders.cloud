// The deck: rides its screen down to the floor you're reading, mirrors your key presses on its
// keyboard, and runs the ICE's test on floor 5.
(function () {
  var STOREY = 270; // the distance between two floors in the drawing
  var floors = document.querySelectorAll("main > section");
  var tower = document.getElementById("tower"), label = document.getElementById("floor");
  var deck = document.querySelector(".deck"), at = -1, waiting = false;

  function ride() {
    waiting = false;
    // On a narrow window the deck is above the text and covers the top of it.
    var top = deck.offsetWidth > innerWidth * 0.7 ? deck.getBoundingClientRect().bottom : 0;
    var line = top + (innerHeight - top) * 0.55, now = 0;
    floors.forEach(function (f, i) { if (f.getBoundingClientRect().top < line) now = i; });
    if (now === at) return;
    at = now;
    tower.style.transform = "translateY(" + -STOREY * at + "px)";
    label.textContent = "Floor " + at;
  }
  function soon() { if (!waiting) { waiting = true; requestAnimationFrame(ride); } }
  addEventListener("scroll", soon, { passive: true });
  addEventListener("resize", soon);
  ride();

  function key(e) {
    var k = document.querySelector('.keys [data-key="' + CSS.escape(e.key.toLowerCase()) + '"]');
    if (k) k.classList.toggle("down", e.type === "keydown");
  }
  addEventListener("keydown", key);
  addEventListener("keyup", key);
  addEventListener("blur", function () {
    document.querySelectorAll(".keys .down").forEach(function (k) { k.classList.remove("down"); });
  });

  var form = document.getElementById("captcha"), verdict = document.getElementById("verdict");
  var tiles = Array.from(form.querySelectorAll(".tiles button"));
  function picked(t) { return t.getAttribute("aria-pressed") === "true"; }
  form.hidden = false;
  tiles.forEach(function (t) {
    t.addEventListener("click", function () { t.setAttribute("aria-pressed", String(!picked(t))); });
  });
  form.addEventListener("submit", function (e) {
    e.preventDefault();
    var missed = tiles.filter(function (t) { return !picked(t); });
    if (!missed.length) verdict.textContent = "Correct. Everything runs in Kubernetes. Go on down, human.";
    else if (missed.length === tiles.length) verdict.textContent = "None of them? Have you met the owner?";
    else {
      var name = missed[0].getAttribute("aria-label");
      verdict.textContent = "Wrong. " + (/^this/.test(name) ? "T" + name.slice(1) : "The " + name) + " runs in Kubernetes too.";
    }
  });
})();

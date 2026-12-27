// Adding nodes. The shark's memory limit is "none", so it grows into every one of them.
(function () {
  var $ = function (id) { return document.getElementById(id); };
  var scene = $("scene"), log = $("log"), add = $("add"), maw = $("maw"), evicted = $("evicted");
  var nodes = [].slice.call(scene.querySelectorAll(".node")), n = 0;
  var still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  // What the button offers next, and what happens when it's pressed.
  var next = ["Add the old laptop", "Add a Raspberry Pi", "Add a spot instance", "Add the NAS", "Add the fridge"];
  var after = [
    "2 nodes. The laptop's fan is very loud. The shark is using all of it.",
    "3 nodes. That's quorum. The shark voted for more shark.",
    "4 nodes. The spot instance could leave at any moment.",
    "4 nodes. The spot instance has left. The shark hasn't.",
    "5 nodes. The fridge is Ready. So is the shark."
  ];
  var SPOT = 2;

  function draw() {
    nodes.forEach(function (node, i) {
      node.classList.toggle("sunk", i === SPOT && n > SPOT + 1);
      node.classList.toggle("afloat", i < n && !(i === SPOT && n > SPOT + 1));
    });
    scene.style.setProperty("--big", String(1 + n * 0.17));
    add.textContent = next[n] || "Add anything that floats";
  }
  function chomp() {
    maw.hidden = false;
    maw.classList.add("open");
    void maw.offsetWidth;
    maw.classList.remove("open");
    add.disabled = true;
    evicted.focus({ preventScroll: true });
  }
  add.addEventListener("click", function () {
    if (n >= next.length) return;
    log.textContent = after[n++];
    draw();
    if (n === next.length) setTimeout(chomp, still ? 600 : 1900);
  });
  $("zero").addEventListener("click", function () {
    n = 0;
    draw();
    log.textContent = "Shark scaled to zero. It has an operator, so it's back.";
    add.disabled = false;
    maw.classList.add("open");
    setTimeout(function () { maw.hidden = true; }, still ? 0 : 300);
    add.focus({ preventScroll: true });
  });
  add.hidden = false;
  draw();
})();

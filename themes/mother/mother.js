// The self-destruct: the theme link counts down from ten first. You can change your mind, but only until five.
(function () {
  var fuse = document.getElementById("fuse"), abort = document.getElementById("abort");
  var count = document.getElementById("count"), idle = count.textContent;
  var left = 0, timer = null;

  function stop(message) {
    clearInterval(timer);
    timer = null;
    abort.hidden = true;
    fuse.hidden = false;
    document.documentElement.classList.remove("doomed");
    count.textContent = message;
  }
  function tick() {
    if (left === 0) {
      clearInterval(timer);
      fuse.dataset.lit = "yes";
      fuse.click(); // shuffle.js takes it from here
      return;
    }
    count.textContent = "T minus " + left + (left < 5 ? ". Too late to cancel." : "");
    left--;
  }

  fuse.addEventListener("click", function (e) {
    if (fuse.dataset.lit || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    e.stopPropagation();
    left = 10;
    fuse.hidden = true;
    abort.hidden = false;
    abort.focus({ preventScroll: true });
    document.documentElement.classList.add("doomed");
    tick();
    timer = setInterval(tick, 1000);
  });
  abort.addEventListener("click", function () {
    if (left < 4) { count.textContent = "You had until five. T minus " + (left + 1) + "."; return; }
    stop("Cancelled. The cat was already in the shuttle.");
    fuse.focus({ preventScroll: true });
  });
  // Coming back with the back button: the ship is whole again.
  addEventListener("pageshow", function (e) {
    if (!e.persisted) return;
    delete fuse.dataset.lit;
    stop(idle);
  });
})();

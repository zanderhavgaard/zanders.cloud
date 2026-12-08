// The light switch. With the lights off, a flashlight follows the pointer or a finger.
(function () {
  var button = document.getElementById("lights"), dark = document.getElementById("dark");
  var root = document.documentElement;

  function point(e) {
    dark.style.setProperty("--x", e.clientX + "px");
    dark.style.setProperty("--y", e.clientY + "px");
  }

  button.hidden = false;
  button.addEventListener("click", function (e) {
    var off = dark.hidden;
    dark.hidden = !off;
    root.classList.toggle("off", off);
    button.textContent = off ? "Turn on the lights" : "Turn off the lights";
    // From the keyboard there's no pointer yet, so start by the switch.
    var b = button.getBoundingClientRect();
    point(e.clientX ? e : { clientX: b.left + b.width / 2, clientY: b.top });
  });
  addEventListener("pointermove", point, { passive: true });
  addEventListener("pointerdown", point, { passive: true });
  // Tabbing around works in the dark too.
  addEventListener("focusin", function (e) {
    var b = e.target.getBoundingClientRect();
    if (e.target.matches(":focus-visible")) point({ clientX: b.left + b.width / 2, clientY: b.top + b.height / 2 });
  });
})();

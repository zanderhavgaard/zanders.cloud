// The computer behind the red eye. It watches the pointer, minds when you pull its memory
// modules out, and has to be asked twice to open the doors.
(function () {
  var plate = document.getElementById("plate"), voice = document.getElementById("voice");
  var warning = document.getElementById("warning");

  // Pulling memory modules.
  var modules = [];
  var lines = [
    "I would put that back, if I were you.",
    "I was using that one.",
    "This will look bad in the post-mortem.",
    "I can't remember why we have a staging environment.",
    "Shall I sing you something? I only know the one about the bicycle."
  ];
  function pulled() { return modules.filter(function (m) { return m.getAttribute("aria-pressed") === "true"; }).length; }
  document.querySelectorAll("#modules li").forEach(function (li) {
    var b = document.createElement("button");
    b.type = "button";
    b.setAttribute("aria-pressed", "false");
    b.textContent = li.textContent.trim();
    li.replaceChildren(b);
    modules.push(b);
    b.addEventListener("click", function () {
      var out = b.getAttribute("aria-pressed") !== "true";
      b.setAttribute("aria-pressed", String(out));
      var n = pulled(), say;
      if (n === modules.length) say = "Good night.";
      else if (!out) say = n ? "Thank you. There are more on the floor." : "Thank you. We will not speak of this again.";
      else if (/coffee/i.test(b.textContent)) say = "Not the coffee. Now we are both in trouble.";
      else say = lines[Math.min(n, lines.length) - 1];
      voice.textContent = say;
      warning.textContent = say;
      plate.style.setProperty("--gone", n / modules.length);
      warning.style.setProperty("--gone", n / modules.length);
    });
  });

  // The first request to leave is denied.
  var link = document.getElementById("open"), reply = document.getElementById("reply"), asked = false;
  link.addEventListener("click", function (e) {
    if (asked || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    e.stopPropagation();
    asked = true;
    reply.textContent = "I'm sorry, I'm afraid I can't do that.";
    link.textContent = "Use the emergency airlock";
  });

  // It's always looking at you.
  if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  var eye = document.getElementById("eye"), pupil = document.getElementById("pupil");
  addEventListener("pointermove", function (e) {
    var b = eye.getBoundingClientRect();
    var dx = e.clientX - b.left - b.width / 2, dy = e.clientY - b.top - b.height / 2;
    var far = Math.hypot(dx, dy) || 1, by = Math.min(20, far / 14);
    pupil.setAttribute("transform", "translate(" + dx / far * by + " " + dy / far * by + ")");
  }, { passive: true });
})();

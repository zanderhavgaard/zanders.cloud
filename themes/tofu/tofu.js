// The planet starts out bare (a line in page.html sees to that before it is first drawn). Approving the plan grows one interest at a time, and after that there's always drift.
(function () {
  var planet = document.getElementById("planet"), log = document.getElementById("log"), ask = document.getElementById("ask");
  var yes = document.getElementById("yes"), no = document.getElementById("no");
  var grass = planet.querySelector(".grass"), grown = [].slice.call(planet.querySelectorAll(".grown"));
  var rows = [].slice.call(document.querySelectorAll(".plan li"));
  var still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  var busy = false, applied = false, noes = 0, drifts = 0;
  var refusals = ["Apply cancelled. The planet remains bland.", "Still bland. Only 'yes' will be accepted.", "The tofu looks at you. Only 'yes' will be accepted."];
  var drift = [
    "Drift detected: someone salted the ocean by hand.",
    "Drift detected: the penguin has moved. It says it was like that.",
    "Drift detected: the cat has been added outside of the plan.",
    "No changes. Your tofu matches the configuration. Suspicious."
  ];

  function grow(i) {
    if (i === grown.length) {
      busy = false;
      applied = true;
      planet.classList.remove("bare");
      log.textContent = "Apply complete! Resources: " + grown.length + " added, 0 changed, 0 destroyed.";
      yes.textContent = "Check for drift";
      no.hidden = true;
      ask.hidden = false;
      return;
    }
    var name = rows[i].querySelector("h3").textContent;
    log.textContent = name + ": Creating... [" + (i + 1) + "0m elapsed]";
    grown[i].classList.add("born");
    rows[i].classList.add("done");
    setTimeout(function () { grow(i + 1); }, still ? 0 : 1000);
  }

  log.textContent += " Do you want to terraform this tofu?";
  ask.hidden = false;
  yes.addEventListener("click", function () {
    if (busy) return;
    if (applied) { log.textContent = drift[drifts++ % drift.length]; return; }
    busy = true;
    ask.hidden = true;
    log.textContent = "planet.tofu: Refreshing... [it's quite fresh]";
    grass.classList.add("born");
    setTimeout(function () { grow(0); }, still ? 0 : 1000);
  });
  no.addEventListener("click", function () { log.textContent = refusals[noes++ % refusals.length]; });

  // Up it goes, and then shuffle.js as usual.
  var destroy = document.getElementById("destroy"), gone = false;
  destroy.addEventListener("click", function (e) {
    if (gone || still || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    e.stopPropagation();
    if (destroy.classList.contains("eaten")) return;
    destroy.classList.add("eaten");
    setTimeout(function () { gone = true; destroy.click(); gone = false; }, 850);
  });
  addEventListener("pageshow", function (e) { if (e.persisted) destroy.classList.remove("eaten"); });
})();

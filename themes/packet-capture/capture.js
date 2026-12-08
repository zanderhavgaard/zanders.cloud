// Lets visitors pick a packet and look inside it. The packets themselves are plain HTML; this
// turns their numbers into buttons, and shows the panes that need it.
(function () {
  var rows = Array.from(document.querySelectorAll("#packets .row"));

  // Eight bytes to a line: offset, hex, and the printable characters.
  function dump(bytes) {
    var lines = [];
    for (var i = 0; i < bytes.length; i += 8) {
      var part = Array.from(bytes.slice(i, i + 8));
      var hex = part.map(function (b) { return b.toString(16).padStart(2, "0"); }).join(" ");
      var chars = part.map(function (b) { return b > 31 && b < 127 ? String.fromCharCode(b) : "."; }).join("");
      lines.push(i.toString(16).padStart(4, "0") + "  " + hex.padEnd(23) + "  " + chars);
    }
    return lines.join("\n");
  }

  function show(name, value) {
    document.querySelectorAll('[data-show="' + name + '"]').forEach(function (el) { el.textContent = value; });
  }

  function pick(row) {
    rows.forEach(function (r) {
      r.classList.toggle("on", r === row);
      r.querySelector("button").setAttribute("aria-pressed", r === row);
    });
    ["no", "src", "dst", "proto"].forEach(function (name) {
      show(name, row.querySelector("." + name).textContent);
    });
    var info = row.querySelector(".info").innerText.replace(/\s+/g, " ").trim();
    var bytes = new TextEncoder().encode(info);
    show("info", info);
    show("length", bytes.length);
    show("hex", dump(bytes));
  }

  rows.forEach(function (row) {
    var no = row.querySelector(".no");
    var button = document.createElement("button");
    button.type = "button";
    button.textContent = no.textContent;
    button.setAttribute("aria-label", "Inspect packet " + no.textContent);
    button.addEventListener("click", function () {
      pick(row);
      // Where the panes don't stay in view, go to them.
      var panes = document.querySelector(".panes");
      if (getComputedStyle(panes).position === "sticky") return;
      var still = matchMedia("(prefers-reduced-motion: reduce)").matches;
      panes.scrollIntoView({ behavior: still ? "auto" : "smooth", block: "start" });
    });
    no.replaceChildren(button);
  });
  ["details", "bytes", "hint"].forEach(function (id) { document.getElementById(id).hidden = false; });
  pick(rows[2] || rows[0]);
})();

// Makes the ticket machine work: every key becomes a button that drops a ticket in the tray and
// adds its price to the total. Without this the machine is simply out of order, but readable.
(function () {
  var MOST = 8; // tickets that fit in the tray
  var total = 0, number = 0;
  var tray = document.getElementById("tickets");
  var output = document.getElementById("total");

  function el(tag, text) {
    var e = document.createElement(tag);
    e.textContent = text;
    return e;
  }

  function print(name, yen) {
    total += yen;
    number++;
    output.textContent = "¥" + total.toLocaleString("en");
    var ticket = document.createElement("li");
    ticket.append(el("b", name), el("span", yen ? "¥" + yen : "Free"), el("small", "No. " + String(number).padStart(3, "0")));
    tray.prepend(ticket);
    if (tray.children.length > MOST) tray.lastElementChild.remove();
    document.getElementById("hint").hidden = true;
    document.querySelector(".tray").classList.add("full");
  }

  document.querySelectorAll(".key").forEach(function (key) {
    var button = document.createElement("button");
    button.type = "button";
    button.className = "key";
    button.append.apply(button, Array.from(key.childNodes));
    button.addEventListener("click", function () {
      print(button.querySelector("span").textContent, Number(key.dataset.yen));
    });
    key.replaceWith(button);
  });
  document.querySelector(".display").hidden = false;
  document.getElementById("hint").textContent = "Press a button, get a ticket";
})();

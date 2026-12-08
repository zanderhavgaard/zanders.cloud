// The prompt at the bottom of the terminal theme. Everything it can cat or ls is already on the
// page, in the sections with a data-cmd, so it only ever repeats what's there.
(function () {
  var sections = {};
  document.querySelectorAll("[data-cmd]").forEach(function (s) { sections[s.dataset.cmd] = s; });
  var log = document.getElementById("log");
  var form = document.getElementById("shell");
  var input = document.getElementById("cmd");

  // The names after "cat " or "ls ".
  function names(prefix) {
    return Object.keys(sections)
      .filter(function (k) { return k.indexOf(prefix) === 0; })
      .map(function (k) { return k.slice(prefix.length); });
  }
  var files = names("cat ");
  var dirs = names("ls ");

  function text(s) {
    var el = document.createElement("div");
    el.className = "out";
    el.textContent = s;
    return el;
  }
  function repeat(cmd) { return sections[cmd].querySelector(".out").cloneNode(true); }

  // rm -rf / takes the page apart, one section at a time, until GitOps notices.
  var wiping = false;
  function wipe() {
    if (wiping) return text("rm: already on it");
    wiping = true;
    var all = Object.keys(sections).map(function (k) { return sections[k]; });
    var before = all.map(function (s) { return s.hidden; });
    var out = text("rm: it's your funeral");
    all.forEach(function (s, i) { setTimeout(function () { s.hidden = true; input.scrollIntoView({ block: "nearest" }); }, 180 * (i + 1)); });
    setTimeout(function () {
      all.forEach(function (s, i) { s.hidden = before[i]; });
      out.append(text("gitops: drift detected, everything put back. Nice try."));
      input.scrollIntoView({ block: "nearest" });
      wiping = false;
    }, 180 * all.length + 1800);
    return out;
  }

  var commands = {
    help: function () { return text("Commands: " + Object.keys(commands).join(", ")); },
    whoami: function () { return text(sections.whoami.querySelector("h1").textContent); },
    fastfetch: function () { return repeat("fastfetch"); },
    ls: function (args) {
      if (!args.length) return text(dirs.concat(files).join("   "));
      var name = args[0].replace(/\/?$/, "/");
      if (dirs.indexOf(name) >= 0) return repeat("ls " + name);
      if (files.indexOf(args[0]) >= 0) return text(args[0]);
      return text("ls: " + args[0] + ": No such file or directory");
    },
    cat: function (args) {
      if (!args.length) return text("cat: which file? Try ls");
      if (files.indexOf(args[0]) >= 0) return repeat("cat " + args[0]);
      var isDir = dirs.indexOf(args[0].replace(/\/?$/, "/")) >= 0;
      return text("cat: " + args[0] + (isDir ? ": Is a directory" : ": No such file or directory"));
    },
    curl: function (args) {
      var host = args.filter(function (a) { return a[0] !== "-"; })[0];
      if (!host) return text("curl: (2) no URL specified. Try curl zanders.cloud");
      if (!/^(https?:\/\/)?(www\.)?(zanders\.cloud|localhost)([\/:]|$)/.test(host)) return text("curl: (6) Could not resolve host: " + host + ". It's always DNS.");
      var out = text("");
      out.classList.add("raw");
      fetch("/index.txt").then(function (r) { if (!r.ok) throw r; return r.text(); }).then(
        function (body) { out.textContent = body; input.scrollIntoView({ block: "nearest" }); },
        function () { out.textContent = "curl: (7) Failed to connect. Have you tried a browser?"; });
      return out;
    },
    echo: function (args) { return text(args.join(" ")); },
    uname: function () { return text("Linux, btw"); },
    nvim: function () { return text("Opened, and closed again. Yes, really."); },
    sudo: function (args) {
      if (args.join(" ") === "make me a sandwich") return text("Okay.");
      return text(sections.whoami.querySelector("h1").textContent.split(" ")[0] + " has been told about this. So has their mother.");
    },
    rm: function (args) {
      var flags = args.filter(function (a) { return a[0] === "-"; }).join("");
      var paths = args.filter(function (a) { return a[0] !== "-"; });
      if (!paths.length) return text("rm: missing operand. Feeling brave? Try rm -rf /");
      if (/r/i.test(flags) && paths.some(function (p) { return /^(\/\*?|~\/?|\.\/?|\*)$/.test(p); })) return wipe();
      return text("rm: cannot remove '" + paths[0] + "': Read-only file system");
    },
    theme: function () { location.href = "/"; return text("Switching..."); },
    exit: function () { return text("There is no exit. There is only another theme."); },
    clear: function () {
      log.textContent = "";
      Object.keys(sections).forEach(function (k) { sections[k].hidden = true; });
      return null;
    }
  };

  var history = [], recall = 0, quits = 0;

  form.addEventListener("submit", function (e) {
    e.preventDefault();
    var line = input.value.trim();
    input.value = "";
    recall = 0;
    if (!line) return;
    history.push(line);
    var args = line.split(/\s+/), name = args.shift();
    var known = Object.prototype.hasOwnProperty.call(commands, name);
    var out;
    if (known) out = commands[name](args);
    else if (/^:(w?q|x|wqa|qa)!?$/.test(name)) out = text(quits < 2 ? ["This isn't Vim. You can't leave that easily.", "Still not Vim. Still here."][quits++] : "E37: No exit since last change (add another theme to override)");
    else out = text(name + ": command not found. Try help");
    if (!out) return;
    var entry = document.createElement("section");
    var prompt = form.querySelector("label").cloneNode(true);
    var echo = document.createElement("div");
    echo.className = "prompt";
    echo.append.apply(echo, Array.from(prompt.childNodes).concat(" " + line));
    entry.append(echo, out);
    log.append(entry);
    input.scrollIntoView({ block: "nearest" });
  });

  input.addEventListener("keydown", function (e) {
    if (e.key === "Tab" && !e.shiftKey) {
      var words = input.value.split(" "), last = words.pop();
      var pool = words.length ? files.concat(dirs) : Object.keys(commands);
      var hits = pool.filter(function (x) { return x.indexOf(last) === 0; });
      // Nothing to complete: leave Tab to move the focus, as everywhere else.
      if (!last || hits.length !== 1 || hits[0] === last) return;
      e.preventDefault();
      input.value = words.concat(hits[0]).join(" ");
    } else if (e.key === "ArrowUp" || e.key === "ArrowDown") {
      e.preventDefault();
      recall = Math.max(0, Math.min(history.length, recall + (e.key === "ArrowUp" ? 1 : -1)));
      input.value = recall ? history[history.length - recall] : "";
    }
  });

  form.hidden = false;
  document.getElementById("hint").hidden = false;
})();

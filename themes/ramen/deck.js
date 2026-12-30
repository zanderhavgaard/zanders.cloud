// Patch the House Bowl: a local, keyboard-native shop-network toy. The remote
// invitation is an easter egg, never navigation, and stays hidden until the
// house node and all four ingredient uplinks authorize one final remote poke.
(function () {
  "use strict";

  var ingredientNames = ["broth", "noodles", "egg", "scallions"];
  var prerequisites = {
    broth: [],
    noodles: ["broth"],
    egg: ["broth"],
    scallions: ["noodles", "egg"]
  };
  var dependentRoutes = {
    broth: ["noodles", "egg"],
    noodles: ["scallions"],
    egg: ["scallions"],
    scallions: []
  };
  var patchMessages = {
    broth: "200 OK // broth patched in. Base layer online.",
    noodles: "200 OK // noodles patched in. Stream online.",
    egg: "200 OK // egg patched in. Topping online.",
    scallions: "200 OK // scallions patched in. Garnish online. Bowl complete (4/4)."
  };
  var layerNames = {
    broth: "Base layer",
    noodles: "Stream",
    egg: "Topping",
    scallions: "Garnish"
  };
  var finalMessage = "200 OK // remote host reached through the house bowl. You unlocked the cyberdeck. Follow the open tunnel to say hi to a friend.";

  function createState() {
    return {
      patched: { broth: false, noodles: false, egg: false, scallions: false },
      houseFound: false,
      solved: false
    };
  }

  function isIngredient(node) {
    return ingredientNames.indexOf(node) !== -1;
  }

  function count(state) {
    return ingredientNames.filter(function (node) { return state.patched[node]; }).length;
  }

  function missing(state, node) {
    return (prerequisites[node] || []).filter(function (uplink) {
      return !state.patched[uplink];
    });
  }

  function onlineDependents(state, node) {
    return (dependentRoutes[node] || []).filter(function (dependent) {
      return state.patched[dependent];
    });
  }

  function remoteReady(state) {
    return !state.solved && state.houseFound && count(state) === 4;
  }

  function formatList(items) {
    if (items.length < 2) return items[0] || "";
    if (items.length === 2) return items[0] + " + " + items[1];
    return items.slice(0, -1).join(", ") + " + " + items[items.length - 1];
  }

  function failure(message, status) {
    return { message: message, status: status, error: true, changed: false, solved: false };
  }

  // Direct API contract: post-solved calls are idempotent final-status queries and
  // never mutate state. "changed" is an accepted-action flag, so repeated ichiban
  // discovery reports true while leaving the already-found house state unchanged.
  // The DOM ignores post-solved calls. Mutations happen only after all route checks.
  function activate(state, node) {
    if (state.solved) {
      return { message: finalMessage, status: "TUNNEL OPEN_", changed: false, solved: true };
    }

    if (isIngredient(node)) {
      if (state.patched[node]) {
        var dependents = onlineDependents(state, node);
        if (dependents.length) {
          return failure(
            "409 Conflict // " + node + " still feeds " + formatList(dependents) +
              ". Unplug dependent routes first. Route unchanged.",
            "409 CONFLICT_"
          );
        }
        state.patched[node] = false;
        return {
          message: "204 No Content // " + node + " unpatched. " + layerNames[node] + " offline.",
          status: "ROUTE " + count(state) + "/4_",
          changed: true,
          solved: false
        };
      }

      var absent = missing(state, node);
      if (absent.length) {
        var requirement = node === "scallions" ? "noodles + egg" : "broth";
        var diagnostic = "424 Failed Dependency // " + node + " uplink requires " + requirement + ". ";
        if (node === "scallions") diagnostic += "Missing: " + formatList(absent) + ". ";
        return failure(diagnostic + "Route unchanged.", "424 FAILED DEPENDENCY_");
      }

      state.patched[node] = true;
      return {
        message: patchMessages[node],
        status: "PATCH " + node.toUpperCase() + "_",
        changed: true,
        solved: false
      };
    }

    if (node === "tea") {
      return failure("418 I'm a teapot // tea dispenser: coffee request refused.", "418 TEAPOT_");
    }

    if (node === "ichiban") {
      state.houseFound = true;
      return {
        message: count(state) === 4
          ? "200 OK // Ichiban house node found. Bowl complete; poke remote to open the tunnel."
          : "200 OK // Ichiban house node found. Remote authorization ready; bowl route " + count(state) + "/4.",
        status: "HOUSE FOUND_",
        changed: true,
        solved: false
      };
    }

    if (node === "remote") {
      if (!state.houseFound) {
        return failure(
          "503 Service Unavailable // remote host: house node unknown. Find ichiban; bowl route " + count(state) + "/4.",
          "NO ROUTE_"
        );
      }
      if (count(state) < 4) {
        return failure(
          "503 Service Unavailable // remote host: bowl route incomplete (" + count(state) + "/4). Check ingredient uplinks.",
          "ROUTE INCOMPLETE_"
        );
      }
      state.solved = true;
      return { message: finalMessage, status: "TUNNEL OPEN_", changed: true, solved: true };
    }

    return failure("404 Not Found // that node has gone for a walk.", "NOT FOUND_");
  }

  function init(document) {
    var deck = document.getElementById("cyberdeck");
    var interactive = document.getElementById("deck-interactive");
    var response = document.getElementById("deck-response");
    var status = document.getElementById("deck-screen-status");
    var readout = document.getElementById("deck-readout");
    var solvedMessage = document.getElementById("deck-solved");
    var friendLink = document.getElementById("deck-friend-link");
    var connection = document.getElementById("deck-connection");
    var network = document.getElementById("deck-network");
    var fallback = document.querySelector(".deck-noscript");
    if (!deck || !interactive || !response || !status || !readout || !solvedMessage ||
        !friendLink || !connection || !network) return;

    var nodes = Array.prototype.slice.call(network.querySelectorAll("button[data-node]"));
    var state = createState();

    function updateReadout() {
      readout.textContent = state.solved
        ? "BOWL ROUTE // 4/4 · HOUSE FOUND · REMOTE OPEN · TUNNEL OPEN"
        : "BOWL ROUTE // " + count(state) + "/4 · HOUSE " + (state.houseFound ? "FOUND" : "UNKNOWN") +
          " · REMOTE " + (remoteReady(state) ? "READY" : "LOCKED");
    }

    function updateButtons() {
      nodes.forEach(function (button) {
        var node = button.getAttribute("data-node");
        var label = button.querySelector(".node-state");
        if (isIngredient(node)) {
          var patched = state.patched[node];
          button.setAttribute("aria-pressed", patched ? "true" : "false");
          if (label) label.textContent = patched ? "patched" : "unpatched";
        } else if (node === "ichiban") {
          if (label) label.textContent = state.houseFound ? "found" : "unknown";
          button.classList.toggle("is-found", state.houseFound);
        } else if (node === "remote") {
          var ready = remoteReady(state);
          if (label) label.textContent = state.solved ? "open" : ready ? "ready" : "locked";
          button.classList.toggle("is-ready", ready || state.solved);
        }
      });
    }

    // HTML starts with the scanner and both remote links hidden. This is the only
    // initialization path that wakes the scanner; no-JS visitors get a quiet deck.
    interactive.hidden = false;
    if (fallback) fallback.hidden = true;
    friendLink.hidden = true;
    connection.hidden = true;
    solvedMessage.hidden = true;
    deck.removeAttribute("data-solved");
    deck.removeAttribute("data-tunnel");
    deck.setAttribute("data-state", "idle");
    status.textContent = "SCAN READY_";
    response.textContent = "SHOP NET // seven nodes detected. Patch ingredients by uplink; find ichiban to authorize remote.";
    updateReadout();
    updateButtons();

    nodes.forEach(function (button) {
      button.addEventListener("click", function () {
        if (state.solved) return;
        var node = button.getAttribute("data-node");
        var wasReady = remoteReady(state);
        var result = activate(state, node);
        var isReady = remoteReady(state);
        // Only the existing atomic response announces readiness edges, never renders.
        var readinessAnnouncement = !result.solved && wasReady !== isReady
          ? isReady ? " Remote READY" : " Remote locked"
          : "";

        if (result.solved) {
          deck.setAttribute("data-solved", "true");
          deck.setAttribute("data-tunnel", "open");
          solvedMessage.hidden = false;
          friendLink.hidden = false;
          connection.hidden = false;
        }

        response.textContent = result.message + readinessAnnouncement;
        status.textContent = result.status;
        deck.setAttribute("data-state", result.error ? "error" : result.solved ? "solved" : isReady ? "ready" : "idle");
        updateReadout();
        updateButtons();

        if (result.solved) {
          // Move focus to the revealed invitation before disabling the route keys.
          friendLink.focus();
          nodes.forEach(function (routeButton) { routeButton.disabled = true; });
        }
      });
    });
  }

  if (typeof document !== "undefined") init(document);
})();

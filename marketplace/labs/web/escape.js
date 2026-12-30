import { $, element, loadMosaic, start, table } from "./lab.js";

start("escape", loadMosaic, async (ask) => {
  const node = "cp-0";
  const first = (await ask({ op: "start", node })).allele;
  let state;

  const show = (next) => {
    state = next;
    $("#node").replaceChildren(table(["", ""], [
      ["Expresses", state.allele],
      ["Started with", first],
      ["Clock", state.time.replace("T", " ").replace("Z", " UTC")],
      ["Boot", `${state.boot}`],
      ["Crashes in the last 10 minutes", `${state.crashes}`],
      ["Escapes", state.upgrading ? "blocked by the upgrade" : "allowed"],
      ["Escaped so far", state.escapes.length ? element("pre", {}, state.escapes.join("\n")) : "never"],
    ]));
    $("#upgrade").textContent = state.upgrading ? "Finish the upgrade" : "Begin an upgrade";
    for (const line of state.log) $("#log").append(element("div", {}, line));
    $("#log").scrollTop = $("#log").scrollHeight;
  };

  for (const button of document.querySelectorAll("[data-op]")) {
    const { op, code, seconds } = button.dataset;
    button.addEventListener("click", async () => show(await ask({ op, node, code: Number(code ?? 0), seconds: Number(seconds ?? 0) })));
  }
  $("#upgrade").addEventListener("click", async () => show(await ask({ op: state.upgrading ? "unblock" : "block", node })));
  show(await ask({ op: "block", node }));

  return async () => {
    const now = await ask({ op: "state", node });
    if (now.escapes.length === 0) return "The node has not escaped yet.";
    if (now.escapes.length === 1) return "The node escaped once. It still has to come back to the build it started with.";
    if (now.allele !== first) return `The node started with ${first} and expresses ${now.allele}.`;
    return "";
  };
});

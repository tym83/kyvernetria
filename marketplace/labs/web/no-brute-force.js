import { $, element, loadCluster, start, table, terminal } from "./lab.js";

const LAB = "no-brute-force";

start(LAB, loadCluster, (ask) => {
  let state;
  const ending = (g) => (g.finished ? `finished after ${g.seconds} s` : `killed after ${g.seconds} s${g.discussed ? ", as discussed" : ""}`);
  const show = (next) => {
    state = next;
    $("#cluster").replaceChildren(
      element("p", {}, `It is ${state.time.slice(11, 19)}.`),
      table(["Pod", "Status", "Time to finish"], [
        ...state.pods.map((p) => [p.name, p.status, `${p.grace} s`]),
        ...state.gone.map((g) => [g.name, "Gone", ending(g)]),
      ]));
  };
  const reset = () => {
    $("#out").replaceChildren();
    show(ask({ op: "reset", lab: LAB }));
  };
  terminal($("#terminal"), $("#out"), (command) => {
    const r = ask({ op: "kubectl", lab: LAB, command });
    show(r.state);
    return { text: r.output, failed: r.failed };
  });
  for (const button of document.querySelectorAll("[data-seconds]")) {
    button.addEventListener("click", () => show(ask({ op: "wait", lab: LAB, seconds: Number(button.dataset.seconds) }).state));
  }
  $("#reset").addEventListener("click", reset);
  reset();

  return () => {
    const gone = (prefix) => state.gone.find((g) => g.name.startsWith(prefix));
    for (const name of ["checkout", "web"]) {
      const g = gone(name);
      if (g && !g.finished) return `${name} was cut off after ${g.seconds} s, before it was done. Start over.`;
    }
    const importer = gone("importer");
    if (importer && !importer.discussed) return "importer-0 was killed, and nothing on the pod said that this had been agreed. Start over.";
    if (importer && importer.seconds > 0) return `importer-0 kept everybody waiting for ${importer.seconds} s, although it could go at once. Start over.`;
    if (state.pods.length) return `Still here: ${state.pods.map((p) => p.name).join(", ")}.`;
    return "";
  };
});

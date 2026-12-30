import { $, element, loadMosaic, start, table } from "./lab.js";

const NEEDED = 2000;

start("mosaic", loadMosaic, (ask) => {
  let cluster = [];
  let booted = 0;
  const counts = new Map();
  const size = () => Math.min(9, Math.max(1, Number($("#nodes").value) || 1));

  const draw = (log) => $("#cluster").replaceChildren(
    table(["Node", "Expresses", "Silenced"], cluster.map((n, i) => [`cp-${i}`, n.allele, n.allele === "Xm" ? "Xp" : "Xm"])),
    element("pre", { class: "dim" }, log.join("\n")));

  $("#boot").addEventListener("click", async () => {
    booted++;
    cluster = [];
    for (let i = 0; i < size(); i++) {
      cluster.push(await ask({ op: "start", node: `c${booted}-${i}` }));
    }
    draw(cluster.flatMap((n, i) => n.log.map((l) => `cp-${i}  ${l}`)));
    $("#restart").disabled = false;
  });

  $("#restart").addEventListener("click", async () => {
    const before = cluster;
    cluster = [];
    for (let i = 0; i < before.length; i++) {
      cluster.push(await ask({ op: "exit", node: `c${booted}-${i}`, code: 0, seconds: 3600 }));
    }
    draw(cluster.flatMap((n, i) => n.log.map((l) => `cp-${i}  ${l}`)));
  });

  $("#census").addEventListener("click", async () => {
    const button = $("#census");
    const nodes = size();
    button.disabled = true;
    const total = counts.get(nodes) ?? { clusters: 0, mosaic: 0 };
    for (let i = 0; i < 10; i++) {
      const part = await ask({ op: "census", nodes, clusters: 100 });
      total.clusters += part.clusters;
      total.mosaic += part.mosaic;
      button.textContent = `Booting… ${(i + 1) * 100}`;
      await new Promise((r) => setTimeout(r));
    }
    counts.set(nodes, total);
    button.textContent = "Boot 1000 clusters of this size";
    button.disabled = false;
    $("#counts").replaceChildren(table(
      ["Nodes", "Clusters", "Both builds", "One build", "Share with one build"],
      [...counts].sort(([a], [b]) => a - b).map(([n, c]) => [
        n, c.clusters, c.mosaic, c.clusters - c.mosaic, `${(100 * (c.clusters - c.mosaic) / c.clusters).toFixed(1)}%`,
      ])));
  });

  // Each node picks one of two builds, each with probability 1/2.
  const single = (nodes) => 2 * 0.5 ** nodes;

  return () => {
    const answer = Number($("#answer").value);
    if (!answer) return "Enter a number of nodes.";
    for (const n of [answer, answer - 1]) {
      if (n > 0 && (counts.get(n)?.clusters ?? 0) < NEEDED) return `Boot at least ${NEEDED} clusters with ${n} node${n > 1 ? "s" : ""}.`;
    }
    if (single(answer) >= 0.05) return `With ${answer} nodes more than one cluster in twenty still has a single build.`;
    if (single(answer - 1) < 0.05) return "A smaller number of nodes is enough.";
    return "";
  };
});

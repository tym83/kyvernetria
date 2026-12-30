// What the lab pages share: loading a WASM module, showing a command's
// output, and the check.
import { install } from "./fs.js";

export const $ = (selector) => document.querySelector(selector);

// element("td", { class: "n" }, 5) makes an element; text is never read as HTML.
export function element(tag, attributes = {}, ...children) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attributes)) {
    if (k.startsWith("on")) e.addEventListener(k.slice(2), v);
    else if (v !== false && v !== undefined) e.setAttribute(k, v === true ? "" : v);
  }
  e.append(...children.filter((c) => c !== undefined && c !== null).map((c) => (c instanceof Node ? c : String(c))));
  return e;
}

export function table(head, rows) {
  const cell = (tag) => (c) => (typeof c === "number" ? element(tag, { class: "n" }, c) : element(tag, {}, c));
  return element("div", { class: "wide" }, element("table", {},
    element("thead", {}, element("tr", {}, ...head.map((h) => element("th", { scope: "col" }, h)))),
    element("tbody", {}, ...rows.map((r) => element("tr", {}, ...r.map(cell("td")))))));
}

async function run(module, ready) {
  await import("./wasm_exec.js");
  const go = new globalThis.Go();
  const started = new Promise((resolve) => globalThis.addEventListener(ready, resolve, { once: true }));
  const response = await fetch(module);
  if (!response.ok) throw new Error(`${module}: ${response.status}`);
  const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
  go.run(instance);
  await started;
}

// mosaic(request) asks x-inactivation; cluster(request) asks the engine built
// from the patched Kubernetes tree.
export async function loadMosaic() {
  install();
  await run("mosaic.wasm", "kyvernetria-mosaic-ready");
  return async (request) => JSON.parse(await globalThis.kyvernetriaMosaic(JSON.stringify(request)));
}

export async function loadCluster() {
  await run("cluster.wasm", "kyvernetria-cluster-ready");
  return (request) => {
    const answer = globalThis.kyvernetriaCluster(JSON.stringify(request));
    if (answer instanceof Error) throw answer;
    return JSON.parse(answer);
  };
}

const passed = () => new Set(JSON.parse(localStorage.getItem("kyvernetria-labs") ?? "[]"));
export const isPassed = (lab) => passed().has(lab);

// start opens a lab: it loads the module, hands it to setup and connects the
// Check button to the function setup returns. That function looks at the state
// and returns what is still missing, or nothing when the lab is done.
export async function start(lab, load, setup) {
  const verdict = $("#verdict");
  const button = $("#check");
  try {
    const check = await setup(await load());
    button.addEventListener("click", async () => {
      const missing = await check();
      verdict.className = missing ? "bad" : "good";
      verdict.textContent = missing || "Done.";
      if (!missing) localStorage.setItem("kyvernetria-labs", JSON.stringify([...passed().add(lab)]));
    });
    for (const control of document.querySelectorAll("[data-wait]")) control.disabled = false;
    document.body.dataset.ready = "true";
    verdict.textContent = "";
  } catch (e) {
    verdict.className = "bad";
    verdict.textContent = `The lab did not start: ${e.message}`;
    throw e;
  }
}

// terminal connects a command line to run(command), which returns the output
// and whether the command failed.
export function terminal(form, output, run) {
  const input = form.querySelector("input");
  const history = [];
  let at = 0;
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    const command = input.value.trim();
    if (!command) return;
    history.push(command);
    at = history.length;
    const { text, failed } = run(command);
    output.append(element("div", { class: "in" }, `$ ${command}`), element("div", { class: failed ? "err" : "" }, text.trimEnd()));
    output.scrollTop = output.scrollHeight;
    input.value = "";
  });
  input.addEventListener("keydown", (e) => {
    if (e.key !== "ArrowUp" && e.key !== "ArrowDown") return;
    e.preventDefault();
    at = Math.max(0, Math.min(history.length, at + (e.key === "ArrowUp" ? -1 : 1)));
    input.value = history[at] ?? "";
  });
}

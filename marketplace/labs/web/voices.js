import { $, element, loadCluster, start } from "./lab.js";

const BROKEN = "ana-juana";
const REGIONS = 5;

// damage changes a file of the collection in the two places the page names.
function damage(text) {
  const broken = text
    .replace(/^quote: He never gave me anything whatever.*$/m, "quote: He never gave me anything")
    .replace(/^ {4}primary: true\n/m, "");
  if (/primary:|whatever/.test(broken)) throw new Error(`${BROKEN}.yaml changed; the lab has to follow`);
  return broken;
}

const link = (url) => element("a", { href: url, rel: "noopener" }, url);
const sourceLine = (s) => element("li", {}, s.primary ? "Primary source. " : "",
  [s.author, s.title, s.publisher, s.year, s.locator].filter(Boolean).join(". "), ". ", s.url ? link(s.url) : "");

function story(v) {
  const life = [v.born, v.died].filter(Boolean).join(" – ");
  return [
    element("h2", {}, v.title),
    element("p", { class: "dim" }, [v.person, life, v.country, v.era].filter(Boolean).join(", ")),
    element("p", {}, v.text),
    v.quote && element("blockquote", {}, element("p", {}, v.quote), v.quote_translation && element("p", {}, v.quote_translation)),
    v.disputed && element("p", {}, element("strong", {}, "Disputed. "), v.dispute_note ?? ""),
    ...(v.figures ?? []).map((s) => element("p", {}, `${s.claim} (${s.country}, ${s.year}) `, s.source.url ? link(s.source.url) : s.source.title)),
    element("h3", {}, "Sources"),
    element("ul", {}, ...v.sources.map(sourceLine)),
  ].filter(Boolean);
}

start("voices", loadCluster, async (ask) => {
  const response = await fetch(`${BROKEN}.yaml`);
  if (!response.ok) throw new Error(`${BROKEN}.yaml: ${response.status}`);
  const broken = damage(await response.text());
  const all = ask({ op: "voices" });
  const read = new Set();
  const regions = [...new Set(all.map((v) => v.region))].sort();

  const visited = () => {
    const seen = all.filter((v) => read.has(v.id));
    return { regions: new Set(seen.map((v) => v.region)).size, disputed: seen.some((v) => v.disputed) };
  };
  const list = () => $("#names").replaceChildren(...all
    .filter((v) => v.region === $("#region").value)
    .map((v) => element("li", {}, element("button", { type: "button", "aria-pressed": String(read.has(v.id)), onclick: () => open(v.id) }, v.person))));
  const open = (id) => {
    read.add(id);
    $("#voice").replaceChildren(...story(ask({ op: "voice", id })));
    list();
    const { regions: n, disputed } = visited();
    $("#visited").textContent = `Regions visited: ${n} of ${REGIONS}. Disputed voice: ${disputed ? "read" : "not yet"}.`;
    $("#voice").focus();
  };

  $("#region").replaceChildren(...regions.map((r) => element("option", {}, r)));
  $("#region").addEventListener("change", list);
  const judge = () => ask({ op: "check-voice", id: BROKEN, text: $("#file").value });
  $("#validate").addEventListener("click", () => {
    const { problems } = judge();
    $("#problems").textContent = problems.length ? problems.join("\n") : "The collection accepts this file.";
  });
  $("#reset").addEventListener("click", () => { $("#file").value = broken; $("#problems").textContent = ""; });
  $("#file").value = broken;
  list();

  return () => {
    const { regions: n, disputed } = visited();
    if (n < REGIONS) return `You have read voices from ${n} of ${REGIONS} regions.`;
    if (!disputed) return "Read a voice that is marked as disputed.";
    const { problems, same } = judge();
    if (problems.length) return `The collection refuses the file: ${problems[0]}`;
    if (!same) return "The file is accepted, but it does not say what the collection says about Ana Juana.";
    return "";
  };
});

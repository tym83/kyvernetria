import { $, element, loadCluster, start, table } from "./lab.js";

const manifest = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: shop
spec:
  replicas: 3
  selector:
    matchLabels: {app: web}
  template:
    metadata:
      labels: {app: web}
    spec:
      containers:
        - name: web
          image: registry.example/shop/web:latest
          ports:
            - name: http
              containerPort: 8080
          readinessProbe:
            httpGet: {path: /ready, port: http}
          livenessProbe:
            httpGet: {path: /healthz, port: http}
          resources:
            limits: {memory: 128Mi}
---
apiVersion: v1
kind: Service
metadata:
  name: web
  namespace: shop
spec:
  selector: {app: web}
  ports:
    - port: 80
      targetPort: 80
`;

start("apgar", loadCluster, (ask) => {
  let last;
  const show = (d) => {
    last = d;
    if (d.problem) {
      $("#scores").replaceChildren(element("p", { class: "bad" }, d.problem));
      return;
    }
    const out = [];
    for (const s of d.scores) {
      out.push(element("h2", {}, `${s.total} of 10 after ${s.minute} minute${s.minute > 1 ? "s" : ""}`));
      out.push(table(["Sign", "Score", "Observed"], d.signs.map((sign, i) => [
        element("span", {}, sign.name, element("br"), element("span", { class: "dim" }, sign.asks)), s.values[i], s.notes[i],
      ])));
    }
    if (d.rolledBack) out.push(element("p", { class: "bad" }, `web is ${d.message}.`));
    $("#scores").replaceChildren(...out);
  };
  const reset = () => {
    last = undefined;
    $("#manifest").value = manifest;
    $("#scores").replaceChildren();
  };
  $("#deliver").addEventListener("click", () => show(ask({ op: "deliver", text: $("#manifest").value })));
  $("#reset").addEventListener("click", reset);
  reset();

  return () => {
    if (!last) return "Deliver web first.";
    if (last.problem) return "The last delivery did not start: its file has a mistake.";
    if (last.replicas !== 3) return `web has ${last.replicas} replicas and needs three.`;
    if (last.services === 0) return "No Service leads to web any more.";
    if (last.probes < 2) return "web lost a probe.";
    if (!last.limited) return "web lost its memory limit.";
    const five = last.scores.find((s) => s.minute === 5);
    if (five.total < 9) return `web scored ${five.total} at five minutes. ${last.weakest}`;
    return "";
  };
});

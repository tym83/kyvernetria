import { $, element, loadCluster, start, table, terminal } from "./lab.js";

const report = `apiVersion: v1
kind: Pod
metadata:
  name: report
  namespace: shop
spec:
  hostPID: true
  containers:
    - name: report
      image: registry.example/shop/report
      ports:
        - containerPort: 8080
          hostPort: 8080
      securityContext:
        privileged: true
        capabilities:
          add: ["NET_BIND_SERVICE", "SYS_ADMIN"]
      volumeMounts:
        - name: data
          mountPath: /data
  volumes:
    - name: data
      hostPath:
        path: /srv/report
`;

const flannel = `apiVersion: v1
kind: Pod
metadata:
  name: kube-flannel-ds-7k2xq
  namespace: kube-flannel
spec:
  hostNetwork: true
  containers:
    - name: kube-flannel
      image: ghcr.io/flannel-io/flannel:v0.29.0
      args: ["--ip-masq", "--kube-subnet-mgr"]
      securityContext:
        capabilities:
          add: ["NET_ADMIN", "NET_RAW"]
      volumeMounts:
        - name: run
          mountPath: /run/flannel
  volumes:
    - name: run
      hostPath:
        path: /run/flannel
`;

start("immunity", loadCluster, (ask) => {
  let state;
  const show = (next) => {
    state = next;
    $("#cluster").replaceChildren(
      table(["Namespace", "Tolerated as self"], state.namespaces.map((n) => [n.name, n.self ? "yes, by its label" : n.organ ? "yes, always" : "no"])),
      state.pods.length
        ? table(["Pod", "Namespace", "Status"], state.pods.map((p) => [p.name, p.namespace, p.status]))
        : element("p", { class: "dim" }, "No pods."));
  };
  const reset = () => {
    $("#report").value = report;
    $("#flannel").value = flannel;
    $("#out").replaceChildren();
    show(ask({ op: "reset", lab: "immunity" }));
  };
  terminal($("#terminal"), $("#out"), (command) => {
    const files = { "report.yaml": $("#report").value, "flannel.yaml": $("#flannel").value };
    const r = ask({ op: "kubectl", lab: "immunity", command, files });
    show(r.state);
    return { text: r.output, failed: r.failed };
  });
  $("#reset").addEventListener("click", reset);
  reset();

  const self = (name) => state.namespaces.find((n) => n.name === name).self;
  return () => {
    const pod = state.pods.find((p) => p.namespace === "shop" && p.name === "report");
    if (!pod) return "The pod report is not running in the namespace shop.";
    if (self("shop")) return "The namespace shop is marked as self, so nothing in it is checked. Take the mark off with kubectl label namespace shop kyvernetria.io/self- and heal the pod instead.";
    if (!pod.mounts.includes("/data")) return "The report lost its volume at /data.";
    const cni = state.pods.find((p) => p.namespace === "kube-flannel" && p.hostNetwork);
    if (!cni) return "The pod network is not running: flannel needs the host network in the namespace kube-flannel.";
    // The learner may have applied report while shop was marked.
    const again = ask({ op: "admits", lab: "immunity", command: "shop/report" });
    if (again.failed) return "The pod report got in while its namespace was marked as self. Delete it and apply a healed one.";
    return "";
  };
});

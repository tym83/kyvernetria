# Install Kyvernetria

Kyvernetria is a build of Kubernetes whose behaviour follows research on average
sex differences between women and men. Its control plane is a mosaic: each node
carries two builds of kube-apiserver from two minor releases and picks one of
them at random, for good, at its first boot. Because the changes are inside
Kubernetes, you cannot add Kyvernetria to a cluster that runs already. Every way
on this page creates a new cluster.

## What you will get

| Application | What it does | Cozystack | Any Kubernetes | Your own computer |
| --- | --- | --- | --- | --- |
| Kyvernetria | A cluster of its own, by default three control plane nodes and a worker | yes, on virtual machines | yes, with Helm, if the cluster has KubeVirt | yes, in Docker with kind |
| Kyvernetria Handbook | The documentation as a site | yes | yes, with Helm | [on the web](https://tym83.github.io/kyvernetria/) |
| Kyvernetria Lab | Six exercises in the browser | yes | yes, with Helm | [on the web](https://tym83.github.io/kyvernetria/lab/) |
| Kyvernetria Workbench | The three above in one order | yes | no, it uses Flux and the catalog of Cozystack; install the charts | no |
| `kyvctl` | The command line tool, a `kubectl` with a few commands more | no, it is a program | no, it is a program | yes, on Linux, macOS and Windows |

For a first look, [kind on your own computer](#on-your-own-computer) is the
shortest way. For nodes of your own, see
[On your own machines](#on-your-own-machines).

## In Cozystack

[Cozystack](https://cozystack.io) is a platform for building clouds. Its
administrator connects catalogs of applications, and its tenants order from
them.

### Prerequisites

- Cozystack 1.7.1 or later. Earlier versions cannot connect a catalog this way.
  The commands on this page ran on 1.8.1.
- To connect the catalog, a kubeconfig of the platform's administrator. To order
  from it, the kubeconfig of a tenant, or the role `super-admin` in it. The role
  `admin` covers only the applications that come with Cozystack.
- For a cluster, virtualization: Cozystack has to be installed with KubeVirt, as
  it is by default. The handbook and the lab do not need it.
- Room for the applications: a cluster of the default size has four virtual machines
  with 2 vCPUs, 4 GiB of memory and a disk of 20 GiB each. The smallest mosaic
  takes 2 GiB for each of the three control plane nodes, 1.5 GiB for the worker,
  and 15 GiB of disk for each node. The handbook and the lab need 16 MiB each.
- The nodes download the release from GitHub, so the tenant's machines need
  access to the Internet.

### Get cozypkg and flux

You need `cozypkg`, the package tool of Cozystack, and the `flux` command line
tool, which `cozypkg` runs to download the catalog. Take `cozypkg` from the
latest Cozystack release even if your platform is older. The commands put both
programs into `~/.local/bin`.

On Linux (for an ARM machine, set `ARCH=arm64`):

```bash
ARCH=amd64
mkdir -p ~/.local/bin && cd "$(mktemp -d)"
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-linux-$ARCH.tar.gz
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-checksums.txt
sha256sum --check --ignore-missing cozypkg-checksums.txt
tar -xzf cozypkg-linux-$ARCH.tar.gz -C ~/.local/bin cozypkg
curl -fsSLO https://github.com/fluxcd/flux2/releases/download/v2.10.2/flux_2.10.2_linux_$ARCH.tar.gz
curl -fsSLO https://github.com/fluxcd/flux2/releases/download/v2.10.2/flux_2.10.2_checksums.txt
sha256sum --check --ignore-missing flux_2.10.2_checksums.txt
tar -xzf flux_2.10.2_linux_$ARCH.tar.gz -C ~/.local/bin flux
cd - && export PATH="$HOME/.local/bin:$PATH"
```

On macOS (for an Intel Mac, set `ARCH=amd64`):

```bash
ARCH=arm64
mkdir -p ~/.local/bin && cd "$(mktemp -d)"
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-darwin-$ARCH.tar.gz
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-checksums.txt
shasum -a 256 --check --ignore-missing cozypkg-checksums.txt
tar -xzf cozypkg-darwin-$ARCH.tar.gz -C ~/.local/bin cozypkg
curl -fsSLO https://github.com/fluxcd/flux2/releases/download/v2.10.2/flux_2.10.2_darwin_$ARCH.tar.gz
curl -fsSLO https://github.com/fluxcd/flux2/releases/download/v2.10.2/flux_2.10.2_checksums.txt
shasum -a 256 --check --ignore-missing flux_2.10.2_checksums.txt
tar -xzf flux_2.10.2_darwin_$ARCH.tar.gz -C ~/.local/bin flux
cd - && export PATH="$HOME/.local/bin:$PATH"
```

Each check has to print `OK`. Then `cozypkg --version` prints
`cozypkg version v1.8.1`, and `flux --version` prints `flux version 2.10.2`.

### Connect the catalog (administrator)

Do this once for the whole platform, with the kubeconfig of its administrator:

```bash
cozypkg tap oci://ghcr.io/tym83/kyvernetria/catalog:v0.1.1
```

```text
Tapped oci://ghcr.io/tym83/kyvernetria/catalog:v0.1.1
  OCIRepository/tap-kyvernetria-catalog
  PackageSource/kyvernetria.apps
Tapping installs nothing. Install an app with:
  cozypkg add kyvernetria.apps
A privileged install component is not installed until you confirm it with 'cozypkg add --allow-privileged'.
```

The platform now knows the catalog, but tenants do not see it yet. A `Package`
offers its applications to them:

```bash
kubectl apply -f - <<EOF
apiVersion: cozystack.io/v1alpha1
kind: Package
metadata:
  name: kyvernetria.apps
spec:
  variant: default
EOF
kubectl wait package/kyvernetria.apps --for=condition=Ready --timeout=5m
```

The API server of Cozystack then restarts to learn the new kinds, which takes up
to three minutes. Wait until it lists them and the restart is over:

```bash
until kubectl api-resources --api-group=apps.cozystack.io 2>/dev/null | grep kyvernetria; do sleep 5; done
kubectl -n cozy-system rollout status deployment/cozystack-api
```

```text
kyvernetriahandbooks        apps.cozystack.io/v1alpha1   true   KyvernetriaHandbook
kyvernetrialabs             apps.cozystack.io/v1alpha1   true   KyvernetriaLab
kyvernetrias                apps.cozystack.io/v1alpha1   true   Kyvernetria
kyvernetriaworkbenches      apps.cozystack.io/v1alpha1   true   KyvernetriaWorkbench
```

**Do not press Enter through the questions of `cozypkg add`.** The output above
suggests `cozypkg add kyvernetria.apps`, which creates the same `Package`. In
v1.8.1 it first asks for a variant of every platform package that is mentioned
anywhere in the dependencies and is not installed, whether the catalog needs it
or not:

```text
PackageSource: cozystack.keycloak
Available variants:
  1. default
Select variant [1]:
```

Enter means yes. On a platform without OIDC you would install Keycloak, its
operator, and `cozystack.cozyplane-cilium-crds`, which belongs to another
network plugin. If you see such a question, press Ctrl-C: nothing is created
until the last one is answered. Then use the manifest.

`tap` does not verify signatures. The catalog is signed by the workflow that
built it, and [cosign](https://docs.sigstore.dev/cosign/system_config/installation/)
verifies that before you connect it:

```bash
cosign verify ghcr.io/tym83/kyvernetria/catalog:v0.1.1 \
  --certificate-identity https://github.com/tym83/kyvernetria/.github/workflows/publish.yml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

The version of the catalog, v0.1.1, is not the version of the distribution. This
catalog installs Kyvernetria v0.3.0.

### Order the applications (tenant)

In the dashboard, open the marketplace of your tenant and choose Kyvernetria.
Everything has a default; switch on `external` to reach the cluster from your
computer. The same with manifests, for a tenant called `example`:

```bash
kubectl apply -f - <<EOF
apiVersion: apps.cozystack.io/v1alpha1
kind: Kyvernetria
metadata:
  name: demo
  namespace: tenant-example
spec:
  controlPlane:
    replicas: 3
  workers:
    replicas: 1
  external: true
---
apiVersion: apps.cozystack.io/v1alpha1
kind: KyvernetriaHandbook
metadata:
  name: demo
  namespace: tenant-example
spec: {}
---
apiVersion: apps.cozystack.io/v1alpha1
kind: KyvernetriaLab
metadata:
  name: demo
  namespace: tenant-example
spec: {}
EOF
kubectl -n tenant-example get kyvernetrias,kyvernetriahandbooks,kyvernetrialabs
```

**A node loses its disk, etcd included, when its virtual machine is restarted
from outside, unless you set `storageClass`.** Set it to a storage class of the
platform before you create a cluster whose data matters.

`READY` becomes `True` as soon as the machines are ordered. They then install
themselves, which takes several minutes and depends on the speed of your
connection to GitHub.

### Use the cluster

The kubeconfig is in the Secret `kyvernetria-<name>-admin-kubeconfig`:

```bash
kubectl -n tenant-example get tenantsecret kyvernetria-demo-admin-kubeconfig \
  -o go-template='{{index .data "admin.svc" | base64decode}}' > kyvernetria.kubeconfig
```

The address in this file is valid inside Cozystack only. Because of `external: true` the API also has
an address outside. Put it into the file, and wait for the nodes:

```bash
IP=$(kubectl -n tenant-example get service kyvernetria-demo -o jsonpath='{.status.loadBalancer.ingress[0].ip}')
kubectl --kubeconfig kyvernetria.kubeconfig config set-cluster kyvernetria-demo \
  --server "https://$IP:6443" --tls-server-name kyvernetria-demo.tenant-example.svc
kubectl --kubeconfig kyvernetria.kubeconfig get nodes
kyvctl --kubeconfig kyvernetria.kubeconfig mosaic
```

The last command shows which build each node has picked;
[Install kyvctl](#install-kyvctl) says where to get it.

### Open the handbook and the lab

Give a site a name of its own, which has to point to the ingress of your tenant.
The administrator knows which names do:

```bash
kubectl -n tenant-example patch kyvernetrialabs demo --type merge -p '{"spec":{"host":"lab.example.org","ingressClassName":"tenant-root"}}'
```

`ingressClassName` is the name of the tenant whose ingress you use, often
`tenant-root`. The site is then at <http://lab.example.org>. The handbook takes
both values in the same way.

Without a name, only an administrator of the platform can look at a site, because
the roles of a tenant do not include port forwarding:

```bash
kubectl -n tenant-example port-forward service/kyvernetria-lab-demo 8080:80
```

The page is then at <http://localhost:8080>. The Service of the handbook is
`kyvernetria-handbook-demo`.

### Update

Take the current `cozypkg`, run `tap` with the new tag, and look at the
revision that the platform has downloaded:

```bash
kubectl -n cozy-system get ocirepository tap-kyvernetria-catalog \
  -o jsonpath='{.spec.ref.tag}{"\n"}{.status.artifact.revision}{"\n"}'
```

```text
v0.1.1
sha256:d6222eaae7aa8fa46b4470be81a871c56ba9a0e92651693decf680cca119c919
```

Right after `tap` the second line may still show the previous digest. Repeat
the command until it changes, which took a few seconds in our test. The orders
of the tenants are then updated by themselves; there is nothing to add again.

An update of the catalog does not touch nodes that are installed already.
Upgrade those one by one, as described in [Operations](docs/OPERATIONS.md).

### Remove

Tenants delete their orders first:

```bash
kubectl -n tenant-example delete kyvernetrias demo
kubectl -n tenant-example delete kyvernetriahandbooks demo
kubectl -n tenant-example delete kyvernetrialabs demo
```

Then the administrator removes the package and disconnects the catalog.
`cozypkg del` asks for a confirmation:

```bash
cozypkg del kyvernetria.apps
cozypkg untap kyvernetria.apps
```

Deleting a Kyvernetria order deletes its machines, their disks and the
kubeconfig, and with them everything stored in that cluster. If you remove the
package while there are orders, they keep running, but nobody can see or delete
them through `apps.cozystack.io` any more.

## On any Kubernetes

You need `kubectl` and [Helm](https://helm.sh/docs/intro/install/) 3.8 or later.
Cozystack and Flux are not needed.

### Install the handbook and the lab

```bash
helm install handbook oci://ghcr.io/tym83/charts/kyvernetria-handbook --version 0.1.1 \
  --namespace kyvernetria-docs --create-namespace --wait
helm install lab oci://ghcr.io/tym83/charts/kyvernetria-lab --version 0.1.1 \
  --namespace kyvernetria-docs --wait
kubectl -n kyvernetria-docs port-forward service/lab 8080:80
```

Open <http://localhost:8080>. The handbook is at `service/handbook`. To publish a
site, add `--set host=lab.example.org`; the chart then creates an Ingress over
HTTP.

### Install KubeVirt

A Kyvernetria cluster runs on virtual machines, which Kubernetes starts with
[KubeVirt](https://kubevirt.io). Skip this step if
`kubectl get kubevirt --all-namespaces` shows an installation that is
`Deployed`.

The nodes of your cluster need hardware virtualization: `/dev/kvm` has to exist
on them. On rented virtual machines this is called nested virtualization and is
often switched off. The network of your cluster has to give every pod an address
that the others can route to: Calico does, and the network that kind installs by
default does not, so that the nodes cannot find each other. To try this in kind,
create the cluster with `disableDefaultCNI: true` and install Calico.

```bash
kubectl apply --server-side -f https://github.com/kubevirt/kubevirt/releases/download/v1.10.0/kubevirt-operator.yaml
kubectl apply -f https://github.com/kubevirt/kubevirt/releases/download/v1.10.0/kubevirt-cr.yaml
kubectl -n kubevirt wait kubevirt/kubevirt --for=condition=Available --timeout=15m
```

`--server-side` is necessary. Without it, kubectl refuses one of the definitions
with `metadata.annotations: Too long`.

### Create a cluster on virtual machines

This is the smallest cluster, with one control plane node and one worker. It
needs 3.5 GiB of memory and 40 GiB of disk space at most:

```bash
helm install demo oci://ghcr.io/tym83/charts/kyvernetria --version 0.1.1 \
  --namespace kyvernetria --create-namespace \
  --set controlPlane.replicas=1,controlPlane.memory=2Gi,workers.memory=1536Mi
kubectl -n kyvernetria get virtualmachineinstances
```

The two virtual machines appear in the list after a few seconds; repeat the last
command if it is still empty. For a mosaic, use `controlPlane.replicas=3`. The
machines install themselves after they have started, which took between 6 and 16
minutes in our tests; most of that is the download of the release from GitHub.
Wait for the control plane, and start a pod that forwards connections to it.
`kubectl port-forward` cannot do this alone, because it does not reach into a
virtual machine:

```bash
kubectl -n kyvernetria wait virtualmachine/demo-cp-0 --for=condition=Ready --timeout=30m
kubectl -n kyvernetria run tunnel --image=docker.io/alpine/socat:1.8.0.3 --port=6443 \
  -- TCP-LISTEN:6443,fork,reuseaddr TCP:demo:6443
kubectl -n kyvernetria wait pod/tunnel --for=condition=Ready
kubectl -n kyvernetria port-forward pod/tunnel 6443:6443
```

Leave the last command running. In another terminal, take the kubeconfig out of
its Secret, point it at the forwarded port, and look at the nodes:

```bash
kubectl -n kyvernetria get secret demo-admin-kubeconfig \
  -o go-template='{{index .data "admin.svc" | base64decode}}' > kyvernetria.kubeconfig
kubectl --kubeconfig kyvernetria.kubeconfig config set-cluster demo \
  --server https://localhost:6443 --tls-server-name demo.kyvernetria.svc
kubectl --kubeconfig kyvernetria.kubeconfig get nodes
```

```text
NAME            STATUS   ROLES           AGE   VERSION
demo-cp-0       Ready    control-plane   28s   v1.37.4-kyvernetria.0
demo-worker-0   Ready    <none>          15s   v1.37.4-kyvernetria.0
```

**A node loses its disk, etcd included, when its virtual machine is restarted
from outside, unless you set `storageClass`.** Set it to one of the storage
classes of your cluster before you create a cluster whose data matters.

### Remove

```bash
helm uninstall demo --namespace kyvernetria
helm uninstall handbook lab --namespace kyvernetria-docs
kubectl delete namespace kyvernetria kyvernetria-docs
```

The first command deletes the machines and everything stored in that cluster.
KubeVirt stays; its documentation describes
[how to remove it](https://kubevirt.io/user-guide/cluster_admin/updating_and_deletion/#deleting-kubevirt).

## On your own computer

### Create a mosaic in kind

[kind](https://kind.sigs.k8s.io/) runs a cluster in Docker containers. Four
nodes on one machine need about 8 GB of memory for Docker. On Linux, raise two
limits first, or some of the nodes do not start:

```bash
sudo sysctl fs.inotify.max_user_instances=512 fs.inotify.max_user_watches=524288
```

Then create the cluster. The node image is public and has both builds in it:

```bash
curl -fsSLO https://github.com/tym83/kyvernetria/releases/download/v0.3.0/mosaic.yaml
kind create cluster --config mosaic.yaml --image ghcr.io/tym83/kyvernetria/node:v1.38.0-kyvernetria.0
kubectl --context kind-kyvernetria get nodes
```

This cluster is for trying things out: its etcd does not wait for the disk. To
remove it, run `kind delete cluster --name kyvernetria`.

### Install kyvctl

`kyvctl` is `kubectl` with the commands of Kyvernetria, such as `mosaic`. Set
`OS` to `linux` or `darwin` and `ARCH` to `amd64` or `arm64`:

```bash
OS=linux ARCH=amd64
cd "$(mktemp -d)"
curl -fsSLO https://github.com/tym83/kyvernetria/releases/download/v0.3.0/kyvctl-v0.3.0-$OS-$ARCH.tar.gz
curl -fsSLO https://github.com/tym83/kyvernetria/releases/download/v0.3.0/SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS   # on macOS: shasum -a 256 --check --ignore-missing
mkdir -p ~/.local/bin && tar -xzf kyvctl-v0.3.0-$OS-$ARCH.tar.gz -C ~/.local/bin kyvctl
cd - && export PATH="$HOME/.local/bin:$PATH"
kyvctl --context kind-kyvernetria mosaic
```

The check has to print `OK`. For Windows there is
`kyvctl-v0.3.0-windows-amd64.tar.gz` in the same
[release](https://github.com/tym83/kyvernetria/releases/tag/v0.3.0). To remove
`kyvctl`, delete `~/.local/bin/kyvctl`.

## On your own machines

Kyvernetria installs on Ubuntu 24.04, on virtual machines or on hardware, with
2 vCPUs and 4 GB for each node. The archives
`kyvernetria-v0.3.0-linux-amd64.tar.gz` and `kyvernetria-v0.3.0-linux-arm64.tar.gz`
in the [release](https://github.com/tym83/kyvernetria/releases/tag/v0.3.0) have
everything that a node needs. The steps are in the README, in
[On virtual machines](README.md#on-virtual-machines-the-real-thing), and upgrades
are in [Operations](docs/OPERATIONS.md).

## When it does not work

**`cozypkg tap` fails with `exec: "flux": executable file not found in $PATH`.**
`cozypkg` downloads catalogs with the `flux` program. Install it as shown in
[Get cozypkg and flux](#get-cozypkg-and-flux).

**`cozypkg add` asks about Keycloak or another package you did not order.**
Press Ctrl-C and create the `Package` from the manifest above. If you have
answered the questions already, `kubectl get packages` shows what was created.
Delete what your platform did not have before, for example:

```bash
kubectl delete packages.cozystack.io cozystack.keycloak-operator cozystack.keycloak
```

Do not use `cozypkg del` for this. It also deletes every package that names
Keycloak as a dependency, and one of them is `cozystack.cozystack-engine`, the
core of the platform.

**The catalog is connected, but the applications do not appear.** Look at the
download, the catalog and the package, in this order:

```bash
kubectl -n cozy-system get ocirepository tap-kyvernetria-catalog
kubectl get packagesource kyvernetria.apps
kubectl get package kyvernetria.apps
```

The first one that is not `True` in the column `READY` says why in `STATUS`. If
the package does not exist, only `tap` has run: create the `Package`.

**`kubectl apply` answers `no matches for kind` or `the backend attempted to
redirect this request`.** The API server of Cozystack is restarting, which it
does whenever applications are added or removed. Try again after a few minutes.

**The chart fails with `no matches for kind "VirtualMachine"`.** The cluster has
no KubeVirt. [Install it](#install-kubevirt), or use
[kind](#on-your-own-computer).

**The machines run, but the nodes do not appear.** They are still installing.
Look at the machines first, then read the log on one of them. That needs
[virtctl](https://kubevirt.io/user-guide/user_workloads/virtctl_client_tool/) and
your public key in `sshKeys` from the beginning:

```bash
kubectl -n kyvernetria get virtualmachineinstances
virtctl -n kyvernetria ssh ubuntu@vmi/demo-cp-0 -c 'journalctl -u kyvernetria-bootstrap'
```

In Cozystack the names begin with `kyvernetria-`, for example
`kyvernetria-demo-cp-0`. A failed installation is repeated until it succeeds.

**The worker does not join, and its log says `waiting for a control plane
node`.** The machines cannot reach each other over the pod network. This is what
happens in kind with its default network; see [Install KubeVirt](#install-kubevirt).

**`kubectl port-forward service/demo` fails with `connection refused`.** It does
not reach into a virtual machine. Use the pod `tunnel` from
[Create a cluster on virtual machines](#create-a-cluster-on-virtual-machines).

**A machine stays in `Scheduling`.** No host has room for it, or none has
`/dev/kvm`:

```bash
kubectl -n kyvernetria describe pods -l kubevirt.io=virt-launcher
```

If the message is `Insufficient memory`, choose smaller nodes, or set
`controlPlane.memoryRequest` and `workers.memoryRequest` to a part of `memory`.
If it is `Insufficient devices.kubevirt.io/kvm`, switch on virtualization on the
hosts.

**`kubectl` complains about the certificate.** The kubeconfig points to
an address that is not in the certificate, which names the Service. Set
`--tls-server-name` as shown above.

**Pods of a network plugin, a storage driver or monitoring are refused.**
Kyvernetria's Immunity plugin protects against pods with far-reaching rights.
Mark the namespace of your infrastructure with
`kubectl label namespace monitoring kyvernetria.io/self=true`.

**Helm or the pod cannot download from ghcr.io.** Everything here is public and
needs no login. An expired login that is still stored on your machine is refused
nevertheless. Remove it with `helm registry logout ghcr.io` and
`docker logout ghcr.io`.

**`kubectl port-forward` says that the address is already in use.** Something on
your machine uses port 8080. Take another one, for example `18080:80`, and open
<http://localhost:18080>.

# The Kyvernetria catalog for Cozystack

[Русская версия](README.ru.md)

This directory is a package repository for the [Cozystack](https://cozystack.io) marketplace. After an administrator connects it, tenants find four applications in their catalog:

| Application | Kind | What it installs |
|---|---|---|
| [kyvernetria](repos/kyvernetria/packages/apps/kyvernetria/README.md) | `Kyvernetria` | A Kyvernetria cluster on virtual machines of the tenant |
| [kyvernetria-handbook](repos/kyvernetria/packages/apps/kyvernetria-handbook/README.md) | `KyvernetriaHandbook` | The project's documentation |
| [kyvernetria-lab](repos/kyvernetria/packages/apps/kyvernetria-lab/README.md) | `KyvernetriaLab` | Six exercises in the browser |
| [kyvernetria-workbench](repos/kyvernetria/packages/apps/kyvernetria-workbench/README.md) | `KyvernetriaWorkbench` | The three above in one order |

## Connect it

As an administrator of Cozystack:

```bash
cozypkg tap oci://ghcr.io/tym83/kyvernetria/catalog:v0.1.2
```

Then create a `Package`, which offers the applications to the tenants. [INSTALL.md](../INSTALL.md#connect-the-catalog-administrator) has its manifest, the programs that `tap` needs, how to update and remove the catalog, and the reason not to use `cozypkg add`.

The artifact and the image are signed by the workflow `publish.yml`, without a key that somebody would have to keep:

```bash
cosign verify ghcr.io/tym83/kyvernetria/catalog:v0.1.2 \
  --certificate-identity https://github.com/tym83/kyvernetria/.github/workflows/publish.yml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## Why virtual machines

Kyvernetria changes kube-apiserver, the scheduler, the controller manager, and the kubelet, so it needs a cluster of its own. We compared two ways to make one in a tenant.

**Virtual machines, the way we chose.** Every node is a KubeVirt machine that runs the project's own scripts from `deploy/vms`. A control plane node is a real node: it has a disk where x-inactivation records the build it picked, an address of its own, and a kubelet that restarts a crashing kube-apiserver. The mosaic and the escape therefore work as designed. The price is memory, at least 7.5 GiB for three control plane nodes and a worker, and minutes instead of seconds to start.

**A Kamaji TenantControlPlane with the project's images.** Cozystack's own Kubernetes application works this way and needs far less memory. Two things rule it out:

- Kamaji refuses the version. Its admission webhook answered our TenantControlPlane with `unable to create a TenantControlPlane with a Kubernetes version greater than the supported one, actually v1.37`, and Kyvernetria's version is v1.38.0-kyvernetria.0.
- The mosaic would lose its meaning. In Kamaji the kube-apiservers are replicas of one Deployment. The record in `/var/lib/kyvernetria` would live and die with a pod, so every rollout would draw the builds again, and all replicas advertise one address, so the mixed-version proxy could not tell which peer serves what.

The images themselves would start there: x-inactivation is installed in them under the name `kube-apiserver`. If Kamaji supports 1.38 one day, a cluster with one build per control plane becomes possible, but not a mosaic.

## How a cluster comes up

1. Helm creates three certificate authorities, a join token, and the administrator's certificate, and stores them in Secrets. No Job and no additional permissions are needed. At an upgrade the chart reads them back with `lookup`.
2. Each machine gets two small disks besides its own: one with scripts and settings from a ConfigMap, one with the Secret of its role.
3. `bootstrap.sh` downloads the release, checks its checksum, and runs `prepare-node.sh` and `install-kyvernetria.sh` from it.
4. The first control plane node runs `kubeadm init`, but only if none of the others serves the API. All other nodes join, as does a node that lost its disk. `bootstrap.sh` first removes the etcd member and the Node of its predecessor.
5. The first node installs flannel in a namespace marked `kyvernetria.io/self=true`, because the Immunity plugin would refuse its pods, and gives the administrator the role `cluster-admin`.

Leave `cpuLimit` empty. In our sandbox, three control plane nodes and a worker with whole vCPUs were installed and in use in three and a half minutes. Machines limited to 0.6 to 0.7 cores for two vCPUs froze several times on two of the hosts. We have not found the cause. As a precaution the machines restart themselves when their kernel detects a lockup, which keeps the disk. A machine that has frozen altogether has to be restarted from Cozystack, and then installs itself again.

## The handbook and the labs

`site/` turns the Markdown of this repository into the handbook and fails on a link that leads nowhere. `labs/` compiles x-inactivation, the two admission plugins, the Apgar score, and the voices to WebAssembly. The two applications that serve them share one image, `ghcr.io/tym83/kyvernetria/site`, and the same files are published on GitHub Pages.

The admission plugins are compiled unchanged. Four packages through which they are handed their clients are cut down to the core API group for the build (`labs/slim`), which makes the module 42 MB instead of 71 MB, or 8 MB compressed.

There is no runner Job, because every exercise runs in the browser.

## Work on it

```bash
make -C marketplace check       # charts, entries, references; every check is also tried on a broken copy
make -C marketplace test        # the scripts that run on a node
make -C marketplace validate    # Cozystack's validator; tools/cozypkg.sh builds it
make -C marketplace gen         # the catalog entries, after a change of a schema, an icon, or appdefs.yaml
make -C marketplace lab-test    # builds the site and solves every lab in a browser, needs Docker
```

`tools/sandbox-e2e.sh` installs the applications into a tenant namespace with helm and checks that they work. The site then comes from ConfigMaps instead of the image. This does not prove `cozypkg tap`, the catalog entries in the dashboard, or the releases that the workbench orders.

## Publish a version

1. Set the version in `index/kyvernetria.yaml` and in the `image` of the handbook and the lab, and run `make gen`.
2. After the merge, push the tag `catalog-vX.Y.Z`. Tags that begin with `v` release the distribution.
3. Run `gh workflow run publish.yml --ref main -f version=vX.Y.Z`. It must run from `main`: the ref is part of the identity that signs, and the index names one identity for all versions.

New packages on ghcr.io are private until somebody makes them public in their settings.

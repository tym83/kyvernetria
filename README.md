# Kyvernetria (a.k.a. Femenetes)

Kyvernetria is a distribution based on Kubernetes whose behaviour follows
evidence-based **average** sex differences between women and men.
*Kubernetes* is Greek for "helmsman" (κυβερνήτης). *Kyvernetria*
(κυβερνήτρια) is the feminine form of the same word.

It is a joke with a serious constraint: every behaviour borrowed from a sex
difference must rest on published research, stated accurately. Each claim
is checked against primary sources in [docs/RESEARCH.md](docs/RESEARCH.md),
which also lists what we deliberately do **not** model and why.

> **Averages, not people.** For almost every psychological trait, the
> distributions for women and men overlap heavily (for most, by 85% or
> more). Nothing here describes or predicts any individual. Many of these
> differences have social as well as biological causes.

Kyvernetria is a build of Kubernetes, not an add-on. The changes live inside
kube-apiserver, kube-scheduler, kube-controller-manager and the CLI. Apart
from the changes listed below, upstream behaviour is unchanged.

To install it, see [INSTALL.md](INSTALL.md): in kind on your computer, on virtual
machines in any Kubernetes with KubeVirt, in Cozystack, or on machines of your own.

## What is different

| Behaviour | Upstream Kubernetes | Kyvernetria | Research basis |
|---|---|---|---|
| Control plane | Every node runs the same build | **Mosaic**: each control-plane node carries two kube-apiserver builds from two minor releases and silences one at random, for good, at first boot. A crash-looping apiserver build is escaped by switching to the other | Random, clonal X-inactivation; ~15–25% of X-linked genes escape it. X-linked red-green colour blindness: ~8% of men vs ~0.5% of women of Northern European ancestry |
| Admission | Anything valid is admitted | **Immunity**: outside namespaces marked *self*, pods are rejected on create and update, and ephemeral containers (`kubectl debug`) too, if they carry an antigen: privileged containers, added capabilities, privilege escalation, host namespaces, host ports, hostPath volumes, unconfined seccomp or AppArmor, or unpinned images. A safety net, not a security boundary: see [Things to know](#things-to-know-before-running-it) | Stronger average innate and adaptive immune responses |
| ...and its side effect | | Sometimes legitimate infrastructure is attacked: `kyvctl diagnose autoimmune` finds it | Autoimmune disease is about twice as common in women |
| Deleting pods | `--force --grace-period=0` kills at once | **NoBruteForce**: an immediate delete of a running pod is refused until someone annotates it `kyvernetria.io/discussed=true`. A speed bump, not access control | Lower average physical aggression (moderate to large) |
| Getting rid of a bad pod | Kill it | `kyvctl exclude pod/x`: it keeps running and stays Ready, but no Service sends it traffic | Indirect aggression shows little or no sex difference |
| Default resource requests | A container that requests nothing gets nothing: BestEffort, counted as free, evicted first | **StartingDose**, in namespaces labelled `kyvernetria.io/dosing=start-low`: such containers get a small starting request (50m CPU, 64Mi memory). Values anyone set, including LimitRange defaults, always win | Sex differences in pharmacokinetics: at the same dose women usually reach higher drug levels (76 of 86 drugs with sex differences in pharmacokinetics), and "one dose fits all" overmedicates them; the FDA's fix for zolpidem was a lower starting dose |
| Support window | ~14 months per minor, then end of life | Upstream's window plus 30 days of upgrade grace, about 7% longer. `kyvctl support` shows where the cluster stands. The grace brings no fixes: nobody patches a minor after upstream end of life | Female life expectancy at birth is ~7% longer (WHO: 75.7 vs 70.6 years) |
| Termination grace period | 30 s | 300 s: pods get time to finish | Higher average agreeableness (d ≈ 0.48) |
| Event retention | 1 hour | 30 days, with `kyvctl remember deploy/x` telling the workload's story, including pods that no longer exist and workloads already deleted | Small female advantage in episodic memory (g ≈ 0.19) |
| Scheduling | Pods land anywhere they fit | **PlaceMemory**: the scheduler prefers nodes a workload already lived on, so caches and local volumes stay warm | Small-to-moderate, task-dependent female advantage in object-location memory |
| Service graph | Pods are cattle; links between them are implicit | **Relationships** are API objects: `kubectl get relationships` shows who serves whom and who talks to whom | People-vs-things interest, one of the largest psychological sex differences (d ≈ 0.93; distributions still overlap ~64%) |
| Capacity warnings | Silent until pods stop fitting | **Worry** controller warns at 70% of allocatable, and says when it relaxes. `kyvctl calm` folds the extra noise into a short list | Higher average neuroticism (d ≈ 0.39, self-report, large overlap): modelled as earlier vigilance |
| Scheduling failures | `0/3 nodes are available: 3 Insufficient cpu.` | `We couldn't place shop/api yet: every node is short on CPU. We'll try again as soon as something changes. (0/3 nodes are available: 3 Insufficient cpu.)` | More social, person-directed wording (small effect). Not longer: women and men speak a similar number of words per day |
| CLI errors | Terse | `kyvctl` explains common errors in a sentence, and after the same command fails three times within a few minutes it suggests stepping back. Its history keeps only hashes of commands, never their text | Small female advantage in emotion recognition (d ≈ 0.19); repetition is the only signal a CLI has |
| Launching a service | Apply it and hope there is room | **Gestation**: `kyvctl conceive` reserves room ahead of the launch with placeholder pods that grow in trimester steps (any real pod preempts them, and the cluster autoscaler adds nodes for them), and screens the service every trimester: image, Secrets and ConfigMaps by name, volumes, quota, probes, requests, disruption budget. `kyvctl deliver` releases the room | Maternal plasma volume grows by about half, mostly before term |
| The launch itself | Watch the rollout | An **Apgar score** at one and five minutes: ready replicas, restarts, warnings, endpoints, OOM kills, 0–2 each. Below 7 at five minutes the Deployment goes back to its previous revision (opt-out). `kyvctl apgar` shows it sign by sign | The Apgar score (Apgar 1953; AAP and ACOG) |
| The first days | Like any other day | **Newborn care** for 72 hours: a priority bump that halves every 24 hours and never preempts anyone (NewbornCare admission plugin), an extra replica, a PodDisruptionBudget, stricter alerts. It goes home only to **two named caregivers** | Maternal antibodies protect a newborn and wane. Caregiving shapes fathers' brains as well as mothers' (Abraham et al. 2014): care is shared, not gendered |
| Growth | `kubectl top`, now | `kyvctl growth`: percentile bands (3rd to 97th) from the service's own history, against its requests: "outgrowing its requests", "falling behind its own curve — check" | WHO growth charts |
| A service that leaves | Gone without a trace | The cluster keeps a small record of every service it gave birth to: `kyvctl remember` | Fetal cells can persist in the mother for decades (Bianchi et al. 1996) |
| Health checks | Ready means healthy | `kyvctl checkup` looks past Ready: in Ready pods it finds containers that restarted in the last hour, a last exit by OOM kill, and readiness probes that cannot see the application (none, an open port only, or a command that always succeeds) | Autism in girls and women is under-diagnosed, partly because it often presents in ways current criteria were not built to see, camouflaging among them (evidence still developing) |
| Monitoring | CPU alerts | CPU alerts plus the "accompanying symptoms": latency creep, DNS jitter, slow storage ([deploy/addons/alerts.yaml](deploy/addons/alerts.yaml)) | In heart attacks chest pain is the most common symptom for both sexes, but women more often have accompanying symptoms that get missed |

## The mosaic control plane

Women's tissues are cellular mosaics. Early in development each cell silences
one of its two X chromosomes at random, and all of that cell's descendants
keep the choice, so a tissue mixes two cell populations, often in a skewed
rather than a 50:50 ratio. Engineers know the same idea as N-version
programming: nodes running different builds do not share every bug.

Each control-plane node carries both alleles of kube-apiserver, behind a
small wrapper, `x-inactivation`:

```text
/usr/local/bin/kube-apiserver      x-inactivation
/usr/local/bin/kube-apiserver.Xm   built from Kubernetes v1.38.0 + Kyvernetria
/usr/local/bin/kube-apiserver.Xp   built from Kubernetes v1.37.4 + Kyvernetria
```

kube-controller-manager and kube-scheduler always run the older allele (Xp).
The version skew policy forbids them from being newer than any apiserver they may
talk to, so only kube-apiserver varies from node to node.

- **Inactivation.** On the first boot of a node, the wrapper picks Xm or Xp
  for that node's kube-apiserver at random and records the choice in
  `/var/lib/kyvernetria`. Every later start on that node inherits it.
- **Mosaic.** Across three control-plane nodes you usually get both alleles.
  `kyvctl mosaic` shows which node expresses which. An Xm apiserver runs with
  `--emulated-version` set to the Xp minor (1.37), so both alleles serve the
  same API and the same feature-gate defaults and differ only in their code.
  The upstream mixed-version peer proxy is enabled (`--peer-ca-file`), so a
  request for a resource one apiserver does not serve is forwarded to a peer
  that does.
- **Escape.** In biology, genes escape inactivation one by one; here the only
  gene that can escape is kube-apiserver. If it crashes for real (a non-zero
  exit or a signal within 2 minutes of starting) 5 times within 10 minutes,
  the node switches its apiserver to the other allele. A node escapes at most
  once per boot and at most once in 24 hours, and escape is suspended during
  upgrades.
- **Honest limits.** Two builds are diverse, not independent: the classic
  N-version experiment (Knight & Leveson 1986) found far more coincident
  failures than independence predicts. Emulation also narrows the
  diversity: the Xm build runs 1.37 semantics, so the alleles share one API
  contract and differ only in implementation. And a mosaic cluster
  permanently runs the mixed-version configuration that upstream supports
  during an upgrade.

Node components (kubelet, kube-proxy) are built from the older allele, as the
skew policy requires.

## kyvctl

`kyvctl` is `kubectl`, built from the same tree, with these commands added:

```text
kyvctl remember deploy/api          the workload's story from 30 days of events
kyvctl relationships [-A] [name]    who serves whom, who talks to whom
kyvctl exclude pod/api-7f9c-x2kq    leave a pod out of Services without killing it
kyvctl include pod/api-7f9c-x2kq    let it back in
kyvctl calm [-A] [--since 6h]       fold a flood of warnings into the few that matter
kyvctl diagnose autoimmune          workloads the Immunity plugin rejects that look like your own
kyvctl mosaic                       which kube-apiserver allele each control-plane node expresses
kyvctl support [--on 2027-11-01]    how long each minor the cluster runs is supported
kyvctl conceive web --due 2026-11-01 --size 500m/512Mi --replicas 3
                                    plan a launch: reserve room, screen every trimester
kyvctl screen web                   prenatal screening, now
kyvctl deliver web [--again]        launch it: release the room, score it, look after it
kyvctl apgar web|deploy/web         the launch's Apgar scores, sign by sign
kyvctl growth web                   its use against its own trajectory and its requests
kyvctl remember [--all]             the services born here that have left
kyvctl checkup [-A] [-l selector]   Ready pods that show what Ready doesn't
kyvctl housework                    what the cluster spends on keeping itself running, and who does it
kyvctl ceiling [-A]                 containers held down by their CPU limit while the node has CPU to spare
kyvctl paygap [-A]                  the same work with different requests and limits
kyvctl walkhome node/NAME           empty a node one pod at a time, each when the one before has arrived
kyvctl voices [list|show ID]        a woman's voice, with its sources
```

Most of them work on any Kubernetes cluster, not only on Kyvernetria.

## Social experience

The table above is about average sex differences. Four commands are about
something else: how women are treated. That is social experience and not
biology, so it has its own section in
[docs/RESEARCH.md](docs/RESEARCH.md#social-experience-not-biology), with
primary sources, years and countries. Each command asks a question an
administrator should ask anyway.

| Command | What it answers | The experience it is named after |
|---|---|---|
| `kyvctl housework` | How much CPU and memory go to sidecars, DaemonSets, CronJobs and system namespaces, which workloads do that work, and which of them request nothing, so that the scheduler counts them as free | Women do 76.2% of the world's hours of unpaid care work (ILO 2018, 64 countries) |
| `kyvctl ceiling` | Which containers were throttled by their own CPU limit while their node had idle CPU, from the kubelets' cAdvisor metrics | Women held 30.5% of managerial positions worldwide in 2025 and about 40% of all jobs (UN 2026) |
| `kyvctl paygap` | Which containers run the same image and command and use about as much, yet have different requests or limits | The median full-time woman earns 10.1% less than the median man across the OECD (2024). In 15 countries a gap of 7% to 26% remains in the same occupation at the same employer (Penner et al. 2023) |
| `kyvctl walkhome` | Whether each pod leaving a node has arrived: the next one sets off only when the replacement is Ready elsewhere and back in its Services | 67% of women and 78% of men feel safe walking alone at night where they live (Gallup, 144 countries, 2024) |

The first three only read. They need metrics to say anything about use:
`ceiling` asks each kubelet through the API server (`get` on `nodes/proxy`),
`housework` and `paygap` use metrics-server. Without access they say what
they could not see and guess nothing. `walkhome` cordons the node and evicts
through the Eviction API, so PodDisruptionBudgets and grace periods hold;
Ctrl-C stops it between two pods, and `--dry-run` shows the plan. Details
are in [docs/OPERATIONS.md](docs/OPERATIONS.md#housework-ceiling-paygap-and-walkhome).

### Voices

`kyvctl voices` tells one true story, or a fragment of one, from a
collection compiled into the binary: women from different countries,
centuries and worldviews, in short retellings, with a brief quotation where
the source allows it. A story rests on a primary source or on two
independent ones, every source is listed, and what is disputed is marked so.
The collection and its rules live in [docs/voices](docs/voices/README.md),
and a test enforces them.

```bash
kyvctl voices                                # one at random
kyvctl voices list --theme unpaid_work       # also --country, --region and --kind
kyvctl voices show martha-ballard -o json
```

Voices speak only when asked. No other command prints them and they never
reach the cluster's events. The one exception has to be requested too: with
`--voices`, the four commands above add a voice and a statistic on their
theme.

## Gestation: launching a service

A new service is planned, carried, born and looked after:

```text
$ kyvctl conceive web -n shop --due 2026-11-01 --size 500m/512Mi --replicas 3
Conceived shop/web, due 2026-11-01 (in 28 days).
Room for its 3 replicas, and one more for newborn care, is reserved in trimester steps.
It is screened every trimester; for a look now: kyvctl screen web -n shop

$ kubectl -n shop apply -f web.yaml        # the Deployment, paused or with replicas: 0
$ kyvctl deliver web -n shop               # on the day
$ kyvctl apgar web -n shop
```

Five minutes after delivery an event says, for example,
`web arrived. Apgar 9 at five minutes. Welcome.` A launch scoring below 7
goes back to the revision it came from. For 72 hours it is protected, and
it goes home from newborn care once two people are named as its caregivers:

```bash
kubectl -n shop annotate deployment web kyvernetria.io/primary-caregiver=alice kyvernetria.io/secondary-caregiver=bob
```

The kyvernetria-gestation-controller in kube-controller-manager does the
work; `kubectl get gestations` shows where each launch stands. Every amount
and duration is an engineering choice; [docs/RESEARCH.md](docs/RESEARCH.md)
(claims 38 to 44) says which principle each one borrows, and
[docs/OPERATIONS.md](docs/OPERATIONS.md#gestation) what it does to a cluster.

## Build and run

Requirements: Go and [crane](https://github.com/google/go-containerregistry/tree/main/cmd/crane)
(installed automatically). Docker and [kind](https://kind.sigs.k8s.io/) only for the kind variant.

```bash
hack/build.sh binaries   # fetch both upstream tags, patch, compile (no Docker needed)
```

Each [release](https://github.com/tym83/kyvernetria/releases) has the same
things ready-made: `kyvctl` for Linux, macOS and Windows, the archive for
nodes (`kyvernetria-<release>-linux-<arch>.tar.gz`), their checksums, and
images for amd64 and arm64 in `ghcr.io/tym83/kyvernetria`.

Each tree is compiled with the Go version it pins, or a later patch release
when that one has known vulnerabilities, and with upstream's build
tags. Images are named `ghcr.io/tym83/kyvernetria/<component>:<version>`;
the installer imports them into containerd on each node and pins them, so
containerd never garbage-collects them. The one exception is the kind node
image, which keeps `registry.k8s.io/...` names inside itself because kind
looks images up there (see [docs/OPERATIONS.md](docs/OPERATIONS.md)).

### On virtual machines (the real thing)

Three control-plane VMs and a worker, 2 vCPU / 4 GB each, Ubuntu 24.04:

```bash
ARCH=amd64 hack/build.sh binaries && ARCH=amd64 hack/build.sh release   # _output/release-amd64
# on every node, as root:
deploy/vms/prepare-node.sh <cp1-ip> <cp2-ip> <cp3-ip>   # kernel modules, sysctls, containerd, CNI, local API load balancer
cd release-amd64 && ./install-kyvernetria.sh            # binaries, kubelet unit, pinned images
# on the first control-plane node:
kubeadm init --config kubeadm.yaml --upload-certs       # set ADVERTISE_ADDRESS first
# then kubeadm join the other nodes, and install a CNI
# on every node, once it has joined (the installer suspends escapes meanwhile):
./install-kyvernetria.sh --joined                       # kubelet via local haproxy, escapes on
```

`prepare-node.sh` verifies the SHA-256 checksum of everything it downloads.
Every node runs a local haproxy on `127.0.0.1:6444` in front of all three
apiservers, so the cluster needs no external load balancer. Upgrades and
day-2 operations are described in [docs/OPERATIONS.md](docs/OPERATIONS.md).

### In kind (a quick look)

```bash
hack/build.sh images     # kind node image with both alleles
kind create cluster --config deploy/kind/mosaic.yaml --image kyvernetria/node:v1.38.0-kyvernetria.0
```

or, without building anything:

```bash
kind create cluster --config deploy/kind/mosaic.yaml --image ghcr.io/tym83/kyvernetria/node:v1.38.0-kyvernetria.0
```

Four nodes on one machine need about 8 GB for Docker and raised inotify limits
(`fs.inotify.max_user_instances=512`, `fs.inotify.max_user_watches=524288`).
The kind config runs etcd without fsync; use it only for throwaway clusters.

### On kuberoot

Kyvernetria is also a distribution of [kuberoot](https://github.com/kuberoot-dev/kuberoot),
an immutable OS for Kubernetes nodes: `distro/kuberoot/kyvernetria` holds the
distribution and `hack/kuberoot.sh` overlays it onto a kuberoot checkout and
drives kuberoot's own builder:

```bash
hack/kuberoot.sh build amd64                        # Kyvernetria's binaries, then kuberoot's image
hack/kuberoot.sh media amd64 kuberoot.datastore=etcd   # etcd, so more control planes can join
hack/kuberoot.sh node kyv-cp-1 amd64
```

The image carries both kube-apiserver alleles and Kyvernetria's Xp builds
of every other component. There is no wrapper and no static pod: kinit,
kuberoot's PID 1, supervises kube-apiserver as one of kuberoot's service
alternatives. It silences one allele at random on each node's first boot
and keeps the choice, and it escapes a crash-looping allele to the other.
The node publishes its choice as the label
`alternative.kuberoot.dev/kube-apiserver`, which `kyvctl mosaic` reads, and
in `kubectl get nodeservices kube-apiserver` (`status.alternative`). Join
two more control planes as kuberoot describes, and the cluster is a mosaic.
This path needs a kuberoot with service alternatives
([kuberoot-dev/kuberoot#46](https://github.com/kuberoot-dev/kuberoot/pull/46));
the differences from the kubeadm path are in
[docs/OPERATIONS.md](docs/OPERATIONS.md#on-kuberoot).

### In Cozystack

[marketplace/](marketplace/README.md) is a catalog for
[Cozystack](https://cozystack.io), a platform for building clouds. An
administrator connects it once:

```bash
cozypkg tap oci://ghcr.io/tym83/kyvernetria/catalog:v0.1.1
```

and creates a `Package`, as [INSTALL.md](INSTALL.md#connect-the-catalog-administrator)
shows.

Tenants then order Kyvernetria like any other application: a cluster on
virtual machines, this documentation, six labs that run in the browser, or all
of it as one workbench. The same charts install with helm, from a clone of
this repository:

```bash
helm install kyvernetria-example marketplace/repos/kyvernetria/packages/apps/kyvernetria \
  --namespace tenant-example
kubectl -n tenant-example get secret kyvernetria-example-admin-kubeconfig \
  -o jsonpath='{.data.admin\.svc}' | base64 -d > kyvernetria.kubeconfig
kyvctl --kubeconfig kyvernetria.kubeconfig mosaic       # from a pod or VM in Cozystack
```

```console
NODE                         ALLELE VERSION                    NOTE
kyvernetria-example-cp-0     Xm     v1.38.0-kyvernetria.0      emulating 1.37
kyvernetria-example-cp-1     Xp     v1.37.4-kyvernetria.0
kyvernetria-example-cp-2     Xm     v1.38.0-kyvernetria.0      emulating 1.37; 2 restarts (an escape switches allele after repeated crashes)

Mosaic: 2 Xm, 1 Xp. A bug in either build leaves the other half serving.
```

The administrator's kubeconfig is in a Secret of the tenant. By default a node
keeps its disk only as long as its virtual machine runs; set `storageClass` for
a cluster whose data matters. See
[the application's page](marketplace/repos/kyvernetria/packages/apps/kyvernetria/README.md).

The labs are also at <https://tym83.github.io/kyvernetria/>.

## What it looks like

From a kind cluster built from this release (December 2026). Each control-plane
node picked its apiserver allele at first boot:

```text
$ kyvctl mosaic
NODE                         ALLELE VERSION                    NOTE
kyvernetria-control-plane    Xp     v1.37.4-kyvernetria.0
kyvernetria-control-plane2   Xm     v1.38.0-kyvernetria.0      emulating 1.37; ...
kyvernetria-control-plane3   Xp     v1.37.4-kyvernetria.0

Mosaic: 1 Xm, 2 Xp. A bug in either build leaves the other half serving.
```

A service that looks calm in `kubectl top`, because its limit lets it use no
more:

```text
$ kyvctl ceiling -n shop
NAMESPACE  WORKLOAD        POD                       CONTAINER  HELD DOWN        USED  LIMIT  IDLE ON ITS NODE
shop       deploy/pricing  pricing-757478654c-czrqj  pricing    77% of the time  94m   100m   11721m on kyvernetria-worker2
```

With the limit raised to 1 CPU, `kubectl top` showed 277m. Then a node was
emptied for maintenance:

```text
$ kyvctl walkhome node/kyvernetria-worker
kyvernetria-worker is cordoned: nobody new comes in.
5 pods to walk home, one at a time.
...
[4/5] shop/storefront-7469c878cd-crxcn
  set off
  storefront-7469c878cd-httjq is on its way on kyvernetria-worker2
  got home: storefront-7469c878cd-httjq is Ready on kyvernetria-worker2 after 6s, back in svc/storefront
...
Everyone is home. kyvernetria-worker is empty and stays cordoned; when it is back: kyvctl uncordon kyvernetria-worker
```

The rest is from a run on four VMs (September 2026), with v1.37.0 as Xm and
v1.36.4 as Xp.

Crashing kube-apiserver on kyv-cp-3 five times makes the node escape
(illustrative; controller manager and scheduler stay on Xp):

```text
x-inactivation[kube-apiserver]: 5 crashes within 10m0s on Xp: escaping inactivation, kube-apiserver now expresses Xm
```

Installing a CNI met the immune system first:

```text
$ kyvctl diagnose autoimmune
The immune system is rejecting 1 workload; 1 look like your own tissue.

  kube-flannel/daemonset/kube-flannel-ds  x16  probably self (autoimmune)
    pod uses the host network; volume "run" mounts a host path; ...

To restore tolerance for what is yours:
  kyvctl label namespace kube-flannel kyvernetria.io/self=true
```

Relationships, a refused force delete, and messages from the scheduler and the
worry controller:

```text
$ kyvctl relationships -n shop
shop
  deploy/api               --talks-to--> svc/db
  deploy/frontend          --talks-to--> svc/api
  svc/api                  --serves--> deploy/api
  svc/db                   --serves--> deploy/db

$ kubectl delete pod api-5d585455bf-44xsx --force --grace-period=0
Error from server (Forbidden): ... kyvernetria: let's talk first. Pod shop/api-5d585455bf-44xsx is still
running and would be cut off without a chance to finish. ...

FailedScheduling: We couldn't place shop/greedy yet: 3 nodes have a taint the pod doesn't tolerate,
1 node is short on CPU. We'll try again as soon as something changes. (0/4 nodes are available: ...)

Worried: CPU requests on kyv-w-1 reached 100% of allocatable. Nothing is failing yet; I'm telling you early.

$ etcdctl lease timetolive <event lease>
lease 74afa0d0f3084397 granted with TTL(2592060s)    # 30 days
```

## How it is built

Kyvernetria is maintained as a patch set on upstream Kubernetes, so it can
follow new releases:

- `kubernetes/overlay/` holds the new code: the admission plugins, the
  scheduler plugin, the controllers, `kyvctl`, and shared packages.
- `kubernetes/patches/` holds the small edits to upstream files that wire the
  new code in and change defaults. The same series applies to both alleles;
  `1.37/` adds a helper that 1.38 already has.
- `hack/apply.sh <kubernetes-checkout>` turns an upstream tree into a
  Kyvernetria tree.
- `hack/update-test-expectations.sh <tree>` updates upstream unit tests that
  pin the old defaults. Only expected values change, never test logic.
- `x-inactivation/` is the mosaic wrapper (kubeadm path).
- `distro/kuberoot/kyvernetria/` is the kuberoot distribution and
  `hack/kuberoot.sh` builds it.
- `marketplace/` is the Cozystack catalog, with the handbook and the labs.

Supported upstream releases: v1.38.0 (Xm) and v1.37.4 (Xp). A release is
supported as long as its older minor: until 2027-11-27 for this one (1.37's
upstream end of life, 2027-10-28, plus the 30-day upgrade grace). See
[docs/OPERATIONS.md](docs/OPERATIONS.md#support-window).

## Things to know before running it

- **Moving an existing cluster to Kyvernetria restarts workloads.** The pod
  template default for `terminationGracePeriodSeconds` changes from 30 to 300,
  so templates without an explicit value change once. Upstream's own tests warn
  about exactly this.
- **Immunity is strict.** Namespaces running infrastructure (CNI, storage,
  monitoring) need `kubectl label namespace <ns> kyvernetria.io/self=true`.
  `kube-system`, `kube-public`, `kube-node-lease` and `local-path-storage` are
  tolerated by default, and so is a namespace kubepkg (kuberoot's package
  manager) made privileged for a package (`kubepkg.dev/pod-security=privileged`).
- **Immunity is not a security boundary.** Anyone allowed to label namespaces
  can opt a namespace out, and NoBruteForce is only a speed bump. Keep Pod
  Security Admission and RBAC in place; Immunity does not replace them. More
  security notes are in [docs/OPERATIONS.md](docs/OPERATIONS.md).
- **StartingDose changes a pod's QoS class.** A dosed pod is Burstable, not
  BestEffort, and it counts against `requests.*` quotas, which upstream
  would have refused it under. It only acts in namespaces that opt in.
- **Gestation reaches out.** Prenatal screening asks image registries,
  anonymously, whether an image exists, from kube-controller-manager. It never
  reads pull secrets; a private image is reported as "can't check". Growth
  charts need metrics-server. See [docs/OPERATIONS.md](docs/OPERATIONS.md#gestation).
- **Upgrades** have their own procedure, described in
  [docs/OPERATIONS.md](docs/OPERATIONS.md).
- **Events live 30 days**, so etcd holds many more of them. Put events in a
  dedicated etcd (`--etcd-servers-overrides=/events#<endpoints>`); see
  [docs/OPERATIONS.md](docs/OPERATIONS.md).
- **Choose subnets that nothing below uses.** On VMs whose resolver is a
  cluster DNS service (inside Cozystack it is 10.96.0.10), a colliding
  `serviceSubnet` lets kube-proxy hijack the nodes' own DNS. The VM config uses
  10.112.0.0/16.

## Not yet implemented

These are mapped in [docs/RESEARCH.md](docs/RESEARCH.md) but not built:
sustained-load tuning (greater fatigue resistance at submaximal effort; the
effect is task-specific, and we have not found a Kubernetes analogue that is
honest and harmless, see claim 7), and early adoption of alpha APIs with
strict label conventions (women lead most language change from below; we
found no version of it that is both faithful to the claim and safe for a
cluster, see claim 31).
Log "sniffing" was dropped: the sense-of-smell advantage is small to trivial.

## Trademark and conformance

Kubernetes is a registered trademark of The Linux Foundation. Kyvernetria is
not a Certified Kubernetes product: its changed defaults (admission plugins on
by default, a 300 s grace period) would not pass conformance. Kyvernetria is
not affiliated with or endorsed by the Kubernetes project, the CNCF or The
Linux Foundation.

## License

Apache License 2.0, like Kubernetes. Kyvernetria modifies upstream Kubernetes
files; [NOTICE](NOTICE) lists them.

#!/usr/bin/env bash
# Turns a plain Ubuntu virtual machine into a node of a Kyvernetria cluster.
# Runs as a systemd service until it succeeds, and does nothing on later boots.
#
# The work itself is done by the scripts of the Kyvernetria release
# (deploy/vms in its repository): prepare-node.sh and install-kyvernetria.sh.
# This one decides which nodes to join and whether to start a new cluster.
#
# Two disks come with the machine: "kyvscripts" with this script and node.env,
# and "kyvidentity" with the Secret of the node's role.
set -euo pipefail

scripts="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=/dev/null
source "${scripts}/node.env"
node="$(hostname)"
state=/var/lib/kyvernetria-bootstrap
identity=/run/kyvidentity
work=/var/lib/kyvernetria-release
pki=/etc/kubernetes/pki
export KUBECONFIG=/run/kyvernetria-admin.conf

say() { echo "kyvernetria-bootstrap: $*"; }
die() { say "$*" >&2; exit 1; }

# prepare_disk moves what grows (images, etcd, pods, the binaries) from the small root disk
# of a containerDisk to the machine's data disk. Machines with a persistent
# root disk have no data disk.
prepare_disk() {
  local disk=/dev/disk/by-id/virtio-kyvdata dir
  [ -e "${disk}" ] || return 0
  if ! blkid "${disk}" >/dev/null; then
    say "formatting the data disk"
    mkfs.ext4 -q -L kyvdata "${disk}"
  fi
  mkdir -p /data
  grep -q ' /data ' /etc/fstab || echo 'LABEL=kyvdata /data ext4 defaults,nofail 0 2' >> /etc/fstab
  mountpoint -q /data || mount /data
  for dir in /var/lib/containerd /var/lib/etcd /var/lib/kubelet /var/log/pods /usr/local/bin "${work}"; do
    mkdir -p "/data${dir}" "${dir}"
    grep -q " ${dir} " /etc/fstab || echo "/data${dir} ${dir} none bind,nofail,x-systemd.requires-mounts-for=/data 0 0" >> /etc/fstab
    mountpoint -q "${dir}" || mount "${dir}"
  done
}

# fetch_release downloads the release archive and refuses one whose checksum
# is not the one the chart records.
fetch_release() {
  local arch sum archive="${work}/release.tar.gz"
  [ ! -e "${work}/release/install-kyvernetria.sh" ] || return 0
  case "$(uname -m)" in
    x86_64) arch=amd64 sum="${SHA256_AMD64}" ;;
    aarch64) arch=arm64 sum="${SHA256_ARM64}" ;;
    *) die "there is no Kyvernetria release for $(uname -m)" ;;
  esac
  mkdir -p "${work}"
  say "downloading Kyvernetria ${RELEASE} for ${arch}"
  curl -fsSL --retry 5 --retry-all-errors -o "${archive}" \
    "https://github.com/tym83/kyvernetria/releases/download/${RELEASE}/kyvernetria-${RELEASE}-linux-${arch}.tar.gz"
  echo "${sum}  ${archive}" | sha256sum --check --quiet || die "the archive is not the released one"
  rm -rf "${work}/unpacked"
  mkdir "${work}/unpacked"
  tar -xzf "${archive}" -C "${work}/unpacked" --strip-components=1
  mv "${work}/unpacked" "${work}/release"
  rm "${archive}"
}

# address prints the IPv4 address of a node, waiting until DNS knows it.
address() { # name
  local ip
  for _ in $(seq 60); do
    ip="$(getent ahostsv4 "$1" | awk 'NR == 1 { print $1 }')"
    if [ -n "${ip}" ]; then
      echo "${ip}"
      return
    fi
    sleep 5
  done
  die "DNS has no address for $1 after five minutes"
}

own_address() { ip -4 route get 1.1.1.1 | sed -n 's/.* src \([0-9.]*\).*/\1/p'; }

ready() { # ip
  [ "$(curl -s --max-time 3 --cacert "${identity}/ca.crt" "https://$1:6443/readyz" || true)" = ok ]
}

listening() { # ip
  timeout 3 bash -c "exec 3<>/dev/tcp/$1/6443" 2>/dev/null
}

wait_ready() { # ip seconds
  local deadline=$((SECONDS + $2))
  until ready "$1"; do
    [ "${SECONDS}" -lt "${deadline}" ] || return 1
    sleep 5
  done
}

# place_keys puts the cluster's certificate authorities where kubeadm looks
# for them, so that every control plane node issues its own certificates and
# none has to be copied from another node.
place_keys() {
  local file
  install -d -m 0700 "${pki}/etcd"
  for file in ca front-proxy-ca; do
    install -m 0644 "${identity}/${file}.crt" "${pki}/${file}.crt"
    install -m 0600 "${identity}/${file}.key" "${pki}/${file}.key"
  done
  install -m 0644 "${identity}/etcd-ca.crt" "${pki}/etcd/ca.crt"
  install -m 0600 "${identity}/etcd-ca.key" "${pki}/etcd/ca.key"
  install -m 0600 "${identity}/sa.key" "${pki}/sa.key"
  openssl rsa -in "${pki}/sa.key" -pubout -out "${pki}/sa.pub" 2>/dev/null
}

write_config() { # init|join
  local hash
  hash="$(openssl x509 -pubkey -noout -in "${identity}/ca.crt" | openssl pkey -pubin -outform der | sha256sum | cut -d' ' -f1)"
  (
    umask 077
    TOKEN="$(cat "${identity}/token")" CA_HASH="sha256:${hash}" ADDRESS="${own}" API_NAMES="${API_NAMES}" \
      CONTROL_PLANE="${control_plane}" python3 "${scripts}/kubeadm-config.py" "$1" "${work}/release/kubeadm.yaml" > /run/kubeadm.yaml
  )
}

# admin_access writes a kubeconfig for this script, which goes away with the
# next boot.
admin_access() { # server
  (
    umask 077
    kubeadm kubeconfig user --config /run/kubeadm-init.yaml --client-name kyvernetria-bootstrap \
      --org system:masters --validity-period 24h > "${KUBECONFIG}"
  )
  kubectl config set-cluster kyvernetria --server "$1" >/dev/null
}

# forget_predecessor removes what the cluster still remembers of a machine
# that had this name and lost its disk: its etcd member, which would refuse
# to start empty, and its Node.
forget_predecessor() { # ip of a ready control plane node
  local image member
  write_config init
  mv /run/kubeadm.yaml /run/kubeadm-init.yaml
  admin_access "https://$1:6443"
  kubeadm init phase certs etcd-healthcheck-client --config /run/kubeadm-init.yaml >/dev/null
  image="$(kubeadm config images list --config /run/kubeadm-init.yaml | grep /etcd:)"
  crictl pull "${image}" >/dev/null
  mkdir -p /run/etcd-image
  mountpoint -q /run/etcd-image || ctr --namespace k8s.io images mount "${image}" /run/etcd-image >/dev/null
  member="$(etcdctl "$1" member list | awk -F', ' -v node="${node}" '$3 == node { print $1 }')"
  if [ -n "${member}" ]; then
    say "removing the etcd member ${member} of the previous ${node}"
    etcdctl "$1" member remove "${member}"
  fi
  kubectl delete node "${node}" --ignore-not-found
  ctr --namespace k8s.io images unmount /run/etcd-image >/dev/null
  rm -f /run/kubeadm-init.yaml
}

# etcdctl runs the program from etcd's own image, without a container.
etcdctl() { # ip arguments...
  local ip="$1"
  shift
  /run/etcd-image/usr/local/bin/etcdctl --endpoints "https://${ip}:2379" --cacert "${pki}/etcd/ca.crt" \
    --cert "${pki}/etcd/healthcheck-client.crt" --key "${pki}/etcd/healthcheck-client.key" "$@"
}

start_cluster() {
  say "no other control plane node answers: starting a new cluster"
  write_config init
  kubeadm init --config /run/kubeadm.yaml --skip-token-print
  touch "${state}/member" "${state}/founder"
}

join_cluster() {
  write_config join
  kubeadm join --config /run/kubeadm.yaml
  touch "${state}/member"
}

# control_plane_node starts the cluster or joins it. Only the first node may
# start one, and only while nobody else serves the API: a node that lost its
# disk must come back to its cluster, not make a second one next to it.
control_plane_node() {
  local ip alive="" busy="" ordinal="${node##*-}"
  # First installation: one at a time, because etcd takes one new member at a
  # time. The wait ends early when the node before this one is up.
  if [ "${ordinal}" -gt 0 ]; then
    wait_ready "${addresses[ordinal - 1]}" 1200 || say "the node before this one is not ready; looking for others"
  fi
  for ip in "${addresses[@]}"; do
    [ "${ip}" != "${own}" ] || continue
    if ready "${ip}"; then alive="${ip}"; elif listening "${ip}"; then busy="${ip}"; fi
  done
  place_keys
  if [ -n "${alive}" ]; then
    forget_predecessor "${alive}"
    join_cluster
  elif [ -n "${busy}" ]; then
    die "${busy} listens but is not ready; waiting for it instead of starting a second cluster"
  elif [ "${ordinal}" -eq 0 ]; then
    start_cluster
  else
    die "no control plane node answers yet"
  fi
}

# finish_cluster is what the founder does once: the pod network, and the
# administrator whose kubeconfig is in the tenant.
finish_cluster() {
  export KUBECONFIG=/etc/kubernetes/super-admin.conf
  kubectl apply -f "${scripts}/flannel.yaml"
  kubectl create clusterrolebinding kyvernetria-admin --clusterrole cluster-admin --user kyvernetria-admin \
    --dry-run=client -o yaml | kubectl apply -f -
}

join_or_start() {
  local ip
  if [ -e /etc/kubernetes/kubelet.conf ] || [ -e /etc/kubernetes/manifests/etcd.yaml ]; then
    say "cleaning up after an attempt that did not finish"
    kubeadm reset --force --cri-socket unix:///run/containerd/containerd.sock >/dev/null
    rm -rf /etc/cni/net.d
  fi
  if "${control_plane}"; then
    control_plane_node
    return
  fi
  say "waiting for a control plane node"
  while true; do
    for ip in "${addresses[@]}"; do
      if ready "${ip}"; then
        join_cluster
        return
      fi
    done
    sleep 10
  done
}

main() {
  local name ip
  if [ -e "${state}/done" ]; then
    say "${node} is already set up"
    exit 0
  fi
  mkdir -p "${state}" "${identity}"
  mountpoint -q "${identity}" || mount -o ro,mode=0400 -L kyvidentity "${identity}"
  control_plane=false
  [ ! -e "${identity}/ca.key" ] || control_plane=true
  prepare_disk
  fetch_release
  addresses=()
  for name in ${CONTROL_PLANES}; do
    ip="$(address "${name}")"
    addresses+=("${ip}")
  done
  own="$(own_address)"
  say "${node} is ${own}; control plane: ${addresses[*]}"
  cd "${work}/release"
  if [ ! -e "${state}/member" ]; then
    bash prepare-node.sh "${addresses[@]}"
    bash install-kyvernetria.sh
    join_or_start
    rm -f /run/kubeadm.yaml
  fi
  [ ! -e "${state}/founder" ] || finish_cluster
  bash install-kyvernetria.sh --joined
  rm -rf images
  umount "${identity}"
  touch "${state}/done"
  say "${node} is a node of the cluster"
}

# The tests source this file.
[ "${BASH_SOURCE[0]}" != "$0" ] || main "$@"

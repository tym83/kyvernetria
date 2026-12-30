#!/usr/bin/env python3
"""Writes this node's kubeadm configuration to standard output.

    kubeadm-config.py init|join <kubeadm.yaml of the Kyvernetria release>

"init" is the release's own configuration (deploy/vms/kubeadm.yaml) with what
only this cluster knows filled in; "join" is a JoinConfiguration. The rest
comes from the environment: ADDRESS, TOKEN, CA_HASH, API_NAMES (separated by
spaces) and CONTROL_PLANE (true or false).
"""
import os
import sys

import yaml

LOCAL_API = "127.0.0.1:6444"  # the haproxy that prepare-node.sh puts on every node


def init_documents(release_config: str, env: dict) -> list:
    text = release_config.replace("ADVERTISE_ADDRESS", env["ADDRESS"])
    documents = [d for d in yaml.safe_load_all(text) if d]
    for document in documents:
        if document["kind"] == "InitConfiguration":
            # The token lets nodes in at any time, also a worker added next
            # year or one that lost its disk, so it does not expire.
            document["bootstrapTokens"] = [{"token": env["TOKEN"], "ttl": "0s"}]
        elif document["kind"] == "ClusterConfiguration":
            names = document["apiServer"]["certSANs"]
            names.extend(n for n in env["API_NAMES"].split() if n not in names)
    return documents


def join_documents(env: dict) -> list:
    document = {
        "apiVersion": "kubeadm.k8s.io/v1beta4",
        "kind": "JoinConfiguration",
        "discovery": {
            "bootstrapToken": {
                "apiServerEndpoint": LOCAL_API,
                "token": env["TOKEN"],
                "caCertHashes": [env["CA_HASH"]],
            }
        },
        "nodeRegistration": {"criSocket": "unix:///run/containerd/containerd.sock"},
    }
    if env["CONTROL_PLANE"] == "true":
        document["controlPlane"] = {"localAPIEndpoint": {"advertiseAddress": env["ADDRESS"]}}
    return [document]


def main() -> None:
    if len(sys.argv) != 3 or sys.argv[1] not in ("init", "join"):
        sys.exit(__doc__)
    if sys.argv[1] == "init":
        with open(sys.argv[2], encoding="utf-8") as f:
            documents = init_documents(f.read(), dict(os.environ))
    else:
        documents = join_documents(dict(os.environ))
    yaml.safe_dump_all(documents, sys.stdout, sort_keys=False)


if __name__ == "__main__":
    main()

"""Tests of the scripts the nodes run: python3 -m unittest discover -s marketplace/tests"""
import importlib.util
import pathlib
import shutil
import subprocess
import tempfile
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[2]
FILES = ROOT / "marketplace/repos/kyvernetria/packages/apps/kyvernetria/files"

spec = importlib.util.spec_from_file_location("kubeadm_config", FILES / "kubeadm-config.py")
kubeadm_config = importlib.util.module_from_spec(spec)
spec.loader.exec_module(kubeadm_config)

ENV = {
    "ADDRESS": "10.0.0.7",
    "TOKEN": "abcdef.0123456789abcdef",
    "CA_HASH": "sha256:00",
    "API_NAMES": "demo demo.tenant-x demo.tenant-x.svc",
    "CONTROL_PLANE": "true",
}


class KubeadmConfig(unittest.TestCase):
    def test_init_is_the_configuration_of_the_release(self):
        release = (ROOT / "deploy/vms/kubeadm.yaml").read_text(encoding="utf-8")
        documents = {d["kind"]: d for d in kubeadm_config.init_documents(release, ENV)}
        self.assertEqual(documents["InitConfiguration"]["localAPIEndpoint"]["advertiseAddress"], "10.0.0.7")
        self.assertEqual(documents["InitConfiguration"]["bootstrapTokens"], [{"token": ENV["TOKEN"], "ttl": "0s"}])
        names = documents["ClusterConfiguration"]["apiServer"]["certSANs"]
        for name in ENV["API_NAMES"].split():
            self.assertEqual(names.count(name), 1)
        self.assertIn("127.0.0.1", names)
        self.assertNotIn("ADVERTISE_ADDRESS", str(documents))

    def test_only_control_plane_nodes_get_an_api_endpoint(self):
        control, = kubeadm_config.join_documents(ENV)
        worker, = kubeadm_config.join_documents(ENV | {"CONTROL_PLANE": "false"})
        self.assertEqual(control["controlPlane"]["localAPIEndpoint"]["advertiseAddress"], "10.0.0.7")
        self.assertNotIn("controlPlane", worker)
        self.assertEqual(worker["discovery"]["bootstrapToken"]["caCertHashes"], [ENV["CA_HASH"]])


class WhoStartsTheCluster(unittest.TestCase):
    """control_plane_node with everything it calls replaced by a word."""

    def decide(self, node: str, ready: str = "", listening: str = "") -> tuple[int, list[str]]:
        with tempfile.TemporaryDirectory() as tmp:
            shutil.copy(FILES / "bootstrap.sh", tmp)
            pathlib.Path(tmp, "node.env").write_text("", encoding="utf-8")
            script = f"""
              source {tmp}/bootstrap.sh
              node={node} own=10.0.0.${{node##*-}} addresses=(10.0.0.0 10.0.0.1 10.0.0.2)
              ready() {{ [[ " {ready} " == *" $1 "* ]]; }}
              wait_ready() {{ ready "$1"; }}
              listening() {{ [[ " {listening} " == *" $1 "* ]]; }}
              place_keys() {{ :; }}
              start_cluster() {{ echo start; }}
              forget_predecessor() {{ echo "forget at $1"; }}
              join_cluster() {{ echo join; }}
              say() {{ :; }}
              control_plane_node
            """
            done = subprocess.run(["bash", "-c", script], capture_output=True, text=True, check=False)
            return done.returncode, done.stdout.split("\n")[:-1]

    def test_the_first_node_starts_a_new_cluster(self):
        self.assertEqual(self.decide("x-cp-0"), (0, ["start"]))

    def test_the_first_node_comes_back_to_its_cluster(self):
        self.assertEqual(self.decide("x-cp-0", ready="10.0.0.2"), (0, ["forget at 10.0.0.2", "join"]))

    def test_nobody_starts_a_second_cluster_beside_one_that_struggles(self):
        code, did = self.decide("x-cp-0", listening="10.0.0.1")
        self.assertNotEqual(code, 0)
        self.assertEqual(did, [])

    def test_other_nodes_only_join(self):
        self.assertEqual(self.decide("x-cp-1", ready="10.0.0.0"), (0, ["forget at 10.0.0.0", "join"]))
        code, did = self.decide("x-cp-1")
        self.assertNotEqual(code, 0)
        self.assertEqual(did, [])


if __name__ == "__main__":
    unittest.main()

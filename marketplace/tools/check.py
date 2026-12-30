#!/usr/bin/env python3
"""Checks of the Kyvernetria catalog that `cozypkg validate` does not make.

    check.py              every check, then every check on a broken copy
    check.py --only-tree  the checks alone

Each check comes with the mistakes it has to notice: a copy of the catalog is
broken in one place, and the check must fail on it. Needs helm and PyYAML.
"""
import json
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile

import yaml

HERE = pathlib.Path(__file__).resolve().parent
MARKETPLACE = HERE.parent
APPS = "repos/kyvernetria/packages/apps"
RD = "repos/kyvernetria/packages/system/kyvernetria-rd"
SOURCE = "repos/kyvernetria/packages/sources/kyvernetria.yaml"
INDEX = "index/kyvernetria.yaml"
INDEX_FIELDS = {"name", "ociRef", "version", "description", "homepage", "maintainer", "tags", "signing"}
SITES = ("kyvernetria-handbook", "kyvernetria-lab")
SECRET_NAMES = ("token", "tls.key", "ca.key", "sa.key", "client-key-data", "PRIVATE KEY")


class Wrong(Exception):
    """What a check found."""


def need(condition: object, message: str) -> None:
    if not condition:
        raise Wrong(message)


def load(path: pathlib.Path):
    return yaml.safe_load(path.read_text(encoding="utf-8"))


def render(root: pathlib.Path, app: str, *args: str, name: str = "demo") -> list[dict]:
    """The objects of an application; Wrong when helm refuses."""
    done = subprocess.run(
        ["helm", "template", name, str(root / APPS / app), "--namespace", "tenant-demo", *args],
        capture_output=True, text=True, check=False)
    need(done.returncode == 0, f"{app}: {done.stderr.strip()}")
    return [d for d in yaml.safe_load_all(done.stdout) if d]


def refused(root: pathlib.Path, app: str, *args: str, name: str = "demo") -> bool:
    try:
        render(root, app, *args, name=name)
    except Wrong:
        return True
    return False


def artifacts(root: pathlib.Path) -> dict[str, dict]:
    """Components by the artifact name Cozystack will give them."""
    source = load(root / SOURCE)
    variants = source["spec"]["variants"]
    need(len(variants) == 1, "the PackageSource must have one variant")
    base = f"{source['metadata']['name']}-{variants[0]['name']}".replace(".", "-")
    return {f"{base}-{c['name']}": c for c in variants[0]["components"]}


def components(root):
    """The PackageSource names every chart, and only charts that exist."""
    packages = root / "repos/kyvernetria/packages"
    listed = {c["path"] for c in artifacts(root).values()}
    there = {str(p.parent.relative_to(packages)) for p in packages.glob("*/*/Chart.yaml")}
    need(listed == there, f"PackageSource and charts differ: {sorted(listed ^ there)}")
    for name, component in artifacts(root).items():
        need(("install" in component) == component["path"].startswith("system/"), f"{name}: only system components are installed")


def definitions(root):
    """The catalog entries are generated and refer to artifacts that exist."""
    done = subprocess.run([sys.executable, str(HERE / "gen-appdefs.py"), "--check", str(root / RD)],
                          capture_output=True, text=True, check=False)
    need(done.returncode == 0, done.stderr.strip())
    names = artifacts(root)
    entries = [load(p) for p in (root / RD / "cozyrds").glob("*.yaml")]
    for entry in entries:
        chart = entry["spec"]["release"]["chartRef"]["name"]
        need(chart in names, f"{entry['metadata']['name']}: there is no artifact {chart}")
        need(names[chart]["name"] == entry["metadata"]["name"], f"{entry['metadata']['name']} refers to {chart}")
        need(entry["metadata"]["name"].startswith("kyvernetria"), "definitions are cluster-wide and need the project's name")
    apps = {p.name for p in (root / APPS).iterdir()}
    need({e["metadata"]["name"] for e in entries} == apps, "not every application has a catalog entry")


def visible(root):
    """What the dashboard is told to show has the names the charts give."""
    for app, args in (("kyvernetria", ()), ("kyvernetria-handbook", ("--set", "host=x.example")), ("kyvernetria-lab", ("--set", "host=x.example"))):
        spec = load(root / RD / "cozyrds" / f"{app}.yaml")["spec"]
        name = spec["release"]["prefix"] + "demo"
        rendered = {(o["kind"], o["metadata"]["name"]) for o in render(root, app, *args, name=name)}
        for field, kind in (("secrets", "Secret"), ("services", "Service"), ("ingresses", "Ingress")):
            for selector in spec.get(field, {}).get("include", []):
                for wanted in selector["resourceNames"]:
                    wanted = wanted.replace("{{ .name }}", "demo")
                    need((kind, wanted) in rendered, f"{app}: the entry shows {kind} {wanted}, which the chart does not make")


def workbench(root):
    """The releases of the workbench refer to artifacts and pass values their charts accept."""
    names = artifacts(root)
    releases = render(root, "kyvernetria-workbench", "--set", "workers=2,storageClass=replicated,labHost=lab.example")
    need(len(releases) == 3, f"the workbench orders {len(releases)} parts")
    for release in releases:
        need(release["kind"] == "HelmRelease", f"the workbench made a {release['kind']}")
        chart = release["spec"]["chartRef"]["name"]
        need(chart in names, f"{release['metadata']['name']}: there is no artifact {chart}")
        app = names[chart]["name"]
        schema = json.loads((root / APPS / app / "values.schema.json").read_text(encoding="utf-8"))
        unknown = set(release["spec"]["values"]) - set(schema["properties"])
        need(not unknown, f"{app} has no values {sorted(unknown)}")
        with tempfile.NamedTemporaryFile("w", suffix=".yaml") as f:
            yaml.safe_dump(release["spec"]["values"], f)
            f.flush()
            render(root, app, "--values", f.name, name=release["spec"]["releaseName"])
    need(refused(root, "kyvernetria-workbench", "--set", "cluster=false,handbook=false,lab=false"), "an empty workbench was accepted")


def waiting(root):
    """An application that makes HelmReleases does not wait for them."""
    for path in (root / APPS).iterdir():
        if any(o["kind"] == "HelmRelease" for o in render(root, path.name)):
            entry = load(root / RD / "cozyrds" / f"{path.name}.yaml")
            need(entry["spec"]["release"].get("waitStrategy") == "legacy",
                 f"{path.name} waits for the releases it makes, and a few orders at once stop helm-controller")


def defaults(schema: dict):
    """The default values a schema describes."""
    if schema.get("type") == "object" and "properties" in schema and "default" not in schema:
        return {k: defaults(v) for k, v in schema["properties"].items()}
    return schema.get("default")


def schemas(root):
    """Schemas and values.yaml describe the same values, and the root stays open."""
    for chart in sorted((root / APPS).iterdir()):
        schema = json.loads((chart / "values.schema.json").read_text(encoding="utf-8"))
        need("additionalProperties" not in schema, f"{chart.name}: Cozystack adds keys at the root, which must stay open")
        need(defaults(schema) == load(chart / "values.yaml"), f"{chart.name}: values.yaml and the defaults of its schema differ")
        documented = set(re.findall(r"## @param \{[^}]*\} \[?(\w+)", (chart / "values.yaml").read_text(encoding="utf-8")))
        need(documented == set(schema["properties"]), f"{chart.name}: undocumented values {sorted(documented ^ set(schema['properties']))}")
        render(root, chart.name, "--set-json", '_cluster={"a":1}', "--set-json", '_namespace={"b":2}')


def limits(root):
    """The cluster refuses sizes that can't work, before a machine starts."""
    for bad in ("controlPlane.replicas=2", "controlPlane.memory=1Gi", "workers.memory=1Gi", "diskSize=5Gi", "version=v0.0.1",
                "controlPlane.memory=4G", "sshKeys[0]=nonsense"):
        need(refused(root, "kyvernetria", "--set", bad), f"kyvernetria accepted {bad}")
    need(refused(root, "kyvernetria", name="x" * 49), "kyvernetria accepted a name its nodes can't have")


def secrets(root):
    """Keys and tokens are in Secrets only, and workers get no authority's key."""
    objects = render(root, "kyvernetria")
    for o in objects:
        if o["kind"] == "Secret":
            continue
        text = json.dumps(o)
        found = [s for s in SECRET_NAMES if s in text and o["kind"] == "ConfigMap" and s in (o.get("data") or {})]
        need(not found and "PRIVATE KEY" not in text and not re.search(r"\b[a-z0-9]{6}\.[a-z0-9]{16}\b", text),
             f"{o['kind']} {o['metadata']['name']} carries a secret {found}")
    worker = next(o for o in objects if o["kind"] == "Secret" and o["metadata"]["name"] == "demo-worker")
    keys = set((worker.get("data") or {}) | (worker.get("stringData") or {}))
    need(keys == {"ca.crt", "token"}, f"workers get {sorted(keys)}")
    admin = next(o for o in objects if o["kind"] == "Secret" and o["metadata"]["name"] == "demo-admin-kubeconfig")
    keys = set((admin.get("data") or {}) | (admin.get("stringData") or {}))
    need(keys == {"admin.conf", "admin.svc", "super-admin.conf", "super-admin.svc"}, f"the kubeconfig Secret has {sorted(keys)}")


def index(root):
    """The index entry has the eight fields and the version of the charts' image."""
    entry = load(root / INDEX)
    need(set(entry) == INDEX_FIELDS, f"fields {sorted(set(entry) ^ INDEX_FIELDS)}")
    need(re.fullmatch(r"v\d+\.\d+\.\d+", entry["version"]), f"version {entry['version']}")
    for app in SITES:
        image = load(root / APPS / app / "values.yaml")["image"]
        need(image.endswith(":" + entry["version"]), f"{app} uses {image}, the entry is {entry['version']}")


def sites(root):
    """The handbook and the labs share their templates."""
    def templates(app):
        return {p.name: p.read_text(encoding="utf-8") for p in (root / APPS / app / "templates").iterdir()}
    need(templates(SITES[0]) == templates(SITES[1]), "the templates of the handbook and the lab differ")


def replace(path: str, old: str, new: str):
    """A mistake: one piece of a file is changed."""
    def mutate(root: pathlib.Path) -> None:
        file = root / path
        text = file.read_text(encoding="utf-8")
        if old not in text:
            sys.exit(f"the mistake can't be made: {path} has no {old!r}")
        file.write_text(text.replace(old, new, 1), encoding="utf-8")
    return mutate


CHECKS = {
    components: [
        replace(SOURCE, "path: apps/kyvernetria-lab", "path: apps/lab"),
        replace(SOURCE, "        - name: kyvernetria-lab\n          path: apps/kyvernetria-lab\n", ""),
    ],
    definitions: [
        replace(f"{RD}/appdefs.yaml", "packageSource: kyvernetria.apps", "packageSource: kyvernetria.app"),
        replace(f"{APPS}/kyvernetria/values.schema.json", '"maximum": 50', '"maximum": 40'),
        replace(f"{RD}/cozyrds/kyvernetria-lab.yaml", "kind: KyvernetriaLab", "kind: Lab"),
    ],
    visible: [
        replace(f"{RD}/cozyrds/kyvernetria.yaml", "-admin-kubeconfig", "-kubeconfig"),
        replace(f"{APPS}/kyvernetria-lab/templates/service.yaml", "name: {{ .Release.Name }}", "name: lab"),
    ],
    workbench: [
        replace(f"{APPS}/kyvernetria-workbench/values.yaml", "artifactPrefix: kyvernetria-apps-default", "artifactPrefix: kyvernetria-default"),
        replace(f"{APPS}/kyvernetria-workbench/templates/releases.yaml", '"component" "kyvernetria-lab"', '"component" "lab"'),
        replace(f"{APPS}/kyvernetria-workbench/templates/releases.yaml", '"storageClass" $v', '"storageclass" $v'),
    ],
    waiting: [
        replace(f"{RD}/cozyrds/kyvernetria-workbench.yaml", "    waitStrategy: legacy\n", ""),
    ],
    schemas: [
        replace(f"{APPS}/kyvernetria-lab/values.schema.json", '"type": "object",', '"type": "object", "additionalProperties": false,'),
        replace(f"{APPS}/kyvernetria/values.yaml", "diskSize: 20Gi", "diskSize: 30Gi"),
        replace(f"{APPS}/kyvernetria-handbook/values.yaml", "## @param {int} replicas", "## {int} replicas"),
    ],
    limits: [
        replace(f"{APPS}/kyvernetria/templates/_helpers.tpl", "2048", "512"),
        replace(f"{APPS}/kyvernetria/templates/_helpers.tpl", "int) 15 }}", "int) 1 }}"),
    ],
    secrets: [
        replace(f"{APPS}/kyvernetria/templates/scripts.yaml", "data:\n", "data:\n  token: abcdef.0123456789abcdef\n"),
    ],
    index: [
        replace(INDEX, "homepage:", "home:"),
        replace(INDEX, "version: v", "version: v1"),
    ],
    sites: [
        replace(f"{APPS}/kyvernetria-lab/templates/nginx.yaml", "worker_processes 1", "worker_processes auto"),
    ],
}


def noticed(check, mutate) -> str:
    """What the check says about a broken copy; empty when it says nothing."""
    with tempfile.TemporaryDirectory() as tmp:
        root = pathlib.Path(tmp) / "marketplace"
        shutil.copytree(MARKETPLACE, root, ignore=shutil.ignore_patterns("node_modules", "labs", "site"))
        mutate(root)
        try:
            check(root)
        except Wrong as e:
            return str(e)
    return ""


def main() -> None:
    failed = 0
    for check, mistakes in CHECKS.items():
        try:
            check(MARKETPLACE)
            print(f"ok    {check.__doc__}")
        except Wrong as e:
            failed += 1
            print(f"FAIL  {check.__doc__}\n      {e}")
            continue
        for i, mutate in enumerate(mistakes if "--only-tree" not in sys.argv else (), 1):
            message = noticed(check, mutate)
            failed += not message
            print(f"      mistake {i}: " + (message.splitlines()[0][:150] if message else "NOT NOTICED"))
    if failed:
        sys.exit(f"{failed} problems")


if __name__ == "__main__":
    main()

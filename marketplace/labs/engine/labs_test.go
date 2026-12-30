/*
Copyright 2026 The Kyvernetria Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// call asks the engine as a page does and decodes the answer into out.
func call(t *testing.T, l *labs, r request, out any) {
	t.Helper()
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	answer, err := l.answer(string(raw))
	if err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	if err := json.Unmarshal([]byte(answer), out); err != nil {
		t.Fatal(err)
	}
}

func shell(t *testing.T, lab string) (run func(command string, files map[string]string) reply, wait func(int64) reply) {
	t.Helper()
	l := newLabs()
	call(t, l, request{Op: "reset", Lab: lab}, &worldState{})
	run = func(command string, files map[string]string) reply {
		var r reply
		call(t, l, request{Op: "kubectl", Lab: lab, Command: command, Files: files}, &r)
		return r
	}
	wait = func(seconds int64) reply {
		var r reply
		call(t, l, request{Op: "wait", Lab: lab, Seconds: seconds}, &r)
		return r
	}
	return run, wait
}

const foreign = `{apiVersion: v1, kind: Pod, metadata: {name: p}, spec: {hostNetwork: true, containers: [{name: c, image: "a:1"}]}}`

func TestImmunityFollowsTheNamespace(t *testing.T) {
	run, _ := shell(t, "immunity")
	files := map[string]string{"p.yaml": foreign}
	if r := run("kubectl apply -f p.yaml", files); !r.Failed || !strings.Contains(r.Output, "pod uses the host network") {
		t.Errorf("a foreign pod got %q", r.Output)
	}
	if r := run("kubectl label ns shop kyvernetria.io/self=true", nil); r.Failed {
		t.Fatal(r.Output)
	}
	if r := run("kubectl apply -f p.yaml", files); r.Failed || len(r.State.Pods) != 1 {
		t.Errorf("a pod of the cluster's own got %q", r.Output)
	}
	if r := run("kubectl label ns shop kyvernetria.io/self-", nil); r.Failed {
		t.Fatal(r.Output)
	}
	if r := run("kubectl delete pod p", nil); r.Failed {
		t.Errorf("delete: %s", r.Output)
	}
}

func TestApplyRefusesWhatKubernetesRefuses(t *testing.T) {
	run, _ := shell(t, "immunity")
	for name, file := range map[string]string{
		"unknown field": `{apiVersion: v1, kind: Pod, metadata: {name: p}, spec: {hostnetwork: true, containers: [{name: c, image: "a:1"}]}}`,
		"no container":  `{apiVersion: v1, kind: Pod, metadata: {name: p}, spec: {}}`,
		"no volume":     `{apiVersion: v1, kind: Pod, metadata: {name: p}, spec: {containers: [{name: c, image: "a:1", volumeMounts: [{name: v, mountPath: /v}]}]}}`,
		"no namespace":  `{apiVersion: v1, kind: Pod, metadata: {name: p, namespace: nowhere}, spec: {containers: [{name: c, image: "a:1"}]}}`,
		"not a pod":     `{apiVersion: v1, kind: Secret, metadata: {name: p}}`,
	} {
		if r := run("kubectl apply -f p.yaml", map[string]string{"p.yaml": file}); !r.Failed {
			t.Errorf("%s: %q", name, r.Output)
		}
	}
}

func TestNoBruteForce(t *testing.T) {
	const checkout, importer = "checkout-6f7d9c-x2kq8", "importer-0"
	run, wait := shell(t, "no-brute-force")
	for _, flags := range []string{"--force", "--force --grace-period=0"} {
		if r := run("kubectl delete pod importer-0 "+flags, nil); !r.Failed || !strings.Contains(r.Output, "let's talk first") {
			t.Errorf("%s got %q", flags, r.Output)
		}
	}
	run("kubectl annotate pod importer-0 kyvernetria.io/discussed=true", nil)
	run("kubectl delete pod importer-0 --force --grace-period=0", nil)
	r := run("kubectl delete pod "+checkout, nil)
	if len(r.State.Gone) != 1 || r.State.Gone[0] != (departure{Name: importer, Discussed: true}) {
		t.Errorf("gone: %+v", r.State.Gone)
	}
	r = wait(149)
	if len(r.State.Gone) != 1 {
		t.Errorf("checkout left early: %+v", r.State.Gone)
	}
	r = wait(1)
	if len(r.State.Gone) != 2 || !r.State.Gone[1].Finished || r.State.Gone[1].Seconds != 150 {
		t.Errorf("gone: %+v", r.State.Gone)
	}
}

func TestDeletingNowCutsOff(t *testing.T) {
	run, wait := shell(t, "no-brute-force")
	run("kubectl delete pod checkout-6f7d9c-x2kq8 --now", nil)
	run("kubectl delete pod importer-0", nil)
	r := wait(300)
	want := []departure{{Name: "checkout-6f7d9c-x2kq8", Seconds: 1}, {Name: "importer-0", Seconds: 300}}
	if len(r.State.Gone) != 2 || r.State.Gone[0] != want[0] || r.State.Gone[1] != want[1] {
		t.Errorf("gone: %+v, want %+v", r.State.Gone, want)
	}
}

// launch is a healthy web; the test breaks it in one place at a time.
const launch = `
apiVersion: apps/v1
kind: Deployment
metadata: {name: web}
spec:
  replicas: 3
  selector: {matchLabels: {app: web}}
  template:
    metadata: {labels: {app: web}}
    spec:
      containers:
        - name: web
          image: shop/web:8.0
          ports: [{name: http, containerPort: 8080}]
          readinessProbe: {httpGet: {path: /healthz, port: http}}
          livenessProbe: {httpGet: {path: /healthz, port: 8080}}
          resources: {limits: {memory: 256Mi}}
---
apiVersion: v1
kind: Service
metadata: {name: web}
spec: {selector: {app: web}, ports: [{port: 80, targetPort: http}]}
`

func TestDeliver(t *testing.T) {
	for _, c := range []struct {
		name, old, new string
		five           int32
		back           bool
	}{
		{"healthy", "", "", 10, false},
		{"floating tag", "web:8.0", "web:latest", 4, true},
		{"too little memory", "256Mi", "128Mi", 2, true},
		{"wrong readiness path", "readinessProbe: {httpGet: {path: /healthz", "readinessProbe: {httpGet: {path: /ready", 6, true},
		{"wrong liveness port", "port: 8080}", "port: 80}", 4, true},
		{"Service to a closed port", "targetPort: http", "targetPort: 80", 8, false},
	} {
		d := deliver(strings.Replace(launch, c.old, c.new, 1))
		if d.Problem != "" || len(d.Scores) != 2 {
			t.Errorf("%s: %+v", c.name, d)
			continue
		}
		if d.Scores[1].Total != c.five || d.RolledBack != c.back {
			t.Errorf("%s: %d at five minutes, rolled back %v; want %d, %v (%s)", c.name, d.Scores[1].Total, d.RolledBack, c.five, c.back, d.Weakest)
		}
	}
	if d := deliver(launch); d.Services != 1 || d.Probes != 2 || !d.Limited || d.Replicas != 3 {
		t.Errorf("what the check looks at: %+v", d)
	}
	for _, broken := range []string{"", "kind: Pod", "a: [", strings.Replace(launch, "replicas: 3", "replicas: 0", 1), strings.Replace(launch, "{app: web}", "{app: x}", 1)} {
		if d := deliver(broken); d.Problem == "" {
			t.Errorf("delivered %q", broken)
		}
	}
}

func TestCheckVoice(t *testing.T) {
	l, err := newVoiceLab()
	if err != nil {
		t.Fatal(err)
	}
	if c := l.check("martha-ballard", "id: martha-ballard"); len(c.Problems) == 0 || c.Same {
		t.Errorf("an empty voice: %+v", c)
	}
	if _, err := l.do(request{Op: "voice", ID: "nobody"}); err == nil {
		t.Error("a voice nobody recorded was found")
	}
}

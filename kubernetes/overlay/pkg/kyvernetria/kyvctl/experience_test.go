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
package kyvctl

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/fake"

	"k8s.io/kubernetes/pkg/kyvernetria"
)

func list(cpu, mem string) corev1.ResourceList {
	l := corev1.ResourceList{}
	if cpu != "" {
		l[corev1.ResourceCPU] = resource.MustParse(cpu)
	}
	if mem != "" {
		l[corev1.ResourceMemory] = resource.MustParse(mem)
	}
	return l
}

func container(name, image, cpu, mem, cpuLimit, memLimit string) corev1.Container {
	return corev1.Container{Name: name, Image: image, Resources: corev1.ResourceRequirements{Requests: list(cpu, mem), Limits: list(cpuLimit, memLimit)}}
}

// meta identifies an object, owned by the controller if one is given.
func meta(ns, name string, controller ...metav1.OwnerReference) metav1.ObjectMeta {
	for i := range controller {
		yes := true
		controller[i].Controller = &yes
	}
	return metav1.ObjectMeta{Namespace: ns, Name: name, UID: types.UID(ns + "/" + name), OwnerReferences: controller}
}

// runningPod is a Ready pod on node-1 controlled by kind/owner.
func runningPod(ns, name, kind, owner string, containers ...corev1.Container) corev1.Pod {
	p := corev1.Pod{
		ObjectMeta: meta(ns, name),
		Spec:       corev1.PodSpec{NodeName: "node-1", Containers: containers},
		Status:     corev1.PodStatus{Phase: corev1.PodRunning, Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}},
	}
	if kind != "" {
		p.ObjectMeta = meta(ns, name, metav1.OwnerReference{APIVersion: "apps/v1", Kind: kind, Name: owner, UID: types.UID(ns + "/" + owner)})
	}
	p.Labels = map[string]string{}
	return p
}

func TestWorkloadOf(t *testing.T) {
	deployed := runningPod("shop", "api-7f9c8d6b5-x2kq4", "ReplicaSet", "api-7f9c8d6b5")
	deployed.Labels["pod-template-hash"] = "7f9c8d6b5"
	for want, p := range map[string]corev1.Pod{
		"deploy/api":    deployed,
		"rs/bare":       runningPod("shop", "bare-x2kq4", "ReplicaSet", "bare"),
		"sts/db":        runningPod("shop", "db-0", "StatefulSet", "db"),
		"ds/agent":      runningPod("shop", "agent-x2kq4", "DaemonSet", "agent"),
		"job/report":    runningPod("shop", "report-x2kq4", "Job", "report"),
		"pod/etcd-cp-1": runningPod("kube-system", "etcd-cp-1", "Node", "cp-1"),
		"pod/alone":     runningPod("shop", "alone", "", ""),
	} {
		if got := workloadOf(&p); got != want {
			t.Errorf("workloadOf(%s) = %s, want %s", p.Name, got, want)
		}
	}
}

func TestHousework(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	always := corev1.ContainerRestartPolicyAlways
	native := container("mesh", "mesh", "20m", "32Mi", "", "")
	native.RestartPolicy = &always
	setup := container("setup", "setup", "2", "2Gi", "", "") // finished before the pod started

	web := runningPod("shop", "web-1", "ReplicaSet", "web", container("web", "web", "100m", "128Mi", "", ""), container("envoy", "envoy", "30m", "32Mi", "", ""))
	web.Spec.InitContainers = []corev1.Container{setup, native}
	annotated := runningPod("shop", "annotated", "StatefulSet", "annotated", container("db", "db", "100m", "", "", ""), container("backup", "backup", "10m", "", "", ""))
	annotated.Annotations = map[string]string{defaultContainerAnnotation: "db"}
	twins := runningPod("shop", "twins", "StatefulSet", "twins", container("a", "a", "10m", "", "", ""), container("b", "b", "10m", "", "", ""))
	placeholder := runningPod("shop", "room", "ReplicaSet", "room", container("pause", "pause", "500m", "", "", ""))
	placeholder.Labels[kyvernetria.PlacentaLabel] = "room"
	finished := runningPod("shop", "done", "Job", "report-1", container("r", "r", "4", "", "", ""))
	finished.Status.Phase = corev1.PodSucceeded
	pending := runningPod("shop", "pending", "ReplicaSet", "web", container("web", "web", "4", "", "", ""))
	pending.Spec.NodeName = ""
	pods := []corev1.Pod{
		web, annotated, twins, placeholder, finished, pending,
		runningPod("kube-system", "dns-1", "ReplicaSet", "dns", container("dns", "dns", "100m", "70Mi", "", "")),
		runningPod("kube-system", "proxy-1", "DaemonSet", "proxy", container("proxy", "proxy", "", "", "", "")),
		runningPod("shop", "logs-1", "DaemonSet", "logs", container("logs", "logs", "50m", "", "", "")),
		runningPod("shop", "report-2-x", "Job", "report-2", container("r", "r", "200m", "", "", "")),
		runningPod("shop", "migrate-x", "Job", "migrate", container("m", "m", "1", "", "", "")),
	}
	cj := batchv1.CronJob{ObjectMeta: meta("shop", "report"), Spec: batchv1.CronJobSpec{Schedule: "*/10 * * * *"}}
	cj.Spec.JobTemplate.Spec.Template.Spec.Containers = []corev1.Container{container("r", "r", "200m", "64Mi", "", "")}
	job := func(name string, took time.Duration) batchv1.Job {
		j := batchv1.Job{ObjectMeta: meta("shop", name, metav1.OwnerReference{Kind: "CronJob", Name: "report", UID: cj.UID})}
		if took > 0 {
			start, end := metav1.NewTime(now), metav1.NewTime(now.Add(took))
			j.Status.StartTime, j.Status.CompletionTime = &start, &end
		}
		return j
	}
	usage := map[string]podUsage{
		"shop/web-1":        {"web": {cpu: 60, mem: 100 << 20}, "envoy": {cpu: 20, mem: 20 << 20}, "mesh": {cpu: 20, mem: 20 << 20}},
		"kube-system/dns-1": {"dns": {cpu: 100, mem: 60 << 20}},
	}
	h := CountHousework(pods, []batchv1.Job{job("report-1", 50*time.Second), job("report-2", 0)}, []batchv1.CronJob{cj}, usage,
		map[string]bool{"kube-system": true}, now)
	for c, want := range map[chore]tally{
		choreSystem:    {pods: 2, containers: 2, unasked: 1, requested: amount{100, 70 << 20}, used: amount{100, 60 << 20}},
		choreDaemonSet: {pods: 1, containers: 1, requested: amount{50, 0}},
		choreCronJob:   {pods: 1, containers: 1, requested: amount{200, 0}},
		choreSidecar:   {pods: 2, containers: 3, requested: amount{60, 64 << 20}, used: amount{40, 40 << 20}},
		choreReserved:  {pods: 1, containers: 1, requested: amount{500, 0}},
		paidWork:       {pods: 4, containers: 5, requested: amount{1220, 128 << 20}, used: amount{60, 100 << 20}},
	} {
		if h.Chores[c] != want {
			t.Errorf("%s: %+v, want %+v", choreNames[c], h.Chores[c], want)
		}
	}
	if h.Ambiguous != 2 {
		t.Errorf("%d containers of unclear role, want the twins", h.Ambiguous)
	}
	// 144 runs a day of 50 s are 2 hours of 24.
	if len(h.Rounds) != 1 || h.Rounds[0].perDay != 144 || h.Rounds[0].average.cpu != 16 {
		t.Errorf("rounds: %+v", h.Rounds)
	}

	var out bytes.Buffer
	renderHousework(&out, h, "", 3)
	for _, want := range []string{
		"Keeping the cluster going takes 70% of the CPU and 50% of the memory in use.",
		"and 4 more workloads (--top 7 shows all)",
		"1 container of housework asks for nothing",
		"kube-system/ds/proxy",
		"shop/report runs 144 times a day for about 50s, which is like 16m CPU",
		"2 containers share a pod and nothing says which one is the helper",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
	out.Reset()
	renderHousework(&out, h, "the metrics API isn't here", 10)
	if !strings.Contains(out.String(), "What is really used I can't say: the metrics API isn't here.") || strings.Contains(out.String(), "in use") {
		t.Errorf("without metrics:\n%s", out.String())
	}
	out.Reset()
	renderHousework(&out, &Housework{}, "", 10)
	if !strings.Contains(out.String(), "Nothing is running here") {
		t.Errorf("empty cluster:\n%s", out.String())
	}
}

func cadvisorPage(at time.Time, node, periods, throttled, cpu float64) string {
	ms := at.UnixMilli()
	labels := `container="api",id="/kubepods/x",image="api",name="1",namespace="shop",pod="api-1"`
	return fmt.Sprintf(`# HELP container_cpu_usage_seconds_total Cumulative cpu time consumed in seconds.
# TYPE container_cpu_usage_seconds_total counter
container_cpu_usage_seconds_total{container="",cpu="total",id="/",image="",name="",namespace="",pod=""} %[2]g %[1]d
container_cpu_usage_seconds_total{container="",cpu="total",id="/kubepods/x",image="",name="",namespace="shop",pod="api-1"} 999 %[1]d
container_cpu_usage_seconds_total{cpu="total",%[6]s} %[5]g %[1]d
# TYPE container_cpu_cfs_periods_total counter
container_cpu_cfs_periods_total{%[6]s} %[3]g %[1]d
# TYPE container_cpu_cfs_throttled_periods_total counter
container_cpu_cfs_throttled_periods_total{%[6]s} %[4]g %[1]d
container_memory_usage_bytes{%[6]s} 1e6 %[1]d
`, ms, node, periods, throttled, cpu, labels)
}

func TestCeiling(t *testing.T) {
	t0 := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	node := &corev1.Node{ObjectMeta: meta("", "node-1"), Status: corev1.NodeStatus{Capacity: list("4", "8Gi")}}
	api := runningPod("shop", "api-1", "StatefulSet", "api", container("api", "api", "100m", "", "200m", ""))
	free := runningPod("shop", "free-1", "StatefulSet", "free", container("free", "free", "100m", "", "", ""))
	client := fake.NewClientset(node, &api, &free)

	watch := func(pages ...string) (*CeilingReport, string, error) {
		n := 0
		r, err := WatchCeiling(context.Background(), client, "", time.Millisecond, func(_ context.Context, _ string) ([]byte, error) {
			page := pages[min(n, len(pages)-1)]
			n++
			if after, ok := strings.CutPrefix(page, "error: "); ok {
				return nil, fmt.Errorf("%s", after)
			}
			return []byte(page), nil
		})
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err = renderCeiling(&out, r, 0.1)
		return r, out.String(), err
	}

	before := cadvisorPage(t0, 1000, 100, 10, 50)
	later := t0.Add(40 * time.Second)

	// 300 of 400 periods throttled, 200m used, and 1 of 4 cores busy.
	r, out, err := watch(before, cadvisorPage(later, 1040, 500, 310, 58))
	if err != nil || r.Limited != 1 || r.Watched != 1 || len(r.Held) != 1 {
		t.Fatalf("report %+v, err %v", r, err)
	}
	if h := r.Held[0]; h.throttled != 0.75 || h.used != 200 || h.idle != 3000 || !h.room {
		t.Errorf("held: %+v", h)
	}
	for _, want := range []string{
		"75% of the time", "3 on node-1", "1 of 1 container with a CPU limit wanted more",
		"kyvctl set resources sts/api -n shop -c api --limits=cpu=400m",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}

	// The same on a node that is busy: 3.8 of 4 cores.
	if _, out, _ = watch(before, cadvisorPage(later, 1152, 500, 310, 58)); !strings.Contains(out, "none was held down") ||
		!strings.Contains(out, "1 container met the limit on a node with less than 20% of its CPU idle") {
		t.Errorf("busy node:\n%s", out)
	}
	// Barely throttled.
	if _, out, _ = watch(before, cadvisorPage(later, 1040, 500, 12, 58)); !strings.Contains(out, "none was held down") {
		t.Errorf("under the threshold:\n%s", out)
	}
	// Nothing can be said: no access, no second reading, a restart.
	for name, pages := range map[string][]string{
		`nodes "node-1" is forbidden`:        {`error: nodes "node-1" is forbidden`},
		"the kubelet went away":              {before, "error: the kubelet went away"},
		"no fresh figure for the whole node": {before, before},
		"none had two fresh readings":        {before, cadvisorPage(later, 1040, 3, 1, 1)},
	} {
		if _, out, err = watch(pages...); err == nil || !strings.Contains(err.Error(), name) || out != "" {
			t.Errorf("want an error with %q, got %v and output %q", name, err, out)
		}
	}
}

func TestCeilingWithoutLimits(t *testing.T) {
	free := runningPod("shop", "free-1", "StatefulSet", "free", container("free", "free", "100m", "", "", ""))
	r, err := WatchCeiling(context.Background(), fake.NewClientset(&free), "shop", time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := renderCeiling(&out, r, 0.1); err != nil || !strings.Contains(out.String(), "No running container here has a CPU limit") {
		t.Errorf("%v\n%s", err, out.String())
	}
}

func TestPayGap(t *testing.T) {
	const mi = 1 << 20
	image := func(p corev1.Pod, id string) corev1.Pod {
		for _, c := range p.Spec.Containers {
			p.Status.ContainerStatuses = append(p.Status.ContainerStatuses, corev1.ContainerStatus{Name: c.Name, ImageID: id})
		}
		return p
	}
	told := container("api", "example.org/api:v1", "100m", "128Mi", "", "")
	told.Args = []string{"--serve"}
	other := container("api", "example.org/api:v1", "100m", "128Mi", "", "")
	pods := []corev1.Pod{
		image(runningPod("a", "east-0", "StatefulSet", "east", container("api", "example.org/api:v1", "500m", "128Mi", "1", "256Mi")), "example.org/api@sha256:1"),
		image(runningPod("a", "east-1", "StatefulSet", "east", container("api", "example.org/api:v1", "500m", "128Mi", "1", "256Mi")), "example.org/api@sha256:1"),
		// The same digest under another tag, less CPU, no CPU limit.
		image(runningPod("b", "west-0", "StatefulSet", "west", container("api", "example.org/api:latest", "100m", "128Mi", "", "256Mi")), "mirror.example.org/api@sha256:1"),
		// The same image doing far more.
		image(runningPod("a", "busy-0", "StatefulSet", "busy", container("api", "example.org/api:v1", "2", "1Gi", "", "")), "example.org/api@sha256:1"),
		// Equal pay.
		image(runningPod("a", "one-0", "StatefulSet", "one", container("w", "worker", "10m", "", "", "")), "worker@sha256:2"),
		image(runningPod("a", "two-0", "StatefulSet", "two", container("w", "worker", "10m", "", "", "")), "worker@sha256:2"),
		// Not measured.
		image(runningPod("a", "ghost-0", "StatefulSet", "ghost", container("w", "worker", "1", "", "", "")), "worker@sha256:2"),
	}
	usage := map[string]podUsage{
		"a/east-0": {"api": {90, 100 * mi}}, "a/east-1": {"api": {110, 100 * mi}},
		"b/west-0": {"api": {120, 110 * mi}}, "a/busy-0": {"api": {900, 800 * mi}},
		"a/one-0": {"w": {1, 5 * mi}}, "a/two-0": {"w": {4, 9 * mi}},
	}
	jobs := jobsOf(pods, usage)
	if len(jobs) != 5 {
		t.Fatalf("%d jobs, want 5: %+v", len(jobs), jobs)
	}
	gaps := payGaps(jobs, 1.5)
	if len(gaps) != 1 || len(gaps[0].jobs) != 2 || gaps[0].gaps[0] != 0.8 || gaps[0].args {
		t.Fatalf("gaps: %+v", gaps)
	}
	var out bytes.Buffer
	renderPayGap(&out, gaps, len(jobs), 10)
	for _, want := range []string{
		"example.org/api:v1: equal work, different pay",
		"Gap: CPU request 80%, CPU limit set for some and not for others.", "1 gap among 5 containers measured",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}

	// One image told to do two things.
	two := []corev1.Pod{runningPod("a", "x-0", "StatefulSet", "x", told), runningPod("a", "y-0", "StatefulSet", "y", other)}
	two[1].Spec.Containers[0].Resources.Requests = list("200m", "128Mi")
	gaps = payGaps(jobsOf(two, map[string]podUsage{"a/x-0": {"api": {50, mi}}, "a/y-0": {"api": {50, mi}}}), 1.5)
	if len(gaps) != 1 || !gaps[0].args {
		t.Errorf("different arguments aren't noticed: %+v", gaps)
	}

	// A shell image running two scripts: two jobs, whatever they are given.
	two[0].Spec.Containers[0].Command = []string{"sh", "-c", "sweep"}
	two[1].Spec.Containers[0].Command = []string{"sh", "-c", "cook"}
	if gaps = payGaps(jobsOf(two, map[string]podUsage{"a/x-0": {"api": {50, mi}}, "a/y-0": {"api": {50, mi}}}), 1.5); len(gaps) != 0 {
		t.Errorf("different programs are compared: %+v", gaps)
	}

	out.Reset()
	renderPayGap(&out, nil, 2, 10)
	if !strings.Contains(out.String(), "it is given the same") {
		t.Errorf("no gaps:\n%s", out.String())
	}
}

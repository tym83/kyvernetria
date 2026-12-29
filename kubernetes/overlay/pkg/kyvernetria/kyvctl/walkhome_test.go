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
	"errors"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/fake"
	clienttesting "k8s.io/client-go/testing"

	"k8s.io/kubernetes/pkg/kyvernetria"
)

func readyNode(name string) *corev1.Node {
	return &corev1.Node{
		Name:   name,
		Status: corev1.NodeStatus{Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}}},
	}
}

func endpointSlice(service string, pods ...*corev1.Pod) *discoveryv1.EndpointSlice {
	s := &discoveryv1.EndpointSlice{
		Namespace: "shop", Name: service + "-1",
		Labels: map[string]string{discoveryv1.LabelServiceName: service},
	}
	for _, p := range pods {
		ready := podReady(p)
		s.Endpoints = append(s.Endpoints, discoveryv1.Endpoint{
			TargetRef:  &corev1.ObjectReference{Kind: "Pod", UID: p.UID},
			Conditions: discoveryv1.EndpointConditions{Ready: &ready},
		})
	}
	return s
}

// village is a fake cluster whose controllers replace an evicted pod.
type village struct {
	*fake.Clientset
	evicted []string
	// replace makes the replacement of an evicted pod; nil means none comes.
	replace func(old *corev1.Pod) *corev1.Pod
	// refusals is how many evictions a budget refuses first.
	refusals int
	// unforced is false once an eviction asked for a grace period of its own.
	unforced bool
}

func newVillage(t *testing.T, objects ...runtime.Object) *village {
	t.Helper()
	v := &village{Clientset: fake.NewClientset(objects...), unforced: true}
	v.replace = func(old *corev1.Pod) *corev1.Pod {
		p := old.DeepCopy()
		p.Name, p.UID, p.Spec.NodeName = old.Name+"-new", old.UID+"-new", "node-2"
		return p
	}
	pods := corev1.SchemeGroupVersion.WithResource("pods")
	v.PrependReactor("create", "pods", func(a clienttesting.Action) (bool, runtime.Object, error) {
		if a.GetSubresource() != "eviction" {
			return false, nil, nil
		}
		e := a.(clienttesting.CreateAction).GetObject().(*policyv1.Eviction)
		if v.refusals > 0 {
			v.refusals--
			return true, nil, apierrors.NewTooManyRequests("Cannot evict pod as it would violate the pod's disruption budget.", 0)
		}
		obj, err := v.Tracker().Get(pods, e.Namespace, e.Name)
		if err != nil {
			return true, nil, err
		}
		old := obj.(*corev1.Pod)
		if e.DeleteOptions.GracePeriodSeconds != nil {
			v.unforced = false
		}
		if *e.DeleteOptions.Preconditions.UID != old.UID {
			return true, nil, apierrors.NewConflict(corev1.Resource("pods"), e.Name, errors.New("another pod"))
		}
		v.evicted = append(v.evicted, e.Name)
		if err := v.Tracker().Delete(pods, e.Namespace, e.Name); err != nil {
			t.Error(err)
		}
		if p := v.replace(old); p != nil {
			if err := v.Tracker().Create(pods, p, p.Namespace); err != nil {
				t.Error(err)
			}
		}
		return true, nil, nil
	})
	return v
}

func (v *village) walk(timeout time.Duration) (*walk, *bytes.Buffer) {
	var out bytes.Buffer
	return &walk{client: v, out: &out, node: "node-1", timeout: timeout, poll: time.Millisecond}, &out
}

func (v *village) cordoned(t *testing.T) bool {
	t.Helper()
	n, err := v.CoreV1().Nodes().Get(context.Background(), "node-1", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return n.Spec.Unschedulable
}

func inOrder(s string, parts ...string) bool {
	for _, p := range parts {
		i := strings.Index(s, p)
		if i < 0 {
			return false
		}
		s = s[i+len(p):]
	}
	return true
}

func TestWalkHome(t *testing.T) {
	a := runningPod("shop", "a", "StatefulSet", "a")
	b := runningPod("shop", "b", "StatefulSet", "b")
	unwell := runningPod("shop", "0-unwell", "StatefulSet", "unwell")
	unwell.Status.Conditions[0].Status = corev1.ConditionFalse
	mirror := runningPod("kube-system", "etcd", "Node", "node-1")
	mirror.Annotations = map[string]string{corev1.MirrorPodAnnotationKey: "x"}
	elsewhere := runningPod("shop", "elsewhere", "StatefulSet", "c")
	elsewhere.Spec.NodeName = "node-2"

	v := newVillage(t, readyNode("node-1"), readyNode("node-2"), &a, &b, &unwell, &mirror, &elsewhere, endpointSlice("a", &a))
	v.refusals = 2
	// a's replacement is Ready at once but reaches the Service only later;
	// b must not leave before that.
	polls := 0
	v.PrependReactor("list", "endpointslices", func(clienttesting.Action) (bool, runtime.Object, error) {
		if len(v.evicted) == 1 {
			if polls++; polls == 3 {
				moved := a
				moved.UID += "-new"
				if err := v.Tracker().Update(discoveryv1.SchemeGroupVersion.WithResource("endpointslices"), endpointSlice("a", &moved), "shop"); err != nil {
					t.Error(err)
				}
			}
		}
		return false, nil, nil
	})
	// A replacement of a pod that wasn't well may well be Ready.
	replace := v.replace
	v.replace = func(old *corev1.Pod) *corev1.Pod {
		p := replace(old)
		p.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}
		return p
	}

	w, out := v.walk(5 * time.Second)
	if err := w.run(context.Background()); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := strings.Join(v.evicted, " "); got != "a b 0-unwell" {
		t.Errorf("left in the order %q, want the pods that are well first", got)
	}
	if !v.unforced {
		t.Error("asked for a grace period other than the pod's own")
	}
	if !v.cordoned(t) {
		t.Error("the node isn't cordoned at the end")
	}
	if !inOrder(out.String(), "node-1 is cordoned", "3 pods to walk home", "[1/3] shop/a", "waiting: Cannot evict", "set off",
		"a-new is Ready on node-2, not yet in svc/a", "got home: a-new is Ready on node-2", "back in svc/a",
		"[2/3] shop/b", "got home: b-new", "[3/3] shop/0-unwell", "Everyone is home. node-1 is empty") {
		t.Errorf("unexpected story:\n%s", out)
	}
}

func TestWalkHomeStopsWhenSomeoneDoesNotArrive(t *testing.T) {
	a, b, c := runningPod("shop", "a", "StatefulSet", "a"), runningPod("shop", "b", "StatefulSet", "b"), runningPod("shop", "c", "StatefulSet", "c")
	v := newVillage(t, readyNode("node-1"), readyNode("node-2"), &a, &b, &c)
	replace := v.replace
	v.replace = func(old *corev1.Pod) *corev1.Pod {
		p := replace(old)
		if old.Name == "b" {
			p.Spec.NodeName = ""
			p.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodScheduled, Status: corev1.ConditionFalse, Message: "0/2 nodes are available: 1 Insufficient cpu."}}
		}
		return p
	}
	w, out := v.walk(50 * time.Millisecond)
	w.deleteLocal = true
	err := w.run(context.Background())
	if err == nil {
		t.Fatalf("no error:\n%s", out)
	}
	for _, want := range []string{
		"I stopped at shop/b: no word from it after 50ms", "1 Insufficient cpu", "1 of 3 are home",
		"Not asked to leave: shop/c.", "kyvctl walkhome node/node-1 --delete-emptydir-data", "kyvctl uncordon node-1",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
	if got := strings.Join(v.evicted, " "); got != "a b" {
		t.Errorf("evicted %q, want c left in peace", got)
	}
}

func TestWalkHomeStopsOnRequest(t *testing.T) {
	a := runningPod("shop", "a", "StatefulSet", "a")
	closed := readyNode("node-1")
	closed.Spec.Unschedulable = true
	v := newVillage(t, closed, readyNode("node-2"), &a)
	ctx, cancel := context.WithCancel(context.Background())
	v.replace = func(*corev1.Pod) *corev1.Pod { cancel(); return nil }
	w, _ := v.walk(time.Minute)
	err := w.run(ctx)
	if err == nil || !strings.Contains(err.Error(), "you asked me to stop") {
		t.Errorf("err = %v", err)
	}
	if err != nil && strings.Contains(err.Error(), "uncordon") {
		t.Errorf("offers to open a node that was closed before it came: %v", err)
	}
}

func TestWalkHomeBlockedByBudget(t *testing.T) {
	a := runningPod("shop", "a", "StatefulSet", "a")
	v := newVillage(t, readyNode("node-1"), readyNode("node-2"), &a)
	v.refusals = 1 << 30
	w, _ := v.walk(20 * time.Millisecond)
	if err := w.run(context.Background()); err == nil || !strings.Contains(err.Error(), "it couldn't leave within 20ms (Cannot evict pod") || len(v.evicted) != 0 {
		t.Errorf("err = %v, evicted %v", err, v.evicted)
	}
}

func TestWalkHomeRefusesToStart(t *testing.T) {
	bare := runningPod("shop", "bare", "", "")
	scratch := runningPod("shop", "scratch", "StatefulSet", "scratch")
	scratch.Spec.Volumes = []corev1.Volume{{Name: "tmp", EmptyDir: &corev1.EmptyDirVolumeSource{}}}
	fine := runningPod("shop", "fine", "StatefulSet", "fine")
	closed := readyNode("node-2")
	closed.Spec.Unschedulable = true
	for name, c := range map[string]struct {
		objects []runtime.Object
		want    string
	}{
		"bare pod":      {[]runtime.Object{readyNode("node-1"), readyNode("node-2"), &bare, &fine}, "no controller (nothing would start them again): shop/bare"},
		"local data":    {[]runtime.Object{readyNode("node-1"), readyNode("node-2"), &scratch, &fine}, "shop/scratch"},
		"nowhere to go": {[]runtime.Object{readyNode("node-1"), closed, &fine}, "no other node is Ready"},
		"no such node":  {[]runtime.Object{readyNode("node-2")}, `"node-1" not found`},
	} {
		v := newVillage(t, c.objects...)
		w, _ := v.walk(time.Second)
		if err := w.run(context.Background()); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
		if len(v.evicted) != 0 {
			t.Errorf("%s: evicted %v", name, v.evicted)
		}
		if c.want != `"node-1" not found` && v.cordoned(t) {
			t.Errorf("%s: cordoned the node and then refused", name)
		}
	}
	v := newVillage(t, readyNode("node-1"), readyNode("node-2"), &scratch)
	w, _ := v.walk(time.Second)
	w.deleteLocal = true
	if err := w.run(context.Background()); err != nil {
		t.Errorf("--delete-emptydir-data: %v", err)
	}
}

func TestWalkHomeJobsAndPlaceholders(t *testing.T) {
	job := runningPod("shop", "job", "Job", "job")
	room := runningPod("shop", "room", "ReplicaSet", "room")
	room.Labels[kyvernetria.PlacentaLabel] = "web"
	v := newVillage(t, readyNode("node-1"), readyNode("node-2"), &job, &room)
	v.replace = func(*corev1.Pod) *corev1.Pod { return nil }
	gets := 0
	v.PrependReactor("get", "pods", func(a clienttesting.Action) (bool, runtime.Object, error) {
		if a.(clienttesting.GetAction).GetName() == "job" {
			if gets++; gets == 3 {
				done := job.DeepCopy()
				done.Status.Phase = corev1.PodSucceeded
				if err := v.Tracker().Update(corev1.SchemeGroupVersion.WithResource("pods"), done, "shop"); err != nil {
					t.Error(err)
				}
			}
		}
		return false, nil, nil
	})
	w, out := v.walk(5 * time.Second)
	if err := w.run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if strings.Join(v.evicted, " ") != "room" {
		t.Errorf("evicted %v, want the placeholder only", v.evicted)
	}
	if !inOrder(out.String(), "only held room for a launch", "Waiting for 1 pod to finish: shop/job", "Everyone is home") {
		t.Errorf("story:\n%s", out)
	}
}

func TestWalkHomeDryRun(t *testing.T) {
	a, b := runningPod("shop", "a", "StatefulSet", "a"), runningPod("shop", "b", "StatefulSet", "b")
	b.Labels["app"] = "b"
	job := runningPod("shop", "job", "Job", "job")
	pdb := &policyv1.PodDisruptionBudget{
		Namespace: "shop", Name: "keep-b",
		Spec: policyv1.PodDisruptionBudgetSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "b"}}},
	}
	v := newVillage(t, readyNode("node-1"), readyNode("node-2"), &a, &b, &job, pdb, endpointSlice("a", &a))
	w, out := v.walk(time.Second)
	if err := w.rehearse(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !inOrder(out.String(), "2 pods would leave node-1", "1. shop/a (serves svc/a)", "2. shop/b (budget keep-b allows no disruption right now",
		"Job pods to finish: shop/job", "nothing was changed") {
		t.Errorf("rehearsal:\n%s", out)
	}
	for _, a := range v.Actions() {
		if verb := a.GetVerb(); verb != "get" && verb != "list" {
			t.Errorf("a dry run did %s %s", verb, a.GetResource().Resource)
		}
	}
}

func TestArrivalFollowsTheDeployment(t *testing.T) {
	yes := true
	set := func(name string) *appsv1.ReplicaSet {
		return &appsv1.ReplicaSet{
			Namespace: "shop", Name: name, UID: types.UID("shop/" + name),
			OwnerReferences: []metav1.OwnerReference{{Kind: "Deployment", Name: "web", UID: "web", Controller: &yes}},
		}
	}
	old := runningPod("shop", "web-1-x", "ReplicaSet", "web-1")
	next := runningPod("shop", "web-2-x", "ReplicaSet", "web-2") // a rollout began on the way
	next.Spec.NodeName = "node-2"
	v := newVillage(t, readyNode("node-1"), readyNode("node-2"), &old, &next, set("web-1"), set("web-2"))
	w, _ := v.walk(time.Second)
	_, home, err := w.arrival(context.Background(), &old, map[types.UID]bool{old.UID: true}, nil)
	if err != nil || home == nil || home.Name != "web-2-x" {
		t.Errorf("home = %v, err = %v", home, err)
	}
}

func TestNodeName(t *testing.T) {
	for in, want := range map[string]string{"node/w1": "w1", "no/w1": "w1", "w1": "w1", "pod/w1": "", "node/": ""} {
		if got, err := nodeName(in); got != want || (err != nil) != (want == "") {
			t.Errorf("nodeName(%s) = %q, %v", in, got, err)
		}
	}
}

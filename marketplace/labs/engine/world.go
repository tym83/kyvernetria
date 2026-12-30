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
	"context"
	"fmt"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apiserver/pkg/admission"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	api "k8s.io/kubernetes/pkg/apis/core"
	apiv1 "k8s.io/kubernetes/pkg/apis/core/v1"

	"k8s.io/kubernetes/pkg/kyvernetria/admission/immunity"
	"k8s.io/kubernetes/pkg/kyvernetria/admission/nobruteforce"
)

// world is a simulated cluster: what an apiserver would store, and the two
// admission plugins that stand in front of it.
type world struct {
	now        time.Time
	namespaces map[string]*corev1.Namespace
	pods       map[string]*process
	gone       []departure
	plugins    []admission.ValidationInterface
	informers  informers.SharedInformerFactory
}

// process is a pod and what its containers do when asked to stop.
type process struct {
	pod *corev1.Pod
	// needs is how long it takes to finish after SIGTERM; a process that
	// never listens has stuck set instead.
	needs time.Duration
	stuck bool
}

// departure is a pod that is no longer there.
type departure struct {
	Name string `json:"name"`
	// Finished is false when the process was killed before it was done.
	Finished bool `json:"finished"`
	// Discussed is true when somebody had agreed to an immediate delete.
	Discussed bool `json:"discussed"`
	// Seconds from the request to the end.
	Seconds int64 `json:"seconds"`
}

// client stands where the plugins expect one. They only call it for a
// namespace their informer has not seen, and here it has seen them all.
type client struct{ kubernetes.Interface }

func newWorld(lab string) (*world, error) {
	w := &world{
		now:        time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC),
		namespaces: map[string]*corev1.Namespace{},
		pods:       map[string]*process{},
	}
	w.informers = informers.NewSharedInformerFactory(client{}, 0)
	immune, gentle := immunity.New(), nobruteforce.New()
	immune.SetExternalKubeInformerFactory(w.informers)
	immune.SetExternalKubeClientSet(client{})
	gentle.SetExternalKubeInformerFactory(w.informers)
	for _, p := range []interface {
		admission.InitializationValidator
		SetReadyFunc(admission.ReadyFunc)
	}{immune, gentle} {
		if err := p.ValidateInitialization(); err != nil {
			return nil, fmt.Errorf("set up admission: %w", err)
		}
		p.SetReadyFunc(func() bool { return true })
	}
	w.plugins = []admission.ValidationInterface{immune, gentle}
	for _, name := range []string{"default", "kube-system"} {
		if err := w.addNamespace(name); err != nil {
			return nil, err
		}
	}
	return w, scenario(w, lab)
}

func (w *world) addNamespace(name string) error {
	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{
		Name: name, Labels: map[string]string{corev1.LabelMetadataName: name}, CreationTimestamp: metav1.NewTime(w.now),
	}}
	w.namespaces[name] = ns
	if err := w.informers.Core().V1().Namespaces().Informer().GetIndexer().Add(ns); err != nil {
		return fmt.Errorf("add the namespace %s: %w", name, err)
	}
	return nil
}

func key(namespace, name string) string { return namespace + "/" + name }

// admit asks the plugins, in the order of the apiserver.
func (w *world) admit(op admission.Operation, name, namespace string, object, old *corev1.Pod, options runtime.Object) error {
	toInternal := func(pod *corev1.Pod) (runtime.Object, error) {
		if pod == nil {
			return nil, nil
		}
		internal := &api.Pod{}
		if err := apiv1.Convert_v1_Pod_To_core_Pod(pod.DeepCopy(), internal, nil); err != nil {
			return nil, fmt.Errorf("read the pod: %w", err)
		}
		return internal, nil
	}
	newObject, err := toInternal(object)
	if err != nil {
		return err
	}
	oldObject, err := toInternal(old)
	if err != nil {
		return err
	}
	a := admission.NewAttributesRecord(newObject, oldObject, api.Kind("Pod").WithVersion("v1"), namespace, name,
		api.Resource("pods").WithVersion("v1"), "", op, options, false, &user.DefaultInfo{Name: "kubernetes-admin"})
	for _, p := range w.plugins {
		if !p.Handles(op) {
			continue
		}
		if err := p.Validate(context.Background(), a, nil); err != nil {
			return err //nolint:wrapcheck // shown word for word
		}
	}
	return nil
}

// readmit asks whether a running pod would be let in now.
func (w *world) readmit(name string) error {
	p := w.pods[name]
	if p == nil {
		return fmt.Errorf("there is no pod %s", name)
	}
	return w.admit(admission.Create, p.pod.Name, p.pod.Namespace, p.pod, nil, &metav1.CreateOptions{})
}

// remove takes a pod away after the grace period, or earlier when its
// process is done.
func (w *world) remove(p *process, grace int64) {
	if p.pod.DeletionTimestamp == nil {
		p.pod.Annotations = withValue(p.pod.Annotations, stoppedAt, w.now.Format(time.RFC3339))
	}
	deadline := metav1.NewTime(w.now.Add(time.Duration(grace) * time.Second))
	p.pod.DeletionTimestamp, p.pod.DeletionGracePeriodSeconds = &deadline, &grace
	w.advance(0)
}

// stoppedAt remembers when a pod was asked to stop. It is the simulation's
// own note and is not shown.
const stoppedAt = "lab/stopped-at"

func withValue(m map[string]string, k, v string) map[string]string {
	if m == nil {
		m = map[string]string{}
	}
	m[k] = v
	return m
}

// advance moves the clock and lets the terminating pods end.
func (w *world) advance(seconds int64) {
	w.now = w.now.Add(time.Duration(seconds) * time.Second)
	for _, name := range w.podNames() {
		p := w.pods[name]
		if p.pod.DeletionTimestamp == nil {
			continue
		}
		asked, err := time.Parse(time.RFC3339, p.pod.Annotations[stoppedAt])
		if err != nil {
			continue
		}
		deadline := p.pod.DeletionTimestamp.Time
		done := asked.Add(p.needs)
		finished := !p.stuck && !done.After(deadline)
		end := deadline
		if finished {
			end = done
		}
		if end.After(w.now) {
			continue
		}
		delete(w.pods, name)
		w.gone = append(w.gone, departure{
			Name: p.pod.Name, Finished: finished, Discussed: discussed(p.pod), Seconds: int64(end.Sub(asked) / time.Second),
		})
	}
}

func (w *world) podNames() []string {
	names := make([]string, 0, len(w.pods))
	for name := range w.pods {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

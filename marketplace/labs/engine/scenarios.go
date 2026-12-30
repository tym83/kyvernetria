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
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	apiv1 "k8s.io/kubernetes/pkg/apis/core/v1"

	"k8s.io/kubernetes/pkg/kyvernetria"
)

// shop is the namespace the labs work in.
const shop = "shop"

func discussed(pod *corev1.Pod) bool {
	return pod.Annotations[kyvernetria.DiscussedAnnotation] == "true"
}

// scenario fills a lab's cluster with what it starts from.
func scenario(w *world, lab string) error {
	switch lab {
	case "immunity":
		for _, name := range []string{shop, "kube-flannel"} {
			if err := w.addNamespace(name); err != nil {
				return err
			}
		}
		return nil
	case "no-brute-force":
		if err := w.addNamespace(shop); err != nil {
			return err
		}
		w.start(runningPod("checkout-6f7d9c-x2kq8", "registry.example/shop/checkout:4.2"), 150*time.Second, false)
		w.start(runningPod("importer-0", "registry.example/shop/importer:1.9"), 0, true)
		w.start(runningPod("web-5c9f7b-h8t2m", "registry.example/shop/web:8.0"), 2*time.Second, false)
		return nil
	}
	return fmt.Errorf("there is no lab %q", lab)
}

// start puts a pod on a node.
func (w *world) start(pod *corev1.Pod, needs time.Duration, stuck bool) {
	apiv1.SetObjectDefaults_Pod(pod)
	pod.CreationTimestamp = metav1.NewTime(w.now)
	pod.Spec.NodeName = "worker-0"
	pod.Status.Phase = corev1.PodRunning
	w.pods[key(pod.Namespace, pod.Name)] = &process{pod: pod, needs: needs, stuck: stuck}
}

func runningPod(name, image string) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: shop},
		Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: image}}},
	}
}

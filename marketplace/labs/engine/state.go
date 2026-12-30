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
	"time"

	corev1 "k8s.io/api/core/v1"

	"k8s.io/kubernetes/pkg/kyvernetria"
	"k8s.io/kubernetes/pkg/kyvernetria/admission/immunity"
)

// worldState is what a page draws and a check looks at.
type worldState struct {
	Time       string           `json:"time"`
	Namespaces []namespaceState `json:"namespaces"`
	Pods       []podState       `json:"pods"`
	Gone       []departure      `json:"gone"`
}

type namespaceState struct {
	Name string `json:"name"`
	Self bool   `json:"self"`
	// Organ is a namespace the plugin tolerates without a label.
	Organ bool `json:"organ"`
}

type podState struct {
	Namespace   string   `json:"namespace"`
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	Images      []string `json:"images"`
	Containers  []string `json:"containers"`
	Volumes     []string `json:"volumes"`
	Mounts      []string `json:"mounts"`
	HostNetwork bool     `json:"hostNetwork"`
	Grace       int64    `json:"grace"`
	Discussed   bool     `json:"discussed"`
}

func (w *world) state() worldState {
	s := worldState{Time: w.now.Format(time.RFC3339), Gone: append([]departure{}, w.gone...), Pods: []podState{}}
	for _, name := range w.namespaceNames() {
		s.Namespaces = append(s.Namespaces, namespaceState{
			Name: name, Self: w.namespaces[name].Labels[kyvernetria.SelfLabel] == "true", Organ: immunity.SelfNamespaces[name],
		})
	}
	for _, name := range w.podNames() {
		s.Pods = append(s.Pods, describe(w.pods[name].pod))
	}
	return s
}

func describe(pod *corev1.Pod) podState {
	p := podState{
		Namespace: pod.Namespace, Name: pod.Name, Status: status(pod),
		HostNetwork: pod.Spec.HostNetwork, Discussed: discussed(pod),
	}
	if g := pod.Spec.TerminationGracePeriodSeconds; g != nil {
		p.Grace = *g
	}
	for _, c := range pod.Spec.Containers {
		p.Containers = append(p.Containers, c.Name)
		p.Images = append(p.Images, c.Image)
		for _, m := range c.VolumeMounts {
			p.Mounts = append(p.Mounts, m.MountPath)
		}
	}
	for _, v := range pod.Spec.Volumes {
		p.Volumes = append(p.Volumes, v.Name)
	}
	return p
}

func status(pod *corev1.Pod) string {
	if pod.DeletionTimestamp != nil {
		return "Terminating"
	}
	return string(pod.Status.Phase)
}

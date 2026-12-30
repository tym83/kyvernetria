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
	"errors"
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/yaml"

	"k8s.io/kubernetes/pkg/kyvernetria/admission/immunity"
	"k8s.io/kubernetes/pkg/kyvernetria/gestation"
)

// The service of the Apgar lab. How it behaves is the simulation: it answers
// on one port and one path, and it needs this much memory.
const (
	webPort   = 8080
	webPath   = "/healthz"
	webMemory = "180Mi"
	// previousRevision is what the launch goes back to.
	previousRevision = "3"
)

// delivery is a launch as the gestation controller would record it.
type delivery struct {
	Problem    string        `json:"problem,omitempty"`
	Replicas   int32         `json:"replicas"`
	Services   int32         `json:"services"` // that select the pods
	Probes     int           `json:"probes"`
	Limited    bool          `json:"limited"`
	Scores     []scored      `json:"scores"`
	RolledBack bool          `json:"rolledBack"`
	Message    string        `json:"message"`
	Weakest    string        `json:"weakest"`
	Signs      []signMeaning `json:"signs"`
}

type scored struct {
	Minute int32   `json:"minute"`
	Total  int32   `json:"total"`
	Values []int32 `json:"values"`
	// Notes are the controller's own words for each sign.
	Notes []string `json:"notes"`
}

type signMeaning struct {
	Name string `json:"name"`
	Asks string `json:"asks"`
}

var signMeanings = []signMeaning{
	{"Appearance", "Are the replicas ready?"},
	{"Pulse", "Did containers restart, or fail their liveness probe?"},
	{"Grimace", "Did the cluster warn about it?"},
	{"Activity", "Do its Services have ready endpoints?"},
	{"Respiration", "Was anything killed for memory, or evicted?"},
}

// deliver launches a Deployment and its Services: it observes the signs at
// each minute the controller would score and lets the controller's own code
// score them and decide on the way back.
func deliver(manifest string) delivery {
	out := delivery{Signs: signMeanings, Scores: []scored{}}
	d, services, err := launchFiles(manifest)
	if err != nil {
		out.Problem = err.Error()
		return out
	}
	c := d.Spec.Template.Spec.Containers[0]
	out.Replicas, out.Services = replicas(d), observe(d, services, 1).Services
	_, out.Limited = c.Resources.Limits[corev1.ResourceMemory]
	for _, p := range []*corev1.Probe{c.ReadinessProbe, c.LivenessProbe} {
		if p != nil {
			out.Probes++
		}
	}
	var scores []gestation.Apgar
	for minute := gestation.NextMinute(scores); minute != 0; minute = gestation.NextMinute(scores) {
		a := gestation.Score(minute, observe(d, services, minute))
		scores = append(scores, a)
		out.Scores = append(out.Scores, scored{
			Minute: a.Minute, Total: a.Total, Notes: a.Notes,
			Values: []int32{a.Appearance, a.Pulse, a.Grimace, a.Activity, a.Respiration},
		})
		back, message := gestation.Rollback(a, true, previousRevision)
		if minute >= 5 {
			out.Weakest = a.Weakest()
		}
		if back {
			out.RolledBack, out.Message = true, message
			return out
		}
	}
	return out
}

func launchFiles(manifest string) (*appsv1.Deployment, []*corev1.Service, error) {
	var d *appsv1.Deployment
	var services []*corev1.Service
	for i, doc := range strings.Split("\n"+manifest, "\n---") {
		if strings.TrimSpace(doc) == "" {
			continue
		}
		var kind metav1.TypeMeta
		if err := yaml.Unmarshal([]byte(doc), &kind); err != nil {
			return nil, nil, fmt.Errorf("document %d is not YAML: %w", i+1, err)
		}
		var into any
		switch kind.Kind {
		case "Deployment":
			d = &appsv1.Deployment{}
			into = d
		case "Service":
			services = append(services, &corev1.Service{})
			into = services[len(services)-1]
		default:
			return nil, nil, fmt.Errorf("document %d is a %q; this launch has a Deployment and a Service", i+1, kind.Kind)
		}
		if err := yaml.UnmarshalStrict([]byte(doc), into); err != nil {
			return nil, nil, fmt.Errorf("document %d: %w", i+1, err)
		}
	}
	return d, services, launchProblem(d)
}

func launchProblem(d *appsv1.Deployment) error {
	switch {
	case d == nil:
		return errors.New("there is no Deployment to deliver")
	case len(d.Spec.Template.Spec.Containers) != 1:
		return errors.New("the Deployment web has one container")
	case replicas(d) < 1:
		return errors.New("a launch without replicas has nothing to score")
	case d.Spec.Selector == nil:
		return errors.New("spec.selector: Required value")
	}
	selector, err := metav1.LabelSelectorAsSelector(d.Spec.Selector)
	if err != nil {
		return fmt.Errorf("spec.selector: %w", err)
	}
	if selector.Empty() || !selector.Matches(labels.Set(d.Spec.Template.Labels)) {
		return errors.New("spec.selector does not match the labels of the pod template")
	}
	return nil
}

func replicas(d *appsv1.Deployment) int32 {
	if d.Spec.Replicas == nil {
		return 1
	}
	return *d.Spec.Replicas
}

// observe is what the controller would have seen of the simulated service a
// number of minutes after its launch.
func observe(d *appsv1.Deployment, services []*corev1.Service, minute int32) gestation.Signs {
	want := replicas(d)
	c := d.Spec.Template.Spec.Containers[0]
	s := gestation.Signs{Desired: want}
	for _, svc := range services {
		if len(svc.Spec.Selector) > 0 && labels.SelectorFromSet(svc.Spec.Selector).Matches(labels.Set(d.Spec.Template.Labels)) {
			s.Services++
		}
	}
	if len(immunity.Antigens(&corev1.Pod{Spec: d.Spec.Template.Spec})) > 0 {
		s.Warnings = 6 * minute // FailedCreate, again and again
		return s
	}
	if limit, ok := c.Resources.Limits[corev1.ResourceMemory]; ok && limit.Cmp(resource.MustParse(webMemory)) < 0 {
		s.OOMKills, s.Restarts = want*(minute+1), want*(minute+1)
		s.CrashLooping = true
		return s
	}
	s.Running = want
	if !answers(c, c.LivenessProbe) {
		s.LivenessFailures = 3 * want * minute
		s.Restarts = want * minute
		s.CrashLooping = minute >= 5
	}
	if answers(c, c.ReadinessProbe) && !s.CrashLooping {
		s.Ready = want
		if servesFrom(services, c) {
			s.ReadyEndpoint = want
		}
	}
	return s
}

// answers reports whether the service passes a probe.
func answers(c corev1.Container, p *corev1.Probe) bool {
	if p == nil {
		return true
	}
	switch {
	case p.HTTPGet != nil:
		return p.HTTPGet.Path == webPath && port(c, p.HTTPGet.Port) == webPort
	case p.TCPSocket != nil:
		return port(c, p.TCPSocket.Port) == webPort
	}
	return false
}

// servesFrom reports whether a Service sends traffic to the port the
// container listens on.
func servesFrom(services []*corev1.Service, c corev1.Container) bool {
	for _, svc := range services {
		for _, p := range svc.Spec.Ports {
			target := p.TargetPort
			if target == (intstr.IntOrString{}) {
				target = intstr.FromInt32(p.Port)
			}
			if port(c, target) == webPort {
				return true
			}
		}
	}
	return false
}

func port(c corev1.Container, p intstr.IntOrString) int32 {
	if p.Type == intstr.Int {
		return p.IntVal
	}
	for _, named := range c.Ports {
		if named.Name == p.StrVal {
			return named.ContainerPort
		}
	}
	return 0
}

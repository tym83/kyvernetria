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
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/apiserver/pkg/admission"
	apiv1 "k8s.io/kubernetes/pkg/apis/core/v1"
	"sigs.k8s.io/yaml"
)

const usage = `This cluster understands:
  kubectl get pods [-n NAMESPACE | -A]
  kubectl get namespaces
  kubectl apply -f FILE
  kubectl delete pod NAME [-n NAMESPACE] [--now | --grace-period=N | --force --grace-period=0]
  kubectl annotate pod NAME KEY=VALUE [-n NAMESPACE]
  kubectl label namespace NAME KEY=VALUE`

// command is a kubectl command line taken apart.
type command struct {
	words     []string
	namespace string
	file      string
	all       bool
	force     bool
	now       bool
	grace     int64 // -1 when not given, as in kubectl
}

// kubectl runs one command line. It knows the few commands the labs need and
// follows kubectl in what their flags mean.
func (w *world) kubectl(line string, files map[string]string) (string, error) {
	c, err := parse(line)
	if err != nil {
		return "", err
	}
	if len(c.words) == 0 {
		return "", errors.New(usage) //nolint:staticcheck // printed as it is
	}
	verb, rest := c.words[0], c.words[1:]
	switch verb {
	case "get":
		return w.get(c, rest)
	case "apply":
		return w.apply(c, files)
	case "delete":
		return w.delete(c, rest)
	case "annotate", "label":
		return w.mark(c, verb, rest)
	}
	return "", fmt.Errorf("unknown command %q\n%s", verb, usage)
}

func parse(line string) (command, error) {
	c := command{namespace: shop, grace: -1}
	words := strings.Fields(line)
	if len(words) > 0 && (words[0] == "kubectl" || words[0] == "kyvctl" || words[0] == "k") {
		words = words[1:]
	}
	for i := 0; i < len(words); i++ {
		name, value, inline := strings.Cut(words[i], "=")
		if !strings.HasPrefix(name, "-") {
			c.words = append(c.words, strings.Trim(words[i], `"'`))
			continue
		}
		if takesValue(name) && !inline {
			if i+1 == len(words) {
				return c, fmt.Errorf("error: flag needs an argument: %s", name)
			}
			i++
			value = words[i]
		}
		if err := c.flag(name, value); err != nil {
			return c, err
		}
	}
	return c, nil
}

func takesValue(flag string) bool {
	switch flag {
	case "-n", "--namespace", "-f", "--filename", "--grace-period":
		return true
	}
	return false
}

func (c *command) flag(name, value string) error {
	switch name {
	case "-n", "--namespace":
		c.namespace = value
	case "-f", "--filename":
		c.file = value
	case "-A", "--all-namespaces":
		c.all = true
	case "--force":
		c.force = value != "false"
	case "--now":
		c.now = value != "false"
	case "--overwrite":
	case "--grace-period":
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fmt.Errorf("error: invalid argument %q for \"--grace-period\" flag", value)
		}
		c.grace = n
	default:
		return fmt.Errorf("error: unknown flag: %s", name)
	}
	return nil
}

func (w *world) namespaceNames() []string {
	names := make([]string, 0, len(w.namespaces))
	for name := range w.namespaces {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (w *world) get(c command, args []string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("error: you must specify the type of resource to get: pods or namespaces")
	}
	var b strings.Builder
	t := tabwriter.NewWriter(&b, 0, 0, 3, ' ', 0)
	switch args[0] {
	case "ns", "namespace", "namespaces":
		fmt.Fprintln(t, "NAME\tSTATUS\tLABELS")
		for _, name := range w.namespaceNames() {
			fmt.Fprintf(t, "%s\tActive\t%s\n", name, pairs(w.namespaces[name].Labels))
		}
	case "po", "pod", "pods":
		shown := w.listPods(c, args[1:], t)
		if shown == 0 {
			return fmt.Sprintf("No resources found in %s namespace.\n", c.namespace), nil
		}
	default:
		return "", fmt.Errorf("error: the server doesn't have a resource type %q", args[0])
	}
	if err := t.Flush(); err != nil {
		return "", fmt.Errorf("print: %w", err)
	}
	return b.String(), nil
}

func (w *world) listPods(c command, names []string, t *tabwriter.Writer) int {
	fmt.Fprintln(t, "NAMESPACE\tNAME\tSTATUS\tAGE")
	shown := 0
	for _, k := range w.podNames() {
		p := w.pods[k].pod
		if !c.all && p.Namespace != c.namespace || len(names) > 0 && names[0] != p.Name {
			continue
		}
		age := w.now.Sub(p.CreationTimestamp.Time).Truncate(time.Second)
		fmt.Fprintf(t, "%s\t%s\t%s\t%s\n", p.Namespace, p.Name, status(p), age)
		shown++
	}
	return shown
}

func pairs(m map[string]string) string {
	out := make([]string, 0, len(m))
	for k, v := range m {
		out = append(out, k+"="+v)
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

func (w *world) apply(c command, files map[string]string) (string, error) {
	text, ok := files[c.file]
	if !ok {
		return "", fmt.Errorf("error: the path %q does not exist", c.file)
	}
	pod := &corev1.Pod{}
	if err := yaml.UnmarshalStrict([]byte(text), pod); err != nil {
		return "", fmt.Errorf("error: error parsing %s: %w", c.file, err)
	}
	if pod.Kind != "Pod" || pod.APIVersion != "v1" {
		return "", fmt.Errorf("error: this cluster stores pods only, and %s is a %s %s", c.file, pod.APIVersion, pod.Kind)
	}
	if pod.Namespace == "" {
		pod.Namespace = c.namespace
	}
	if err := w.valid(pod); err != nil {
		return "", err
	}
	apiv1.SetObjectDefaults_Pod(pod)
	if w.pods[key(pod.Namespace, pod.Name)] != nil {
		return "", fmt.Errorf("the pod %s is already running; delete it to apply a changed one", pod.Name)
	}
	if err := w.admit(admission.Create, pod.Name, pod.Namespace, pod, nil, &metav1.CreateOptions{}); err != nil {
		return "", fmt.Errorf("Error from server (Forbidden): error when creating %q: %w", c.file, err) //nolint:staticcheck // kubectl's words
	}
	w.start(pod, time.Second, false)
	return fmt.Sprintf("pod/%s created\n", pod.Name), nil
}

// valid checks what a pod can't do without. The apiserver's validation knows
// a great deal more; the labs need it to refuse a pod with no container left.
func (w *world) valid(pod *corev1.Pod) error {
	if w.namespaces[pod.Namespace] == nil {
		return fmt.Errorf("Error from server (NotFound): namespaces %q not found", pod.Namespace) //nolint:staticcheck // kubectl's words
	}
	var wrong []string
	for _, problem := range validation.IsDNS1123Subdomain(pod.Name) {
		wrong = append(wrong, "metadata.name: "+problem)
	}
	if len(pod.Spec.Containers) == 0 {
		wrong = append(wrong, "spec.containers: Required value")
	}
	volumes := map[string]bool{}
	for _, v := range pod.Spec.Volumes {
		volumes[v.Name] = true
	}
	for i, c := range pod.Spec.Containers {
		if c.Name == "" || c.Image == "" {
			wrong = append(wrong, fmt.Sprintf("spec.containers[%d]: name and image are required", i))
		}
		for _, m := range c.VolumeMounts {
			if !volumes[m.Name] {
				wrong = append(wrong, fmt.Sprintf("spec.containers[%d].volumeMounts: Not found: %q", i, m.Name))
			}
		}
	}
	if len(wrong) > 0 {
		return fmt.Errorf("The Pod %q is invalid: %s", pod.Name, strings.Join(wrong, "; "))
	}
	return nil
}

func (w *world) find(c command, args []string) (*process, error) {
	if len(args) == 1 {
		if kind, name, ok := strings.Cut(args[0], "/"); ok {
			args = []string{kind, name}
		}
	}
	if len(args) < 2 || args[0] != "pod" && args[0] != "pods" && args[0] != "po" {
		return nil, errors.New("error: name a pod, for example: pod web-5c9f7b-h8t2m")
	}
	p := w.pods[key(c.namespace, args[1])]
	if p == nil {
		return nil, fmt.Errorf("Error from server (NotFound): pods %q not found", args[1])
	}
	return p, nil
}

// delete follows kubectl: --now is a grace period of one second, zero counts
// only together with --force, and without either the pod's own period holds.
func (w *world) delete(c command, args []string) (string, error) {
	p, err := w.find(c, args)
	if err != nil {
		return "", err
	}
	options := &metav1.DeleteOptions{}
	switch {
	case c.now && c.grace != -1:
		return "", errors.New("error: --now and --grace-period cannot be specified together")
	case c.now:
		c.grace = 1
	case c.force && c.grace < 0:
		c.grace = 0
	case c.force && c.grace > 0:
		return "", errors.New("error: --force and --grace-period greater than 0 cannot be specified together")
	case c.grace == 0 && !c.force:
		c.grace = 1
	}
	if c.grace >= 0 {
		options.GracePeriodSeconds = &c.grace
	}
	pod := p.pod
	if err := w.admit(admission.Delete, pod.Name, pod.Namespace, nil, pod, options); err != nil {
		return "", fmt.Errorf("Error from server (Forbidden): %w", err)
	}
	if options.GracePeriodSeconds == nil {
		options.GracePeriodSeconds = pod.Spec.TerminationGracePeriodSeconds
	}
	w.remove(p, *options.GracePeriodSeconds)
	if c.force {
		return fmt.Sprintf("pod %q force deleted from %s namespace\n", pod.Name, pod.Namespace), nil
	}
	return fmt.Sprintf("pod %q deleted from %s namespace\n", pod.Name, pod.Namespace), nil
}

func (w *world) mark(c command, verb string, args []string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("error: name a resource and a KEY=VALUE")
	}
	if verb == "label" && (args[0] == "namespace" || args[0] == "ns") {
		return w.labelNamespace(args[1:])
	}
	if verb == "label" {
		return "", errors.New("error: only namespaces are labelled in this cluster")
	}
	p, err := w.find(c, args)
	if err != nil {
		return "", err
	}
	k, v, err := keyValue(args[len(args)-1])
	if err != nil {
		return "", err
	}
	p.pod.Annotations = withValue(p.pod.Annotations, k, v)
	return fmt.Sprintf("pod/%s annotated\n", p.pod.Name), nil
}

func (w *world) labelNamespace(args []string) (string, error) {
	if len(args) != 2 {
		return "", errors.New("error: usage: kubectl label namespace NAME KEY=VALUE")
	}
	ns := w.namespaces[args[0]]
	if ns == nil {
		return "", fmt.Errorf("Error from server (NotFound): namespaces %q not found", args[0])
	}
	if k, removed := strings.CutSuffix(args[1], "-"); removed {
		delete(ns.Labels, k)
		return fmt.Sprintf("namespace/%s unlabeled\n", ns.Name), nil
	}
	k, v, err := keyValue(args[1])
	if err != nil {
		return "", err
	}
	ns.Labels = withValue(ns.Labels, k, v)
	return fmt.Sprintf("namespace/%s labeled\n", ns.Name), nil
}

func keyValue(s string) (k, v string, err error) {
	k, v, ok := strings.Cut(s, "=")
	if !ok || k == "" {
		return "", "", fmt.Errorf("error: %q is not KEY=VALUE", s)
	}
	return k, strings.Trim(v, `"'`), nil
}

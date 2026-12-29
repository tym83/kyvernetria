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
	"context"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	cmdutil "k8s.io/kubectl/pkg/cmd/util"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"
)

// This file holds what housework, ceiling and paygap share. Those three and
// walkhome are named after women's social experience, not biology; see
// "Social experience" in docs/RESEARCH.md.

// Kinds of controllers and owners.
const (
	kindNode        = "Node"
	kindReplicaSet  = "ReplicaSet"
	kindStatefulSet = "StatefulSet"
	kindDaemonSet   = "DaemonSet"
)

// amount is CPU in millicores and memory in bytes.
type amount struct{ cpu, mem int64 }

func (a *amount) add(b amount) {
	a.cpu += b.cpu
	a.mem += b.mem
}

func amountOf(l corev1.ResourceList) amount {
	return amount{cpu: l.Cpu().MilliValue(), mem: l.Memory().Value()}
}

// podUsage is what each container of a pod uses now.
type podUsage map[string]amount

// usageByPod reads the metrics API for ns ("" for all), keyed by
// "namespace/pod". missing says in a sentence why there are no figures.
func usageByPod(ctx context.Context, metrics metricsclient.Interface, ns string) (usage map[string]podUsage, missing string) {
	if metrics == nil {
		return nil, "no client for the metrics API"
	}
	list, err := metrics.MetricsV1beta1().PodMetricses(ns).List(ctx, metav1.ListOptions{})
	switch {
	case apierrors.IsNotFound(err):
		return nil, "the metrics API isn't here (is metrics-server installed?)"
	case apierrors.IsServiceUnavailable(err):
		return nil, "the metrics API isn't answering"
	case err != nil:
		return nil, "the metrics API can't be read: " + firstLine(err.Error())
	case len(list.Items) == 0:
		return nil, "the metrics API has no measurements yet"
	}
	usage = make(map[string]podUsage, len(list.Items))
	for _, pm := range list.Items {
		u := podUsage{}
		for _, c := range pm.Containers {
			u[c.Name] = amountOf(c.Usage)
		}
		usage[pm.Namespace+"/"+pm.Name] = u
	}
	return usage, ""
}

// experienceClients are the clients the read-only commands need. The
// metrics client is nil when it can't be built.
func experienceClients(f cmdutil.Factory) (kubernetes.Interface, metricsclient.Interface, error) {
	kube, err := clusterClient(f)
	if err != nil {
		return nil, nil, err
	}
	var metrics metricsclient.Interface
	if cfg, err := f.ToRESTConfig(); err == nil {
		if m, err := metricsclient.NewForConfig(cfg); err == nil {
			metrics = m
		}
	}
	return kube, metrics, nil
}

// scope is where a command looks: the current namespace, or everywhere
// with -A.
type scope struct{ all bool }

func (s *scope) addFlag(c *cobra.Command) {
	c.Flags().BoolVarP(&s.all, "all-namespaces", "A", false, "Look at every namespace")
}

// namespace is "" for every namespace.
func (s *scope) namespace(f cmdutil.Factory) (string, error) {
	if s.all {
		return metav1.NamespaceAll, nil
	}
	ns, _, err := f.ToRawKubeConfigLoader().Namespace()
	if err != nil {
		return "", failed("tell the current namespace", err)
	}
	return ns, nil
}

// requestError is a request that failed, with what it was for. Its text
// keeps kubectl's wording of the cause, which wrapping alone would lose.
type requestError struct {
	doing string
	cause error
}

func failed(doing string, cause error) error { return &requestError{doing, cause} }

func (e *requestError) Error() string {
	said, ok := cmdutil.StandardErrorMessage(e.cause)
	if !ok {
		said = e.cause.Error()
	}
	return "couldn't " + e.doing + ": " + strings.TrimPrefix(said, "error: ")
}

func (e *requestError) Unwrap() error { return e.cause }

func clusterClient(f cmdutil.Factory) (kubernetes.Interface, error) {
	client, err := f.KubernetesClientSet()
	if err != nil {
		return nil, failed("connect to the cluster", err)
	}
	return client, nil
}

// table prints rows in aligned columns. Like every other print to the
// terminal here, it doesn't report a terminal that is gone.
func table(out io.Writer, flags uint, rows func(io.Writer)) {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', flags)
	rows(w)
	_ = w.Flush()
}

// eachPod pages through the pods of ns ("" for all).
func eachPod(ctx context.Context, client kubernetes.Interface, ns string, fn func(*corev1.Pod)) error {
	opts := metav1.ListOptions{Limit: pageSize}
	for {
		list, err := client.CoreV1().Pods(ns).List(ctx, opts)
		if err != nil {
			return failed("list pods", err)
		}
		for i := range list.Items {
			fn(&list.Items[i])
		}
		if opts.Continue = list.Continue; opts.Continue == "" {
			return nil
		}
	}
}

// workloadOf names the workload a pod belongs to as TYPE/NAME, the way
// kubectl takes it: the Deployment rather than its ReplicaSet. Static and
// bare pods are their own workload.
func workloadOf(p *corev1.Pod) string {
	owner := metav1.GetControllerOf(p)
	switch {
	case owner == nil || owner.Kind == kindNode:
		return "pod/" + p.Name
	case owner.Kind == kindReplicaSet:
		if hash := p.Labels["pod-template-hash"]; hash != "" {
			return "deploy/" + strings.TrimSuffix(owner.Name, "-"+hash)
		}
		return "rs/" + owner.Name
	case owner.Kind == kindStatefulSet:
		return "sts/" + owner.Name
	case owner.Kind == kindDaemonSet:
		return "ds/" + owner.Name
	}
	return strings.ToLower(owner.Kind) + "/" + owner.Name
}

// runs reports whether a pod holds its requests on a node now.
func runs(p *corev1.Pod) bool {
	return p.Spec.NodeName != "" && p.Status.Phase != corev1.PodSucceeded && p.Status.Phase != corev1.PodFailed
}

// isSidecar reports whether an init container is a native sidecar: it
// starts with the init containers and keeps running beside the others.
func isSidecar(c *corev1.Container) bool {
	return c.RestartPolicy != nil && *c.RestartPolicy == corev1.ContainerRestartPolicyAlways
}

func percent(part, whole int64) string {
	if whole <= 0 {
		return "-"
	}
	p := 100 * float64(part) / float64(whole)
	if p > 0 && p < 1 {
		return "<1%"
	}
	return fmt.Sprintf("%.0f%%", p)
}

func quantityOrNone(l corev1.ResourceList, name corev1.ResourceName) string {
	q, ok := l[name]
	if !ok {
		return "none"
	}
	if name == corev1.ResourceMemory {
		return formatMemory(q.Value())
	}
	return q.String()
}

func cores(m int64) string {
	return resource.NewMilliQuantity(m, resource.DecimalSI).String()
}

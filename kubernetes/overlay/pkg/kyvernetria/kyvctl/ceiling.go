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
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/cli-runtime/pkg/genericiooptions"
	"k8s.io/client-go/kubernetes"
	cmdutil "k8s.io/kubectl/pkg/cmd/util"

	"k8s.io/kubernetes/pkg/kyvernetria/voices"
)

const (
	// defaultCeilingWindow has to span two of cAdvisor's own samples, which
	// it takes every 10 to 20 seconds.
	defaultCeilingWindow = 40 * time.Second
	// roomPercent is how much of a node's CPU must be idle for a limit
	// there to be a ceiling rather than a fair share of a busy node.
	roomPercent = 20
)

// cAdvisor's metrics, as the kubelet serves them at /metrics/cadvisor.
const (
	metricPeriods   = "container_cpu_cfs_periods_total"
	metricThrottled = "container_cpu_cfs_throttled_periods_total"
	metricCPU       = "container_cpu_usage_seconds_total"
)

func newCeilingCommand(f cmdutil.Factory, streams genericiooptions.IOStreams) *cobra.Command {
	var where scope
	window, above := defaultCeilingWindow, 10
	c := &cobra.Command{
		Use:   "ceiling [-A]",
		Short: "Find containers held down by their own CPU limit while their node has CPU to spare",
		Long: "ceiling reads the kubelets' cAdvisor metrics twice, --window apart, and finds containers that\n" +
			"were throttled in between: they had work to do and their CPU limit stopped them. When the\n" +
			"node had idle CPU all along, nothing but the limit was in the way. Containers throttled on\n" +
			"a node that is busy are counted separately, since a higher limit would not help them.\n\n" +
			"It needs permission to get nodes/proxy, which is how the kubelets are asked. A node whose\n" +
			"metrics can't be read is named, and nothing is said about its containers.\n\n" +
			"Nothing is changed. Why it has this name: from the outside a glass ceiling can't be seen,\n" +
			"and whoever is under it looks as if she had stopped by herself.",
		Example: "  kyvctl ceiling -n shop\n  kyvctl ceiling -A --window 2m\n  kyvctl ceiling -A --voices",
		Args:    cobra.NoArgs,
	}
	where.addFlag(c)
	c.Flags().DurationVar(&window, "window", window, "How long to watch")
	c.Flags().IntVar(&above, "above", above, "Report containers throttled in at least this percentage of scheduling periods")
	extra := addVoicesFlag(c)
	c.Run = func(cmd *cobra.Command, _ []string) {
		cmdutil.CheckErr(func() error {
			if window < 20*time.Second {
				return errors.New("--window must be at least 20s: the kubelet's figures change only every 10 to 20 seconds")
			}
			if above < 1 || above > 100 {
				return fmt.Errorf("--above is a percentage from 1 to 100, got %d", above)
			}
			ns, err := where.namespace(f)
			if err != nil {
				return err
			}
			client, err := clusterClient(f)
			if err != nil {
				return err
			}
			fmt.Fprintf(streams.ErrOut, "Watching for %s...\n", window)
			r, err := WatchCeiling(cmd.Context(), client, ns, window, kubeletMetrics(client))
			if err != nil {
				return err
			}
			if err := renderCeiling(streams.Out, r, float64(above)/100); err != nil {
				return err
			}
			extra.render(streams.Out, voices.ThemeGlassCeiling)
			return nil
		}())
	}
	return c
}

// containerRef identifies a container in the cluster.
type containerRef struct{ namespace, pod, container string }

// sample is one counter with the time cAdvisor took it.
type sample struct {
	value float64
	at    time.Time
}

// reading is what one kubelet's cAdvisor says at a moment.
type reading struct {
	periods, throttled, cpu map[containerRef]sample
	// node is the CPU time of the root cgroup: everything on the node.
	node sample
}

// metricsReader fetches a node's /metrics/cadvisor.
type metricsReader func(ctx context.Context, node string) ([]byte, error)

func kubeletMetrics(client kubernetes.Interface) metricsReader {
	return func(ctx context.Context, node string) ([]byte, error) {
		return client.CoreV1().RESTClient().Get().AbsPath("/api/v1/nodes", node, "proxy", "metrics", "cadvisor").DoRaw(ctx)
	}
}

// parseCadvisor reads the few metrics ceiling needs. fetched stands in for
// a sample's time when cAdvisor gives none.
func parseCadvisor(raw []byte, fetched time.Time) (*reading, error) {
	parser := expfmt.NewTextParser(model.UTF8Validation)
	families, err := parser.TextToMetricFamilies(ceilingLines(raw))
	if err != nil {
		return nil, fmt.Errorf("can't parse the kubelet's metrics: %w", err)
	}
	r := &reading{periods: map[containerRef]sample{}, throttled: map[containerRef]sample{}, cpu: map[containerRef]sample{}}
	for name, into := range map[string]map[containerRef]sample{metricPeriods: r.periods, metricThrottled: r.throttled, metricCPU: r.cpu} {
		for _, m := range families[name].GetMetric() {
			labels := map[string]string{}
			for _, l := range m.GetLabel() {
				labels[l.GetName()] = l.GetValue()
			}
			s := sampleOf(m, fetched)
			if name == metricCPU && labels["id"] == "/" {
				r.node = s
				continue
			}
			ref := containerRef{labels["namespace"], labels["pod"], labels["container"]}
			if ref.pod == "" || ref.container == "" || ref.container == "POD" {
				continue // a pod's or the pause container's cgroup
			}
			into[ref] = s
		}
	}
	return r, nil
}

// ceilingLines keeps the lines of the three metrics. The page has hundreds
// of kilobytes on a busy node, almost all of it about other things.
func ceilingLines(raw []byte) io.Reader {
	var wanted bytes.Buffer
	for line := range bytes.SplitAfterSeq(raw, []byte("\n")) {
		for _, m := range []string{metricPeriods, metricThrottled, metricCPU} {
			if bytes.HasPrefix(line, []byte(m+"{")) {
				wanted.Write(line)
			}
		}
	}
	return &wanted
}

func sampleOf(m *dto.Metric, fetched time.Time) sample {
	// Without a TYPE line the parser calls the value untyped.
	s := sample{value: m.GetUntyped().GetValue(), at: fetched}
	if m.GetCounter() != nil {
		s.value = m.GetCounter().GetValue()
	}
	if ms := m.GetTimestampMs(); ms != 0 {
		s.at = time.UnixMilli(ms)
	}
	return s
}

// held is a container that met its CPU limit while it was watched.
type held struct {
	containerRef
	workload, node string
	limit          int64   // millicores
	throttled      float64 // share of scheduling periods it was stopped in
	used           int64   // millicores, over the window
	idle           int64   // millicores idle on its node over the window
	room           bool    // the node had CPU to spare
}

// CeilingReport is what WatchCeiling saw.
type CeilingReport struct {
	Window time.Duration
	// Limited counts running containers with a CPU limit, Watched those of
	// them with two readings.
	Limited, Watched int
	Held             []held
	// Unread says, by node, why its metrics couldn't be used.
	Unread map[string]string
}

// WatchCeiling reads every node's cAdvisor twice and compares.
func WatchCeiling(ctx context.Context, client kubernetes.Interface, ns string, window time.Duration, read metricsReader) (*CeilingReport, error) {
	r := &CeilingReport{Window: window, Unread: map[string]string{}}
	pods := map[string][]*corev1.Pod{} // by node
	err := eachPod(ctx, client, ns, func(p *corev1.Pod) {
		if n := len(limited(p)); n > 0 && runs(p) {
			r.Limited += n
			pods[p.Spec.NodeName] = append(pods[p.Spec.NodeName], p)
		}
	})
	if err != nil {
		return nil, err
	}
	first := map[string]*reading{}
	for node := range pods {
		if got := r.take(ctx, node, read); got != nil {
			first[node] = got
		}
	}
	if len(first) == 0 {
		return r, nil
	}
	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("stopped before the second reading: %w", ctx.Err())
	case <-time.After(window):
	}
	for node, before := range first {
		after := r.take(ctx, node, read)
		if after == nil {
			continue
		}
		if err := r.compareNode(ctx, client, pods[node], before, after); err != nil {
			return nil, err
		}
	}
	sort.Slice(r.Held, func(i, j int) bool {
		a, b := r.Held[i], r.Held[j]
		if a.throttled != b.throttled {
			return a.throttled > b.throttled
		}
		return a.namespace+a.pod+a.container < b.namespace+b.pod+b.container
	})
	return r, nil
}

// take reads one node; nil means it couldn't, and Unread says why.
func (r *CeilingReport) take(ctx context.Context, node string, read metricsReader) *reading {
	raw, err := read(ctx, node)
	if err != nil {
		r.Unread[node] = firstLine(err.Error())
		return nil
	}
	got, err := parseCadvisor(raw, time.Now())
	if err != nil {
		r.Unread[node] = firstLine(err.Error())
		return nil
	}
	return got
}

// compareNode compares two readings of the node the pods are on.
func (r *CeilingReport) compareNode(ctx context.Context, client kubernetes.Interface, pods []*corev1.Pod, before, after *reading) error {
	node := pods[0].Spec.NodeName
	used, ok := rate(before.node, after.node)
	if !ok {
		r.Unread[node] = "the kubelet gave no fresh figure for the whole node; try a longer --window"
		return nil
	}
	n, err := client.CoreV1().Nodes().Get(ctx, node, metav1.GetOptions{})
	if err != nil {
		return failed("read node "+node, err)
	}
	capacity := n.Status.Capacity.Cpu().MilliValue()
	idle := max(capacity-int64(1000*used), 0)
	for _, p := range pods {
		r.compare(p, before, after, idle, capacity)
	}
	return nil
}

func (r *CeilingReport) compare(p *corev1.Pod, before, after *reading, idle, capacity int64) {
	for _, c := range limited(p) {
		ref := containerRef{p.Namespace, p.Name, c.Name}
		periods, ok1 := rate(before.periods[ref], after.periods[ref])
		throttled, ok2 := rate(before.throttled[ref], after.throttled[ref])
		used, ok3 := rate(before.cpu[ref], after.cpu[ref])
		if !ok1 || !ok2 || !ok3 {
			continue // started or restarted meanwhile, or not measured twice
		}
		r.Watched++
		if periods == 0 || throttled == 0 {
			continue
		}
		r.Held = append(r.Held, held{
			containerRef: ref, workload: workloadOf(p), node: p.Spec.NodeName,
			limit: c.Resources.Limits.Cpu().MilliValue(), throttled: throttled / periods,
			used: int64(1000 * used), idle: idle, room: 100*idle >= roomPercent*capacity,
		})
	}
}

// rate is how fast a counter grew per second; ok is false if it was not
// read twice or was reset by a restart.
func rate(before, after sample) (float64, bool) {
	seconds := after.at.Sub(before.at).Seconds()
	if before.at.IsZero() || seconds <= 0 || after.value < before.value {
		return 0, false
	}
	return (after.value - before.value) / seconds, true
}

// limited lists the long-running containers of a pod with a CPU limit.
func limited(p *corev1.Pod) []*corev1.Container {
	var out []*corev1.Container
	add := func(c *corev1.Container) {
		if !c.Resources.Limits.Cpu().IsZero() {
			out = append(out, c)
		}
	}
	for i := range p.Spec.InitContainers {
		if isSidecar(&p.Spec.InitContainers[i]) {
			add(&p.Spec.InitContainers[i])
		}
	}
	for i := range p.Spec.Containers {
		add(&p.Spec.Containers[i])
	}
	return out
}

// renderCeiling prints the report. It returns an error when nothing at all
// could be measured, because then there is no answer.
func renderCeiling(out io.Writer, r *CeilingReport, above float64) error {
	if r.Limited == 0 {
		fmt.Fprintln(out, "No running container here has a CPU limit, so none can be held down by one.")
		return nil
	}
	nodes := make([]string, 0, len(r.Unread))
	for n := range r.Unread {
		nodes = append(nodes, n)
	}
	sort.Strings(nodes)
	if r.Watched == 0 {
		why := "none had two fresh readings; try a longer --window"
		if len(nodes) > 0 {
			why = fmt.Sprintf("node %s: %s", nodes[0], r.Unread[nodes[0]])
		}
		return fmt.Errorf("couldn't measure throttling, so I can't say anything about the %s with a CPU limit here (%s)",
			plural(r.Limited, "container"), why)
	}
	var under []held
	busy := 0
	for _, h := range r.Held {
		switch {
		case h.throttled < above:
		case h.room:
			under = append(under, h)
		default:
			busy++
		}
	}
	if len(under) == 0 {
		fmt.Fprintf(out, "Watched %s with a CPU limit for %s: none was held down by it while its node had room.\n",
			plural(r.Watched, "container"), r.Window)
	} else {
		table(out, 0, func(w io.Writer) {
			fmt.Fprintln(w, "NAMESPACE\tWORKLOAD\tPOD\tCONTAINER\tHELD DOWN\tUSED\tLIMIT\tIDLE ON ITS NODE")
			for _, h := range under {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%.0f%% of the time\t%s\t%s\t%s on %s\n",
					h.namespace, h.workload, h.pod, h.container, 100*h.throttled, cores(h.used), cores(h.limit), cores(h.idle), h.node)
			}
		})
		fmt.Fprintf(out, "\n%d of %s with a CPU limit wanted more than it allows, while %s node had CPU to give.\n",
			len(under), plural(r.Watched, "container"), verb(len(under), "its", "their"))
		h := under[0]
		if !strings.HasPrefix(h.workload, "pod/") {
			fmt.Fprintf(out, "If the limit isn't there on purpose, raise it and look again, for example:\n  kyvctl set resources %s -n %s -c %s --limits=cpu=%s\n",
				h.workload, h.namespace, h.container, roomierLimit(h))
		}
	}
	if busy > 0 {
		fmt.Fprintf(out, "\n%s met the limit on a node with less than %d%% of its CPU idle. A higher limit wouldn't help there.\n",
			capitalize(plural(busy, "container")), roomPercent)
	}
	if n := r.Limited - r.Watched; n > 0 && len(nodes) == 0 {
		fmt.Fprintf(out, "\n%s started, stopped or had no fresh figures meanwhile; nothing is said about %s.\n",
			plural(n, "container"), verb(n, "it", "them"))
	}
	for _, n := range nodes {
		fmt.Fprintf(out, "\nI couldn't read node %s, so nothing is said about its containers: %s\n", n, r.Unread[n])
	}
	return nil
}

// roomierLimit suggests twice the limit, or what fits in the idle CPU of
// the node if that is less: a step to measure again after, not an answer.
func roomierLimit(h held) string {
	return cores(min(2*h.limit, h.limit+h.idle))
}

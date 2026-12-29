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
	"slices"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/cli-runtime/pkg/genericiooptions"
	cmdutil "k8s.io/kubectl/pkg/cmd/util"

	"k8s.io/kubernetes/pkg/kyvernetria"
	"k8s.io/kubernetes/pkg/kyvernetria/voices"
)

// Below these differences two containers use the same: measurements of an
// idle container wander by this much.
const (
	sameCPU    = 10       // millicores
	sameMemory = 16 << 20 // bytes
)

func newPayGapCommand(f cmdutil.Factory, streams genericiooptions.IOStreams) *cobra.Command {
	var where scope
	var top int
	similar := 1.5
	c := &cobra.Command{
		Use:   "paygap [-A]",
		Short: "Find containers that do the same work with different requests and limits",
		Long: "paygap compares containers that run the same image with the same command and use about as\n" +
			"much CPU and memory, and shows those whose requests or limits differ all the same. The gap\n" +
			"is counted the way pay gaps are: how much less the lowest gets than the highest, as a share\n" +
			"of the highest.\n\n" +
			"\"About as much\" is within --similar of each other, for both CPU and memory, or closer than\n" +
			"10m and 16Mi. Use comes from the metrics API and is what it measured last: before changing\n" +
			"anything, look again at a busy hour. Replicas of one workload count as one.\n\n" +
			"Nothing is changed. Why it has this name: in OECD countries a woman in the middle of the pay\n" +
			"scale earns 10% less than a man in the middle, both full-time (2024), and between women and\n" +
			"men in the same job at the same employer a gap remains in all 15 countries studied.",
		Example: "  kyvctl paygap -n shop\n  kyvctl paygap -A\n  kyvctl paygap -A --similar 1.2 --voices",
		Args:    cobra.NoArgs,
	}
	where.addFlag(c)
	c.Flags().Float64Var(&similar, "similar", similar, "How many times more one may use than another and still do equal work")
	c.Flags().IntVar(&top, "top", 10, "How many groups to show")
	extra := addVoicesFlag(c)
	c.Run = func(cmd *cobra.Command, _ []string) {
		cmdutil.CheckErr(func() error {
			if similar < 1 {
				return fmt.Errorf("--similar must be at least 1, got %g", similar)
			}
			if top < 1 {
				return fmt.Errorf("--top must be at least 1, got %d", top)
			}
			ns, err := where.namespace(f)
			if err != nil {
				return err
			}
			if err := runPayGap(cmd.Context(), f, streams.Out, ns, similar, top); err != nil {
				return err
			}
			extra.render(streams.Out, voices.ThemePayGap)
			return nil
		}())
	}
	return c
}

func runPayGap(ctx context.Context, f cmdutil.Factory, out io.Writer, ns string, similar float64, top int) error {
	client, metrics, err := experienceClients(f)
	if err != nil {
		return err
	}
	usage, missing := usageByPod(ctx, metrics, ns)
	if missing != "" {
		return fmt.Errorf("can't tell which work is equal without measuring it: %s", missing)
	}
	var pods []corev1.Pod
	if err := eachPod(ctx, client, ns, func(p *corev1.Pod) { pods = append(pods, *p) }); err != nil {
		return err
	}
	jobs := jobsOf(pods, usage)
	renderPayGap(out, payGaps(jobs, similar), len(jobs), top)
	return nil
}

// job is a container of a workload: what it does and what it is given.
// Replicas with the same resources are one job, with their average use.
type job struct {
	namespace, workload, container, image string
	// imageID is the image's digest once it runs: two tags may name one
	// image, and one tag two.
	imageID string
	// command is the program it runs instead of the image's own: a shell
	// image running two scripts does two jobs. args are its arguments,
	// which may or may not make the work different.
	command, args string
	resources     corev1.ResourceRequirements
	replicas      int
	used          amount
}

func (j *job) key() string {
	return strings.Join([]string{j.imageID, j.namespace, j.workload, j.container, pay(j.resources), j.command, j.args}, "\x00")
}

// payFields are what a container is given, in the order they are shown.
var payFields = []struct {
	title string
	limit bool
	name  corev1.ResourceName
}{
	{"CPU request", false, corev1.ResourceCPU},
	{"CPU limit", true, corev1.ResourceCPU},
	{"memory request", false, corev1.ResourceMemory},
	{"memory limit", true, corev1.ResourceMemory},
}

// given returns one of the four payFields of a container, in millicores or
// bytes; ok is false when it isn't set.
func given(r corev1.ResourceRequirements, field int) (value int64, ok bool) {
	list := r.Requests
	if payFields[field].limit {
		list = r.Limits
	}
	q, ok := list[payFields[field].name]
	if !ok {
		return 0, false
	}
	if payFields[field].name == corev1.ResourceCPU {
		return q.MilliValue(), true
	}
	return q.Value(), true
}

func pay(r corev1.ResourceRequirements) string {
	var b strings.Builder
	for i := range payFields {
		value, ok := given(r, i)
		fmt.Fprintf(&b, "%d/%v ", value, ok)
	}
	return b.String()
}

// jobsOf lists the measured containers, one per workload.
func jobsOf(pods []corev1.Pod, usage map[string]podUsage) []job {
	found := map[string]*job{}
	for i := range pods {
		p := &pods[i]
		used, ok := usage[p.Namespace+"/"+p.Name]
		if !ok || !runs(p) || p.Labels[kyvernetria.PlacentaLabel] != "" {
			continue
		}
		ids := map[string]string{}
		for _, cs := range append(slices.Clone(p.Status.InitContainerStatuses), p.Status.ContainerStatuses...) {
			ids[cs.Name] = cs.ImageID[strings.LastIndex(cs.ImageID, "@")+1:]
		}
		add := func(c *corev1.Container) {
			u, ok := used[c.Name]
			if !ok {
				return
			}
			j := &job{
				namespace: p.Namespace, workload: workloadOf(p), container: c.Name, image: c.Image,
				imageID: orDefault(ids[c.Name], c.Image), resources: c.Resources,
				command: strings.Join(c.Command, " "), args: strings.Join(c.Args, " "),
			}
			// During a rollout or an in-place resize, replicas of one
			// workload may differ; then they are separate jobs.
			if same := found[j.key()]; same != nil {
				j = same
			}
			j.replicas++
			j.used.add(u)
			found[j.key()] = j
		}
		for i := range p.Spec.InitContainers {
			if isSidecar(&p.Spec.InitContainers[i]) {
				add(&p.Spec.InitContainers[i])
			}
		}
		for i := range p.Spec.Containers {
			add(&p.Spec.Containers[i])
		}
	}
	out := make([]job, 0, len(found))
	for _, j := range found {
		j.used.cpu /= int64(j.replicas)
		j.used.mem /= int64(j.replicas)
		out = append(out, *j)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].key() < out[b].key() })
	return out
}

// payGap is a group of jobs that do equal work and are given different
// resources.
type payGap struct {
	jobs []job
	gaps [4]float64 // by payFields: (highest-lowest)/highest
	// unlimited marks a limit that some of the jobs have and others don't.
	unlimited [4]bool
	// args is true when they don't all have the same arguments.
	args bool
}

// payGaps groups jobs with the same image, command and similar use, and
// returns the groups in which somebody is given less than somebody else.
func payGaps(jobs []job, similar float64) []payGap {
	type work struct{ imageID, command string }
	byWork := map[work][]job{}
	var kinds []work
	for _, j := range jobs {
		w := work{j.imageID, j.command}
		if byWork[w] == nil {
			kinds = append(kinds, w)
		}
		byWork[w] = append(byWork[w], j)
	}
	var out []payGap
	for _, w := range kinds {
		same := byWork[w]
		sort.SliceStable(same, func(a, b int) bool { return same[a].used.cpu < same[b].used.cpu })
		var groups [][]job
	next:
		for _, j := range same {
			for i, g := range groups {
				if !slices.ContainsFunc(g, func(o job) bool { return !equalWork(j, o, similar) }) {
					groups[i] = append(g, j)
					continue next
				}
			}
			groups = append(groups, []job{j})
		}
		for _, g := range groups {
			if gap, ok := compare(g); ok {
				out = append(out, gap)
			}
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].widest() > out[b].widest() })
	return out
}

func equalWork(a, b job, similar float64) bool {
	near := func(x, y, noise int64) bool {
		if x > y {
			x, y = y, x
		}
		return y-x <= noise || float64(y) <= similar*float64(x)
	}
	return near(a.used.cpu, b.used.cpu, sameCPU) && near(a.used.mem, b.used.mem, sameMemory)
}

// compare measures the gaps in a group; ok is false when there are none.
func compare(jobs []job) (g payGap, ok bool) {
	g.jobs = jobs
	for i := range payFields {
		var low, high int64
		set := 0
		for n, j := range jobs {
			v, isSet := given(j.resources, i)
			if isSet {
				set++
			}
			if n == 0 || v < low {
				low = v
			}
			high = max(high, v)
		}
		if set > 0 && set < len(jobs) && payFields[i].limit {
			// No limit is not a low limit: there is no ratio to give.
			g.unlimited[i], ok = true, true
			continue
		}
		if high > low {
			g.gaps[i] = float64(high-low) / float64(high)
			ok = true
		}
	}
	for _, j := range jobs[1:] {
		g.args = g.args || j.args != jobs[0].args
	}
	return g, ok
}

func (g *payGap) widest() float64 { return slices.Max(g.gaps[:]) }

func renderPayGap(out io.Writer, gaps []payGap, compared, top int) {
	if len(gaps) == 0 {
		fmt.Fprintf(out, "Compared %s: wherever the same image does about the same work, it is given the same.\n", plural(compared, "container"))
		return
	}
	for i, g := range gaps {
		if i == top {
			fmt.Fprintf(out, "...and %s (--top %d shows all)\n\n", plural(len(gaps)-top, "more group"), len(gaps))
			break
		}
		fmt.Fprintf(out, "%s: equal work, different pay\n", g.jobs[0].image)
		table(out, 0, func(w io.Writer) {
			fmt.Fprintln(w, "  NAMESPACE\tWORKLOAD\tCONTAINER\tPODS\tCPU USED\tREQUEST\tLIMIT\tMEMORY USED\tREQUEST\tLIMIT")
			for _, j := range g.jobs {
				r := j.resources
				fmt.Fprintf(w, "  %s\t%s\t%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\n", j.namespace, j.workload, j.container, j.replicas,
					cores(j.used.cpu), quantityOrNone(r.Requests, corev1.ResourceCPU), quantityOrNone(r.Limits, corev1.ResourceCPU),
					formatMemory(j.used.mem), quantityOrNone(r.Requests, corev1.ResourceMemory), quantityOrNone(r.Limits, corev1.ResourceMemory))
			}
		})
		fmt.Fprintf(out, "  Gap: %s.\n", g.describe())
		if g.args {
			fmt.Fprintln(out, "  Their arguments differ, so check that the work is the same.")
		}
		fmt.Fprintln(out)
	}
	fmt.Fprintf(out, "%s among %s measured. Give equal work equal requests, or write down why not.\n",
		capitalize(plural(len(gaps), "gap")), plural(compared, "container"))
}

func (g *payGap) describe() string {
	var parts []string
	for i, f := range payFields {
		switch {
		case g.unlimited[i]:
			parts = append(parts, f.title+" set for some and not for others")
		case g.gaps[i] > 0:
			parts = append(parts, fmt.Sprintf("%s %.0f%%", f.title, 100*g.gaps[i]))
		}
	}
	return strings.Join(parts, ", ")
}

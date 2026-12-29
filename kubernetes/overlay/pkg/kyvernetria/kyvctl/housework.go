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
	"text/tabwriter"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/spf13/cobra"
	batchv1 "k8s.io/api/batch/v1"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/cli-runtime/pkg/genericiooptions"
	cmdutil "k8s.io/kubectl/pkg/cmd/util"

	"k8s.io/kubernetes/pkg/kyvernetria"
	"k8s.io/kubernetes/pkg/kyvernetria/voices"
)

// chore is a kind of housework: work that keeps the cluster going and that
// no user of it sees.
type chore int

const (
	choreSystem chore = iota
	choreDaemonSet
	choreCronJob
	choreSidecar
	choreReserved
	// paidWork is what the cluster is for: everything else.
	paidWork
)

var choreNames = [...]string{
	"System namespaces", "DaemonSets elsewhere", "CronJobs, running now",
	"Sidecars", "Room held for launches", "The services themselves",
}

// systemNamespaces hold the cluster's own workloads, whatever their labels.
var systemNamespaces = []string{"kube-system", "kube-public", "kube-node-lease", "local-path-storage", kyvernetria.SystemNamespace}

// helperNames are containers that well-known projects inject beside the
// application without marking them as native sidecars.
var helperNames = map[string]bool{
	"istio-proxy": true, "linkerd-proxy": true, "envoy": true, "envoy-sidecar": true, "consul-dataplane": true,
	"vault-agent": true, "daprd": true, "cloud-sql-proxy": true, "cloudsql-proxy": true, "oauth2-proxy": true,
	"kube-rbac-proxy": true, "config-reloader": true, "opentelemetry-collector": true, "otc-container": true,
	"jaeger-agent": true, "fluent-bit": true, "fluentd": true, "filebeat": true, "promtail": true, "vector": true,
}

const defaultContainerAnnotation = "kubectl.kubernetes.io/default-container"

// tally is what a group of containers asks for and uses.
type tally struct {
	pods, containers, unasked int
	requested, used           amount
}

// Housework is who keeps the cluster going, and at what cost.
type Housework struct {
	Chores  [paidWork + 1]tally
	Workers map[string]*worker
	// Ambiguous counts containers that share a pod with another one while
	// nothing says which is the helper; they count as the service's own.
	Ambiguous int
	Rounds    []round
}

// worker is one workload that does housework.
type worker struct {
	namespace, workload string
	chore               chore
	tally
}

// round is a CronJob over a day rather than at this moment.
type round struct {
	name     string
	perDay   int
	duration time.Duration
	request  amount
	average  amount
}

func newHouseworkCommand(f cmdutil.Factory, streams genericiooptions.IOStreams) *cobra.Command {
	var top int
	var system []string
	c := &cobra.Command{
		Use:   "housework",
		Short: "Show the invisible work: what the cluster spends on keeping itself running, and who does it",
		Long: "housework adds up what sidecars, DaemonSets, CronJobs and the system namespaces request and\n" +
			"use, its share of everything that runs, and which workloads do it. Each container counts\n" +
			"once: in a system namespace first, then as a DaemonSet, a CronJob, a sidecar. It also names\n" +
			"the housework that requests nothing, which the scheduler counts as free.\n\n" +
			"System namespaces are kube-system, kube-public, kube-node-lease, local-path-storage,\n" +
			"kyvernetria-system, those labelled kyvernetria.io/self=true, and any given with --system.\n" +
			"Use comes from the metrics API; without it only requests are shown.\n\n" +
			"Nothing is changed. Why it has this name: women do about three quarters of the world's\n" +
			"unpaid care work (ILO, 2018), and it is missing from most accounts too.",
		Example: "  kyvctl housework\n  kyvctl housework --system monitoring,ingress-nginx --top 20\n  kyvctl housework --voices",
		Args:    cobra.NoArgs,
	}
	c.Flags().IntVar(&top, "top", 10, "How many workloads to list")
	c.Flags().StringSliceVar(&system, "system", nil, "More namespaces to count as the system's (comma-separated)")
	extra := addVoicesFlag(c)
	c.Run = func(cmd *cobra.Command, args []string) {
		cmdutil.CheckErr(func() error {
			if top < 1 {
				return fmt.Errorf("--top must be at least 1, got %d", top)
			}
			if err := runHousework(cmd.Context(), f, streams.Out, system, top); err != nil {
				return err
			}
			extra.render(streams.Out, voices.ThemeUnpaidWork)
			return nil
		}())
	}
	return c
}

func runHousework(ctx context.Context, f cmdutil.Factory, out io.Writer, system []string, top int) error {
	client, metrics, err := experienceClients(f)
	if err != nil {
		return err
	}
	namespaces, err := client.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}
	isSystem := map[string]bool{}
	for _, ns := range append(slices.Clone(systemNamespaces), system...) {
		isSystem[ns] = true
	}
	for _, ns := range namespaces.Items {
		if ns.Labels[kyvernetria.SelfLabel] == "true" {
			isSystem[ns.Name] = true
		}
	}
	var pods []v1.Pod
	if err := eachPod(ctx, client, metav1.NamespaceAll, "", func(p *v1.Pod) { pods = append(pods, *p) }); err != nil {
		return err
	}
	jobs, err := client.BatchV1().Jobs(metav1.NamespaceAll).List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}
	cronJobs, err := client.BatchV1().CronJobs(metav1.NamespaceAll).List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}
	usage, missing := usageByPod(ctx, metrics, metav1.NamespaceAll)
	h := CountHousework(pods, jobs.Items, cronJobs.Items, usage, isSystem, time.Now())
	renderHousework(out, h, missing, top)
	return nil
}

// CountHousework sorts every running container into its chore.
func CountHousework(pods []v1.Pod, jobs []batchv1.Job, cronJobs []batchv1.CronJob, usage map[string]podUsage, isSystem map[string]bool, now time.Time) *Housework {
	h := &Housework{Workers: map[string]*worker{}}
	cronOf := map[types.UID]string{} // job UID -> CronJob
	for i := range jobs {
		if o := metav1.GetControllerOf(&jobs[i]); o != nil && o.Kind == "CronJob" {
			cronOf[jobs[i].UID] = o.Name
		}
	}
	for i := range pods {
		p := &pods[i]
		if runs(p) {
			h.countPod(p, cronOf, usage[p.Namespace+"/"+p.Name], isSystem[p.Namespace])
		}
	}
	h.Rounds = rounds(cronJobs, jobs, now)
	return h
}

func (h *Housework) countPod(p *v1.Pod, cronOf map[types.UID]string, used podUsage, system bool) {
	workload := workloadOf(p)
	whole := paidWork // the chore of the pod as a whole
	owner := metav1.GetControllerOf(p)
	cron := ""
	if owner != nil {
		cron = cronOf[owner.UID]
	}
	if cron != "" {
		workload = "cronjob/" + cron
	}
	switch {
	case system:
		whole = choreSystem
	case p.Labels[kyvernetria.PlacentaLabel] != "":
		whole = choreReserved
	case owner != nil && owner.Kind == "DaemonSet":
		whole = choreDaemonSet
	case cron != "":
		whole = choreCronJob
	}

	counted := map[chore]bool{} // a pod counts once in each chore it takes part in
	count := func(c *v1.Container, as chore) {
		t := tally{containers: 1, requested: amountOf(c.Resources.Requests), used: used[c.Name]}
		if t.requested.cpu == 0 && t.requested.mem == 0 {
			t.unasked = 1
		}
		if !counted[as] {
			counted[as] = true
			t.pods = 1
		}
		h.Chores[as].add(t)
		if as == paidWork {
			return
		}
		key := fmt.Sprintf("%d/%s/%s", as, p.Namespace, workload)
		if h.Workers[key] == nil {
			h.Workers[key] = &worker{namespace: p.Namespace, workload: workload, chore: as}
		}
		h.Workers[key].add(t)
	}
	as := func(helper bool) chore {
		if helper && whole == paidWork {
			return choreSidecar
		}
		return whole
	}
	for i := range p.Spec.InitContainers {
		if c := &p.Spec.InitContainers[i]; isSidecar(c) {
			count(c, as(true))
		}
	}
	main := p.Annotations[defaultContainerAnnotation]
	if !slices.ContainsFunc(p.Spec.Containers, func(c v1.Container) bool { return c.Name == main }) {
		main = ""
	}
	unknown := 0
	for i := range p.Spec.Containers {
		c := &p.Spec.Containers[i]
		helper := len(p.Spec.Containers) > 1 && c.Name != main && (main != "" || helperNames[c.Name])
		if !helper {
			unknown++
		}
		count(c, as(helper))
	}
	if whole == paidWork && unknown > 1 {
		h.Ambiguous += unknown
	}
}

func (t *tally) add(o tally) {
	t.pods += o.pods
	t.containers += o.containers
	t.unasked += o.unasked
	t.requested.add(o.requested)
	t.used.add(o.used)
}

// rounds estimates what each CronJob asks for over a day: how often its
// schedule fires, times how long its finished runs took, times what a run
// requests. CronJobs without a finished run in their history are left out.
func rounds(cronJobs []batchv1.CronJob, jobs []batchv1.Job, now time.Time) []round {
	took := map[types.UID][]time.Duration{}
	for i := range jobs {
		j := &jobs[i]
		if o := metav1.GetControllerOf(j); o != nil && j.Status.StartTime != nil && j.Status.CompletionTime != nil {
			took[o.UID] = append(took[o.UID], j.Status.CompletionTime.Sub(j.Status.StartTime.Time))
		}
	}
	var out []round
	for i := range cronJobs {
		cj := &cronJobs[i]
		history := took[cj.UID]
		if len(history) == 0 || cj.Spec.Suspend != nil && *cj.Spec.Suspend {
			continue
		}
		perDay, ok := firesPerDay(cj.Spec.Schedule, now)
		if !ok {
			continue
		}
		var sum time.Duration
		for _, d := range history {
			sum += d
		}
		r := round{name: cj.Namespace + "/" + cj.Name, perDay: perDay, duration: sum / time.Duration(len(history))}
		for _, c := range cj.Spec.JobTemplate.Spec.Template.Spec.Containers {
			r.request.add(amountOf(c.Resources.Requests))
		}
		share := float64(perDay) * r.duration.Seconds() / (24 * time.Hour).Seconds()
		r.average = amount{cpu: int64(share * float64(r.request.cpu)), mem: int64(share * float64(r.request.mem))}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].average.cpu != out[j].average.cpu {
			return out[i].average.cpu > out[j].average.cpu
		}
		return out[i].name < out[j].name
	})
	return out
}

// firesPerDay counts how often a schedule fires in the 24 hours after now.
func firesPerDay(schedule string, now time.Time) (int, bool) {
	s, err := cron.ParseStandard(schedule)
	if err != nil {
		return 0, false
	}
	n, end := 0, now.Add(24*time.Hour)
	for t := s.Next(now); !t.IsZero() && !t.After(end); t = s.Next(t) {
		n++
	}
	return n, true
}

func renderHousework(out io.Writer, h *Housework, missing string, top int) {
	var all, house tally
	for c, t := range h.Chores {
		all.add(t)
		if chore(c) != paidWork {
			house.add(t)
		}
	}
	if all.containers == 0 {
		fmt.Fprintln(out, "Nothing is running here, so there is no housework to count.")
		return
	}
	measured := missing == ""
	line := func(w io.Writer, name string, t tally) {
		used := "-\t-\t-\t-"
		if measured {
			used = fmt.Sprintf("%s\t%s\t%s\t%s", cores(t.used.cpu), percent(t.used.cpu, all.used.cpu),
				formatMemory(t.used.mem), percent(t.used.mem, all.used.mem))
		}
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\t%s\t%s\t\n", name, t.containers,
			cores(t.requested.cpu), percent(t.requested.cpu, all.requested.cpu),
			formatMemory(t.requested.mem), percent(t.requested.mem, all.requested.mem), used)
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "\tCONTAINERS\tCPU ASKED\t\tMEMORY ASKED\t\tCPU USED\t\tMEMORY USED\t\t")
	for c, t := range h.Chores {
		if t.containers > 0 && chore(c) != paidWork {
			line(w, choreNames[c], t)
		}
	}
	line(w, "Housework in all", house)
	line(w, choreNames[paidWork], h.Chores[paidWork])
	w.Flush()

	if measured {
		fmt.Fprintf(out, "\nKeeping the cluster going takes %s of the CPU and %s of the memory in use.\n",
			percent(house.used.cpu, all.used.cpu), percent(house.used.mem, all.used.mem))
	} else {
		fmt.Fprintf(out, "\nKeeping the cluster going takes %s of the CPU and %s of the memory requested.\nWhat is really used I can't say: %s.\n",
			percent(house.requested.cpu, all.requested.cpu), percent(house.requested.mem, all.requested.mem), missing)
	}

	workers := make([]*worker, 0, len(h.Workers))
	for _, x := range h.Workers {
		workers = append(workers, x)
	}
	// Biggest first, by what is known: use when measured, else requests.
	size := func(x *worker) amount {
		if measured {
			return x.used
		}
		return x.requested
	}
	sort.Slice(workers, func(i, j int) bool {
		a, b := workers[i], workers[j]
		if size(a).cpu != size(b).cpu {
			return size(a).cpu > size(b).cpu
		}
		if size(a).mem != size(b).mem {
			return size(a).mem > size(b).mem
		}
		return a.namespace+"/"+a.workload < b.namespace+"/"+b.workload
	})
	if len(workers) == 0 {
		return
	}
	fmt.Fprintln(out, "\nWho does it:")
	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  NAMESPACE\tWORKLOAD\tAS\tPODS\tCPU ASKED\tCPU USED\tMEMORY ASKED\tMEMORY USED")
	as := [...]string{"system", "daemonset", "cronjob", "sidecar", "reserved room"}
	for i, x := range workers {
		if i == top {
			break
		}
		usedCPU, usedMem := "-", "-"
		if measured {
			usedCPU, usedMem = cores(x.used.cpu), formatMemory(x.used.mem)
		}
		fmt.Fprintf(tw, "  %s\t%s\t%s\t%d\t%s\t%s\t%s\t%s\n", x.namespace, x.workload, as[x.chore], x.pods,
			askedOrNothing(cores(x.requested.cpu), x.requested.cpu), usedCPU,
			askedOrNothing(formatMemory(x.requested.mem), x.requested.mem), usedMem)
	}
	tw.Flush()
	if n := len(workers) - top; n > 0 {
		fmt.Fprintf(out, "  and %s (--top %d shows all)\n", plural(n, "more workload"), len(workers))
	}

	if house.unasked > 0 {
		var names []string
		for _, x := range workers {
			if x.unasked > 0 {
				names = append(names, x.namespace+"/"+x.workload)
			}
		}
		fmt.Fprintf(out, "\n%s of housework %s for nothing, so the scheduler counts the work as free\nand evicts it first when memory runs short: %s.\nGive them requests from what they use.\n",
			plural(house.unasked, "container"), verb(house.unasked, "asks", "ask"), listFew(names, 6))
	}
	if len(h.Rounds) > 0 {
		fmt.Fprintln(out, "\nCronJobs over a day (schedule × how long finished runs took × what a run asks for):")
		for i, r := range h.Rounds {
			if i == top {
				fmt.Fprintf(out, "  and %s more\n", plural(len(h.Rounds)-top, "CronJob"))
				break
			}
			fmt.Fprintf(out, "  %s runs %s a day for about %s, which is like %s CPU and %s around the clock\n",
				r.name, plural(r.perDay, "time"), r.duration.Round(time.Second), cores(r.average.cpu), formatMemory(r.average.mem))
		}
	}
	if h.Ambiguous > 0 {
		fmt.Fprintf(out, "\n%s share a pod and nothing says which one is the helper; I counted them as\nthe services' own. The annotation %s names the main one.\n",
			plural(h.Ambiguous, "container"), defaultContainerAnnotation)
	}
}

func askedOrNothing(s string, n int64) string {
	if n == 0 {
		return "nothing"
	}
	return s
}

func verb(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// listFew joins at most n names and says how many it left out.
func listFew(names []string, n int) string {
	if len(names) <= n {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(names[:n], ", "), len(names)-n)
}

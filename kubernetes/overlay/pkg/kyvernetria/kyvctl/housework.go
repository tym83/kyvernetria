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
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/spf13/cobra"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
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
	c.Run = func(cmd *cobra.Command, _ []string) {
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
		return failed("list namespaces", err)
	}
	isSystem := map[string]bool{}
	for _, ns := range append(slices.Clone(systemNamespaces), system...) {
		isSystem[ns] = true
	}
	for _, ns := range namespaces.Items {
		if ns.Labels[kyvernetria.SelfLabel] == strconv.FormatBool(true) {
			isSystem[ns.Name] = true
		}
	}
	var pods []corev1.Pod
	if err := eachPod(ctx, client, metav1.NamespaceAll, func(p *corev1.Pod) { pods = append(pods, *p) }); err != nil {
		return err
	}
	jobs, err := client.BatchV1().Jobs(metav1.NamespaceAll).List(ctx, metav1.ListOptions{})
	if err != nil {
		return failed("list Jobs", err)
	}
	cronJobs, err := client.BatchV1().CronJobs(metav1.NamespaceAll).List(ctx, metav1.ListOptions{})
	if err != nil {
		return failed("list CronJobs", err)
	}
	usage, missing := usageByPod(ctx, metrics, metav1.NamespaceAll)
	h := CountHousework(pods, jobs.Items, cronJobs.Items, usage, isSystem, time.Now())
	renderHousework(out, h, missing, top)
	return nil
}

// CountHousework sorts every running container into its chore.
func CountHousework(pods []corev1.Pod, jobs []batchv1.Job, cronJobs []batchv1.CronJob, usage map[string]podUsage, isSystem map[string]bool, now time.Time) *Housework {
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

func (h *Housework) countPod(p *corev1.Pod, cronOf map[types.UID]string, used podUsage, system bool) {
	cronJob := ""
	if owner := metav1.GetControllerOf(p); owner != nil {
		cronJob = cronOf[owner.UID]
	}
	n := podCount{h: h, pod: p, workload: workloadOf(p), used: used, counted: map[chore]bool{}}
	if cronJob != "" {
		n.workload = "cronjob/" + cronJob
	}
	whole := wholeChore(p, cronJob, system)
	helping := whole // what a helper container of the pod does
	if whole == paidWork {
		helping = choreSidecar
	}
	for i := range p.Spec.InitContainers {
		if c := &p.Spec.InitContainers[i]; isSidecar(c) {
			n.count(c, helping)
		}
	}
	main := mainContainer(p)
	unknown := 0
	for i := range p.Spec.Containers {
		c := &p.Spec.Containers[i]
		if len(p.Spec.Containers) > 1 && c.Name != main && (main != "" || helperNames[c.Name]) {
			n.count(c, helping)
			continue
		}
		unknown++
		n.count(c, whole)
	}
	if whole == paidWork && unknown > 1 {
		h.Ambiguous += unknown
	}
}

// wholeChore is the chore of a pod as a whole, or paidWork.
func wholeChore(p *corev1.Pod, cronJob string, system bool) chore {
	owner := metav1.GetControllerOf(p)
	switch {
	case system:
		return choreSystem
	case p.Labels[kyvernetria.PlacentaLabel] != "":
		return choreReserved
	case owner != nil && owner.Kind == kindDaemonSet:
		return choreDaemonSet
	case cronJob != "":
		return choreCronJob
	}
	return paidWork
}

// mainContainer is the container the pod's annotation names, or "".
func mainContainer(p *corev1.Pod) string {
	main := p.Annotations[defaultContainerAnnotation]
	if !slices.ContainsFunc(p.Spec.Containers, func(c corev1.Container) bool { return c.Name == main }) {
		return ""
	}
	return main
}

// podCount adds the containers of one pod to the housework.
type podCount struct {
	h        *Housework
	pod      *corev1.Pod
	workload string
	used     podUsage
	counted  map[chore]bool // a pod counts once in each chore it takes part in
}

func (n *podCount) count(c *corev1.Container, as chore) {
	t := tally{containers: 1, requested: amountOf(c.Resources.Requests), used: n.used[c.Name]}
	if t.requested.cpu == 0 && t.requested.mem == 0 {
		t.unasked = 1
	}
	if !n.counted[as] {
		n.counted[as] = true
		t.pods = 1
	}
	n.h.Chores[as].add(t)
	if as == paidWork {
		return
	}
	key := fmt.Sprintf("%d/%s/%s", as, n.pod.Namespace, n.workload)
	if n.h.Workers[key] == nil {
		n.h.Workers[key] = &worker{namespace: n.pod.Namespace, workload: n.workload, chore: as}
	}
	n.h.Workers[key].add(t)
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

// houseworkPage is the housework as it is printed.
type houseworkPage struct {
	out        io.Writer
	h          *Housework
	all, house tally
	workers    []*worker // the biggest first
	measured   bool      // use is known, not only requests
	top        int
}

// renderHousework prints the housework. missing says why there are no
// figures of use, or is empty.
func renderHousework(out io.Writer, h *Housework, missing string, top int) {
	p := &houseworkPage{out: out, h: h, measured: missing == "", top: top}
	for c, t := range h.Chores {
		p.all.add(t)
		if chore(c) != paidWork {
			p.house.add(t)
		}
	}
	if p.all.containers == 0 {
		fmt.Fprintln(out, "Nothing is running here, so there is no housework to count.")
		return
	}
	for _, x := range h.Workers {
		p.workers = append(p.workers, x)
	}
	sort.Slice(p.workers, func(i, j int) bool { return p.bigger(p.workers[i], p.workers[j]) })

	p.shares()
	if p.measured {
		fmt.Fprintf(out, "\nKeeping the cluster going takes %s of the CPU and %s of the memory in use.\n",
			percent(p.house.used.cpu, p.all.used.cpu), percent(p.house.used.mem, p.all.used.mem))
	} else {
		fmt.Fprintf(out, "\nKeeping the cluster going takes %s of the CPU and %s of the memory requested.\nWhat is really used I can't say: %s.\n",
			percent(p.house.requested.cpu, p.all.requested.cpu), percent(p.house.requested.mem, p.all.requested.mem), missing)
	}
	if len(p.workers) > 0 {
		p.whoDoesIt()
	}
	if p.house.unasked > 0 {
		p.unasked()
	}
	if len(h.Rounds) > 0 {
		p.rounds()
	}
	if h.Ambiguous > 0 {
		fmt.Fprintf(out, "\n%s share a pod and nothing says which one is the helper; I counted them as\nthe services' own. The annotation %s names the main one.\n",
			plural(h.Ambiguous, "container"), defaultContainerAnnotation)
	}
}

// bigger orders workers by what is known of them: use when it is measured,
// requests otherwise.
func (p *houseworkPage) bigger(a, b *worker) bool {
	x, y := a.requested, b.requested
	if p.measured {
		x, y = a.used, b.used
	}
	switch {
	case x.cpu != y.cpu:
		return x.cpu > y.cpu
	case x.mem != y.mem:
		return x.mem > y.mem
	}
	return a.namespace+"/"+a.workload < b.namespace+"/"+b.workload
}

// shares prints each chore's part of everything that runs.
func (p *houseworkPage) shares() {
	line := func(w io.Writer, name string, t tally) {
		used := "-\t-\t-\t-"
		if p.measured {
			used = fmt.Sprintf("%s\t%s\t%s\t%s", cores(t.used.cpu), percent(t.used.cpu, p.all.used.cpu),
				formatMemory(t.used.mem), percent(t.used.mem, p.all.used.mem))
		}
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\t%s\t%s\t\n", name, t.containers,
			cores(t.requested.cpu), percent(t.requested.cpu, p.all.requested.cpu),
			formatMemory(t.requested.mem), percent(t.requested.mem, p.all.requested.mem), used)
	}
	table(p.out, tabwriter.AlignRight, func(w io.Writer) {
		fmt.Fprintln(w, "\tCONTAINERS\tCPU ASKED\t\tMEMORY ASKED\t\tCPU USED\t\tMEMORY USED\t\t")
		for c, t := range p.h.Chores {
			if t.containers > 0 && chore(c) != paidWork {
				line(w, choreNames[c], t)
			}
		}
		line(w, "Housework in all", p.house)
		line(w, choreNames[paidWork], p.h.Chores[paidWork])
	})
}

func (p *houseworkPage) whoDoesIt() {
	fmt.Fprintln(p.out, "\nWho does it:")
	as := [...]string{"system", "daemonset", "cronjob", "sidecar", "reserved room"}
	table(p.out, 0, func(w io.Writer) {
		fmt.Fprintln(w, "  NAMESPACE\tWORKLOAD\tAS\tPODS\tCPU ASKED\tCPU USED\tMEMORY ASKED\tMEMORY USED")
		for _, x := range p.workers[:min(p.top, len(p.workers))] {
			usedCPU, usedMem := "-", "-"
			if p.measured {
				usedCPU, usedMem = cores(x.used.cpu), formatMemory(x.used.mem)
			}
			fmt.Fprintf(w, "  %s\t%s\t%s\t%d\t%s\t%s\t%s\t%s\n", x.namespace, x.workload, as[x.chore], x.pods,
				askedOrNothing(cores(x.requested.cpu), x.requested.cpu), usedCPU,
				askedOrNothing(formatMemory(x.requested.mem), x.requested.mem), usedMem)
		}
	})
	if n := len(p.workers) - p.top; n > 0 {
		fmt.Fprintf(p.out, "  and %s (--top %d shows all)\n", plural(n, "more workload"), len(p.workers))
	}
}

// unasked names the housework without requests.
func (p *houseworkPage) unasked() {
	var names []string
	for _, x := range p.workers {
		if x.unasked > 0 {
			names = append(names, x.namespace+"/"+x.workload)
		}
	}
	n := p.house.unasked
	fmt.Fprintf(p.out, "\n%s of housework %s for nothing, so the scheduler counts the work as free:\n%s.\nWhen a node runs short of memory, the kubelet evicts pods like these before those that stay\nwithin their requests, unless they are system-critical. Give them requests from what they use.\n",
		plural(n, "container"), verb(n, "asks", "ask"), listFew(names, 6))
}

func (p *houseworkPage) rounds() {
	fmt.Fprintln(p.out, "\nCronJobs over a day (schedule × how long finished runs took × what a run asks for):")
	for i, r := range p.h.Rounds {
		if i == p.top {
			fmt.Fprintf(p.out, "  and %s more\n", plural(len(p.h.Rounds)-p.top, "CronJob"))
			break
		}
		fmt.Fprintf(p.out, "  %s runs %s a day for about %s, which is like %s CPU and %s around the clock\n",
			r.name, plural(r.perDay, "time"), r.duration.Round(time.Second), cores(r.average.cpu), formatMemory(r.average.mem))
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

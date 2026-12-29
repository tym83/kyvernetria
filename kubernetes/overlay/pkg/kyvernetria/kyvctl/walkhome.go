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
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/cli-runtime/pkg/genericiooptions"
	"k8s.io/client-go/kubernetes"
	cmdutil "k8s.io/kubectl/pkg/cmd/util"
	"k8s.io/kubectl/pkg/drain"

	"k8s.io/kubernetes/pkg/kyvernetria"
	"k8s.io/kubernetes/pkg/kyvernetria/voices"
)

// walk is one kyvctl walkhome.
type walk struct {
	client        kubernetes.Interface
	out           io.Writer
	node          string
	timeout       time.Duration // for each pod
	poll          time.Duration
	deleteLocal   bool // emptyDir data may go
	alreadyClosed bool // the node was cordoned before we came
}

func newWalkHomeCommand(f cmdutil.Factory, streams genericiooptions.IOStreams) *cobra.Command {
	w := &walk{out: streams.Out, timeout: 10 * time.Minute, poll: 2 * time.Second}
	var dryRun bool
	c := &cobra.Command{
		Use:   "walkhome node/NAME",
		Short: "Empty a node one pod at a time, each leaving only when the one before has arrived safely",
		Long: "walkhome cordons a node and moves its pods off it one by one. A pod sets off only when the\n" +
			"replacement of the one before it is Ready on another node and back in every Service the old\n" +
			"pod served, and walkhome says so: \"text me when you get home\". kubectl drain evicts\n" +
			"everything at once and waits only for the old pods to go, not for the new ones to arrive.\n\n" +
			"Pods leave through the Eviction API with their own grace period, so PodDisruptionBudgets\n" +
			"are respected and nothing is forced (NoBruteForce never has a reason to object). Pods of\n" +
			"Jobs are not moved: they are given time to finish. DaemonSet and static pods stay, as in\n" +
			"kubectl drain. It refuses to start while the node has pods that nothing would replace, or\n" +
			"whose emptyDir data would be lost (--delete-emptydir-data accepts that).\n\n" +
			"If a replacement doesn't arrive within --timeout, or you press Ctrl-C, it stops there: the\n" +
			"remaining pods stay where they are and the node stays cordoned. Run it again to go on.",
		Example: "  kyvctl walkhome node/worker-1 --dry-run\n  kyvctl walkhome node/worker-1\n  kyvctl walkhome node/worker-1 --timeout 20m --voices",
		Args:    cobra.ExactArgs(1),
	}
	c.Flags().DurationVar(&w.timeout, "timeout", w.timeout, "How long to wait for each pod")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "Say who would leave, in what order and what may hold them up; change nothing")
	c.Flags().BoolVar(&w.deleteLocal, "delete-emptydir-data", false, "Move pods that use emptyDir too; that data is deleted with them")
	extra := addVoicesFlag(c)
	c.Run = func(cmd *cobra.Command, args []string) {
		cmdutil.CheckErr(func() error {
			var err error
			if w.node, err = nodeName(args[0]); err != nil {
				return err
			}
			if w.timeout <= 0 {
				return errors.New("--timeout must be positive")
			}
			if w.client, err = clusterClient(f); err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			if dryRun {
				err = w.rehearse(ctx)
			} else {
				err = w.run(ctx)
			}
			if err != nil {
				return err
			}
			extra.render(streams.Out, voices.ThemeSafety)
			return nil
		}())
	}
	return c
}

func nodeName(target string) (string, error) {
	kind, name, ok := strings.Cut(target, "/")
	if !ok {
		return target, nil
	}
	if normalizeKind(kind) != kindNode || name == "" {
		return "", fmt.Errorf("walkhome takes a node, for example node/worker-1, not %q", target)
	}
	return name, nil
}

// fieldManager owns the fields walkhome changes.
const fieldManager = "kyvctl"

// plan is who leaves, in order: pods that are well first, so that one that
// isn't can't keep the others waiting, then Job pods, which only finish.
type plan struct {
	node   *corev1.Node
	leave  []corev1.Pod
	finish []corev1.Pod
}

func (w *walk) plan(ctx context.Context) (*plan, error) {
	node, err := w.client.CoreV1().Nodes().Get(ctx, w.node, metav1.GetOptions{})
	if err != nil {
		return nil, failed("read the node", err)
	}
	nodes, err := w.client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, failed("list nodes", err)
	}
	elsewhere := false
	for i := range nodes.Items {
		n := &nodes.Items[i]
		elsewhere = elsewhere || n.Name != w.node && !n.Spec.Unschedulable && nodeReady(n)
	}
	// The same rules about what may leave as kubectl drain, without --force.
	h := &drain.Helper{
		Ctx: ctx, Client: w.client, GracePeriodSeconds: -1, IgnoreAllDaemonSets: true,
		DeleteEmptyDirData: w.deleteLocal, ChunkSize: pageSize, Out: io.Discard, ErrOut: io.Discard,
	}
	list, errs := h.GetPodsForDeletion(w.node)
	if len(errs) > 0 {
		return nil, fmt.Errorf("nobody has left %s yet, because some couldn't arrive anywhere: %s", w.node,
			strings.ReplaceAll(errors.Join(errs...).Error(), "(use --force to override)", "(nothing would start them again)"))
	}
	p := &plan{node: node}
	for _, pod := range list.Pods() {
		if pod.Spec.NodeName != w.node || !runs(&pod) || pod.DeletionTimestamp != nil {
			continue
		}
		if o := metav1.GetControllerOf(&pod); o != nil && o.Kind == "Job" {
			p.finish = append(p.finish, pod)
			continue
		}
		p.leave = append(p.leave, pod)
	}
	if len(p.leave) > 0 && !elsewhere {
		return nil, fmt.Errorf("nobody has left %s yet: no other node is Ready and open to new pods", w.node)
	}
	for _, pods := range [][]corev1.Pod{p.leave, p.finish} {
		sort.SliceStable(pods, func(i, j int) bool {
			if a, b := podReady(&pods[i]), podReady(&pods[j]); a != b {
				return a
			}
			return fullName(&pods[i]) < fullName(&pods[j])
		})
	}
	return p, nil
}

func nodeReady(n *corev1.Node) bool {
	for _, c := range n.Status.Conditions {
		if c.Type == corev1.NodeReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

func fullName(p *corev1.Pod) string { return p.Namespace + "/" + p.Name }

// rehearse says what run would do.
func (w *walk) rehearse(ctx context.Context) error {
	p, err := w.plan(ctx)
	if err != nil {
		return err
	}
	if len(p.leave)+len(p.finish) == 0 {
		fmt.Fprintf(w.out, "Nobody needs to leave %s. (dry run, nothing was changed)\n", w.node)
		return nil
	}
	fmt.Fprintf(w.out, "%s would leave %s one at a time, each when the one before is home:\n", capitalize(plural(len(p.leave), "pod")), w.node)
	for i := range p.leave {
		pod := &p.leave[i]
		var notes []string
		services, err := w.servicesOf(ctx, pod)
		if err != nil {
			return err
		}
		if len(services) > 0 {
			notes = append(notes, "serves "+strings.Join(services, ", "))
		}
		budget, err := w.tightBudget(ctx, pod)
		if err != nil {
			return err
		}
		if budget != "" {
			notes = append(notes, "budget "+budget+" allows no disruption right now, so it would wait")
		}
		if !podReady(pod) && pod.Labels[kyvernetria.PlacentaLabel] == "" {
			notes = append(notes, "isn't Ready now, so its replacement may not be either")
		}
		note := ""
		if len(notes) > 0 {
			note = " (" + strings.Join(notes, "; ") + ")"
		}
		fmt.Fprintf(w.out, "  %d. %s%s\n", i+1, fullName(pod), note)
	}
	if len(p.finish) > 0 {
		fmt.Fprintf(w.out, "Then it would wait for Job pods to finish: %s.\n", names(p.finish))
	}
	fmt.Fprintln(w.out, "(dry run, nothing was changed)")
	return nil
}

// tightBudget names a PodDisruptionBudget over the pod that allows no
// disruption now.
func (w *walk) tightBudget(ctx context.Context, pod *corev1.Pod) (string, error) {
	list, err := w.client.PolicyV1().PodDisruptionBudgets(pod.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", failed("list PodDisruptionBudgets", err)
	}
	for i := range list.Items {
		pdb := &list.Items[i]
		sel, err := metav1.LabelSelectorAsSelector(pdb.Spec.Selector)
		if err == nil && pdb.Status.DisruptionsAllowed == 0 && sel.Matches(labels.Set(pod.Labels)) {
			return pdb.Name, nil
		}
	}
	return "", nil
}

func names(pods []corev1.Pod) string {
	out := make([]string, len(pods))
	for i := range pods {
		out[i] = fullName(&pods[i])
	}
	return listFew(out, 10)
}

// run empties the node.
func (w *walk) run(ctx context.Context) error {
	p, err := w.plan(ctx)
	if err != nil {
		return err
	}
	w.alreadyClosed = p.node.Spec.Unschedulable
	if !w.alreadyClosed {
		patch := []byte(`{"spec":{"unschedulable":true}}`)
		if _, err := w.client.CoreV1().Nodes().Patch(ctx, w.node, types.StrategicMergePatchType, patch, metav1.PatchOptions{FieldManager: fieldManager}); err != nil {
			return failed("cordon "+w.node, err)
		}
		fmt.Fprintf(w.out, "%s is cordoned: nobody new comes in.\n", w.node)
	}
	if len(p.leave) > 0 {
		fmt.Fprintf(w.out, "%s to walk home, one at a time.\n", capitalize(plural(len(p.leave), "pod")))
	}
	var left []corev1.Pod
	for i := range p.leave {
		pod := &p.leave[i]
		fmt.Fprintf(w.out, "\n[%d/%d] %s\n", i+1, len(p.leave), fullName(pod))
		if err := w.walkOne(ctx, pod); err != nil {
			return w.stopped(p, i, pod, err)
		}
		left = append(left, *pod)
	}
	if err := w.waitGone(ctx, p.finish, "to finish"); err != nil {
		return fmt.Errorf("everyone who could leave %s is home, but %w. The node stays cordoned; run walkhome again to go on waiting",
			w.node, err)
	}
	if err := w.waitGone(ctx, left, "to say goodbye on "+w.node); err != nil {
		return fmt.Errorf("every replacement is home, but %w. The node stays cordoned", err)
	}
	fmt.Fprintf(w.out, "\nEveryone is home. %s is empty and stays cordoned; when it is back: kyvctl uncordon %s\n", w.node, w.node)
	return nil
}

// stopped says where the walk ended and what to do about it.
func (w *walk) stopped(p *plan, done int, pod *corev1.Pod, cause error) error {
	why := cause.Error()
	if errors.Is(cause, context.Canceled) {
		why = "you asked me to stop"
	}
	rest := p.leave[done+1:]
	msg := fmt.Sprintf("I stopped at %s: %s.\n%d of %d are home.", fullName(pod), why, done, len(p.leave))
	if len(rest) > 0 {
		msg += fmt.Sprintf(" Not asked to leave: %s.", names(rest))
	}
	msg += fmt.Sprintf("\n%s stays cordoned. To go on from here: kyvctl walkhome node/%s", w.node, w.node)
	if w.deleteLocal {
		msg += " --delete-emptydir-data"
	}
	if !w.alreadyClosed {
		msg += "\nTo call it off: kyvctl uncordon " + w.node
	}
	return errors.New(msg)
}

// walkOne sees one pod home.
func (w *walk) walkOne(ctx context.Context, pod *corev1.Pod) error {
	services, err := w.servicesOf(ctx, pod)
	if err != nil {
		return err
	}
	before, err := w.siblings(ctx, pod)
	if err != nil {
		return err
	}
	known := map[types.UID]bool{}
	for _, s := range before {
		known[s.UID] = true
	}
	start := time.Now()
	deadline := start.Add(w.timeout)
	gone, err := w.evict(ctx, pod, deadline)
	if err != nil {
		return err
	}
	if gone {
		fmt.Fprintln(w.out, "  had already left on its own")
		return nil
	}
	fmt.Fprintln(w.out, "  set off")
	if pod.Labels[kyvernetria.PlacentaLabel] != "" {
		fmt.Fprintln(w.out, "  only held room for a launch, so nobody waits for its replacement")
		return nil
	}

	said := ""
	for {
		waiting, home, err := w.arrival(ctx, pod, known, services)
		if err != nil {
			return err
		}
		if home != nil {
			back := ""
			if len(services) > 0 {
				back = ", back in " + strings.Join(services, ", ")
			}
			fmt.Fprintf(w.out, "  got home: %s is Ready on %s after %s%s\n", home.Name, home.Spec.NodeName, time.Since(start).Round(time.Second), back)
			return nil
		}
		if waiting != said {
			fmt.Fprintf(w.out, "  %s\n", waiting)
			said = waiting
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("no word from it after %s (%s)", w.timeout, waiting)
		}
		if err := w.pause(ctx); err != nil {
			return err
		}
	}
}

func (w *walk) pause(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("stopped waiting: %w", ctx.Err())
	case <-time.After(w.poll):
		return nil
	}
}

// evict asks the pod to leave, through the Eviction API and with the pod's
// own grace period, and waits while a budget says not yet. gone is true if
// the pod wasn't there any more.
func (w *walk) evict(ctx context.Context, pod *corev1.Pod, deadline time.Time) (gone bool, err error) {
	leaving := metav1.ObjectMeta{Name: pod.Name, Namespace: pod.Namespace}
	said := false
	for {
		// The UID makes sure that the pod we mean is the one that leaves.
		err := w.client.PolicyV1().Evictions(pod.Namespace).Evict(ctx, &policyv1.Eviction{
			ObjectMeta:    leaving,
			DeleteOptions: &metav1.DeleteOptions{Preconditions: &metav1.Preconditions{UID: &pod.UID}},
		})
		switch {
		case err == nil:
			return false, nil
		case apierrors.IsNotFound(err), apierrors.IsConflict(err):
			return true, nil
		case !apierrors.IsTooManyRequests(err):
			return false, failed("ask it to leave", err)
		}
		if !said {
			fmt.Fprintf(w.out, "  waiting: %s\n", firstLine(err.Error()))
			said = true
		}
		if time.Now().After(deadline) {
			return false, fmt.Errorf("it couldn't leave within %s (%s)", w.timeout, firstLine(err.Error()))
		}
		if err := w.pause(ctx); err != nil {
			return false, err
		}
	}
}

// arrival looks for the pod's replacement: a pod of the same workload that
// wasn't there before. home is set once one is Ready on another node and
// in every Service the old pod was in; until then waiting says what is
// missing.
func (w *walk) arrival(ctx context.Context, pod *corev1.Pod, known map[types.UID]bool, services []string) (waiting string, home *corev1.Pod, err error) {
	siblings, err := w.siblings(ctx, pod)
	if err != nil {
		return "", nil, err
	}
	waiting = "waiting for its replacement to appear"
	for i := range siblings {
		s := &siblings[i]
		if known[s.UID] || s.DeletionTimestamp != nil {
			continue
		}
		if waiting, err = w.progress(ctx, s, services); err != nil {
			return "", nil, err
		}
		if waiting == "" {
			return "", s, nil
		}
	}
	return waiting, nil, nil
}

// progress says what a replacement still needs to be home, or "" when it
// is.
func (w *walk) progress(ctx context.Context, pod *corev1.Pod, services []string) (string, error) {
	switch {
	case pod.Spec.NodeName == "":
		return pod.Name + " is looking for a node" + unscheduled(pod), nil
	case pod.Spec.NodeName == w.node:
		return fmt.Sprintf("%s came back to %s", pod.Name, w.node), nil
	case !podReady(pod):
		return fmt.Sprintf("%s is on its way on %s", pod.Name, pod.Spec.NodeName), nil
	}
	in, err := w.servicesOf(ctx, pod)
	if err != nil {
		return "", err
	}
	if missing := without(services, in); len(missing) > 0 {
		return fmt.Sprintf("%s is Ready on %s, not yet in %s", pod.Name, pod.Spec.NodeName, strings.Join(missing, ", ")), nil
	}
	return "", nil
}

// unscheduled is the scheduler's reason, after a colon, or "".
func unscheduled(pod *corev1.Pod) string {
	for _, c := range pod.Status.Conditions {
		if c.Type == corev1.PodScheduled && c.Status == corev1.ConditionFalse && c.Message != "" {
			return ": " + firstLine(c.Message)
		}
	}
	return ""
}

func without(all, some []string) []string {
	have := map[string]bool{}
	for _, s := range some {
		have[s] = true
	}
	var out []string
	for _, s := range all {
		if !have[s] {
			out = append(out, s)
		}
	}
	return out
}

// siblings lists the pods of the same workload, the pod itself included.
// For a Deployment these are the pods of all its ReplicaSets, since a
// rollout may start on the way.
func (w *walk) siblings(ctx context.Context, pod *corev1.Pod) ([]corev1.Pod, error) {
	owner := metav1.GetControllerOf(pod)
	if owner == nil {
		return nil, errors.New("nothing would replace it")
	}
	owners := map[types.UID]bool{owner.UID: true}
	if owner.Kind == kindReplicaSet {
		var err error
		if owners, err = w.rolloutOf(ctx, pod.Namespace, owner.UID); err != nil {
			return nil, err
		}
	}
	var out []corev1.Pod
	err := eachPod(ctx, w.client, pod.Namespace, func(p *corev1.Pod) {
		if o := metav1.GetControllerOf(p); o != nil && owners[o.UID] {
			out = append(out, *p)
		}
	})
	return out, err
}

// rolloutOf returns the ReplicaSet and the others of its Deployment.
func (w *walk) rolloutOf(ctx context.Context, ns string, replicaSet types.UID) (map[types.UID]bool, error) {
	list, err := w.client.AppsV1().ReplicaSets(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, failed("list ReplicaSets", err)
	}
	deployments := map[types.UID]types.UID{}
	for i := range list.Items {
		if d := metav1.GetControllerOf(&list.Items[i]); d != nil {
			deployments[list.Items[i].UID] = d.UID
		}
	}
	out := map[types.UID]bool{replicaSet: true}
	for set, d := range deployments {
		if d == deployments[replicaSet] {
			out[set] = true
		}
	}
	return out, nil
}

// servicesOf names the Services that send the pod traffic now, as svc/NAME.
func (w *walk) servicesOf(ctx context.Context, pod *corev1.Pod) ([]string, error) {
	slices, err := w.client.DiscoveryV1().EndpointSlices(pod.Namespace).List(ctx, metav1.ListOptions{LabelSelector: discoveryv1.LabelServiceName})
	if err != nil {
		return nil, failed("list EndpointSlices", err)
	}
	found := map[string]bool{}
	for i := range slices.Items {
		for _, e := range slices.Items[i].Endpoints {
			if e.TargetRef != nil && e.TargetRef.UID == pod.UID && (e.Conditions.Ready == nil || *e.Conditions.Ready) {
				found["svc/"+slices.Items[i].Labels[discoveryv1.LabelServiceName]] = true
			}
		}
	}
	out := make([]string, 0, len(found))
	for s := range found {
		out = append(out, s)
	}
	sort.Strings(out)
	return out, nil
}

// waitGone waits until none of the pods runs any more.
func (w *walk) waitGone(ctx context.Context, pods []corev1.Pod, what string) error {
	deadline := time.Now().Add(w.timeout)
	for said := false; ; said = true {
		still, err := w.stillRunning(ctx, pods)
		if err != nil {
			return err
		}
		if len(still) == 0 {
			return nil
		}
		if !said {
			fmt.Fprintf(w.out, "\nWaiting for %s %s: %s\n", plural(len(still), "pod"), what, names(still))
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s still needed time %s after %s: %s", plural(len(still), "pod"), what, w.timeout, names(still))
		}
		if err := w.pause(ctx); err != nil {
			return err
		}
	}
}

func (w *walk) stillRunning(ctx context.Context, pods []corev1.Pod) ([]corev1.Pod, error) {
	var still []corev1.Pod
	for i := range pods {
		p, err := w.client.CoreV1().Pods(pods[i].Namespace).Get(ctx, pods[i].Name, metav1.GetOptions{})
		if apierrors.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, failed("look for "+fullName(&pods[i]), err)
		}
		if p.UID == pods[i].UID && runs(p) {
			still = append(still, *p)
		}
	}
	return still, nil
}

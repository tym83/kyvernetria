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

package scheduler

import (
	"errors"
	"strings"
	"testing"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/kubernetes/pkg/scheduler/framework"
)

func TestKyvernetriaSchedulingMessage(t *testing.T) {
	const upstream = "0/3 nodes are available: 3 Insufficient cpu."
	noRoom := &framework.FitError{NumAllNodes: 3, Diagnosis: framework.Diagnosis{PreFilterMsg: "Insufficient cpu"}}
	pending := &v1.Pod{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "api"}}
	running := pending.DeepCopy()
	running.Spec.NodeName = "node-1" // a deferred in-place resize being retried

	if got := kyvernetriaSchedulingMessage(pending, noRoom, upstream); !strings.HasPrefix(got, "We couldn't place shop/api yet") || !strings.Contains(got, upstream) {
		t.Errorf("a pending pod: %q", got)
	}
	if got := kyvernetriaSchedulingMessage(running, noRoom, upstream); got != upstream {
		t.Errorf("a pod that already runs: %q, want upstream's text", got)
	}
	if got := kyvernetriaSchedulingMessage(pending, errors.New("something else"), upstream); got != upstream {
		t.Errorf("another error: %q, want upstream's text", got)
	}
}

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

// Package kubernetes stands in for client-go's clientset when the labs are
// compiled. The admission plugins use one group of it, and the other fifty
// would make the page three times larger.
package kubernetes

import corev1 "k8s.io/client-go/kubernetes/typed/core/v1"

// Interface is the part of the clientset the plugins call.
type Interface interface {
	CoreV1() corev1.CoreV1Interface
}

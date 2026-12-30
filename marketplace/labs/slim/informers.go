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

// Package informers stands in for client-go's informer factory when the labs
// are compiled: the core group only, and nothing ever runs. The labs put
// objects into the informers' stores themselves.
package informers

import (
	"reflect"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/informers/core"
	"k8s.io/client-go/informers/internalinterfaces"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
)

// SharedInformerFactory is the part of the factory the plugins use.
type SharedInformerFactory interface {
	internalinterfaces.SharedInformerFactory
	Core() core.Interface
}

type factory struct {
	client    kubernetes.Interface
	resync    time.Duration
	informers map[reflect.Type]cache.SharedIndexInformer
}

// NewSharedInformerFactory returns a factory whose informers never start.
func NewSharedInformerFactory(client kubernetes.Interface, resync time.Duration) SharedInformerFactory {
	return &factory{client: client, resync: resync, informers: map[reflect.Type]cache.SharedIndexInformer{}}
}

func (f *factory) Start(<-chan struct{}) {}

func (f *factory) InformerFor(obj runtime.Object, build internalinterfaces.NewInformerFunc) cache.SharedIndexInformer {
	kind := reflect.TypeOf(obj)
	if f.informers[kind] == nil {
		f.informers[kind] = build(f.client, f.resync)
	}
	return f.informers[kind]
}

func (f *factory) InformerName() *cache.InformerName { return nil }

func (f *factory) Core() core.Interface { return core.New(f, "", nil) }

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

// Command kyvernetria-lab is what the browser labs run instead of a cluster.
//
// It is compiled inside the patched Kubernetes tree, from the same packages
// the distribution is built from: the Immunity and NoBruteForce admission
// plugins, the changed defaults of a Pod, the Apgar score and the voices. The
// cluster around them is simulated: one list of namespaces and pods, a clock
// that moves when the learner moves it, and processes that take as long to
// stop as a lab says.
package main

import (
	"encoding/json"
	"fmt"
)

// request is one call from a page.
type request struct {
	Op string `json:"op"`
	// Lab is whose cluster it is about; each lab has its own.
	Lab string `json:"lab"`
	// Command is a kubectl command line, and Files the files it may apply.
	// For "admits" it is a pod as namespace/name.
	Command string            `json:"command"`
	Files   map[string]string `json:"files"`
	Seconds int64             `json:"seconds"`
	Text    string            `json:"text"`
	ID      string            `json:"id"`
}

type labs struct {
	worlds map[string]*world
	voices *voiceLab
}

func newLabs() *labs { return &labs{worlds: map[string]*world{}} }

func (l *labs) answer(raw string) (string, error) {
	var r request
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return "", fmt.Errorf("read the request: %w", err)
	}
	result, err := l.do(r)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("write the answer: %w", err)
	}
	return string(out), nil
}

func (l *labs) do(r request) (any, error) {
	switch r.Op {
	case "reset":
		w, err := newWorld(r.Lab)
		if err != nil {
			return nil, err
		}
		l.worlds[r.Lab] = w
		return w.state(), nil
	case "kubectl", "wait", "admits":
		w := l.worlds[r.Lab]
		if w == nil {
			return nil, fmt.Errorf("lab %q has no cluster yet", r.Lab)
		}
		return w.do(r), nil
	case "deliver":
		return deliver(r.Text), nil
	case "voices", "voice", "check-voice":
		if l.voices == nil {
			v, err := newVoiceLab()
			if err != nil {
				return nil, err
			}
			l.voices = v
		}
		return l.voices.do(r)
	}
	return nil, fmt.Errorf("unknown operation %q", r.Op)
}

// reply is what a command printed and the cluster after it.
type reply struct {
	Output string     `json:"output"`
	Failed bool       `json:"failed"`
	State  worldState `json:"state"`
}

func (w *world) do(r request) reply {
	var out string
	var err error
	switch r.Op {
	case "kubectl":
		out, err = w.kubectl(r.Command, r.Files)
	case "wait":
		w.advance(r.Seconds)
	case "admits":
		err = w.readmit(r.Command)
	}
	if err != nil {
		out += err.Error()
	}
	return reply{Output: out, Failed: err != nil, State: w.state()}
}

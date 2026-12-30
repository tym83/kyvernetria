//go:build js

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

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall/js"
	"time"
)

// In a browser the wrapper has no apiserver to start. The labs in
// marketplace/labs simulate the node around it: its clock, its boots and how
// its kube-apiserver ends. Everything the wrapper itself decides, the first
// choice, what counts as a crash, when a node escapes, is the code that runs
// on a real node, on a file system in memory.

// labNode is a simulated control-plane node.
type labNode struct {
	dir  string
	now  time.Time
	boot int
}

var labNodes = map[string]*labNode{}

func (n *labNode) wrapper() *wrapper {
	w := newWrapper(Mosaic)
	w.cell.Dir = n.dir
	w.cell.Now = func() time.Time { return n.now }
	w.cell.BootID = func() string { return fmt.Sprintf("boot-%d", n.boot) }
	return w
}

// labState is what a lab shows of a node, read back from its files.
type labState struct {
	Allele    string   `json:"allele"`
	Time      string   `json:"time"`
	Boot      int      `json:"boot"`
	Crashes   int      `json:"crashes"`
	Escapes   []string `json:"escapes"`
	Upgrading bool     `json:"upgrading"`
	Log       []string `json:"log"`
}

func (n *labNode) state(log string) (labState, error) {
	c := n.wrapper().cell
	allele, err := c.read()
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return labState{}, err
	}
	escapes, err := os.ReadFile(filepath.Join(n.dir, "escapes"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return labState{}, err
	}
	return labState{
		Allele:    allele,
		Time:      n.now.UTC().Format(time.RFC3339),
		Boot:      n.boot,
		Crashes:   len(c.recent(filepath.Join(n.dir, Mosaic+".crashes"), n.now)),
		Escapes:   nonEmptyLines(string(escapes)),
		Upgrading: c.Upgrading(),
		Log:       nonEmptyLines(log),
	}, nil
}

func nonEmptyLines(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == '\n' })
}

// labRequest is one call from the page.
type labRequest struct {
	Op       string `json:"op"`
	Node     string `json:"node"`
	Seconds  int64  `json:"seconds"`
	Code     int    `json:"code"`
	Nodes    int    `json:"nodes"`
	Clusters int    `json:"clusters"`
}

// labCensus counts what the first boots of many clusters gave.
type labCensus struct {
	Clusters int `json:"clusters"`
	Mosaic   int `json:"mosaic"`
	Xm       int `json:"xm"`
}

func labHandle(r labRequest) (any, error) {
	if r.Op == "census" {
		logOutput = io.Discard
		return census(r.Nodes, r.Clusters)
	}
	var log bytes.Buffer
	logOutput = &log
	n := labNodes[r.Node]
	if n == nil {
		n = &labNode{dir: "/nodes/" + r.Node, now: time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC), boot: 1}
		labNodes[r.Node] = n
	}
	if err := n.do(r); err != nil {
		return nil, err
	}
	return n.state(log.String())
}

// do changes the node the way the page asked.
func (n *labNode) do(r labRequest) error {
	flag := filepath.Join(n.dir, UpgradingFlag)
	switch r.Op {
	case "state":
		return nil
	case "start":
		_, err := n.wrapper().choose()
		return err
	case "exit":
		return n.exit(r.Code, time.Duration(r.Seconds)*time.Second)
	case "wait":
		n.now = n.now.Add(time.Duration(r.Seconds) * time.Second)
		return nil
	case "reboot":
		n.boot++
		n.now = n.now.Add(time.Minute)
		return nil
	case "block":
		return os.WriteFile(flag, nil, 0o644)
	case "unblock":
		return os.Remove(flag)
	}
	return fmt.Errorf("unknown operation %q", r.Op)
}

// exit ends the node's kube-apiserver with code after it ran for a while,
// and starts it again, as kubelet would.
func (n *labNode) exit(code int, ran time.Duration) error {
	w := n.wrapper()
	allele, err := w.choose()
	if err != nil {
		return err
	}
	n.now = n.now.Add(ran)
	w.exited(allele, code, ran, false)
	_, err = w.choose()
	return err
}

// census boots clusters of nodes for the first time and counts those whose
// nodes express both alleles.
func census(nodes, clusters int) (labCensus, error) {
	out := labCensus{Clusters: clusters}
	cell := newWrapper(Mosaic).cell
	cell.Dir = "/census"
	for range clusters {
		xm := 0
		for range nodes {
			if err := os.RemoveAll(cell.Dir); err != nil {
				return out, err
			}
			allele, _, err := cell.Expressed()
			if err != nil {
				return out, err
			}
			if allele == Xm {
				xm++
			}
		}
		out.Xm += xm
		if xm > 0 && xm < nodes {
			out.Mosaic++
		}
	}
	return out, nil
}

// main offers kyvernetriaMosaic(request) to the page: JSON in, a promise of
// JSON out.
func main() {
	js.Global().Set("kyvernetriaMosaic", js.FuncOf(func(_ js.Value, args []js.Value) any {
		request := args[0].String()
		return js.Global().Get("Promise").New(js.FuncOf(func(_ js.Value, settle []js.Value) any {
			go func() {
				answer, err := labAnswer(request)
				if err != nil {
					settle[1].Invoke(js.Global().Get("Error").New(err.Error()))
					return
				}
				settle[0].Invoke(answer)
			}()
			return nil
		}))
	}))
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New("kyvernetria-mosaic-ready"))
	select {}
}

func labAnswer(request string) (string, error) {
	var r labRequest
	if err := json.Unmarshal([]byte(request), &r); err != nil {
		return "", err
	}
	answer, err := labHandle(r)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(answer)
	return string(out), err
}

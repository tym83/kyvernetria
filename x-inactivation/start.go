//go:build !js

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
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	component := filepath.Base(os.Args[0])
	if component == "x-inactivation" {
		fmt.Fprintln(os.Stderr, "x-inactivation is installed under a component's name, e.g. /usr/local/bin/kube-apiserver")
		os.Exit(2)
	}
	os.Exit(run(component, os.Args[1:]))
}

func run(component string, args []string) int {
	w := newWrapper(component)
	allele, err := w.choose()
	if err != nil {
		logf(component, "refusing to start: %v", err)
		return 1
	}
	if component == Mosaic && allele == Xm {
		if args, err = withEmulation(args); err != nil {
			logf(component, "refusing to start %s: %v", Xm, err)
			return 1
		}
	}
	binary := filepath.Join(env("KYVERNETRIA_BIN_DIR", executableDir()), component+"."+allele)
	logf(component, "expressing %s (%s %s)", allele, binary, strings.Join(args, " "))
	return w.supervise(allele, binary, args)
}

// executableDir is where the wrapper itself lives. os.Args[0] is not enough:
// kubeadm starts components by bare name, resolved through PATH.
func executableDir() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Dir(exe)
	}
	return "/usr/local/bin"
}

// supervise runs the component, forwards signals to it, and restarts the
// container (by exiting) when the node's allele changes underneath it. It
// returns the component's exit code, or 128+signal if a signal killed it.
func (w *wrapper) supervise(allele, binary string, args []string) int {
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP, syscall.SIGQUIT)
	defer signal.Stop(signals)

	started := time.Now()
	cmd := exec.Command(binary, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		logf(w.component, "cannot start %s: %v", binary, err)
		w.exited(allele, 1, 0, false)
		return 1
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	tick := time.NewTicker(w.follow)
	defer tick.Stop()
	var kill <-chan time.Time
	stopping := false // we asked the component to stop: its exit is not a crash
	for {
		select {
		case sig := <-signals:
			stopping = true
			_ = cmd.Process.Signal(sig)
		case err := <-done:
			code := exitCode(err)
			w.exited(allele, code, time.Since(started), stopping)
			return code
		case <-kill:
			logf(w.component, "%s still running %s after SIGTERM; sending SIGKILL", binary, w.stopTimeout)
			_ = cmd.Process.Kill()
		case <-tick.C:
			if w.component != Mosaic || w.pinned || stopping {
				continue
			}
			now, err := w.cell.read()
			if err != nil {
				logf(w.component, "cannot read the node's allele while running (%v); keeping %s", err, allele)
				continue
			}
			if now != allele {
				logf(w.component, "the node switched to %s; stopping %s to follow it", now, allele)
				stopping = true
				_ = cmd.Process.Signal(syscall.SIGTERM)
				kill = time.After(w.stopTimeout)
			}
		}
	}
}

// exitCode converts the result of cmd.Wait into a shell-style exit code.
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if ws, ok := exit.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return 128 + int(ws.Signal())
		}
		return exit.ExitCode()
	}
	return 1
}

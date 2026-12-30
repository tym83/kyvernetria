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
	"encoding/json"
	"fmt"
	"strings"
	"testing/fstest"

	"k8s.io/kubernetes/pkg/kyvernetria/voices"
)

// voiceLab reads the collection the way kyvctl voices does.
type voiceLab struct{ all *voices.Collection }

func newVoiceLab() (*voiceLab, error) {
	all, err := voices.Embedded()
	if err != nil {
		return nil, fmt.Errorf("read the voices: %w", err)
	}
	return &voiceLab{all: all}, nil
}

type voiceView struct {
	voices.Voice
	Figures []voices.Stat `json:"figures"`
}

// voiceCheck is the collection's own verdict on a file.
type voiceCheck struct {
	Problems []string `json:"problems"`
	// Same is true when the file says exactly what the collection has.
	Same bool `json:"same"`
}

func (l *voiceLab) do(r request) (any, error) {
	switch r.Op {
	case "voice":
		v, ok := l.all.Get(r.ID)
		if !ok {
			return nil, fmt.Errorf("there is no voice %q", r.ID)
		}
		return voiceView{Voice: v, Figures: l.all.StatsOf(v)}, nil
	case "check-voice":
		return l.check(r.ID, r.Text), nil
	}
	return l.all.Voices, nil
}

// check puts one file into a collection with the real statistics and asks
// the package that guards docs/voices whether it may stay.
func (l *voiceLab) check(id, text string) voiceCheck {
	c, err := voices.Load(fstest.MapFS{id + ".yaml": {Data: []byte(text)}})
	if err != nil {
		return voiceCheck{Problems: []string{err.Error()}}
	}
	c.Stats = l.all.Stats
	out := voiceCheck{Problems: []string{}}
	if err := c.Validate(); err != nil {
		out.Problems = strings.Split(err.Error(), "\n")
	}
	original, ok := l.all.Get(id)
	got, found := c.Get(id)
	out.Same = ok && found && says(got) == says(original)
	return out
}

// says is a voice as text. An empty list and a missing one say the same.
func says(v voices.Voice) string {
	b, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	return string(b)
}

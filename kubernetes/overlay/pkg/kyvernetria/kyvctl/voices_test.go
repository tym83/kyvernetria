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
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"k8s.io/cli-runtime/pkg/genericiooptions"
	cmdutil "k8s.io/kubectl/pkg/cmd/util"

	"k8s.io/kubernetes/pkg/kyvernetria/voices"
)

func fixtures() (*voices.Collection, error) { return voices.Load(os.DirFS("../voices/testdata/good")) }

func noVoices() (*voices.Collection, error) { return &voices.Collection{}, nil }

func firstOf(int) int { return 0 }

// flat undoes the wrapping.
func flat(s string) string { return strings.Join(strings.Fields(s), " ") }

// runVoices runs kyvctl voices with args and returns what it printed and
// the error it would have exited with.
func runVoices(t *testing.T, load func() (*voices.Collection, error), args ...string) (string, string) {
	t.Helper()
	var out bytes.Buffer
	failure := ""
	cmdutil.BehaviorOnFatal(func(msg string, _ int) { failure = msg })
	defer cmdutil.DefaultBehaviorOnFatal()
	c := voicesCommand(genericiooptions.IOStreams{Out: &out, ErrOut: &out}, load, firstOf)
	c.SetArgs(args)
	c.SetOut(&out)
	c.SetErr(&out)
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	return out.String(), failure
}

func TestVoicesShowsOneWithSources(t *testing.T) {
	for _, args := range [][]string{nil, {"show", "ada-fixture"}, {"--theme", "safety"}} {
		out, failure := runVoices(t, fixtures, args...)
		if failure != "" {
			t.Fatalf("%v: %s", args, failure)
		}
		for _, want := range []string{
			"A fixture speaks\nAda Fixture (1901–c. 1980) · Testland, Test Region · 20th century\n",
			"“I am a fixture.”",
			"41.5%. Testland, 2023.",
			"Fixture, Ada, My Life as a Fixture, Test Press, 1950, 12. https://example.org/ada",
		} {
			if !strings.Contains(flat(out), flat(want)) {
				t.Errorf("%v: missing %q in:\n%s", args, want, out)
			}
		}
		for line := range strings.SplitSeq(out, "\n") {
			if columns(line) > textWidth && !strings.Contains(line, "https://") {
				t.Errorf("%v: line is wider than %d: %q", args, textWidth, line)
			}
		}
	}
	out, _ := runVoices(t, fixtures, "show", "bea-fixture")
	if !strings.Contains(out, "Disputed: Nobody agrees") {
		t.Errorf("a disputed voice isn't marked:\n%s", out)
	}
}

func TestStatStatesItsFigureOnce(t *testing.T) {
	for want, s := range map[string]voices.Stat{
		"About 260 000 women died. World, 2023.\n":       {Claim: "About 260 000 women died.", Value: "260000", Unit: "women"},
		"Women did 76.2 per cent of it. World, 2023.\n":  {Claim: "Women did 76.2 per cent of it.", Value: "76.2", Unit: "% of hours"},
		"Women's share: 30.5% of managers. World, 2023.": {Claim: "Women's share", Value: "30.5", Unit: "% of managers"},
		"Out of work: 708 million. World, 2023.":         {Claim: "Out of work", Value: "708", Unit: "million"},
	} {
		s.Country, s.Year = "World", "2023"
		var out bytes.Buffer
		if renderStat(&out, s); !strings.Contains(out.String(), want) {
			t.Errorf("got %q, want %q", out.String(), want)
		}
	}
}

func TestQuoteTranslation(t *testing.T) {
	var out bytes.Buffer
	renderVoice(&out, voices.Voice{Quote: "Sapere aude", QuoteTranslation: "Dare to know"})
	if !strings.Contains(out.String(), "  “Sapere aude”\n  In English: “Dare to know”\n") {
		t.Errorf("got:\n%s", out.String())
	}
}

func TestVoicesList(t *testing.T) {
	out, _ := runVoices(t, fixtures, "list")
	if !strings.Contains(out, "ada-fixture") || !strings.Contains(out, "bea-fixture") || !strings.Contains(out, "2 voices.") {
		t.Errorf("list:\n%s", out)
	}
	for _, args := range [][]string{{"--country", "Otherland"}, {"--theme", "pay_gap"}, {"--kind", "fragment"}} {
		out, failure := runVoices(t, fixtures, append([]string{"list"}, args...)...)
		if failure != "" || strings.Contains(out, "ada-fixture") || !strings.Contains(out, "bea-fixture") {
			t.Errorf("list %v: %s\n%s", args, failure, out)
		}
	}
}

func TestVoicesJSON(t *testing.T) {
	out, _ := runVoices(t, fixtures, "show", "ada-fixture", "-o", "json")
	var one struct {
		ID    string        `json:"id"`
		Stats []voices.Stat `json:"stats"`
	}
	if err := json.Unmarshal([]byte(out), &one); err != nil || one.ID != "ada-fixture" || len(one.Stats) != 1 || one.Stats[0].Value != "41.5" {
		t.Errorf("show -o json: %v %+v\n%s", err, one, out)
	}
	out, _ = runVoices(t, fixtures, "list", "--country", "Nowhere", "-o", "json")
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("an empty list in JSON is %q", out)
	}
}

func TestVoicesRefuses(t *testing.T) {
	for want, args := range map[string][]string{
		`there is no voice "nobody"`:                      {"show", "nobody"},
		"no voice matches country Nowhere, theme pay_gap": {"--country", "Nowhere", "--theme", "pay_gap"},
		`--kind can be story or fragment, not "limerick"`: {"list", "--kind", "limerick"},
		`--output can be json, not "yaml"`:                {"-o", "yaml"},
	} {
		if _, failure := runVoices(t, fixtures, args...); !strings.Contains(failure, want) {
			t.Errorf("%v: %q, want %q", args, failure, want)
		}
	}
	for _, args := range [][]string{nil, {"list"}, {"show", "ada-fixture"}} {
		if _, failure := runVoices(t, noVoices, args...); !strings.Contains(failure, "built without the voices collection") {
			t.Errorf("%v without a collection: %q", args, failure)
		}
	}
}

// Without --voices nothing is added, and the collection isn't even read.
func TestVoicesAreSilentUnlessAsked(t *testing.T) {
	var out bytes.Buffer
	v := &voicesFlag{pick: firstOf, load: func() (*voices.Collection, error) {
		t.Error("read the collection without being asked")
		return nil, nil
	}}
	v.render(&out, voices.ThemeSafety)
	if out.Len() != 0 {
		t.Errorf("printed %q", out.String())
	}
	streams := genericiooptions.IOStreams{Out: &out, ErrOut: &out}
	root := newCommand(streams, []string{"kyvctl"})
	with := map[string]bool{"housework": true, "ceiling": true, "paygap": true, "walkhome": true}
	for _, c := range root.Commands() {
		f := c.Flags().Lookup("voices")
		if (f != nil) != with[c.Name()] {
			t.Errorf("%s has --voices: %v", c.Name(), f != nil)
		}
		if f != nil && f.DefValue != "false" {
			t.Errorf("%s adds voices by default", c.Name())
		}
	}
}

func TestVoicesFlag(t *testing.T) {
	for name, c := range map[string]struct {
		load  func() (*voices.Collection, error)
		theme string
		want  []string
	}{
		"both":          {fixtures, voices.ThemeSafety, []string{"41.5%. Testland, 2023.", "Ada Fixture", "kyvctl voices show ada-fixture"}},
		"no statistic":  {fixtures, voices.ThemePayGap, []string{"Bea Fixture"}},
		"nobody on it":  {fixtures, voices.ThemeGlassCeiling, []string{"no voice on glass_ceiling yet"}},
		"no collection": {noVoices, voices.ThemeSafety, []string{"This kyvctl was built without the voices collection"}},
		"broken":        {func() (*voices.Collection, error) { return nil, errors.New("broken") }, voices.ThemeSafety, []string{"Broken."}},
	} {
		var out bytes.Buffer
		(&voicesFlag{on: true, load: c.load, pick: firstOf}).render(&out, c.theme)
		for _, want := range c.want {
			if !strings.Contains(flat(out.String()), want) {
				t.Errorf("%s: missing %q in:\n%s", name, want, out.String())
			}
		}
	}
}

func TestColumns(t *testing.T) {
	for s, want := range map[string]int{
		"plain": 5, "Šeru'a": 6, "Dừng chân": 9, "братъ": 5, "тѧ": 2,
		"चाय": 3, "বন্দী": 4, "有聚必有散": 10, "，": 2, "여자": 4, "": 0,
	} {
		if got := columns(s); got != want {
			t.Errorf("columns(%q) = %d, want %d", s, got, want)
		}
	}
}

// Every voice that ships can be shown, in both formats, within the width.
func TestEveryVoiceRenders(t *testing.T) {
	all, err := voices.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range all.Voices {
		out, failure := runVoices(t, voices.Embedded, "show", v.ID)
		if failure != "" {
			t.Errorf("%s: %s", v.ID, failure)
		}
		for _, want := range []string{v.Title, v.Person, v.Country, v.Text, v.Quote, v.QuoteTranslation, v.Sources[0].Title} {
			if !strings.Contains(flat(out), flat(strings.Trim(want, `"“”`))) {
				t.Errorf("%s: %q isn't shown", v.ID, want)
			}
		}
		for i, line := range strings.Split(out, "\n") {
			// The heading and a link are never broken.
			if i > 1 && columns(line) > textWidth && !strings.Contains(line, "https://") && !strings.Contains(line, "http://") {
				t.Errorf("%s: %d columns: %q", v.ID, columns(line), line)
			}
		}
		var back struct{ Quote string }
		if out, _ := runVoices(t, voices.Embedded, "show", v.ID, "-o", "json"); json.Unmarshal([]byte(out), &back) != nil || back.Quote != v.Quote {
			t.Errorf("%s: JSON doesn't keep the quote %q", v.ID, v.Quote)
		}
	}
}

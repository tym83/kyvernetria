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
package voices

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func mustLoad(t *testing.T, dir string) *Collection {
	t.Helper()
	c, err := Load(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// The collection that ships must follow the rules, every voice of it.
func TestEmbeddedCollectionIsValid(t *testing.T) {
	c, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Errorf("docs/voices breaks the collection's rules:\n%v", err)
	}
	for _, v := range c.Voices {
		if strings.Contains(v.Person, "Fixture") {
			t.Errorf("a test fixture is in the real collection: %s", v.ID)
		}
	}
	t.Logf("%d voices, %d statistics", len(c.Voices), len(c.Stats))
	if len(c.Voices) == 0 {
		return
	}
	// kyvctl's own commands ask for these with --voices.
	for _, theme := range []string{ThemeUnpaidWork, ThemeGlassCeiling, ThemePayGap, ThemeSafety} {
		if v, s := c.Companion(theme, func(int) int { return 0 }); v == nil || s == nil {
			t.Errorf("theme %s has voice %v and statistic %v; --voices needs both", theme, v != nil, s != nil)
		}
	}
}

func TestLoad(t *testing.T) {
	c := mustLoad(t, "testdata/good")
	if err := c.Validate(); err != nil {
		t.Errorf("the good fixtures are refused: %v", err)
	}
	if len(c.Voices) != 2 || len(c.Stats) != 1 {
		t.Fatalf("loaded %d voices, %d statistics", len(c.Voices), len(c.Stats))
	}
	ada, ok := c.Get("ada-fixture")
	if !ok || ada.Born != "1901" || ada.Died != "c. 1980" || ada.Sources[0].Locator != "12" {
		t.Errorf("scalars are not read as written: %+v", ada)
	}
	if s := c.StatsOf(ada); len(s) != 1 || s[0].Value != "41.5" {
		t.Errorf("statistics of ada: %+v", s)
	}
}

func TestLoadRefuses(t *testing.T) {
	for name, file := range map[string]*fstest.MapFile{
		"misspelt.yaml": {Data: []byte("id: misspelt\nknid: story\n")},
		"renamed.yaml":  {Data: []byte("id: another\n")},
		"stats.yaml":    {Data: []byte("- id: a\n- id: a\n")},
		"list.yaml":     {Data: []byte("id: list\nborn: [1, 2]\n")},
	} {
		if _, err := Load(fstest.MapFS{name: file}); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: err = %v, want one naming the file", name, err)
		}
	}
}

func TestValidateRefuses(t *testing.T) {
	err := mustLoad(t, "testdata/bad").Validate()
	if err == nil {
		t.Fatal("the bad fixtures pass")
	}
	for _, want := range []string{
		"voice hearsay: quote_license is missing",
		"voice hearsay: dispute_note is missing",
		"voice hearsay: themes is empty",
		`voice hearsay: tone is "cheerful"`,
		"voice hearsay: a story needs a primary source",
		`voice hearsay: refers to statistic "nowhere"`,
		`statistic no-year: year is ""`,
		"statistic no-place-no-link: country is missing",
		`statistic no-place-no-link: source.url is "a book"`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
}

func TestWellSourced(t *testing.T) {
	for name, c := range map[string]struct {
		sources []Source
		want    bool
	}{
		"none":              {nil, false},
		"one secondary":     {[]Source{{Title: "A", Author: "Someone", Publisher: "P"}}, false},
		"her own book":      {[]Source{{Title: "A", Author: "Fixture, Dee"}}, true},
		"a namesake's":      {[]Source{{Title: "A", Author: "Eff Fixture", Publisher: "P"}}, false},
		"marked primary":    {[]Source{{Title: "Interview", Author: "A Reporter", Primary: true}}, true},
		"two independent":   {[]Source{{Title: "A", Publisher: "P"}, {Title: "B", URL: "https://example.org/x"}}, true},
		"one publisher":     {[]Source{{Title: "A", URL: "https://www.example.org/1"}, {Title: "B", URL: "https://example.org/2"}}, false},
		"one author, twice": {[]Source{{Title: "A", Author: "X", Publisher: "P"}, {Title: "B", Author: "x", Publisher: "Q"}}, false},
		"unknown publisher": {[]Source{{Title: "A"}, {Title: "B", Publisher: "Q"}}, false},
	} {
		v := Voice{Person: "Dee Fixture", Sources: c.sources}
		if got := v.wellSourced(); got != c.want {
			t.Errorf("%s: well sourced = %v, want %v", name, got, c.want)
		}
	}
}

func TestMatchingAndCompanion(t *testing.T) {
	c := mustLoad(t, "testdata/good")
	for f, want := range map[Filter]int{
		{}:                                     2,
		{Country: "testland"}:                  1,
		{Theme: "pay-gap"}:                     1,
		{Kind: "story", Theme: "pay_gap"}:      0,
		{Kind: "fragment", Theme: "pay gap"}:   1,
		{Country: "Testland", Theme: "SAFETY"}: 1,
	} {
		if got := len(c.Matching(f)); got != want {
			t.Errorf("%+v matches %d, want %d", f, got, want)
		}
	}
	first := func(int) int { return 0 }
	if v, s := c.Companion(ThemeSafety, first); v == nil || v.ID != "ada-fixture" || s == nil || s.ID != "fixture-hours" {
		t.Errorf("companion for safety: %v %v", v, s)
	}
	if v, s := c.Companion(ThemePayGap, first); v == nil || s != nil {
		t.Errorf("companion for pay_gap: %v %v, want a voice and no statistic", v, s)
	}
	if v, s := c.Companion(ThemeGlassCeiling, first); v != nil || s != nil {
		t.Errorf("companion for a theme nobody speaks on: %v %v", v, s)
	}
}

func TestCompanionPrefersAFigureOnTheTheme(t *testing.T) {
	voice := func(id string, stats ...string) Voice {
		v := Voice{ID: id, Themes: []string{"pay_gap", "glass_ceiling"}}
		for _, s := range stats {
			v.Stats = append(v.Stats, StatRef{ID: s})
		}
		return v
	}
	c := &Collection{Voices: []Voice{voice("a", "pay", "loose"), voice("b", "other")}, Stats: map[string]Stat{
		"pay":      {ID: "pay", Themes: []string{"pay_gap"}},
		"managers": {ID: "managers", Themes: []string{"glass_ceiling"}},
		"loose":    {ID: "loose"},
		"other":    {ID: "other"},
	}}
	first := func(int) int { return 0 }
	for theme, want := range map[string]string{"pay_gap": "pay", "glass_ceiling": "managers"} {
		if _, s := c.Companion(theme, first); s == nil || s.ID != want {
			t.Errorf("%s: %+v, want %s", theme, s, want)
		}
	}
	// Nothing names the theme: a figure about something else is passed over.
	delete(c.Stats, "managers")
	if _, s := c.Companion("glass_ceiling", first); s == nil || s.ID != "loose" {
		t.Errorf("got %+v, want the figure the voice cites", s)
	}
}

func TestQuoteRules(t *testing.T) {
	voice := Voice{
		ID: "x", Kind: KindFragment, Person: "X", Country: "Y", Title: "Z", Text: "T", Tone: "joy",
		Themes: []string{"work"}, Sources: []Source{{Title: "S"}}, QuoteLicense: "public domain",
	}
	for want, change := range map[string]func(*Voice){
		"":                                      func(v *Voice) { v.Quote = strings.Repeat("word ", 25) },
		"quote has 26 words, want at most 25":   func(v *Voice) { v.Quote = strings.Repeat("word ", 26) },
		"quote_translation translates no quote": func(v *Voice) { v.QuoteTranslation = "word" },
		"quote_license is missing":              func(v *Voice) { v.Quote, v.QuoteLicense = "word", "" },
	} {
		v := voice
		change(&v)
		err := (&Collection{Voices: []Voice{v}}).Validate()
		if (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want %q", err, want)
		}
	}
}

func TestStatRefSpellings(t *testing.T) {
	c, err := Load(fstest.MapFS{"x.yaml": {Data: []byte("id: x\nstats:\n- one\n- id: two\n")}})
	if err != nil || len(c.Voices) != 1 || len(c.Voices[0].Stats) != 2 || c.Voices[0].Stats[0].ID != "one" || c.Voices[0].Stats[1].ID != "two" {
		t.Errorf("%+v, %v", c, err)
	}
	if _, err := Load(fstest.MapFS{"x.yaml": {Data: []byte("id: x\nstats:\n- {id: one, year: 2024}\n")}}); err == nil {
		t.Error("an unknown field in a reference is accepted")
	}
}

func TestMatchingCountry(t *testing.T) {
	c := &Collection{Voices: []Voice{
		{ID: "a", Country: "Mexico (New Spain)", Region: "Latin America and the Caribbean"},
		{ID: "b", Country: "Nigeria", Region: "Africa"},
		{ID: "c", Country: "Dunhuang (present-day China); a Sogdian", Region: "Central Asia"},
		{ID: "d", Country: "China", Region: "East Asia"},
	}}
	for country, want := range map[string]int{"mexico": 1, "New Spain": 1, "Mexico (New Spain)": 1, "Niger": 0, "nigeria": 1, "China": 2, "?": 0, "": 4} {
		if got := len(c.Matching(Filter{Country: country})); got != want {
			t.Errorf("%q matches %d voices, want %d", country, got, want)
		}
	}
	for region, want := range map[string]int{"africa": 1, "Asia": 2, "East Asia": 1, "latin america": 1, "Europe": 0} {
		if got := len(c.Matching(Filter{Region: region})); got != want {
			t.Errorf("region %q matches %d voices, want %d", region, got, want)
		}
	}
}

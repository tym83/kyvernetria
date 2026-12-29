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

// Package voices is the collection of women's voices kyvctl carries: short
// retold stories and fragments, each with its sources, and the statistics
// they stand next to. The data is docs/voices in the Kyvernetria
// repository; hack/apply.sh copies it into collection/, which is embedded.
//
// Nothing here is ever shown unless somebody asks: only kyvctl voices and
// the --voices flag read it, and no controller or event does.
package voices

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	"sigs.k8s.io/yaml"
)

//go:embed collection
var embedded embed.FS

// statsFile holds the statistics; every other YAML file is one voice.
const statsFile = "stats.yaml"

// Kinds of voices.
const (
	KindStory    = "story"
	KindFragment = "fragment"
)

// maxQuoteWords keeps quotes short enough to be fair use of a text under
// copyright; the rest is retold.
const maxQuoteWords = 25

// Themes that kyvctl's own commands ask for with --voices.
const (
	ThemeUnpaidWork   = "unpaid_work"
	ThemeGlassCeiling = "glass_ceiling"
	ThemePayGap       = "pay_gap"
	ThemeSafety       = "safety"
)

var tones = []string{"joy", "hardship", "mixed", "ordinary"}

// Scalar is a value YAML may spell as a string or a number: a year is 1979
// in one voice and "c. 973" in another.
type Scalar string

// UnmarshalJSON accepts a string, a number or null.
func (s *Scalar) UnmarshalJSON(b []byte) error {
	var text string
	if err := json.Unmarshal(b, &text); err == nil {
		*s = Scalar(text)
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(b, &number); err != nil {
		return fmt.Errorf("want a string or a number, got %s", b)
	}
	*s = Scalar(number.String())
	return nil
}

// Source says where a voice or a statistic comes from.
type Source struct {
	Title     string `json:"title"`
	Author    string `json:"author,omitempty"`
	Year      Scalar `json:"year,omitempty"`
	Publisher string `json:"publisher,omitempty"`
	URL       string `json:"url,omitempty"`
	// Locator is the page, chapter or minute.
	Locator Scalar `json:"locator,omitempty"`
	// Primary marks a source in which the person speaks for herself, or a
	// record made at the time. A source written by the person is primary
	// without the mark.
	Primary bool `json:"primary,omitempty"`
}

// StatRef points at a statistic by its ID.
type StatRef struct {
	ID string `json:"id"`
}

// UnmarshalJSON accepts the bare ID as well as {id: ...}.
func (r *StatRef) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, &r.ID); err == nil {
		return nil
	}
	type plain StatRef
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode((*plain)(r)); err != nil {
		return fmt.Errorf("want a statistic's ID or {id: ID}: %w", err)
	}
	return nil
}

// Voice is one woman's story, or a fragment of one.
type Voice struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Person   string `json:"person"`
	Born     Scalar `json:"born,omitempty"`
	Died     Scalar `json:"died,omitempty"`
	Country  string `json:"country"`
	Region   string `json:"region,omitempty"`
	Era      Scalar `json:"era,omitempty"`
	Language string `json:"language,omitempty"`
	Title    string `json:"title"`
	Text     string `json:"text"`
	Quote    string `json:"quote,omitempty"`
	// QuoteTranslation is the quote in English, if it isn't in English.
	QuoteTranslation string    `json:"quote_translation,omitempty"`
	QuoteLicense     string    `json:"quote_license,omitempty"`
	Themes           []string  `json:"themes"`
	Tone             string    `json:"tone"`
	Worldview        string    `json:"worldview,omitempty"`
	Disputed         bool      `json:"disputed,omitempty"`
	DisputeNote      string    `json:"dispute_note,omitempty"`
	Sources          []Source  `json:"sources"`
	Stats            []StatRef `json:"stats,omitempty"`
}

// Stat is a statistic with the year and the place it is true of.
type Stat struct {
	ID      string `json:"id"`
	Claim   string `json:"claim"`
	Value   Scalar `json:"value"`
	Unit    string `json:"unit,omitempty"`
	Year    Scalar `json:"year"`
	Country string `json:"country"`
	Source  Source `json:"source"`
	// Themes says which themes the figure is about. Without it, the
	// figure is taken to be about whatever the voices citing it are.
	Themes []string `json:"themes,omitempty"`
}

// Collection is every voice and statistic.
type Collection struct {
	Voices []Voice
	Stats  map[string]Stat
}

// Embedded returns the collection compiled into this binary. It is empty,
// not an error, in a build made without docs/voices.
func Embedded() (*Collection, error) {
	dir, err := fs.Sub(embedded, "collection")
	if err != nil {
		return nil, fmt.Errorf("open the collection: %w", err)
	}
	return Load(dir)
}

// Load reads a collection: stats.yaml and one voice per other YAML file in
// the top directory of fsys. Unknown fields are errors.
func Load(fsys fs.FS) (*Collection, error) {
	c := &Collection{Stats: map[string]Stat{}}
	files, err := fs.Glob(fsys, "*.yaml")
	if err != nil {
		return nil, fmt.Errorf("list the voices: %w", err)
	}
	for _, name := range files {
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("read a voice: %w", err)
		}
		if name == statsFile {
			var stats []Stat
			if err := yaml.UnmarshalStrict(raw, &stats); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			for _, s := range stats {
				if _, dup := c.Stats[s.ID]; dup {
					return nil, fmt.Errorf("%s: statistic %q appears twice", name, s.ID)
				}
				c.Stats[s.ID] = s
			}
			continue
		}
		var v Voice
		if err := yaml.UnmarshalStrict(raw, &v); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if want := strings.TrimSuffix(path.Base(name), ".yaml"); v.ID != want {
			return nil, fmt.Errorf("%s: id is %q, want %q, the name of the file", name, v.ID, want)
		}
		c.Voices = append(c.Voices, v)
	}
	sort.Slice(c.Voices, func(i, j int) bool { return c.Voices[i].ID < c.Voices[j].ID })
	return c, nil
}

// Validate checks the rules of the collection and returns everything that
// breaks them. The rules exist so that no voice can be made up: a story
// needs a primary source or two independent ones, and a statistic needs a
// year, a place and a link.
func (c *Collection) Validate() error {
	var errs []error
	for i := range c.Voices {
		v := &c.Voices[i]
		for _, problem := range c.voiceProblems(v) {
			errs = append(errs, fmt.Errorf("voice %s: %s", v.ID, problem))
		}
	}
	ids := make([]string, 0, len(c.Stats))
	for id := range c.Stats {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		for _, problem := range statProblems(c.Stats[id]) {
			errs = append(errs, fmt.Errorf("statistic %s: %s", id, problem))
		}
	}
	return errors.Join(errs...)
}

func (c *Collection) voiceProblems(v *Voice) []string {
	var out []string
	missing := func(name, value string) {
		if strings.TrimSpace(value) == "" {
			out = append(out, name+" is missing")
		}
	}
	missing("person", v.Person)
	missing("country", v.Country)
	missing("title", v.Title)
	missing("text", v.Text)
	if len(v.Themes) == 0 {
		out = append(out, "themes is empty")
	}
	if !slices.Contains(tones, v.Tone) {
		out = append(out, fmt.Sprintf("tone is %q, want one of %s", v.Tone, strings.Join(tones, ", ")))
	}
	if v.Quote != "" {
		missing("quote_license", v.QuoteLicense)
		if n := len(strings.Fields(v.Quote)); n > maxQuoteWords {
			out = append(out, fmt.Sprintf("quote has %d words, want at most %d", n, maxQuoteWords))
		}
	} else if v.QuoteTranslation != "" {
		out = append(out, "quote_translation translates no quote")
	}
	if v.Disputed {
		missing("dispute_note", v.DisputeNote)
	}
	out = append(out, v.sourceProblems()...)
	for _, ref := range v.Stats {
		if _, ok := c.Stats[ref.ID]; !ok {
			out = append(out, fmt.Sprintf("refers to statistic %q, which stats.yaml doesn't have", ref.ID))
		}
	}
	return out
}

func (v *Voice) sourceProblems() []string {
	var out []string
	for i, s := range v.Sources {
		if s.Title == "" {
			out = append(out, fmt.Sprintf("source %d has no title", i+1))
		}
		if s.URL != "" && !isLink(s.URL) {
			out = append(out, fmt.Sprintf("source %d: %q is not a link", i+1, s.URL))
		}
	}
	switch v.Kind {
	case KindStory:
		if !v.wellSourced() {
			out = append(out, "a story needs a primary source (written by her, or marked primary: true) or two independent sources")
		}
	case KindFragment:
		if len(v.Sources) == 0 {
			out = append(out, "a fragment needs a source")
		}
	default:
		out = append(out, fmt.Sprintf("kind is %q, want story or fragment", v.Kind))
	}
	return out
}

func (v *Voice) wellSourced() bool {
	for _, s := range v.Sources {
		if s.Primary || wrote(v.Person, s.Author) {
			return true
		}
	}
	for i := range v.Sources {
		for j := i + 1; j < len(v.Sources); j++ {
			if independent(v.Sources[i], v.Sources[j]) {
				return true
			}
		}
	}
	return false
}

var word = regexp.MustCompile(`[\p{L}\p{M}]+`)

// wrote reports whether the author field names the person: every word of
// her name is in it, so "Curie, Marie" matches "Marie Curie".
func wrote(person, author string) bool {
	have := word.FindAllString(strings.ToLower(author), -1)
	name := word.FindAllString(strings.ToLower(person), -1)
	for _, w := range name {
		if !slices.Contains(have, w) {
			return false
		}
	}
	return len(name) > 0
}

// independent reports whether two sources can vouch for each other: they
// must differ in author and in whoever published them. A source that names
// neither its publisher nor a link vouches for nothing.
func independent(a, b Source) bool {
	pa, pb := publisher(a), publisher(b)
	if pa == "" || pb == "" || pa == pb {
		return false
	}
	return a.Author == "" || b.Author == "" || !strings.EqualFold(a.Author, b.Author)
}

func publisher(s Source) string {
	if s.Publisher != "" {
		return strings.ToLower(strings.TrimSpace(s.Publisher))
	}
	if u, err := url.Parse(s.URL); err == nil {
		return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	}
	return ""
}

var yearPattern = regexp.MustCompile(`\d{4}`)

func statProblems(s Stat) []string {
	var out []string
	if s.ID == "" {
		out = append(out, "id is missing")
	}
	if s.Claim == "" {
		out = append(out, "claim is missing")
	}
	if s.Value == "" {
		out = append(out, "value is missing")
	}
	if !yearPattern.MatchString(string(s.Year)) {
		out = append(out, fmt.Sprintf("year is %q, want the year the figure is for", s.Year))
	}
	if s.Country == "" {
		out = append(out, "country is missing (use World for a global figure)")
	}
	if s.Source.Title == "" {
		out = append(out, "source.title is missing")
	}
	if !isLink(s.Source.URL) {
		out = append(out, fmt.Sprintf("source.url is %q, want a link", s.Source.URL))
	}
	return out
}

func isLink(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

// Filter narrows a collection; empty fields match everything.
type Filter struct{ Country, Region, Theme, Kind string }

// Matching returns the voices the filter lets through, sorted by ID.
func (c *Collection) Matching(f Filter) []Voice {
	var out []Voice
	for _, v := range c.Voices {
		if f.Kind != "" && !strings.EqualFold(v.Kind, f.Kind) ||
			f.Country != "" && !names(v.Country, f.Country) ||
			f.Region != "" && !names(v.Region, f.Region) ||
			f.Theme != "" && !v.about(f.Theme) {
			continue
		}
		out = append(out, v)
	}
	return out
}

// names reports whether phrase stands in text as whole words: China is in
// "Dunhuang (present-day China)", and Niger is not in "Nigeria".
func names(text, phrase string) bool {
	have, want := word.FindAllString(strings.ToLower(text), -1), word.FindAllString(strings.ToLower(phrase), -1)
	for i := 0; len(want) > 0 && i+len(want) <= len(have); i++ {
		if slices.Equal(have[i:i+len(want)], want) {
			return true
		}
	}
	return false
}

func (v *Voice) about(theme string) bool { return hasTheme(v.Themes, theme) }

func hasTheme(themes []string, theme string) bool {
	return slices.ContainsFunc(themes, func(t string) bool { return normalTheme(t) == normalTheme(theme) })
}

// normalTheme lets --theme "pay gap" and pay-gap find pay_gap.
func normalTheme(t string) string {
	return strings.NewReplacer("-", "_", " ", "_").Replace(strings.ToLower(strings.TrimSpace(t)))
}

// Get finds a voice by ID.
func (c *Collection) Get(id string) (Voice, bool) {
	for _, v := range c.Voices {
		if v.ID == id {
			return v, true
		}
	}
	return Voice{}, false
}

// StatsOf returns the statistics a voice refers to.
func (c *Collection) StatsOf(v Voice) []Stat {
	var out []Stat
	for _, ref := range v.Stats {
		if s, ok := c.Stats[ref.ID]; ok {
			out = append(out, s)
		}
	}
	return out
}

// Companion picks what goes next to a command about a theme: one voice on
// it and one statistic. pick(n) returns a number in [0, n). A statistic that
// names the theme comes first; without one, a figure that names no themes
// and that a voice on the theme cites will do, this voice's own before
// another's. The statistic is nil when there is neither.
func (c *Collection) Companion(theme string, pick func(int) int) (*Voice, *Stat) {
	about := c.Matching(Filter{Theme: theme})
	if len(about) == 0 {
		return nil, nil
	}
	v := about[pick(len(about))]
	var stats []Stat
	for _, s := range c.Stats {
		if hasTheme(s.Themes, theme) {
			stats = append(stats, s)
		}
	}
	sort.Slice(stats, func(i, j int) bool { return stats[i].ID < stats[j].ID })
	unnamed := func(v Voice) []Stat {
		return slices.DeleteFunc(c.StatsOf(v), func(s Stat) bool { return len(s.Themes) > 0 })
	}
	if len(stats) == 0 {
		stats = unnamed(v)
	}
	if len(stats) == 0 {
		for _, other := range about {
			stats = append(stats, unnamed(other)...)
		}
	}
	if len(stats) == 0 {
		return &v, nil
	}
	return &v, &stats[pick(len(stats))]
}

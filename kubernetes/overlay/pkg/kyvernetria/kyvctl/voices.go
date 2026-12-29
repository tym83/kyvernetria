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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"k8s.io/cli-runtime/pkg/genericiooptions"
	cmdutil "k8s.io/kubectl/pkg/cmd/util"

	"k8s.io/kubernetes/pkg/kyvernetria/voices"
)

// errNoVoices explains a build without docs/voices.
var errNoVoices = errors.New("this kyvctl was built without the voices collection (docs/voices), so there is nobody to hear yet")

// outputJSON is what -o takes.
const outputJSON = "json"

// textWidth is where the text of a voice is wrapped.
const textWidth = 78

// voicesOptions are the flags of kyvctl voices.
type voicesOptions struct {
	filter voices.Filter
	output string
}

func newVoicesCommand(streams genericiooptions.IOStreams) *cobra.Command {
	return voicesCommand(streams, voices.Embedded, rand.IntN)
}

// voicesCommand takes where the collection comes from and how a voice is
// picked, so tests can say both.
func voicesCommand(streams genericiooptions.IOStreams, load func() (*voices.Collection, error), pick func(int) int) *cobra.Command {
	o := &voicesOptions{}
	c := &cobra.Command{
		Use:   "voices",
		Short: "Hear a woman's voice: a true story or a fragment of one, with its sources",
		Long: "voices shows one voice, picked at random, from a collection of true stories and fragments\n" +
			"of women's lives in different countries, times and worldviews. Texts are short retellings;\n" +
			"quotes are verbatim. Every story rests on a primary source or two independent ones, and\n" +
			"what is disputed is marked as disputed. The collection is compiled in: no cluster and no\n" +
			"network is needed.\n\n" +
			"Voices are heard only when asked for: here, or with the --voices flag of housework,\n" +
			"ceiling, paygap and walkhome. No other command prints them, and they never appear in\n" +
			"the cluster's events.",
		Example: "  kyvctl voices\n  kyvctl voices --theme safety\n  kyvctl voices list --country Japan\n  kyvctl voices list --region Africa\n  kyvctl voices show ID\n  kyvctl voices show ID -o json",
		Args:    cobra.NoArgs,
		Run: func(*cobra.Command, []string) {
			cmdutil.CheckErr(func() error {
				all, err := o.load(load)
				if err != nil {
					return err
				}
				found := all.Matching(o.filter)
				if len(found) == 0 {
					return noMatch(o.filter)
				}
				return o.renderOne(streams.Out, all, found[pick(len(found))])
			}())
		},
	}
	list := &cobra.Command{
		Use:     "list",
		Short:   "List the voices, narrowed by country, region, theme or kind",
		Example: "  kyvctl voices list\n  kyvctl voices list --theme unpaid_work --kind story",
		Args:    cobra.NoArgs,
		Run: func(*cobra.Command, []string) {
			cmdutil.CheckErr(func() error {
				all, err := o.load(load)
				if err != nil {
					return err
				}
				return o.renderList(streams.Out, all.Matching(o.filter))
			}())
		},
	}
	for _, cmd := range []*cobra.Command{c, list} {
		cmd.Flags().StringVar(&o.filter.Country, "country", "", "only voices from this country, by its name then or now")
		cmd.Flags().StringVar(&o.filter.Region, "region", "", "only voices from this region, for example \"East Asia\" or Africa")
		cmd.Flags().StringVar(&o.filter.Theme, "theme", "", "only voices on this theme, for example unpaid_work")
		cmd.Flags().StringVar(&o.filter.Kind, "kind", "", "only this kind: story or fragment")
	}
	c.PersistentFlags().StringVarP(&o.output, "output", "o", "", "output format: json, or text when empty")
	c.AddCommand(list, &cobra.Command{
		Use:     "show ID",
		Short:   "Show one voice with all of its sources",
		Example: "  kyvctl voices show ID",
		Args:    cobra.ExactArgs(1),
		Run: func(_ *cobra.Command, args []string) {
			cmdutil.CheckErr(func() error {
				all, err := o.load(load)
				if err != nil {
					return err
				}
				v, ok := all.Get(args[0])
				if !ok {
					return fmt.Errorf("there is no voice %q; kyvctl voices list shows them all", args[0])
				}
				return o.renderOne(streams.Out, all, v)
			}())
		},
	})
	return c
}

func (o *voicesOptions) load(load func() (*voices.Collection, error)) (*voices.Collection, error) {
	if o.output != "" && o.output != outputJSON {
		return nil, fmt.Errorf("--output can be json, not %q", o.output)
	}
	if k := strings.ToLower(o.filter.Kind); k != "" && k != voices.KindStory && k != voices.KindFragment {
		return nil, fmt.Errorf("--kind can be story or fragment, not %q", o.filter.Kind)
	}
	all, err := load()
	if err != nil {
		return nil, err
	}
	if len(all.Voices) == 0 {
		return nil, errNoVoices
	}
	return all, nil
}

func noMatch(f voices.Filter) error {
	var by []string
	for _, p := range [][2]string{{"country", f.Country}, {"region", f.Region}, {"theme", f.Theme}, {"kind", f.Kind}} {
		if p[1] != "" {
			by = append(by, p[0]+" "+p[1])
		}
	}
	return fmt.Errorf("no voice matches %s; kyvctl voices list shows them all", strings.Join(by, ", "))
}

// voiceJSON is a voice with its statistics spelled out instead of
// referred to.
type voiceJSON struct {
	voices.Voice
	Stats []voices.Stat `json:"stats,omitempty"`
}

func writeJSON(out io.Writer, v any) error {
	e := json.NewEncoder(out)
	e.SetIndent("", "  ")
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return fmt.Errorf("can't write JSON: %w", err)
	}
	return nil
}

func (o *voicesOptions) renderList(out io.Writer, found []voices.Voice) error {
	if o.output == outputJSON {
		if found == nil {
			found = []voices.Voice{}
		}
		return writeJSON(out, found)
	}
	if len(found) == 0 {
		return noMatch(o.filter)
	}
	table(out, 0, func(w io.Writer) {
		fmt.Fprintln(w, "ID\tKIND\tPERSON\tCOUNTRY\tERA\tTHEMES")
		for _, v := range found {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", v.ID, v.Kind, v.Person, v.Country, orDefault(string(v.Era), "-"), strings.Join(v.Themes, ","))
		}
	})
	fmt.Fprintf(out, "\n%s. Hear one: kyvctl voices show ID\n", plural(len(found), "voice"))
	return nil
}

func (o *voicesOptions) renderOne(out io.Writer, all *voices.Collection, v voices.Voice) error {
	if o.output == outputJSON {
		return writeJSON(out, voiceJSON{Voice: v, Stats: all.StatsOf(v)})
	}
	renderVoice(out, v)
	for _, s := range all.StatsOf(v) {
		fmt.Fprintln(out)
		renderStat(out, s)
	}
	fmt.Fprintln(out, "\nSources:")
	for _, s := range v.Sources {
		fmt.Fprintln(out, wrap("  - "+citation(s), "    "))
	}
	fmt.Fprintf(out, "\n%s\n", v.ID)
	return nil
}

func renderVoice(out io.Writer, v voices.Voice) {
	fmt.Fprintln(out, v.Title)
	who := []string{v.Person}
	if life := lifespan(v); life != "" {
		who[0] += " (" + life + ")"
	}
	place := v.Country
	if v.Region != "" {
		place += ", " + v.Region
	}
	who = append(who, place)
	if v.Era != "" {
		who = append(who, string(v.Era))
	}
	fmt.Fprintf(out, "%s\n\n", strings.Join(who, " · "))
	for i, p := range paragraphs(v.Text) {
		if i > 0 {
			fmt.Fprintln(out)
		}
		fmt.Fprintln(out, wrap(p, ""))
	}
	if v.Quote != "" {
		fmt.Fprintf(out, "\n%s\n", wrap("  “"+strings.Trim(strings.TrimSpace(v.Quote), `"“”`)+"”", "  "))
		if v.QuoteTranslation != "" {
			fmt.Fprintln(out, wrap("  In English: “"+strings.Trim(strings.TrimSpace(v.QuoteTranslation), `"“”`)+"”", "  "))
		}
	}
	if v.Disputed {
		fmt.Fprintf(out, "\n%s\n", wrap("Disputed: "+v.DisputeNote, ""))
	}
}

func renderStat(out io.Writer, s voices.Stat) {
	line := strings.TrimSuffix(s.Claim, ".")
	// Most claims state their figure themselves, with spaces in 260 000.
	if digits := strings.NewReplacer(" ", "", ",", ""); !strings.Contains(digits.Replace(line), digits.Replace(string(s.Value))) {
		line += ": " + string(s.Value)
		if !strings.HasPrefix(s.Unit, "%") {
			line += " "
		}
		line += s.Unit
	}
	fmt.Fprintln(out, wrap(fmt.Sprintf("%s. %s, %s.", strings.TrimSpace(line), s.Country, s.Year), ""))
	fmt.Fprintln(out, wrap("  "+citation(s.Source), "  "))
}

// lifespan is "1901–1980", "born 1901" or "died 1980".
func lifespan(v voices.Voice) string {
	switch {
	case v.Born != "" && v.Died != "":
		return string(v.Born) + "–" + string(v.Died)
	case v.Born != "":
		return "born " + string(v.Born)
	case v.Died != "":
		return "died " + string(v.Died)
	}
	return ""
}

func citation(s voices.Source) string {
	var parts []string
	for _, p := range []string{s.Author, s.Title, s.Publisher, string(s.Year), string(s.Locator)} {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	text := strings.Join(parts, ", ")
	if s.URL != "" {
		text += ". " + s.URL
	}
	return text
}

// paragraphs splits a text on blank lines.
func paragraphs(text string) []string {
	var out []string
	for p := range strings.SplitSeq(strings.TrimSpace(text), "\n\n") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// columns is how wide a terminal draws s: a combining mark takes no column
// of its own, and Chinese, Japanese and Korean characters take two.
func columns(s string) int {
	n := 0
	for _, r := range s {
		switch {
		case unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf):
		case unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul),
			r >= 0x3000 && r <= 0x303f, r >= 0xff01 && r <= 0xff60: // their punctuation
			n += 2
		default:
			n++
		}
	}
	return n
}

// wrap breaks a paragraph at textWidth, keeping its own indent on the
// first line and starting the next ones with indent. A word longer than a
// line, such as a link, stays whole.
func wrap(p, indent string) string {
	first := p[:len(p)-len(strings.TrimLeft(p, " "))]
	var b strings.Builder
	line := first
	empty := true
	for w := range strings.FieldsSeq(p) {
		if !empty && columns(line)+1+columns(w) > textWidth {
			b.WriteString(line + "\n")
			line, empty = indent, true
		}
		if !empty {
			line += " "
		}
		line += w
		empty = false
	}
	b.WriteString(line)
	return b.String()
}

// voicesFlag is the --voices flag of the commands about women's
// experience: off unless given.
type voicesFlag struct {
	on   bool
	load func() (*voices.Collection, error)
	pick func(int) int
}

func addVoicesFlag(c *cobra.Command) *voicesFlag {
	v := &voicesFlag{load: voices.Embedded, pick: rand.IntN}
	c.Flags().BoolVar(&v.on, "voices", false, "after the result, add a statistic on the theme and a woman's voice")
	return v
}

// render adds the statistic and the voice, if they were asked for. Having
// none is said, not treated as a failure: the command itself has worked.
func (v *voicesFlag) render(out io.Writer, theme string) {
	if !v.on {
		return
	}
	fmt.Fprintf(out, "\n%s\n\n", strings.Repeat("-", 8))
	all, err := v.load()
	if err == nil && len(all.Voices) == 0 {
		err = errNoVoices
	}
	if err != nil {
		fmt.Fprintf(out, "%s.\n", capitalize(err.Error()))
		return
	}
	voice, stat := all.Companion(theme, v.pick)
	if voice == nil {
		fmt.Fprintf(out, "The collection has no voice on %s yet.\n", theme)
		return
	}
	if stat != nil {
		renderStat(out, *stat)
		fmt.Fprintln(out)
	}
	renderVoice(out, *voice)
	fmt.Fprintf(out, "\nSources: kyvctl voices show %s\n", voice.ID)
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	return strings.ToUpper(string(r)) + s[n:]
}

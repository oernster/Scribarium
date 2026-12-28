package sources

import (
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/sources"

	"scribarium/internal/domain/collection"
	"scribarium/internal/domain/makers"
	"scribarium/internal/domain/matter"
	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/domain/moments"
	"scribarium/internal/domain/science"
	"scribarium/internal/infrastructure/packed"
)

const wikiAt = "https://en.wikipedia.org/w/index.php?oldid=7"

var (
	wiki   = cited.Source{Name: cited.FromWiki + "Pen", Address: wikiAt, Licence: "CC BY-SA 4.0", Revision: 7}
	patent = cited.Source{Name: "United States patent 392,046", Address: "https://patents.google.com/patent/US392046A/en", Licence: "Public domain"}
	shot   = cited.Picture{File: "A|b.jpg", Address: "https://commons.wikimedia.org/wiki/File:A", Maker: "Somebody", Licence: "CC0", LicenceAddress: "https://creativecommons.org/publicdomain/zero/1.0/"}
)

// built is a small app with one of each. Every place a sentence may stand has one, by its
// number; every tells how many.
func built() (all packed.All, every int) {
	next := func() cited.Words {
		every++
		return cited.Words{Sentences: []string{strconv.Itoa(every) + "."}, From: wiki}
	}
	some := func() []cited.Words { return []cited.Words{next()} }
	one := func() *cited.Words { w := next(); return &w }
	ofObject := one()
	ofObject.From = patent
	free := shot
	free.Licence, free.LicenceAddress = "Public domain", ""
	loud := []makers.Maker{{ID: "loud", Name: "Loud", Record: &cited.Source{Name: "Wikidata: Q1", Address: "https://www.wikidata.org/", Licence: "CC0 1.0"}, Words: some(), Disputed: some(), Portrait: &makers.Portrait{Picture: free}, Picture: &shot}, {ID: "nobody", Name: "Nobody"}}
	return packed.All{
		Collection: collection.New(nil, []collection.Kind{{ID: "quill", Words: some()}}, []collection.Object{{ID: "pen", Name: "A pen", Words: ofObject, Picture: &shot}, {ID: "bare", Name: "A nib"}}),
		Mechanisms: mechanisms.New([]mechanisms.Mechanism{{ID: "slit", Explains: some(), History: some(), Disputed: some(), Forms: some(),
			Parts: []mechanisms.Named{{Words: next()}}, Steps: []mechanisms.Step{{Words: next()}}, Drawn: []cited.Source{patent}}}, nil),
		Moments:  moments.New([]moments.Moment{{ID: "first", Label: "The first", Shows: "its drawing", Picture: &shot, Words: some(), Other: &moments.Dated{Words: next()}}}),
		Makers:   makers.New(loud),
		Lookup:   makers.NewLookup(loud),
		Inks:     matter.NewInks([]matter.Ink{{ID: "gall", Title: "Gall", Words: some(), Light: some(), Water: some(), Time: some(), Photograph: matter.Photograph{Picture: &shot}}}),
		Surfaces: matter.NewSurfaces([]matter.Surface{{ID: "clay", Title: "Clay", Words: some(), Wrote: []matter.Writer{{Words: one()}, {Kind: "quill"}}, Photograph: matter.Photograph{Picture: &shot}}}),
		Science: science.New([]science.Principle{{ID: "rise", Words: some(), Formula: &science.Formula{From: cited.Source{Name: cited.FromWiki + "Jurin's law", Address: wikiAt}}}, {ID: "plain"}},
			[]science.Value{{ID: "water", From: cited.Source{Name: "IAPWS", Address: "https://iapws.org/", Licence: "Attribution to the IAPWS"}}}),
	}, every
}

// FR-011: every sentence built in is one that is checked, wherever it stands.
func TestEverythingBuiltInIsChecked(t *testing.T) {
	t.Parallel()
	all, every := built()
	articles, pages := Passages(all)
	if n := sources.Sentences(articles); n != every-1 || len(pages) != 1 {
		t.Errorf("%d sentences of articles and %d of pages, of %d", n, len(pages), every)
	}
	for who, p := range articles {
		if p.Article != "Pen" || p.Revision != 7 {
			t.Errorf("%s is held to %v", who, p)
		}
	}
}

// FR-004: every photograph is made; the credits name each with its maker and licence, then every
// article, page, patent and measurement once.
func TestTheCreditsNameEverySource(t *testing.T) {
	t.Parallel()
	all, _ := built()
	var keys []string
	for _, s := range Shots(all) {
		keys = append(keys, s.Key)
	}
	if got := strings.Join(keys, " "); got != "pen ink-gall surface-clay portrait-loud thing-loud moment-first" {
		t.Errorf("the photographs are %s", got)
	}
	text := Credits(all)
	for _, want := range []string{
		`| A pen | [A\|b.jpg](https://commons.wikimedia.org/wiki/File:A) | Somebody | [CC0](https://creativecommons.org/publicdomain/zero/1.0/) |`,
		"| Loud |", "| Somebody | Public domain |", "| The first: its drawing |", "- [Pen](" + wikiAt + ")\n", "- [Jurin's law](", "| [IAPWS](https://iapws.org/) | Attribution to the IAPWS |", "| [Wikidata: Q1](https://www.wikidata.org/) |",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the credits lack %q", want)
		}
	}
	if strings.Contains(text, "| A nib") || strings.Contains(text, "| Nobody") || strings.Count(text, "patent 392,046") != 1 {
		t.Error("a source is named twice or something with no photograph is listed")
	}
}

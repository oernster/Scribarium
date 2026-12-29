package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	. "scribarium/internal/application"
	"scribarium/internal/domain/matter"
)

// matterFound counts what Find has of a subject and looks at each: it opens its own page.
func matterFound(t *testing.T, d desk, s Subject, want int) {
	t.Helper()
	n := 0
	for i, e := range d.Things() {
		if e.Page.Subject != s {
			continue
		}
		n++
		d.Look(i)
		same(t, "where "+e.Name+" leads", d.Head().Title, e.Name)
	}
	same(t, "what is found of "+s.String(), n, want)
}

// matterWritten draws a line in the notebook of what is showing, which is kept under a key.
func matterWritten(t *testing.T, d desk, key string) {
	t.Helper()
	n := d.Write()
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	n.Saved(n.Saving()())
	d.Wrote()
	kept, err := d.books.Read(key)
	same(t, "written under "+key, err == nil && kept.Written() == 1, true)
}

// matterListed checks a list: each thing is in one group, in its order, with its photograph or without.
func matterListed(t *testing.T, l MatterList, names []string, pictured int) {
	t.Helper()
	const groups = 4
	same(t, "groups", len(l.Groups), groups)
	seen, held := map[int]bool{}, 0
	for _, g := range l.Groups {
		same(t, "a name", g.Name != "" && len(g.Cards) > 0, true)
		for _, c := range g.Cards {
			same(t, "it is there once", seen[c.At], false)
			seen[c.At] = true
			same(t, "the name of "+c.Name, c.Name, names[c.At])
			if c.Key != "" {
				held++
			} else {
				same(t, "what a photograph of "+c.Name+" shows", c.Shows, "")
			}
		}
	}
	same(t, "all of them", len(seen), len(names))
	same(t, "how many have a photograph", held, pictured)
}

// FR-055, FR-062: at least twenty inks, each in one of four groups, with a licensed photograph or
// the words that none is held.
func TestTheInksListed(t *testing.T) {
	t.Parallel()
	const least = 20
	d := opened()
	d.Show(Inks)
	var names []string
	pictured := 0
	for _, i := range d.Inks.All() {
		names = append(names, i.Title)
		if i.Picture != nil {
			pictured++
			same(t, "a licence for "+i.ID, i.Picture.Licence != "", true)
		}
	}
	same(t, "enough inks", len(names) >= least, true)
	matterListed(t, d.TheInks(), names, pictured)
	d.SeeInk("ballpoint")
	d.First()
	same(t, "the group last looked at", d.TheInks().Groups[d.TheInks().Chosen].Name, matter.Modern.String())
}

// inkStands are the words of one line of how an ink stands.
func inkStands(p InkPage, name string) (told []OneTold) {
	i := slices.IndexFunc(p.Stands[:], func(s Stand) bool { return s.Name == name })
	return p.Stands[i].Told
}

// FR-056: iron gall ink has its words, its photograph, light, water and time on three lines and
// each value with what it was measured at; one with no temperature in its source says so.
func TestOneInk(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeInk("iron-gall")
	p := d.TheInk()
	same(t, "its photograph", p.Key+": "+p.Caption, "iron-gall: A leaf of music in Évora, Portugal")
	for _, name := range []string{"Light", "Water", "Time"} {
		same(t, name+" is told of", len(inkStands(p, name)), 1)
	}
	same(t, "its values", fmt.Sprint(p.Measured), fmt.Sprint([]MeasuredRow{
		{Name: "A pipette of 80 ml runs empty in", Value: "100 s", Under: "water: 99 s; 1940; temperature not known"},
		{Name: "Folding strength inked rag paper kept", Value: "50%", Under: "without ink: 72%; after 72 hours at 100 °C; 1935"},
	}))
	same(t, "its credit", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0. Words and figures: National Bureau of Standards, republished courtesy of NIST. Photograph: Ceinturion, public domain.")
	for _, v := range d.Science.Values.All() {
		if v.Warm {
			continue
		}
		for _, i := range d.Inks.All() {
			if slices.Contains(i.Measured, v.ID) {
				d.SeeInk(i.ID)
				same(t, "no temperature for "+v.ID, strings.Contains(fmt.Sprint(d.TheInk().Measured), "temperature not known"), true)
			}
		}
	}
}

// FR-056: the instruments, the surfaces and the principles joined to every ink are on its page and
// each of them opens.
func TestAnInkLeadsOn(t *testing.T) {
	t.Parallel()
	d := opened()
	for at, i := range d.Inks.All() {
		d.SeeInkAt(at)
		same(t, "the title", d.Head().Title, i.Title)
		also := d.TheInk().Also
		same(t, "the ways on from "+i.ID, len(also), len(d.Collection.Using(i.ID))+len(i.Surfaces)+len(d.Science.Behind(i.ID)))
		for j, name := range also {
			d.SeeInk(i.ID)
			d.FollowInk(j)
			same(t, name+" opens", d.Page().Subject == Inks, false)
		}
	}
}

// FR-058: Prussian blue is called very fast to light by one source and said to fade by another;
// each stands beside its own words. So it is for every ink the data mark.
func TestSourcesThatDifferAboutAnInk(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeInk("prussian-blue")
	light := inkStands(d.TheInk(), "Light")
	same(t, "the first", strings.Contains(light[0].Words, "very fast to light") && strings.HasPrefix(light[0].From, "National Bureau"), true)
	same(t, "the second", strings.Contains(light[1].Words, "fades upon exposure to light") && strings.HasPrefix(light[1].From, "Wikipedia"), true)
	for _, i := range d.Inks.All() {
		if !i.Differ {
			continue
		}
		d.SeeInk(i.ID)
		p := d.TheInk()
		same(t, "two sources for "+i.ID, slices.ContainsFunc(p.Stands[:], func(s Stand) bool { return len(s.Told) > 1 && s.Told[0].From != s.Told[1].From }), true)
	}
}

// FR-056: a page with little room keeps the first sentence of every source before any second one;
// each telling is whole sentences of the data in their order.
func TestTheWordsOfAnInk(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, i := range d.Inks.All() {
		d.SeeInk(i.ID)
		all, told := 0, d.TheInk().Tellings
		for _, w := range i.Words {
			all += len(w.Sentences)
			same(t, "a sentence of "+w.From.Name, strings.Contains(told[len(i.Words)-1], w.Sentences[0]), true)
		}
		same(t, "the tellings of "+i.ID, len(told), all)
	}
}

// FR-006, FR-009, FR-014, FR-016: the arrows go round the inks; one is a thing to write notes on;
// all are found; one that is no longer built in opens the list.
func TestWhatTheInksTell(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Inks)
	same(t, "the list has a notebook", d.Write() != nil, false)
	same(t, "the list has an article", d.Article(), "")
	d.Move(1)
	same(t, "the list has nothing to step to", d.Page().Inks.Ink, "")
	d.SeeInkAt(0)
	d.Move(-1)
	all := d.Inks.All()
	last := all[len(all)-1]
	same(t, "the one before the first", d.Page().Inks.Ink, last.ID)
	same(t, "its article", d.Article(), last.Article)
	matterWritten(t, d, "ink/"+last.ID)
	for _, at := range []InksAt{{View: -1}, {View: 9}, {View: OneInk, Ink: "none"}} {
		d := opened(Page{Subject: Inks, Inks: at})
		d.Return(0)
		same(t, "one not built in", d.Page().Inks.View, AllInks)
	}
	matterFound(t, d, Inks, len(all))
}

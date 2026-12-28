package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"

	"scribarium/internal/domain/makers"
)

// NoSentence is said of a maker held by the facts alone (FR-112).
const NoSentence = "The app holds no sentence about this maker, only the facts below."

// mostNear is how many firms founded near then a page has at most.
const mostNear = 6

// NearMaker is a firm founded near then. Shorter is Under with less said; At is its place among all
// of them.
type NearMaker struct {
	Name, Under, Shorter string
	At                   int
}

// LookedPage is the page of a maker who is in the lookup alone (FR-110). Near are the firms
// founded near then with those before first; Before is how many of them those are.
type LookedPage struct {
	ID, Life, Role string
	Words          []string
	Facts          []atlas.Row
	NearBar        string
	Near           []NearMaker
	Before         int
	Also           []string
	Read           bool // there is an article to read
}

// Nearest is the page with no more than n of the firms: the ones founded furthest off go first.
func (p LookedPage) Nearest(n int) LookedPage {
	for len(p.Near) > max(n, 0) {
		if p.Before > len(p.Near)-p.Before {
			p.Near, p.Before = p.Near[1:], p.Before-1
		} else {
			p.Near = p.Near[:len(p.Near)-1]
		}
	}
	return p
}

// OnlyLooked says that the page of the maker showing is that of TheLooked and not of TheMaker.
func (d *Desk) OnlyLooked() bool { return d.onlyLooked() }

// TheLooked is that page.
func (d *Desk) TheLooked() LookedPage {
	m, craft := d.maker(), d.craft()
	page := LookedPage{ID: m.ID, Life: livedOf(m), Role: m.Role, Also: d.waysFromLooked(m).Names(), Read: m.Article != ""}
	page.Words, _ = toldOf(m)
	if len(page.Words) == 0 {
		page.Words = []string{NoSentence}
	}
	label := "Country"
	if len(m.Countries) > 1 {
		label = "Countries"
	}
	page.Facts = []atlas.Row{atlas.Plain(label, strings.Join(m.Countries, ", "))}
	for _, f := range []struct{ label, value string }{{"Seat", m.Seat}, {"Place", m.Place}, {"Founder", m.Founder}} {
		if f.value != "" {
			page.Facts = append(page.Facts, atlas.Plain(f.label, f.value))
		}
	}
	before, after := d.Lookup.Near(m, craft, mostNear)
	page.NearBar, page.Before = MakersOf(craft)+" founded near then", len(before)
	for i, o := range slices.Concat(before, after) {
		card := cardIn(o, "")
		page.Near = append(page.Near, NearMaker{o.Name, card.Under, card.Shorter, i})
	}
	return page
}

// waysFromLooked are the founder where the app has them, then the makers of the craft in every
// country and in each of the maker's own.
func (d *Desk) waysFromLooked(m *makers.Maker) (out atlas.Ways) {
	craft := d.craft()
	if f := d.Lookup.Named(m.Founder); f != nil {
		out = out.To(f.Name, f.Name, func() { d.openLooked(f.ID) })
	}
	to := func(name, country string) {
		name = fmt.Sprintf("%s: %d", name, len(d.Lookup.In(craft, country)))
		out = out.To(name, name, func() { d.LookUpIn(craft, country) })
	}
	to(MakersOf(craft), "")
	for _, c := range m.Countries {
		to(strings.Replace(inCountry(c), " i", "I", 1), c)
	}
	return out
}

// SeeFromLooked opens the page in place i of those the maker showing leads to; SeeNear that of a
// firm founded near then.
func (d *Desk) SeeFromLooked(i int) { d.waysFromLooked(d.maker())[i].See() }
func (d *Desk) SeeNear(i int) {
	before, after := d.Lookup.Near(d.maker(), d.craft(), mostNear)
	d.openLooked(slices.Concat(before, after)[i].ID)
}

// lookedCredit names the sources of the words and of the facts.
func lookedCredit(m *makers.Maker) string {
	switch {
	case len(m.Words) == 0:
		from, _, _ := strings.Cut(m.Record.Name, ":")
		return "Facts: " + from + ", " + m.Record.Licence + "."
	case m.Record == nil:
		return "Words, dates and facts: " + credits.Line(m.Words) + "."
	}
	return "Words: " + credits.Line(m.Words) + ". Dates and facts: Wikipedia; Wikidata, CC0 1.0."
}

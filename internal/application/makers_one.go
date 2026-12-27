package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"scribarium/internal/domain/makers"
)

// MostPictured is how many of the objects somebody made are shown by their photographs; the page
// leads to the rest by their names.
const MostPictured = 3

// MakerObject is an object on its maker's page.
type MakerObject struct {
	ID, Label string
	Held      bool // that there is a photograph of it
}

// MakerMoment is a moment somebody has a part in; Sort is what sort of event it is.
type MakerMoment struct{ ID, Date, Label, Sort string }

// MakerPatent is a patent with the day it was filed and the day it was granted.
type MakerPatent struct{ Number, Filed, Granted string }

// MakerPage is one person or one firm (FR-051, FR-054). Words are the sentences told of them, of
// which Must have to stand there: the first with those that dispute a claim (FR-053).
type MakerPage struct {
	ID, Life, Role string
	Firm           bool
	Held           bool   // that there is a portrait
	Unlike         string // said under one that is no likeness (FR-052)
	Words          []string
	Must           int
	Shows          string // over the picture of what they made; empty for none
	ShownBy        string // the line that credits that picture
	Objects        []MakerObject
	Moments        []MakerMoment
	Patents        []MakerPatent
	Also           []string // the names of the other pages it leads to
	Read           bool     // there is an article to read
}

// TheMaker is that page.
func (d *Desk) TheMaker() MakerPage {
	m := d.maker()
	page := MakerPage{ID: m.ID, Life: livedOf(m), Role: roleOf(m), Firm: m.Is == makers.Firm, Held: m.Portrait != nil, Also: d.waysFromMaker(m).Names(), Read: m.Article != ""}
	if m.Portrait != nil {
		page.Unlike = m.Portrait.Of
	}
	page.Words, page.Must = toldOf(m)
	if m.Picture != nil {
		page.Shows, page.ShownBy = m.Shows, credits.Shared(credits.Share{What: "photograph", From: credits.Maker(m.Picture.Maker), Licence: m.Picture.Licence})
	}
	made := d.Collection.By(m.ID)
	for _, o := range made[:min(MostPictured, len(made))] {
		page.Objects = append(page.Objects, MakerObject{ID: o.ID, Label: shortName(o, nameLetters) + ", " + or(o.Date, noDateKnown), Held: o.Picture != nil})
	}
	for _, at := range d.Moments.Of(m.ID) {
		page.Moments = append(page.Moments, MakerMoment{ID: at.ID, Date: at.Date, Label: at.Label, Sort: at.Sort})
	}
	for _, p := range m.Patents {
		page.Patents = append(page.Patents, MakerPatent{Number: p.Number, Filed: or(p.Filed, NotKnown), Granted: or(p.Granted, NotKnown)})
	}
	return page
}

// toldOf are the sentences told of somebody, each once: the first, those that dispute a claim,
// then the others.
func toldOf(m *makers.Maker) (words []string, must int) {
	add := func(some []string) {
		for _, s := range some {
			if !slices.Contains(words, s) {
				words = append(words, s)
			}
		}
	}
	if len(m.Words) > 0 {
		add(m.Words[0].Sentences[:1])
	}
	for _, w := range m.Disputed {
		add(w.Sentences)
	}
	must = len(words)
	for _, w := range m.Words {
		add(w.Sentences)
	}
	return words, must
}

// waysFromMaker are the kinds and the mechanisms joined to somebody, then the objects whose
// photographs have no room.
func (d *Desk) waysFromMaker(m *makers.Maker) atlas.Ways {
	out := d.toMechanisms(d.toKinds(nil, m.Kinds...), m.Mechanisms...)
	made := d.Collection.By(m.ID)
	for _, o := range made[min(MostPictured, len(made)):] {
		name := shortName(o, nameLetters)
		out = out.To(name, name+", "+madeAndHeld(o), func() { d.SeeObject(o.ID) })
	}
	return out
}

// SeeFromMaker opens the page in place i of those the maker showing leads to.
func (d *Desk) SeeFromMaker(i int) { d.waysFromMaker(d.maker())[i].See() }

// makerCredit names the sources of the words and whoever made the portrait (FR-003). The picture of
// what somebody made has its credit under it.
func (d *Desk) makerCredit() string {
	m := d.maker()
	parts := []string{"Words: " + credits.Line(append(append([]cited.Words{}, m.Words...), m.Disputed...)) + "."}
	if m.Portrait != nil {
		p := m.Portrait.Picture
		parts = append(parts, credits.Shared(credits.Share{What: "portrait", From: credits.Maker(p.Maker), Licence: p.Licence}))
	}
	if len(d.Collection.By(m.ID)) > 0 {
		parts = append(parts, "Objects: on their pages.")
	}
	return strings.Join(parts, " ")
}

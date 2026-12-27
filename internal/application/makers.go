package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"scribarium/internal/domain/makers"
)

// MakersView is a page of this subject. What is kept has its number, so a new one goes at the
// end.
type MakersView int

const (
	AllMakers MakersView = iota
	OneMaker
	makersViews
)

// MakersAt is where the reader is among the makers. Maker is the ID of the one last looked at.
type MakersAt struct {
	View  MakersView
	Maker string
}

// makersTopic is the desk as this subject uses it.
type makersTopic struct{ ofSubject }

func (t makersTopic) Basis() string { return sourced }

func (t makersTopic) one() bool { return t.page.Makers.View == OneMaker }

func (t makersTopic) Heading() string {
	if t.one() {
		return t.maker().Name
	}
	return Makers.String()
}

func (t makersTopic) Called() string { return t.Heading() }

func (t makersTopic) Credits() string {
	if t.one() {
		return t.makerCredit()
	}
	return "Names and dates: " + credits.Wikipedia + "; Wikidata, CC0 1.0. Portraits: on their pages."
}

func (t makersTopic) Reading() string {
	if t.one() {
		return t.maker().Article
	}
	return ""
}

func (t makersTopic) Mend(p *Page) {
	at := &p.Makers
	if at.View < 0 || at.View >= makersViews || at.View == OneMaker && t.Desk.Makers.One(at.Maker) == nil {
		at.View = AllMakers
	}
}

func (t makersTopic) Enter() { t.page.Makers.View = AllMakers }

// Lead goes to the list, which opens at the one that was showing.
func (t makersTopic) Lead() { t.Enter() }

// Step goes round all of them: the people in the order they lived, then the firms.
func (t makersTopic) Step(n int) {
	if at := &t.page.Makers; t.one() {
		at.Maker = t.Desk.Makers.Beside(at.Maker, n)
	}
}

// sorts are what a notebook says somebody is.
var sorts = map[makers.Sort]string{makers.Person: "Person", makers.Firm: "Firm", makers.Legend: "Legend"}

func (t makersTopic) Matter() (atlas.Thing, bool) {
	if !t.one() {
		return atlas.Thing{}, false
	}
	m := t.maker()
	return atlas.Thing{Key: "maker/" + m.ID, Name: m.Name, Sort: sorts[m.Is]}, true
}

// Entries are the makers by their names, a firm by those of its founders too (FR-014).
func (t makersTopic) Entries() (all []atlas.Findable[Page]) {
	const by = "founded by "
	of := t.Desk.Makers.All()
	for i := range of {
		m := &of[i]
		var also []string
		if _, founders, ok := strings.Cut(m.Role, by); ok {
			also = []string{founders}
		}
		all = append(all, atlas.Findable[Page]{
			Name: m.Name, Under: Makers.String() + ": " + livedOf(m), Also: also,
			Page: Page{Subject: Makers, Makers: MakersAt{View: OneMaker, Maker: m.ID}},
		})
	}
	return all
}

func (t makersTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	pictured, unlike := 0, 0
	all := t.Desk.Makers.All()
	for _, m := range all {
		of = append(append(of, m.Words...), m.Disputed...)
		if m.Portrait != nil {
			pictured++
			if m.Portrait.Of != "" {
				unlike++
			}
		}
	}
	return Makers.String(), append([]string{
		"What is told of a person or a firm are whole sentences of their sources, unchanged. Dates are as printed; where the page prints none in a plain form they are those of Wikidata, CC0 1.0. They were read on " + ReadOn + ".",
		"An object stands on a maker's page only where its record names them as its maker, in the maker's field or in the object's own title, with no doubt. A replica never does.",
		"Where a source denies a claim or gives it to somebody else, that sentence stands on the page too.",
		fmt.Sprintf("Portraits are held of %d of the %d people and none of a firm, from Wikimedia Commons; each is credited on its person's page. %d of them are no likeness and say so. No likeness is drawn of the others.", pictured, len(t.Desk.Makers.People()), unlike),
		"The days of a patent are those of the patent itself. A maker may have more of them than are held here.",
	}, credits.Sources(of)...)
}

// maker is the one showing.
func (d *Desk) maker() *makers.Maker { return d.Makers.One(d.page.Makers.Maker) }

// livedOf is when somebody lived or a firm was founded, as printed.
func livedOf(m *makers.Maker) string { return or(m.Life, "dates "+NotKnown) }

// roleOf is what somebody was; a legend says that it is one (FR-053).
func roleOf(m *makers.Maker) string {
	if m.Is == makers.Legend {
		return m.Role + ", named by a legend"
	}
	return m.Role
}

// MakerCard is a maker as the list has them. Unlike says what a portrait is that is no likeness
// (FR-052).
type MakerCard struct {
	ID, Name, Life, Role, Unlike string
	Held                         bool // that there is a portrait
}

// MakersPage is the people in the order they lived with the firms after them (FR-050). FirstFirm
// is the place of the first firm, Last that of the one last looked at; the first where that is
// nobody.
type MakersPage struct {
	Of              []MakerCard
	FirstFirm, Last int
}

// MakersBar heads the list.
const MakersBar = "People, in the order they lived; the firms follow"

// TheMakers is that page.
func (d *Desk) TheMakers() MakersPage {
	all := d.Makers.All()
	page := MakersPage{
		FirstFirm: slices.IndexFunc(all, func(m makers.Maker) bool { return m.Is == makers.Firm }),
		Last:      max(0, d.Makers.Place(d.page.Makers.Maker)),
	}
	for i := range all {
		m := &all[i]
		card := MakerCard{ID: m.ID, Name: m.Name, Life: livedOf(m), Role: roleOf(m), Held: m.Portrait != nil}
		if card.Held && m.Portrait.Of != "" {
			card.Unlike = "picture " + m.Portrait.Of
		}
		page.Of = append(page.Of, card)
	}
	return page
}

package application

import (
	"cmp"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/keyed"

	"scribarium/internal/domain/collection"
)

// Part is one of the headings the objects are chosen under. What is kept has its number, so a new
// one goes at the end.
type Part int

const (
	ByFamily Part = iota
	ByRegion
	ByCentury
	ByMuseum
	Parts // how many there are
)

// Choice is what is chosen under each heading: the IDs of families, the names of the others
// (FR-024).
type Choice [Parts]keyed.Names

const (
	// noFamily stands among the IDs of the families for objects in none.
	noFamily = "none"
)

// headings are what the objects are chosen by. A museum that is not known is no choice.
func (d *Desk) headings() atlas.Headings[collection.Object] {
	families := d.Collection.Families
	family := func(value string) string {
		if value == noFamily {
			return NoFamily
		}
		return families.One(value).Name
	}
	placed := func(value string) int {
		if value == noFamily {
			return len(families.All())
		}
		return families.Place(value)
	}
	return atlas.Headings[collection.Object]{
		ByFamily: {
			Value: func(o *collection.Object) string { return or(o.Family, noFamily) }, Called: family, Many: "families",
			Order: func(a, b atlas.Valued) int { return cmp.Compare(placed(a.Value), placed(b.Value)) },
		},
		ByRegion:  {Value: func(o *collection.Object) string { return o.Region }, Order: atlas.MostFirst, Many: "parts of the world"},
		ByCentury: {Value: (*collection.Object).Century, Called: centuryCalled, Within: inACentury, Many: "centuries"}, // the objects stand by date, so these come in their order
		ByMuseum:  {Value: func(o *collection.Object) string { return o.Museum }, Order: atlas.MostFirst, Many: "museums"},
	}
}

func centuryCalled(value string) string {
	if value == collection.Undated {
		return "Not known"
	}
	return value
}

// inACentury is one of the centuries within a sentence.
func inACentury(value string) string {
	switch value {
	case collection.Undated:
		return "date " + NotKnown
	case dates.BeforeOurEra:
		return value
	}
	return value + " century"
}

// mendedChoice is c without what no object has.
func (d *Desk) mendedChoice(c Choice) Choice {
	return Choice(d.headings().Mended(d.Collection.Objects.All(), c[:]))
}

// chosen are the objects of a choice, by date.
func (d *Desk) chosen(c Choice) []*collection.Object {
	by := d.headings()
	return d.Collection.Objects.Where(func(o *collection.Object) bool { return by.Fits(o, c[:]) })
}

// ChoosePage is what the objects are chosen by: Of are the choices under each heading, by its
// Part. All is the way to every museum. Found is how many objects fit; Show says so on the button
// to them.
type ChoosePage struct {
	Of    [][]atlas.Option
	All   string
	Found int
	Show  string
}

// TheChoices is that page.
func (d *Desk) TheChoices() ChoosePage {
	c := d.page.Collection.Choice
	page := ChoosePage{Of: d.headings().Options(d.Collection.Objects.All(), c[:]), Found: len(d.chosen(c))}
	page.All = "All " + atlas.Count(len(page.Of[ByMuseum]))
	switch page.Show = "Show the " + atlas.HowMany(page.Found, "object"); page.Found {
	case 0:
		page.Show = "No object fits"
	case 1:
		page.Show = "Show the one object"
	}
	return page
}

// StartChoosing goes to that page.
func (d *Desk) StartChoosing() { d.page.Subject, d.page.Collection.View = Collection, Choosing }

// Choose takes the choice in place i under a heading; one that was taken it leaves out. The
// list is then of what is chosen.
func (d *Desk) Choose(p Part, i int) {
	at := &d.page.Collection
	of := d.headings()[p].Choices(d.Collection.Objects.All())
	at.Choice[p], at.Among = at.Choice[p].Turned(of[i].Value), Among{}
}

// ClearChoices lists every object again (FR-025).
func (d *Desk) ClearChoices() {
	d.page.Collection.Choice, d.page.Collection.Among = Choice{}, Among{}
}

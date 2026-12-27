package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "scribarium/internal/application"
	"scribarium/internal/domain/collection"
)

// take takes choices under a heading by their names; those that were taken it leaves out.
func take(t *testing.T, d desk, p Part, names ...string) {
	t.Helper()
	for _, name := range names {
		of := d.TheChoices().Of[p]
		at := -1
		for _, o := range of {
			if o.Name == name {
				at = o.At
			}
		}
		if at < 0 {
			t.Fatalf("no choice is called %q", name)
		}
		d.Choose(p, at)
	}
}

// listed are the objects a list has.
func listed(d desk) (of []*collection.Object) {
	for _, c := range d.TheObjects().Of {
		of = append(of, d.Collection.Objects.One(c.ID))
	}
	return of
}

// FR-023, FR-027: every object once, by date, with its name, its date as its museum writes it, its
// museum and the word for what is no original; what a record leaves out is not known.
func TestEveryObjectByDate(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeObjects(EveryObject)
	page, all := d.TheObjects(), d.Collection.Objects.All()
	same(t, "how many", len(page.Of), len(all))
	same(t, "nothing is said of all", page.Said+page.None, "")
	for i, c := range page.Of {
		o := all[i]
		same(t, "in their order", c.ID, o.ID)
		same(t, "its place", c.At, i)
		same(t, "its name", c.Name, o.Name)
		same(t, "its date", c.Date == o.Date || o.Date == "" && c.Date == NotKnown, true)
		same(t, "its museum", c.Museum == o.Museum || o.Museum == "" && c.Museum == "museum not known", true)
		same(t, "its notice", c.Notice, o.Notice)
		if i > 0 && o.Dated {
			same(t, o.ID+" is no earlier", all[i-1].Dated && all[i-1].Year <= o.Year, true)
		}
	}
	d.SeeObjectAt(30)
	d.First()
	same(t, "the page of the last looked at", d.TheObjects().First, 30)
}

// FR-020, FR-021: the lists of a family, of a kind and of those in no family have those alone, say
// so and change no choice of the reader's.
func TestListsOfAFamilyAndOfAKind(t *testing.T) {
	t.Parallel()
	d := opened()
	take(t, d, ByRegion, "Europe")
	kept := d.Page().Collection.Choice
	for _, c := range []struct {
		to   func()
		of   Listing
		said string
		fits func(*collection.Object) bool
	}{
		{func() { d.SeeFamily(Brushes) }, OfAFamily, "21 objects: the family Brushes.", func(o *collection.Object) bool { return o.Family == Brushes }},
		{func() { d.SeeKind("quill") }, OfAKind, "4 objects: the kind Quill.", func(o *collection.Object) bool { return o.Kind == "quill" }},
		{func() { d.SeeFamily("drafting") }, OfNoKind, "3 objects: the family Drafting, kind not recorded.", func(o *collection.Object) bool { return o.Family == "drafting" && o.Kind == "" }},
		{func() {}, OfNoFamily, "9 objects: in no family, since the record tells too little.", func(o *collection.Object) bool { return o.Family == "" }},
		{func() {}, EveryObject, "", func(*collection.Object) bool { return true }},
	} {
		c.to()
		d.SeeObjects(c.of)
		same(t, "what is said", d.TheObjects().Said, c.said)
		same(t, "how many", len(listed(d)), len(d.Collection.Objects.Where(c.fits)))
		for _, o := range listed(d) {
			same(t, o.ID+" is of it", c.fits(o), true)
		}
		same(t, "the choice", d.Page().Collection.Choice, kept)
	}
}

// FR-024: the drawn choice finds 13 objects; any within a heading and all between them, checked
// against every object; the number is shown before the list is.
func TestChoosing(t *testing.T) {
	t.Parallel()
	d := opened()
	d.StartChoosing()
	same(t, "nothing chosen", d.TheChoices().Show, "Show the 158 objects")
	take(t, d, ByFamily, "Brushes", "Tools of the desk")
	take(t, d, ByRegion, "East Asia")
	take(t, d, ByCentury, "18th", "19th")
	take(t, d, ByMuseum, "The Metropolitan Museum of Art", "Cleveland Museum of Art")
	page := d.TheChoices()
	same(t, "the drawn choice", page.Show, "Show the 13 objects")
	d.SeeObjects(TheChosen)
	fits := func(o *collection.Object) bool {
		return (o.Family == Brushes || o.Family == "tools-of-the-desk") && o.Region == "East Asia" &&
			o.Dated && o.Year > 1700 && o.Year <= 1900 && (o.Museum == "The Metropolitan Museum of Art" || o.Museum == "Cleveland Museum of Art")
	}
	same(t, "how many fit", len(listed(d)), len(d.Collection.Objects.Where(fits)))
	for _, o := range listed(d) {
		same(t, o.ID+" fits", fits(o), true)
	}
	same(t, "what is said", d.TheObjects().Said, "13 objects: Brushes or Tools of the desk; East Asia; 18th century or 19th century; The Metropolitan Museum of Art or Cleveland Museum of Art.")
	d.StartChoosing()
	take(t, d, ByFamily, "Brushes")
	same(t, "one left out again", len(d.TheObjects().Of) < page.Found, true)
}

// FR-024: every object has a choice under every heading but one whose museum is not known; "In no
// family" and "Not known" are choices, each with its number.
func TestTheChoices(t *testing.T) {
	t.Parallel()
	d := opened()
	page := d.TheChoices()
	for p, want := range map[Part]int{ByFamily: 158, ByRegion: 157, ByCentury: 158, ByMuseum: 155} {
		sum := 0
		var names []string
		for _, o := range page.Of[p] {
			sum += o.Count
			names = append(names, o.Name)
		}
		if p == ByRegion {
			want = len(d.Collection.Objects.Where(func(o *collection.Object) bool { return o.Region != "" }))
		}
		same(t, fmt.Sprint("all under ", p), sum, want)
		switch p {
		case ByFamily:
			same(t, "the last", names[len(names)-1], NoFamily)
		case ByCentury:
			same(t, "their order", strings.Join(names, " "), "BC 1st 4th 5th 6th 9th 11th 12th 13th 14th 15th 16th 17th 18th 19th 20th 21st Not known")
		}
	}
	same(t, "every museum", page.All, "All 23")
	take(t, d, ByFamily, NoFamily)
	same(t, "in no family", len(d.TheObjects().Of), 9)
	d.ClearChoices()
	take(t, d, ByCentury, "Not known", "BC")
	for _, o := range listed(d) {
		same(t, o.ID+" has no date or an early one", !o.Dated || o.Year < 0, true)
	}
	same(t, "it is said", strings.HasSuffix(d.TheObjects().Said, ": BC or date not known."), true)
}

// FR-025: Ball pens with the 15th century fits nothing: that is said, the choices are kept and
// can be cleared.
func TestNothingFits(t *testing.T) {
	t.Parallel()
	d := opened()
	take(t, d, ByFamily, "Ball pens")
	take(t, d, ByCentury, "15th")
	same(t, "the button", d.TheChoices().Show, "No object fits")
	d.SeeObjects(TheChosen)
	same(t, "what is said", d.TheObjects().None, "No object fits: Ball pens; 15th century. The choices are kept: change them or clear them all.")
	chosen := 0
	for _, of := range d.TheChoices().Of {
		chosen += len(slices.DeleteFunc(of, func(o atlas.Option) bool { return !o.On }))
	}
	same(t, "the choices", chosen, 2)
	d.ClearChoices()
	same(t, "all of them again", len(d.TheObjects().Of), 158)
	take(t, d, ByFamily, "Copying")
	same(t, "a single one", d.TheChoices().Show, "Show the one object")
}

// FR-006, FR-009: a choice stays while other pages are looked at and is kept with a bookmark; what
// nothing has any more is left out of it.
func TestAChoiceStays(t *testing.T) {
	t.Parallel()
	d := opened()
	d.StartChoosing()
	take(t, d, ByRegion, "Africa")
	same(t, "keeping the choices", d.Keep(), atlas.NoteKept)
	d.SeeObjects(TheChosen)
	d.Keep()
	many := len(d.TheObjects().Of)
	d.SeeFamily(Brushes)
	d.SeeObjects(OfAFamily)
	d.Keep()
	d.ClearChoices()
	names := []string{}
	rows, _ := d.Bookmarks()
	for i, r := range rows {
		names = append(names, r.Name)
		d.Return(i)
	}
	same(t, "their names", strings.Join(names, "; "), "Objects: the family Brushes; Objects: Africa; Choosing objects")
	same(t, "the choice is back", d.TheChoices().Found, many)
	d.SeeObjects(EveryObject)
	d.Keep()
	same(t, "all of them", d.Page().Collection.Among.Listing, EveryObject)
	rows, _ = d.Bookmarks()
	same(t, "their name", rows[0].Name, "Objects by date")

	var gone Choice
	gone[ByMuseum] = gone[ByMuseum].Turned("The House of Nobody")
	for _, at := range []CollectionAt{
		{View: AllObjects, Choice: gone}, {View: AllObjects, Among: Among{Listing: OfAFamily, ID: "gone"}},
		{View: AllObjects, Among: Among{Listing: OfAKind, ID: "lever"}}, {View: AllObjects, Among: Among{Listing: 99}}, {View: AllObjects, Among: Among{Listing: -1}},
	} {
		d := opened(Page{Subject: Collection, Collection: at})
		d.Return(0)
		same(t, "every object", len(d.TheObjects().Of), 158)
		same(t, "nothing chosen", d.Page().Collection.Choice, Choice{})
	}
}

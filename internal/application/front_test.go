package application_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
	commonkit "remarkablepro-common/testkit"

	. "scribarium/internal/application"
	"scribarium/internal/domain/collection"
	"scribarium/internal/domain/makers"
	"scribarium/internal/domain/matter"
	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/domain/moments"
	"scribarium/internal/domain/science"
	"scribarium/testkit"
)

// over is a desk with these objects and nothing else that the front page shows.
func over(own *testkit.Own, all ...collection.Object) *Desk {
	return Open(Sources{
		Collection: collection.New(nil, nil, all), Mechanisms: mechanisms.New(nil, nil), Moments: moments.New(nil), Makers: makers.New(nil), Lookup: makers.NewLookup(nil),
		Inks: matter.NewInks(nil), Surfaces: matter.NewSurfaces(nil), Science: science.New(nil, nil),
	}, own.Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
}

// told is an object of which enough is told for it to have its day.
func told(id string) collection.Object {
	return collection.Object{ID: id, Name: "Pen " + id, Strong: true, Picture: &cited.Picture{}, Words: &cited.Words{Sentences: []string{strings.Repeat("a", 40), "More of it."}}}
}

// FR-019: every object with a strong photograph and a sentence that fits comes once before any
// comes twice, whatever the clock says; a date gives the same one on every start.
func TestTheObjectOfTheDay(t *testing.T) {
	t.Parallel()
	const least = 30
	for _, start := range []dates.Date{testkit.Today, {Year: 1969, Month: time.November, Day: 3}, {Year: 1, Month: time.January, Day: 1}, {}} {
		d := opened()
		able := map[string]bool{}
		for _, o := range d.Collection.Objects.All() {
			if o.Strong && o.Picture != nil && o.Words != nil && len([]rune(o.Words.Sentences[0])) >= 40 && len([]rune(o.Words.Sentences[0])) <= 190 {
				able[o.ID] = true
			}
		}
		same(t, "enough of them for weeks", len(able) >= least, true)
		seen := map[string]bool{}
		for n := range len(able) {
			d.own.Day = start.AddDays(n)
			of := d.TheFront().Day
			if again := d.TheFront().Day; again != of {
				t.Fatalf("%v has %s and %s", d.own.Day, of.ID, again.ID)
			}
			if !able[of.ID] || seen[of.ID] {
				t.Fatalf("%v: %q cannot come or comes again", d.own.Day, of.ID)
			}
			seen[of.ID] = true
			same(t, "what is said of it", of.Name != "" && of.Date != "" && of.Museum != "" && of.Told != "", true)
		}
		same(t, "how many came", len(seen), len(able))
	}
}

// FR-005, FR-019: what is told of it; where no object has all it takes there is none.
func TestWhatIsToldOfTheDay(t *testing.T) {
	t.Parallel()
	o := told("a")
	o.Museum = "The Met"
	same(t, "the day", over(testkit.NewOwn(), o).TheFront().Day, DayTile{ID: "a", Name: "Pen a", Date: NotKnown, Museum: "The Met", Told: strings.Repeat("a", 40)})
	for what, less := range map[string]func(*collection.Object){
		"with a weak photograph": func(o *collection.Object) { o.Strong = false },
		"with none":              func(o *collection.Object) { o.Picture = nil },
		"with no words":          func(o *collection.Object) { o.Words = nil },
		"with little told":       func(o *collection.Object) { o.Words = &cited.Words{Sentences: []string{"It is old."}} },
		"with a long start":      func(o *collection.Object) { o.Words = &cited.Words{Sentences: []string{strings.Repeat("a", 191)}} },
	} {
		bad := told("a")
		less(&bad)
		same(t, what, over(testkit.NewOwn(), bad).TheFront().Day, DayTile{})
	}
}

// FR-001: the drawings of the tiles are made of what is built in and has a photograph.
func TestWhatTheTilesShow(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.TheFront()
	for _, id := range of.Objects {
		o := d.Collection.Objects.One(id)
		same(t, id, o != nil && o.Picture != nil, true)
	}
	for _, id := range of.Faces {
		m := d.Makers.One(id)
		same(t, id, m != nil && m.Portrait != nil, true)
	}
	for i := range of.Written {
		ink, on := d.Inks.One(of.Written[i]), d.Surfaces.One(of.Writing[i])
		same(t, fmt.Sprint(of.Written[i], " and ", of.Writing[i]), ink != nil && ink.Picture != nil && on != nil && on.Picture != nil, true)
	}
	same(t, "a mark for each moment", len(of.Years), len(d.Moments.All()))
}

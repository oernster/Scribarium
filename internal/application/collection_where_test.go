package application_test

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"

	. "scribarium/internal/application"
	"scribarium/internal/domain/collection"
)

var whereRooms = atlas.MadeRooms{World: image.Pt(1300, 486), Near: image.Pt(1300, 610)}

func (d desk) theWhere() atlas.MadePage { return d.TheWhere(whereRooms) }

// FR-102: each number is that counted one by one; a country has it on one of the maps alone; the
// words say how many of the objects are on them.
func TestWhereTheyWereMade(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeWhere(false)
	page := d.theWhere()
	made, all := map[string]int{}, 0
	for _, o := range d.Collection.Objects.All() {
		if o.Country != "" {
			made[o.Country]++
			all++
		}
	}
	same(t, "its heading", d.Head().Title, "Where they were made")
	same(t, "the countries listed", page.Countries && !page.OffMap && len(page.Rows) == len(made), true)
	same(t, "their title", page.Title, fmt.Sprintf("Countries: %d", len(made)))
	same(t, "it says how many", strings.Contains(page.Words, fmt.Sprintf("of this collection made there: %d of %d.", all, len(d.Collection.Objects.All()))), true)
	before := all
	for i, r := range page.Rows {
		d.SeeLandAt(i)
		code := d.Page().Collection.Land
		same(t, code+"'s number", r.Count, atlas.Count(made[code]))
		same(t, code+" is on both maps", page.World.Chart.Counts[code] == made[code] && page.Near.Chart.Counts[code] == made[code], true)
		same(t, code+" has its number once", (page.World.Numbered.Counts[code] > 0) != (page.Near.Numbered.Counts[code] > 0), true)
		same(t, "the most first", made[code] <= before, true)
		before = made[code]
		own := d.theWhere()
		same(t, code+"'s list", len(own.Rows), made[code])
		same(t, code+"'s title", own.Title, fmt.Sprintf("%s: %d", r.Name, made[code]))
		same(t, code+" is marked", own.World.Chart.Here, code)
		for _, o := range own.Rows {
			same(t, o.Name, d.Collection.Objects.All()[o.At].Country, code)
		}
	}
	same(t, "Egypt is on the near map", page.Near.Numbered.Counts["EG"], made["EG"])
	same(t, "Japan is on that of the world", page.World.Numbered.Counts["JP"], made["JP"])
	same(t, "the near map on the world", page.Part, atlas.MapPart{NorthWest: page.Near.Chart.Place(0, 0), SouthEast: page.Near.Chart.Place(1300, 610)})
}

// FR-102: what has no country is in a list of its own, which says what its record has; one whose
// date is known says that.
func TestWhatIsNotOnTheMap(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeWhere(true)
	page := d.theWhere()
	same(t, "it says why", page.Note, "No single country of making is recorded here for these.")
	same(t, "they alone are listed", page.OffMap && !page.Countries, true)
	placed := 0
	for _, r := range page.Rows {
		o := d.Collection.Objects.All()[r.At]
		same(t, o.ID+" has no country", o.Country, "")
		if record := o.Place + o.Culture; record != "" { // never both
			placed++
			same(t, o.ID+" says what its record has", strings.HasSuffix(r.Under, "Its record: "+record), true)
		}
		same(t, o.ID+" says that it is no original", strings.HasPrefix(r.Under, o.Notice), true)
	}
	same(t, "some of them have a place", placed > 0, true)
	bare := opened()
	bare.Collection = collection.New(nil, nil, []collection.Object{{ID: "a", Name: "A"}, {ID: "b", Name: "B", Notice: "Replica", Country: "FR"}})
	bare.SeeWhere(true)
	same(t, "one with no date", bare.TheWhere(whereRooms).Rows[0], atlas.MadeRow{At: 0, Name: "A", Under: "date not known"})
	bare.SeeLandAt(0)
	same(t, "one that is no original", bare.TheWhere(whereRooms).Rows[0], atlas.MadeRow{At: 1, Name: "B", Under: "Replica. date not known"})
}

// FR-102: a tap on a country shows what was made there; one on the sea and one on a country
// with nothing here change nothing.
func TestTappingWhereTheyWereMade(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeWhere(false)
	on := d.theWhere()
	tap := func(at geography.Place, of atlas.MadeMap) string {
		x, y := of.Chart.Pixel(at)
		d.TapWhere(image.Pt(int(x), int(y)), of)
		return d.Page().Collection.Land
	}
	paris, tokyo, brazil, sea := geography.Place{Lon: 2.3, Lat: 47}, geography.Place{Lon: 138, Lat: 36}, geography.Place{Lon: -50, Lat: -10}, geography.Place{Lon: -40, Lat: 0}
	same(t, "France", tap(paris, on.Near), "FR")
	same(t, "Japan", tap(tokyo, on.World), "JP")
	same(t, "Brazil", tap(brazil, on.World), "JP")
	same(t, "the sea", tap(sea, on.World), "JP")
}

// FR-009, FR-102: an object opened beside the maps leads back to its list there; the arrows go
// round that list; the choices lead on to it as to any other.
func TestTheWayBackToTheMaps(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeWhere(false)
	d.SeeLandAt(0)
	rows := d.theWhere().Rows
	d.SeeMadeAt(rows[2].At)
	d.Move(1)
	same(t, "the next of them", d.Page().Collection.Object, d.Collection.Objects.All()[rows[3].At].ID)
	d.First()
	same(t, "back at the maps", d.Page().Collection.View, WhereMade)
	same(t, "of the same country", d.Page().Collection.Land, "CN")
	same(t, "at the one last looked at", d.theWhere().First, 3)
	d.StartChoosing()
	d.First()
	same(t, "the list by date", d.TheObjects().Said, "18 objects: made in China.")
	d.SeeWhere(true)
	d.SeeMadeAt(d.theWhere().Rows[5].At)
	d.First()
	same(t, "back at what is on no map", d.Page().Collection.OffMap, true)
	same(t, "at the one last looked at there", d.theWhere().First, 5)
	d.First()
	same(t, "then the families", d.Page().Collection.View, Families)
	d.SeeObject(d.Collection.MadeIn("JP")[0].ID)
	d.First()
	same(t, "one opened elsewhere", d.Page().Collection.View, AllObjects)
}

// FR-006, FR-009, FR-014: the page is kept with what it lists, a country nothing was made in is
// none; each country is found by its name.
func TestKeepingAndFindingACountry(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, see := range []func(){func() { d.SeeWhere(false) }, func() { d.SeeLandAt(0) }, func() { d.SeeWhere(true) }} {
		see()
		same(t, "keeping", d.Keep(), atlas.NoteKept)
	}
	again := opened(d.kept.State.Bookmarks...)
	rows, _ := again.Bookmarks()
	for i, want := range []string{"Objects: no country recorded", "Objects: made in China", "Where they were made"} {
		same(t, "a name", rows[i].Name, want)
	}
	again.Return(1)
	same(t, "the page kept", again.Page().Collection.Land, "CN")

	d = opened(Page{Subject: Collection, Collection: CollectionAt{View: WhereMade, Land: "BR", OffMap: true}})
	d.Return(0)
	same(t, "a country with nothing", d.Page().Collection.Land, "")
	same(t, "what is on no map", d.theWhere().OffMap, true)
	d = opened(Page{Subject: Collection, Collection: CollectionAt{View: AllObjects, Among: Among{MadeIn, "BR"}}})
	d.Return(0)
	same(t, "a list of a country with nothing", d.Page().Collection.Among, Among{})

	found := d.Find("Germany")
	i := slices.IndexFunc(found.Rows, func(r atlas.Listed) bool { return r.Under == "Collection: 2 objects made there" })
	if i < 0 {
		t.Fatalf("Germany is not found among %v", found.Rows)
	}
	d.Look(found.Rows[i].At)
	same(t, "it opens", d.Page().Collection.Land, "DE")
}

// FR-004, FR-102: what stands behind the subject says when an object has a country and what the
// map is.
func TestWhatStandsBehindTheMaps(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeWhere(false)
	var said strings.Builder
	for _, p := range d.Figures().Body {
		said.WriteString(p.Text + "\n")
	}
	same(t, "the rule", strings.Contains(said.String(), "the culture it names counts if that is a country's name: 78 of the 158"), true)
	same(t, "the map", strings.Contains(said.String(), countries.Told), true)
	same(t, "its credit", d.Head().Credit, "Places: the museums' own records. Outlines: Natural Earth, public domain.")
}

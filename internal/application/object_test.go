package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	. "scribarium/internal/application"
	"scribarium/internal/domain/collection"
)

// The objects of the approved drawings and one that is no original.
const (
	koto     = "cleveland-museum-of-art-1971-168"
	reed     = "the-metropolitan-museum-of-art-14-1-259"
	quill    = "rijksmuseum-ng-nm-9472"
	peace    = "rijksmuseum-ng-698-10"
	theModel = "the-metropolitan-museum-of-art-25-3-279"
)

// inOneLine is a record in one line.
func inOneLine(rows []atlas.Row) string {
	var all []string
	for _, r := range rows {
		all = append(all, r.Label+": "+r.Value)
	}
	return strings.Join(all, "; ")
}

// FR-003, FR-023, FR-026: an object's page has its kind for a title, its record as the museum has
// it, a value nobody knows as "not known", the museum's own words, whom to credit and the pages it
// leads to.
func TestAnObjectsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeObject(koto)
	of := d.TheObject()
	same(t, "the title", d.Head().Title, "Inkstone")
	same(t, "its name", of.Name, "Inkstone in the Form of a Koto")
	same(t, "the record", inOneLine(of.Rows), "Maker: not known; Date: 1600s; Made in: Japan, Momoyama period (1573-1615) to Edo period (1615-1858); Materials: Stoneware with underglaze iron decoration (Shino ware, Mino type); Size: Overall: 4.4 x 19.2 x 7 cm (1 3/4 x 7 9/16 x 2 3/4 in.); Museum: Cleveland Museum of Art; Its number: 1971.168")
	same(t, "the words", strings.Join(of.Words, " "), "This hollow ink stone shaped like a musical instrument called a koto reflects the witty idea that music can inspire writing. The koto’s string and bridge were incised into the clay and then painted with underglaze iron pigment.")
	same(t, "the credit", d.Head().Credit, "Words, record and photograph: Cleveland Museum of Art, CC0.")
	same(t, "where it leads", strings.Join(of.Also, "; "), "Inkstone; Inkstick; Ink brush")
	same(t, "a photograph", of.Held, true)
	same(t, "an original", of.Notice, "")
	same(t, "no article", d.Article(), "")
	same(t, "a page leads to it", d.Inner(), true)
}

// FR-026: every way from every object opens a page that is built in; one of no kind has its family
// for a title and leads there, one of no family says so.
func TestEveryWayFromAnObject(t *testing.T) {
	t.Parallel()
	d := opened()
	titles := map[string]bool{}
	for _, o := range d.Collection.Objects.All() {
		d.SeeObject(o.ID)
		titles[d.Head().Title] = true
		also := d.TheObject().Also
		for i, name := range also {
			same(t, o.ID+" has one way called "+name, slices.Index(also, name), i)
			d.SeeObject(o.ID)
			d.SeeFromObject(i)
			at, there := d.Page(), false
			switch at.Subject {
			case Collection:
				there = at.Collection.View == OneKind && at.Collection.Kind == o.Kind || at.Collection.View == OneFamily && at.Collection.Family == o.Family
				if k := d.Collection.Kinds.One(at.Collection.Kind); at.Collection.View == OneKind && k != nil {
					there = there || k.Family == d.Collection.Kinds.One(o.Kind).Family
				}
			case Mechanisms:
				there = slices.Contains(d.Collection.Kinds.One(o.Kind).Mechanisms, at.Mechanisms.Mechanism)
			case Inks:
				there = slices.Contains(d.Collection.Kinds.One(o.Kind).Inks, at.Inks.Ink)
			case Makers:
				there = slices.Contains(o.Makers, at.Makers.Maker)
			}
			same(t, o.ID+" leads to "+name, there, true)
		}
		if o.Kind == "" && o.Family == "" {
			same(t, o.ID+" is of none", d.sortOfIt(o.ID), NoFamily)
		}
	}
	same(t, "one is in no family", titles[NoFamily], true)
}

// FR-026: a kind of no mechanism leads to the one that writes with its ink; where there are two it
// leads to neither.
func TestWhatAnObjectWorksWith(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeObject(koto)
	own := d.Collection.Kinds.One(d.Collection.Objects.One(koto).Kind)
	kinds := slices.Clone(d.Collection.Kinds.All())
	for i := range kinds {
		if k := &kinds[i]; k.Family != own.Family && len(k.Mechanisms) > 0 {
			k.Family, k.Inks = own.Family, own.Inks
			break
		}
	}
	d.Collection = collection.New(d.Collection.Families.All(), kinds, d.Collection.Objects.All())
	same(t, "where it leads", strings.Join(d.TheObject().Also, "; "), "Inkstone; Inkstick")
}

// noted puts a stroke in the notebook of what is showing; it answers what that is of.
func noted(t *testing.T, d desk) string {
	t.Helper()
	n := d.Write()
	if n == nil {
		t.Fatal("there is no notebook here")
	}
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	n.Saved(n.Saving()())
	d.Wrote()
	of := d.Notes()[0]
	return of.Name + ", " + of.Sort
}

// sortOfIt is the title of an object's page.
func (d desk) sortOfIt(id string) string {
	d.SeeObject(id)
	return d.Head().Title
}

// FR-027: the word for what is no original stands on its page, side by side, where one is picked
// and in Find.
func TestWhatIsNoOriginal(t *testing.T) {
	t.Parallel()
	d := opened()
	some := 0
	for _, o := range d.Collection.Objects.All() {
		if o.Notice == "" {
			continue
		}
		some++
		d = opened()
		d.SeeObject(o.ID)
		same(t, "on its page", d.TheObject().Notice, o.Notice)
		d.StartCompare()
		d.PickedObject(koto)
		same(t, "side by side", d.TheCompare(NothingAsked).Of[0].Notice, o.Notice)
		d = opened()
		d.SeeObject(koto)
		d.StartCompare()
		picked := ""
		for _, g := range d.ThePick().Groups {
			for _, p := range g.Of {
				if p.ID == o.ID {
					picked = p.Notice
				}
			}
		}
		same(t, "to pick", picked, o.Notice)
		same(t, "in Find", underOf(d, o.Number, o.ID), true)
	}
	same(t, "there are some", some > 0, true)
}

// underOf reports whether the search for some words finds an object whose line says first that it
// is no original.
func underOf(d desk, words, id string) bool {
	for _, r := range d.Find(words).Rows {
		d.Look(r.At)
		if d.Page().Collection.Object == id {
			return strings.HasPrefix(r.Under, d.TheObject().Notice+". ")
		}
	}
	return false
}

// FR-014: an object is found by a word of its name, by its maker and by its museum's number.
func TestAnObjectIsFound(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, words := range []string{"japanese peace", "sheaffer pen", "NG-698-10"} {
		found := false
		for _, r := range d.Find(words).Rows {
			d.Look(r.At)
			at := d.Page()
			found = found || at.Subject == Collection && at.Collection.View == OneObject && at.Collection.Object == peace
		}
		same(t, "found by "+words, found, true)
	}
}

// FR-003, NFR-CLEAN-003: each object's credit names its museum or where its photograph is shared,
// with the licence of the words, the record and the photograph.
func TestEveryObjectIsCredited(t *testing.T) {
	t.Parallel()
	d := opened()
	shared := 0
	for _, o := range d.Collection.Objects.All() {
		d.SeeObject(o.ID)
		credit := strings.ToLower(d.Head().Credit)
		has := func(what, part string) {
			same(t, o.ID+" credits "+what, strings.Contains(credit, strings.ToLower(part)), true)
		}
		has("the record", "record")
		has("the record's licence", o.Record)
		if o.Picture != nil {
			has("the photograph", "photograph")
			has("its licence", o.Picture.Licence)
			if o.Picture.Maker != "" {
				has("whoever took it", o.Picture.Maker)
			}
		}
		if o.Words != nil {
			has("the words", "words")
			has("their licence", o.Words.From.Licence)
		}
		if strings.Contains(credit, "wikimedia commons") {
			shared++
		}
	}
	same(t, "some are shared on Commons", shared > 0, true)
}

// FR-016, FR-020: the arrows go round the objects; List leads to them; a notebook is of the object
// and none of those side by side.
func TestRoundTheObjects(t *testing.T) {
	t.Parallel()
	d := opened()
	all := d.Collection.Objects.All()
	d.SeeObject(all[0].ID)
	d.Move(-1)
	same(t, "before the first", d.Page().Collection.Object, all[len(all)-1].ID)
	d.Move(1)
	same(t, "after the last", d.Page().Collection.Object, all[0].ID)
	same(t, "a notebook", noted(t, d), "Proto-Cuneiform tablet with seal impressions, Object")
	d.StartCompare()
	d.Move(1)
	same(t, "nothing stands beside a question", d.Page().Collection.Object, all[0].ID)
	same(t, "no notebook", d.Head().Notes, "")
	d.SeeObject(koto)
	d.Keep()
	same(t, "as a bookmark has it", kept(d), "Inkstone in the Form of a Koto")
	d.First()
	same(t, "the list", d.Page().Collection.View, AllObjects)
	d.SeeObject(koto)
	d.Show(Collection)
	same(t, "from its tile", d.Page().Collection.View, Families)
}

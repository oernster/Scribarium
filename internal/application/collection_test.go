package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	. "scribarium/internal/application"
	"scribarium/internal/domain/collection"
)

// FR-020, FR-027: the families in the order of how the mark is made, each with its photograph, how
// it marks and what it holds; those in no family have a card of their own.
func TestTheFamilies(t *testing.T) {
	t.Parallel()
	d := opened()
	page := d.TheCollection()
	var names []string
	for i, f := range d.Collection.Families.All() {
		c := page.Of[i]
		names = append(names, c.Name)
		same(t, "its place", c.At, i)
		same(t, "its photograph", c.Object, f.Object)
		same(t, "how it marks", c.Marks, f.Marks)
		d.SeeFamilyAt(c.At)
		same(t, "what it opens", d.Head().Title, f.Whole)
	}
	same(t, "their order", strings.Join(names, ", "), "Pressed and incised, Brushes, Reed pens and quills, Dip pens, Sticks and pencils, Mechanical pencils, Reservoir pens, Ball pens, Porous points, Drafting, Copying, Digital pens, Tools of the desk")
	same(t, "the first", page.Of[0].Count, "9 kinds, 14 objects")
	same(t, "the one of a model", page.Of[slices.Index(names, "Copying")].Count, "3 kinds, 1 object, a model")
	same(t, "in no family", page.Stray.Name+": "+page.Stray.Count, "In no family: 9 objects")
	same(t, "its photograph is of one of them", d.Collection.Objects.One(page.Stray.Object).Family, "")
	same(t, "the totals", fmt.Sprint(page.Totals[0].Value, page.Totals[1].Value, page.Totals[2].Value), "1381158")
}

// with is the desk over a collection of its own, each of whose objects a test has changed.
func with(change func(*collection.Object)) desk {
	d := opened()
	of := slices.Clone(d.Collection.Objects.All())
	for i := range of {
		change(&of[i])
	}
	d.Collection = collection.New(d.Collection.Families.All(), d.Collection.Kinds.All(), of)
	return d
}

// FR-020: where every object is in a family there is no card for the others.
func TestNoObjectOutsideTheFamilies(t *testing.T) {
	t.Parallel()
	d := with(func(o *collection.Object) { o.Family = Brushes })
	same(t, "their card", d.TheCollection().Stray, SortCard{})
}

// FR-020, FR-022, FR-027: a family has every kind of it with its photograph and the number of
// its objects; those numbers and the objects of no kind are all there are.
func TestTheKindsOfAFamily(t *testing.T) {
	t.Parallel()
	d := opened()
	kinds := 0
	for _, f := range d.Collection.Families.All() {
		d.SeeFamily(f.ID)
		page := d.TheFamily()
		same(t, "how it marks", page.Marks, f.Marks)
		kinds += len(page.Of)
		held := 0
		for _, c := range page.Of {
			k := d.Collection.Kinds.All()[c.At]
			mine := len(d.Collection.OfKind(k.ID))
			held += mine
			same(t, "its family", k.Family, f.ID)
			same(t, k.ID+" has an object", c.Object != "", mine > 0)
			same(t, k.ID+" has something to show", c.Object != "" || c.Of != "" || c.Drawing != nil, true)
			same(t, k.ID+" tells no more than one of them", c.Object != "" && c.Shows != "" || c.Of != "" && c.Drawing != nil, false)
			if mine > 0 {
				same(t, "its number of objects", strings.HasPrefix(c.Count, fmt.Sprint(mine)+" object"), true)
			} else {
				same(t, k.ID+" says what shows it", c.Count != "" && (c.Count == c.Shows || c.Drawing != nil && c.Count == "a drawing"), true)
			}
		}
		all := len(d.Collection.OfFamily(f.ID))
		same(t, f.ID+" has a card of those of no kind", page.Loose.Name != "", all > held)
		same(t, f.ID+" has more than one of them", page.Many, all > held+1)
		same(t, "the way to its objects", strings.Contains(page.All, fmt.Sprint(all)) || all == 1, true)
	}
	same(t, "every kind once", kinds, len(d.Collection.Kinds.All()))
	d.SeeFamily("copying")
	same(t, "the way to one", d.TheFamily().All, "See the one object")
	same(t, "the one of no kind", d.TheFamily().Loose.Name+": "+d.TheFamily().Loose.Count, "Patent Model of Pulsating Stencil Pencils: 1 object, a model")
	d.SeeFamily(Brushes)
	same(t, "the brushes", d.TheFamily().Told, "What holds or rests a brush is among the tools of the desk.")
}

// FR-020: what is told of a family follows its objects: none, one of no kind, a copy among others.
func TestWhatIsToldOfAFamily(t *testing.T) {
	t.Parallel()
	d := opened()
	family := collection.Family{ID: "f", Name: "Few", Object: "a"}
	show := func(objects ...collection.Object) FamilyPage {
		d.Collection = collection.New([]collection.Family{family}, []collection.Kind{{ID: "k", Name: "Kind", Family: "f"}}, objects)
		d.SeeFamily("f")
		return d.TheFamily()
	}
	none := show()
	same(t, "none", none.All+" "+none.Objects, " 0 objects")
	same(t, "why there is no number", none.Told, "No number means no museum object of that kind here.")
	same(t, "nothing shows the kind", none.Of[0].Likeness, Likeness{})
	same(t, "no card of those of no kind", none.Loose, SortCard{})
	one := show(collection.Object{ID: "a", Name: "Pen", Family: "f"})
	same(t, "one of no kind", fmt.Sprint(one.Loose.Name, ", ", one.Loose.Count, one.Many), "Pen, 1 objectfalse")
	two := show(collection.Object{ID: "b", Family: "f"}, collection.Object{ID: "a", Family: "f"})
	same(t, "two of no kind", fmt.Sprint(two.Loose.Object, ", ", two.Loose.Name, ", ", two.Loose.Count, two.Many), "a, Kind not recorded, 2 objectstrue")
	same(t, "a copy among them", show(collection.Object{ID: "a", Family: "f", Kind: "k", Notice: "Replica"}, collection.Object{ID: "b", Family: "f", Kind: "k"}).Objects, "2 objects, a replica shown")
}

// FR-021, FR-022: every kind is told in whole sentences of its source, how it marks and on what,
// with all its objects; one with none says so.
func TestEveryKind(t *testing.T) {
	t.Parallel()
	d := opened()
	for i, k := range d.Collection.Kinds.All() {
		d.SeeKindAt(i)
		page, mine := d.TheKind(), d.Collection.OfKind(k.ID)
		same(t, "its title", d.Head().Title, k.Name)
		var told []string
		for _, w := range k.Words {
			told = append(told, w.Sentences...)
		}
		if len(told) == 0 {
			told = []string{"No source here has words about it."}
		}
		same(t, k.ID+"'s words", strings.Join(page.Words, "|"), strings.Join(told, "|"))
		same(t, "how it marks", page.Facts[0].Value, k.Marks)
		shown := 0
		if page.Shown.ID != "" {
			shown = 1
		}
		same(t, k.ID+"'s objects", shown+len(page.Others), len(mine))
		same(t, "a photograph where there are some", shown > 0, len(mine) > 0)
		same(t, "a way to them", page.All != "", len(mine) > 0)
		same(t, "their number", strings.HasPrefix(page.Here, fmt.Sprint(len(mine))), true)
		same(t, "an article", page.Reads, d.Article() != "")
		same(t, k.ID+"'s likeness", page.Like != Likeness{}, len(mine) == 0)
		same(t, "who is credited", strings.Contains(d.Head().Credit, "Photograph"), len(mine) > 0 || page.Like.Of != "")
	}
	d.SeeKind("brush-rest")
	same(t, "no words, no source", strings.HasPrefix(d.Head().Credit, "Words: none."), true)
}

// FR-012, FR-021: Quill leads to the cut quill, to its inks and to parchment, each way opening
// its page; it has an article.
func TestTheWaysFromAKind(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeKind("quill")
	same(t, "from Quill", strings.Join(d.TheKind().Also, "; "), "Cut quill; Iron gall ink; Carbon ink; Parchment and vellum")
	same(t, "its article", d.Article(), "Quill")
	subjects := map[Subject]bool{}
	for _, k := range d.Collection.Kinds.All() {
		d.SeeKind(k.ID)
		ways := d.TheKind().Also
		same(t, k.ID+" leads on to all it is joined to", len(ways) >= len(k.Mechanisms)+len(k.Inks)+len(k.Surfaces), true)
		for i := range ways {
			d.SeeKind(k.ID)
			d.SeeFromKind(i)
			subjects[d.Page().Subject] = true
		}
	}
	same(t, "the subjects led to", len(subjects), 4)
}

// FR-008, FR-020: the arrows go round the families and round every kind, family by family; the
// way back goes from a kind to its family, from an object to the list, then to the families.
func TestMovingInTheCollection(t *testing.T) {
	t.Parallel()
	d := opened()
	families := d.Collection.Families.All()
	d.SeeFamily(families[0].ID)
	d.Move(-1)
	same(t, "before the first", d.Page().Collection.Family, families[len(families)-1].ID)
	first := d.Collection.KindsOf(families[0].ID)[0].ID
	d.SeeKind(first)
	at, seen := -1, map[string]bool{}
	for range d.Collection.Kinds.All() {
		k := d.Collection.Kinds.One(d.Page().Collection.Kind)
		place := d.Collection.Families.Place(k.Family)
		same(t, k.ID+" stands with its family", place >= at, true)
		at, seen[k.ID] = place, true
		d.Move(1)
	}
	same(t, "every kind", len(seen), len(d.Collection.Kinds.All()))
	same(t, "round again", d.Page().Collection.Kind, first)
	d.First()
	same(t, "its family", d.Page().Collection, CollectionAt{View: OneFamily, Family: families[0].ID, Kind: first})
	d.First()
	same(t, "the families", d.Page().Collection.View, Families)
	d.SeeObjectAt(0)
	d.First()
	same(t, "from an object", d.Page().Collection.View, AllObjects)
	d.StartChoosing()
	same(t, "the title of the choices", d.Head().Title, "Choose")
	same(t, "who set them", strings.HasSuffix(d.Head().Credit, "Families and parts of the world: set for this app."), true)
	d.First()
	same(t, "from the choices", d.Page().Collection.View, AllObjects)
}

// FR-014: families and kinds are found by every name they go by: "biro" is the ballpoint pen.
func TestFindingAFamilyAndAKind(t *testing.T) {
	t.Parallel()
	d := opened()
	found := func(typed string) (titles []string) {
		for _, f := range d.Find(typed).Rows {
			d.Look(f.At)
			titles = append(titles, d.Head().Title)
		}
		return titles
	}
	same(t, "biro", slices.Contains(found("biro"), "Ballpoint pen"), true)
	for _, f := range d.Collection.Families.All() {
		same(t, f.ID, slices.Contains(found(f.Whole), f.Whole), true)
	}
	for _, k := range d.Collection.Kinds.All() {
		for _, name := range append([]string{k.Name}, k.Also...) {
			same(t, name, slices.Contains(found(name), k.Name), true)
		}
	}
}

// FR-016: notes are of a kind, kept by its ID; a family and a list have none.
func TestNotesOfAKind(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeKind("quill")
	same(t, "a kind", d.Write() != nil && d.Head().Notes != "", true)
	for what, to := range map[string]func(){"a family": func() { d.SeeFamily(Brushes) }, "a list": func() { d.SeeObjects(EveryObject) }, "the families": func() { d.Show(Collection) }} {
		to()
		same(t, what, d.Head().Notes, "")
	}
}

// FR-003, FR-004: what stands behind the subject names every museum and says what the records
// leave out.
func TestBehindTheCollection(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Collection)
	var body []string
	for _, b := range d.Figures().Body {
		body = append(body, b.Text)
	}
	all := strings.Join(body, "\n")
	for _, o := range d.Collection.Objects.All() {
		if !strings.Contains(all, o.Museum) {
			t.Errorf("%s has no source named", o.Museum)
		}
	}
	for _, part := range []string{"13 families", "81 kinds", "158 objects", "Wikipedia", "Wikimedia Commons", ReadOn, "36 do not tell", "9 of those", "For 3 the museum is not known", "21 have no date"} {
		same(t, part, strings.Contains(all, part), true)
	}
	d = with(func(o *collection.Object) { o.Picture = nil })
	d.Show(Collection)
	body = nil
	for _, b := range d.Figures().Body {
		body = append(body, b.Text)
	}
	same(t, "none with a photograph", strings.Contains(strings.Join(body, "\n"), "held of 0 of the objects"), true)
}

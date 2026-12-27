package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"

	"scribarium/internal/domain/collection"
	"scribarium/internal/domain/makers"
)

// SortCard is a family or a kind as a list has it: At is its place among all of them, Object the
// ID of the one whose photograph it shows; Marks says how a family marks (FR-020).
type SortCard struct {
	At                         int
	Object, Name, Marks, Count string
	Likeness
}

// Likeness is what shows a kind of which no object is held (FR-022): a photograph of the kind Of
// that ID, else its Drawing. Neither is there where nothing is held. Shows says which it is.
type Likeness struct {
	Of, Shows string
	Drawing   *MechanismCard
}

// drawingOf is said before the name of the mechanism that shows a kind, aDrawing alone where there
// is no room for one.
const drawingOf, aDrawing = "Drawing: ", "a drawing"

func (d *Desk) likeness(k *collection.Kind) Likeness {
	switch {
	case k.Object != "":
		return Likeness{}
	case k.Picture != nil:
		return Likeness{Of: k.ID, Shows: k.Shows}
	case len(k.Mechanisms) > 0:
		card := d.mechanismCard(k.Mechanisms[0])
		return Likeness{Shows: drawingOf + card.Name, Drawing: &card}
	}
	return Likeness{}
}

// CollectionPage is the families in the order of how the mark is made, then the objects in none,
// whose card has no Name where there are no such objects. Totals are how many of each there are.
type CollectionPage struct {
	Of     []SortCard
	Stray  SortCard
	Totals []atlas.Row
}

// strayShown is the object whose photograph stands for those in no family.
const strayShown = "national-museum-of-african-ame-2010-45-1a-d"

// TheCollection is that page.
func (d *Desk) TheCollection() (page CollectionPage) {
	of := d.Collection
	for i, f := range of.Families.All() {
		page.Of = append(page.Of, SortCard{
			At: i, Object: f.Object, Name: f.Name, Marks: f.Marks,
			Count: atlas.HowMany(len(of.KindsOf(f.ID)), "kind") + ", " + d.objectsShown(of.OfFamily(f.ID), f.Object),
		})
	}
	if stray := of.OfFamily(""); len(stray) > 0 {
		shown := stray[max(0, slices.IndexFunc(stray, func(o *collection.Object) bool { return o.ID == strayShown }))].ID
		page.Stray = SortCard{Object: shown, Name: NoFamily, Marks: "the record tells too little", Count: d.objectsShown(stray, shown)}
	}
	page.Totals = []atlas.Row{
		atlas.Plain("families", atlas.Count(len(of.Families.All()))), atlas.Plain("kinds", atlas.Count(len(of.Kinds.All()))), atlas.Plain("objects", atlas.Count(len(of.Objects.All()))),
	}
	return page
}

// objectsShown is how many objects there are, with the word for the one that is shown where that
// is no original (FR-027).
func (d *Desk) objectsShown(of []*collection.Object, shown string) string {
	count, o := atlas.HowMany(len(of), "object"), d.Collection.Objects.One(shown)
	if o == nil || o.Notice == "" {
		return count
	}
	notice := ", a " + strings.ToLower(o.Notice)
	if len(of) > 1 {
		notice += " shown"
	}
	return count + notice
}

// FamilyPage is one family with its kinds. Loose is the card of its objects of no kind, with no Name
// where there are none; it is that of one object, At its place, unless Many. Told says why some
// kinds have no number; All is the button to every object of it, empty where it has none.
type FamilyPage struct {
	ID, Marks      string
	Of             []SortCard
	Loose          SortCard
	Many           bool
	Kinds, Objects string
	Told, All      string
}

// Brushes is the family of which some tools stand elsewhere.
const Brushes = "brushes"

// TheFamily is that page.
func (d *Desk) TheFamily() FamilyPage {
	f := d.family()
	kinds, mine := d.Collection.KindsOf(f.ID), d.Collection.OfFamily(f.ID)
	page := FamilyPage{ID: f.ID, Marks: f.Marks, Kinds: atlas.HowMany(len(kinds), "kind"), Objects: d.objectsShown(mine, f.Object), All: everyOne(len(mine))}
	for _, k := range kinds {
		card := SortCard{At: d.Collection.Kinds.Place(k.ID), Object: k.Object, Name: k.Name, Likeness: d.likeness(k)}
		switch {
		case k.Object != "":
			card.Count = d.objectsShown(d.Collection.OfKind(k.ID), k.Object)
		case card.Drawing != nil:
			card.Count = aDrawing
		default:
			card.Count = card.Shows
		}
		if k.Object == "" {
			page.Told = "No number means no museum object of that kind here."
		}
		page.Of = append(page.Of, card)
	}
	if f.ID == Brushes {
		page.Told = "What holds or rests a brush is among the tools of the desk."
	}
	page.Loose, page.Many = d.loose(f)
	return page
}

// loose is the card of the objects of a family whose record does not tell their kind; many says
// that it stands for more than one.
func (d *Desk) loose(f *collection.Family) (card SortCard, many bool) {
	of := d.Collection.OfNoKind(f.ID)
	if len(of) == 0 {
		return SortCard{}, false
	}
	shown := of[max(0, slices.IndexFunc(of, func(o *collection.Object) bool { return o.ID == f.Object }))]
	card = SortCard{At: d.Collection.Objects.Place(shown.ID), Object: shown.ID, Name: shown.Name, Count: d.objectsShown(of, shown.ID)}
	if many = len(of) > 1; many {
		card.Name = "Kind not recorded"
	}
	return card, many
}

// everyOne is the button to some objects: empty for none.
func everyOne(n int) string {
	switch n {
	case 0:
		return ""
	case 1:
		return "See the one object"
	}
	return "All " + atlas.HowMany(n, "object")
}

// KindPage is one kind of instrument (FR-021). Shown is the object in the photograph; its ID is
// empty where none is held, when Like shows what the kind looks like (FR-022). Others are the objects beside it and Here says how many there
// are of the kind.
type KindPage struct {
	ID     string
	Shown  ObjectCard
	Like   Likeness
	Facts  []atlas.Row
	Words  []string
	Others []ObjectCard
	Here   string
	Also   []string // the ways to what is joined to it
	All    string   // the button to every object of it; empty where it has none
	Reads  bool     // there is an article about it
}

// noWords is said of a kind that no source has a free sentence about.
const noWords = "No source here has words about it."

// TheKind is that page.
func (d *Desk) TheKind() KindPage {
	k := d.kind()
	fact := func(label, value string) atlas.Row { return atlas.Plain(label, cmp.Or(value, NotKnown)) }
	page := KindPage{ID: k.ID, Like: d.likeness(k), Reads: k.Article != "", Facts: []atlas.Row{fact("How it marks", k.Marks), fact("Ink", k.Ink), fact("Written on", k.On)}}
	for _, w := range k.Words {
		page.Words = append(page.Words, w.Sentences...)
	}
	if len(page.Words) == 0 {
		page.Words = []string{noWords}
	}
	mine := d.Collection.OfKind(k.ID)
	page.All, page.Here = everyOne(len(mine)), atlas.HowMany(len(mine), "object")+" of this kind here"
	for _, o := range mine {
		if o.ID == k.Object {
			page.Shown = d.objectCard(o)
		} else {
			page.Others = append(page.Others, d.objectCard(o))
		}
	}
	page.Also = d.waysFromKind(k).Names()
	return page
}

// waysFromKind are its mechanisms, its people, its inks, then its surfaces.
func (d *Desk) waysFromKind(k *collection.Kind) (out atlas.Ways) {
	for _, id := range k.Mechanisms {
		out = append(out, atlas.Way{Name: d.Mechanisms.One(id).Name, See: func() { d.SeeMechanism(id) }})
	}
	for _, m := range d.Makers.Where(func(m *makers.Maker) bool { return slices.Contains(m.Kinds, k.ID) }) {
		out = append(out, atlas.Way{Name: m.Name, See: func() { d.SeeMaker(m.ID) }})
	}
	for _, id := range k.Inks {
		out = append(out, atlas.Way{Name: d.Inks.One(id).Title, See: func() { d.SeeInk(id) }})
	}
	for _, id := range k.Surfaces {
		out = append(out, atlas.Way{Name: d.Surfaces.One(id).Title, See: func() { d.SeeSurface(id) }})
	}
	return out
}

// SeeFromKind opens the way in place i of the kind showing.
func (d *Desk) SeeFromKind(i int) { d.waysFromKind(d.kind())[i].See() }

// kindCredits credit the words and the photograph of a kind's page (FR-003).
func (d *Desk) kindCredits() string {
	k := d.kind()
	said := "Words: " + cmp.Or(credits.Line(k.Words), "none") + "."
	if o := d.Collection.Objects.One(k.Object); o != nil && o.Picture != nil {
		said += " " + credits.Picture("Photograph", o.Picture)
	}
	if o := d.likeness(k); o.Of != "" {
		said += " " + credits.Picture("Photograph", k.Picture)
	}
	return said
}

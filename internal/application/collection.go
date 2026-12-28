package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"

	"scribarium/internal/domain/collection"
)

// CollectionView is a page of this subject. What is kept has its number, so a new one goes at
// the end.
type CollectionView int

const (
	Families CollectionView = iota
	OneFamily
	OneKind
	AllObjects // by date, those of a Listing
	Choosing   // what they are chosen by
	OneObject
	SideBySide
	PickObject // asks which object stands beside the others
	WhereMade  // on maps, with a list beside them
	collectionViews
)

// MostBeside is how many objects stand side by side.
const MostBeside = 3

// CollectionAt is where the reader is in the collection. Family, Kind and Object are the IDs of
// those last looked at; Beside those side by side, empty for none; Place is the one that another
// is being picked for. Choice is what the objects are chosen by and Among which of them the list
// has. Land is the code of the country whose objects are listed beside the maps; OffMap says that
// those of no country are; with neither the countries themselves are.
type CollectionAt struct {
	View                 CollectionView
	Family, Kind, Object string
	Beside               [MostBeside]string
	Place                int
	Choice               Choice
	Among                Among
	Land                 string
	OffMap               bool
}

// with is at gone to the page from is on: what that page does not show stays as the reader left
// it (FR-009).
func (at CollectionAt) with(from CollectionAt) CollectionAt {
	at.View = from.View
	switch from.View {
	case OneFamily:
		at.Family = from.Family
	case OneKind:
		at.Kind = from.Kind
	case OneObject:
		at.Object = from.Object
	case SideBySide, PickObject:
		at.Beside, at.Place = from.Beside, from.Place
	case AllObjects:
		if at.Among = from.Among; from.Among.Listing == TheChosen {
			at.Choice = from.Choice
		}
	case Choosing:
		at.Choice = from.Choice
	case WhereMade:
		at.Land, at.OffMap = from.Land, from.OffMap
	}
	return at
}

// collectionTopic is the desk as this subject uses it.
type collectionTopic struct{ ofSubject }

func (t collectionTopic) at() *CollectionAt { return &t.page.Collection }

func (t collectionTopic) Heading() string {
	switch t.at().View {
	case OneFamily:
		return t.family().Whole
	case OneKind:
		return t.kind().Name
	case AllObjects:
		return "Objects by date"
	case Choosing:
		return "Choose"
	}
	return Collection.String()
}

func (t collectionTopic) Basis() string { return sourced }

func (t collectionTopic) Credits() string {
	switch t.at().View {
	case OneKind:
		return t.kindCredits()
	case AllObjects:
		return "Names and dates: each museum's record." + creditedThere
	case Choosing:
		return "Dates and museums: each museum's record. Families and parts of the world: set for this app."
	}
	return "Kinds: " + credits.Wikipedia + ". A tap on a photograph leads to its credit."
}

func (t collectionTopic) Reading() string {
	if t.at().View == OneKind {
		return t.kind().Article
	}
	return ""
}

func (t collectionTopic) Mend(p *Page) {
	at, all := &p.Collection, t.Desk.Collection
	there := at.View >= 0 && at.View < collectionViews
	switch at.View {
	case OneFamily:
		there = all.Families.One(at.Family) != nil
	case OneKind:
		there = all.Kinds.One(at.Kind) != nil
	case OneObject:
		there = all.Objects.One(at.Object) != nil
	}
	if !there {
		at.View = Families
	}
	at.Choice, at.Among = t.mendedChoice(at.Choice), t.mendedAmong(at.Among)
	t.mendBeside(at)
	t.mendWhere(at)
}

func (t collectionTopic) Enter() { t.at().View = Families }

// Lead goes from a kind to its family, from an object and from the choices to the list, from
// everything else to the families.
func (t collectionTopic) Lead() {
	switch at := t.at(); at.View {
	case OneKind:
		at.View, at.Family = OneFamily, t.kind().Family
	case Choosing, OneObject:
		at.View = AllObjects
	default:
		at.View = Families
	}
}

// Step goes round the families; from a kind round all the kinds, family by family.
func (t collectionTopic) Step(n int) {
	switch at := t.at(); at.View {
	case OneFamily:
		at.Family = t.Desk.Collection.Families.Beside(at.Family, n)
	case OneKind:
		var all []string
		here := 0
		for _, f := range t.Desk.Collection.Families.All() {
			for _, k := range t.Desk.Collection.KindsOf(f.ID) {
				if k.ID == at.Kind {
					here = len(all)
				}
				all = append(all, k.ID)
			}
		}
		at.Kind = all[(here+n+len(all))%len(all)]
	}
}

func (t collectionTopic) Called() string {
	switch at := t.at(); at.View {
	case AllObjects:
		if said := t.inWords(at.Among, at.Choice); said != "" {
			return "Objects: " + said
		}
	case Choosing:
		return "Choosing objects"
	}
	return t.Heading()
}

// Matter is the kind; the families and the lists are about no one thing (FR-016).
func (t collectionTopic) Matter() (atlas.Thing, bool) {
	if t.at().View != OneKind {
		return atlas.Thing{}, false
	}
	k := t.kind()
	return atlas.Thing{Key: "kind/" + k.ID, Name: k.Name, Sort: "Kind of instrument"}, true
}

// Entries are the families, each with its kinds by every name they go by, the countries objects
// were made in, then the objects
// (FR-014).
func (t collectionTopic) Entries() (all []atlas.Findable[Page]) {
	for _, f := range t.Desk.Collection.Families.All() {
		kinds := t.Desk.Collection.KindsOf(f.ID)
		all = append(all, atlas.Findable[Page]{
			Name: f.Whole, Under: "Collection: a family of " + atlas.HowMany(len(kinds), "kind"), Also: []string{f.Name},
			Page: Page{Subject: Collection, Collection: CollectionAt{View: OneFamily, Family: f.ID}},
		})
		for _, k := range kinds {
			all = append(all, atlas.Findable[Page]{
				Name: k.Name, Under: "Collection: a kind of the family " + f.Name, Also: k.Also,
				Page: Page{Subject: Collection, Collection: CollectionAt{View: OneKind, Kind: k.ID}},
			})
		}
	}
	return append(append(all, t.landEntries()...), t.objectEntries()...)
}

// family and kind are those showing.
func (d *Desk) family() *collection.Family {
	return d.Collection.Families.One(d.page.Collection.Family)
}

func (d *Desk) kind() *collection.Kind { return d.Collection.Kinds.One(d.page.Collection.Kind) }

// SeeFamilyAt shows the family in place i of them all, SeeKindAt the kind and SeeObjectAt the
// object, as the pages number them.
func (d *Desk) SeeFamilyAt(i int) { d.SeeFamily(d.Collection.Families.All()[i].ID) }
func (d *Desk) SeeKindAt(i int)   { d.SeeKind(d.Collection.Kinds.All()[i].ID) }
func (d *Desk) SeeObjectAt(i int) { d.SeeObject(d.Collection.Objects.All()[i].ID) }

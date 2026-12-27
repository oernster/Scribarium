package fit

import (
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"scribarium/internal/application"
	"scribarium/internal/domain/collection"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/paint"
)

// spots are the places of a page that ask for act.
func spots(d atlas.Drawn, act atlas.Act) (n int) {
	for _, s := range d.Spots {
		if s.Act == act {
			n++
		}
	}
	return n
}

// FR-020: the families and every family with its kinds hold their words, whose letters the font
// has; each photograph, each family and each kind has its place.
func TestCollectionFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Collection)
		of := r.TheCollection()
		d := r.p.Collection(r.Head(), of)
		r.Fits("collection", d)
		if got := spots(d, paint.CollectionFamily); got != len(of.Of) {
			r.Errorf("%d families have a place", got)
		}
		for _, f := range r.Collection.Families.All() {
			r.SeeFamily(f.ID)
			of := r.TheFamily()
			r.Letters(f.ID, f.Whole+f.Marks+of.Told)
			d := r.p.Family(r.Head(), of)
			r.Fits(f.ID, d)
			if got := spots(d, paint.CollectionKind); got != len(of.Of) {
				r.Errorf("%s has places for %d of its %d kinds", f.ID, got, len(of.Of))
			}
			if got := spots(d, paint.CollectionObject); (got > 0) != (of.Loose.Name != "" && !of.Many) {
				r.Errorf("%s has places for %d objects of no kind", f.ID, got)
			}
		}
	})
}

// kindParts is how many parts the kinds of each layout are laid out in at once.
const kindParts = 2

// FR-021, FR-022: every kind holds its words, has a way to all it is joined to and to its article;
// a photograph keeps some room.
func TestEveryKindFits(t *testing.T) {
	parted(t, kindParts, func(r rig, part int) {
		for i, k := range r.Collection.Kinds.All() {
			if i%kindParts != part {
				continue
			}
			r.SeeKind(k.ID)
			of := r.TheKind()
			for _, w := range append(of.Words, k.Name, k.Marks, k.Ink, k.On) {
				r.Letters(k.ID, w)
			}
			for _, says := range atlaskit.Coming {
				d := r.p.Kind(r.Head(), of, says)
				r.Fits(k.ID, d)
				if got := spots(d, paint.CollectionWay); got != len(of.Also) {
					r.Errorf("%s has %d of its %d ways", k.ID, got, len(of.Also))
				}
				if got := spots(d, paint.CollectionObject); (got > 0) != (of.Shown.ID != "") {
					r.Errorf("%s has places for %d objects", k.ID, got)
				}
			}
		}
	})
}

// FR-023: 158 objects fill 14 pages of twelve, each once; a page opened from an object is the
// one with it. The lists of a part of them say which they are and hold their words too.
func TestEveryListOfObjectsFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeObjects(application.EveryObject)
		of := r.TheObjects()
		for _, c := range of.Of {
			r.Letters(c.ID, c.Name+c.Date+c.Museum)
		}
		seen, pages := map[int]int{}, 0
		r.EachPage("every object", func(page int) atlas.Drawn {
			d := r.p.Objects(r.Head(), of, page)
			pages++
			for _, s := range d.Spots {
				if s.Act == paint.CollectionObject {
					seen[s.At]++
				}
			}
			return d
		})
		if pages != 14 || len(seen) != 158 {
			r.Errorf("%d objects stand on %d pages", len(seen), pages)
		}
		for at, n := range seen {
			if n != 1 {
				r.Errorf("object %d stands %d times", at, n)
			}
		}
		const some = 100
		r.SeeObjectAt(some)
		r.First()
		there := false
		for _, s := range r.p.Objects(r.Head(), r.TheObjects(), loop.LastLookedAt).Spots {
			there = there || s.Act == paint.CollectionObject && s.At == some
		}
		if !there {
			r.Errorf("the list does not open at the object last looked at")
		}
		list := func(what string, l application.Listing) {
			r.SeeObjects(l)
			of := r.TheObjects()
			if len(of.Of) == 0 {
				return // no button leads to it
			}
			r.EachPage(what, func(page int) atlas.Drawn { return r.p.Objects(r.Head(), of, page) })
		}
		list("in no family", application.OfNoFamily)
		for _, f := range r.Collection.Families.All() {
			r.SeeFamily(f.ID)
			list(f.ID, application.OfAFamily)
			if r.TheFamily().Many {
				list(f.ID, application.OfNoKind)
			}
		}
		for _, k := range r.Collection.Kinds.All() {
			r.SeeKind(k.ID)
			list(k.ID, application.OfAKind)
		}
	})
}

// FR-024: every family, part of the world and century has its place, every museum one on the pages
// after the first; both hold their words with nothing taken and with everything.
func TestTheChoicesFit(t *testing.T) {
	over(t, func(r rig) {
		r.StartChoosing()
		for _, taken := range []bool{false, true} {
			of := r.TheChoices()
			d := r.p.ChooseObjects(r.Head(), of, 0)
			for part, all := range of.Of {
				if got := spots(d, paint.ChooseFamily+atlas.Act(part)); got != len(all) && application.Part(part) != application.ByMuseum {
					r.Errorf("%d of the %d choices of part %d have a place", got, len(all), part)
				}
			}
			museums := map[int]bool{}
			r.EachPage("the choices", func(page int) atlas.Drawn {
				d := r.p.ChooseObjects(r.Head(), of, page)
				for _, s := range d.Spots {
					if s.Act == paint.ChooseMuseum {
						museums[s.At] = true
					}
				}
				return d
			})
			if all := len(of.Of[application.ByMuseum]); len(museums) != all {
				r.Errorf("%d of the %d museums have a place", len(museums), all)
			}
			if taken {
				break
			}
			for part, all := range of.Of {
				for _, o := range all {
					r.Choose(application.Part(part), o.At)
				}
			}
		}
	})
}

// FR-024, FR-025: a list of every single choice and of any two under one heading says which it is;
// one of a choice under each that fits nothing says so.
func TestEveryChosenListFits(t *testing.T) {
	over(t, func(r rig) {
		draw := func(what string) {
			r.SeeObjects(application.TheChosen)
			r.Fits(what, r.p.Objects(r.Head(), r.TheObjects(), 0))
		}
		all := r.TheChoices().Of
		for part, of := range all {
			for i := range of {
				r.ClearChoices()
				r.Choose(application.Part(part), i)
				draw(of[i].Name)
				r.Choose(application.Part(part), (i+1)%len(of))
				draw(of[i].Name + " and the next")
			}
		}
		longest := func(part int) (at int) {
			for i, o := range all[part] {
				if len(o.Name) > len(all[part][at].Name) {
					at = i
				}
			}
			return at
		}
		r.ClearChoices()
		for part := range all {
			at := longest(part)
			r.Choose(application.Part(part), at)
			r.Choose(application.Part(part), (at+1)%len(all[part]))
		}
		draw("the longest names")
	})
}

// FR-020: however many kinds a family had, up to more than any has, they stand on the page apart
// from one another.
func TestAnyNumberOfKinds(t *testing.T) {
	t.Parallel()
	const most = 24
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		for n := range most {
			at, beside := g.KindCards(n)
			at = append(at, beside)
			for i, r := range at {
				if r.Empty() || r.Max.Y > g.End() || i > 0 && !at[i-1].Intersect(r).Empty() {
					t.Errorf("of %d kinds the card %d is on %v", n, i, r)
				}
			}
		}
	}
}

// FR-027: an object that is no original has the word for that on its card, which leaves its
// photograph less room than that of an original.
func TestANoticeTakesItsRoom(t *testing.T) {
	over(t, func(r rig) {
		for _, o := range r.Collection.Objects.Where(func(o *collection.Object) bool { return o.Notice != "" }) {
			r.SeeObjects(application.EveryObject)
			of := r.TheObjects()
			at := r.Collection.Objects.Place(o.ID)
			of.Of = of.Of[at : at+1]
			with := r.p.Objects(r.Head(), of, 0).Frame.Pix
			of.Of[0].Notice = ""
			if string(with) == string(r.p.Objects(r.Head(), of, 0).Frame.Pix) {
				r.Errorf("%s has no word for what it is", o.ID)
			}
		}
	})
}

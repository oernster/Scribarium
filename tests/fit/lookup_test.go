package fit

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/ui/paint"
)

// FR-104 to FR-109: every page of the makers of each craft holds its rows, in every country and in
// each; each maker is on one of them. So does the choice of a country.
func TestLookupFits(t *testing.T) {
	over(t, func(r rig) {
		r.LookUpPaper()
		for _, craft := range r.TheLookup().Crafts {
			r.LookUpPaper()
			r.PickCraft(craft.At)
			r.ChooseCountry()
			lands := r.TheCountries()
			r.Fits("the countries of "+craft.Name, r.p.Countries(r.Head(), lands))
			for _, land := range lands.Of {
				r.PickCountry(land.At)
				of := r.TheLookup()
				for _, m := range of.Of {
					r.Letters(craft.Name, m.Name+m.Under+m.Shorter)
				}
				var seen []int
				what := craft.Name + ", " + land.Name
				r.EachPage(what, func(page int) atlas.Drawn {
					d := r.p.Lookup(r.Head(), of, page)
					for _, s := range d.Spots {
						if s.Act == paint.OpenLooked {
							seen = append(seen, s.At)
						}
					}
					return d
				})
				slices.Sort(seen)
				if len(slices.Compact(seen)) != land.Count {
					r.Errorf("%s: %d makers stand on its pages, not %d", what, len(seen), land.Count)
				}
			}
		}
	})
}

// FR-110 to FR-112: the page of every maker who is in the lookup alone holds all that is said there,
// whatever is said of the article.
func TestLookedFits(t *testing.T) {
	parted(t, parts, func(r rig, part int) {
		for _, m := range share(r.Desk.Lookup.All(), part) {
			r.SeeMaker(m.ID)
			if !r.OnlyLooked() {
				continue
			}
			of := r.TheLooked()
			r.Letters(m.ID, strings.Join(of.Words, "")+of.Life+of.Role+r.Head().Credit)
			for _, f := range of.Facts {
				r.Letters(m.ID, f.Value)
			}
			for _, says := range atlaskit.Coming {
				r.Fits(m.ID, r.p.Looked(r.Head(), of, says))
			}
			if d := r.p.Looked(r.Head(), of, ""); len(of.Near) > 0 && !slices.ContainsFunc(d.Spots, func(s atlas.Spot) bool { return s.Act == paint.OpenNear }) {
				r.Errorf("%s has no room for a firm founded near then", m.ID)
			}
		}
	})
}

// FR-106, FR-107: a letter shows the page on which it starts; a list that stands on one page has no
// letters and nothing to turn.
func TestTheLettersOfTheLookup(t *testing.T) {
	over(t, func(r rig) {
		turns := func(d atlas.Drawn) (at []int) {
			for _, s := range d.Spots {
				if s.Act == atlas.Turn {
					at = append(at, s.At)
				}
			}
			return at
		}
		r.LookUpPaper()
		of := r.TheLookup()
		each := 0
		for _, s := range r.p.Lookup(r.Head(), of, 0).Spots {
			if s.Act == paint.OpenLooked {
				each++
			}
		}
		of.Last = -1
		all := turns(r.p.Lookup(r.Head(), of, 0))
		for i, m := range of.Of {
			if i > 0 && of.Of[i-1].Letter != m.Letter && !slices.Contains(all, i/each) {
				r.Errorf("%s leads to no page: its first stands on %d of %v", m.Letter, i/each, all)
			}
		}
		r.InCountry("Germany")
		if got := turns(r.p.Lookup(r.Head(), r.TheLookup(), 0)); len(got) > 0 {
			r.Errorf("one page turns to %v", got)
		}
	})
}

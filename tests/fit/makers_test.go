package fit

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// FR-050: every page of the list holds its cards; each maker is on one of them.
func TestMakersFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Makers)
		of := r.TheMakers()
		for _, m := range of.Of {
			r.Letters(m.ID, m.Name+m.Life+m.Role+m.Unlike)
		}
		var seen []int
		r.EachPage("makers", func(page int) atlas.Drawn {
			d := r.p.Makers(r.Head(), of, page)
			for _, s := range d.Spots {
				if s.Act == paint.OpenMaker {
					seen = append(seen, s.At)
				}
			}
			return d
		})
		if len(seen) != len(of.Of) || !slices.IsSorted(seen) {
			r.Errorf("the pages have the makers %v", seen)
		}
	})
}

// FR-051 to FR-054: every maker's page holds the sentences that must stand there with everything
// joined to them, whatever is said of the article.
func TestMakerFits(t *testing.T) {
	parted(t, parts, func(r rig, part int) {
		for _, m := range share(r.Desk.Makers.All(), part) {
			r.SeeMaker(m.ID)
			of := r.TheMaker()
			r.Letters(m.ID, strings.Join(of.Words, "")+of.ShownBy+r.Head().Credit)
			for _, says := range atlaskit.Coming {
				r.Fits(m.ID, r.p.Maker(r.Head(), of, says))
			}
		}
	})
}

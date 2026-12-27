package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// FR-063: both pages of the list hold their words; every principle stands in a cell of one that
// leads to it.
func TestScienceFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Science)
		of, seen := r.TheScience(), map[int]int{}
		r.EachPage("science", func(page int) atlas.Drawn {
			d := r.p.Science(r.Head(), of, page)
			for _, s := range d.Spots {
				if s.Act == paint.SeePrinciple {
					seen[s.At]++
				}
			}
			return d
		})
		for i, p := range r.Science.All() {
			r.Letters("the list", p.Title)
			if seen[i] != 1 {
				r.Errorf("%s stands in %d cells", p.Title, seen[i])
			}
		}
	})
}

// FR-064, FR-012: the page of every principle holds its sentences, its formula and what it leads
// to, whatever is said of its article.
func TestEveryPrincipleFits(t *testing.T) {
	const parts = 4
	parted(t, parts, func(r rig, part int) {
		for i, p := range r.Science.All() {
			if i%parts != part {
				continue
			}
			r.SeePrinciple(p.ID)
			of := r.ThePrinciple()
			r.Letters(p.Title, strings.Join(append(of.Told, of.Also...), ""))
			if f := of.Formula; f != nil {
				r.Letters(p.Title, f.Left+f.Up+f.Down)
				for _, l := range f.Letters {
					r.Letters(p.Title, l.Letter+l.Means)
				}
			}
			for _, says := range atlaskit.Coming {
				r.Fits(p.Title+" "+says, r.p.Principle(r.Head(), of, says))
			}
		}
	})
}

// FR-065: the chart of the leads holds its words.
func TestTheLeadsFit(t *testing.T) {
	over(t, func(r rig) {
		r.SeePencilGrades()
		of := r.TheLeads()
		r.Letters("the leads", of.Title+of.Note+of.AstraySays+of.Told+of.Care+strings.Join(of.Cares, ""))
		r.Fits("the leads", r.p.Hardness(r.Head(), of))
	})
}

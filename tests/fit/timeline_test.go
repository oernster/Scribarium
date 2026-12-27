package fit

import (
	"testing"

	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
)

// FR-040, FR-041: every page of the lists holds its words, by place and by event, with every line
// of time chosen.
func TestTheTimelineFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Timeline)
		each := func(what string) {
			r.EachPage(what, func(page int) atlas.Drawn { return r.p.Timeline(r.Head(), r.TheTimeline(), page) })
		}
		for _, byEvent := range []bool{false, true} {
			r.LayOut(byEvent)
			each("the timeline")
			for i, l := range r.TheTimeline().Lines {
				r.ChooseLine(i)
				each(l.Name)
			}
		}
	})
}

// FR-042 to FR-044: the page of every moment holds its words, whose letters the font has; so it
// does where its article cannot be read.
func TestEveryMomentFits(t *testing.T) {
	const parts = 2
	parted(t, parts, func(r rig, part int) {
		for i, m := range r.Moments.All() {
			if i%parts != part {
				continue
			}
			r.SeeMoment(m.ID)
			of := r.TheMoment()
			for _, told := range of.Told {
				r.Letters(m.ID, told.Words+told.From)
			}
			r.Letters(m.ID, of.Date+of.Place+m.Label)
			r.Fits(m.ID, r.p.Moment(r.Head(), of, ""))
			if i < parts {
				r.Fits(m.ID+" with no article", r.p.Moment(r.Head(), of, "The article cannot be read now."))
			}
		}
	})
}

package fit

import (
	"testing"

	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
)

// FR-055 to FR-059: the lists of the inks and the page of each hold their words, whose letters the
// font has.
func TestTheInksFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Inks)
		r.EachPage("the inks", func(page int) atlas.Drawn { return r.p.Inks(r.Head(), r.TheInks(), page) })
		for _, i := range r.Inks.All() {
			r.SeeInk(i.ID)
			of := r.TheInk()
			r.Letters(i.ID, of.Tellings[len(of.Tellings)-1]+of.Caption)
			for _, stand := range of.Stands {
				for _, told := range stand.Told {
					r.Letters(i.ID, told.Words)
				}
			}
			r.Fits(i.ID, r.p.Ink(r.Head(), of, ""))
		}
	})
}

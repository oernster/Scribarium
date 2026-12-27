package fit

import (
	"testing"

	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
)

// FR-060 to FR-062: the lists of the surfaces and the page of each hold their words, whose letters
// the font has.
func TestTheSurfacesFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Surfaces)
		r.EachPage("the surfaces", func(page int) atlas.Drawn { return r.p.Surfaces(r.Head(), r.TheSurfaces(), page) })
		for _, s := range r.Surfaces.All() {
			r.SeeSurface(s.ID)
			of := r.TheSurface()
			r.Letters(s.ID, of.Tellings[len(of.Tellings)-1]+of.Caption+of.Under)
			for _, w := range of.Wrote {
				r.Letters(s.ID, w.Name+w.Words)
			}
			r.Fits(s.ID, r.p.Surface(r.Head(), of, ""))
		}
	})
}

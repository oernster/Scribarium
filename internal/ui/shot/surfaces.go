package shot

import (
	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// surfacesShots are the pages of this subject.
func surfacesShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Surfaces)
	add("surfaces", p.Surfaces(d.Head(), d.TheSurfaces(), 0))
	d.SeeSurface("papyrus")
	add("surface", p.Surface(d.Head(), d.TheSurface(), ""))
}

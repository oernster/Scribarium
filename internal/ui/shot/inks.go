package shot

import (
	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// inksShots are the pages of this subject.
func inksShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Inks)
	add("inks", p.Inks(d.Head(), d.TheInks(), 0))
	d.SeeInk("iron-gall")
	add("ink", p.Ink(d.Head(), d.TheInk(), ""))
}

package shot

import (
	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// makersShots are the pages of this subject: the first of the list, the person the approved
// drawings show, a firm and the legend.
func makersShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Makers)
	add("makers", p.Makers(d.Head(), d.TheMakers(), 0))
	for _, of := range []struct{ name, id string }{{"maker", "gray"}, {"firm", "sheaffer"}, {"legend", "meng-tian"}} {
		d.SeeMaker(of.id)
		add(of.name, p.Maker(d.Head(), d.TheMaker(), ""))
	}
}

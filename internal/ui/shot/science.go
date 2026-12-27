package shot

import (
	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// scienceShots are the pages of this subject: both pages of the list, how high a liquid climbs, one
// principle with a formula, one without and the pencil leads.
func scienceShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Science)
	for page, name := range []string{"science", "science-more"} {
		add(name, p.Science(d.Head(), d.TheScience(), page))
	}
	for _, one := range []struct{ name, id string }{{"principle", "capillary-rise"}, {"principle-formula", "stiffness"}, {"principle-words", "feed"}} {
		d.SeePrinciple(one.id)
		add(one.name, p.Principle(d.Head(), d.ThePrinciple(), ""))
	}
	d.SeePencilGrades()
	add("hardness", p.Hardness(d.Head(), d.TheLeads()))
}

package shot

import (
	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// mechanismsShots are the pages of this subject: all of them and the piston filler as the approved
// drawing has it, at its fourth stage.
func mechanismsShots(add adds, p *paint.Painter, d *application.Desk) {
	const toTheFourth = 3
	d.Show(application.Mechanisms)
	add("mechanisms", p.Mechanisms(d.Head(), d.TheMechanisms()))
	d.SeeMechanism("piston_filler")
	d.Move(toTheFourth)
	add("mechanism", p.Mechanism(d.Head(), d.TheMechanism(), ""))
}

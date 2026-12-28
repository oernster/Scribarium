package shot

import (
	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// paperAngle is that at which water meets common copy paper, in degrees.
const paperAngle = 100

// laboratoryShots are the pages of this subject, each experiment as it starts.
func laboratoryShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Laboratory)
	add("laboratory", p.Laboratory(d.Head(), d.TheLaboratory()))
	d.SeeExperiment(application.CapillaryRise)
	add("capillary", p.Capillary(d.Head(), d.TheCapillary()))
	d.SeeExperiment(application.ChannelFlow)
	add("flow", p.Flow(d.Head(), d.TheFlow()))
	d.SeeExperiment(application.StripBending)
	add("bending", p.Bending(d.Head(), d.TheBending()))
	d.SeeExperiment(application.InkSoaking)
	add("soaking", p.Soaking(d.Head(), d.TheSoaking()))
	for d.TheSoaking().Angle < paperAngle {
		d.Change(application.SoakAngleKnob, 1)
	}
	add("soaking-not", p.Soaking(d.Head(), d.TheSoaking()))
	d.ResetExperiment()
	d.SeeExperiment(application.PressureDrag)
	add("pressure", p.Pressing(d.Head(), d.ThePressing()))
	d.SeeExperiment(application.DepthOfColour)
	add("colour", p.Colour(d.Head(), d.TheColour()))
	d.SeeExperiment(application.AgedPaper)
	add("aged", p.Aged(d.Head(), d.TheAged()))
	d.SeeExperiment(application.PenTrace)
	traceShots(add, p, d)
}

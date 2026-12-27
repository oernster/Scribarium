package shot

import (
	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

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
}

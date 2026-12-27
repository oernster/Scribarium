package shot

import (
	"remarkablepro-common/ui/atlas/loop"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// timelineShots are the pages of this subject: the first patent for a ball pen, the page of the
// list that has it and the sorts of event.
func timelineShots(add adds, p *paint.Painter, d *application.Desk) {
	d.SeeMoment("loud-patents-a-rolling-ball-pen")
	add("moment", p.Moment(d.Head(), d.TheMoment(), ""))
	d.Show(application.Timeline)
	add("timeline", p.Timeline(d.Head(), d.TheTimeline(), loop.LastLookedAt))
	const byEvent = true
	d.LayOut(byEvent)
	add("timeline-by-event", p.Timeline(d.Head(), d.TheTimeline(), loop.LastLookedAt))
}

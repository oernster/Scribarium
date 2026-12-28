package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/text"

	"scribarium/internal/domain/moments"
)

// drawnPace is the line of time as it was drawn.
var drawnPace = dates.Pace{
	{From: -3500, To: 500, Step: 500, Share: 22}, {From: 500, To: 1500, Step: 100, Share: 17}, {From: 1500, To: 1800, Step: 50, Share: 15},
	{From: 1800, To: 1900, Step: 20, Share: 17}, {From: 1900, To: 2020, Step: 10, Share: 29},
}

// momentYears are the years of every moment.
func (d *Desk) momentYears() (out []int) {
	for _, m := range d.Moments.All() {
		out = append(out, m.Year)
	}
	return out
}

// TimelinePage is the moments in their order under their lines of time (FR-040, FR-041), each
// line for a part of the world, else for a sort of event where ByEvent says so.
type TimelinePage struct {
	atlas.Times
	ByEvent bool
}

// TheTimeline is that page.
func (d *Desk) TheTimeline() TimelinePage {
	at := d.page.Timeline.TimesAt
	return TimelinePage{Times: d.past().Times(at, drawnPace, text.Capital, momentListed), ByEvent: at.ByEvent}
}

// momentRow is a moment as a list has it, momentListed what that says of it.
func (d *Desk) momentRow(m *moments.Moment) atlas.Happened {
	return d.past().Row(d.page.Timeline.TimesAt, m, momentListed)
}

func momentListed(m *moments.Moment) atlas.Happened {
	return atlas.Happened{Year: m.Year, Date: or(m.Date, NotKnown), Sort: m.Sort, Label: m.Label, Place: or(m.Place, NotKnown)}
}

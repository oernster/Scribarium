package application

import (
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"

	"scribarium/internal/domain/moments"
)

// drawnPace is the line of time as it was drawn.
var drawnPace = dates.Pace{
	{From: -3500, To: 500, Step: 500, Share: 22}, {From: 500, To: 1500, Step: 100, Share: 17}, {From: 1500, To: 1800, Step: 50, Share: 15},
	{From: 1800, To: 1900, Step: 20, Share: 17}, {From: 1900, To: 2020, Step: 10, Share: 29},
}

// capitalised is words with a capital letter at their start.
func capitalised(words string) string {
	_, n := utf8.DecodeRuneInString(words)
	return strings.ToUpper(words[:n]) + words[n:]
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
	at := d.page.Timeline
	page := TimelinePage{Times: atlas.Times{Pace: drawnPace.Holding(d.momentYears())}, ByEvent: at.ByEvent}
	for _, name := range at.lines() {
		l := atlas.TimeLine{Name: capitalised(name), On: name == at.chosen()}
		for _, m := range d.Moments.Where(func(m *moments.Moment) bool { return at.lineOf(m) == name }) {
			l.Years = append(l.Years, m.Year)
		}
		page.Lines = append(page.Lines, l)
	}
	for i, m := range d.momentsChosen() {
		if m.ID == at.Moment {
			page.Chosen = i
		}
		page.Rows = append(page.Rows, d.happened(m))
	}
	return page
}

// happened is a moment as a list has it.
func (d *Desk) happened(m *moments.Moment) atlas.Happened {
	at := d.page.Timeline
	return atlas.Happened{
		At: d.Moments.Place(m.ID), Line: slices.Index(at.lines(), at.lineOf(m)), Year: m.Year,
		Date: or(m.Date, NotKnown), Sort: m.Sort, Label: m.Label, Place: or(m.Place, NotKnown),
	}
}

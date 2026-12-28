package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/text"

	"scribarium/internal/domain/moments"
)

// TimelineView is a page of this subject. What is kept has its number, so a new one goes at the
// end.
type TimelineView int

const (
	AllMoments TimelineView = iota
	OneMoment
	timelineViews
)

// TimelineAt is where the reader is in the past: Moment is the ID of a moment.
type TimelineAt struct {
	View TimelineView
	atlas.TimesAt
}

// timelineTopic is the desk as this subject uses it.
type timelineTopic struct{ ofSubject }

func (t timelineTopic) Basis() string { return sourced }

// one is the moment whose page shows; nil for the page of them all.
func (t timelineTopic) one() *moments.Moment {
	if t.page.Timeline.View != OneMoment {
		return nil
	}
	return t.moment()
}

func (t timelineTopic) Heading() string {
	if m := t.one(); m != nil {
		return m.Label
	}
	return Timeline.String()
}

func (t timelineTopic) Credits() string {
	if m := t.one(); m != nil {
		return t.momentCredit(m)
	}
	return "Dates and words: " + credits.Wikipedia + ". Each moment's page names its own source."
}

func (t timelineTopic) Reading() string {
	if m := t.one(); m != nil {
		return m.Article
	}
	return ""
}

func (t timelineTopic) Mend(p *Page) {
	at := &p.Timeline
	if at.View < 0 || at.View >= timelineViews || at.View == OneMoment && t.Desk.Moments.One(at.Moment) == nil {
		at.View = AllMoments
	}
	t.past().Mend(&at.TimesAt)
}

func (t timelineTopic) Enter() { t.page.Timeline.View = AllMoments }
func (t timelineTopic) Lead()  { t.page.Timeline.View = AllMoments }

// Step goes round the moments chosen; round all of them from one that is not among those.
func (t timelineTopic) Step(n int) {
	if t.one() != nil {
		t.past().Step(&t.page.Timeline.TimesAt, n)
	}
}

func (t timelineTopic) Called() string {
	if chosen := t.page.Timeline.Chosen(); t.one() == nil && chosen != "" {
		return Timeline.String() + ": " + text.Capital(chosen)
	}
	return t.Heading()
}

func (t timelineTopic) Matter() (atlas.Thing, bool) {
	m := t.one()
	if m == nil {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: "moment/" + m.ID, Name: m.Label, Sort: "Moment"}, true
}

func (t timelineTopic) Entries() (all []atlas.Findable[Page]) {
	for _, m := range t.Moments.All() {
		all = append(all, atlas.Findable[Page]{
			Name: m.Label, Under: Timeline.String() + ": " + or(m.Date, NotKnown) + ", " + m.Sort,
			Page: Page{Subject: Timeline, Timeline: TimelineAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: m.ID}}},
		})
	}
	return all
}

func (t timelineTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, m := range t.Moments.All() {
		of = append(of, m.Words...)
		if m.Other != nil {
			of = append(of, m.Other.Words)
		}
	}
	return Timeline.String(), append([]string{
		"Each date stands as its source writes it. On the line a moment stands at one year: that of its date or one about the middle of an age. The line changes its pace where a year is written on it; the pace is written over each part.",
		atlas.AboutTheDots,
		"Each moment has the word for what its source says happened: used, made, invented, patented, sold and so on. None is written for another. The first use told here need not be the first there was.",
		"A patent has the day it was filed and the day it was granted, from the patent itself where that is held. Neither is the day of the invention.",
		"Where two sources give a moment two dates its page shows both. Which is right is not said here.",
		readOnTheDay,
	}, credits.Sources(of)...)
}

// moment is the one last looked at.
func (d *Desk) moment() *moments.Moment { return d.Moments.One(d.page.Timeline.Moment) }

// past is every moment with the lines of time it may stand on.
func (d *Desk) past() atlas.Past[moments.Moment] {
	return atlas.Past[moments.Moment]{
		Of: d.Moments.List, Regions: moments.Regions, Sorts: moments.Sorts,
		On: func(m *moments.Moment) ([]string, string) { return []string{m.Region}, m.Sort },
	}
}

// SeeMomentAt shows the moment in place i of them all.
func (d *Desk) SeeMomentAt(i int) { d.SeeMoment(d.Moments.All()[i].ID) }

// StayAt keeps the list at the moment in place i of them all when its lines change.
func (d *Desk) StayAt(i int) { d.past().StayAt(&d.page.Timeline.TimesAt, i) }

// LayOut lists every moment, with a line of time for each sort of event or for each part of the
// world (FR-040).
func (d *Desk) LayOut(byEvent bool) { d.page.Timeline.LayOut(byEvent) }

// ChooseLine lists the moments of the line of time in place i; all of them again where it was the
// one chosen (FR-041).
func (d *Desk) ChooseLine(i int) { d.past().Choose(&d.page.Timeline.TimesAt, i) }

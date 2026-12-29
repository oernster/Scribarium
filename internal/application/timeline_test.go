package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "scribarium/internal/application"
	"scribarium/internal/domain/moments"
)

const loud = "loud-patents-a-rolling-ball-pen"

// momentsListed counts what a list of the timeline holds, each moment once.
func momentsListed(t *testing.T, p TimelinePage) int {
	t.Helper()
	seen := map[int]bool{}
	for _, r := range p.Rows {
		if seen[r.At] {
			t.Errorf("%s is listed twice", r.Label)
		}
		seen[r.At] = true
		same(t, "the line of "+r.Label, slices.Contains(p.Lines[r.Line].Years, r.Year), true)
	}
	return len(seen)
}

// FR-040: every moment is listed once, in its order, under a line for its part of the world or for
// its sort of event; a date stays as its source writes it.
func TestTheMomentsInTheirOrder(t *testing.T) {
	t.Parallel()
	d := opened()
	all := d.Moments.All()
	d.Show(Timeline)
	for _, byEvent := range []bool{false, true} {
		d.LayOut(byEvent)
		p := d.TheTimeline()
		same(t, "by event", p.ByEvent, byEvent)
		same(t, "how many are listed", momentsListed(t, p), len(all))
		for i, m := range all {
			same(t, "the date of "+m.ID, p.Rows[i].Date == m.Date && p.Rows[i].At == i, true)
		}
	}
	const byEvent = true
	d.LayOut(!byEvent)
	same(t, "lines", len(d.TheTimeline().Lines), len(moments.Regions))
	d.LayOut(byEvent)
	same(t, "lines", len(d.TheTimeline().Lines), len(moments.Sorts))
	same(t, "a line", d.TheTimeline().Lines[3].Name, "Patent filed")
}

// FR-041: a line chosen lists its moments and no other; chosen again it lists them all. The line
// of time holds the year of every moment and goes on without a gap.
func TestALineOfTimeChosen(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	for _, byEvent := range []bool{false, true} {
		d.LayOut(byEvent)
		held := 0
		for i, l := range d.TheTimeline().Lines {
			d.ChooseLine(i)
			p := d.TheTimeline()
			same(t, l.Name+" is on", p.Lines[i].On, true)
			same(t, "what "+l.Name+" lists", momentsListed(t, p), len(l.Years))
			held += len(p.Rows)
			for _, r := range p.Rows {
				same(t, "a line of "+l.Name, r.Line, i)
			}
			d.Keep()
			kept, _ := d.Bookmarks()
			same(t, "its name among the pages kept", kept[0].Name, "Timeline: "+l.Name)
			d.ChooseLine(i)
			same(t, "every moment again", len(d.TheTimeline().Rows), len(d.Moments.All()))
		}
		same(t, "every moment on one line", held, len(d.Moments.All()))
	}
	last := len(d.Moments.All()) - 1
	d.StayAt(last)
	d.LayOut(false)
	page := d.TheTimeline()
	same(t, "the last moment is still the one listed", page.Rows[page.Chosen].At, last)
	pace := page.Pace
	for i := range len(pace) - 1 {
		same(t, "where a part goes on", pace[i].To, pace[i+1].From)
	}
	for _, m := range d.Moments.All() {
		same(t, "the year of "+m.ID, pace[0].From <= m.Year && m.Year <= pace[len(pace)-1].To, true)
	}
}

// FR-040, FR-009: the arrows go round the moments chosen, else round them all; the list opens at
// the one last looked at. What is no longer built in opens the list.
func TestTheArrowsOfAMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	d.Move(1)
	same(t, "the list has nothing to step to", d.Page().Timeline.Moment, "")
	const sharpener = 5 // struck down by a court: one moment
	d.LayOut(true)
	d.ChooseLine(sharpener)
	only := d.TheTimeline().Rows[0]
	d.SeeMomentAt(only.At)
	d.Move(1)
	same(t, "one alone", d.Head().Title, only.Label)
	d.SeeMoment(loud)
	d.Move(1)
	same(t, "one outside the line", d.Page().Timeline.Moment, d.Moments.Beside(loud, 1))
	d.First()
	d.LayOut(false)
	d.SeeMoment(loud)
	d.First()
	same(t, "the row last looked at", d.TheTimeline().Rows[d.TheTimeline().Chosen].At, d.Moments.Place(loud))
	for what, at := range map[string]TimelineAt{
		"a view": {View: -1}, "a view past the last": {View: 9}, "a moment": {View: OneMoment, TimesAt: atlas.TimesAt{Moment: "none"}},
		"a part of the world": {TimesAt: atlas.TimesAt{Region: "none"}}, "a sort": {TimesAt: atlas.TimesAt{Sort: "none", ByEvent: true}}, "a part by event": {TimesAt: atlas.TimesAt{Region: moments.Regions[0], ByEvent: true}},
	} {
		d := opened(Page{Subject: Timeline, Timeline: at})
		d.Return(0)
		p := d.Page().Timeline
		same(t, what+" not built in", p.View == AllMoments && p.Region == "" && p.Sort == "", true)
	}
}

// FR-042: a moment has its date, its place, its sort and its words as the data have them; Loud's
// patent leads to him, to the ballpoint pen and to how it works; its days are in its credit.
func TestOneMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	for i, m := range d.Moments.All() {
		d.SeeMomentAt(i)
		p := d.TheMoment()
		same(t, "the title of "+m.ID, d.Head().Title, m.Label)
		same(t, "the parts of "+m.ID, p.Date == m.Date && p.Sort == m.Sort && p.Year == m.Year, true)
		same(t, "its words", p.Told[0].Words, strings.Join(m.Words[0].Sentences, " "))
		same(t, "a source beside each of more", p.Told[0].From != "", len(p.Told) > 1)
		same(t, "the others", len(p.Near), len(d.Moments.All())-1)
		same(t, "one beside it", max(p.Near[0].At-i, i-p.Near[0].At), 1)
		for j := range p.Also {
			d.SeeMomentAt(i)
			d.FollowMoment(j)
			same(t, m.ID+" leads on to "+p.Also[j], d.Page().Timeline.View == OneMoment && d.Page().Subject == Timeline, false)
		}
	}
	d.SeeMoment(loud)
	p := d.TheMoment()
	same(t, "its ways on", strings.Join(p.Also, ", "), "John J. Loud, Ballpoint pen, How it works")
	same(t, "its credit", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0. Days and drawing: patent US 392,046, public domain.")
	same(t, "its picture", p.Key+": "+p.Caption, loud+": The patent's drawing")
	same(t, "its article", p.Article && d.Article() != "", true)
	d.FollowMoment(0)
	same(t, "the person", d.Page().Makers.View, OneMaker)
}

// FR-043: a moment the data give two dates shows both, each with its own source.
func TestTwoSourcesGiveTwoDates(t *testing.T) {
	t.Parallel()
	d := opened()
	differ := 0
	for _, m := range d.Moments.All() {
		d.SeeMoment(m.ID)
		p := d.TheMoment()
		same(t, m.ID+" has two dates", p.TwoDates, m.Other != nil)
		if m.Other == nil {
			continue
		}
		differ++
		last := p.Told[len(p.Told)-1]
		same(t, "the dates of "+m.ID, p.Told[0].Date == m.Date && last.Date == m.Other.Date && last.Date != m.Date, true)
		same(t, "their sources", p.Told[0].From != "" && last.From != "", true)
	}
	same(t, "some do", differ > 0, true)
}

// FR-044: the sort of every moment is one of the sorts; the day a patent was filed stands apart
// from the day it was granted, which is not known where nothing held gives it. No other sort of
// event has them.
func TestAPatentHasTwoDays(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Moments.All() {
		same(t, "a sort for "+m.ID, slices.Contains(moments.Sorts, m.Sort), true)
		d.SeeMoment(m.ID)
		same(t, "days of "+m.ID, len(d.TheMoment().Days) > 0, m.Sort == "patent filed" || m.Sort == "patent granted")
	}
	for id, want := range map[string][]PatentDay{
		loud:                                  {{"Filed", "4 February 1888", "the day it was asked for"}, {"Granted", "30 October 1888", "the day it was given"}},
		"carbon-paper":                        {{"Filed", "not known", "the day it was asked for"}, {"Granted", "1806", "the year it was given"}},
		"first-patent-for-a-pencil-sharpener": {{"Filed", "1828", "the year it was asked for"}, {"Granted", "not known", "the day it was given"}},
	} {
		d.SeeMoment(id)
		same(t, "the days of "+id, slices.Equal(d.TheMoment().Days, want), true)
	}
}

// FR-004, FR-014, FR-016: a moment is a thing to write notes on under its ID; every one is found;
// what stands behind the page is said.
func TestWhatTheTimelineTells(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	same(t, "the list has a notebook", d.Write() != nil, false)
	d.SeeMoment(loud)
	matterWritten(t, d, "moment/"+loud)
	matterFound(t, d, Timeline, len(d.Moments.All()))
}

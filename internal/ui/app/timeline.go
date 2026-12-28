package app

import (
	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// timelinePainter draws the pages of this subject.
type timelinePainter interface {
	Timeline(h worded.Head, of application.TimelinePage, page int) atlas.Drawn
	FirstListed(of application.TimelinePage, page int) int
	Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn
}

func (a *pages) timeline(p Painter, says string) atlas.Drawn {
	if a.desk.Page().Timeline.View == application.OneMoment {
		return p.Moment(a.desk.Head(), a.desk.TheMoment(), says)
	}
	return p.Timeline(a.desk.Head(), a.desk.TheTimeline(), a.view.page)
}

// timelineTap answers a tap on one of them. A list of other moments opens at the dates of the page
// that was turned to, else at the moment last looked at.
func (a *pages) timelineTap(p Painter, s atlas.Spot) {
	if changes := s.Act == paint.ChooseLine || s.Act == paint.LayOut; changes && a.view.page != loop.LastLookedAt {
		a.desk.StayAt(p.FirstListed(a.desk.TheTimeline(), a.view.page))
	}
	a.Leave()
	switch s.Act {
	case paint.LayOut:
		a.desk.LayOut(s.At == paint.ByEvent)
		a.Turn(loop.LastLookedAt)
	case paint.ChooseLine:
		a.desk.ChooseLine(s.At)
		a.Turn(loop.LastLookedAt)
	case paint.OpenMoment:
		a.desk.SeeMomentAt(s.At)
	case paint.FollowMoment:
		a.desk.FollowMoment(s.At)
	}
}

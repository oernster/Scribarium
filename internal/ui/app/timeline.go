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
	Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn
}

func (a *pages) timeline(p Painter, says string) atlas.Drawn {
	if a.desk.Page().Timeline.View == application.OneMoment {
		return p.Moment(a.desk.Head(), a.desk.TheMoment(), says)
	}
	return p.Timeline(a.desk.Head(), a.desk.TheTimeline(), a.view.page)
}

// timelineTap answers a tap on one of them. A list of other moments opens at the one last looked
// at, else at its start.
func (a *pages) timelineTap(s atlas.Spot) {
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

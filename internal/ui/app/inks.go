package app

import (
	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// inksPainter draws the pages of this subject.
type inksPainter interface {
	Inks(h worded.Head, of application.MatterList, page int) atlas.Drawn
	Ink(h worded.Head, of application.InkPage, says string) atlas.Drawn
}

func (a *pages) inks(p Painter, says string) atlas.Drawn {
	if a.desk.Page().Inks.View == application.OneInk {
		return p.Ink(a.desk.Head(), a.desk.TheInk(), says)
	}
	return p.Inks(a.desk.Head(), a.desk.TheInks(), a.view.page)
}

// inksTap answers a tap on one of them.
func (a *pages) inksTap(s atlas.Spot) {
	a.Leave()
	switch s.Act {
	case paint.OpenInk:
		a.desk.SeeInkAt(s.At)
	case paint.FollowInk:
		a.desk.FollowInk(s.At)
	case paint.LookUpInk:
		a.desk.LookUpInk()
	}
}

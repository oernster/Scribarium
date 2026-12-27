package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// makersPainter draws the pages of this subject.
type makersPainter interface {
	Makers(h worded.Head, of application.MakersPage, page int) atlas.Drawn
	Maker(h worded.Head, of application.MakerPage, says string) atlas.Drawn
}

func (a *pages) makers(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	if a.desk.Page().Makers.View == application.OneMaker {
		return p.Maker(h, a.desk.TheMaker(), says)
	}
	return p.Makers(h, a.desk.TheMakers(), a.view.page)
}

// makersTap answers a tap on one of them. What it leads to opens at its first page.
func (a *pages) makersTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Turn(0)
	switch s.Act {
	case paint.OpenMaker:
		a.desk.SeeMaker(a.desk.TheMakers().Of[s.At].ID)
	case paint.OpenMade:
		a.desk.SeeObject(a.desk.TheMaker().Objects[s.At].ID)
	case paint.OpenTheirMoment:
		a.desk.SeeMoment(a.desk.TheMaker().Moments[s.At].ID)
	case paint.MakerLeadsOn:
		a.desk.SeeFromMaker(s.At)
	}
}

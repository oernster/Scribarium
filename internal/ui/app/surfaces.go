package app

import (
	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// surfacesPainter draws the pages of this subject.
type surfacesPainter interface {
	Surfaces(h worded.Head, of application.MatterList, page int) atlas.Drawn
	Surface(h worded.Head, of application.SurfacePage, says string) atlas.Drawn
}

func (a *pages) surfaces(p Painter, says string) atlas.Drawn {
	if a.desk.Page().Surfaces.View == application.OneSurface {
		return p.Surface(a.desk.Head(), a.desk.TheSurface(), says)
	}
	return p.Surfaces(a.desk.Head(), a.desk.TheSurfaces(), a.view.page)
}

// surfacesTap answers a tap on one of them.
func (a *pages) surfacesTap(s atlas.Spot) {
	a.Leave()
	switch s.Act {
	case paint.OpenSurface:
		a.desk.SeeSurfaceAt(s.At)
	case paint.OpenWriter:
		a.desk.SeeWriter(s.At)
	case paint.FollowSurface:
		a.desk.FollowSurface(s.At)
	case paint.LookUpPaper:
		a.desk.LookUpPaper()
	}
}

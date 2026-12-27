package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// sciencePainter draws the pages of this subject.
type sciencePainter interface {
	Science(h worded.Head, of application.SciencePage, page int) atlas.Drawn
	Principle(h worded.Head, of application.PrinciplePage, says string) atlas.Drawn
	Hardness(h worded.Head, of application.LeadsPage) atlas.Drawn
}

// science is the page showing: of the list that with the principle last looked at, until the reader
// turns to another.
func (a *pages) science(p Painter, says string) atlas.Drawn {
	switch h := a.desk.Head(); a.desk.Page().Science.View {
	case application.OnePrinciple:
		return p.Principle(h, a.desk.ThePrinciple(), says)
	case application.PencilGrades:
		return p.Hardness(h, a.desk.TheLeads())
	default:
		page := -1
		if a.view.turned {
			page = a.view.page
		}
		return p.Science(h, a.desk.TheScience(), page)
	}
}

// scienceTap answers a tap on one of them. Each leads to another page.
func (a *pages) scienceTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.SeePrinciple:
		a.desk.SeePrincipleAt(s.At)
	case paint.SeePencilGrades:
		a.desk.SeePencilGrades()
	case paint.FollowPrinciple:
		a.desk.FollowPrinciple(s.At)
	case paint.TryIt:
		a.desk.TryIt()
	case paint.FollowLeads:
		a.desk.FollowLeads(s.At)
	}
}

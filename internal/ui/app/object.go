package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// objectPainter draws an object's page, the objects side by side and those to pick from.
type objectPainter interface {
	Object(h worded.Head, of application.ObjectPage) atlas.Drawn
	Compare(h worded.Head, of application.ComparePage) atlas.Drawn
	Pick(h worded.Head, of application.PickPage, page int) atlas.Drawn
}

// objectView is what of those pages the desk does not keep: the question asked of the objects
// side by side.
type objectView struct{ asks application.Asking }

func (a *pages) object(p Painter, _ string) atlas.Drawn {
	switch h := a.desk.Head(); a.desk.Page().Collection.View {
	case application.SideBySide:
		return p.Compare(h, a.desk.TheCompare(a.view.object.asks))
	case application.PickObject:
		return p.Pick(h, a.desk.ThePick(), a.view.page)
	default:
		return p.Object(h, a.desk.TheObject())
	}
}

// objectTap answers a tap on one of them. Whatever answers a question lets go of it; what there
// is to pick from opens at the family of what is compared.
func (a *pages) objectTap(_ Painter, s atlas.Spot, _ image.Point) {
	asked := a.view.object.asks
	a.view.object.asks = application.NothingAsked
	a.Turn(0)
	switch s.Act {
	case paint.CompareIt:
		a.desk.StartCompare()
	case paint.ObjectLeadsOn:
		a.desk.SeeFromObject(s.At)
	case paint.ChangeBeside:
		a.view.object.asks = application.WhichChanges
	case paint.TakeOneOut:
		a.view.object.asks = application.WhichGoes
	case paint.BackToBeside:
		a.desk.BackToCompare()
	case paint.AddBeside:
		a.desk.PickFor(application.MostBeside)
	case paint.PickIt:
		a.desk.PickedObject(a.desk.ThePick().ID(s.At))
	case paint.TapBeside:
		switch asked {
		case application.WhichChanges:
			a.desk.PickFor(s.At)
		case application.WhichGoes:
			a.desk.TakeOut(s.At)
		default:
			a.desk.SeeObject(a.desk.TheCompare(asked).Of[s.At].ID)
		}
	}
	if a.desk.Page().Collection.View == application.PickObject {
		a.Turn(loop.LastLookedAt)
	}
}

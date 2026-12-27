package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// collectionPainter draws the pages of this subject.
type collectionPainter interface {
	Collection(h worded.Head, of application.CollectionPage) atlas.Drawn
	Family(h worded.Head, of application.FamilyPage) atlas.Drawn
	Kind(h worded.Head, of application.KindPage, says string) atlas.Drawn
	Objects(h worded.Head, of application.ObjectsPage, page int) atlas.Drawn
	ChooseObjects(h worded.Head, of application.ChoosePage, page int) atlas.Drawn
}

func (a *pages) collection(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Collection.View {
	case application.OneFamily:
		return p.Family(h, a.desk.TheFamily())
	case application.OneKind:
		return p.Kind(h, a.desk.TheKind(), says)
	case application.AllObjects:
		return p.Objects(h, a.desk.TheObjects(), a.view.page)
	case application.Choosing:
		return p.ChooseObjects(h, a.desk.TheChoices(), a.view.page)
	}
	return p.Collection(h, a.desk.TheCollection())
}

// collectionTap answers a tap on one of them. A choice leaves its page as it is; everything else
// opens at the first page of what it leads to.
func (a *pages) collectionTap(_ Painter, s atlas.Spot, _ image.Point) {
	if s.Act >= paint.ChooseFamily && s.Act <= paint.ChooseMuseum {
		a.desk.Choose(application.Part(s.Act-paint.ChooseFamily), s.At)
		return
	}
	a.Leave()
	switch s.Act {
	case paint.CollectionFamily:
		a.desk.SeeFamilyAt(s.At)
	case paint.CollectionKind:
		a.desk.SeeKindAt(s.At)
	case paint.CollectionObject:
		a.desk.SeeObjectAt(s.At)
	case paint.CollectionWay:
		a.desk.SeeFromKind(s.At)
	case paint.CollectionList:
		a.desk.SeeObjects(application.Listing(s.At))
	case paint.ToChoose:
		a.desk.StartChoosing()
	case paint.ClearChoices:
		a.desk.ClearChoices()
	}
}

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
	Lookup(h worded.Head, of application.LookupPage, page int) atlas.Drawn
	Countries(h worded.Head, of application.CountriesPage) atlas.Drawn
	Looked(h worded.Head, of application.LookedPage, says string) atlas.Drawn
}

func (a *pages) makers(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Makers.View {
	case application.OneMaker:
		if a.desk.OnlyLooked() {
			return p.Looked(h, a.desk.TheLooked(), says)
		}
		return p.Maker(h, a.desk.TheMaker(), says)
	case application.LookUp:
		return p.Lookup(h, a.desk.TheLookup(), a.view.page)
	case application.PickLand:
		return p.Countries(h, a.desk.TheCountries())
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
	default:
		a.lookupTap(s)
	}
}

// lookupTap answers a tap on the lookup.
func (a *pages) lookupTap(s atlas.Spot) {
	switch s.Act {
	case paint.OpenLookup:
		a.desk.LookUp()
	case paint.OpenLooked:
		a.desk.SeeLooked(s.At)
	case paint.PickCraft:
		a.desk.PickCraft(s.At)
	case paint.ChooseCountry:
		a.desk.ChooseCountry()
	case paint.PickCountry:
		a.desk.PickCountry(s.At)
	case paint.AnyCountry:
		a.desk.AnyCountry()
	case paint.BackToLookup:
		a.desk.BackToLookup()
	case paint.OpenNear:
		a.desk.SeeNear(s.At)
	case paint.LookedLeadsOn:
		a.desk.SeeFromLooked(s.At)
	}
}

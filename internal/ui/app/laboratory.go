package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

// laboratoryPainter draws the pages of this subject.
type laboratoryPainter interface {
	Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn
	Capillary(h worded.Head, of application.CapillaryPage) atlas.Drawn
	Flow(h worded.Head, of application.FlowPage) atlas.Drawn
	Bending(h worded.Head, of application.BendingPage) atlas.Drawn
	Soaking(h worded.Head, of application.SoakingPage) atlas.Drawn
	Pressing(h worded.Head, of application.PressingPage) atlas.Drawn
	Colour(h worded.Head, of application.ColourPage) atlas.Drawn
	Aged(h worded.Head, of application.AgedPage) atlas.Drawn
	Tracing(h worded.Head, of application.TracePage, written ink.Words) atlas.Drawn
	TraceInk(frame *image.RGBA, w ink.Words, part image.Rectangle)
}

func (a *pages) laboratory(p Painter, _ string) atlas.Drawn {
	switch h := a.desk.Head(); a.desk.Page().Laboratory.View {
	case application.CapillaryRise:
		return p.Capillary(h, a.desk.TheCapillary())
	case application.ChannelFlow:
		return p.Flow(h, a.desk.TheFlow())
	case application.StripBending:
		return p.Bending(h, a.desk.TheBending())
	case application.InkSoaking:
		return p.Soaking(h, a.desk.TheSoaking())
	case application.PressureDrag:
		return p.Pressing(h, a.desk.ThePressing())
	case application.DepthOfColour:
		return p.Colour(h, a.desk.TheColour())
	case application.AgedPaper:
		return p.Aged(h, a.desk.TheAged())
	case application.PenTrace:
		return p.Tracing(h, a.desk.TheTrace(), a.desk.TraceInk())
	default:
		return p.Laboratory(h, a.desk.TheLaboratory())
	}
}

// laboratoryTap answers a tap on one of them.
func (a *pages) laboratoryTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.SeeExperiment:
		a.desk.SeeExperiment(application.LaboratoryView(s.At))
	case paint.StepLess:
		a.desk.Change(application.Knob(s.At), -1)
	case paint.StepMore:
		a.desk.Change(application.Knob(s.At), 1)
	case paint.ResetExperiment:
		a.desk.ResetExperiment()
	case paint.TraceDoes:
		a.desk.TraceTap(application.TraceAct(s.At))
	}
}

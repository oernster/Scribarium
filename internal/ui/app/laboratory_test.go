package app

import (
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

func (p drawn) Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn {
	return p.Said(p.Painter.Laboratory(h, of), "laboratory: %d", len(of.Cards))
}

func (p drawn) Capillary(h worded.Head, of application.CapillaryPage) atlas.Drawn {
	return p.Said(p.Painter.Capillary(h, of), "capillary: %s in %s", of.Height, of.Settings[0].Value)
}

func (p drawn) Flow(h worded.Head, of application.FlowPage) atlas.Drawn {
	return p.Said(p.Painter.Flow(h, of), "flow: %s", of.Rows[0].Value)
}

func (p drawn) Bending(h worded.Head, of application.BendingPage) atlas.Drawn {
	return p.Said(p.Painter.Bending(h, of), "bending: %s", of.Moves)
}

func (p drawn) Soaking(h worded.Head, of application.SoakingPage) atlas.Drawn {
	return p.Said(p.Painter.Soaking(h, of), "soaking: %s %s", of.Refusal.Head, of.Says)
}

func (p drawn) Pressing(h worded.Head, of application.PressingPage) atlas.Drawn {
	return p.Said(p.Painter.Pressing(h, of), "pressing: %s", of.Rows[0].Value)
}

func (p drawn) Colour(h worded.Head, of application.ColourPage) atlas.Drawn {
	return p.Said(p.Painter.Colour(h, of), "colour: %s", of.Through)
}

func (p drawn) Aged(h worded.Head, of application.AgedPage) atlas.Drawn {
	return p.Said(p.Painter.Aged(h, of), "aged: %d", len(of.Papers))
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestLaboratoryOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: 8")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("laboratory: 8")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-070, FR-071: a card opens its experiment, each leads to the others, the arrows change a
// setting and Reset puts it back.
func TestTheExperiments(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: 8")
	r.Does(paint.SeeExperiment, int(application.StripBending))
	r.Sees("bending: 31.25 µm")
	r.Does(paint.StepMore, int(application.ForceKnob))
	r.Sees("bending: 37.5 µm")
	r.Does(paint.ResetExperiment, 0)
	r.Sees("bending: 31.25 µm")
	r.Does(paint.SeeExperiment, int(application.ChannelFlow))
	r.Sees("flow: 0.12272 µL/s")
	r.Does(paint.SeeExperiment, int(application.InkSoaking))
	r.Sees("soaking:  Each step along the pore")
	for range 18 {
		r.Does(paint.StepMore, int(application.SoakAngleKnob))
	}
	r.Sees("soaking: Not drawn in")
	r.Does(paint.SeeExperiment, int(application.CapillaryRise))
	r.Sees("capillary")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("laboratory: 8")
	r.Does(paint.SeeExperiment, int(application.PressureDrag))
	r.Sees("pressing: 5.093 MPa")
	r.Does(paint.SeeExperiment, int(application.DepthOfColour))
	r.Sees("colour: 10%")
	r.Does(paint.StepLess, int(application.DepthKnob))
	r.Sees("colour: 12.589%")
	r.Does(paint.SeeExperiment, int(application.AgedPaper))
	r.Sees("aged: 7")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("laboratory: 8")
}

// FR-008, FR-009: a tube set to 50 µm is still so when the tablet is turned and after the front
// page was shown.
func TestASettingStays(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: 8")
	r.Does(paint.SeeExperiment, int(application.CapillaryRise))
	r.Sees("capillary: 148.62 mm in 100 µm")
	for range 5 {
		r.Does(paint.StepLess, int(application.TubeKnob))
	}
	r.Sees("in 50 µm")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("in 50 µm")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Laboratory))
	r.Sees("laboratory: 8")
	r.Does(paint.SeeExperiment, int(application.CapillaryRise))
	r.Sees("capillary: 297.23 mm in 50 µm")
}

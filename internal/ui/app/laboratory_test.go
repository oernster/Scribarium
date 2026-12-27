package app

import (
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

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestLaboratoryOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: 3")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("laboratory: 3")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-070, FR-071: a card opens its experiment, each leads to the others, the arrows change a
// setting and Reset puts it back.
func TestTheExperiments(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: 3")
	r.Does(paint.SeeExperiment, int(application.StripBending))
	r.Sees("bending: 31.25 µm")
	r.Does(paint.StepMore, int(application.ForceKnob))
	r.Sees("bending: 37.5 µm")
	r.Does(paint.ResetExperiment, 0)
	r.Sees("bending: 31.25 µm")
	r.Does(paint.SeeExperiment, int(application.ChannelFlow))
	r.Sees("flow: 0.12272 µL/s")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("laboratory: 3")
}

// FR-008, FR-009: a tube set to 50 µm is still so when the tablet is turned and after the front
// page was shown.
func TestASettingStays(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: 3")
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
	r.Does(atlas.Open, len(application.Subjects)-1)
	r.Sees("laboratory: 3")
	r.Does(paint.SeeExperiment, int(application.CapillaryRise))
	r.Sees("capillary: 297.23 mm in 50 µm")
}

package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
	"scribarium/testkit"
)

func (p drawn) Surfaces(h worded.Head, of application.MatterList, page int) atlas.Drawn {
	return p.Said(p.Painter.Surfaces(h, of, page), "surfaces: page %d", page)
}

func (p drawn) Surface(h worded.Head, of application.SurfacePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Surface(h, of, says), "surface: %s", h.Title)
}

// FR-001, FR-008, FR-060, FR-061: the subject opens from its tile; papyrus opens from the list,
// stays when the tablet is turned and leads to an ink by a tap.
func TestTheSurfacesOpen(t *testing.T) {
	t.Parallel()
	const carbon = 0
	r := opened(t, application.Surfaces)
	r.Sees("surfaces: page 0")
	r.Does(paint.OpenSurface, testkit.Sources().Surfaces.Place("papyrus"))
	r.Sees("surface: Papyrus")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("surface: Papyrus")
	r.Does(paint.FollowSurface, carbon)
	r.Sees("ink: Carbon ink")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-061: the reed pen opens from the page of papyrus.
func TestWhatWroteOnASurfaceOpens(t *testing.T) {
	t.Parallel()
	const reedPen = 1
	r := opened(t, application.Surfaces)
	r.Sees("surfaces: page 0")
	r.Does(paint.OpenSurface, testkit.Sources().Surfaces.Place("papyrus"))
	r.Sees("surface: Papyrus")
	r.Does(paint.OpenWriter, reedPen)
	r.Sees("kind reed-pen")
}

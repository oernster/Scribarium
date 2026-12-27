package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

func (p drawn) Science(h worded.Head, of application.SciencePage, page int) atlas.Drawn {
	return p.Said(p.Painter.Science(h, of, page), "science from %d, page %d", of.Chosen, page)
}

func (p drawn) Principle(h worded.Head, of application.PrinciplePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Principle(h, of, says), "principle %s: %s", of.ID, says)
}

func (p drawn) Hardness(h worded.Head, of application.LeadsPage) atlas.Drawn {
	return p.Said(p.Painter.Hardness(h, of), "leads: %d", len(of.Bars))
}

// FR-001, FR-008, FR-063: the subject opens from its tile; its list turns to its other page, stays
// on it when the tablet is turned and leads back to the front page.
func TestScienceOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Science)
	r.Sees("science from 0, page -1")
	r.Does(atlas.Turn, 1)
	r.Sees("science from 0, page 1")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("science from 0, page 1")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-064, FR-012, FR-014: a cell opens its principle, the arrows lead to those beside it and the
// inner button to the page of the list it is on.
func TestAPrincipleOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Science)
	r.Sees("science from 0")
	r.Does(paint.SeePrinciple, 0)
	r.Sees("principle capillarity")
	r.Does(atlas.Move, 1)
	r.Sees("principle capillary-rise")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("principle capillary-rise")
	r.Does(paint.FollowPrinciple, 0)
	r.Sees("principle contact-angle")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("science from 0, page -1")
	r.Does(atlas.Turn, 1)
	r.Sees("page 1")
	const last = 34
	r.Does(paint.SeePrinciple, last)
	r.Sees("principle electrophoretic-display")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("science from 1, page -1")
}

// FR-064: the page of how high a liquid climbs leads to that experiment.
func TestAPrincipleLeadsToItsExperiment(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Science)
	r.Sees("science from 0")
	r.Does(paint.SeePrinciple, 1)
	r.Sees("principle capillary-rise")
	r.Does(paint.TryIt, 0)
	r.Sees("capillary: 148.62 mm")
}

// FR-065: the list leads to the leads by their grades, which lead to their principle.
func TestTheLeadsOpen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Science)
	r.Sees("science from 0")
	r.Does(paint.SeePencilGrades, 0)
	r.Sees("leads: 7")
	r.Does(paint.FollowLeads, 0)
	r.Sees("principle pencil-hardness")
}

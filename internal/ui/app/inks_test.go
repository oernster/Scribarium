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

func (p drawn) Inks(h worded.Head, of application.MatterList, page int) atlas.Drawn {
	return p.Said(p.Painter.Inks(h, of, page), "inks: page %d", page)
}

func (p drawn) Ink(h worded.Head, of application.InkPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Ink(h, of, says), "ink: %s", h.Title)
}

// FR-001, FR-008, FR-055, FR-056: the subject opens from its tile and turns its page; a tap on an
// ink opens it, which stays when the tablet is turned; its arrows go to the next one and its ways
// on lead to an instrument.
func TestTheInksOpen(t *testing.T) {
	t.Parallel()
	const instrument = 0
	all := testkit.Sources().Inks
	at := all.Place("iron-gall")
	r := opened(t, application.Inks)
	r.Sees("inks: page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("inks: page 1")
	r.Does(atlas.Turn, 0)
	r.Sees("inks: page 0")
	r.Does(paint.OpenInk, at)
	r.Sees("ink: Iron gall ink")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("ink: Iron gall ink")
	r.Does(atlas.Move, 1)
	r.Sees("ink: " + all.All()[at+1].Title)
	r.Does(atlas.Move, -1)
	r.Sees("ink: Iron gall ink")
	r.Does(paint.FollowInk, instrument)
	r.Sees("kind reed-pen")
}

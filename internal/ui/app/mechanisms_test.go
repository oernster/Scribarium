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

func (p drawn) Mechanisms(h worded.Head, of application.MechanismsPage) atlas.Drawn {
	return p.Said(p.Painter.Mechanisms(h, of), "mechanisms: %d groups", len(of.Groups))
}

func (p drawn) Mechanism(h worded.Head, of application.MechanismPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Mechanism(h, of, says), "mechanism %s, stage %d of %d", of.ID, of.Stage, of.Stages)
}

// placeOf is where a mechanism is among all.
func placeOf(t *testing.T, able func(id string) bool) (at int, id string) {
	t.Helper()
	for i, m := range testkit.Sources().Mechanisms.All() {
		if able(m.ID) {
			return i, m.ID
		}
	}
	t.Skip("there is none in the app")
	return 0, ""
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestMechanismsOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Mechanisms)
	r.Sees("mechanisms: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("mechanisms: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-030, FR-032: a card opens its mechanism; the arrows go from stage to stage and round; the
// foot leads back to the list.
func TestTheStagesOneTapApart(t *testing.T) {
	t.Parallel()
	at, _ := placeOf(t, func(id string) bool { return id == "piston_filler" })
	r := opened(t, application.Mechanisms)
	r.Sees("mechanisms: ")
	r.Does(paint.OpenMechanism, at)
	r.Sees("mechanism piston_filler, stage 1 of 5")
	r.Does(atlas.Move, 1)
	r.Sees("mechanism piston_filler, stage 2 of 5")
	r.Does(atlas.Move, -1)
	r.Sees("mechanism piston_filler, stage 1 of 5")
	r.Does(atlas.Move, -1)
	r.Sees("mechanism piston_filler, stage 5 of 5")
	r.Does(atlas.Move, 1)
	r.Sees("mechanism piston_filler, stage 1 of 5")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("mechanisms: ")
}

// FR-031: a tap on what stands under See also opens it.
func TestAMechanismLeadsToWhatItShows(t *testing.T) {
	t.Parallel()
	at, _ := placeOf(t, func(id string) bool { return id == "piston_filler" })
	r := opened(t, application.Mechanisms)
	r.Sees("mechanisms: ")
	r.Does(paint.OpenMechanism, at)
	r.Sees("mechanism piston_filler, stage 1")
	r.Does(paint.FollowMechanism, 0)
	r.Sees("kind piston")
}

// FR-033: one with a still drawing has no arrow to tap.
func TestAStillHasNoArrows(t *testing.T) {
	t.Parallel()
	at, id := placeOf(t, func(id string) bool { return testkit.Sources().Mechanisms.Drawing(id) == nil })
	r := opened(t, application.Mechanisms)
	r.Sees("mechanisms: ")
	r.Does(paint.OpenMechanism, at)
	r.Sees("mechanism " + id + ", stage 0 of 0")
}

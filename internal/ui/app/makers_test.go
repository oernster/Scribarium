package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
	"scribarium/internal/ui/paint"
)

func (p drawn) Makers(h worded.Head, of application.MakersPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Makers(h, of, page), "makers page %d", page)
}

func (p drawn) Maker(h worded.Head, of application.MakerPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Maker(h, of, says), "maker: %s", of.ID)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestMakersOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Makers)
	r.Sees("makers page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("makers page 0")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// firms is the page with the first of them.
const firms = 2

// FR-050, FR-051: Firms goes to the page with the first of them; a maker's page leads to an object
// they made, to a moment and to a kind; the list comes back at the maker who was showing.
func TestAMakerLeadsOn(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Makers)
	r.Sees("makers page 0")
	r.Does(atlas.Turn, firms)
	r.Sees("makers page 2")
	r.Does(paint.OpenMaker, r.desk().Makers.Place("sheaffer"))
	r.Sees("maker: sheaffer")
	r.Does(paint.OpenMade, 0)
	r.Sees("object: rijksmuseum-ng-698-10")

	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.inFind("elisha", "gray")
	r.Sees("maker: gray")
	r.Does(paint.OpenTheirMoment, 0)
	r.Sees("moment: Gray patents the telautograph")

	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.inFind("elisha", "gray")
	r.Sees("maker: gray")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("makers page -1")
	r.Does(paint.OpenMaker, r.desk().Makers.Place("gray"))
	r.Sees("maker: gray")
	r.Does(paint.MakerLeadsOn, 0)
	r.Sees("kind telautograph")
}

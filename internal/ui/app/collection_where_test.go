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

func (p drawn) Where(h worded.Head, of worded.MadePage, page int) atlas.Drawn {
	return p.Said(p.Painter.Where(h, of, page), "where: %s, page %d", of.Title, page)
}

// FR-008, FR-102: the maps open from the collection; a country opens from the list and from a
// map, an object from the list of its country; each turns with the tablet and leads back.
func TestWhereOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	r.Sees("collection: ")
	r.Does(paint.ToWhere, 0)
	r.Sees("where: Countries: 21, page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("where: Countries: 21, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("where: Countries: 21, page 1")
	r.Does(atlas.Turn, 0)
	r.Sees("where: Countries: 21, page 0")
	r.Does(paint.CollectionLand, 0)
	r.Sees("where: China: 18, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("where: China: 18, page 1")
	r.Does(paint.ToWhere, 1)
	r.Sees("where: Not on the map: 80, page 0")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("collection: ")
	r.Does(paint.ToWhere, 0)
	r.Sees("where: Countries: 21, page 0")
	r.Does(paint.CollectionMap, atlas.TheWorld) // in its middle lies Africa
	r.Sees("where: Countries: 21, page 0")
	r.Does(paint.CollectionMap, atlas.TheNear) // in its middle lies Turkey
	r.Sees("where: Turkey: 1, page 0")
}

// FR-102: an object opened beside the maps leads back to the page of the list it is on.
func TestAnObjectLeadsBackToTheMaps(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	r.Sees("collection: ")
	r.Does(paint.ToWhere, 0)
	r.Sees("where: Countries: 21")
	r.Does(paint.CollectionLand, 0)
	r.Sees("where: China: 18, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("where: China: 18, page 1")
	all := testkit.Sources().Collection
	made := all.MadeIn("CN")
	late := all.Objects.Place(made[len(made)/2].ID) // on the second page
	r.Does(paint.CollectionMade, late)
	r.Sees("object: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("where: China: 18, page -1")
	r.Box(paint.CollectionMade, late)
}

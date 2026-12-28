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

func (p drawn) Lookup(h worded.Head, of application.LookupPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Lookup(h, of, page), "lookup page %d: %s", page, of.Bar)
}

func (p drawn) Countries(h worded.Head, of application.CountriesPage) atlas.Drawn {
	return p.Said(p.Painter.Countries(h, of), "countries")
}

func (p drawn) Looked(h worded.Head, of application.LookedPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Looked(h, of, says), "looked: %s", of.ID)
}

// What the lookup says of paper; the pages below are those of the wide layout.
const paperMakers = "Paper makers: 208, A to Z"

// FR-103 to FR-113: the lookup opens from its button, turns by its letters, narrows to a country
// and back, opens a maker's page, follows what that leads to and comes back at whoever showed.
func TestTheLookupIsUsed(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Makers)
	r.Sees("makers page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("makers page 0")
	r.Does(paint.OpenLookup, 0)
	r.Sees("lookup page 0: " + paperMakers)
	r.Does(atlas.Turn, 4)
	r.Sees("lookup page 4: " + paperMakers)
	r.Does(paint.ChooseCountry, 0)
	r.Sees("countries")
	r.Does(paint.BackToLookup, 0)
	r.Sees("lookup page 0: " + paperMakers)
	r.Does(paint.ChooseCountry, 0)
	r.Sees("countries")
	lands := r.desk().TheCountries().Of
	r.Does(paint.PickCountry, slices.IndexFunc(lands, func(o worded.Option) bool { return o.Name == "Finland" }))
	r.Sees("lookup page 0: Paper makers in Finland: 13, A to Z")
	d := r.desk()
	d.LookUpPaper()
	d.InCountry("Finland")
	at := slices.IndexFunc(d.TheLookup().Of, func(c application.LookedCard) bool { return c.Name == "Frenckell paper mill" })
	r.Does(paint.OpenLooked, at)
	r.Sees("looked: frenckell-paper-mill")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("lookup page -1: Paper makers in Finland: 13, A to Z")
	r.Does(paint.AnyCountry, 0)
	r.Sees("lookup page 0: " + paperMakers)
	r.Does(paint.PickCraft, 1)
	r.Sees("lookup page 0: Ink makers: 31, A to Z")
}

// FR-103, FR-110, FR-111: the surfaces lead to the makers of paper, the inks to those of ink; a
// maker's page leads to a firm founded near then, to the lookup and to the makers of its craft.
func TestTheWaysIntoTheLookup(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Inks)
	r.Sees("inks: page 0")
	r.Does(paint.LookUpInk, 0)
	r.Sees("lookup page 0: Ink makers: 31, A to Z")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Surfaces))
	r.Sees("surfaces: page 0")
	r.Does(paint.LookUpPaper, 0)
	r.Sees("lookup page 0: " + paperMakers)
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.inFind("frenckell", "frenckell-paper-mill")
	r.Sees("looked: frenckell-paper-mill")
	r.Does(paint.OpenNear, 3)
	r.Sees("looked: jarvenoja-mollby-pappersbruk")
	r.Does(paint.LookedLeadsOn, 0)
	r.Sees("lookup page 0: " + paperMakers)
}

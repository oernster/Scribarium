// Package shot draws the app's screens as the tablet shows them, one of each
// in both layouts. They are the pictures in the README and on the project
// site, written by cmd/screenshot; they are also how a change to a screen is
// looked at.
package shot

import (
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/paint"
)

// adds takes a screen by its name.
type adds func(name string, of atlas.Drawn)

// Draw draws the screens over from.
func Draw(from application.Sources, own application.Own, about screens.About, pictures atlas.Pictures, log logging.Logger) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	books := &shots.Notebooks{}
	if err := books.Write("desk-1", page(ink.Black, noteLine, "a present", "filled on a sunny day", "wash it with cold water")); err != nil {
		return nil, err
	}
	var out []shots.Shot
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		p, d := paint.New(g, fonts, about).Showing(pictures), application.Open(from, own, shots.Nowhere[application.Page]{}, books, log)
		add := func(name string, of atlas.Drawn) {
			out = append(out, shots.Of("scribarium", name, g.Layout, of.Frame))
		}
		add("front", p.Front(d.TheFront()))
		for _, draw := range []func(adds, *paint.Painter, *application.Desk){collectionShots, objectShots, mechanismsShots, timelineShots, makersShots, inksShots, surfacesShots, scienceShots, laboratoryShots} {
			draw(add, p, d)
		}
		deskShots(add, p, d, log)
	}
	return out, nil
}

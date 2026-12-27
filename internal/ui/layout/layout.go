// Package layout is where everything sits on the app's screens, in pixels, in each layout: the
// places of the approved drawings. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// Geometry is one layout: what the apps share, then each of this one's pages.
type Geometry struct {
	atlas.Geometry

	Front      []Tile
	Day        Day
	Collection Collection
	Object     Object
	Mechanisms Mechanisms
	Timeline   Timeline
	Makers     Makers
	Inks       Matter
	Surfaces   Matter
	Science    Science
	Laboratory Laboratory
	MyDesk     MyDesk
}

// The two layouts.
var (
	Landscape = of(surface.Landscape)
	Portrait  = of(surface.Portrait)
)

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

func of(l surface.Layout) Geometry {
	g := Geometry{Geometry: atlas.For(l)}
	for _, place := range []func(){g.front, g.collection, g.object, g.mechanisms, g.timeline, g.makers, g.inks, g.surfaces, g.science, g.laboratory, g.myDesk} {
		place()
	}
	return g
}

// edge is how far the pages keep from the sides of the screen.
func (g *Geometry) edge() int {
	if g.Wide() {
		return atlas.Margin
	}
	return atlas.Side
}

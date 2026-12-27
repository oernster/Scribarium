package paint

import (
	"image"
	"image/color"
	"math"
	"slices"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/ui/theme"
)

// The grain of ink and air: how far its marks are from one another, in pixels.
const (
	wideGrain = 22
	fineGrain = 11
)

// within is the sheet drawing on a part of its frame alone.
func (s *sheet) within(r image.Rectangle) *sheet {
	part := *s.Sheet
	part.Img = s.Img.SubImage(r).(*image.RGBA)
	return &sheet{Sheet: &part, g: s.g}
}

// smallWorks draws a stage small in the middle of r.
func (s *sheet) smallWorks(of application.Works, r image.Rectangle) {
	const thick, thin, few, over = 2, 1.2, 6, 2 // many parts have thin lines; over is left for the line round them
	at, in := atlas.PlaceBox(of.Box, r, of.Lying)
	line := thick * 1.0
	if of.Lying && len(of.Parts) > few {
		line = thin
	}
	s.within(in.Inset(-over)).works(of, at, line, fineGrain)
}

// works draws the parts of a stage where their points go, ink and air with their grain.
func (s *sheet) works(of application.Works, at atlas.Placed, line, tile float64) {
	if a := of.Air; a != nil {
		s.grained([][][2]float64{at.Ring([]outlines.Point{{a[0], a[1]}, {a[2], a[1]}, {a[2], a[3]}, {a[0], a[3]}})}, mechanisms.Air, tile, 1)
	}
	for _, p := range of.Parts {
		if p.Kind == mechanisms.Ink || p.Kind == mechanisms.Air {
			for _, shape := range p.Shapes {
				rings := [][][2]float64{at.Ring(shape.Outline)}
				for _, h := range shape.Holes {
					rings = append(rings, at.Ring(h))
				}
				s.grained(rings, p.Kind, tile, 1)
			}
			p.Colour = "" // its line alone is left to draw
		}
		s.Stage(outlines.Stage{Parts: []outlines.Part{p.Part}}, at, line)
	}
}

// grained fills what lies in an odd number of rings with ink or air: ink is a colour with white
// strokes across it, air white with black dots. tile is how far its marks are from one another and
// pixel how large one is, both in the units of the canvas.
func (s *sheet) grained(rings [][][2]float64, what mechanisms.Matter, tile, pixel float64) {
	const stroke, dot = 1.7 / 22, 2.6 / 22 // half a stroke's width and a dot's radius, by the tile
	ground, mark := theme.Air, theme.AirDots
	if what == mechanisms.Ink {
		ground, mark = theme.Ink, theme.InkStrokes
	}
	// deep is how far within a mark a place is.
	deep := func(x, y float64) float64 {
		if what == mechanisms.Ink {
			off := along(x+y+tile/2, tile) - tile/2
			return stroke*tile - math.Abs(off)/math.Sqrt2
		}
		half := tile / 2
		x, y = along(x, tile), along(y, tile)
		if (x < half) != (y < half) {
			return -tile
		}
		return dot*tile - math.Hypot(math.Mod(x, half)-half/2, math.Mod(y, half)-half/2)
	}
	row, edges := math.Inf(-1), []float64(nil)
	s.Paint(canvas.Bounds(slices.Concat(rings...)), func(x, y float64) (color.RGBA, bool) {
		if y != row {
			row, edges = y, crossings(rings, y)
		}
		n, _ := slices.BinarySearch(edges, x)
		if n%2 == 0 {
			return ground, false
		}
		return mixed(ground, mark, deep(x, y)/pixel+.5), true
	})
}

// along is how far into its tile a place is, on either side of the middle of a drawing.
func along(x, tile float64) float64 { return x - math.Floor(x/tile)*tile }

// crossings are where a height crosses the edges of some rings, from the left.
func crossings(rings [][][2]float64, y float64) (out []float64) {
	for _, ring := range rings {
		for i, a := range ring {
			b := ring[(i+1)%len(ring)]
			if (a[1] > y) != (b[1] > y) {
				out = append(out, a[0]+(y-a[1])/(b[1]-a[1])*(b[0]-a[0]))
			}
		}
	}
	slices.Sort(out)
	return out
}

// mixed is a colour with a share of another over it, as at the edge of a line.
func mixed(under, over color.RGBA, share float64) color.RGBA {
	share = min(max(share, 0), 1)
	of := func(a, b uint8) uint8 { return uint8(math.Round(float64(a) + (float64(b)-float64(a))*share)) }
	under.R, under.G, under.B = of(under.R, over.R), of(under.G, over.G), of(under.B, over.B)
	return under
}

// stageOf draws a mechanism at a stage: its parts, what moves and the names, with a part of it
// larger beside it where there is room for that.
func (s *sheet) stageOf(of application.MechanismPage) {
	const line = 3
	m := s.g.Mechanisms
	plate := m.Plate
	if of.Closer != nil {
		plate = m.PlateBeside
	}
	at, _ := atlas.PlaceBox(of.Works.Box, plate, false)
	in := s.within(plate)
	in.works(of.Works, at, line, wideGrain)
	names := s.partsNamed(of, at, plate)
	for _, k := range names {
		s.leads(k)
	}
	for _, a := range of.Arrows {
		in.goes(a, at, atlas.Way{Thick: 9, Head: 26})
	}
	for _, k := range names {
		s.written(k)
	}
	if of.Closer != nil && !s.g.Wide() {
		s.closerIn(of.Closer, m.Frame)
	}
}

// goes draws an arrow in the colour of what moves; a field is drawn as its line.
func (s *sheet) goes(a mechanisms.Arrow, at atlas.Placed, of atlas.Way) {
	line := at.Ring(a.Points)
	switch a.What {
	case mechanisms.OfField:
		s.Dashed(line, 4, atlas.Dashes{On: 12, Off: 9}, theme.Field)
		return
	case mechanisms.OfInk:
		of.Fill = theme.Ink
	case mechanisms.OfAir:
		of.Fill = theme.Air
	default:
		of.Fill = theme.Moves
	}
	s.Way(line, of)
}

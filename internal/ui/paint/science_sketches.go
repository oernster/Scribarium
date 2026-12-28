package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/ui/theme"
)

// The small drawing of a principle is in a box of 260 by 130 whose middle is its nought; the page
// of the principle has the same one larger (FR-064).
const (
	sketchWide = 260
	sketchTall = 130
)

// sketchAt is one in such a drawing.
type sketchAt = [2]float64

// sketches are those drawings by the ID of what they are of.
var sketches = map[string]func(*sheet){}

func init() {
	for _, some := range []map[string]func(*sheet){sketchesOfFlows, sketchesOfBends, sketchesOfDries, sketchesOfLight} {
		for id, draw := range some {
			sketches[id] = draw
		}
	}
}

// sketched draws that of a principle as large as r holds it, at most so many times as large.
func (s *sheet) sketched(id string, r image.Rectangle, most float64) {
	draw, ok := sketches[id]
	if !ok {
		s.Cut = append(s.Cut, "the drawing of "+id)
		return
	}
	on := *s.Sheet
	scale := min(most, float64(r.Dx())/sketchWide, float64(r.Dy())/sketchTall)
	on.Canvas = s.Within(scale, r.Min.Add(r.Size().Div(2)))
	draw(&sheet{Sheet: &on, g: s.g})
}

func (s *sheet) sketchLine(width float64, col color.Color, of ...sketchAt) {
	screens.Strokes(s.Canvas, col, width, of)
}

func (s *sheet) sketchDashes(width float64, of ...sketchAt) {
	const on, off = 10, 8
	screens.Dashed(s.Canvas, of, width, screens.Dashes{On: on, Off: off}, theme.Black)
}

func (s *sheet) sketchShape(fill color.Color, edge float64, of ...sketchAt) {
	edged(s.Canvas, of, fill, edge)
}

// sketchLiquid is a shape of it with a line round it; none where edge is 0.
func (s *sheet) sketchLiquid(edge float64, of ...sketchAt) {
	liquid(s.Canvas, of)
	if edge > 0 {
		s.sketchLine(edge, theme.Black, append(of[:len(of):len(of)], of[0])...)
	}
}

func (s *sheet) sketchDisc(at sketchAt, r float64, fill color.Color, edge float64) {
	s.Disc(at[0], at[1], r+edge/2, theme.Black)
	s.Disc(at[0], at[1], r-edge/2, fill)
}

func (s *sheet) sketchWord(words string, x, y, px int, st canvas.Style) {
	s.Say(words, image.Pt(x, y), px, st, theme.Black, canvas.Middle)
}

// sketchBox is one from its upper left corner.
func sketchBox(x, y, wide, tall float64) points {
	return points{{x, y}, {x + wide, y}, {x + wide, y + tall}, {x, y + tall}}
}

// sketchSkin is a liquid's skin in a tube: a part of a circle that meets the walls at an angle in
// degrees, its middle at y.
func sketchSkin(x, y, r, angle float64) points {
	const right = 90
	big := r / math.Cos(angle*math.Pi/180)
	return atlas.Arc(x, y-big, big, right+(right-angle), angle)
}

// sketchRim is how far the edge of that skin is over its middle.
func sketchRim(r, angle float64) float64 {
	sin, cos := math.Sincos(angle * math.Pi / 180)
	return r * (1 - sin) / cos
}

// glassTube is of glass and stands in a liquid whose level is at foot: the liquid in it stands high over
// that. The glass goes from top down to so far under the level.
type glassTube struct{ x, r, foot, high, angle, top, under, wall float64 }

func (t glassTube) draw(c canvas.Canvas) {
	const least = 4
	top := sketchSkin(t.x, t.foot-t.high, t.r, t.angle)
	liquid(c, append(top[:len(top):len(top)], points{{t.x + t.r, t.foot + t.under}, {t.x - t.r, t.foot + t.under}}...))
	screens.Strokes(c, theme.Black, max(least, t.wall-1), top)
	for _, x := range []float64{t.x - t.r, t.x + t.r} {
		c.Line(x, t.top, x, t.foot+t.under, t.wall, theme.Black)
	}
}

// sketchDrop is one on a flat ground that meets it at an angle in degrees.
func sketchDrop(x, y, half, angle float64) points {
	const up = 270
	big := half / math.Sin(angle*math.Pi/180)
	return atlas.Arc(x, y+big*math.Cos(angle*math.Pi/180), big, up-angle, up+angle)
}

// sketchNib draws one from above, its point down and its tines so far apart.
func (s *sheet) sketchNib(y, scale, apart float64) {
	const edge, hole = 4, 8
	side := func(k float64) points {
		return points{{34 * k * scale, y - 60*scale}, {36 * k * scale, y - 6*scale}, {k * (3*scale + apart), y + 60*scale}}
	}
	left, right := side(-1), side(1)
	slit := sketchAt{0, y - 10*scale}
	s.sketchShape(theme.Brass, edge, left[0], left[1], left[2], slit, right[2], right[1], right[0])
	if apart == 0 {
		s.sketchLine(edge, theme.Black, slit, sketchAt{0, y + 58*scale})
	}
	s.sketchDisc(sketchAt{0, y - 14*scale}, hole*scale, theme.White, edge)
}

// sketchScales are the two of a chart with nothing written at them.
func (s *sheet) sketchScales() {
	const width = 5
	s.sketchLine(width, theme.Black, sketchAt{-92, -60}, sketchAt{-92, 54}, sketchAt{104, 54})
}

// sketchCurve are places along a curve as k goes from 0 to 1.
func sketchCurve(at func(k float64) sketchAt) (out points) {
	const steps = 40
	for i := range steps + 1 {
		out = append(out, at(float64(i)/steps))
	}
	return out
}

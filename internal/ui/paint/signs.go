package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/ui/theme"
)

// points are places on a drawing, one after another.
type points = [][2]float64

// thin is the line round most parts of a sign.
const thin = 4

// curved goes from a to b, drawn toward by: a curve of the second degree. It has a but not b.
func curved(a, by, b [2]float64) (out points) {
	const steps = 12
	for i := range steps {
		k := float64(i) / steps
		one, two, three := (1-k)*(1-k), 2*k*(1-k), k*k
		out = append(out, [2]float64{one*a[0] + two*by[0] + three*b[0], one*a[1] + two*by[1] + three*b[1]})
	}
	return out
}

// round is a part of a circle from one angle to another, in degrees with the page's down.
func round(x, y, r, from, to float64) (out points) {
	const steps = 24
	for i := range steps + 1 {
		sin, cos := math.Sincos((from + (to-from)*float64(i)/steps) * math.Pi / 180)
		out = append(out, [2]float64{x + r*cos, y + r*sin})
	}
	return out
}

// edged is a shape with a line round it.
func edged(c canvas.Canvas, of points, fill color.Color, width float64) {
	c.Polygon(of, fill)
	screens.Strokes(c, theme.Black, width, append(of[:len(of):len(of)], of[0]))
}

// pointed is a line with a head at its end.
func pointed(c canvas.Canvas, a, b [2]float64, width, head float64, col color.Color) {
	long := math.Hypot(b[0]-a[0], b[1]-a[1])
	cos, sin := (b[0]-a[0])/long, (b[1]-a[1])/long
	x, y := b[0]-head*cos, b[1]-head*sin
	c.Line(a[0], a[1], x, y, width, col)
	c.Polygon(points{b, {x - head/2*sin, y + head/2*cos}, {x + head/2*sin, y - head/2*cos}}, col)
}

// liquid fills a shape with it: short strokes tell it from the air.
func liquid(c canvas.Canvas, of points) {
	const wide, tall, long, half = 28, 20, 12, 1.5
	box := canvas.Bounds(of)
	c.Polygon(of, theme.Liquid)
	c.Paint(box, func(x, y float64) (color.RGBA, bool) {
		col, row := math.Mod(x-float64(box.Min.X), wide), math.Mod(y-float64(box.Min.Y), tall)
		on := func(left, middle float64) bool {
			return col >= left && col <= left+long && math.Abs(row-middle) <= half
		}
		return theme.Strokes, (on(2, 5) || on(16, 15)) && inside(of, x, y)
	})
}

// inside says that a place is within a shape.
func inside(of points, x, y float64) (in bool) {
	for i, a := range of {
		b := of[(i+1)%len(of)]
		if (a[1] > y) != (b[1] > y) && x < a[0]+(y-a[1])/(b[1]-a[1])*(b[0]-a[0]) {
			in = !in
		}
	}
	return in
}

// scienceTile shows a liquid in three tubes, higher the narrower they are, beside a ball that
// carries ink to paper.
func (s *sheet) scienceTile(r image.Rectangle) {
	const wide, tall, left, right = 540, 150, 25, 75
	scale := math.Min(float64(r.Dy())/tall, float64(r.Dx())/wide)
	at := func(across int) canvas.Canvas {
		return s.Within(scale, image.Pt(r.Min.X+r.Dx()*across/hundred, r.Min.Y+r.Dy()/2))
	}
	tubes(at(left))
	ball(at(right))
}

// tubes draws three in a basin about the middle of c. The heights are as one over the radii.
func tubes(c canvas.Canvas) {
	const (
		half, level, foot, rim = 110, 40, 65, 22
		wall, line             = 5, 4
		times                  = 792 // a height by its radius
		angle                  = 25.0
		over, under            = 14, 14 // how far a tube goes past the liquid in it and into the basin
	)
	basin := points{{-half, level}, {half, level}, {half, foot}, {-half, foot}}
	liquid(c, basin)
	screens.Strokes(c, theme.Black, wall, points{{-half, rim}, {-half, foot}, {half, foot}, {half, rim}})
	for _, t := range []struct{ x, r float64 }{{-64, 9}, {-8, 18}, {60, 28}} {
		high := times / t.r
		glassTube{x: t.x, r: t.r, foot: level, high: high, angle: angle, top: level - high - sketchRim(t.r, angle) - over, under: under, wall: line}.draw(c)
	}
}

// ball draws that of a pen in its socket on a line of paper about the middle of c.
func ball(c canvas.Canvas) {
	const (
		top, wall, half, neck = -65, 9, 44, 28
		down, radius, edge    = 26, 32, 5
		paper, long           = 62, 110
		turn, head            = 14, 14
	)
	liquid(c, points{{-half, top}, {-half, 0}, {-20, 38}, {20, 38}, {half, 0}, {half, top}})
	for _, side := range []float64{-1, 1} {
		screens.Strokes(c, theme.Black, wall, points{{half * side, top}, {half * side, -2}, {neck * side, 40}})
	}
	c.Disc(0, down, radius+edge/2, theme.Black)
	c.Disc(0, down, radius-edge/2, theme.Grey)
	c.Line(-long, paper, long, paper, edge, theme.Black)
	arc := round(0, down, turn, 150, 390)
	screens.Strokes(c, theme.Black, thin, arc)
	pointed(c, arc[len(arc)-3], arc[len(arc)-1], thin, head, theme.Black)
}

// laboratoryTile shows a liquid that flows through a channel over a strip that is pressed.
func (s *sheet) laboratoryTile(r image.Rectangle) {
	const (
		channelTall, rest, drop, push = 44, 68, 22, 50 // in hundredths
		held, room, thick             = 74, 130, 22
		width, head, aside, over      = 9, 26, 8, 16
		lines                         = 5
	)
	s.channel(share(r, 0, 0, hundred, channelTall), lines, 1)
	from := [2]float64{float64(r.Min.X + held), float64(r.Min.Y + r.Dy()*rest/hundred)}
	end := s.strip(from, float64(r.Dx()-room), thick, float64(r.Dy()*drop/hundred))
	pointed(s.Canvas, [2]float64{end[0] - aside, float64(r.Min.Y + r.Dy()*push/hundred)}, [2]float64{end[0] - aside, end[1] - over}, width, head, theme.Press)
}

// channelWall is how thick the wall of one so high is drawn.
func channelWall(r image.Rectangle) float64 {
	const least, part = 16, .09
	return max(least, float64(r.Dy())*part)
}

// channel draws one cut along its length with so many lines of flow, each as long as the liquid is
// fast there. They go to the left where way is less than 0; there are none where it is 0.
func (s *sheet) channel(r image.Rectangle, lines, way int) {
	const begins, fastest, edges, width, head = .3, .5, 40, 6, 22
	wall := channelWall(r)
	s.Fill(r, theme.Liquid)
	for _, y := range []int{r.Min.Y, r.Max.Y - int(wall)} {
		s.Panel(image.Rect(r.Min.X, y, r.Max.X, y+int(wall)), 0, thin, theme.Grey, theme.Black)
	}
	if way == 0 {
		return
	}
	x, long := float64(r.Min.X)+float64(r.Dx())*begins, float64(r.Dx())*fastest
	if way < 0 {
		x, long = float64(r.Max.X)-float64(r.Dx())*begins, -long
	}
	half, mid := float64(r.Dy())/2-wall, float64(r.Min.Y+r.Max.Y)/2
	to := func(k float64) [2]float64 { return [2]float64{x + long*(1-k*k), mid + k*half} }
	var front points
	for i := range edges + 1 {
		front = append(front, to(-1+2*float64(i)/edges))
	}
	screens.Strokes(s.Canvas, theme.Strokes, width, front, points{{x, mid - half}, {x, mid + half}})
	for i := range lines {
		k := -1 + 2*float64(i+1)/float64(lines+1)
		pointed(s.Canvas, [2]float64{x, mid + k*half}, to(k), width, head, theme.Strokes)
	}
}

// strip draws one that is held at its left end and pressed at its right one, in the true curve of
// an ideal strip. It answers where that end is.
func (s *sheet) strip(from [2]float64, long, thick, drop float64) [2]float64 {
	const (
		wide, tall, lines, apart, slant = 70, 90, 5, 34, 34
		steps, on, off                  = 40, 16, 12
		root, over, rootEdge            = 7, 6, 3
	)
	x, y := from[0], from[1]
	s.Panel(canvas.Bounds(points{{x - wide, y - tall}, {x, y + tall}}), 0, thin, theme.Grey, theme.Black)
	for i := range lines {
		foot := y - 56 + float64(apart*i)
		s.Line(x-wide, foot, x-wide+slant, foot-slant, rootEdge, theme.Black)
	}
	screens.Dashed(s.Canvas, points{{x, y}, {x + long, y}}, thin, screens.Dashes{On: on, Off: off}, theme.Black)
	var upper, lower points
	for i := range steps + 1 {
		k := float64(i) / steps
		down := y + drop*k*k*(3-k)/2
		upper, lower = append(upper, [2]float64{x + long*k, down - thick/2}), append(points{{x + long*k, down + thick/2}}, lower...)
	}
	edged(s.Canvas, append(upper, lower...), theme.Strip, thin)
	s.Panel(canvas.Bounds(points{{x - root, y - thick/2 - over}, {x + root, y + thick/2 + over}}), 0, rootEdge, theme.Held, theme.Black)
	return [2]float64{x + long, y + drop}
}

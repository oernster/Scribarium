package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/theme"
)

// plotted is a chart being drawn: its box and scales, the places of its curve and what words may
// not lie on.
type plotted struct {
	application.Chart
	box   image.Rectangle
	line  points
	taken []image.Rectangle
}

// at is where a point of the chart stands.
func (c *plotted) at(p [2]float64) [2]float64 {
	part := func(v float64, s application.Scale) float64 { return (v - s.From) / (s.To - s.From) }
	return [2]float64{
		float64(c.box.Min.X) + part(p[0], c.Across)*float64(c.box.Dx()),
		float64(c.box.Max.Y) - part(p[1], c.Up)*float64(c.box.Dy()),
	}
}

// chartFrame is the line round a chart.
const chartFrame = 4

// scales draws the title and the scales of a chart.
func (s *sheet) scales(of application.Chart, at layout.Chart) *plotted {
	const (
		grid              = 2
		down, aside, drop = 42, 14, 12
	)
	c := &plotted{Chart: of, box: at.Box}
	title := of.Title
	if of.Short != "" && !s.g.Wide() {
		title = of.Short
	}
	s.Shrunk(title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, canvas.SansBold, canvas.Start, labTitlePx, atlas.LeastPx)
	for _, m := range of.Across.Marks {
		x := int(c.at([2]float64{m.At, of.Up.From})[0])
		s.Fill(image.Rect(x-grid/2, c.box.Min.Y, x+grid/2, c.box.Max.Y), theme.Grid)
		s.Say(m.Label, image.Pt(x, c.box.Max.Y+down), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	for _, m := range of.Up.Marks {
		y := int(c.at([2]float64{of.Across.From, m.At})[1])
		s.Fill(image.Rect(c.box.Min.X, y-grid/2, c.box.Max.X, y+grid/2), theme.Grid)
		s.Shrunk(m.Label, image.Pt(c.box.Min.X-aside, y+drop), c.box.Min.X-aside-aside/2, canvas.Sans, canvas.End, atlas.AxisPx, atlas.LeastPx)
	}
	return c
}

// chart draws a curve over its scales with the points on it. Where the formula does not hold the
// ground is hatched, the curve is dashed and words say so.
func (s *sheet) chart(of application.Chart, at layout.Chart) {
	const whole, broken, on, off = 8, 6, 16, 12
	c := s.scales(of, at)
	s.doubted(c)
	for _, part := range of.Curve {
		var line points
		for _, p := range part.Points {
			line = append(line, c.at(p))
		}
		c.line = append(c.line, line...)
		if part.Doubtful {
			screens.Dashed(s.Canvas, line, broken, screens.Dashes{On: on, Off: off}, theme.Black)
		} else {
			screens.Strokes(s.Canvas, theme.Black, whole, line)
		}
	}
	s.Outline(c.box, chartFrame, theme.Black)
	s.pointsOn(c)
	s.doubtTold(c)
}

// doubtOf is the part of the box where the formula does not hold; empty for none.
func (c *plotted) doubtOf() image.Rectangle {
	d := c.Doubt
	if d.To <= d.From {
		return image.Rectangle{}
	}
	from, to := c.at([2]float64{max(d.From, c.Across.From), 0})[0], c.at([2]float64{min(d.To, c.Across.To), 0})[0]
	return image.Rect(int(from), c.box.Min.Y, int(to), c.box.Max.Y)
}

// doubted hatches it, with a line where it starts or ends within the chart.
func (s *sheet) doubted(c *plotted) {
	const apart, width, edge = 40, 5, 5
	r := c.doubtOf()
	if r.Empty() {
		return
	}
	left, right, foot, high := float64(r.Min.X), float64(r.Max.X), float64(r.Max.Y), float64(r.Dy())
	for from := left - high; from < right; from += apart { // each goes up to the right from the foot
		a, b := max(from, left), min(from+high, right)
		if a < b {
			s.Line(a, foot-(a-from), b, foot-(b-from), width, theme.Grid)
		}
	}
	for _, x := range []float64{left, right} {
		if x > float64(c.box.Min.X) && x < float64(c.box.Max.X) {
			s.Line(x, float64(r.Min.Y), x, foot, edge, theme.Black)
		}
	}
}

// doubtTold says in that part why it is hatched, at its top or its foot, whichever is clear. A
// part that is too narrow says nothing: the page does beside its results.
func (s *sheet) doubtTold(c *plotted) {
	const least, in, over, inside, step, air, up, edge = 250, 20, 26, 12, 44, 20, 40, 3
	r := c.doubtOf()
	if r.Dx() < least {
		return
	}
	room := r.Dx() - in - in
	lines := s.Broken(c.Doubt.Words, room-inside-inside, labWordPx, canvas.Sans)
	high := step*len(lines) + air
	for _, y := range []int{r.Min.Y + over, r.Max.Y - over - high} {
		b := image.Rect(r.Min.X+in, y, r.Max.X-in, y+high)
		if c.meets(b, -1) || c.covers(b) > 0 {
			continue
		}
		s.Panel(b, 0, edge, theme.White, theme.Black)
		for i, l := range lines {
			s.Label(l, image.Pt(b.Min.X+inside, y+up+step*i), room-inside-inside, labWordPx, canvas.Sans, canvas.Start)
		}
		return
	}
}

// labelled is what a point says in its place, named by what stands over it.
type labelled struct {
	application.ChartPoint
	at  [2]float64
	box image.Rectangle
}

// The size of what a point says and how far over it a name stands.
const (
	pointPx   = atlas.KeyPx
	pointName = 44
	pointUp   = 30 // of the letters over their line
	pointLow  = 8  // what they reach below it
)

// pointsOn draws the points of a chart, the reader's own over the others, with what each says.
func (s *sheet) pointsOn(c *plotted) {
	const radius, edge, line = 17, 5, 4
	var all []labelled
	for _, p := range c.Points {
		at := c.at(p.At)
		all = append(all, labelled{ChartPoint: p, at: at, box: canvas.CircleBox(at[0], at[1], radius)})
	}
	for i := range all {
		c.taken = append(c.taken, all[i].box)
	}
	for i := range all {
		all[i].box = s.besidePoint(c, all[i], i)
		c.taken = append(c.taken, all[i].box)
	}
	for i := len(all) - 1; i >= 0; i-- {
		p, col := all[i], theme.Other
		if i == 0 {
			col = theme.Mine
		}
		if len(p.Name) > 0 {
			s.Line(float64(p.box.Min.X+p.box.Dx()/2), float64(p.box.Max.Y), p.at[0], p.at[1], line, theme.Black)
		}
		s.Disc(p.at[0], p.at[1], radius+edge/2, theme.Black)
		s.Disc(p.at[0], p.at[1], radius-edge/2, col)
	}
	for _, p := range all {
		mid, y := p.box.Min.X+p.box.Dx()/2, p.box.Max.Y-pointLow
		for i, l := range p.Name {
			s.Haloed(l, image.Pt(mid, y-pointName*(len(p.Name)-i)), atlas.AxisPx, canvas.Sans, canvas.Middle)
		}
		s.Haloed(p.Says, image.Pt(mid, y), pointPx, canvas.SansBold, canvas.Middle)
	}
}

// saidAt is a place for words, from their point.
type saidAt struct {
	x, y   int
	anchor canvas.Anchor
}

// The places for what a point says, the best first: near it; for one that has a name farther off,
// since a line leads there.
var (
	saidNear = []saidAt{
		{10, -30, canvas.Start}, {-10, -34, canvas.Middle}, {-54, 50, canvas.End}, {-16, -78, canvas.Middle}, {-28, -20, canvas.End}, {28, 48, canvas.Start}, {0, 60, canvas.Middle},
		{30, 12, canvas.Start}, {-30, 12, canvas.End}, {30, -70, canvas.Start}, {-30, -70, canvas.End}, {30, 90, canvas.Start}, {-30, 90, canvas.End},
	}
	saidFar = []saidAt{
		{74, -150, canvas.Middle}, {52, -200, canvas.Middle}, {90, -110, canvas.Start}, {-90, -110, canvas.End}, {-52, -200, canvas.Middle}, {120, -40, canvas.Start}, {-120, -40, canvas.End},
		{60, -160, canvas.Start}, {-60, -160, canvas.End}, {-52, -260, canvas.Middle}, {150, -200, canvas.Start}, {74, 150, canvas.Middle}, {-74, 150, canvas.Middle}, {-90, -200, canvas.End},
	}
)

// besidePoint is the first place for what a point says that is in the chart, clear of the rest and
// off the curve; else the one that has the least of the curve in it. Words nearer to another point
// would be taken for that one's.
func (s *sheet) besidePoint(c *plotted, p labelled, own int) (best image.Rectangle) {
	const inside, astray = 8, 1000
	wide, up, places, others := s.WidthOf(p.Says, pointPx, canvas.SansBold), pointUp, saidNear, saidFar
	for _, l := range p.Name {
		wide = max(wide, s.WidthOf(l, atlas.AxisPx, canvas.Sans))
	}
	if len(p.Name) > 0 {
		up, places, others = pointUp+pointName*len(p.Name), saidFar, nil
	}
	least := math.MaxInt
	for _, l := range append(places[:len(places):len(places)], others...) {
		x, y := int(p.at[0])+l.x, int(p.at[1])+l.y
		switch l.anchor {
		case canvas.Middle:
			x -= wide / 2
		case canvas.End:
			x -= wide
		}
		b := image.Rect(x, y-up, x+wide, y+pointLow)
		n := c.covers(b)
		if c.astray(b, own) {
			n += astray
		}
		if n < least && b.In(c.box.Inset(inside)) && !c.meets(b, own) {
			if best, least = b, n; n == 0 {
				return best
			}
		}
	}
	if best.Empty() {
		s.Cut = append(s.Cut, p.Says)
	}
	return best
}

// astray says that a place is nearer to another point than to the point own.
func (c *plotted) astray(r image.Rectangle, own int) bool {
	far := func(p application.ChartPoint) float64 {
		at := c.at(p.At)
		x, y := min(max(at[0], float64(r.Min.X)), float64(r.Max.X)), min(max(at[1], float64(r.Min.Y)), float64(r.Max.Y))
		return math.Hypot(at[0]-x, at[1]-y)
	}
	for i, p := range c.Points {
		if i != own && len(c.Points[own].Name) == 0 && far(p) < far(c.Points[own]) {
			return true
		}
	}
	return false
}

// meets says that something else than the thing own is in a place; -1 for all of them.
func (c *plotted) meets(r image.Rectangle, own int) bool {
	for i, t := range c.taken {
		if i != own && r.Overlaps(t) {
			return true
		}
	}
	return false
}

// covers is how many pieces of the curve go through a place, with half the width of the line.
func (c *plotted) covers(r image.Rectangle) (n int) {
	const half = 5
	r = r.Inset(-half)
	for i := 1; i < len(c.line); i++ {
		if canvas.Bounds(c.line[i-1 : i+1]).Overlaps(r) {
			n++
		}
	}
	return n
}

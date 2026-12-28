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

// climbTold draws what the page of how high a liquid climbs has of its own: the drawing with its
// letters, the formula, the words and the heights worked out by it.
func (s *sheet) climbTold(of application.PrinciplePage) {
	const (
		most, afterPx, step = 6, atlas.KeyPx, 48
		inside, edge, down  = 20, 3, 43
		angleDown, highDown = 72, 142
		anglePx, highPx     = atlas.LabelPx, 48
		thirds              = 3
	)
	at := s.g.Science.Climb
	s.Card(at.Drawing)
	s.threeTubes(at)
	s.formula(of.Formula, at.Formula)
	c := at.Told
	y := c.TitleY
	for _, words := range of.Told {
		y = s.Para(words, image.Pt(c.X, y), c.Room, most, at.Px, at.Step)
	}
	bar := image.Rect(c.X, y+at.Bar, c.X+c.Room, y+at.Bar+atlas.HeadBar)
	s.Barred(bar, of.Climb.Heading)
	cases := atlas.Grid(image.Rect(c.X, bar.Max.Y, c.X+c.Room, bar.Max.Y+at.Deep), thirds, 1, 0)
	for i, one := range of.Climb.Cases {
		r := cases[i]
		s.sharedEdge(r, edge)
		if at.Beside {
			end := s.Say(one.Angle, image.Pt(r.Min.X+inside, r.Min.Y+down), atlas.KeyPx, canvas.Sans, theme.Black, canvas.Start)
			s.Label(one.Height, image.Pt(r.Max.X-inside, r.Min.Y+down), r.Max.X-inside-end, atlas.KeyPx, canvas.SansBold, canvas.End)
			continue
		}
		mid := r.Min.X + r.Dx()/2
		s.Say(one.Angle, image.Pt(mid, r.Min.Y+angleDown), anglePx, canvas.Sans, theme.Black, canvas.Middle)
		s.Shrunk(one.Height, image.Pt(mid, r.Min.Y+highDown), r.Dx()-inside, canvas.SansBold, canvas.Middle, highPx, anglePx)
	}
	last := bar.Max.Y + at.Deep + at.After
	s.Para(of.Climb.NotAPen, image.Pt(c.X, last), c.Room, 1, afterPx, step)
	if foot := s.Over(of.Also, s.g.Science.Principle.Leads); last > foot {
		s.Cut = append(s.Cut, of.Climb.NotAPen)
	}
}

// threeTubes draws them in a basin, each twice as wide as the one before, so that the liquid
// climbs half as high.
func (s *sheet) threeTubes(at layout.Climb) {
	const (
		up, floorUp, aside      = 180, 60, 36 // of the level, of the basin's floor and beside it
		thin, twice             = 17, 2       // the first radius; how many times that the next one is
		angle, over, under      = 35, 44, 56
		wall, line, rimUp       = 6, 4, 40
		low, short, long        = 14, 4, 26 // of the lines that mark a radius, about the glass's edge
		across, nameUp, namesPx = 15, 38, atlas.FigurePx
		away, beside, drop      = 26, 12, 14
		arrow, head             = 4, 16
		wordPx                  = 36
		airX, airY, wordUp      = 110, 76, 26
	)
	r := at.Drawing
	x, floor := float64(r.Min.X), float64(r.Max.Y-floorUp)
	foot, climb := float64(r.Max.Y-up), float64(r.Dy()-at.Down)
	left, right := x+aside, float64(r.Max.X-aside)
	liquid(s.Canvas, points{{left, foot}, {right, foot}, {right, floor}, {left, floor}})
	edge, radius := left, float64(thin)
	for i, names := range [][2]string{{"r", "h"}, {"2r", "½h"}, {"4r", "¼h"}} {
		mid, high := x+at.Tubes[i], climb*thin/radius
		top := foot - high - over
		glassTube{x: mid, r: radius, foot: foot, high: high, angle: angle, top: top, under: under, wall: wall}.draw(s.Canvas)
		s.Line(edge, foot, mid-radius, foot, line, theme.Black)
		edge = mid + radius
		s.Line(mid, top-long, mid, top+low, line-1, theme.Black)
		s.Line(edge, top-long, edge, top-short, line-1, theme.Black)
		s.Line(mid, top-across, edge, top-across, line+1, theme.Black)
		s.Say(names[0], image.Pt(int(mid+radius/2), int(top-nameUp)), namesPx, canvas.SerifBold, theme.Black, canvas.Middle)
		half := sketchAt{edge + away, foot - high/2}
		atlas.Pointed(s.Canvas, half, sketchAt{half[0], foot - 3}, arrow, head, theme.Pull)
		atlas.Pointed(s.Canvas, half, sketchAt{half[0], foot - high}, arrow, head, theme.Pull)
		s.Say(names[1], image.Pt(int(half[0]+beside), int(half[1]+drop)), atlas.LabelPx, canvas.SerifBold, theme.Black, canvas.Start)
		radius *= twice
	}
	s.Line(edge, foot, right, foot, line, theme.Black)
	screens.Strokes(s.Canvas, theme.Black, wall+1, points{{left, foot - rimUp}, {left, floor}, {right, floor}, {right, foot - rimUp}})
	s.Haloed("liquid", image.Pt(int(x+(at.Tubes[0]+at.Tubes[1])/2)+line, int(floor)-wordUp), wordPx, canvas.SansBold, canvas.Middle)
	s.Say("air", image.Pt(int(x+at.Tubes[0])+airX, r.Min.Y+airY), wordPx, canvas.SansBold, theme.Black, canvas.Middle)
	s.atTheGlass(r, angle)
}

// atTheGlass draws, in the upper right corner of a drawing, how the liquid's skin meets the wall.
func (s *sheet) atTheGlass(r image.Rectangle, angle float64) {
	const (
		wide, tall, aside, down = 250, 230, 30, 28
		glass, meets            = 44, 56
		big, long, turn         = 210, 118, 84
		width, steps, right     = 5, 30, 90
		px                      = atlas.AxisPx
	)
	b := image.Rect(r.Max.X-aside-wide, r.Min.Y+down, r.Max.X-aside, r.Min.Y+down+tall)
	x, y := float64(b.Max.X-glass), float64(b.Min.Y+meets)
	sin, cos := math.Sincos(angle * math.Pi / 180)
	low, reach := y+big*(1-sin), big*cos
	var top points
	for i := range steps + 1 {
		u := float64(i) * (x - float64(b.Min.X)) / steps
		top = append(top, sketchAt{x - u, low - (big - math.Sqrt(big*big-(reach-u)*(reach-u)))})
	}
	liquid(s.Canvas, append(top[:len(top):len(top)], points{{float64(b.Min.X), float64(b.Max.Y)}, {x, float64(b.Max.Y)}}...))
	screens.Strokes(s.Canvas, theme.Black, width, top)
	s.Fill(image.Rect(int(x), b.Min.Y, b.Max.X, b.Max.Y), theme.Pale)
	s.Line(x, float64(b.Min.Y), x, float64(b.Max.Y), width, theme.Black)
	s.Line(x, y, x-long*sin, y+long*cos, width, theme.Pull)
	screens.Strokes(s.Canvas, theme.Pull, width, atlas.Arc(x, y, turn, right, right+angle))
	s.Haloed("θ", image.Pt(int(x)-40, int(y)+146), 50, canvas.SerifBold, canvas.Middle)
	s.Say("air", image.Pt(b.Min.X+aside, b.Min.Y+50), px, canvas.Sans, theme.Black, canvas.Start)
	s.Haloed("liquid", image.Pt(b.Min.X+16, b.Max.Y-20), px, canvas.Sans, canvas.Start)
	s.Outline(b, width, theme.Black)
	s.Say("at the glass", image.Pt(b.Min.X+wide/2, b.Max.Y+38), px, canvas.Sans, theme.Black, canvas.Middle)
}

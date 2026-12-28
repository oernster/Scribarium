package paint

import (
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/application"
	"scribarium/internal/ui/theme"
)

// Soaking draws the page of ink that soaks along paper (FR-095, FR-096).
func (p *Painter) Soaking(h worded.Head, of application.SoakingPage) atlas.Drawn {
	const in, down, high, saysDown, step = 40, 130, 170, 404, 50
	s, at := p.head(h), p.g.Laboratory.Soaking
	r := at.Drawing
	s.Card(r)
	s.notToScale(r)
	if of.Refusal.Is() {
		at = p.g.Laboratory.Refused
		s.standingDrop(of, r)
	} else {
		s.pore(rectAt(r, in, down, r.Dx()-in-in, high), of.Marks)
		s.Para(of.Says, r.Min.Add(image.Pt(in, saysDown)), r.Dx()-in-in, labLines, atlas.KeyPx, step)
	}
	s.experiment(of.ExperimentPage, at)
	return s.Finish(h)
}

// notToScale says so at the top of a drawing.
func (s *sheet) notToScale(r image.Rectangle) {
	const in, down = 24, 46
	s.Say("Not to scale", r.Min.Add(image.Pt(in, down)), atlas.LeastPx, canvas.Sans, theme.Black, canvas.Start)
}

// rectAt is a part of a drawing, from its corner.
func rectAt(r image.Rectangle, x, y, wide, high int) image.Rectangle {
	return image.Rect(x, y, x+wide, y+high).Add(r.Min)
}

// pore draws one cut along its length with a dish at its left. The marks along it are as far from
// each other as the first is from the dish; the liquid is at the last of them.
func (s *sheet) pore(r image.Rectangle, marks []string) {
	const (
		wall, edge, line, dishLine = 16, 3, 4, 6
		dishWide, levelAt, deep    = 1.1, .1, 34 // parts of the height; pixels under the pore
		apart, bowed, over, rise   = .3, .22, 14, 26
		join                       = 4
	)
	x, y, high := float64(r.Min.X), float64(r.Min.Y), float64(r.Dy())
	from, foot := x+high*dishWide, float64(r.Max.Y)
	level := y + high*levelAt
	liquid(s.Canvas, points{{x, level}, {from, level}, {from, foot + deep}, {x, foot + deep}})
	screens.Strokes(s.Canvas, theme.Black, dishLine, points{{x, y - rise}, {x, foot + deep}, {from, foot + deep}, {from, foot}}, points{{from, y}, {from, y - rise}})
	long := float64(r.Max.X) - from
	tip, bow := from+long*apart*float64(len(marks)), high*bowed
	surface := curved([2]float64{tip, y + wall}, [2]float64{tip - 2*bow, y + high/2}, [2]float64{tip, foot - wall})
	surface = append(surface, [2]float64{tip, foot - wall})
	liquid(s.Canvas, append(surface[:len(surface):len(surface)], points{{from - join, foot - wall}, {from - join, y + wall}}...))
	screens.Strokes(s.Canvas, theme.Black, line, surface)
	for _, at := range []float64{y, foot - wall} {
		s.Panel(canvas.Bounds(points{{from, at}, {float64(r.Max.X), at + wall}}), 0, edge, theme.Grey, theme.Black)
	}
	for i, m := range marks {
		at := from + long*apart*float64(i+1)
		s.Line(at, y-over, at, foot+over, edge+2, theme.Pull)
		s.Say(m, image.Pt(int(at), r.Min.Y-rise), atlas.KeyPx, canvas.SansBold, theme.Black, canvas.Middle)
	}
}

// paper draws a sheet cut across.
func (s *sheet) paper(r image.Rectangle) {
	const edge, apart, in, lean, up, width = 4, 46, 10, 34, 8, 3
	s.Panel(r, 0, edge, theme.White, theme.Black)
	for x := r.Min.X; x+apart <= r.Max.X; x += apart {
		s.Line(float64(x+in), float64(r.Max.Y-up), float64(x+lean), float64(r.Min.Y+up+edge), width, theme.Grey)
	}
}

// standingDrop draws a drop that is not drawn in, with the angle at which it meets the sheet: a
// part of a circle whose middle is over the sheet from 90 degrees on.
func (s *sheet) standingDrop(of application.SoakingPage, r image.Rectangle) {
	const (
		wideHalf, tallHalf, wideAt, tallAt = 210, 180, 28, 32
		downAt, in, thick                  = 62, 40, 84
		long, arc, width, edge             = 190, 80, 6, 5
		aside, down, under, anglePx        = 24, 60, 46, 50
		saysDown, step, quarter, half      = 134, 48, 90, 180
	)
	halfWide, at := float64(tallHalf), tallAt
	if s.g.Wide() {
		halfWide, at = wideHalf, wideAt
	}
	x, foot := float64(r.Min.X+r.Dx()*at/hundred), float64(r.Min.Y+r.Dy()*downAt/hundred)
	s.paper(image.Rect(r.Min.X+in, int(foot), r.Max.X-in, int(foot)+thick))
	sin, cos := math.Sincos(of.Angle * math.Pi / half)
	radius := halfWide / sin
	drop := atlas.Arc(x, foot+radius*cos, radius, half+quarter-of.Angle, half+quarter+of.Angle)
	liquid(s.Canvas, drop)
	screens.Strokes(s.Canvas, theme.Black, edge, drop)
	end := [2]float64{x + halfWide - long*cos, foot - long*sin}
	s.Line(x+halfWide, foot, end[0], end[1], width, theme.Pull)
	screens.Strokes(s.Canvas, theme.Pull, width, atlas.Arc(x+halfWide, foot, arc, half, half+of.Angle))
	told := image.Pt(int(end[0])+aside, int(end[1])+down)
	s.Say(of.Told, told, anglePx, canvas.SansBold, theme.Black, canvas.Start)
	s.Say("contact angle", told.Add(image.Pt(0, under)), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Start)
	s.Para(of.Says, image.Pt(r.Min.X+in, int(foot)+saysDown), r.Dx()-in-in, labLines, atlas.KeyPx, step)
}

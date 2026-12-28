package paint

import (
	"image"
	"image/color"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/application"
	"scribarium/internal/ui/theme"
)

// What the pages of the experiments ask for. The comment says what a Spot's At is.
const (
	SeeExperiment   = LaboratoryActs + iota // the number of its page
	StepLess                                // the knob
	StepMore                                // the knob
	ResetExperiment                         // nothing
	TraceDoes                               // what the button does
)

// Laboratory draws the page the subject opens on: a card for each experiment (FR-070).
func (p *Painter) Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn {
	const namePx, step, foot = 48, 44, 14
	s := p.head(h)
	for i, c := range of.Cards {
		at := p.g.Laboratory.Cards[i]
		s.Card(at.Box)
		s.cardDrawn(c.View, at.Art)
		name, asks := image.Pt(at.Name.X, at.Name.TitleY), image.Pt(at.Asks.X, at.Asks.TitleY)
		s.Shrunk(c.Name, name, at.Name.Room, canvas.SansBold, canvas.Middle, namePx, atlas.LabelPx)
		for n, l := range s.Broken(c.Asks, at.Asks.Room, labTitlePx, canvas.Sans) {
			line := asks.Add(image.Pt(0, step*n))
			if line.Y > at.Box.Max.Y-foot {
				s.Cut = append(s.Cut, c.Asks)
			}
			s.Say(l, line, labTitlePx, canvas.Sans, theme.Black, canvas.Middle)
		}
		s.Spot(at.Box, SeeExperiment, int(c.View))
	}
	return s.Finish(h)
}

// cardDrawn draws what an experiment is of on its card.
func (s *sheet) cardDrawn(v application.LaboratoryView, r image.Rectangle) {
	const (
		in, lines          = 8, 5 // hundredths over and under the channel; its lines of flow
		held, rest         = 50, 42
		room, thick, bent  = 90, 24, 30
		start, tall        = 14, 86 // hundredths of the dye's box
		enters, leaves     = 16, 20
		poreHigh, poreMost = 40, 118 // hundredths; pixels
		aside, over, under = 12, 6, 20
		width, head        = 12, 36
	)
	switch v {
	case application.CapillaryRise:
		s.tubesCard(r)
	case application.ChannelFlow:
		s.channel(share(r, 0, in, hundred, hundred-in), lines, 1)
	case application.StripBending:
		end := s.strip([2]float64{float64(r.Min.X + held), float64(r.Min.Y + r.Dy()*rest/hundred)}, float64(r.Dx()-room), thick, float64(r.Dy()*bent/hundred))
		atlas.Pointed(s.Canvas, [2]float64{end[0] - aside, float64(r.Min.Y - over)}, [2]float64{end[0] - aside, end[1] - under}, width, head, theme.Press)
	case application.InkSoaking:
		high := min(poreMost, r.Dy()*poreHigh/hundred)
		y := (r.Min.Y + r.Max.Y - high) / 2
		s.pore(image.Rect(r.Min.X, y, r.Max.X, y+high), []string{"1 s", "4 s", "9 s"})
	case application.PressureDrag:
		s.pressed(r)
	case application.DepthOfColour:
		s.beam(share(r, 0, start, hundred, tall), r.Dx()*enters/hundred, r.Dx()*leaves/hundred, tenth())
	case application.AgedPaper:
		s.agedCard(r)
	case application.PenTrace:
		s.traceCard(r)
	}
}

// tenth is a beam of which a tenth gets through.
func tenth() (shares []float64) {
	const steps = 40
	for i := range steps + 1 {
		shares = append(shares, math.Pow(10, -float64(i)/steps))
	}
	return shares
}

// agedCard draws the bars of three papers.
func (s *sheet) agedCard(r image.Rectangle) {
	const each, wide, up, top, edge, most = 4.4, 13, 6, 14, 3, 100.0
	bar, foot := float64(r.Dx())/wide, r.Max.Y-up
	for g, paper := range [][]float64{{83, 51, 41, 62}, {42, 0, 16, 17}, {72, 50, 54, 52}} {
		for k, v := range paper {
			x := r.Min.X + int(bar*(each*float64(g)+float64(k)))
			if v > 0 {
				s.Panel(image.Rect(x, foot-int(float64(r.Dy()-top)*v/most), x+int(bar)-edge-edge/2, foot), 0, edge, theme.Aged[k], theme.Black)
			}
		}
	}
	s.Fill(image.Rect(r.Min.X, foot-barFoot/2, r.Max.X, foot+barFoot-barFoot/2), theme.Black)
}

// tubesCard draws three tubes, each half as wide as the one before, so that the liquid climbs twice as
// high.
func (s *sheet) tubesCard(r image.Rectangle) {
	const (
		rim, level, foot  = .7, .8, .1 // parts of the height
		half, most, first = .085, 40, .185
		twice, wall       = 2, 9
	)
	w, h := float64(r.Dx()), float64(r.Dy())
	x, y := float64(r.Min.X), float64(r.Min.Y)
	s.basin(image.Rect(r.Min.X, int(y+h*rim), r.Max.X, r.Max.Y), y+h*level)
	radius, high := min(w*half, most), h*first
	for _, at := range []float64{.2, .5, .8} {
		s.labTube(labTube{x: x + w*at, half: radius, from: y, to: y + h*(level+foot), wall: wall, liquid: y + h*level - high, bow: radius})
		radius, high = radius/twice, high*twice
	}
}

// basin draws an open dish of liquid whose surface is at a level.
func (s *sheet) basin(r image.Rectangle, level float64) {
	const wall = 7
	left, right, foot := float64(r.Min.X), float64(r.Max.X), float64(r.Max.Y)
	liquid(s.Canvas, points{{left, level}, {right, level}, {right, foot}, {left, foot}})
	s.Line(left, level, right, level, thin, theme.Black)
	screens.Strokes(s.Canvas, theme.Black, wall, points{{left, float64(r.Min.Y)}, {left, foot}, {right, foot}, {right, float64(r.Min.Y)}})
}

// labTube is one of glass from one height to another. Its liquid stands at a height at the walls
// and lies so far under it in the middle; above it in the middle where bow is less than 0.
type labTube struct{ x, half, from, to, wall, liquid, bow float64 }

// labTube draws one. What is over the liquid is air, though the tube stands in a basin.
func (s *sheet) labTube(t labTube) {
	const edge, twice = 3, 2
	left, right := t.x-t.half, t.x+t.half
	s.Polygon(points{{left, t.from}, {right, t.from}, {right, t.to}, {left, t.to}}, theme.White)
	surface := append(curved([2]float64{left, t.liquid}, [2]float64{t.x, t.liquid + twice*t.bow}, [2]float64{right, t.liquid}), [2]float64{right, t.liquid})
	liquid(s.Canvas, append(surface[:len(surface):len(surface)], points{{right, t.to}, {left, t.to}}...))
	screens.Strokes(s.Canvas, theme.Black, thin, surface)
	for _, x := range []float64{left - t.wall, right} {
		edged(s.Canvas, points{{x, t.from}, {x + t.wall, t.from}, {x + t.wall, t.to}, {x, t.to}}, theme.Pale, edge)
	}
}

// lengthOf draws a line with a head at both ends.
func (s *sheet) lengthOf(a, b [2]float64, width, head float64, col color.Color) {
	mid := [2]float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}
	atlas.Pointed(s.Canvas, mid, a, width, head, col)
	atlas.Pointed(s.Canvas, mid, b, width, head, col)
}

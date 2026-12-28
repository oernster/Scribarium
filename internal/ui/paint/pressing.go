package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/theme"
)

// Pressing draws the page of the point that presses on paper (FR-097).
func (p *Painter) Pressing(h worded.Head, of application.PressingPage) atlas.Drawn {
	const (
		wideX, wideRoom, wideStep = 560, 400, 45
		tallX, tallRoom, tallStep = 410, 280, 42
		down, high                = 60, 230
	)
	s, at := p.head(h), p.g.Laboratory.Pressing
	r := at.Drawing
	s.Card(r)
	s.notToScale(r)
	s.pressedPoint(of, r)
	x, room, step := tallX, tallRoom, tallStep
	if p.g.Wide() {
		x, room, step = wideX, wideRoom, wideStep
	}
	s.enlarged(of.TrueContact(), rectAt(r, x, down, room, high), step)
	s.experiment(of.ExperimentPage, at)
	return s.Finish(h)
}

// penPoint draws the end of a pen from a height to its flat on the paper, so far to either side of
// its middle there; its body is so wide.
func (s *sheet) penPoint(x, foot, half, top, body float64) {
	const edge, tapers = 5, .5
	wide, neck := body/2, foot-(foot-top)*tapers
	edged(s.Canvas, points{{x - half, foot}, {x - wide, neck}, {x - wide, top}, {x + wide, top}, {x + wide, neck}, {x + half, foot}}, theme.Brass, edge)
}

// pressedPoint draws the reader's point on its sheet with the force on it, what holds it back and
// how wide it is. Neither arrow is drawn where there is nothing of it.
func (s *sheet) pressedPoint(of application.PressingPage, r image.Rectangle) {
	const (
		wideAt, wideHalf, wideBody, wideSheet = 270, 60, 200, 470
		tallAt, tallHalf, tallBody, tallSheet = 236, 44, 156, 350
		in, footDown, thick, top              = 30, 372, 70, 170
		pushFrom, pushTo, pushWidth, pushHead = 34, 164, 13, 38
		forceX, forceDown, forcePx            = 34, 92, 42
		contact, contactEdge                  = 14, 3
		dragDown, dragWidth, dragHead, gap    = 250, 9, 28, 4
		told, toldUp, toldDown                = 6, 24, 46
		wideDown, wideWidth, wideHead, says   = 100, 5, 18, 48
	)
	at, half, body, sheetWide, px := float64(tallAt), float64(tallHalf), float64(tallBody), tallSheet, labTitlePx
	if s.g.Wide() {
		at, half, body, sheetWide, px = wideAt, wideHalf, wideBody, wideSheet, atlas.KeyPx
	}
	left, y := r.Min.X+in, float64(r.Min.Y)
	x, foot := float64(r.Min.X)+at, y+footDown
	s.paper(rectAt(r, in, footDown, sheetWide, thick))
	s.penPoint(x, foot, half, y+top, body)
	if of.Presses {
		atlas.Pointed(s.Canvas, [2]float64{x, y + pushFrom}, [2]float64{x, y + pushTo}, pushWidth, pushHead, theme.Press)
	}
	s.Say(of.Force, image.Pt(int(x)+forceX, r.Min.Y+forceDown), forcePx, canvas.SansBold, theme.Black, canvas.Start)
	s.Panel(canvas.Bounds(points{{x - half, foot}, {x + half, foot + contact}}), 0, contactEdge, theme.Press, theme.Black)
	if of.Drags {
		atlas.Pointed(s.Canvas, [2]float64{x - body/2 - gap, y + dragDown}, [2]float64{float64(left), y + dragDown}, dragWidth, dragHead, theme.Strokes)
	}
	s.Shrunk(of.Drag, image.Pt(left+told, r.Min.Y+dragDown-toldUp), int(x-body/2)-left-told, canvas.SansBold, canvas.Start, px, atlas.LeastPx)
	s.Say("drag", image.Pt(left+told, r.Min.Y+dragDown+toldDown), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Start)
	s.lengthOf([2]float64{x - half, foot + wideDown}, [2]float64{x + half, foot + wideDown}, wideWidth, wideHead, theme.Black)
	s.Say(of.Wide, image.Pt(int(x), int(foot)+wideDown+says), atlas.KeyPx, canvas.SansBold, theme.Black, canvas.Middle)
}

// enlarged draws where the point and the paper really meet: only on what stands highest.
func (s *sheet) enlarged(words string, r image.Rectangle, step int) {
	const (
		meets, start, dips, lean, few = 100, 60, 74, 14, 3 // the foot of the point under the top; what the paper dips
		flatFrom, flatTo              = .3, .7             // parts of a hill
		line, edge, contact, thin     = 5, 5, 8, 3
		in, nameDown, nameUp, over    = 14, 48, 12, 16
		saysDown, more                = 48, 14
	)
	lows := []float64{52, 90, 0, 60, 34, 0, 76, 48} // how far under the point each hill stops
	x, level, each := float64(r.Min.X), float64(r.Min.Y+meets), float64(r.Dx())/float64(len(lows))
	s.Fill(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+meets), theme.Brass)
	ground := points{{x, level + start}}
	for i, low := range lows {
		at := x + each*float64(i)
		ground = append(ground, points{{at + each*flatFrom, level + low}, {at + each*flatTo, level + low}, {at + each, level + dips + float64(i%few*lean)}}...)
	}
	edged(s.Canvas, append(ground, points{{float64(r.Max.X), float64(r.Max.Y)}, {x, float64(r.Max.Y)}}...), theme.White, thin)
	s.Line(x, level, float64(r.Max.X), level, line, theme.Black)
	for i, low := range lows {
		if at := x + each*float64(i); low == 0 {
			s.Panel(canvas.Bounds(points{{at + each*flatFrom, level - contact}, {at + each*flatTo, level + contact}}), 0, thin, theme.Press, theme.Black)
		}
	}
	s.Outline(r, edge, theme.Black)
	s.Say("point", r.Min.Add(image.Pt(in, nameDown)), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Start)
	s.Haloed("paper", image.Pt(r.Min.X+in, r.Max.Y-nameUp), atlas.AxisPx, canvas.Sans, canvas.Start)
	s.Say("Much enlarged", image.Pt((r.Min.X+r.Max.X)/2, r.Min.Y-over), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
	s.Para(words, image.Pt(r.Min.X, r.Max.Y+saysDown), r.Dx()+more, labLines, atlas.AxisPx, step)
}

// pressed draws a narrow point beside one twice as wide under the same force.
func (s *sheet) pressed(r image.Rectangle) {
	const (
		footAt, thickAt, topAt, pushAt    = 80, 16, 30, 28 // hundredths of the height
		narrow, wide                      = .05, .1        // parts of the shorter side
		bodyWide, bodyHigh                = .22, .4
		contact, edge, pushWidth, pushEnd = 12, 3, 11, 32
	)
	x, y, w, h := float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy())
	foot := y + h*footAt/hundred
	s.paper(image.Rect(r.Min.X, int(foot), r.Max.X, int(foot+h*thickAt/hundred)))
	for _, p := range []struct{ at, half float64 }{{.27, min(w, h) * narrow}, {.73, min(w, h) * wide}} {
		mid := x + w*p.at
		s.penPoint(mid, foot, p.half, y+h*topAt/hundred, min(w*bodyWide, h*bodyHigh))
		atlas.Pointed(s.Canvas, [2]float64{mid, y}, [2]float64{mid, y + h*pushAt/hundred}, pushWidth, pushEnd, theme.Press)
		s.Panel(canvas.Bounds(points{{mid - p.half, foot}, {mid + p.half, foot + contact}}), 0, edge, theme.Press, theme.Black)
	}
}

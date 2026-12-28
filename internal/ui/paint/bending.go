package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/theme"
)

// Bending draws the page of the pressed strip (FR-078, FR-079).
func (p *Painter) Bending(h worded.Head, of application.BendingPage) atlas.Drawn {
	s, at := p.head(h), p.g.Laboratory.Bending
	s.Card(at.Drawing)
	s.stripTold(of, at.Drawing)
	s.stripEnd(of, at.Drawing)
	s.experiment(of.ExperimentPage, at)
	return s.Finish(h)
}

// larger are the times a bend may be drawn larger than it is beside the strip.
var larger = []int{1000, 500, 200, 100, 50, 20, 10, 5, 2, 1}

// bendDrawn is how far down the end of a strip so long is drawn and what is said of that. A strip
// that bends far is drawn less so.
func bendDrawn(moves, long float64) (drop float64, says string) {
	const most = 80 // what the drawing has room for
	if moves == 0 {
		return 0, "Nothing presses the strip."
	}
	for _, times := range larger {
		if drop = moves * long * float64(times); drop <= most {
			if times == 1 {
				return drop, "The bend is drawn as it is."
			}
			return drop, fmt.Sprintf("The bend is drawn %d times as large.", times)
		}
	}
	return most, "The bend is not drawn to scale."
}

// stripTold draws the strip from its side with its settings and its results where they belong. Its
// length and its thickness are true to each other.
func (s *sheet) stripTold(of application.BendingPage, r image.Rectangle) {
	const (
		held, wideDown, tallDown       = 110, 196, 210
		wideLong, tallLong, short      = 580, 350, 300
		thickest                       = 60
		px                             = atlas.SmallPx
		press, pressIn, width, head    = 128, 8, 13, 38
		forceX, forceUp                = 20, 92
		out, over, reach, away         = 34, 6, 14, 50
		blue, blueHead, clear          = 6, 22, 2
		besideX, besideDown, free      = 22, 14, 32
		lengthDown, lengthW, lengthTxt = 132, 5, 46
		stressX, stressUp              = 14, 60
		saysX, saysDown                = 24, 44
	)
	most, down, movePx := float64(tallLong), tallDown, atlas.AxisPx
	if s.g.Wide() {
		most, down, movePx = wideLong, wideDown, px
	}
	long := min(most, max(short, thickest/of.Shape.Thin))
	x, y := float64(r.Min.X+held), float64(r.Min.Y+down)
	thick := of.Shape.Thin * long
	drop, says := bendDrawn(of.Shape.Moves, long)
	end := s.strip([2]float64{x, y}, long, thick, drop)
	if of.Shape.Moves > 0 {
		atlas.Pointed(s.Canvas, [2]float64{end[0] - pressIn, y - press}, [2]float64{end[0] - pressIn, end[1] - thick/2 - thin}, width, head, theme.Press)
	}
	s.Say(of.Force, image.Pt(int(end[0])+forceX, int(y)-forceUp), px, canvas.SansBold, theme.Black, canvas.Start)
	a := end[0] + out
	for _, level := range []struct{ y, from float64 }{{y, -away}, {end[1], away}} {
		s.Line(end[0]+over, level.y, a+reach, level.y, thin-1, theme.Black)
		side := float64(clear)
		if level.from < 0 {
			side = -clear
		}
		atlas.Pointed(s.Canvas, [2]float64{a, level.y + level.from}, [2]float64{a, level.y + side}, blue, blueHead, theme.Strokes)
	}
	s.Shrunk(of.Moves, image.Pt(int(a)+besideX, int((y+end[1])/2)+besideDown), r.Max.X-int(a)-free, canvas.SansBold, canvas.Start, movePx, atlas.LeastPx)
	foot := y + lengthDown
	s.lengthOf([2]float64{x, foot}, [2]float64{x + long, foot}, lengthW, blueHead, theme.Black)
	s.Say(of.Length, image.Pt(int(x+long/2), int(foot)+lengthTxt), atlas.KeyPx, canvas.SansBold, theme.Black, canvas.Middle)
	s.Say(of.Stress, image.Pt(int(x)+stressX, int(y)-stressUp), px, canvas.SansBold, theme.Black, canvas.Start)
	s.Say(says, image.Pt(r.Min.X+saysX, r.Min.Y+saysDown), atlas.LeastPx, canvas.Sans, theme.Black, canvas.Start)
}

// stripEnd draws the strip seen from its end, to a scale of its own.
func (s *sheet) stripEnd(of application.BendingPage, r image.Rectangle) {
	const (
		left, up, edge                   = 200, 90, 5
		wideScale, wideRoom, wideHigh    = 260, 480, 80
		tallScale, tallRoom, tallHigh    = 200, 270, 90
		widthDown, thickX, thickDown     = 46, 14, 14
		after, wideUp, tallUp, step, few = 36, 14, 34, 42, 3
		free                             = 14
	)
	scale, room, high, words, wordsUp := float64(tallScale), float64(tallRoom), float64(tallHigh), "Seen from its end", tallUp
	if s.g.Wide() {
		scale, room, high, words, wordsUp = wideScale, wideRoom, wideHigh, "The strip seen from its end", wideUp
	}
	scale = min(scale, room/of.Shape.Wide, high/of.Shape.Thick)
	x, y := r.Min.X+left, r.Max.Y-up
	wide, thick := int(of.Shape.Wide*scale), int(of.Shape.Thick*scale)
	s.Panel(image.Rect(x, y-thick, x+wide, y), 0, edge, theme.Strip, theme.Black)
	s.Say(of.Wide, image.Pt(x+wide/2, y+widthDown), atlas.KeyPx, canvas.SansBold, theme.Black, canvas.Middle)
	s.Say(of.Thick, image.Pt(x-thickX, y-thick/2+thickDown), atlas.KeyPx, canvas.SansBold, theme.Black, canvas.End)
	s.Para(words, image.Pt(x+wide+after, y-wordsUp), r.Max.X-x-wide-after-free, few, atlas.AxisPx, step)
}

package paint

import (
	"image"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/theme"
)

// Colour draws the page of light that goes through a dye (FR-098).
func (p *Painter) Colour(h worded.Head, of application.ColourPage) atlas.Drawn {
	const (
		in, lightDown, lines          = 24, 46, 2
		beamIn, beamDown, beamHigh    = 30, 80, 270
		wideLeft, wideRight           = 130, 230
		tallLeft, tallRight           = 110, 190
		aside, sharePx, shareUp       = 16, 54, 40
		getsDown, lengthDown, says    = 66, 388, 46
		lengthWidth, lengthHead       = 5, 18
		showsDown, showsStep, tallGet = 490, 43, atlas.LeastPx
	)
	s, at := p.head(h), p.g.Laboratory.Colour
	r := at.Drawing
	s.Card(r)
	s.Label(of.Light, r.Min.Add(image.Pt(in, lightDown)), r.Dx()-in-in, labWordPx, canvas.Sans, canvas.Start)
	left, right, getsPx := tallLeft, tallRight, tallGet
	if p.g.Wide() {
		left, right, getsPx = wideLeft, wideRight, labWordPx
	}
	box := image.Rect(r.Min.X+beamIn, r.Min.Y+beamDown, r.Max.X-beamIn, r.Min.Y+beamDown+beamHigh)
	dye := s.beam(box, left, right, of.Beam)
	x, mid := dye.Max.X+aside, (dye.Min.Y+dye.Max.Y)/2
	room := r.Max.X - x - aside/2
	if lines := s.Broken(of.Through, room, labWordPx, canvas.SansBold); len(lines) > 1 {
		for i, l := range lines { // a share too small to give
			s.Say(l, image.Pt(x, mid-shareUp-showsStep*(len(lines)-1-i)), labWordPx, canvas.SansBold, theme.Black, canvas.Start)
		}
	} else {
		s.Shrunk(of.Through, image.Pt(x, mid-shareUp), room, canvas.SansBold, canvas.Start, sharePx, atlas.LeastPx)
	}
	s.Label("gets through", image.Pt(x, mid+getsDown), r.Max.X-x, getsPx, canvas.Sans, canvas.Start)
	y := r.Min.Y + lengthDown
	s.lengthOf([2]float64{float64(dye.Min.X), float64(y)}, [2]float64{float64(dye.Max.X), float64(y)}, lengthWidth, lengthHead, theme.Black)
	s.Say(of.Deep, image.Pt((dye.Min.X+dye.Max.X)/2, y+says), atlas.KeyPx, canvas.SansBold, theme.Black, canvas.Middle)
	s.Para(of.Shows, r.Min.Add(image.Pt(in, showsDown)), r.Dx()-in-in, lines, labWordPx, showsStep)
	s.experiment(of.ExperimentPage, at)
	return s.Finish(h)
}

// beam draws one that goes from the left through dye, as tall as the share of the light still in it;
// it answers where the dye is.
func (s *sheet) beam(r image.Rectangle, left, right int, shares []float64) image.Rectangle {
	const half, edge, line = .4, 6, 3 // of the height at its tallest
	dye := image.Rect(r.Min.X+left, r.Min.Y, r.Max.X-right, r.Max.Y)
	mid, tall := float64(r.Min.Y+r.Max.Y)/2, float64(r.Dy())*half
	level := func(from, to int, share float64) image.Rectangle {
		return image.Rect(from, int(mid-tall*share), to, int(mid+tall*share))
	}
	s.Fill(dye, theme.Dye)
	s.Fill(level(r.Min.X, dye.Min.X, 1), theme.Light)
	var upper, lower points
	for i, share := range shares {
		x := float64(dye.Min.X) + float64(dye.Dx()*i)/float64(len(shares)-1)
		upper, lower = append(upper, [2]float64{x, mid - tall*share}), append(points{{x, mid + tall*share}}, lower...)
	}
	edged(s.Canvas, append(upper, lower...), theme.Light, line)
	s.Fill(level(dye.Max.X, r.Max.X, shares[len(shares)-1]), theme.Light)
	s.Outline(dye, edge, theme.Black)
	return dye
}

// The lines round a bar and under the bars.
const barEdge, barFoot = 4, 5

// Aged draws the page of paper that aged under ink (FR-099).
func (p *Painter) Aged(h worded.Head, of application.AgedPage) atlas.Drawn {
	const titlePx, inkGap, inksHead, before = atlas.LabelPx, 4, 46, 10
	s := p.head(h)
	at := p.g.Aged(len(of.Papers), len(of.Inks))
	s.Label(of.Title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, titlePx, canvas.SansBold, canvas.Start)
	order, oven := of.Ordered, of.OvenShort
	if p.g.Wide() {
		order, oven = of.Order, of.Oven
		s.standing(of, at)
	} else {
		s.lying(of, at)
	}
	s.agedKey(of.Inks, order, at.Key)
	y := at.Inks.TitleY
	s.Say("The inks", image.Pt(at.Inks.X, y), labTitlePx, canvas.SansBold, theme.Black, canvas.Start)
	y += inksHead
	for _, one := range of.InksTold {
		y = s.Para(one, image.Pt(at.Inks.X, y), at.Inks.Room, labLines, labWordPx, at.Step) + inkGap
	}
	y = s.Para(of.Quote, image.Pt(at.Heard.X, at.Heard.TitleY), at.Heard.Room, labLines, labWordPx, at.Step) + before
	s.Para(oven, image.Pt(at.Heard.X, y), at.Heard.Room, labLines, labWordPx, at.Step)
	s.Para(of.Terms, image.Pt(at.Terms.X, at.Terms.TitleY), at.Terms.Room, 1, labWordPx, at.Step)
	s.ways(of.Others)
	return s.Finish(h)
}

// ways are the buttons to the experiments beside one that has nothing to set.
func (s *sheet) ways(others []application.LaboratoryView) {
	s.Pressed(s.g.Along(len(others)), waysTo(others)...)
}

// agedKey tells the bars of a paper apart: by their colour and their order.
func (s *sheet) agedKey(inks []string, order string, at atlas.Column) {
	const wide, high, up, aside, apart = 50, 40, 33, 64, 50
	x := at.X
	for i, name := range inks {
		s.Panel(rect(x, at.TitleY-up, wide, high), 0, barEdge, theme.Aged[i], theme.Black)
		x += aside
		s.Say(name, image.Pt(x, at.TitleY), labTitlePx, canvas.Sans, theme.Black, canvas.Start)
		x += s.WidthOf(name, labTitlePx, canvas.Sans) + apart
	}
	s.Label(order, image.Pt(x, at.TitleY), at.X+at.Room-x, labWordPx, canvas.Sans, canvas.Start)
}

// The lines that say what a paper is of.
const paperPx, paperStep = atlas.LeastPx, 34

// standing draws the bars of the papers side by side.
func (s *sheet) standing(of application.AgedPage, at layout.Aged) {
	const grid, aside, drop, over, namePx, down = 2, 14, 12, 12, labTitlePx, 36
	high := func(v float64) int { return at.Bars.Max.Y - int(v*float64(at.Bars.Dy())/of.Up.To) }
	for _, m := range of.Up.Marks {
		y := high(m.At)
		s.Fill(image.Rect(at.Bars.Min.X, y-grid/2, at.Bars.Max.X, y+grid/2), theme.Grid)
		s.Say(m.Label, image.Pt(at.Bars.Min.X-aside, y+drop), labWordPx, canvas.Sans, theme.Black, canvas.End)
	}
	for i, p := range of.Papers {
		for k, v := range p.Kept {
			x, y := at.Groups[i].Min.X+(at.Bar+at.Apart)*k, high(float64(v))
			if v > 0 {
				s.Panel(image.Rect(x, y, x+at.Bar, at.Bars.Max.Y), 0, barEdge, theme.Aged[k], theme.Black)
			}
			s.Haloed(strconv.Itoa(v), image.Pt(x+at.Bar/2, y-over), labTitlePx, canvas.SansBold, canvas.Middle)
		}
		name := at.Names[i]
		s.Say(p.Name, image.Pt(name.X, name.TitleY), namePx, canvas.SansBold, theme.Black, canvas.Middle)
		for n, l := range append(s.Broken(p.Fibre, name.Room, paperPx, canvas.Sans), s.Broken(p.Size, name.Room, paperPx, canvas.Sans)...) {
			s.Label(l, image.Pt(name.X, name.TitleY+down+paperStep*n), name.Room, paperPx, canvas.Sans, canvas.Middle)
		}
	}
	s.Fill(image.Rect(at.Bars.Min.X, at.Bars.Max.Y-barFoot/2, at.Bars.Max.X, at.Bars.Max.Y+barFoot-barFoot/2), theme.Black)
}

// lying draws them under one another, each paper beside its bars.
func (s *sheet) lying(of application.AgedPage, at layout.Aged) {
	const grid, below, aside, drop = 2, 38, 14, 30
	long := func(v float64) int { return at.Bars.Min.X + int(v*float64(at.Bars.Dx())/of.Up.To) }
	for _, m := range of.Up.Marks {
		x := long(m.At)
		s.Fill(image.Rect(x-grid/2, at.Bars.Min.Y, x+grid/2, at.Bars.Max.Y), theme.Grid)
		s.Say(m.Label, image.Pt(x, at.Bars.Max.Y+below), labWordPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	for i, p := range of.Papers {
		for k, v := range p.Kept {
			x, y := long(float64(v)), at.Groups[i].Min.Y+(at.Bar+at.Apart)*k
			if v > 0 {
				s.Panel(image.Rect(at.Bars.Min.X, y, x, y+at.Bar), 0, barEdge, theme.Aged[k], theme.Black)
			}
			s.Haloed(strconv.Itoa(v), image.Pt(x+aside, y+drop), labWordPx, canvas.SansBold, canvas.Start)
		}
		name := at.Names[i]
		s.Say(p.Name, image.Pt(name.X, name.TitleY), atlas.KeyPx, canvas.SansBold, theme.Black, canvas.Start)
		for n, l := range append(s.Broken(p.Fibre, name.Room, paperPx, canvas.Sans), p.Size) {
			s.Label(l, image.Pt(name.X, name.TitleY+below+paperStep*n), name.Room, paperPx, canvas.Sans, canvas.Start)
		}
	}
	s.Fill(image.Rect(at.Bars.Min.X-barFoot/2, at.Bars.Min.Y, at.Bars.Min.X+barFoot-barFoot/2, at.Bars.Max.Y), theme.Black)
}

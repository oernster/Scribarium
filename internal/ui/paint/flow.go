package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/theme"
)

// Flow draws the page of the narrow channel (FR-076, FR-077).
func (p *Painter) Flow(h worded.Head, of application.FlowPage) atlas.Drawn {
	const (
		wideIn, tallIn, wideDown, tallDown, wideHigh, tallHigh = 40, 30, 76, 80, 212, 220
		titleDown, under                                       = 50, 102
	)
	s, at := p.head(h), p.g.Laboratory.Flow
	r := at.Drawing
	s.Card(r)
	in, down, high := tallIn, tallDown, tallHigh
	if p.g.Wide() {
		in, down, high = wideIn, wideDown, wideHigh
	}
	c := image.Rect(r.Min.X+in, r.Min.Y+down, r.Max.X-in, r.Min.Y+down+high)
	s.Say("Not to scale", image.Pt(c.Min.X, r.Min.Y+titleDown), atlas.LeastPx, canvas.Sans, theme.Black, canvas.Start)
	if of.Way != 0 {
		s.Say("fastest in the middle", image.Pt(c.Max.X, r.Min.Y+titleDown), atlas.AxisPx, canvas.Sans, theme.Black, canvas.End)
	}
	s.channelTold(of, c)
	s.channelEnds(of.Ends, image.Rect(c.Min.X, c.Max.Y+under, c.Max.X, r.Max.Y-under/8))
	s.experiment(of.ExperimentPage, at)
	return s.Finish(h)
}

// channelTold draws the channel with its settings where they belong. Where the liquid flows to the
// left the pressure stands on the right.
func (s *sheet) channelTold(of application.FlowPage, r image.Rectangle) {
	const (
		lines, inward          = 5, 1
		from, to, radiusAt     = 1, 20, 90
		width, head            = 16, 44
		length, lengthHead     = 5, 22
		px, up, down, aside    = atlas.KeyPx, 34, 50, 8
		lengthDown, lengthName = 28, 48
	)
	s.channel(r, lines, of.Way)
	across := func(hundredths int) float64 {
		if of.Way < 0 {
			hundredths = hundred - hundredths
		}
		return float64(r.Min.X) + float64(r.Dx()*hundredths)/hundred
	}
	mid, inner := float64(r.Min.Y+r.Max.Y)/2, float64(r.Dy())/2-channelWall(r)
	if of.Way != 0 {
		atlas.Pointed(s.Canvas, [2]float64{across(from), mid}, [2]float64{across(to), mid}, width, head, theme.Press)
	}
	if of.Way < 0 {
		s.Haloed(of.Pressure, image.Pt(r.Max.X-aside, int(mid)-up), px, canvas.SansBold, canvas.End)
	} else {
		s.Haloed(of.Pressure, image.Pt(r.Min.X+aside, int(mid)-up), px, canvas.SansBold, canvas.Start)
	}
	s.lengthOf([2]float64{across(radiusAt), mid}, [2]float64{across(radiusAt), mid - inner}, length, lengthHead-2, theme.Black)
	s.Haloed(of.Radius, image.Pt(int(across(radiusAt-inward)), int(mid)+down), px, canvas.SansBold, canvas.Middle)
	y := float64(r.Max.Y + lengthDown)
	s.lengthOf([2]float64{float64(r.Min.X), y}, [2]float64{float64(r.Max.X), y}, length, lengthHead, theme.Black)
	s.Say(of.Length, image.Pt(r.Min.X+r.Dx()/2, int(y)+lengthName), px, canvas.SansBold, theme.Black, canvas.Middle)
}

// channelEnds draws two channels seen from the end, true to each other, with what flows through
// each.
func (s *sheet) channelEnds(of [2]application.ChannelEnd, r image.Rectangle) {
	const (
		wideSecond, tallSecond, tallBig = 54, 50, 58
		in, edge, aside, right          = 4, 7, 20, 6
		first, second, third            = -20, 24, 66
		px                              = atlas.AxisPx
	)
	mid := float64(r.Min.Y+r.Max.Y) / 2
	big, at := float64(tallBig), tallSecond
	if s.g.Wide() {
		big, at = float64(r.Dy())/2-in, wideSecond
	}
	xs := [2]float64{float64(r.Min.X) + big, float64(r.Min.X+r.Dx()*at/hundred) + big/2}
	for i, e := range of {
		radius := big / float64(i+1)
		s.Disc(xs[i], mid, radius+edge/2, theme.Black)
		s.Disc(xs[i], mid, radius-edge/2, theme.Liquid)
		x, y := int(xs[i]+radius)+aside, int(mid)
		room := r.Max.X + right - x
		if i == 0 {
			room = int(xs[1]-big/2) - aside/2 - x
		}
		line := func(words string, down int, st canvas.Style, px int) {
			s.Shrunk(words, image.Pt(x, y+down), room, st, canvas.Start, px, atlas.LeastPx)
		}
		line(e.Radius, first, canvas.Sans, px)
		if s.g.Wide() {
			line(e.Flow+" "+e.Unit, second, canvas.SansBold, atlas.KeyPx)
			line(e.Share, third, canvas.Sans, px)
			continue
		}
		line(e.Flow, second, canvas.SansBold, px)
		if e.Short != "" {
			e.Unit += ", " + e.Short
		}
		line(e.Unit, third, canvas.Sans, px)
	}
}

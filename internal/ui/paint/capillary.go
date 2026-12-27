package paint

import (
	"image"
	"math"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/theme"
)

// Capillary draws the page of the narrow tube (FR-073 to FR-075).
func (p *Painter) Capillary(h worded.Head, of application.CapillaryPage) atlas.Drawn {
	const wideBasin, tallBasin, wideGap, tallGap, edge = 430, 270, 40, 24, 24
	s, at := p.head(h), p.g.Laboratory.Capillary
	r := at.Drawing
	s.Card(r)
	basin, gap := tallBasin, tallGap
	if p.g.Wide() {
		basin, gap = wideBasin, wideGap
	}
	s.readersTube(of, image.Rect(r.Min.X+edge, r.Min.Y, r.Min.X+edge+basin, r.Max.Y))
	s.Say("Not to scale", image.Pt(r.Min.X+edge, r.Max.Y-edge*2/3), atlas.LeastPx, canvas.Sans, theme.Black, canvas.Start)
	s.meetCases(of.Cases, image.Rect(r.Min.X+edge+basin+gap, r.Min.Y, r.Max.X, r.Max.Y))
	s.experiment(of.ExperimentPage, at)
	return s.Finish(h)
}

// upright is the angle at which a liquid's surface is level, in degrees.
const upright = 90

// readersTube draws the reader's tube in its basin, as wide as r: the liquid over the level outside,
// at it or under it, with how far.
func (s *sheet) readersTube(of application.CapillaryPage, r image.Rectangle) {
	const (
		wideAt, tallAt, half, wall = 128, 54, 26, 12
		out, foot                  = 30, 56 // of the glass over the drawing's edge and under the level
		high, lowered, rise        = 96, 150, 10
		rim, level, under          = .68, .78, 62 // of the basin; what is free under it
		lowRim, lowLevel           = .38, .48     // where the liquid is pushed out, for the room under the level
		wideOut, tallOut           = 74, 60
		lead, gap, width, head     = 44, 26, 7, 24
		aside, widePx, tallPx      = 16, 46, 38
	)
	tubeAt, arrow, px := tallAt, float64(tallOut), tallPx
	if s.g.Wide() {
		tubeAt, arrow, px = wideAt, wideOut, widePx
	}
	part := func(k float64) float64 { return float64(r.Min.Y) + k*float64(r.Dy()) }
	top, surface := part(rim), part(level)
	to := surface + foot
	column := surface
	bow := half * math.Cos(of.Angle*math.Pi/180)
	if of.Way > 0 {
		column = float64(r.Min.Y + high)
	} else if of.Way < 0 {
		top, surface = part(lowRim), part(lowLevel)
		column = surface + lowered
		to = column + foot
	}
	s.basin(image.Rect(r.Min.X, int(top), r.Max.X, r.Max.Y-under), surface)
	x := float64(r.Min.X + tubeAt)
	s.labTube(labTube{x: x, half: half, from: float64(r.Min.Y + out), to: to, wall: wall, liquid: column, bow: bow})

	value, unit := of.Height, ""
	if cut := strings.LastIndex(value, " "); cut > 0 {
		value, unit = value[:cut], value[cut+1:]
	}
	ax, mid := x+arrow, (column+surface)/2
	if of.Way == 0 {
		mid = surface - lowered/2
	} else {
		reaches := column + bow
		s.Line(x+lead, reaches, ax+gap, reaches, thin-1, theme.Black)
		s.lengthOf([2]float64{ax, reaches}, [2]float64{ax, surface}, width, head, theme.Pull)
	}
	left, room := int(ax)+aside, r.Max.X-int(ax)-aside-aside/2
	for i, words := range []string{value, unit} {
		at := s.Fitting(words, room, canvas.SansBold, px, atlas.LeastPx)
		if s.WidthOf(words, at, canvas.SansBold) > room {
			s.Cut = append(s.Cut, words)
		}
		s.Haloed(words, image.Pt(left, int(mid)-thin+(px+thin)*i), at, canvas.SansBold, canvas.Start)
	}
}

// meetCases draws the ways a liquid can meet the tube one under another, a thick line round the
// reader's.
func (s *sheet) meetCases(of []application.MeetCase, r image.Rectangle) {
	const (
		over, air, round, edge         = 14, 4, 8, 8
		level, in, half, wall, foot    = .52, 8, 18, 7, .32
		shift, bow                     = 46, .7
		wideMid, tallMid               = 62, 50
		wideText, tallText, tallPx     = 134, 104, 32
		headDown, wordsDown, step, few = 50, 92, 40, 3
	)
	mid, text, px, free := tallMid, tallText, tallPx, over
	if s.g.Wide() {
		mid, text, px = wideMid, wideText, atlas.AxisPx
	}
	each := (r.Dy() - over - over) / len(of)
	for i, c := range of {
		b := image.Rect(r.Min.X-edge, r.Min.Y+over+each*i, r.Max.X-free+air, r.Min.Y+over+each*(i+1))
		if c.Now {
			s.Outline(image.Rect(b.Min.X, b.Min.Y+air/2, b.Max.X, b.Max.Y-air/2), round, theme.Black)
		}
		surface := float64(b.Min.Y) + level*float64(each)
		x := float64(r.Min.X + mid)
		wide := float64(mid - in)
		dish := points{{x - wide, surface}, {x + wide, surface}, {x + wide, float64(b.Max.Y - over)}, {x - wide, float64(b.Max.Y - over)}}
		liquid(s.Canvas, dish)
		s.Line(x-wide, surface, x+wide, surface, thin-1, theme.Black)
		cos := math.Cos(c.Angle * math.Pi / 180)
		up := 0.0
		if c.Angle < upright {
			up = shift
		} else if c.Angle > upright {
			up = -shift * 3 / 4
		}
		s.labTube(labTube{x: x, half: half, from: float64(b.Min.Y + over), to: surface + foot*float64(each), wall: wall, liquid: surface - up, bow: half * bow * cos})
		left := r.Min.X + text
		room := b.Max.X - round - left
		s.Label(c.Head, image.Pt(left, b.Min.Y+headDown), room, labTitlePx, canvas.SansBold, canvas.Start)
		s.Para(c.Words, image.Pt(left, b.Min.Y+wordsDown), room, few, px, step)
	}
}

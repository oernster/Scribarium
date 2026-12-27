package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/ui/theme"
)

// The name of a part that is shown larger stands so far under its ring.
const closerNameDown = 46

// closer draws a part of a mechanism larger in a ring about mid.
func (s *sheet) closer(of *application.Closer, mid image.Point) {
	const line, edge = 5, 7
	r := s.g.Mechanisms.CloserReach
	box := image.Rect(mid.X-r, mid.Y-r, mid.X+r, mid.Y+r)
	apart := *s.Sheet
	apart.Img = image.NewRGBA(box)
	in := &sheet{Sheet: &apart, g: s.g}
	in.Fill(box, theme.White)
	at, _ := atlas.PlaceBox(of.Box, box, false)
	in.works(of.Works, at, line, wideGrain)
	for _, a := range of.Arrows {
		way := atlas.Way{Thick: 8, Head: 26}
		if a.What == mechanisms.OfInk {
			way = atlas.Way{Thick: 14, Head: 40}
		}
		in.goes(a, at, way)
	}
	x, y, reach := float64(mid.X), float64(mid.Y), float64(r)
	s.Paint(box, func(px, py float64) (color.RGBA, bool) {
		return in.Img.RGBAAt(int(px), int(py)), math.Hypot(px-x, py-y) < reach
	})
	s.Ring(x, y, reach+edge/2.0, edge, theme.Closer)
}

// closerBeside draws it among the words of a page that lies, under the height y, with what tells
// ink from air to its right.
func (s *sheet) closerBeside(of *application.Closer, y int) {
	const in, apart, up = 6, 40, 112
	m := s.g.Mechanisms
	mid := image.Pt(m.Words.X+m.CloserReach+in, y+m.CloserReach)
	s.closer(of, mid)
	s.Label(of.Title, image.Pt(m.Words.X, mid.Y+m.CloserReach+closerNameDown), m.Words.Room, atlas.AxisPx, canvas.SansBold, canvas.Start)
	x := mid.X + m.CloserReach + apart
	s.matters(of.Key, image.Pt(x, mid.Y-up), m.Words.X+m.Words.Room-x)
}

// closerIn draws it in the frame of a page that stands, at the right, over what tells ink from air.
func (s *sheet) closerIn(of *application.Closer, frame image.Rectangle) {
	const aside, down, under, wider = 34, 60, 116, 34
	r := s.g.Mechanisms.CloserReach
	mid := image.Pt(frame.Max.X-r-aside, frame.Min.Y+r+down)
	s.closer(of, mid)
	s.Label(of.Title, image.Pt(mid.X, mid.Y+r+closerNameDown), r+r+aside+aside, atlas.AxisPx, canvas.SansBold, canvas.Middle)
	s.matters(of.Key, image.Pt(mid.X-r-6, mid.Y+r+under), r+r+wider)
}

// matters draws what tells ink from air: a piece of each with its word.
func (s *sheet) matters(of []application.Told, at image.Point, room int) {
	const (
		wide, tall, edge, step, beside = 84, 74, 4, 126, 104
		px, line, first, alone         = 36, 42, 32, 16
		from, to                       = 64, 10
	)
	for _, k := range of {
		box := image.Rect(at.X, at.Y, at.X+wide, at.Y+tall)
		s.grained([][][2]float64{canvas.RoundRectPoints(box, 0)}, k.Of, wideGrain, 1)
		s.Panel(box, 0, edge, nil, theme.Black)
		if k.Goes {
			fill := theme.Air
			if k.Of == mechanisms.Ink {
				fill = theme.Ink
			}
			mid := float64(at.X + wide/2)
			s.Way([][2]float64{{mid, float64(at.Y + from)}, {mid, float64(at.Y + to)}}, atlas.Way{Thick: 9, Head: 28, Fill: fill})
		}
		lines := s.Broken(k.Words, room-beside, px, canvas.Sans)
		y := at.Y + first
		if len(lines) == 1 {
			y += alone
		}
		for _, l := range lines {
			s.Label(l, image.Pt(at.X+beside, y), room-beside, px, canvas.Sans, canvas.Start)
			y += line
		}
		at.Y += step
	}
}

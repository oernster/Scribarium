package paint

import (
	"image"
	"image/color"
	"math"
	"slices"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/ui/theme"
)

// Every mechanism that does not go by stages has one drawing (FR-033), 200 units long and 80 tall
// about the middle, its point to the left. Each has a function of its own with its main sizes named
// at its head; it answers the names of its parts with a place on each. The files
// mechanisms_points.go, mechanisms_fillers.go, mechanisms_writers.go and mechanisms_sensed.go hold
// them.
var stills = map[string]func(*still) []mark{
	"wedge_stylus": wedgeStylus, "reed_pen": reedPen, "cut_quill": cutQuill, "ruling_pen": rulingPen, "technical_pen": technicalPen,
	"eyedropper_filler": eyedropperFiller, "button_filler": buttonFiller, "capillary_filler": capillaryFiller, "converter": converter,
	"wooden_pencil": woodenPencil, "clutch_pencil": clutchPencil, "pressurised_ballpoint": pressurisedBallpoint, "rollerball": rollerball,
	"gel_pen": gelPen, "fibre_tip": fibreTip, "ink_brush": inkBrush,
	"light_pen": lightPen, "passive_capacitive": passiveCapacitive, "active_capacitive": activeCapacitive, "dot_camera_pen": dotCameraPen, "electronic_paper": electronicPaper,
}

// The room a still drawing takes, with the lines round it.
const (
	stillWide = 204
	stillTall = 84
)

// mark is the name of a part with a place on it. Under is whether the name stands under the drawing.
type mark struct {
	name  string
	x, y  float64
	under bool
}

// hand is how a still is drawn: how thick its lines are, by those of a card, with how far apart
// the marks of ink and air are, in the units of the drawing or in pixels.
type hand struct {
	line, units, pixels float64
}

var (
	asCard = hand{line: 1, units: 11}
	asPage = hand{line: .4, pixels: wideGrain}
)

// still is one being drawn.
type still struct {
	*atlas.Sheet
	line, tile, pixel float64
}

// still draws a mechanism's one drawing as large as r holds. It answers the names of its parts
// with where the drawing's points are; nil where there is no drawing.
func (s *sheet) still(id string, r image.Rectangle, by hand) ([]mark, func(mark) [2]float64) {
	draw, ok := stills[id]
	if !ok {
		return nil, nil
	}
	scale, mid := math.Min(float64(r.Dx())/stillWide, float64(r.Dy())/stillTall), r.Min.Add(r.Size().Div(2))
	on := *s.Sheet
	on.Canvas = s.Within(scale, mid)
	tile := by.units
	if by.pixels > 0 {
		tile = by.pixels / scale
	}
	marks := draw(&still{Sheet: &on, line: by.line, tile: tile, pixel: 1 / scale})
	return marks, func(m mark) [2]float64 {
		return [2]float64{float64(mid.X) + scale*m.x, float64(mid.Y) + scale*m.y}
	}
}

// path is a line of points being drawn.
type path points

func from(x, y float64) path { return path{{x, y}} }

// to goes straight on through more points, each across then down.
func (p path) to(xy ...float64) path {
	for i := 0; i+1 < len(xy); i += 2 {
		p = append(p, [2]float64{xy[i], xy[i+1]})
	}
	return p
}

// bend goes on to x, y in a curve drawn toward a place.
func (p path) bend(byX, byY, x, y float64) path {
	return append(append(p, curved(p[len(p)-1], [2]float64{byX, byY}, [2]float64{x, y})[1:]...), [2]float64{x, y})
}

// square is a box of a size with its left upper corner at x, y.
func square(x, y, wide, tall float64) path {
	return from(x, y).to(x+wide, y, x+wide, y+tall, x, y+tall)
}

// part draws a filled shape with a line round it; nil fills it with nothing, a line of 0 is none.
func (d *still) part(of path, fill color.Color, line float64) {
	if fill != nil {
		d.Polygon(of, fill)
	}
	if line > 0 {
		d.Round(of, line*d.line)
	}
}

// held fills a shape with ink or air.
func (d *still) held(of path, what mechanisms.Matter, line float64) {
	d.grainedStill(of, what)
	d.part(of, nil, line)
}

func (d *still) grainedStill(of path, what mechanisms.Matter) {
	(&sheet{Sheet: d.Sheet}).grained([][][2]float64{of}, what, d.tile, d.pixel)
}

// lines draws lines no thicker on a page than on a card; body those that are as thick as the part
// they stand for.
func (d *still) lines(col color.Color, line float64, of ...path) { d.body(col, line*d.line, of...) }

func (d *still) body(col color.Color, line float64, of ...path) {
	for _, p := range of {
		screens.Strokes(d.Canvas, col, line, p)
	}
}

// ball draws a disc with a line round it.
func (d *still) ball(x, y, r float64, fill color.Color, line float64) {
	d.Disc(x, y, r+line*d.line/2, theme.Black)
	d.Disc(x, y, r-line*d.line/2, fill)
}

// marked writes the names of a still's parts over and under it, each on a line straight to its
// part, all within frame.
func (s *sheet) marked(of []mark, on func(mark) [2]float64, art, frame image.Rectangle) {
	const clear, apart, inside = 34, 62, 8 // from the drawing to the nearest names; from one row to the next
	n := 0
	for _, under := range []bool{false, true} {
		var names []tag
		for _, m := range of {
			if m.under == under {
				at := on(m)
				names = append(names, tag{name: m.name, to: at, wide: s.WidthOf(m.name, atlas.AxisPx, canvas.SansBold)})
			}
		}
		y, down := art.Min.Y-clear, -apart
		if under {
			y, down = art.Max.Y+clear, apart
		}
		if !placed(names, y, down, frame.Inset(inside)) {
			s.Cut = append(s.Cut, "the names of the parts lie over each other")
		}
		slices.SortStableFunc(names, func(a, b tag) int { return a.at.X - b.at.X })
		for _, t := range names {
			s.leader([2]float64{float64(t.at.X), float64(t.at.Y)}, t.to)
		}
		for _, t := range names {
			n++
			s.dot(t.to)
			s.tagged(t, n)
		}
	}
}

// tag is a name in its place: its number stands at At and the words to the right of that;
// back is to the left.
type tag struct {
	name string
	to   [2]float64
	wide int
	at   image.Point
	back bool
}

// box is what a tag takes.
func (t tag) box() image.Rectangle {
	const beside, half = 36, atlas.NumberReach
	r := image.Rect(t.at.X-half, t.at.Y-half, t.at.X+beside+t.wide, t.at.Y+half)
	if t.back {
		r = image.Rect(t.at.X-beside-t.wide, t.at.Y-half, t.at.X+half, t.at.Y+half)
	}
	return r
}

// placed puts each name in a row of its own from the height y on, straight over or under its
// part, so that no line to a part goes through another name. It answers whether there is a way.
func placed(of []tag, y, down int, frame image.Rectangle) bool {
	var try func(row int, left []int) bool
	try = func(row int, left []int) bool {
		if len(left) == 0 {
			return apartFrom(of)
		}
		for i, n := range left {
			rest := slices.Concat(left[:i:i], left[i+1:])
			for _, back := range []bool{false, true} {
				of[n].at, of[n].back = image.Pt(int(of[n].to[0]), y+row*down), back
				if of[n].box().In(frame) && try(row+1, rest) {
					return true
				}
			}
		}
		return false
	}
	all := make([]int, len(of))
	for i := range all {
		all[i] = i
	}
	return try(0, all)
}

// apartFrom reports whether no line from a name to its part goes through another name.
func apartFrom(of []tag) bool {
	const air = 6
	for i, t := range of {
		low, high := min(t.at.Y, int(t.to[1])), max(t.at.Y, int(t.to[1]))
		way := image.Rect(t.at.X-air, low, t.at.X+air, high)
		for j, o := range of {
			if i != j && way.Overlaps(o.box()) {
				return false
			}
		}
	}
	return true
}

// tagged writes a name with its number.
func (s *sheet) tagged(t tag, n int) {
	const beside, drop = 36, 12
	x, a := t.at.X+beside, canvas.Start
	if t.back {
		x, a = t.at.X-beside, canvas.End
	}
	s.Say(t.name, image.Pt(x, t.at.Y+drop), atlas.AxisPx, canvas.SansBold, theme.Black, a)
	s.Numbered(t.at, n)
}

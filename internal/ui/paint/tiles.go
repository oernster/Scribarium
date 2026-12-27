package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/ui/theme"
)

// hundred is all of a side, of which the tiles' parts take so many.
const hundred = 100

// share is a part of r: from a place across and down it to another, each in hundredths.
func share(r image.Rectangle, left, top, right, foot int) image.Rectangle {
	return image.Rect(r.Min.X+r.Dx()*left/hundred, r.Min.Y+r.Dy()*top/hundred, r.Min.X+r.Dx()*right/hundred, r.Min.Y+r.Dy()*foot/hundred)
}

// The keys of the photographs that are no object's.
const (
	ofAnInk    = "ink-"
	ofAKind    = "kind-"
	ofASurface = "surface-"
	ofAPerson  = "portrait-"
	ofAMoment  = "moment-"
)

// photographed shows small photographs, each in its part of a tile.
func (p *Painter) photographed(s *sheet, keys []string, in ...image.Rectangle) {
	var shown []atlas.Shown
	for i, key := range keys {
		shown = append(shown, atlas.Shown{Key: key, Held: true, Box: in[i]})
	}
	s.Photographs(p.photographs, true, false, shown...)
}

// collectionTile shows a tall object beside two that lie.
func (p *Painter) collectionTile(s *sheet, r image.Rectangle, of [3]string) {
	const left, right, over, under = 42, 45, 56, 58
	p.photographed(s, of[:], share(r, 0, 0, left, hundred), share(r, right, 0, hundred, over), share(r, right, under, hundred, hundred))
}

func (p *Painter) makersTile(s *sheet, r image.Rectangle, of [3]string) {
	const apart = 12
	p.photographed(s, []string{ofAPerson + of[0], ofAPerson + of[1], ofAPerson + of[2]}, atlas.Grid(r, len(of), 1, apart)...)
}

func (p *Painter) inksTile(s *sheet, r image.Rectangle, of [2]string) {
	const apart = 14
	p.photographed(s, []string{ofAnInk + of[0], ofAnInk + of[1]}, atlas.Grid(r, len(of), 1, apart)...)
}

func (p *Painter) surfacesTile(s *sheet, r image.Rectangle, of [2]string) {
	const left, right = 27, 29
	p.photographed(s, []string{ofASurface + of[0], ofASurface + of[1]}, share(r, 0, 0, left, hundred), share(r, right, 0, hundred, hundred))
}

// timelineTile shows a mark for each moment.
func (s *sheet) timelineTile(r image.Rectangle, years []int) {
	const (
		inside, down     = 4, 66 // how far down the line is, in hundredths
		low, high        = -3400, 2060
		mark, wide, line = 86, 4, 5
		tick, wordsDown  = 16, 54
	)
	x, w, y := float64(r.Min.X+inside), float64(r.Dx()-inside-inside), float64(r.Min.Y+r.Dy()*down/hundred)
	at := func(year int) float64 { return x + float64(year-low)/(high-low)*w }
	s.Line(x, y, x+w, y, line, theme.Black)
	for _, v := range years {
		left := int(at(v)) - wide/2
		s.Fill(image.Rect(left, int(y)-mark, left+wide, int(y)), theme.Dated)
	}
	// The words at the ends stand a little outside their ticks, so that they part from the middle.
	for _, v := range []struct {
		year, aside int
		name        string
		a           canvas.Anchor
	}{{-3000, -22, "3000 BC", canvas.Start}, {0, 0, "AD 1", canvas.Middle}, {2000, 18, "2000", canvas.End}} {
		s.Line(at(v.year), y, at(v.year), y+tick, line, theme.Black)
		s.Say(v.name, image.Pt(int(at(v.year))+v.aside, int(y)+wordsDown), atlas.LeastPx, canvas.Sans, theme.Black, v.a)
	}
}

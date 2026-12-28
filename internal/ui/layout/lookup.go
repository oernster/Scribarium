package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// The rows of the lookup.
const (
	leastRow, mostRow = 92, 104 // how tall one is; the most is where a page has few
	lookupColumns     = 2
	lookupBelow       = 8 // how far the last row reaches past the page's parts
	lookupGap         = 12
	letterGap         = 8
)

// Lookup is where the parts of the list of the makers of a craft sit: the choice of a craft over
// the letters over the rows.
type Lookup struct {
	Crafts, Letters []image.Rectangle
	Bar             image.Rectangle
	Each            int // how many makers a page holds
	foot            int
}

// LookedUp are the places for so many crafts, letters and makers. Makers that all stand on one page
// have no letters, which would lead nowhere.
func (g Geometry) LookedUp(crafts, letters, makers int) Lookup {
	const craftTall, craftStep, craftsWide, craftsTall = 78, 90, 6, 3
	const letterTall, letterStep, lettersWide, lettersTall = 72, 84, 26, 13
	x, w := g.Across()
	inARow, strip := craftsTall, lettersTall
	if g.Wide() {
		inARow, strip = craftsWide, lettersWide
	}
	l := Lookup{foot: g.End() + lookupBelow}
	y := atlas.PageTop
	put := func(n, inARow, tall, step, apart int) (out []image.Rectangle) {
		across := min(n, inARow)
		for i := range n {
			cells := atlas.Grid(rect(x, y+step*(i/inARow), w, tall), across, 1, apart)
			out = append(out, cells[i%inARow])
		}
		y += step * over(n, inARow)
		return out
	}
	each := func(top int) int { return lookupColumns * ((l.foot - top - atlas.HeadBar) / leastRow) }
	l.Crafts = put(crafts, inARow, craftTall, craftStep, lookupGap)
	if each(y) < makers {
		l.Letters = put(letters, strip, letterTall, letterStep, letterGap)
	}
	l.Each, l.Bar = each(y), rect(x, y, w, atlas.HeadBar)
	return l
}

// over is n by a whole number, the part that is left as one more.
func over(n, by int) int { return (n + by - 1) / by }

// Rows are the places of n makers on a page, down the first column and then the second.
func (l Lookup) Rows(n int) (out []image.Rectangle) {
	const apart = 40
	rows := l.Each / lookupColumns
	step := (l.foot - l.Bar.Max.Y) / rows
	if n < l.Each {
		rows, step = over(n, lookupColumns), min(step, mostRow)
	}
	columns := atlas.Grid(image.Rect(l.Bar.Min.X, l.Bar.Max.Y, l.Bar.Max.X, l.foot), lookupColumns, 1, apart)
	for i := range n {
		c := columns[i/rows]
		out = append(out, rect(c.Min.X, c.Min.Y+step*(i%rows), c.Dx(), step))
	}
	return out
}

// Countries are the places for so many countries, down each column, with the line of words under
// them.
func (g Geometry) Countries(n int) (bar image.Rectangle, of []image.Rectangle, wordsY int) {
	const wide, tall, most, words, up = 4, 3, 96, 54, 6
	x, w := g.Across()
	bar = rect(x, atlas.PageTop, w, atlas.HeadBar)
	across := tall
	if g.Wide() {
		across = wide
	}
	top, rows := bar.Max.Y+lookupGap, over(n, across)
	step := min((g.End()-words-top)/rows, most+lookupGap)
	columns := atlas.Grid(rect(x, top, w, step), across, 1, lookupGap)
	for i := range n {
		c := columns[i/rows]
		of = append(of, rect(c.Min.X, top+step*(i%rows), c.Dx(), step-lookupGap))
	}
	return bar, of, g.End() - up
}

// Looked is where the parts of the page of a maker who is in the lookup alone sit: the words over
// the facts, which have the firms founded near then beside them on a wide page, under them on a
// tall one.
type Looked struct {
	Life, Role, Told atlas.Column
	Facts            int // how wide they are
	Aside            int // from them to the firms; 0 where those stand under them
	Leads            atlas.Leads
}

// NearTall is how tall the row of a firm founded near then is.
const NearTall = leastRow

// Looked are those places.
func (g Geometry) Looked() Looked {
	const life, role, told, facts, aside = 44, 98, 166, 1000, 40
	x, w := g.Across()
	at := func(y int) atlas.Column { return atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + y} }
	l := Looked{Life: at(life), Role: at(role), Told: at(told), Facts: w, Leads: g.Leads(x, w)}
	if g.Wide() {
		l.Facts, l.Aside = facts, aside
	}
	return l
}

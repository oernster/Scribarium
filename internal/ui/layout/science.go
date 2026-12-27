package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Science is where the parts of the pages of this subject sit.
type Science struct {
	Principle Principle
	Climb     Climb
	Hardness  Hardness
}

// Cells is the heading of a group with a place for each of its principles.
type Cells struct {
	Bar image.Rectangle
	Of  []image.Rectangle
}

// Principle is where the parts of the page of one sit. One with a formula has it beside its drawing,
// in Drawing, with its words Under both. One without has its drawing in Alone with its words Beside
// it, then under it; Beside has no room where the words are all under it.
type Principle struct {
	Drawing, Alone image.Rectangle
	Formula        Formula
	Beside, Under  atlas.Column
	Turn           int // where words go on under the drawing
	Leads          atlas.Leads
}

// Formula is where one stands, about the middle of a column with its letters under it. Px is how
// large it is; At its line; First the line of the first letter.
type Formula struct {
	atlas.Column
	Px, At, First int
	Gap           int // from the words of a letter to the next one, over their step
}

// Climb is where the parts of the page of how high a liquid climbs sit: its drawing with the tubes
// at some places across it, its formula, then its words with what is worked out under them.
type Climb struct {
	Drawing image.Rectangle
	Tubes   [3]float64
	Down    int // what the drawing leaves over and under the highest column
	Formula Formula
	Told    atlas.Column
	Px      int // the size of the words
	Step    int
	Bar     int // from the line after the last of them to the heading
	Deep    int // how tall a case is
	Beside  bool
	After   int // from the cases to the line under them
}

func (g *Geometry) science() {
	g.Science = Science{Principle: g.principle(), Climb: g.climb(), Hardness: g.hardness()}
}

// Principles is where the principles of some groups stand on a page of the list: so many of each,
// in rows as even as they can be.
func (g Geometry) Principles(counts []int) (out []Cells) {
	const gap, wideMost, tallMost = 20, 6, 4
	most := tallMost
	if g.Wide() {
		most = wideMost
	}
	rows, all := make([][]int, len(counts)), 0
	for i, n := range counts {
		down := (n + most - 1) / most
		for r := range down {
			across := n / down
			if r < n%down {
				across++
			}
			rows[i] = append(rows[i], across)
		}
		all += down
	}
	x, w := g.Across()
	y := atlas.PageTop
	high := (g.End() - y - len(counts)*atlas.HeadBar - (len(counts)-1)*gap) / max(1, all)
	for _, group := range rows {
		c := Cells{Bar: rect(x, y, w, atlas.HeadBar)}
		y += atlas.HeadBar
		for _, across := range group {
			for i := range across {
				c.Of = append(c.Of, image.Rect(x+w*i/across, y, x+w*(i+1)/across, y+high))
			}
			y += high
		}
		y += gap
		out = append(out, c)
	}
	return out
}

func (g *Geometry) principle() Principle {
	const lineDown = 56 // from a drawing to the first line under it
	x, w := g.Across()
	p := Principle{Leads: g.Leads(x, w)}
	if g.Wide() {
		const wide, high, apart = 900, 500, 50
		p.Drawing = rect(x, atlas.PageTop, wide, high)
		p.Alone = p.Drawing
		right := atlas.Column{X: x + wide + apart, Room: w - wide - apart, TitleY: atlas.PageTop + 38}
		p.Formula = Formula{Column: right, Px: 64, At: 240, First: 350, Gap: 22}
		p.Beside, p.Turn = right, atlas.PageTop+high
	} else {
		const wide, high, tall, apart = 700, 560, 600, 40
		p.Drawing = rect(x, atlas.PageTop, wide, high)
		p.Alone = rect(x, atlas.PageTop, w, tall)
		p.Formula = Formula{Column: atlas.Column{X: x + wide + apart, Room: w - wide - apart}, Px: 64, At: 240, First: 360, Gap: 22}
	}
	p.Under = atlas.Column{X: x, Room: w, TitleY: lineDown}
	return p
}

func (g *Geometry) climb() Climb {
	const lineDown = 56
	x, w := g.Across()
	if g.Wide() {
		const wide, high, apart = 900, 590, 50
		return Climb{
			Drawing: rect(x, atlas.PageTop, wide, high), Tubes: [3]float64{100, 285, 532}, Down: 310,
			Formula: Formula{Column: atlas.Column{X: x + wide + apart, Room: w - wide - apart}, Px: 74, At: 254, First: 378, Gap: 26},
			Told:    atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + high + lineDown}, Px: atlas.KeyPx, Step: 47, Bar: -14, Deep: 64, Beside: true, After: 44,
		}
	}
	const wide, high, apart = 700, 872, 40
	return Climb{
		Drawing: rect(x, atlas.PageTop, wide, high), Tubes: [3]float64{72, 222, 462}, Down: 360,
		Formula: Formula{Column: atlas.Column{X: x + wide + apart, Room: w - wide - apart}, Px: 78, At: 270, First: 410, Gap: 52},
		Told:    atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + high + lineDown}, Px: atlas.SmallPx, Step: 52, Bar: 6, Deep: 190, After: 56,
	}
}

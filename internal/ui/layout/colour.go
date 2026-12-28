package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// colour is the experiment of light through a dye.
func (g *Geometry) colour() Experiment {
	e := g.tried([]int{1, 2}, 18, 110, 442, 58)
	e.Along = true
	const percent = 20 // more room for the names of its scale
	if g.Wide() {
		e.Chart.Box.Min.X += percent
		return e.settled(g, 696, atlas.LongPx, 0, 0, 30, 20)
	}
	e = e.settled(g, 1080, atlas.LongPx, 1116, 530, 30, 98)
	e.Chart.Box.Min.X += percent
	return e
}

// Aged is where the parts of the page of paper that aged sit: a group of bars for each paper, which
// stand up where the page is wide and lie where it is tall.
type Aged struct {
	Title, Key atlas.Column
	Bars       image.Rectangle // what the scale spans
	Groups     []image.Rectangle
	// Bar is how thick a bar is and Apart what is between two of a group.
	Bar, Apart  int
	Names       []atlas.Column // of the papers: in the middle where the page is wide, else from X
	Inks, Heard atlas.Column   // what the inks are; what is quoted and what it does not tell
	Step        int
	Terms       atlas.Column
}

// Aged is that page for so many papers with so many bars each.
func (g Geometry) Aged(papers, bars int) (a Aged) {
	const titleY, keyY = 184, 245
	x, end := g.edge(), g.Width-g.edge()
	whole := func(y int) atlas.Column { return atlas.Column{X: x, Room: end - x, TitleY: y} }
	a.Title, a.Key = whole(titleY), whole(keyY)
	if g.Wide() {
		const side, down = 7, 44
		a.Bars, a.Bar, a.Apart, a.Step = rect(130, 300, 1990, 410), 54, 6, 42
		for _, r := range atlas.Grid(a.Bars, papers, 1, 0) {
			a.Names = append(a.Names, atlas.Column{X: r.Min.X + r.Dx()/2, Room: r.Dx() - side - side, TitleY: r.Max.Y + down})
			in := (r.Dx() - bars*(a.Bar+a.Apart) + a.Apart) / 2
			r.Min.X += in
			a.Groups = append(a.Groups, r)
		}
		a.Inks, a.Heard = atlas.Column{X: 40, Room: 1000, TitleY: 990}, atlas.Column{X: 1100, Room: 1020, TitleY: 990}
		a.Terms = whole(1256)
		return a
	}
	const top, each, in, room, down = 290, 164, 8, 470, 36
	a.Bars, a.Bar, a.Apart, a.Step = rect(560, top, 900, each*papers), 34, 3, 39
	for i := range papers {
		y := top + each*i + in
		a.Groups = append(a.Groups, rect(a.Bars.Min.X, y, a.Bars.Dx(), each-in))
		a.Names = append(a.Names, atlas.Column{X: x, Room: room, TitleY: y + down})
	}
	a.Inks, a.Heard = atlas.Column{X: 60, Room: 740, TitleY: 1538}, atlas.Column{X: 840, Room: 720, TitleY: 1538}
	a.Terms = whole(1786)
	return a
}

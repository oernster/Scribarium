package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Matter is where the parts of the page of one ink or of one surface sit: its photograph from the
// top left, its words beside that. Aside is what comes under the photograph in landscape and
// Under what does so beside it; in portrait all of that goes under both, over the page's width.
type Matter struct {
	Photo   image.Rectangle // as tall as it is drawn; what else a page has may move its foot
	Words   atlas.Column
	X, Room int
	Least   int // how short a photograph may be made
}

// Listed is where the groups of a list go that a page has: a bar over the cells of each.
type Listed struct {
	Bars  []image.Rectangle
	Cells [][]image.Rectangle
}

const (
	groupsApart = 14
	besidePhoto = 40
)

// rowsOf is how the cells of a group stand in rows: no more than most in one, the longer rows
// first. Eight go in fours.
func rowsOf(n, most int) (rows []int) {
	const even = 4
	if n == even+even {
		most = even
	}
	down := (n + most - 1) / most
	for left := down; left > 0; left-- {
		across := (n + left - 1) / left
		rows, n = append(rows, across), n-across
	}
	return rows
}

// Listed are the places of groups with so many things each.
func (g *Geometry) Listed(counts ...int) (out Listed) {
	const mostWide, mostTall = 6, 4
	most := mostTall
	if g.Wide() {
		most = mostWide
	}
	var rows [][]int
	all := 0
	for _, n := range counts {
		of := rowsOf(n, most)
		rows, all = append(rows, of), all+len(of)
	}
	x, w := g.Across()
	bars := len(counts) * atlas.HeadBar
	high := (g.End() - atlas.PageTop - bars - (len(counts)-1)*groupsApart - all*groupsApart) / max(all, 1)
	y := atlas.PageTop
	for _, of := range rows {
		out.Bars = append(out.Bars, image.Rect(x, y, x+w, y+atlas.HeadBar))
		y += atlas.HeadBar + groupsApart
		var cells []image.Rectangle
		for _, across := range of {
			cells = append(cells, atlas.Grid(image.Rect(x, y, x+w, y+high), across, 1, groupsApart)...)
			y += high + groupsApart
		}
		out.Cells = append(out.Cells, cells)
	}
	return out
}

// matter is the page of one thing whose photograph takes so much, no shorter than least.
func (g *Geometry) matter(wide, tall image.Point, least int) Matter {
	x, w := g.Across()
	size := tall
	if g.Wide() {
		size = wide
	}
	photo := image.Rectangle{Min: image.Pt(x, atlas.PageTop), Max: image.Pt(x+size.X, atlas.PageTop+size.Y)}
	beside := photo.Max.X + besidePhoto
	return Matter{Photo: photo, Words: atlas.Column{X: beside, Room: x + w - beside, TitleY: atlas.PageTop}, X: x, Room: w, Least: least}
}

func (g *Geometry) inks() {
	const wide, high, tall, down, least = 830, 640, 700, 592, 400
	g.Inks = g.matter(image.Pt(wide, high), image.Pt(tall, down), least)
}

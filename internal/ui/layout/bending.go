package layout

import "remarkablepro-common/ui/atlas"

// bending is the page of the pressed strip.
func (g *Geometry) bending() Experiment {
	e := g.tried([]int{2, 2, 1}, 14, 13, 558, 62)
	e.Warning = e.Rows
	if g.Wide() {
		e.Warning.TitleY = 744
		return e.settled(g, 810, atlas.SmallPx, 0, 0, 30, 14)
	}
	return e.warned(g)
}

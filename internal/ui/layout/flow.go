package layout

import "remarkablepro-common/ui/atlas"

// flow is the page of the narrow channel.
func (g *Geometry) flow() Experiment {
	e := g.tried([]int{2, 2}, 18, 54, 446, 64)
	e.Warning = e.Rows
	if g.Wide() {
		e.Warning.TitleY = 642
		return e.settled(g, 760, atlas.LabelPx, 0, 0, 30, 22)
	}
	return e.warned(g)
}

// warned is the rest of a page in portrait with its warning under the figures.
func (e Experiment) warned(g *Geometry) Experiment {
	e.Warning.TitleY = 992
	return e.settled(g, 1064, atlas.LabelPx, 1100, 540, 30, 102)
}

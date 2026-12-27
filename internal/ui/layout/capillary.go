package layout

import "remarkablepro-common/ui/atlas"

// capillary is the page of the narrow tube.
func (g *Geometry) capillary() Experiment {
	e := g.tried([]int{2, 2, 1}, 14, 13, 556, 60)
	if g.Wide() {
		return e.settled(g, 750, atlas.SmallPx, 0, 0, 28, 12)
	}
	return e.settled(g, 1012, atlas.LabelPx, 1044, 590, 28, 104)
}

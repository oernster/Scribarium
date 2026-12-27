package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Hardness is where the parts of the chart of the pencil leads sit: the title over it, the grades in
// a column of their own, then the bars in Bars, one in each step of Step from its top. A bar leaves
// Inset free on either side.
type Hardness struct {
	Title       atlas.Column
	Bars        image.Rectangle // as wide as the scale; as tall as one step
	Step, Inset int
	// Told is how far under the chart its words start and Bar how far under them the heading is;
	// Care is from that heading to its first line, Between from one to the next, each of so many
	// lines at most.
	Told, Bar, Care, Between, Lines int
}

func (g *Geometry) hardness() Hardness {
	const names, after, titleDown, one, two = 330, 60, 48, 1, 2
	x, w := g.Across()
	h := Hardness{Title: atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + titleDown}}
	top := 330
	h.Step, h.Inset, h.Told, h.Bar, h.Care, h.Between, h.Lines = 114, 20, 66, 10, 62, 16, two
	if g.Wide() {
		top = 314
		h.Step, h.Inset, h.Told, h.Bar, h.Care, h.Between, h.Lines = 68, 12, 58, -18, 48, 0, one
	}
	h.Bars = rect(x+names, top, w-names-after, h.Step)
	return h
}

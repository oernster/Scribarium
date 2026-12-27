package layout

import (
	"fmt"
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
)

// labLayouts are the two layouts by their names.
var labLayouts = map[surface.Layout]Geometry{surface.Landscape: For(surface.Landscape), surface.Portrait: For(surface.Portrait)}

// labApart holds places to standing in the page over the foot, none over another.
func labApart(t *testing.T, what string, g Geometry, foot int, all ...image.Rectangle) {
	t.Helper()
	for i, r := range all {
		if r.Empty() || r.Min.X < 0 || r.Max.X > g.Width || r.Min.Y < atlas.PageTop || r.Max.Y > foot {
			t.Errorf("%s: %v leaves the page", what, r)
		}
		for _, o := range all[:i] {
			if r.Overlaps(o) {
				t.Errorf("%s: %v and %v overlap", what, r, o)
			}
		}
	}
}

// FR-063: the groups of a page stand under each other in rows as even as they can be, as the
// approved drawing has them: 12 and 8 in rows of 6 and 4 in landscape, of 4 and 4 in portrait.
func TestThePrinciplesAreThoseOfTheDrawing(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout][2]int{surface.Landscape: {6, 4}, surface.Portrait: {4, 4}} {
		g := labLayouts[l]
		for _, counts := range [][]int{{12, 8}, {9, 2, 4}} {
			var all []image.Rectangle
			for i, c := range g.Principles(counts) {
				if len(c.Of) != counts[i] {
					t.Errorf("%s: %d places for %d", l, len(c.Of), counts[i])
				}
				all = append(append(all, c.Bar), c.Of...)
			}
			labApart(t, fmt.Sprint(l), g, g.End(), all...)
		}
		for i, c := range g.Principles([]int{12, 8}) {
			across := 0
			for _, r := range c.Of {
				if r.Min.Y == c.Bar.Max.Y {
					across++
				}
			}
			if across != want[i] {
				t.Errorf("%s: %d in the first row of group %d, not %d", l, across, i, want[i])
			}
		}
	}
}

// FR-070, FR-071: the drawing, the settings and the chart of each experiment stand apart, as do
// the cards of the three.
func TestTheExperimentsKeepTheirPlaces(t *testing.T) {
	t.Parallel()
	for l, g := range labLayouts {
		for what, e := range map[string]Experiment{"capillary": g.Laboratory.Capillary, "flow": g.Laboratory.Flow, "bending": g.Laboratory.Bending} {
			labApart(t, fmt.Sprint(l)+" "+what, g, g.End(), append([]image.Rectangle{e.Drawing, e.Chart.Box}, e.Settings...)...)
		}
		var cards []image.Rectangle
		for _, c := range g.Laboratory.Cards {
			cards = append(cards, c.Box)
			if !c.Art.In(c.Box) {
				t.Errorf("%s: a drawing leaves its card", l)
			}
		}
		labApart(t, fmt.Sprint(l)+" cards", g, g.NavRule, cards...)
	}
}

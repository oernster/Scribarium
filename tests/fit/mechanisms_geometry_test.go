package fit

import (
	"slices"
	"testing"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/ui/layout"
	"scribarium/testkit"
)

// drawnLine is how wide the line round a part is on a page, in pixels.
const drawnLine = 3

// oneInAnother are the pairs that lie deeper in one another than a line although the data does not
// name them as made to (NFR-GEOMETRY-001): the tip that ends a nib, the pin a lever turns on, the
// thin wall that closes a cartridge. A pair that no longer does must leave this list.
var oneInAnother = map[string][][2]string{
	"nib_and_feed": {{"tine of the nib", "tip"}, {"ink in the slit of the nib", "tip"}},
	"lever_filler": {{"pivot", "lever"}},
	"cartridge":    {{"thin wall", "cartridge"}},
}

// deepest is how deep the parts of a stage lie in one another, pair by pair, in the units of the
// drawing. The data gives its parts no bodies and parts of one body are not compared, so each has
// its own here. A sign is no body.
func deepest(s mechanisms.Stage, tell func(a, b string, deep float64)) {
	var bodies []outlines.Part
	for _, p := range s.Parts {
		if p.Kind != mechanisms.Sign {
			p.Body = p.Name
			bodies = append(bodies, p.Part)
		}
	}
	for i, p := range bodies {
		for _, q := range bodies[i+1:] {
			if deep, _, _ := (outlines.Stage{Parts: []outlines.Part{p, q}}).Clash(); deep > 0 {
				tell(p.Name, q.Name, deep)
			}
		}
	}
}

func pair(of [][2]string, a, b string) bool {
	return slices.Contains(of, [2]string{a, b}) || slices.Contains(of, [2]string{b, a})
}

// NFR-GEOMETRY-001: at every stage no part lies over another by more than the line round it is
// wide on the page. The pairs that are made to go into one another are left out.
func TestNoPartLiesOverAnother(t *testing.T) {
	t.Parallel()
	all, drawings := testkit.Sources().Mechanisms, 0
	for _, m := range all.All() {
		drawing := all.Drawing(m.ID)
		if drawing == nil {
			continue
		}
		drawings++
		needed := map[[2]string]bool{}
		for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
			at, _ := atlas.PlaceBox(drawing.Views[mechanisms.Whole], g.Mechanisms.Plate, false)
			unit := at.To(outlines.Point{1, 0})[0] - at.To(outlines.Point{0, 0})[0]
			for _, s := range drawing.Stages {
				deepest(s, func(a, b string, deep float64) {
					switch {
					case deep*unit <= drawnLine || pair(drawing.Pass, a, b):
					case pair(oneInAnother[m.ID], a, b):
						needed[[2]string{a, b}], needed[[2]string{b, a}] = true, true
					default:
						t.Errorf("%s, %s: %s lies in %s by %.1f px", m.ID, s.Name, a, b, deep*unit)
					}
				})
			}
		}
		for _, p := range oneInAnother[m.ID] {
			if !needed[p] {
				t.Errorf("%s: %v no longer lie in one another", m.ID, p)
			}
		}
	}
	if drawings == 0 {
		t.Error("nothing was compared")
	}
}

// NFR-GEOMETRY-001: a part moved into another is found.
func TestAPartInAnotherIsFound(t *testing.T) {
	t.Parallel()
	block := func(name string, x float64) mechanisms.Part {
		return mechanisms.Part{Kind: mechanisms.Solid, Part: outlines.Part{Name: name, Shapes: []outlines.Shape{{Outline: []outlines.Point{{x, 0}, {x + 4, 0}, {x + 4, 4}, {x, 4}}}}}}
	}
	found := 0.0
	moved := block("b", 3)
	for i := range moved.Shapes[0].Outline {
		moved.Shapes[0].Outline[i][1]++
	}
	deepest(mechanisms.Stage{Parts: []mechanisms.Part{block("a", 0), moved}}, func(_, _ string, deep float64) { found = deep })
	if found != 1 {
		t.Errorf("a part 1 deep in another lies %g deep", found)
	}
}

package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/domain/desk"
)

// apart holds that each of some boxes is on the page and none lies over another.
func apart(t *testing.T, what string, in image.Rectangle, boxes ...image.Rectangle) {
	t.Helper()
	for i, b := range boxes {
		if b.Empty() || !b.In(in) {
			t.Errorf("%s: %v is not in %v", what, b, in)
		}
		for _, o := range boxes[:i] {
			if b.Overlaps(o) {
				t.Errorf("%s: %v and %v overlap", what, b, o)
			}
		}
	}
}

// FR-090 to FR-093: on each page of the desk nothing that answers a tap lies over anything else,
// however many facts or boxes there are.
func TestThePartsOfTheDeskStayApart(t *testing.T) {
	t.Parallel()
	const fewest, most = 3, 5
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g, what := For(l), string(l)
		x, w := g.Across()
		page := image.Rect(x, atlas.PageTop, x+w, g.End())
		at := g.MyDesk
		var sessions, things, choose []image.Rectangle
		for _, s := range at.Sessions {
			sessions = append(sessions, s.Box)
			apart(t, what+": a session", s.Box, append([]image.Rectangle{s.Sample}, s.Used[0].Name, s.Used[1].Name, s.Used[2].Name)...)
		}
		for i := range at.Things {
			things, choose = append(things, at.Things[i].Box), append(choose, at.Choose[i].Box)
		}
		apart(t, what+": the sessions", page, append(sessions, at.Tabs[:]...)...)
		apart(t, what+": the things", page, append(things, at.Tabs[:]...)...)
		apart(t, what+": the things to choose", page, choose...)
		apart(t, what+": the kinds", page, append(append(at.Kinds.Groups, at.Kinds.Kinds...), at.Kinds.Own.Area, at.Kinds.Own.Type, at.Kinds.Own.Clear)...)
		apart(t, what+": a few groups", image.Rect(x, atlas.PageTop, x+w, at.Kinds.Kinds[0].Min.Y), at.Kinds.Fewer...)
		for facts := fewest; facts < most; facts++ {
			of := g.Thing(facts)
			boxes := []image.Rectangle{of.Name, of.Note, of.Bar}
			for _, s := range of.Sessions {
				boxes = append(boxes, s.Box)
			}
			apart(t, what+": one thing", page, boxes...)
		}
		for _, lost := range []bool{false, true} {
			e := g.Entry(fewest, lost)
			boxes := append(append([]image.Rectangle{e.KindBox}, e.Earlier[:]...), e.Later[:]...)
			if lost {
				boxes = append(boxes, e.Lost)
			}
			for _, b := range e.Boxes {
				boxes = append(boxes, b.Area, b.Type, b.Clear)
			}
			apart(t, what+": an entry", page, boxes...)
		}
		s := at.Session
		boxes := append(s.Used[:], s.Earlier, s.Later, s.Delete)
		for q := range desk.Qualities {
			boxes = append(boxes, s.Said[q].Of...)
		}
		strip := image.Rect(0, 0, g.Width, s.Rule)
		apart(t, what+": the strip", strip, boxes...)
		apart(t, what+": its question", strip, s.Yes, s.No)
		if at.Pad.Area.Min.Y < s.Rule {
			t.Errorf("%s: the paper starts at %d under the strip, which ends at %d", l, at.Pad.Area.Min.Y, s.Rule)
		}
	}
}

// FR-092: what fits a box written in one way up is whole in the same box the other way up.
func TestABoxHasOneShape(t *testing.T) {
	t.Parallel()
	const boxes = 3
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l)
		of := append(g.Entry(boxes, false).Boxes, g.Entry(boxes, true).Boxes...)
		for _, b := range append(of, g.MyDesk.Kinds.Own) {
			if b.Area.Dx()*boxUnits.Y != b.Area.Dy()*boxUnits.X {
				t.Errorf("%s: a box is %v, not of the shape %v", l, b.Area.Size(), boxUnits)
			}
		}
	}
}

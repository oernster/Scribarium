package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"

	"scribarium/internal/application"
)

// FR-001, FR-019: the object of the day, the first tile and the last stand where the approved
// drawing has them in each layout; no part leaves its box and no box lies over another.
func TestTheFrontPageIsThatOfTheDrawing(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout]struct{ day, photo, first, art, last image.Rectangle }{
		surface.Landscape: {rect(40, 146, 1032, 864), rect(60, 218, 992, 468), rect(1088, 146, 508, 424), rect(1106, 164, 472, 282), rect(1612, 1026, 508, 424)},
		surface.Portrait:  {rect(60, 146, 994, 914), rect(80, 218, 954, 518), rect(1070, 146, 489, 449), rect(1088, 164, 453, 307), rect(1070, 1541, 489, 449)},
	} {
		g := For(l)
		if len(g.Front) != len(application.Subjects) {
			t.Fatalf("%s: %d tiles", l, len(g.Front))
		}
		first, last := g.Front[0], g.Front[len(g.Front)-1]
		for what, of := range map[string][2]image.Rectangle{
			"the day": {g.Day.Box, want.day}, "its photograph": {g.Day.Photo, want.photo},
			"the first tile": {first.Box, want.first}, "its drawing": {first.Art, want.art}, "the last tile": {last.Box, want.last},
		} {
			if of[0] != of[1] {
				t.Errorf("%s: %s is at %v, not %v", l, what, of[0], of[1])
			}
		}
		if d := g.Day; !d.Photo.In(d.Box) || d.Told.X < d.Box.Min.X || d.Told.X+d.Told.Room > d.Box.Max.X || d.Told.TitleY > d.Box.Max.Y {
			t.Errorf("%s: a part of the object of the day leaves it", l)
		}
		boxes := []image.Rectangle{g.Day.Box}
		for i, f := range g.Front {
			if !f.Art.In(f.Box) || f.NameY < f.Art.Max.Y || f.UnderY < f.NameY || f.UnderY > f.Box.Max.Y || f.Box.Max.Y > g.NavRule {
				t.Errorf("%s: the parts of tile %d leave it", l, i)
			}
			for _, o := range boxes {
				if f.Box.Overlaps(o) {
					t.Errorf("%s: %v and %v overlap", l, f.Box, o)
				}
			}
			boxes = append(boxes, f.Box)
		}
	}
}

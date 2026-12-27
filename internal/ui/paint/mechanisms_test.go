package paint

import (
	"image"
	"math"
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/application"
	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/theme"
	"scribarium/testkit"
)

func deskOver() *application.Desk {
	return application.Open(testkit.Sources(), testkit.NewOwn().Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, &commonkit.Log{})
}

func sheetFor(t *testing.T, g layout.Geometry) *sheet {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return New(g, fonts, screens.About{}).head(worded.Head{Title: "x"})
}

// FR-031, FR-033: every mechanism in the app that does not go by stages has a drawing, whose parts
// are named, each once and on the drawing; every drawing here is of one that could be in the app.
func TestEveryStillIsDrawnAndNamed(t *testing.T) {
	t.Parallel()
	const least, wide, tall = 3, 104, 44
	s := sheetFor(t, layout.Landscape)
	for _, m := range testkit.Sources().Mechanisms.All() {
		if testkit.Sources().Mechanisms.Drawing(m.ID) != nil {
			if stills[m.ID] != nil {
				t.Errorf("%s has stages and a still drawing", m.ID)
			}
			continue
		}
		marks, _ := s.still(m.ID, s.g.Mechanisms.Still, asPage)
		if len(marks) < least {
			t.Errorf("%s has %d names", m.ID, len(marks))
		}
		seen := map[string]bool{}
		for _, k := range marks {
			if k.name == "" || seen[k.name] || math.Abs(k.x) > wide || math.Abs(k.y) > tall {
				t.Errorf("%s: %+v", m.ID, k)
			}
			seen[k.name] = true
		}
	}
	if marks, _ := s.still("none", s.g.Mechanisms.Still, asPage); marks != nil {
		t.Error("what is not drawn has names")
	}
}

// FR-033: the page of a mechanism with one drawing has no arrow; that of one by stages has two. One
// that has no drawing yet still has its page.
func TestTheArrowsOfAPage(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	d := deskOver()
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		p := New(g, fonts, screens.About{})
		arrows := func(of application.MechanismPage) (n int) {
			for _, spot := range p.Mechanism(d.Head(), of, "").Spots {
				if spot.Act == atlas.Move {
					n++
				}
			}
			return n
		}
		for _, m := range d.Mechanisms.All() {
			d.SeeMechanism(m.ID)
			want := 0
			if d.Mechanisms.Drawing(m.ID) != nil {
				want = 2
			}
			if n := arrows(d.TheMechanism()); n != want {
				t.Errorf("%s has %d arrows", m.ID, n)
			}
		}
		if n := arrows(application.MechanismPage{ID: "none"}); n != 0 {
			t.Errorf("what has no drawing has %d arrows", n)
		}
	}
}

// FR-030: a name with no room for it is reported, not drawn over what is under it.
func TestANameWithNoRoomIsReported(t *testing.T) {
	t.Parallel()
	s := sheetFor(t, layout.Landscape)
	const room = 200
	if lines, _ := s.inLines("a pencil with a name of many words", room, 34, 2); len(lines) != 2 || len(s.Cut) != 1 {
		t.Errorf("%q, cut %q", lines, s.Cut)
	}
}

// FR-032: ink is blue with white strokes and air white with black dots, on either side of the
// middle of a drawing.
func TestInkAndAirHaveTheirGrain(t *testing.T) {
	t.Parallel()
	const tile = 22
	s := sheetFor(t, layout.Landscape)
	on := *s.Sheet
	on.Canvas = s.Within(1, image.Pt(500, 500))
	in := &sheet{Sheet: &on, g: s.g}
	for what, marks := range map[mechanisms.Matter][2]int{mechanisms.Ink: {5, 40}, mechanisms.Air: {1, 12}} { // the share a mark takes, in hundredths
		for _, at := range []image.Point{{-200, -200}, {0, 0}, {-200, 0}} {
			r := image.Rectangle{Min: at, Max: at.Add(image.Pt(8*tile, 8*tile))}
			in.grained([][][2]float64{canvas.RoundRectPoints(r, 0)}, what, tile, 1)
			n := 0
			shown := r.Add(image.Pt(500, 500)).Inset(2)
			for y := shown.Min.Y; y < shown.Max.Y; y++ {
				for x := shown.Min.X; x < shown.Max.X; x++ {
					ground := theme.Air
					if what == mechanisms.Ink {
						ground = theme.Ink
					}
					if s.Img.RGBAAt(x, y) != ground {
						n++
					}
				}
			}
			if share := 100 * n / (shown.Dx() * shown.Dy()); share < marks[0] || share > marks[1] {
				t.Errorf("%s at %v: marks take %d in 100", what, at, share)
			}
		}
	}
}

// FR-031: no name of a part lies over another beside a drawing, nor does a place lie under its own
// name, at any stage in either layout.
func TestNamesKeepClear(t *testing.T) {
	t.Parallel()
	const tall = 38
	d := deskOver()
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		s := sheetFor(t, g)
		for _, m := range d.Mechanisms.All() {
			d.SeeMechanism(m.ID)
			for range d.TheMechanism().Stages {
				of := d.TheMechanism()
				plate := s.g.Mechanisms.Plate
				if of.Closer != nil {
					plate = s.g.Mechanisms.PlateBeside
				}
				var boxes []image.Rectangle
				at, _ := atlas.PlaceBox(of.Works.Box, plate, false)
				for _, k := range s.partsNamed(of, at, plate) {
					a, b := k.at.X-k.sign*20, k.at.X+k.sign*(wordsBeside+k.wide)
					box := image.Rect(min(a, b), k.at.Y-tall/2, max(a, b), k.at.Y+tall/2)
					if k.Number > 0 && image.Pt(int(k.to[0]), int(k.to[1])).In(box) {
						t.Errorf("%s: the place of %s is under its name", of.Title, k.Words)
					}
					for _, o := range boxes {
						if o.Overlaps(box) {
							t.Errorf("%s: %s lies over another", of.Title, k.Words)
						}
					}
					boxes = append(boxes, box)
				}
				d.Move(1)
			}
		}
	}
}

// FR-035: no name drawn on a still speaks of the tablet.
func TestNoNameSpeaksOfTheTablet(t *testing.T) {
	t.Parallel()
	s := sheetFor(t, layout.Portrait)
	for id := range stills {
		marks, _ := s.still(id, s.g.Mechanisms.Still, asCard)
		for _, m := range marks {
			if strings.Contains(strings.ToLower(m.name), "remarkable") || strings.Contains(m.name, "tablet's") {
				t.Errorf("%s names %q", id, m.name)
			}
		}
	}
}

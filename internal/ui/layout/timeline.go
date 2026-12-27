package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"

	"scribarium/internal/domain/moments"
)

// Timeline is where the parts of the pages of this subject sit: its lines of time under each of
// the two choices, then one moment.
type Timeline struct {
	ByPlace, ByEvent atlas.Times
	Moment           Moment
}

// Moment is where the parts of the page of one moment sit. What stands beside another thing ends
// at the foot that Ends gives for the ways on from that page.
type Moment struct {
	Photo, Near image.Rectangle // one of them is on a page, down to its foot
	X, Room     int             // of the page
	Upright     bool            // a patent's days stand one under the other
	Large       int             // the size of its words where they have room
	stands, box int             // from the foot of the page up to the line of time and to the box
}

// The baselines of a moment's own lines from the top of the page.
const (
	DateY   = 222
	SortY   = 218
	PlaceY  = 280
	PlaceTo = 28 // under its place, where the next part starts
)

// Beside is where the words of a moment go, beside its photograph or what was near to it.
func (m Moment) Beside(photo bool) atlas.Column {
	const apart = 40
	box := m.Near
	if photo {
		box = m.Photo
	}
	x := box.Max.X + apart
	return atlas.Column{X: x, Room: m.X + m.Room - x, TitleY: PlaceY + PlaceTo}
}

// Ends are the baseline of what is said over the line of time and the foot of what stands above
// it, on a page whose parts end at foot.
func (m Moment) Ends(foot int) (stands, box int) { return foot - m.stands, foot - m.box }

// Among is where the line of time of a moment runs whose words are on the baseline y.
func (m Moment) Among(y int) atlas.Dated {
	const first, step, top, foot, afterLine = 200, 46, 102, 166, 8
	return atlas.Dated{StepY: y + step, Box: image.Rect(m.X+first, y+top, m.X+m.Room-afterLine, y+foot)}
}

func (g *Geometry) timeline() {
	const (
		high, wideDown, tallDown = 78, 4, 8
		eventHigh, eventWide     = atlas.Finger, 2
		wideFirst, tallFirst     = 270, 330
		photoWide, photoTall     = 560, 740
		nearWide                 = 760
		large, wideWords         = 42, 40
		wideStands, wideBox      = 148, 198
		tallStands, tallBox      = 194, 266
	)
	x, w := g.Across()
	down, event, first := wideDown, eventWide, wideFirst
	m := Moment{X: x, Room: w, Large: wideWords, stands: wideStands, box: wideBox}
	photo, near := photoWide, nearWide
	if !g.Wide() {
		down, event, first = tallDown, tallDown, tallFirst
		m.Upright, m.Large, m.stands, m.box = true, large, tallStands, tallBox
		photo, near = photoTall, photoTall
	}
	m.Photo, m.Near = image.Rect(x, atlas.PageTop, x+photo, g.End()), image.Rect(x, atlas.PageTop, x+near, g.End())
	g.Timeline = Timeline{ByPlace: g.Times(len(moments.Regions), high, down, first), ByEvent: g.Times(len(moments.Sorts), eventHigh, event, first), Moment: m}
}

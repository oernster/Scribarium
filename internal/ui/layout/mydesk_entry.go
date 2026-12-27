package layout

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/writing"
)

// boxUnits is how large a box is in the units of its ink, in every place it has: what was written in
// it on one page is whole on another.
var boxUnits = image.Pt(1000, 200)

// writtenBox is a box to write in, so high, with its name and its buttons over it.
func (g *Geometry) writtenBox(x, y, tall int) (b writing.Box) {
	const label, head, buttonWide, buttonTall, apart = 56, 88, 190, 76, 10
	b.Scale = float64(tall) / float64(boxUnits.Y)
	b.Area = rect(x, y+head, int(math.Round(float64(boxUnits.X)*b.Scale)), tall)
	b.Label = image.Pt(x, y+label)
	b.Type = rect(b.Area.Max.X-buttonWide, y, buttonWide, buttonTall)
	b.Clear = b.Type.Sub(image.Pt(buttonWide+apart, 0))
	b.Look = writing.BoxLook{Px: atlas.LongPx, Step: 50, Most: 2, Inside: 30, Rule: 50, Over: 12}
	return b
}

// Entry is the page a thing is added or changed on.
type Entry struct {
	Lost           image.Rectangle // what is said where it could not be saved
	Boxes          []writing.Box
	Kind, How      atlas.Column
	KindBox        image.Rectangle
	Since, Says    atlas.Column
	Earlier, Later [3]image.Rectangle // of the day, the month and the year, each with its words between
}

// Entry is that page with so many boxes, lower down where something is said over them.
func (g *Geometry) Entry(boxes int, lost bool) Entry {
	const (
		top, lostTop, lostTall, lowered       = 160, 150, 110, 284
		wideTall, lostHigh, tallTall, apart   = 200, 160, 240, 26
		head, right, wideSince, tallSince     = 88, 1100, 370, 320
		label, kindTall, how, arrows, arrow   = 56, 110, 250, 32, 96
		wideSays, tallSays, parts, tallAcross = 230, 200, 3, 1200
		narrow                                = 78 // of an arrow, where a year has little room
	)
	x, w := g.Across()
	y, tall, since, says := top, tallTall, tallSince, tallSays
	if g.Wide() {
		tall, since, says = wideTall, wideSince, wideSays
	}
	at := Entry{Lost: rect(x, lostTop, w, lostTall)}
	if lost {
		if y = lowered; g.Wide() {
			tall = lostHigh
		}
	}
	from := y
	for range boxes {
		at.Boxes = append(at.Boxes, g.writtenBox(x, y, tall))
		y += head + tall + apart
	}
	dates, end := tallAcross, arrow
	if g.Wide() {
		x, y, w = right, from, x+w-right
		dates, end = w, narrow
	}
	column := func(down int) atlas.Column { return atlas.Column{X: x, Room: w, TitleY: y + down} }
	at.Kind, at.KindBox, at.How = column(label), rect(x, y+head, w, kindTall), column(how)
	at.Since, at.Says = column(since), column(since+says)
	for i, r := range atlas.Row(x, y+since+arrows, dates, arrow, parts) {
		at.Earlier[i], at.Later[i] = atlas.Ends(r, end)
	}
	return at
}

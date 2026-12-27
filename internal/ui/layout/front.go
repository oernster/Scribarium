package layout

import (
	"image"
	"slices"

	"remarkablepro-common/ui/atlas"
)

// Tile is a subject's on the front page, with a line under its name.
type Tile struct {
	atlas.Tile
	UnderY int
}

// Day is the object of the day: its photograph with what is told of it. Where Under says so the words
// are under the photograph, those over the sentence about the middle of the box, so the X of each is
// its middle; else they are beside it, one under another.
type Day struct {
	Box, Photo          image.Rectangle
	Under               bool
	Heading, Name, From atlas.Column
	Told                atlas.Column
}

// front places the page on one grid. The object of the day takes the cells of its corner; the
// subjects take the others, row by row.
func (g *Geometry) front() {
	const (
		top, footUp, apart    = 146, 170, 16
		inside, words, nameUp = 18, 124, 62 // round a drawing; under it
		underUp               = 20
		more, fewer           = 5, 3 // how many cells stand along the longer side and the shorter
		long, short           = 3, 2 // how many of them the object of the day has each way
	)
	across, down, wide, tall := more, fewer, short, long
	if !g.Wide() {
		across, down, wide, tall = fewer, more, long, short
	}
	cells := atlas.Grid(rect(g.edge(), top, g.Width-g.edge()-g.edge(), g.Height-footUp-top), across, down, apart)
	g.day(cells[0].Union(cells[(tall-1)*across+wide-1]))
	at := -1
	cells = slices.DeleteFunc(cells, func(image.Rectangle) bool {
		at++
		return at%across < wide && at/across < tall
	})
	for _, t := range atlas.Tiles(cells, inside, words, nameUp) {
		g.Front = append(g.Front, Tile{Tile: t, UnderY: t.Box.Max.Y - underUp})
	}
}

func (g *Geometry) day(box image.Rectangle) {
	const (
		edge, inside        = 20, 30
		photoDown, wordsFor = 76, 394 // over the photograph; under it
		heading             = 54
		name, from, told    = 70, 118, 180 // under the foot of the photograph
		beside, apart       = 820, 34      // how wide a photograph is that has its words beside it
		first, second       = 76, 170      // the heading and the name there
	)
	if !g.Wide() {
		photo := rect(box.Min.X+edge, box.Min.Y+edge, beside, box.Dy()-edge-edge)
		x := photo.Max.X + apart
		in := func(y int) atlas.Column { return atlas.Column{X: x, Room: box.Max.X - edge - x, TitleY: box.Min.Y + y} }
		g.Day = Day{Box: box, Photo: photo, Heading: in(first), Name: in(second), From: in(second), Told: in(second)}
		return
	}
	photo := image.Rect(box.Min.X+edge, box.Min.Y+photoDown, box.Max.X-edge, box.Max.Y-wordsFor)
	mid := func(y int) atlas.Column {
		return atlas.Column{X: (box.Min.X + box.Max.X) / 2, Room: photo.Dx(), TitleY: y}
	}
	g.Day = Day{
		Box: box, Photo: photo, Under: true, Heading: mid(box.Min.Y + heading), Name: mid(photo.Max.Y + name), From: mid(photo.Max.Y + from),
		Told: atlas.Column{X: box.Min.X + inside, Room: box.Dx() - inside - inside, TitleY: photo.Max.Y + told},
	}
}

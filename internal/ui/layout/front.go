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

// Day is the object of the day: its photograph with what is told of it below. The lines over the
// sentence stand in the middle of the box, so the X of each is its middle.
type Day struct {
	Box, Photo          image.Rectangle
	Heading, Name, From atlas.Column
	Told                atlas.Column
}

// front places the page on one grid. The object of the day takes the four cells of its corner;
// the subjects take the others, row by row.
func (g *Geometry) front() {
	const (
		top, footUp, apart    = 146, 170, 16
		inside, words, nameUp = 18, 124, 62 // round a drawing; under it
		underUp               = 20
		more, fewer           = 4, 3 // how many cells stand along the longer side and the shorter
		corner                = 2    // how many of them the object of the day has each way
	)
	across, down := more, fewer
	if !g.Wide() {
		across, down = fewer, more
	}
	cells := atlas.Grid(rect(g.edge(), top, g.Width-g.edge()-g.edge(), g.Height-footUp-top), across, down, apart)
	last := (corner-1)*across + corner - 1
	g.day(cells[0].Union(cells[last]))
	at := -1
	cells = slices.DeleteFunc(cells, func(image.Rectangle) bool {
		at++
		return at%across < corner && at/across < corner
	})
	for _, t := range atlas.Tiles(cells, inside, words, nameUp) {
		g.Front = append(g.Front, Tile{Tile: t, UnderY: t.Box.Max.Y - underUp})
	}
}

func (g *Geometry) day(box image.Rectangle) {
	const (
		edge, inside        = 20, 30
		photoDown, wordsFor = 72, 324 // over the photograph; under it
		heading             = 52
		name, from, told    = 66, 112, 166 // under the foot of the photograph
	)
	photo := image.Rect(box.Min.X+edge, box.Min.Y+photoDown, box.Max.X-edge, box.Max.Y-wordsFor)
	mid := func(y int) atlas.Column {
		return atlas.Column{X: (box.Min.X + box.Max.X) / 2, Room: photo.Dx(), TitleY: y}
	}
	g.Day = Day{
		Box: box, Photo: photo, Heading: mid(box.Min.Y + heading), Name: mid(photo.Max.Y + name), From: mid(photo.Max.Y + from),
		Told: atlas.Column{X: box.Min.X + inside, Room: box.Dx() - inside - inside, TitleY: photo.Max.Y + told},
	}
}

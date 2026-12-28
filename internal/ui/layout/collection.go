package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Collection is where the parts of the pages of this subject sit.
type Collection struct {
	// Families are the places of the families' cards: those in none stand on the one after the
	// last and the totals on the next.
	Families []image.Rectangle
	Marks    atlas.Column // the line over a family's kinds
	Kind     OneKind
	Choose   Choose
	None     atlas.Column // where it is said that no object fits
	Where    atlas.MadePlaces
}

const cardGap = 16

// page is what a page has over its buttons, from top.
func (g Geometry) page(top int) image.Rectangle {
	x, w := g.Across()
	return image.Rect(x, top, x+w, g.End())
}

func (g *Geometry) collection() {
	const (
		across, down     = 5, 3
		noneDown, marksY = 300, 194
	)
	c := &g.Collection
	c.Families = atlas.Grid(g.page(atlas.PageTop), across, down, cardGap)
	if !g.Wide() {
		c.Families = atlas.Grid(g.page(atlas.PageTop), down, across, cardGap)
	}
	x, w := g.Across()
	c.Marks = atlas.Column{X: x, Room: w, TitleY: marksY}
	c.None = atlas.Column{X: atlas.Side, Room: g.Width - atlas.Side - atlas.Side, TitleY: noneDown}
	c.Kind.place(g)
	c.Choose.place(g)
	c.Where = g.Made()
}

// KindCards are the places of the n kinds of a family; beside is what they leave free after the
// last. More kinds stand closer, so that each keeps room for its photograph.
func (g Geometry) KindCards(n int) (of []image.Rectangle, beside image.Rectangle) {
	const top = 222
	across, most := 3, 3 // most is how many rows there may be
	if !g.Wide() {
		across, most = 2, 5
	}
	for n/across+1 > most {
		across++
	}
	r := g.page(top)
	all := atlas.Grid(r, across, n/across+1, cardGap)
	return all[:n], image.Rect(all[n].Min.X, all[n].Min.Y, r.Max.X, r.Max.Y)
}

// ObjectCards are the places of the objects on a page of them, over foot more pixels for words.
func (g Geometry) ObjectCards(foot int) []image.Rectangle {
	across, down := 4, 3
	if !g.Wide() {
		across, down = down, across
	}
	r := g.page(atlas.PageTop)
	r.Max.Y -= foot
	return atlas.Grid(r, across, down, cardGap)
}

// OneKind is where the parts of a kind's page sit: its photograph, what is told of it and a row of
// its other objects, which stands under the photograph, in portrait under the words.
type OneKind struct {
	Photo  image.Rectangle
	Facts  atlas.Column
	Label  int // how much of the Facts their labels take
	Gap    int // from one fact to the next
	Row    atlas.Column
	Most   int // of the other objects in their row
	Least  int // how much of the page the row needs with its heading
	Leads  atlas.Leads
	Beside bool // the words stand beside the photograph
}

func (k *OneKind) place(g *Geometry) {
	const top, apart = atlas.PageTop, 40
	x, w := g.Across()
	k.Leads, k.Beside = g.Leads(x, w), g.Wide()
	if g.Wide() {
		const wide, tall, down = 960, 520, 44
		k.Photo = rect(x, top, wide, tall)
		k.Facts = atlas.Column{X: x + wide + apart, Room: w - wide - apart, TitleY: top + down}
		k.Row = atlas.Column{X: x, Room: wide}
		k.Label, k.Gap, k.Most, k.Least = 316, 26, 4, 270
		return
	}
	const tall, down = 560, 58
	k.Photo = rect(x, top, w, tall)
	k.Facts = atlas.Column{X: x, Room: w, TitleY: top + tall + down}
	k.Row = atlas.Column{X: x, Room: w}
	k.Label, k.Gap, k.Most, k.Least = 330, 24, 5, 330
}

// Choose is where what the objects are chosen by sits: a set of places for each heading, in the
// order of application.Part. Every is a page of the last of them, the museums.
type Choose struct {
	Of    []atlas.Options
	Words atlas.Column
	Every atlas.Options
}

// optionsIn are the places of choices so tall and so far apart under their heading.
func optionsIn(x, y, w, across, rows, tall, apart int) atlas.Options {
	return atlas.Options{
		Bar: rect(x, y, w, atlas.HeadBar),
		Of:  atlas.Grid(rect(x, y+atlas.HeadBar+apart, w, rows*(tall+apart)-apart), across, rows, apart),
	}
}

// under is where a heading stands under the choices over it.
func under(o atlas.Options, apart int) int { return o.Of[len(o.Of)-1].Max.Y + apart }

func (c *Choose) place(g *Geometry) {
	const top = atlas.PageTop
	x, w := g.Across()
	every := 2
	if g.Wide() {
		const (
			left, right, rightX = 1070, 984, 1136
			tall, apart         = 90, 11
			ages, museums, near = 80, 108, 9
			next, wordsDown     = 17, 37
		)
		families := optionsIn(x, top, left, 3, 5, tall, apart)
		world := optionsIn(x, under(families, next), left, 3, 3, tall, apart)
		centuries := optionsIn(rightX, top, right, 5, 4, ages, near)
		c.Of = []atlas.Options{families, world, centuries, optionsIn(rightX, under(centuries, next-near/2), right, 2, 5, museums, near)}
		c.Words = atlas.Column{X: x, Room: left, TitleY: under(world, wordsDown+next)}
		every++
	} else {
		const tall, apart, next, wordsDown = 78, 12, 18, 42
		y := top
		for _, h := range []struct{ across, rows int }{{3, 5}, {3, 3}, {6, 3}, {2, 4}} {
			at := optionsIn(x, y, w, h.across, h.rows, tall, apart)
			c.Of, y = append(c.Of, at), under(at, next)
		}
		c.Words = atlas.Column{X: x, Room: w, TitleY: y - next + wordsDown}
	}
	room := g.End() - top - atlas.HeadBar
	c.Every = atlas.OptionsFrom(x, top, w, every, room/(atlas.OptionTall+atlas.OptionGap))
}

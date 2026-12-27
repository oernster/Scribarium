package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Makers is where the parts of the list of the makers and of the page of one of them sit.
type Makers struct {
	Bar   image.Rectangle
	Cells []image.Rectangle // two in a row
	Faces int               // how wide a portrait is
	Name  int               // the largest a name is

	One Maker
}

// Maker is where the parts of one maker's page sit: the portrait in its box, what is told beside
// it and then under it, the sections under both.
type Maker struct {
	Box, Photo image.Rectangle // a firm has none
	Life, Role atlas.Column
	Told       atlas.Flow
	Page       atlas.Column // the whole width; what a firm's words have
	Under      int          // from the box to the sections, no less than from the words to them
	Side       int          // how wide the pictures are beside the rest; 0 where that stands under them
	Aside      int          // from them to the rest
	Leads      atlas.Leads
}

// MakersEach is how many makers stand on a page of the list.
const MakersEach = 14

func (g *Geometry) makers() {
	const across, apart, below = 2, 40, 8 // below is how far the last row reaches past the page's parts
	x, w := g.Across()
	m := &g.Makers
	m.Bar = rect(x, atlas.PageTop, w, atlas.HeadBar)
	m.Cells = atlas.Grid(image.Rect(x, m.Bar.Max.Y, x+w, g.End()+below), across, MakersEach/across, 0)
	for i := range m.Cells {
		m.Cells[i].Max.X -= apart / across
		if i%across > 0 {
			m.Cells[i] = m.Cells[i].Add(image.Pt(apart/across, 0))
		}
	}
	m.Faces, m.Name = 190, 44
	if g.Wide() {
		m.Faces, m.Name = 150, 42
	}
	g.maker(x, w)
}

func (g *Geometry) maker(x, w int) {
	const (
		inside, aside              = 14, 40
		lifeDown, roleDown, toldAt = 44, 98, 170
		under, feet                = 20, 6 // from the box to the sections; the last line beside it may reach so far past it
	)
	o := &g.Makers.One
	wide, tall := 440, 540
	if g.Wide() {
		wide, tall = 370, 460
		o.Side, o.Aside = 1010, 40
	}
	o.Box = rect(x, atlas.PageTop, wide, tall)
	o.Photo, o.Under = o.Box.Inset(inside), under
	at := func(y int) atlas.Column {
		return atlas.Column{X: o.Box.Max.X + aside, Room: w - wide - aside, TitleY: atlas.PageTop + y}
	}
	o.Life, o.Role = at(lifeDown), at(roleDown)
	o.Page = atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + toldAt}
	o.Told = atlas.Flow{Beside: at(toldAt), Under: atlas.Column{X: x, Room: w}, Turn: o.Box.Max.Y + feet}
	o.Leads = g.Leads(x, w)
}

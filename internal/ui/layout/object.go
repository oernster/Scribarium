package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"

	"scribarium/internal/application"
)

// ObjectAt is where an object's page stands with its photograph in a box of one height: the box,
// the object's name, its record under that and its words, which start no higher than their TitleY.
type ObjectAt struct {
	Box, Photo image.Rectangle
	Name       atlas.Column
	Words      atlas.Column
}

// Object is where the parts of an object's page and of the objects side by side sit.
type Object struct {
	At     []ObjectAt // the largest box first: a smaller one leaves long records more room
	Down   int        // from where a line more of the name would stand to the record
	Names  int        // how much of the record its rows' names take
	Sizes  []atlas.Set
	Leads  atlas.Leads
	Beside atlas.Abreast
	Pick   atlas.Picking
}

// The sizes of the words of an object and of a maker: the largest and the least.
const (
	ObjectPx = 42
	MakerPx  = 40
	LeastPx  = 34
)

func (g *Geometry) object() {
	const (
		inside             = 14
		smaller, down      = 80, 480 // each box than the one before, all of them than the first
		airTall, groupsFor = 86, 14  // between the rows side by side in portrait; the families to pick from
	)
	x, w := g.Across()
	o := &g.Object
	o.Sizes = []atlas.Set{{Px: 42, Step: 52, Air: 22}, {Px: 40, Step: 49, Air: 20}, {Px: 38, Step: 46, Air: 18}, {Px: 36, Step: 44, Air: 16}, {Px: LeastPx, Step: 41, Air: 14}}
	o.Leads = g.Leads(x, w)
	o.Pick = g.Picking(groupsFor)
	if g.Wide() {
		const (
			wide, tall, aside     = 960, 760, 40
			nameDown, wordsUnder  = 44, 64
			names, photo, airWide = 290, 430, 26
		)
		o.Down, o.Names = 20, names
		o.Beside = g.Abreast(application.MostBeside, photo, airWide)
		for less := 0; less <= down; less += smaller {
			box := rect(x, atlas.PageTop, wide, tall-less)
			o.At = append(o.At, ObjectAt{
				Box: box, Photo: box.Inset(inside), Name: atlas.Column{X: box.Max.X + aside, Room: w - wide - aside, TitleY: atlas.PageTop + nameDown},
				Words: atlas.Column{X: x, Room: w, TitleY: box.Max.Y + wordsUnder},
			})
		}
		return
	}
	const tall, nameUnder, names, photo, least = 606, 62, 330, 350, 240
	o.Down, o.Names = 14, names
	o.Beside = g.Abreast(application.MostBeside, photo, airTall)
	for at := tall; at >= least; at -= smaller {
		box := rect(x, atlas.PageTop, w, at)
		o.At = append(o.At, ObjectAt{Box: box, Photo: box.Inset(inside), Name: atlas.Column{X: x, Room: w, TitleY: box.Max.Y + nameUnder}, Words: atlas.Column{X: x, Room: w}})
	}
}

package paint

import (
	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/application"
)

// shownBeside is what shows an object in a list.
func (s *sheet) shownBeside(o application.BesideObject) atlas.Shown {
	return atlas.Shown{Key: o.ID, Held: o.Held, Otherwise: s.objectWithout}
}

// Compare draws the objects side by side (FR-029).
func (p *Painter) Compare(h worded.Head, of application.ComparePage) atlas.Drawn {
	s := p.head(h)
	standing := make([]atlas.Standing, len(of.Of))
	for i, o := range of.Of {
		standing[i] = atlas.Standing{Shown: s.shownBeside(o), Name: o.Name, Tag: o.Notice}
	}
	add := atlas.Button{Label: "Add an object", Act: AddBeside}
	buttons := []atlas.Button{{Label: "Change an object", Act: ChangeBeside}}
	switch {
	case of.Asks != "": // one of them answers it or nothing does
		add = atlas.Button{}
		buttons = []atlas.Button{{Label: screens.BackLabel, Act: BackToBeside}}
	case of.Fewer:
		buttons = append(buttons, atlas.Button{Label: "Take one out", Act: TakeOneOut})
	}
	s.Abreast(p.photographs, standing, of.Rows, p.g.Object.Beside, TapBeside, of.Asks, add)
	s.Pressed(s.g.Along(len(buttons)), buttons...)
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// Pick draws a page of the objects to pick one from, under the families to go to. page is that
// of the list; below 0 it is the first of the family of what is compared.
func (p *Painter) Pick(h worded.Head, of application.PickPage, page int) atlas.Drawn {
	s := p.head(h)
	groups := make([]atlas.PickGroup, len(of.Groups))
	for i, g := range of.Groups {
		groups[i].Name = g.Name
		for _, o := range g.Of {
			groups[i].Of = append(groups[i].Of, atlas.Pickable{Shown: s.shownBeside(o), Name: o.Name, Tag: o.Notice, Under: o.Under})
		}
	}
	s.Picking(p.photographs, of.Asks, groups, p.g.Object.Pick, of.Near, page, PickIt, atlas.Button{Label: screens.BackLabel, Act: BackToBeside})
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

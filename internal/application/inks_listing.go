package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/text"

	"scribarium/internal/domain/collection"
	"scribarium/internal/domain/matter"
)

// The inks and the surfaces are listed on one page in the same way: photographs under the names of
// their groups (FR-055, FR-060).

// MatterCard is one of them in its list. At is its place among all, Key the ID its photograph is
// kept under, empty where none is held (FR-062); Shows is what that shows where it is not plainly
// the thing.
type MatterCard struct {
	At               int
	Name, Shows, Key string
}

// MatterGroup is a group of them.
type MatterGroup struct {
	Name  string
	Cards []MatterCard
}

// MatterList is the page of them all. Chosen is the group of the one last looked at.
type MatterList struct {
	Groups []MatterGroup
	Chosen int
	Makers string // what the button to those who made it says (FR-103)
}

// listCredit is under both.
const listCredit = "Names: " + credits.Wikipedia + ". Each photograph is credited on its own page."

// cardOf is a card of a thing.
func cardOf(at int, id, title string, p matter.Photograph) MatterCard {
	c := MatterCard{At: at, Name: title}
	if p.Picture != nil {
		c.Key, c.Shows = id, p.Shows
	}
	return c
}

// add puts a card in its group; it is that of the one last looked at where chosen says so.
func (l *MatterList) add(group int, name string, c MatterCard, chosen bool) {
	for len(l.Groups) <= group {
		l.Groups = append(l.Groups, MatterGroup{})
	}
	g := &l.Groups[group]
	g.Name, g.Cards = name, append(g.Cards, c)
	if chosen {
		l.Chosen = group
	}
}

// captionOf is what is said under a photograph: what is on it, with a smaller line.
func captionOf(p matter.Photograph) (caption, under string) {
	if p.Picture == nil {
		return "", ""
	}
	return or(p.Caption, text.Capital(p.Shows)), p.Under
}

func (d *Desk) wayToKind(k *collection.Kind) atlas.Way {
	return atlas.Way{Name: k.Name, See: func() { d.SeeKind(k.ID) }}
}

func (d *Desk) wayToInk(i *matter.Ink) atlas.Way {
	return atlas.Way{Name: i.Title, See: func() { d.SeeInk(i.ID) }}
}

func (d *Desk) wayToSurface(id string) atlas.Way {
	return atlas.Way{Name: d.Surfaces.One(id).Title, See: func() { d.SeeSurface(id) }}
}

// Package matter is what the instruments write with and on: the inks and the surfaces.
package matter

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Photograph is a free one with what it shows. Shows is a few words where it is not of the
// thing in use, as "the plant"; Caption and Under are what the thing on it is.
type Photograph struct {
	Shows, Caption, Under string
	Picture               *cited.Picture // nil where none is held (FR-062)
}

// InkGroup is a sort of ink; SurfaceGroup of surface.
type (
	InkGroup     int
	SurfaceGroup int
)

// The inks' groups, in the order they are listed.
const (
	Pigments InkGroup = iota
	Changing
	Dyes
	Modern
	InkGroups // how many there are
)

// The surfaces' groups.
const (
	Earth SurfaceGroup = iota
	Grown
	Paper
	Coated
	SurfaceGroups // how many there are
)

// String is the group's name.
func (g InkGroup) String() string {
	return [InkGroups]string{"Pigment inks", "Inks that change after writing", "Inks of dye", "Inks made for a modern pen"}[g]
}

func (g SurfaceGroup) String() string {
	return [SurfaceGroups]string{"Earth and stone", "Plants and skins", "Paper", "Coated and electronic"}[g]
}

// Ink is one of them. Light, Water and Time are what a source says of how it stands them, none
// where it says nothing (FR-056); Differ says that sources do not agree about it (FR-058).
// Measured are the IDs of figures.
type Ink struct {
	ID, Title          string
	Group              InkGroup
	Words              []cited.Words
	Light, Water, Time []cited.Words
	Differ             bool
	Article            string
	Measured, Surfaces []string
	Photograph
}

// Writer is a kind of instrument that wrote on a surface, with the sentence that says so; nil
// where the kind's own page alone does.
type Writer struct {
	Kind  string
	Words *cited.Words
}

// Surface is one of them. Near are the IDs of those it is like or unlike in one plain way.
type Surface struct {
	ID, Title      string
	Group          SurfaceGroup
	Words          []cited.Words
	Article        string
	Wrote          []Writer
	Measured, Near []string
	Photograph
}

// Inks and Surfaces are all of them, group by group.
type (
	Inks     struct{ *keyed.List[Ink] }
	Surfaces struct{ *keyed.List[Surface] }
)

// NewInks is a list of inks; NewSurfaces one of surfaces.
func NewInks(all []Ink) *Inks {
	return &Inks{keyed.New(all, func(i *Ink) string { return i.ID })}
}

func NewSurfaces(all []Surface) *Surfaces {
	return &Surfaces{keyed.New(all, func(s *Surface) string { return s.ID })}
}

// Of are the inks of a group; On those joined to a surface.
func (l *Inks) Of(g InkGroup) []*Ink { return l.Where(func(i *Ink) bool { return i.Group == g }) }

func (l *Inks) On(surface string) []*Ink {
	return l.Where(func(i *Ink) bool { return slices.Contains(i.Surfaces, surface) })
}

// Of are the surfaces of a group.
func (l *Surfaces) Of(g SurfaceGroup) []*Surface {
	return l.Where(func(s *Surface) bool { return s.Group == g })
}

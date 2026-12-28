// Package makers is the people and the firms behind the instruments.
package makers

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Sort is what a maker is.
type Sort string

// The sorts. A legend is somebody an invention is only told of (FR-053).
const (
	Person Sort = "person"
	Firm   Sort = "firm"
	Legend Sort = "legend"
)

// Portrait is a picture of a person. Of is empty for a likeness; otherwise the words that say
// what it is, one of Unlike (FR-052).
type Portrait struct {
	Picture cited.Picture
	Of      string
}

// Unlike are the words for a portrait that is no likeness.
var Unlike = []string{"imagined later", "made after his death"}

// Patent is one of a maker's. Filed and Granted are days as day, month and year; empty for not
// known (FR-044).
type Patent struct{ Number, About, Filed, Granted, Address string }

// Maker is one of them. Life is the days or years as printed, empty for not known; Begun is
// where they stand among the others.
type Maker struct {
	ID, Name           string
	Is                 Sort
	Role, Region, Life string
	Begun              int
	Words              []cited.Words
	Disputed           []cited.Words // where a source denies the claim or gives it to another
	Article            string
	Portrait           *Portrait // nil where no free one is held
	Kinds, Mechanisms  []string
	Patents            []Patent
	Shows              string // the words under Picture
	Picture            *cited.Picture

	// What the lookup goes by: what they made, the countries of today they worked in and the name
	// they are filed under, a person's last name first.
	Crafts    []Craft
	Countries []string
	Filed     string
	// What the page of one held by its facts alone tells; each is empty for not known. A firm's
	// Seat is not said to be where it worked; Place is where a mill stands.
	Seat, Place, Founder string
	Record               *cited.Source // of those facts, with the dates where no article gives them
}

// List is the people in the order they lived, then the firms in the order they were founded.
type List struct{ *keyed.List[Maker] }

// New is a list of makers.
func New(all []Maker) *List {
	return &List{keyed.New(all, func(m *Maker) string { return m.ID })}
}

// People are those who are no firm; Firms those that are.
func (l *List) People() []*Maker { return l.Where(func(m *Maker) bool { return m.Is != Firm }) }
func (l *List) Firms() []*Maker  { return l.Where(func(m *Maker) bool { return m.Is == Firm }) }

// Behind are the makers joined to a mechanism.
func (l *List) Behind(mechanism string) []*Maker {
	return l.Where(func(m *Maker) bool { return slices.Contains(m.Mechanisms, mechanism) })
}

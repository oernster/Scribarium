// Package moments is what happened to writing instruments and when, each dated as its source
// writes it.
package moments

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Dated is a date as another source has it.
type Dated struct {
	Date  string
	Words cited.Words
}

// Moment is one of them. Sort is what sort of event it is, one of Sorts; Year is where it stands
// among the others, below 0 before our era. Exact says how fine the date is, as "century".
type Moment struct {
	ID, Label, Date, Place, Region string
	Year                           int
	Exact, Sort                    string
	Words                          []cited.Words
	Article                        string // what Read about it opens; empty where its source is none
	Kinds, Makers                  []string
	Other                          *Dated // the date where another source has a different one (FR-043)
	Shows                          string // the words under its picture
	Picture                        *cited.Picture
}

// Regions are the parts of the world, one line of time for each (FR-041).
var Regions = []string{"Europe", "Africa", "Middle East and Central Asia", "South Asia", "Southeast Asia", "East Asia", "North America", "Latin America"}

// Sorts are the sorts of event, none written for another (FR-044).
var Sorts = []string{"used", "made", "invented", "patent filed", "patent granted", "struck down by a court", "shown", "sold", "adopted", "published", "founded", "found", "destroyed"}

// Line is the moments in their order.
type Line struct{ *keyed.List[Moment] }

// New is a line of moments.
func New(all []Moment) *Line {
	return &Line{keyed.New(all, func(m *Moment) string { return m.ID })}
}

// OfKind are the moments about a kind of instrument; Of those somebody has a part in.
func (l *Line) OfKind(id string) []*Moment {
	return l.Where(func(m *Moment) bool { return slices.Contains(m.Kinds, id) })
}

func (l *Line) Of(maker string) []*Moment {
	return l.Where(func(m *Moment) bool { return slices.Contains(m.Makers, maker) })
}

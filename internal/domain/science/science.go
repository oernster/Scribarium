// Package science is why a pen writes: the principles, with the figures that were measured.
package science

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Group is what a principle is about (FR-063).
type Group int

// The groups, in the order they are listed.
const (
	Flows Group = iota
	Bends
	Dries
	Light
	Sensed
	Groups // how many there are
)

// String is the group's name.
func (g Group) String() string {
	return [Groups]string{"How a liquid climbs and flows", "How a point bends and rubs", "How a mark dries and stays", "What light does to it", "How a pen is sensed"}[g]
}

// Letter is one of a formula's with what it stands for.
type Letter struct{ Letter, Means string }

// Formula is one with each of its letters explained (FR-064).
type Formula struct {
	Text    string
	Letters []Letter
	From    cited.Source
}

// Principle is one of them. Formula is nil where it has none; Experiment is the ID of the one
// that shows it, empty for none; Measured are the IDs of figures.
type Principle struct {
	ID, Title                        string
	Group                            Group
	Words                            []cited.Words
	Article                          string
	Formula                          *Formula
	Experiment                       string
	Near, Mechanisms, Inks, Measured []string
}

// Value is a figure as its source gives it, never apart from how it was measured and what at.
// Warm says that Given has the temperature: any page of one without it says that it is not
// known (FR-056).
type Value struct {
	ID, Group           string
	Of, Quantity        string
	Value, Unit, Spread string
	Method, Given       string
	Warm                bool
	From                cited.Source
}

// List is the principles, group by group, with the figures.
type List struct {
	*keyed.List[Principle]
	Values *keyed.List[Value]
}

// New is a list of principles and figures.
func New(all []Principle, values []Value) *List {
	return &List{keyed.New(all, func(p *Principle) string { return p.ID }), keyed.New(values, func(v *Value) string { return v.ID })}
}

// Of are the principles of a group.
func (l *List) Of(g Group) []*Principle {
	return l.Where(func(p *Principle) bool { return p.Group == g })
}

// In are the principles a mechanism shows; Behind those an ink does.
func (l *List) In(mechanism string) []*Principle {
	return l.Where(func(p *Principle) bool { return slices.Contains(p.Mechanisms, mechanism) })
}

func (l *List) Behind(ink string) []*Principle {
	return l.Where(func(p *Principle) bool { return slices.Contains(p.Inks, ink) })
}

// Figures are the values of a group, as all that was measured of pencils.
func (l *List) Figures(group string) []*Value {
	return l.Values.Where(func(v *Value) bool { return v.Group == group })
}

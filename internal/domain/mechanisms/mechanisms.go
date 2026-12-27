// Package mechanisms is how the instruments bring ink, lead or a signal to a point: what the
// sources say of each and the drawings of it.
package mechanisms

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Group is a sort of mechanism (FR-030).
type Group int

// The groups, in the order they are listed.
const (
	Points Group = iota
	Nibs
	Fillers
	Pencils
	Balls
	Sensed
	Groups // how many there are
)

// String is the group's name.
func (g Group) String() string {
	return [Groups]string{"Points that are cut or pressed", "Nibs and feeds", "Ways of filling", "Pencils", "Balls, fibres, brushes", "Sensed pens and their screens"}[g]
}

// Named is a part by its name with the sentence that tells what it does.
type Named struct {
	Name  string
	Words cited.Words
}

// Step is a sentence about the motion with the numbers of the drawn stages it is about, from 1;
// none where nothing is drawn by stages.
type Step struct {
	Words  cited.Words
	Stages []int
}

// Mechanism is one of them. Drawn are the sources its stages were set out from and none where
// it has no stages (FR-033).
type Mechanism struct {
	ID, Name string
	Group    Group
	Explains []cited.Words
	Parts    []Named
	Steps    []Step
	History  []cited.Words // who made it and when
	Disputed []cited.Words // where sources differ about that (FR-053)
	Forms    []cited.Words // other forms of it
	Drawn    []cited.Source
}

// Said are the sentences for a drawn stage, counted from 1; none where no source has one, so
// that the stage shows its title alone (FR-032).
func (m *Mechanism) Said(stage int) (out []cited.Words) {
	for _, s := range m.Steps {
		if slices.Contains(s.Stages, stage) {
			out = append(out, s.Words)
		}
	}
	return out
}

// Still is a mechanism drawn once. Compared names the published figure or description its
// drawing was held to and is empty until it has been; without a line here it is left out of the
// app with everything that leads to it (FR-033).
type Still struct{ ID, Compared, Address string }

// List is the mechanisms, group by group.
type List struct {
	*keyed.List[Mechanism]
	drawings map[string]*Drawing
}

// New is a list of mechanisms with the drawings of those set out by stages, by their IDs.
func New(all []Mechanism, drawings map[string]*Drawing) *List {
	return &List{keyed.New(all, func(m *Mechanism) string { return m.ID }), drawings}
}

// Drawing is that of a mechanism; nil where no motion is held.
func (l *List) Drawing(id string) *Drawing { return l.drawings[id] }

// Of are the mechanisms of a group.
func (l *List) Of(g Group) []*Mechanism {
	return l.Where(func(m *Mechanism) bool { return m.Group == g })
}

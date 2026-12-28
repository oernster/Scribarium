package application

// Subject is a part of the app with a tile of its own. What is kept has its number, so a new
// one goes at the end.
type Subject int

const (
	// Front is the front page, which is no subject.
	Front Subject = iota
	Collection
	Mechanisms
	Timeline
	Makers
	Inks
	Surfaces
	Science
	Laboratory
	MyDesk
	subjects
)

// Subjects are those with a tile on the front page, in the order of the tiles (FR-001).
var Subjects = []Subject{Collection, Mechanisms, Timeline, Makers, Inks, Surfaces, Science, Laboratory, MyDesk}

// Page is what is showing with where each subject was left since the app opened. A bookmark is
// one with its own subject's place alone. What is kept has the names of its fields, so a new
// one is added and none is renamed.
type Page struct {
	Subject    Subject
	Collection CollectionAt
	Mechanisms MechanismsAt
	Timeline   TimelineAt
	Makers     MakersAt
	Inks       InksAt
	Surfaces   SurfacesAt
	Science    ScienceAt
	Laboratory LaboratoryAt
	MyDesk     MyDeskAt
}

// Of is the subject showing; At the page with another in its place.
func (p Page) Of() Subject { return p.Subject }

func (p Page) At(s Subject) Page {
	p.Subject = s
	return p
}

// With is p gone to from's subject at the place from has in it.
func (p Page) With(from Page) Page {
	switch p.Subject = from.Subject; p.Subject {
	case Collection:
		p.Collection = p.Collection.with(from.Collection)
	case Mechanisms:
		p.Mechanisms = from.Mechanisms
	case Timeline:
		p.Timeline = from.Timeline
	case Makers:
		p.Makers = from.Makers.settled()
	case Inks:
		p.Inks = from.Inks
	case Surfaces:
		p.Surfaces = from.Surfaces
	case Science:
		p.Science = from.Science
	case Laboratory:
		p.Laboratory = p.Laboratory.with(from.Laboratory)
	case MyDesk:
		p.MyDesk = from.MyDesk.settled()
	}
	return p
}

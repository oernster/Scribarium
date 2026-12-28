// Package collection is the instruments that museums hold, the kinds they are of and the
// families the kinds belong to.
package collection

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/keyed"
)

// Family is the kinds that leave a mark the same way. Name is short enough for its card, Whole
// heads its page; Object is the ID of the one its card shows, empty where none is held.
type Family struct{ ID, Name, Whole, Marks, Object string }

// Kind is one sort of instrument. Marks, Ink and On are how it leaves a mark, what with and on
// what, each a few words. Object is the one its page shows; empty where none is held. Picture is
// then a photograph of the kind itself, nil where there is no free one; Shows is what is on it.
type Kind struct {
	ID, Name, Family           string
	Also                       []string
	Marks, Ink, On             string
	Words                      []cited.Words // none where no source has a free sentence
	Article                    string
	Object, Shows              string
	Picture                    *cited.Picture
	Mechanisms, Inks, Surfaces []string
}

// Object is one thing in a museum. A text is as its museum's record has it and empty where the
// record has nothing; Year is where it stands among the others, below 0 before our era.
type Object struct {
	ID, Name, Maker, Date, Place string
	Culture                      string // whose it is, where the record says that and no place
	Country                      string // the code of the one it was made in; empty where the record names no single one
	Materials, Size              string
	Museum, Number               string
	Family, Kind, Region         string // no Family and no Kind where the record does not say
	Year                         int
	Dated                        bool
	Is                           string // what the record says it is, as "patent model"
	Notice                       string // the word for what is not an original; empty for one
	Strong                       bool   // its photograph is good enough for the front page
	Page, Record                 string // the address of its record and that record's licence
	Words                        *cited.Words
	Picture                      *cited.Picture
	Makers                       []string // those its record names without doubt (FR-051)
}

// MadeAt is where the record says it was made: its place, else the culture where that names a
// country.
func (o *Object) MadeAt() string {
	if o.Place == "" && o.Country != "" {
		return o.Culture
	}
	return o.Place
}

// Undated is the century of an object whose record has no date.
const Undated = "undated"

// Century is the one an object is from, as dates has it; Undated for none.
func (o *Object) Century() string {
	if !o.Dated {
		return Undated
	}
	return dates.Century(o.Year)
}

// List is the families, the kinds and the objects, each in its order: the kinds family by family,
// the objects by date with those of none last.
type List struct {
	Families *keyed.List[Family]
	Kinds    *keyed.List[Kind]
	Objects  *keyed.List[Object]
}

// New is a list of these.
func New(families []Family, kinds []Kind, objects []Object) *List {
	return &List{
		Families: keyed.New(families, func(f *Family) string { return f.ID }),
		Kinds:    keyed.New(kinds, func(k *Kind) string { return k.ID }),
		Objects:  keyed.New(objects, func(o *Object) string { return o.ID }),
	}
}

// OfKind are the objects of a kind; OfFamily those of a family, the ones of no kind among them.
func (l *List) OfKind(id string) []*Object {
	return l.Objects.Where(func(o *Object) bool { return o.Kind == id })
}

func (l *List) OfFamily(id string) []*Object {
	return l.Objects.Where(func(o *Object) bool { return o.Family == id })
}

// OfNoKind are the objects of a family whose record does not tell which kind they are.
func (l *List) OfNoKind(family string) []*Object {
	return l.Objects.Where(func(o *Object) bool { return o.Family == family && o.Kind == "" })
}

// MadeIn are the objects made in the country of a code; for no code those with none.
func (l *List) MadeIn(country string) []*Object {
	return l.Objects.Where(func(o *Object) bool { return o.Country == country })
}

// By are the objects somebody made.
func (l *List) By(maker string) []*Object {
	return l.Objects.Where(func(o *Object) bool { return slices.Contains(o.Makers, maker) })
}

// KindsOf are the kinds of a family.
func (l *List) KindsOf(family string) []*Kind {
	return l.Kinds.Where(func(k *Kind) bool { return k.Family == family })
}

// WorkingBy are the kinds that a mechanism is in; Using those that write with an ink; On those
// that write on a surface.
func (l *List) WorkingBy(mechanism string) []*Kind {
	return l.Kinds.Where(func(k *Kind) bool { return slices.Contains(k.Mechanisms, mechanism) })
}

func (l *List) Using(ink string) []*Kind {
	return l.Kinds.Where(func(k *Kind) bool { return slices.Contains(k.Inks, ink) })
}

func (l *List) On(surface string) []*Kind {
	return l.Kinds.Where(func(k *Kind) bool { return slices.Contains(k.Surfaces, surface) })
}

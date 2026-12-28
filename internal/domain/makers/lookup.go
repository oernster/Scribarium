package makers

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/letters"
)

// Craft is what a maker made.
type Craft string

// The crafts. Pens are those with nibs, brushes and markers.
const (
	Paper       Craft = "paper"
	Ink         Craft = "ink"
	Pens        Craft = "pens"
	Pencils     Craft = "pencils"
	Typewriters Craft = "typewriters"
	Other       Craft = "other"
)

// Crafts are all of them, in the order the lookup has them.
var Crafts = []Craft{Paper, Ink, Pens, Pencils, Typewriters, Other}

// Or is the craft; paper, the first of them, where it is none.
func (c Craft) Or() Craft { return cmp.Or(c, Paper) }

// unfiled are the words that a name is not filed under.
var unfiled = []string{"the ", "cal ", "a s "}

// filed is a name as it is filed: folded, without the first word that says nothing.
func filed(m *Maker) string {
	name := letters.Fold(m.Filed)
	for _, w := range unfiled {
		if rest, is := strings.CutPrefix(name, w); is {
			return rest
		}
	}
	return name
}

// Initial is the letter a maker stands under.
func Initial(m *Maker) string { return strings.ToUpper(filed(m)[:1]) }

// Lookup is every maker the app names, from A to Z by the name each is filed under (FR-104).
type Lookup struct{ *keyed.List[Maker] }

// NewLookup is the lookup of some makers.
func NewLookup(all []Maker) *Lookup {
	all = slices.Clone(all)
	slices.SortStableFunc(all, func(a, b Maker) int { return cmp.Compare(filed(&a), filed(&b)) })
	return &Lookup{keyed.New(all, func(m *Maker) string { return m.ID })}
}

// In are those of a craft who worked in a country; an empty country is any.
func (l *Lookup) In(craft Craft, country string) []*Maker {
	return l.Where(func(m *Maker) bool {
		return slices.Contains(m.Crafts, craft) && (country == "" || slices.Contains(m.Countries, country))
	})
}

// Land is a country with how many makers of a craft worked there.
type Land struct {
	Name string
	Of   int
}

// Lands are the countries with a maker of a craft, from A to Z.
func (l *Lookup) Lands(craft Craft) (lands []Land) {
	count := map[string]int{}
	for _, m := range l.In(craft, "") {
		for _, c := range m.Countries {
			count[c]++
		}
	}
	for _, name := range slices.Sorted(maps.Keys(count)) {
		lands = append(lands, Land{name, count[name]})
	}
	return lands
}

// Near are up to so many firms of a craft founded next before a firm and next after it, those
// before first. A person was not founded: they have none, nor has a firm whose year is not known
// (FR-111).
func (l *Lookup) Near(m *Maker, craft Craft, most int) (before, after []*Maker) {
	if !founded(m) {
		return nil, nil
	}
	dated := l.In(craft, "")
	dated = slices.DeleteFunc(dated, func(o *Maker) bool { return !founded(o) })
	slices.SortStableFunc(dated, func(a, b *Maker) int { return cmp.Compare(a.Begun, b.Begun) })
	at := slices.IndexFunc(dated, func(o *Maker) bool { return o.ID == m.ID })
	from := max(0, min(at-most/2, len(dated)-most-1))
	return dated[from:at], dated[at+1 : min(from+most+1, len(dated))]
}

// founded says that a maker is a firm whose first year is known.
func founded(m *Maker) bool { return m.Is == Firm && m.Begun != 0 }

// Named is the maker of that name; nil for none.
func (l *Lookup) Named(name string) *Maker {
	if of := l.Where(func(m *Maker) bool { return m.Name == name }); len(of) > 0 {
		return of[0]
	}
	return nil
}

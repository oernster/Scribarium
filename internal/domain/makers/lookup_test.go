package makers_test

import (
	"strings"
	"testing"

	. "scribarium/internal/domain/makers"
)

func some() *Lookup {
	firm := func(id, name string, begun int, craft Craft, in ...string) Maker {
		return Maker{ID: id, Name: name, Filed: name, Is: Firm, Begun: begun, Crafts: []Craft{craft}, Countries: in}
	}
	return NewLookup([]Maker{
		firm("z", "Zanders", 1829, Paper, "Germany"),
		firm("navigator", "The Navigator Company", 2001, Paper, "Portugal"),
		firm("jarvenoja", "Järvenoja", 1765, Paper, "Finland"),
		firm("arjo", "Arjowiggins", 1990, Paper, "France", "United Kingdom"),
		firm("undated", "Nash Mill", 0, Paper, "United Kingdom"),
		firm("bic", "Bic", 1945, Pens, "France"),
		{ID: "whatman-james", Name: "James Whatman", Filed: "Whatman, James", Is: Person, Begun: 1702, Crafts: []Craft{Paper, Other}, Countries: []string{"United Kingdom"}},
	})
}

func names(of []*Maker) string {
	var out []string
	for _, m := range of {
		out = append(out, m.ID)
	}
	return strings.Join(out, " ")
}

// FR-104, FR-105, FR-108: from A to Z by the name each is filed under, whatever its marks and its
// first word; in each of its crafts and of its countries.
func TestTheLookup(t *testing.T) {
	t.Parallel()
	l := some()
	for _, c := range []struct {
		craft   Craft
		country string
		want    string
	}{
		{Paper, "", "arjo jarvenoja undated navigator whatman-james z"},
		{Paper, "United Kingdom", "arjo undated whatman-james"},
		{Pens, "", "bic"},
		{Other, "", "whatman-james"},
		{Ink, "", ""},
	} {
		if got := names(l.In(c.craft, c.country)); got != c.want {
			t.Errorf("%s in %q: %s", c.craft, c.country, got)
		}
	}
	if got := Initial(l.One("navigator")) + Initial(l.One("jarvenoja")) + Initial(l.One("whatman-james")); got != "NJW" {
		t.Errorf("they stand under %s", got)
	}
	lands := l.Lands(Paper)
	if len(lands) != 5 || lands[0] != (Land{"Finland", 1}) || lands[4] != (Land{"United Kingdom", 3}) {
		t.Errorf("the countries are %v", lands)
	}
	if l.Named("Bic").ID != "bic" || l.Named("nobody") != nil {
		t.Error("a name finds another maker")
	}
}

// FR-110, FR-111: the firms founded next before and after; none for a person or a firm of no year.
func TestFoundedNear(t *testing.T) {
	t.Parallel()
	l := some()
	for _, c := range []struct {
		id     string
		most   int
		before string
		after  string
	}{
		{"z", 2, "jarvenoja", "arjo"},
		{"jarvenoja", 2, "", "z arjo"},
		{"navigator", 2, "z arjo", ""},
		{"z", 6, "jarvenoja", "arjo navigator"},
		{"whatman-james", 2, "", ""},
		{"undated", 2, "", ""},
	} {
		before, after := l.Near(l.One(c.id), Paper, c.most)
		if names(before) != c.before || names(after) != c.after {
			t.Errorf("near %s: %s; %s", c.id, names(before), names(after))
		}
	}
}

// FR-109: a craft that is not chosen is that of paper.
func TestNoCraftIsPaper(t *testing.T) {
	t.Parallel()
	if none, chosen := Craft("").Or(), Ink.Or(); none != Paper || chosen != Ink {
		t.Errorf("none is %q, ink is %q", none, chosen)
	}
}

package collection

import (
	"slices"
	"testing"
)

// FR-020, FR-021, FR-051: what belongs together is found from each side; an object of no kind is
// still one of its family.
func TestWhatBelongsTogether(t *testing.T) {
	t.Parallel()
	l := New([]Family{{ID: "nibs"}, {ID: "sensed"}},
		[]Kind{{ID: "quill", Family: "nibs", Mechanisms: []string{"slit"}, Inks: []string{"iron-gall"}, Surfaces: []string{"parchment"}}, {ID: "stylus", Family: "sensed"}},
		[]Object{{ID: "a", Family: "nibs", Kind: "quill", Makers: []string{"mitchell"}}, {ID: "b", Family: "nibs"}, {ID: "c"}})
	objects := func(of []*Object) (out []string) {
		for _, o := range of {
			out = append(out, o.ID)
		}
		return out
	}
	kinds := func(of []*Kind) (out []string) {
		for _, k := range of {
			out = append(out, k.ID)
		}
		return out
	}
	quill := []string{"quill"}
	for what, c := range map[string]struct{ got, want []string }{
		"a kind's objects":       {objects(l.OfKind("quill")), []string{"a"}},
		"a kind with none":       {objects(l.OfKind("stylus")), nil},
		"a family's objects":     {objects(l.OfFamily("nibs")), []string{"a", "b"}},
		"objects of no kind":     {objects(l.OfNoKind("nibs")), []string{"b"}},
		"a maker's objects":      {objects(l.By("mitchell")), []string{"a"}},
		"a family's kinds":       {kinds(l.KindsOf("nibs")), quill},
		"a mechanism's kinds":    {kinds(l.WorkingBy("slit")), quill},
		"an ink's kinds":         {kinds(l.Using("iron-gall")), quill},
		"a surface's kinds":      {kinds(l.On("parchment")), quill},
		"an ink nobody uses":     {kinds(l.Using("gel")), nil},
		"objects of no family":   {objects(l.OfFamily("")), []string{"c"}},
		"kinds that have no ink": {kinds(l.On("wax")), nil},
	} {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s are %q, not %q", what, c.got, c.want)
		}
	}
	if l.Families.One("sensed") == nil {
		t.Error("a family is not found")
	}
}

// FR-024: an object stands in the century of its year; one with no date in its record in none.
func TestTheCenturyOfAnObject(t *testing.T) {
	t.Parallel()
	for want, o := range map[string]Object{"19th": {Year: 1845, Dated: true}, "BC": {Year: -3100, Dated: true}, Undated: {}} {
		if got := o.Century(); got != want {
			t.Errorf("%v is of %q, not %q", o, got, want)
		}
	}
}

// FR-102: a culture stands for the place only where it names a country; an object is counted in one
// country or in none.
func TestWhereItWasMade(t *testing.T) {
	t.Parallel()
	l := New(nil, nil, []Object{
		{ID: "placed", Place: "Thebes", Culture: "Egyptian", Country: "EG"},
		{ID: "by culture", Culture: "China", Country: "CN"},
		{ID: "no country", Culture: "Mesopotamian"},
	})
	for i, want := range []string{"Thebes", "China", ""} {
		o := l.Objects.All()[i]
		if got := o.MadeAt(); got != want {
			t.Errorf("%s was made at %q, not %q", o.ID, got, want)
		}
	}
	for country, want := range map[string]string{"EG": "placed", "CN": "by culture", "": "no country"} {
		if got := l.MadeIn(country); len(got) != 1 || got[0].ID != want {
			t.Errorf("%d objects are made in %q, not %s alone", len(got), country, want)
		}
	}
}

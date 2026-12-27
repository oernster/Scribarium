package science

import "testing"

// FR-065: the leads stand in the order of their grades; one that is softer than its grade says
// is told; other figures of pencils are not taken for hardness.
func TestLeads(t *testing.T) {
	t.Parallel()
	l := New(nil, []Value{
		{ID: "1", Group: Pencils, Of: "pencil lead 2B", Quantity: "hardness", Value: "332"}, {ID: "2", Group: Pencils, Of: "pencil lead 2B", Quantity: "reduced modulus", Value: "9.35"},
		{ID: "3", Group: Pencils, Of: "pencil lead B", Quantity: "hardness", Value: "262"}, {ID: "4", Group: Pencils, Of: "pencil lead 4H", Quantity: "hardness", Value: "1,100"},
		{ID: "5", Group: Pencils, Of: "pencil lead F", Quantity: "hardness", Value: "hard"}, {ID: "6", Group: "stiffness", Of: "steel", Quantity: "hardness", Value: "1"},
	})
	got := l.Leads()
	want := []struct {
		grade    string
		hardness float64
		astray   bool
	}{{"2B", 332, false}, {"B", 262, true}, {"4H", 1100, false}}
	if len(got) != len(want) {
		t.Fatalf("the leads are %v", got)
	}
	for i, w := range want {
		if g := got[i]; g.Grade != w.grade || g.Hardness != w.hardness || g.Astray != w.astray {
			t.Errorf("lead %d is %s at %v, astray %v", i, g.Grade, g.Hardness, g.Astray)
		}
	}
	if got[2].Value.Value != "1,100" {
		t.Errorf("4H is written %q", got[2].Value.Value)
	}
}

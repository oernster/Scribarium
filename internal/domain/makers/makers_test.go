package makers

import "testing"

// FR-050, FR-053: a legend stands with the people; a firm stands apart; a mechanism finds
// whoever is behind it.
func TestTheyAreFound(t *testing.T) {
	t.Parallel()
	l := New([]Maker{{ID: "meng-tian", Is: Legend}, {ID: "biro", Is: Person, Mechanisms: []string{"ballpoint"}}, {ID: "parker", Is: Firm}})
	if p, f := l.People(), l.Firms(); len(p) != 2 || p[0].ID != "meng-tian" || len(f) != 1 || f[0].ID != "parker" {
		t.Errorf("the people are %v, the firms %v", p, f)
	}
	if got := l.Behind("ballpoint"); len(got) != 1 || got[0].ID != "biro" {
		t.Errorf("the ballpoint is joined to %v", got)
	}
}

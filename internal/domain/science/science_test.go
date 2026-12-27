package science

import "testing"

// FR-063, FR-064: a principle is found by its group, by a mechanism and by an ink; a figure by
// its group.
func TestTheyAreFound(t *testing.T) {
	t.Parallel()
	l := New([]Principle{{ID: "slit", Mechanisms: []string{"dip_nib"}}, {ID: "fading", Group: Light, Inks: []string{"dye"}}}, []Value{{ID: "hb", Group: "pencil"}, {ID: "steel", Group: "stiffness"}})
	for what, c := range map[string]struct {
		got  []*Principle
		want string
	}{"a group": {l.Of(Light), "fading"}, "a mechanism": {l.In("dip_nib"), "slit"}, "an ink": {l.Behind("dye"), "fading"}} {
		if len(c.got) != 1 || c.got[0].ID != c.want {
			t.Errorf("%s has %v", what, c.got)
		}
	}
	if Light.String() != "What light does to it" {
		t.Errorf("the group is %q", Light)
	}
	if got := l.Figures("pencil"); len(got) != 1 || got[0].ID != "hb" || l.Values.One("steel") == nil {
		t.Errorf("the pencils' figures are %v", got)
	}
}

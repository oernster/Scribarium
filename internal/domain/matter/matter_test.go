package matter

import "testing"

// FR-055, FR-060: inks and surfaces are found by their groups; a surface finds its inks.
func TestTheyAreFound(t *testing.T) {
	t.Parallel()
	inks := NewInks([]Ink{{ID: "carbon", Surfaces: []string{"papyrus"}}, {ID: "iron-gall", Group: Changing}})
	surfaces := NewSurfaces([]Surface{{ID: "clay"}, {ID: "papyrus", Group: Grown}})
	if got := inks.Of(Changing); len(got) != 1 || got[0].ID != "iron-gall" || Changing.String() != "Inks that change after writing" {
		t.Errorf("%q are %v", Changing, got)
	}
	if got := inks.On("papyrus"); len(got) != 1 || got[0].ID != "carbon" {
		t.Errorf("on papyrus are %v", got)
	}
	if got := surfaces.Of(Grown); len(got) != 1 || got[0].ID != "papyrus" || Grown.String() != "Plants and skins" {
		t.Errorf("%q are %v", Grown, got)
	}
}

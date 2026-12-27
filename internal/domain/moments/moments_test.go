package moments

import "testing"

// FR-042: a moment is found by its ID, by a kind of instrument and by a maker.
func TestTheLine(t *testing.T) {
	t.Parallel()
	l := New([]Moment{{ID: "eraser", Makers: []string{"lipman"}}, {ID: "budapest", Kinds: []string{"ballpoint"}}})
	if l.One("eraser") == nil || l.One("none") != nil {
		t.Error("the wrong moment is held")
	}
	if got := l.OfKind("ballpoint"); len(got) != 1 || got[0].ID != "budapest" {
		t.Errorf("a kind's moments are %v", got)
	}
	if got := l.Of("lipman"); len(got) != 1 || got[0].ID != "eraser" {
		t.Errorf("a maker's moments are %v", got)
	}
}

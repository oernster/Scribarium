package sources

import (
	"testing"

	"remarkablepro-common/testkit/atlaskit"

	"scribarium/internal/infrastructure/packed"
)

// FR-003, FR-004, FR-011, FR-028, FR-052: every sentence built in is whole and has nothing of its
// page's own about it; every photograph has its maker, a licence that lets it be passed on and
// its page.
func TestTheWordsAreClean(t *testing.T) {
	t.Parallel()
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range Words(all) {
		if wrong := atlaskit.Faults(w.Words); len(wrong) > 0 {
			t.Errorf("%s has %q: %q", w.Of, wrong, w.Sentences)
		}
	}
	for _, s := range Shots(all) {
		if wrong := atlaskit.Unfit(s.Picture); len(wrong) > 0 {
			t.Errorf("%s: %q of %+v", s.Key, wrong, s.Picture)
		}
	}
}

package mechanisms

import (
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/outlines"
)

// FR-030, FR-032, FR-033: each is in one group; a stage has the sentences that are about it or
// none; a mechanism with no stages has no drawing of them.
func TestTheList(t *testing.T) {
	t.Parallel()
	first, second := cited.Words{Sentences: []string{"The lever is lifted."}}, cited.Words{Sentences: []string{"The sac is pressed flat."}}
	l := New([]Mechanism{{ID: "lever", Group: Fillers, Steps: []Step{{Words: first, Stages: []int{2}}, {Words: second, Stages: []int{2, 3}}}}, {ID: "quill"}}, map[string]*Drawing{"lever": {}})
	if got := l.Of(Fillers); len(got) != 1 || got[0].ID != "lever" || Fillers.String() != "Ways of filling" {
		t.Errorf("%v are %q", got, Fillers)
	}
	for stage, want := range map[int]int{1: 0, 2: 2, 3: 1} {
		if got := l.One("lever").Said(stage); len(got) != want {
			t.Errorf("stage %d is told by %v", stage, got)
		}
	}
	if l.Drawing("lever") == nil || l.Drawing("quill") != nil {
		t.Error("the wrong mechanism has stages")
	}
}

// FR-031: what the shared pages draw of a stage is each of its parts in its order.
func TestAStageIsDrawnWhole(t *testing.T) {
	t.Parallel()
	s := Stage{Name: "Full", Parts: []Part{{Part: outlines.Part{Name: "barrel"}, Kind: Solid}, {Part: outlines.Part{Name: "ink"}, Kind: Ink}}}
	if got := s.Bare(); got.Name != "Full" || len(got.Parts) != 2 || got.Parts[0].Name != "barrel" || got.Parts[1].Name != "ink" {
		t.Errorf("%v", got)
	}
}

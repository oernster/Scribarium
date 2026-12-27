package laboratory

import "testing"

// FR-071, FR-073, FR-076, FR-078: the first settings are those of the drawings and give their
// answers.
func TestTheFirstSettings(t *testing.T) {
	t.Parallel()
	close(t, "the rise", float64(FirstRise.Tube().Rise()), 0.148615823145691)
	close(t, "the flow", float64(FirstFlow.Channel().Flow()), 1.22718463030851e-10)
	close(t, "the Reynolds number", FirstFlow.Channel().Reynolds(), 0.78125)
	close(t, "the bend", float64(FirstBending.Strip().Moves()), 3.125e-05)
	if !FirstRise.Holds() || !FirstFlow.Holds() || !FirstBending.Holds() {
		t.Error("the first settings are past a limit")
	}
	if (RiseSet{}).Holds() || (FlowSet{}).Holds() || (BendingSet{}).Holds() {
		t.Error("a set with nothing in it holds")
	}
}

// FR-072: a setting stops at its limits; a tube's radius never reaches 0.
func TestADialStops(t *testing.T) {
	t.Parallel()
	for v, want := range map[int]int{-1: 5, 0: 5, 5: 5, 6: 6, 1000: 1000, 1001: 1000} {
		if got := TubeMicrometres.To(v); got != want || TubeMicrometres.Has(v) != (v == want) {
			t.Errorf("%d goes to %d, not %d", v, got, want)
		}
	}
}

// FR-074: at 90 degrees the answer is 0 itself.
func TestUprightIsNothing(t *testing.T) {
	t.Parallel()
	s := FirstRise
	s.Angle = 90
	if got := s.Tube().Rise(); got != 0 {
		t.Errorf("it stands at %v", got)
	}
}

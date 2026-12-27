package laboratory

import (
	"math"
	"testing"
)

// FR-095: water in a pore of 1 micrometre goes 6.03324 mm in a second and twice as far in four.
func TestSoaking(t *testing.T) {
	t.Parallel()
	const cases = 1e-9 // the values were worked out in 50 digits and kept in ten
	for name, c := range map[string]struct {
		pore  Pore
		after Seconds
		gone  float64
	}{
		"water, 1 second":   {Pore{1e-6, 0.0728, 0, 0.001}, 1, 0.006033241252},
		"water, 4 seconds":  {Pore{1e-6, 0.0728, 0, 0.001}, 4, 0.0120664825},
		"a measured paper":  {Pore{2.25e-7, 0.0728, 55.9, 0.001005}, 1, 0.002137472671},
		"a thicker ink":     {Pore{1e-6, 0.045, 30, 0.0076}, 1, 0.001601215475},
		"at the start":      {Pore{1e-6, 0.0728, 0, 0.001}, 0, 0},
		"slow at 89 degree": {Pore{1e-6, 0.0728, 89, 0.001}, 1, 0.0007970367584},
	} {
		if got := float64(c.pore.Gone(c.after)); math.Abs(got-c.gone) > cases*c.gone || !c.pore.Draws() {
			t.Errorf("%s: %.12g, not %.12g", name, got, c.gone)
		}
	}
	first := FirstSoaking.Pore()
	close(t, "four times the time", float64(first.Gone(4)), 2*float64(first.Gone(1)))
}

// FR-096: from 90 degrees on nothing is drawn in, not even as much as the cosine of the nearest
// number to it would have.
func TestNotDrawnIn(t *testing.T) {
	t.Parallel()
	for angle, want := range map[Degrees]bool{0: true, 89: true, 90: false, 100: false, 120: false} {
		if got := (Pore{Angle: angle}).Draws(); got != want {
			t.Errorf("at %v degrees it is %v that it is drawn in", angle, got)
		}
	}
}

// FR-097: 1 N on 0.5 mm is 5.093 MPa, a quarter of it on twice the width; the drag stays 0.2 N.
func TestPressing(t *testing.T) {
	t.Parallel()
	const cases = 1e-5 // the values have six digits
	for name, c := range map[string]struct {
		point                Point
		area, pressure, drag float64
	}{
		"half a newton":    {Point{0.5, 5e-4, 0.2}, 0.19635e-6, 2.54648e6, 0.1},
		"one newton":       {Point{1, 5e-4, 0.2}, 0.19635e-6, 5.09296e6, 0.2},
		"twice as wide":    {Point{1, 1e-3, 0.2}, 0.785398e-6, 1.27324e6, 0.2},
		"a stylus":         {Point{1, 1e-4, 0.2}, 0.00785398e-6, 127.324e6, 0.2},
		"no friction":      {Point{1, 5e-4, 0}, 0.19635e-6, 5.09296e6, 0},
		"no force":         {Point{0, 5e-4, 0.2}, 0.19635e-6, 0, 0},
		"a grip like that": {Point{1, 5e-4, 1.2}, 0.19635e-6, 5.09296e6, 1.2},
	} {
		for what, v := range map[string][2]float64{
			"area": {float64(c.point.Area()), c.area}, "pressure": {float64(c.point.Pressure()), c.pressure}, "drag": {float64(c.point.Drag()), c.drag},
		} {
			if math.Abs(v[0]-v[1]) > cases*v[1] {
				t.Errorf("%s: the %s is %g, not %g", name, what, v[0], v[1])
			}
		}
	}
}

// FR-071: what the two start with is that of the drawings; a set with nothing in it does not hold.
func TestTheFirstSettingsOfThePaper(t *testing.T) {
	t.Parallel()
	close(t, "after a second", float64(FirstSoaking.Pore().Gone(1)), math.Sqrt(0.07274*1e-6/0.002))
	close(t, "the pressure", float64(FirstPressing.Point().Pressure()), 16/math.Pi*1e6)
	if !FirstSoaking.Holds() || !FirstPressing.Holds() || (SoakingSet{}).Holds() || (PressingSet{}).Holds() {
		t.Error("the limits do not hold the first settings or hold an empty set")
	}
}

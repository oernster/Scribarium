package laboratory

import (
	"math"
	"testing"
)

// near is how close a sum has to come to its value, as a share of it (NFR-ACCURATE-002). The
// values were worked out in 60 digits, apart from the app.
const near = 1e-10

func close(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > near*math.Abs(want) {
		t.Errorf("%s is %.14g, not %.14g", what, got, want)
	}
}

// FR-073, FR-074.
func TestCapillaryRise(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		tube      Tube
		rise, own float64
	}{
		"0.1 mm at 72 mN/m":        {Tube{1e-4, 0.072, 0, 1000, 9.80665}, 0.146839134668822, 0.00270960453451073},
		"the same at 90 degrees":   {Tube{1e-4, 0.072, 90, 1000, 9.80665}, 0, 0.00270960453451073},
		"water at 20 °C":           {Tube{1e-4, 0.07274, 0, 998.2, 9.80665}, 0.148615823145691, 0.00272594775395358},
		"half of it at 60 degrees": {Tube{1e-4, 0.07274, 60, 998.2, 9.80665}, 0.0743079115728456, 0.00272594775395358},
		"below at 100 degrees":     {Tube{1e-4, 0.07274, 100, 998.2, 9.80665}, -0.0258068668617201, 0.00272594775395358},
		"the most below":           {Tube{1e-4, 0.07274, 180, 998.2, 9.80665}, -0.148615823145691, 0.00272594775395358},
		"an ink in 15 µm":          {Tube{1.5e-5, 0.045, 30, 1020, 9.80665}, 0.519470673582205, 0.00212102522343136},
		"a pore":                   {Tube{2.25e-7, 0.0728, 55.9, 998.2, 9.80665}, 37.0615788860298, 0.00272707177891536},
		"a tube of 2 mm":           {Tube{2e-3, 0.07274, 0, 998.2, 9.80665}, 0.00743079115728456, 0.00272594775395358},
	} {
		close(t, name, float64(c.tube.Rise()), c.rise)
		close(t, "the capillary length of "+name, float64(c.tube.CapillaryLength()), c.own)
	}
}

// FR-075: 1 mm is too wide for water, 0.1 mm is not.
func TestATubeTooWide(t *testing.T) {
	t.Parallel()
	water := Tube{Tension: 0.07274, Heavier: 998.2, Gravity: 9.80665}
	edge := WideShare * water.CapillaryLength()
	for r, want := range map[Metres]bool{1e-3: true, 1e-4: false, edge: false, edge * 1.0001: true} {
		water.Radius = r
		if water.Wide() != want {
			t.Errorf("at %v m it is %v that it is too wide", r, !want)
		}
	}
}

// FR-076.
func TestFlow(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		channel         Channel
		flow, speed, re float64
	}{
		"50 µm at 1,000 Pa": {Channel{5e-5, 0.01, 1000, 0.002, 1000}, 1.22718463030851e-10, 0.015625, 0.78125},
		"half the radius":   {Channel{2.5e-5, 0.01, 1000, 0.002, 1000}, 7.66990393942821e-12, 0.00390625, 0.09765625},
		"the other way":     {Channel{5e-5, 0.01, -1000, 0.002, 1000}, -1.22718463030851e-10, -0.015625, 0.78125},
		"no pressure":       {Channel{5e-5, 0.01, 0, 0.002, 1000}, 0, 0, 0},
		"water at 20 °C":    {Channel{5e-5, 0.01, 1000, 0.0010016, 998.2}, 2.45044854294831e-10, 0.0312000798722045, 3.10941690579418},
		"a fountain pen's":  {Channel{5e-5, 0.01, 1000, 0.00760, 1000}, 3.22943323765398e-11, 0.00411184210526316, 0.0541031855955679},
		"glycerin":          {Channel{5e-5, 0.01, 1000, 0.94754, 1260}, 2.59025398465186e-13, 3.29801380416658e-05, 4.38556408515724e-06},
		"a tube of 1 mm":    {Channel{1e-3, 0.1, 1000, 0.001, 1000}, 3.92699081698724e-06, 1.25, 2500},
	} {
		close(t, name, float64(c.channel.Flow()), c.flow)
		close(t, "the speed of "+name, float64(c.channel.Speed()), c.speed)
		close(t, "the Reynolds number of "+name, c.channel.Reynolds(), c.re)
	}
}

// FR-077: on both sides of 2,300, whichever way it runs.
func TestAFlowThatIsNotSmooth(t *testing.T) {
	t.Parallel()
	at := func(p Pascals) Channel { return Channel{1e-3, 0.1, p, 0.001, 1000} } // 2.5 for each pascal
	for p, want := range map[Pascals]bool{919: false, 921: true, -919: false, -921: true} {
		if at(p).Rough() != want {
			t.Errorf("at %v Pa it is %v that it is rough, at %v", p, !want, at(p).Reynolds())
		}
	}
}

// FR-078: twice as thick bends an eighth as far, twice as long eight times.
func TestBending(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		strip               Strip
		moves, stress, load float64
	}{
		"5 mm by 1 by 0.2": {Strip{100e9, 0.05, 5e-3, 1e-3, 0.2e-3}, 3.125e-05, 37.5e6, 0.01875},
		"twice as thick":   {Strip{100e9, 0.05, 5e-3, 1e-3, 0.4e-3}, 3.90625e-06, 9.375e6, 0.00234375},
		"twice as long":    {Strip{100e9, 0.05, 10e-3, 1e-3, 0.2e-3}, 0.00025, 75e6, 0.075},
		"twice as wide":    {Strip{100e9, 0.05, 5e-3, 2e-3, 0.2e-3}, 1.5625e-05, 18.75e6, 0.009375},
		"no force":         {Strip{100e9, 0, 5e-3, 1e-3, 0.2e-3}, 0, 0, 0},
	} {
		close(t, name, float64(c.strip.Moves()), c.moves)
		close(t, "the stress of "+name, float64(c.strip.Stress()), c.stress)
		close(t, "the load of "+name, c.strip.Load(), c.load)
	}
}

// FR-079: on both sides of 0.25.
func TestABendTooLarge(t *testing.T) {
	t.Parallel()
	for f, want := range map[Newtons]bool{0.66: false, 0.67: true} { // 0.375 for each newton
		if s := (Strip{100e9, f, 5e-3, 1e-3, 0.2e-3}); s.Far() != want {
			t.Errorf("at %v N it is %v that it bends far, at %v", f, !want, s.Load())
		}
	}
}

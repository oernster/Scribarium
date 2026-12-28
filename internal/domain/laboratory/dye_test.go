package laboratory

import (
	"math"
	"testing"
)

// FR-098: one tenth gets through at an absorbance of 1; twice the depth squares the share.
func TestADye(t *testing.T) {
	t.Parallel()
	const cases = 1e-6 // the values have six digits at the least
	for name, c := range map[string]struct {
		dye                      Dye
		absorbs, through, halfAt float64
	}{
		"one tenth":     {Dye{10000, 1e-4, 1}, 1, 0.1, 0.30103},
		"one half":      {Dye{10000, 3.0103e-5, 1}, 0.30103, 0.5, 1},
		"twice as deep": {Dye{10000, 1e-4, 2}, 2, 0.01, 0.30103},
		"a film":        {Dye{80000, 0.01, 5e-4}, 0.4, 0.39810717, 0.000376287},
		"a thousandth":  {Dye{10000, 3e-4, 1}, 3, 0.001, 0.10034333},
	} {
		half, is := c.dye.Half()
		if !is {
			t.Errorf("%s holds no half back", name)
		}
		for what, v := range map[string][2]float64{
			"absorbance": {c.dye.Absorbance(), c.absorbs}, "share": {c.dye.Through(), c.through}, "rest": {c.dye.Held(), 1 - c.through}, "half": {float64(half), c.halfAt},
		} {
			if math.Abs(v[0]-v[1]) > cases*2*v[1] {
				t.Errorf("%s: the %s is %.9g, not %.9g", name, what, v[0], v[1])
			}
		}
	}
	clear := Dye{Strength: 10000, Depth: 1}
	if _, is := clear.Half(); is || clear.Through() != 1 || clear.Held() != 0 {
		t.Error("a solution with no dye in it holds light back")
	}
}

// FR-071: the first settings are those of the drawing and within the limits.
func TestTheFirstSettingsOfTheDye(t *testing.T) {
	t.Parallel()
	close(t, "what gets through", FirstColour.Dye().Through(), 0.1)
	if !FirstColour.Holds() || (ColourSet{}).Holds() {
		t.Error("the limits do not hold the first settings or hold an empty set")
	}
}

// FR-099: the seven papers as the table was printed.
func TestThePapersThatAged(t *testing.T) {
	t.Parallel()
	printed := [][4]int{{83, 51, 41, 62}, {63, 43, 45, 50}, {42, 24, 23, 27}, {42, 0, 16, 17}, {23, 8, 9, 8}, {98, 48, 55, 74}, {72, 50, 54, 52}}
	all := AgedPapers()
	if len(all) != len(printed) {
		t.Fatalf("%d papers", len(all))
	}
	for i, p := range all {
		if p.Kept != printed[i] {
			t.Errorf("paper %d kept %v, not %v", i+1, p.Kept, printed[i])
		}
	}
}

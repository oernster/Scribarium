package trace

import (
	"math"
	"reflect"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
)

const hundredth = 10 * time.Millisecond

// FR-100: the straight steps, the time the pen was down and what follows from them. The values were
// worked out apart from the app.
func TestWhatIsTold(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		of   Trace
		want Told
	}{
		"3, 4, 5":         {Trace{{{0, 0, 0, 5}, {hundredth, 3, 4, 9}, {2 * hundredth, 6, 8, 7}}}, Told{10, 2 * hundredth, 3, 9, 500, 100, true}},
		"a right angle":   {Trace{{{0, 0, 0, 0}, {hundredth / 2, 1, 0, 0}, {hundredth, 1, 1, 0}}}, Told{2, hundredth, 3, 0, 200, 200, true}},
		"at rest":         {Trace{{{0, 2, 2, 1}, {hundredth, 2, 2, 1}}}, Told{0, hundredth, 2, 1, 0, 100, true}},
		"one point":       {Trace{{{0, 1, 1, 1210}}}, Told{Points: 1, Greatest: 1210}},
		"at once":         {Trace{{{0, 0, 0, 3}, {0, 1, 0, 3}}}, Told{Millimetres: 1, Points: 2, Greatest: 3}},
		"with a lift":     {Trace{{{0, 0, 0, 1}, {hundredth, 1, 0, 1}}, {{time.Second, 50, 50, 1}, {time.Second + hundredth, 51, 50, 1}}}, Told{2, 2 * hundredth, 4, 1, 100, 100, true}},
		"nothing written": {},
	} {
		got := c.of.Told()
		for _, v := range [][2]*float64{{&got.Millimetres, &c.want.Millimetres}, {&got.Speed, &c.want.Speed}, {&got.Rate, &c.want.Rate}} {
			if math.Abs(*v[0]-*v[1]) < 1e-9*(1+*v[1]) {
				*v[0] = *v[1]
			}
		}
		if got != c.want {
			t.Errorf("%s: %+v, not %+v", name, got, c.want)
		}
	}
}

// FR-100: the chart leaves the lifts out.
func TestThePressure(t *testing.T) {
	t.Parallel()
	of := Trace{{{time.Second, 0, 0, 10}, {2 * time.Second, 1, 0, 20}}, {}, {{9 * time.Second, 5, 5, 30}, {12 * time.Second, 6, 5, 40}}}
	if got, want := of.Pressed(), ([][][2]float64{{{0, 10}, {1, 20}}, {{1, 30}, {4, 40}}}); !reflect.DeepEqual(got, want) {
		t.Errorf("%v, not %v", got, want)
	}
}

// FR-100: a place is told in millimetres of the panel, 229 of whose dots make an inch. FR-101: what is
// kept does not tell when it was written.
func TestWhereAndWhen(t *testing.T) {
	t.Parallel()
	a, b := At(surface.Reading{When: time.Hour, X: 0, Y: 0, Count: 7}), At(surface.Reading{When: time.Hour + time.Second, X: 1, Y: 1, Count: MostCount + 1})
	of := Trace{{a, b}}
	if got, want := of.Told().Millimetres, 2700/229.*25.4; math.Abs(got-want) > 1e-9 || b.Count != MostCount {
		t.Errorf("from corner to corner %v mm, not %v, with a count of %d", got, want, b.Count)
	}
	if got := of.FromNought(); got[0][0].When != 0 || got[0][1].When != time.Second || of[0][0].When != time.Hour {
		t.Errorf("%v of %v", got, of)
	}
}

func TestWhatCannotHaveBeenGiven(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		of   Trace
		want bool
	}{
		"none":           {nil, true},
		"the most":       {Trace{{{0, 1, 1, MostCount}, {0, 1, 1, 0}}}, true},
		"an empty one":   {Trace{{}}, false},
		"back in time":   {Trace{{{2, 1, 1, 1}, {1, 1, 1, 1}}}, false},
		"too firm":       {Trace{{{0, 1, 1, MostCount + 1}}}, false},
		"below none":     {Trace{{{0, 1, 1, -1}}}, false},
		"no place":       {Trace{{{0, math.NaN(), 1, 1}}}, false},
		"without an end": {Trace{{{0, 1, math.Inf(1), 1}}}, false},
	} {
		if c.of.Holds() != c.want {
			t.Errorf("%s: %v", name, !c.want)
		}
	}
}

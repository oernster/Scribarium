// Package trace is what a pen did while something was written, as the tablet's own marker gave it:
// where it was, when and how hard it pressed (FR-100).
package trace

import (
	"math"
	"slices"
	"time"

	"remarkablepro-common/domain/surface"
)

// MostCount is the highest the marker counts pressure to. How many newtons it stands for is not
// known.
const MostCount = surface.MostCount

// The panel in millimetres, from its dots and how many of them its maker gives to an inch.
const (
	inch, dots  = 25.4, 229
	short, long = 1620 * inch / dots, 2160 * inch / dots
)

// Point is one the marker gave: when, where in millimetres on the panel and its count of the
// pressure.
type Point struct {
	When  time.Duration
	X, Y  float64
	Count int
}

// At is what the marker read of one moment.
func At(r surface.Reading) Point {
	return Point{When: r.When, X: r.X * short, Y: r.Y * long, Count: min(r.Count, MostCount)}
}

// Stroke is from where the pen went down to where it was lifted.
type Stroke []Point

// Trace is what was written, a stroke after another.
type Trace []Stroke

// Told is what is said of one (FR-100). Speed and Rate stand only where Moves: one point has
// neither a length nor a time.
type Told struct {
	Millimetres float64       // along straight steps from point to point
	Down        time.Duration // with the pen down; the lifts are left out
	Points      int
	Greatest    int     // the highest count
	Speed       float64 // the mean, in millimetres a second
	Rate        float64 // points a second
	Moves       bool
}

// Told is that of the trace.
func (t Trace) Told() (of Told) {
	steps := 0
	for _, s := range t {
		of.Points += len(s)
		for i, p := range s {
			of.Greatest = max(of.Greatest, p.Count)
			if i > 0 {
				of.Millimetres += math.Hypot(p.X-s[i-1].X, p.Y-s[i-1].Y)
				of.Down += p.When - s[i-1].When
				steps++
			}
		}
	}
	if of.Down > 0 {
		seconds := of.Down.Seconds()
		of.Moves, of.Speed, of.Rate = true, of.Millimetres/seconds, float64(steps)/seconds
	}
	return of
}

// FromNought is the trace with its first point at no time: nothing in it then tells when it was
// written.
func (t Trace) FromNought() (out Trace) {
	for _, s := range t {
		s = slices.Clone(s)
		for i := range s {
			s[i].When -= t[0][0].When
		}
		out = append(out, s)
	}
	return out
}

// Pressed is the count against the seconds the pen was down, a line for each stroke. The lifts are
// left out, so a stroke starts where the one before it ended.
func (t Trace) Pressed() (out [][][2]float64) {
	var before time.Duration
	for _, s := range t {
		if len(s) == 0 {
			continue
		}
		var line [][2]float64
		for _, p := range s {
			line = append(line, [2]float64{(before + p.When - s[0].When).Seconds(), float64(p.Count)})
		}
		before += s[len(s)-1].When - s[0].When
		out = append(out, line)
	}
	return out
}

// Holds says that a trace could have been given: no stroke is empty, no time goes back, no count
// is past its limit and every place is a number.
func (t Trace) Holds() bool {
	for _, s := range t {
		if len(s) == 0 {
			return false
		}
		for i, p := range s {
			if p.Count < 0 || p.Count > MostCount || math.IsNaN(p.X+p.Y) || math.IsInf(p.X+p.Y, 0) || i > 0 && p.When < s[i-1].When {
				return false
			}
		}
	}
	return true
}

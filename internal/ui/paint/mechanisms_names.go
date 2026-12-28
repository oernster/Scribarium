package paint

import (
	"image"
	"math"
	"slices"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/ui/theme"
)

// spread are heights as near to those wanted as so far apart allows, which are in order.
func spread(wanted []float64, low, high, apart float64) []float64 {
	out := make([]float64, len(wanted))
	for i, y := range wanted {
		out[i] = max(y, low)
		if i > 0 {
			out[i] = max(y, out[i-1]+apart)
		}
	}
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = min(out[i], high)
		if i < len(out)-1 {
			out[i] = min(out[i], out[i+1]-apart)
		}
	}
	return out
}

// named is a name in its place beside a drawing: the place of its number is at. Its
// words go on from there, to the right for a sign of 1 and to the left for -1. From and to are the
// ends of its line; under is a word right under its arrow, which has none.
type named struct {
	application.PartName
	at       image.Point
	sign, px int
	wide     int
	from, to [2]float64
	under    bool
}

// Beside a number its words begin so far from the middle of it.
const wordsBeside = 36

// partsNamed finds places for the names of the parts of a stage down both sides of a plate.
func (s *sheet) partsNamed(of application.MechanismPage, at atlas.Placed, plate image.Rectangle) (out []named) {
	const side, inside, apart, short = 40, 30, 56, 14 // short is how far from an arrow its line ends
	for _, left := range []bool{true, false} {
		var some []named
		for _, n := range of.Names {
			if n.Left != left {
				continue
			}
			k := named{PartName: n, at: image.Pt(plate.Min.X+side, 0), sign: 1, px: atlas.AxisPx, to: at.To(n.To)}
			if !left {
				k.at.X, k.sign = plate.Max.X-side, -1
			}
			k.wide = s.WidthOf(n.Words, k.px, canvas.SansBold)
			// The word of an arrow that is where the words are stands under it.
			if n.Number == 0 {
				b := n.Round
				p, q := at.To(outlines.Point{b[0], b[1]}), at.To(outlines.Point{b[2], b[1]})
				near := min(k.sign*(int(p[0])-k.at.X), k.sign*(int(q[0])-k.at.X))
				if near < wordsBeside+k.wide+short+short {
					k.to[1], k.under = p[1]+inside, true
				}
			}
			some = append(some, k)
		}
		slices.SortStableFunc(some, func(p, q named) int { return int(p.to[1] - q.to[1]) })
		wanted := make([]float64, len(some))
		for i, k := range some {
			wanted[i] = k.to[1]
		}
		for i, y := range spread(wanted, float64(plate.Min.Y+inside), float64(plate.Max.Y-inside), apart) {
			k := &some[i]
			k.at.Y = int(y)
			if k.Number > 0 {
				s.clearOfItsWords(k, of.Works.Parts, at)
			} else {
				k.to[0] -= float64(k.sign * short)
			}
			const air = 8
			k.from = [2]float64{float64(k.at.X + k.sign*(wordsBeside+k.wide+air)), y}
			if k.reach() < wordsBeside+k.wide+air { // its place is over or under its words
				k.from[0] = k.to[0]
			}
		}
		out = append(out, some...)
	}
	return out
}

// reach is how far across a name's place is from its number.
func (k *named) reach() int { return k.sign * (int(k.to[0]) - k.at.X) }

// clearOfItsWords keeps the place a name points at from lying under its words: the words are
// smaller, then the place is moved along its part.
func (s *sheet) clearOfItsWords(k *named, parts []mechanisms.Part, at atlas.Placed) {
	const near, clear = 30, 16
	hidden := func() bool {
		return math.Abs(k.to[1]-float64(k.at.Y)) < near && k.reach() < wordsBeside+k.wide+clear
	}
	for hidden() && k.px > atlas.LeastPx {
		k.px--
		k.wide = s.WidthOf(k.Words, k.px, canvas.SansBold)
	}
	if !hidden() {
		return
	}
	beyond := [2]float64{float64(k.at.X + k.sign*(wordsBeside+k.wide+clear)), k.to[1]}
	for _, p := range slices.Backward(parts) {
		for _, shape := range p.Shapes {
			if ring := at.Ring(shape.Outline); holds(ring, k.to) {
				if holds(ring, beyond) {
					k.to = beyond
				}
				return
			}
		}
	}
}

// holds is whether a place lies in a ring.
func holds(ring [][2]float64, at [2]float64) bool {
	n, _ := slices.BinarySearch(atlas.Crossings([][][2]float64{ring}, at[1]), at[0])
	return n%2 == 1
}

// leads draws the line of a name.
func (s *sheet) leads(k named) {
	if !k.under {
		s.leader(k.from, k.to)
	}
}

// written writes a name with its number and marks its place; the word of an arrow has neither.
func (s *sheet) written(k named) {
	const drop, half, edge = 12, 19, 5
	a := canvas.Start
	if k.sign < 0 {
		a = canvas.End
	}
	near, far := k.at.X+k.sign*wordsBeside, k.at.X+k.sign*(wordsBeside+k.wide)
	s.Fill(image.Rect(min(near, far)-edge, k.at.Y-half, max(near, far)+edge, k.at.Y+half), theme.White)
	s.Say(k.Words, image.Pt(near, k.at.Y+drop), k.px, canvas.SansBold, theme.Black, a)
	if k.Number > 0 {
		s.dot(k.to)
		s.Numbered(k.at, k.Number)
	}
}

// leader draws the line from a name to its part, in a white edge so that it is seen on any
// ground.
func (s *sheet) leader(from, to [2]float64) {
	const edge, line = 10, 4
	s.Line(from[0], from[1], to[0], to[1], edge, theme.White)
	s.Line(from[0], from[1], to[0], to[1], line, theme.Black)
}

// dot marks the place a line ends at.
func (s *sheet) dot(at [2]float64) {
	const reach, ring = 8, 2
	s.Disc(at[0], at[1], reach, theme.White)
	s.Disc(at[0], at[1], reach-ring, theme.Black)
}

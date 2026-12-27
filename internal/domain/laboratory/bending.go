package laboratory

import "math"

// Strip is a flat one held at one end and pressed at the other (FR-078, FR-079).
type Strip struct {
	Stiffness           Pascals // Young's modulus
	Force               Newtons
	Length, Wide, Thick Metres
}

// second is the second moment of the strip's section: b t³ / 12.
func (s Strip) second() float64 {
	const twelve = 12
	return float64(s.Wide) * math.Pow(float64(s.Thick), 3) / twelve
}

// Moves is how far the pressed end goes: F L³ / (3 E I).
func (s Strip) Moves() Metres {
	const three = 3
	return Metres(float64(s.Force) * math.Pow(float64(s.Length), 3) / (three * float64(s.Stiffness) * s.second()))
}

// Stress is the greatest in the strip, at the held end: 6 F L / (b t²).
func (s Strip) Stress() Pascals {
	const six = 6
	return Pascals(six * float64(s.Force) * float64(s.Length) / (float64(s.Wide) * float64(s.Thick) * float64(s.Thick)))
}

// Load is the force measured against the strip: F L² / (E I).
func (s Strip) Load() float64 {
	return float64(s.Force) * float64(s.Length) * float64(s.Length) / (float64(s.Stiffness) * s.second())
}

// SlightBelow is the load above which the bend is no longer slight: there Moves is already
// 0.71 % too large.
const SlightBelow = 0.25

// Far says that the strip bends too far for Moves to be trusted (FR-079).
func (s Strip) Far() bool { return s.Load() > SlightBelow }

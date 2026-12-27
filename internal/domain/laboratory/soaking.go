package laboratory

import "math"

// Seconds is a time.
type Seconds float64

// Pore is one of a flat, dry sheet that has all the liquid it can take (FR-095, FR-096).
type Pore struct {
	Radius    Metres
	Tension   NewtonsPerMetre
	Angle     Degrees // at which the liquid meets the wall
	Viscosity PascalSeconds
}

// Draws says that the pore draws the liquid in, which it does not from 90 degrees on. That is
// asked of the angle, since the cosine of the nearest number to 90 degrees is above 0.
func (p Pore) Draws() bool { return p.Angle < Upright }

// Gone is how far the liquid is along the pore after a time: √(γ r t cos θ / (2μ)). It holds only
// for a pore that draws it in.
func (p Pore) Gone(after Seconds) Metres {
	return Metres(math.Sqrt(float64(p.Tension) * float64(p.Radius) * float64(after) * math.Cos(float64(p.Angle)*math.Pi/halfTurn) / (2 * float64(p.Viscosity))))
}

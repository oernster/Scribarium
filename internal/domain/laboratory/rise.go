// Package laboratory is the sums of the experiments, in SI units. Each is worked by the
// formula its page shows and held to values worked out apart from it (NFR-ACCURATE-002).
package laboratory

import "math"

// The units, each part of the name of its type (C-10).
type (
	Metres                float64
	Degrees               float64
	Newtons               float64
	Pascals               float64
	PascalSeconds         float64
	NewtonsPerMetre       float64
	KilogramsPerCubic     float64
	MetresPerSecond       float64
	MetresPerSecondSquare float64
	CubicMetresPerSecond  float64
)

// Upright is the angle at which a liquid neither climbs nor sinks.
const Upright Degrees = 90

// halfTurn is 180 degrees, which is π radians.
const halfTurn = 180

// Tube is a narrow one standing in a liquid (FR-073 to FR-075).
type Tube struct {
	Radius  Metres
	Tension NewtonsPerMetre
	Angle   Degrees           // at which the liquid meets the wall
	Heavier KilogramsPerCubic // the liquid's density less that of the air
	Gravity MetresPerSecondSquare
}

// Rise is how high the liquid stands in the tube, below 0 for how far down: 2γ cos θ / (ρgr).
// At 90 degrees it is exactly 0, which the cosine of the nearest number to it is not.
func (t Tube) Rise() Metres {
	if t.Angle == Upright {
		return 0
	}
	return Metres(2 * float64(t.Tension) * math.Cos(float64(t.Angle)*math.Pi/halfTurn) / (float64(t.Heavier) * float64(t.Gravity) * float64(t.Radius)))
}

// CapillaryLength is √(γ / (ρg)), about how large a drop is that keeps its shape.
func (t Tube) CapillaryLength() Metres {
	return Metres(math.Sqrt(float64(t.Tension) / (float64(t.Heavier) * float64(t.Gravity))))
}

// WideShare is the share of the capillary length above which a tube is not narrow.
const WideShare = 0.1

// Wide says that the tube is too wide for Rise to be trusted (FR-075).
func (t Tube) Wide() bool { return t.Radius > WideShare*t.CapillaryLength() }

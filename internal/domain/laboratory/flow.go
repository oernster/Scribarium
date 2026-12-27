package laboratory

import "math"

// Channel is a round one that a pressure drives a liquid through (FR-076, FR-077).
type Channel struct {
	Radius, Length Metres
	Pressure       Pascals // from one end to the other; below 0 the other way
	Viscosity      PascalSeconds
	Density        KilogramsPerCubic
}

// Flow is how much runs through: πr⁴Δp / (8μL). Below 0 it runs the other way.
func (c Channel) Flow() CubicMetresPerSecond {
	const eight = 8 // of the formula
	return CubicMetresPerSecond(math.Pi * math.Pow(float64(c.Radius), 4) * float64(c.Pressure) / (eight * float64(c.Viscosity) * float64(c.Length)))
}

// Speed is the mean speed across the channel.
func (c Channel) Speed() MetresPerSecond {
	return MetresPerSecond(float64(c.Flow()) / (math.Pi * float64(c.Radius) * float64(c.Radius)))
}

// Reynolds is the Reynolds number, ρ v 2r / μ, whichever way the liquid runs.
func (c Channel) Reynolds() float64 {
	return float64(c.Density) * math.Abs(float64(c.Speed())) * 2 * float64(c.Radius) / float64(c.Viscosity)
}

// SmoothBelow is the Reynolds number from which a flow need not be smooth.
const SmoothBelow = 2300

// Rough says that the flow may not be smooth, so that Flow is not to be trusted (FR-077).
func (c Channel) Rough() bool { return c.Reynolds() >= SmoothBelow }

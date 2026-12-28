package application

import (
	"math"

	"remarkablepro-common/application/atlas"

	"scribarium/internal/domain/laboratory"
)

// MeetCase is a way a liquid can meet the tube: Angle is the one drawn for it and Now says that it
// is the reader's.
type MeetCase struct {
	Head, Words string
	Angle       float64
	Now         bool
}

// CapillaryPage is the experiment of the narrow tube (FR-073 to FR-075).
type CapillaryPage struct {
	ExperimentPage
	Angle  float64 // the reader's, in degrees
	Way    int     // above 0 where the liquid stands higher than the level outside
	Height string  // how far from that level, without its sign
	Cases  []MeetCase
}

// neither is what a liquid is that meets the tube at 90 degrees (FR-074).
const neither = "neither drawn in nor pushed out"

// tooWide is said where the formula does not hold well (FR-075).
const tooWide = "The tube is too wide: the formula no longer holds well."

// TheCapillary is that page.
func (d *Desk) TheCapillary() CapillaryPage {
	set := d.page.Laboratory.Rise
	tube := set.Tube()
	high, long := tube.Rise(), tube.CapillaryLength()
	page := CapillaryPage{
		Angle: float64(tube.Angle), Height: inMillimetres(laboratory.Metres(math.Abs(float64(high)))),
		Cases: []MeetCase{
			{Head: "Under 90°", Words: "drawn in, so it stands higher", Angle: 60, Now: high > 0},
			{Head: "At 90°", Words: neither, Angle: 90, Now: high == 0},
			{Head: "Over 90°", Words: "pushed out, so it stands lower", Angle: 120, Now: high < 0},
		},
		ExperimentPage: ExperimentPage{
			Settings: d.settings(TubeKnob, GravityKnob),
			Grounds: Grounds{
				Formulas: [][]string{{"h = 2γ cos θ / (ρ g r)", "ℓ = √(γ / (ρ g))"}},
				Letters:  "h height, γ surface tension, θ contact angle, ρ density of the liquid less that of air, g gravity, r radius, ℓ capillary length",
				Granted:  "A round tube, a liquid at rest and one contact angle. The settings are those of water at 20 °C in a clean tube.",
			},
			Ideal: idealOf("tube"), Chart: riseChart(set), Others: CapillaryRise.Beside(),
		},
	}
	if set != laboratory.FirstRise {
		page.Grounds.Granted = "A round tube, a liquid at rest and one contact angle. The first settings are those of water at 20 °C in a clean tube."
	}
	row := resultRow("Height", "above the level outside", page.Height)
	switch {
	case high > 0:
		page.Way = 1
	case high < 0:
		page.Way, row = -1, resultRow("Depth", "below the level outside", page.Height)
	default:
		row.Note = neither
	}
	page.Rows = []atlas.Row{
		row, resultRow("Capillary length", "of this liquid", inMillimetres(long)),
		resultRow("The formula holds well", "up to a radius of", inMicrometres(laboratory.WideShare*long)),
	}
	if tube.Wide() {
		page.Warning = Warning{Words: tooWide, Now: true}
	}
	return page
}

// riseUnits are those of the chart, from the largest down.
var riseUnits = []unit{{"m", 1}, {"mm", perKilo}}

// riseChart is the height against the radius of the tube.
func riseChart(set laboratory.RiseSet) Chart {
	const (
		usual, usualSteps, wide, wideSteps = 500, 5, 1000, 5 // micrometres
		steps, times                       = 4, 5            // the scale up holds so many times the height in the first tube
	)
	tube := set.Tube()
	in := charted(float64(tube.Rise()), riseUnits[usually], riseUnits...)
	high := func(micrometres float64) float64 {
		of := tube
		of.Radius = laboratory.Metres(micrometres / perMillion)
		return float64(of.Rise()) * in.per
	}
	radius := float64(set.Radius)
	across, most := scaled(0, usual, usualSteps), float64(usual)
	if radius > usual {
		across, most = scaled(0, wide, wideSteps), wide
	}
	first := math.Abs(high(float64(laboratory.TubeMicrometres.First)))
	top := atlas.Reaching(max(times*first, math.Abs(high(radius))), steps)
	up := scaled(0, top, steps)
	if high(radius) < 0 {
		up = scaled(-top, 0, steps)
	}
	doubt := Doubt{From: float64(laboratory.WideShare*tube.CapillaryLength()) * perMillion, To: most, Words: tooWide}
	from := first * float64(laboratory.TubeMicrometres.First) / top // where the curve comes into the chart
	return Chart{
		Title: "Height in " + in.name + ", against radius in µm", Across: across.bare(), Up: up.bare(), Doubt: doubt, Curve: curved(from, most, doubt, high),
		Points: []ChartPoint{{At: [2]float64{radius, high(radius)}, Says: five(high(radius))}},
	}
}

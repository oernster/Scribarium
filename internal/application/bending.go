package application

import (
	"fmt"
	"math"

	"remarkablepro-common/application/atlas"

	"scribarium/internal/domain/laboratory"
)

// StripShape is what a drawing of the strip needs: how far its end moves and how thick it is as
// parts of its length, then its section in millimetres.
type StripShape struct{ Moves, Thin, Wide, Thick float64 }

// BendingPage is the experiment of the pressed strip (FR-078, FR-079).
type BendingPage struct {
	ExperimentPage
	Shape                                     StripShape
	Force, Moves, Stress, Length, Wide, Thick string
}

// tooHigh is by how much the answer is out where the bend stops being slight, held against the exact
// curve of such a strip.
const tooHigh = "more than 0.7% too high"

// moveUnits are those a movement is shown in, from the largest down.
var moveUnits = []unit{{"mm", 1e3}, {"µm", 1e6}, {"nm", 1e9}}

// movement is one in the unit that leaves it no smaller than 1.
func movement(v float64) string {
	for _, u := range moveUnits {
		if v*u.per >= 1 {
			return u.of(v)
		}
	}
	return moveUnits[usually].of(v)
}

// TheBending is that page.
func (d *Desk) TheBending() BendingPage {
	const load = "F L² / (E I)"
	set := d.page.Laboratory.Bending
	strip := set.Strip()
	moves := float64(strip.Moves())
	page := BendingPage{
		Shape: StripShape{Moves: moves / float64(strip.Length), Thin: float64(strip.Thick / strip.Length), Wide: float64(strip.Wide) * perKilo, Thick: float64(strip.Thick) * perKilo},
		Force: ForceKnob.with(set.Force), Moves: movement(moves), Stress: five(float64(strip.Stress())/perMillion) + " MPa",
		Length: StripKnob.with(set.Length), Wide: WideKnob.with(set.Wide), Thick: ThickKnob.with(set.Thick),
		ExperimentPage: ExperimentPage{
			Settings: d.settings(StripKnob, ForceKnob),
			Warning:  Warning{Words: fmt.Sprintf("Over %s the answer is %s.", five(laboratory.SlightBelow), tooHigh), Now: strip.Far()},
			Grounds: Grounds{
				Formulas: [][]string{{"I = b t³ / 12", "d = F L³ / (3 E I)"}, {"stress = 6 F L / (b t²)"}},
				Letters:  "d how far the end moves, F force, L free length, b width, t thickness, E stiffness",
				Granted:  "A flat strip, the same all along, held fast at one end. A small bend.",
			},
			Ideal: idealOf("strip"), Chart: bendingChart(set), Others: StripBending.Beside(),
		},
	}
	if page.Warning.Now {
		page.Warning.Words = fmt.Sprintf("Over %s: this answer is %s.", five(laboratory.SlightBelow), tooHigh)
	}
	page.Rows = []atlas.Row{
		resultRow("The end moves", "", page.Moves), resultRow("Stress at the root", "", page.Stress),
		resultRow(load, "small up to "+five(laboratory.SlightBelow), five(strip.Load())),
	}
	return page
}

// bendingChart is how far the end moves by the thickness of the strip.
func bendingChart(set laboratory.BendingSet) Chart {
	const across, steps, twice, cube = 6, 5, 2, 1. / 3
	dial := laboratory.ThickHundredths
	strip := set.Strip()
	far := func(millimetres float64) float64 {
		of := strip
		of.Thick = laboratory.Metres(millimetres / perKilo)
		return float64(of.Moves())
	}
	most, thick := ThickKnob.in(dial.Most), ThickKnob.in(set.Thick)
	in := fitted(far(ThickKnob.in(dial.Least)), usually, moveUnits...)
	up := func(millimetres float64) float64 { return far(millimetres) * in.per }
	doubt := Doubt{Words: "Here the answer is " + tooHigh + ".", To: min(most, thick*math.Pow(strip.Load()/laboratory.SlightBelow, cube))}
	if doubt.To <= ThickKnob.in(dial.Least) { // no strip of the dial's is so thin
		doubt.To = 0
	}
	chart := Chart{
		Title: "Movement in " + in.name + ", by thickness in mm", Across: scaled(0, most, across), Up: scaled(0, atlas.Reaching(up(ThickKnob.in(dial.Least)), steps), steps).bare(),
		Doubt: doubt, Curve: curved(ThickKnob.in(dial.Least), most, doubt, up), Points: []ChartPoint{{At: [2]float64{thick, up(thick)}, Says: movement(far(thick))}},
	}
	if double := twice * thick; twice*set.Thick <= dial.Most {
		chart.Points = append(chart.Points, ChartPoint{At: [2]float64{double, up(double)}, Name: []string{"Twice as thick:"}, Says: movement(far(double))})
	}
	return chart
}

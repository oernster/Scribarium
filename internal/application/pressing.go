package application

import (
	"math"

	"remarkablepro-common/application/atlas"

	"scribarium/internal/domain/laboratory"
)

// PressingPage is the experiment of the point that presses on paper (FR-097).
type PressingPage struct {
	ExperimentPage
	Force, Wide, Drag string
	Presses, Drags    bool // whether there is any of either to draw
}

// trueContact is said beside the drawing of where the two meet.
const trueContact = "They touch only where the paper stands highest. The true contact is smaller and not known."

// TrueContact is what is said beside it.
func (PressingPage) TrueContact() string { return trueContact }

// ThePressing is that page.
func (d *Desk) ThePressing() PressingPage {
	const square = perKilo * perKilo // square millimetres in a square metre
	set := d.page.Laboratory.Pressing
	point := set.Point()
	page := PressingPage{
		Force: PushKnob.with(set.Force), Wide: PointKnob.with(set.Wide), Drag: five(float64(point.Drag())) + " N",
		Presses: point.Force > 0, Drags: point.Drag() > 0,
		ExperimentPage: ExperimentPage{
			Settings: d.settings(PushKnob, FrictionKnob),
			Grounds: Grounds{
				Formulas: [][]string{{"A = π d² / 4", "p = F / A"}, {"drag = f F"}},
				Letters:  "A area, d width, p pressure, F force, f friction number",
				Granted:  "A round, flat, dry point that presses evenly. That drag follows the force alone is a rule of thumb. No measured friction number for a named pen on a named paper is held here.",
			},
			Ideal: idealOf("point"), Chart: pressingChart(set), Others: PressureDrag.Beside(),
		},
	}
	page.Rows = append(page.Rows,
		resultRow("Pressure", "even over the point", five(float64(point.Pressure())/perMillion)+" MPa"),
		resultRow("Drag", "the same at any width", page.Drag),
		resultRow("Area of the point", "", five(float64(point.Area())*square)+" mm²"),
	)
	return page
}

// pressingChart is the pressure by the width of the point.
func pressingChart(set laboratory.PressingSet) Chart {
	const across, up, twice, times = 4, 3, 2, 2.5 // the steps of the scales; the scale up holds so many times the reader's
	dial, point := laboratory.PointHundredths, set.Point()
	press := func(millimetres float64) float64 {
		of := point
		of.Wide = laboratory.Metres(millimetres / perKilo)
		return float64(of.Pressure()) / perMillion
	}
	most, wide := PointKnob.in(dial.Most), PointKnob.in(set.Wide)
	top := float64(up) // one for each step where nothing presses
	if point.Force > 0 {
		top = atlas.Reaching(times*press(wide), up)
	}
	chart := Chart{
		Title: "Pressure in MPa, against width in mm", Across: scaled(0, most, across), Up: scaled(0, top, up).bare(),
		// it comes into the chart where it is as high as that is
		Curve:  curved(max(PointKnob.in(dial.Least)/twice, wide*math.Sqrt(press(wide)/top)), most, Doubt{}, press),
		Points: []ChartPoint{{At: [2]float64{wide, press(wide)}, Says: five(press(wide))}},
	}
	if double := twice * wide; twice*set.Wide <= dial.Most && point.Force > 0 {
		chart.Points = append(chart.Points, ChartPoint{At: [2]float64{double, press(double)}, Name: []string{"Twice as wide,", "a quarter:"}, Says: five(press(double))})
	}
	return chart
}

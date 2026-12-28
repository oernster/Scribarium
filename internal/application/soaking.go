package application

import (
	"remarkablepro-common/application/atlas"

	"scribarium/internal/domain/laboratory"
)

// SoakingPage is the experiment of ink that soaks along paper (FR-095, FR-096).
type SoakingPage struct {
	ExperimentPage
	Marks []string // the times of the marks along the pore, each as far on as the last
	Says  string   // what the drawing shows
	Angle float64  // of the drop where nothing is drawn in, in degrees
	Told  string   // the same as it is written
}

// notDrawnIn is the answer from a contact angle of 90 degrees on.
var notDrawnIn = Refusal{
	Head: "Not drawn in",
	Says: []string{
		"At a contact angle of 90° or more a pore does not draw the liquid in, so there is no distance to chart.",
		"Common copy paper meets water at about 100°, so its pores draw no water in by themselves.",
	},
}

// TheSoaking is that page.
func (d *Desk) TheSoaking() SoakingPage {
	set := d.page.Laboratory.Soaking
	pore := set.Pore()
	page := SoakingPage{
		Angle: float64(pore.Angle), Told: SoakAngleKnob.with(set.Angle),
		ExperimentPage: ExperimentPage{
			Settings: d.settings(PoreKnob, SoakThickKnob),
			Grounds: Grounds{
				Formulas: [][]string{{"x = √(γ r t cos θ / (2 μ))"}},
				Letters:  "x how far it has gone, γ surface tension, r pore radius, t time, θ contact angle, μ viscosity",
				Granted:  "A flat, dry sheet, pores all of one radius and more liquid than it can take. Real paper swells and dries and its pores differ. A maker's pore size is often its width, twice the radius.",
			},
			Ideal: idealOf("pore"), Others: InkSoaking.Beside(),
		},
	}
	if !pore.Draws() {
		page.Says, page.Refusal = "The drop stands on the sheet.", notDrawnIn
		return page
	}
	page.Marks = []string{"1 s", "4 s", "9 s"}
	page.Says = "Each step along the pore is as long as the last but takes longer: twice as far needs four times the time."
	for _, t := range []struct {
		name string
		at   laboratory.Seconds
	}{{"1 second", 1}, {"4 seconds", 4}, {"1 minute", 60}} {
		page.Rows = append(page.Rows, resultRow("After "+t.name, "", inMillimetres(pore.Gone(t.at))))
	}
	page.Chart = soakingChart(pore)
	return page
}

// soakingChart is how far the liquid has gone against the time.
func soakingChart(pore laboratory.Pore) Chart {
	const most, across, up, one, four = 10, 5, 4, 1, 4 // seconds, the steps of the scales and the times of the points
	gone := func(t float64) float64 { return float64(pore.Gone(laboratory.Seconds(t))) * perKilo }
	chart := Chart{
		Title: "Distance in mm, against time in s", Across: scaled(0, most, across), Up: scaled(0, atlas.Reaching(gone(most), up), up).bare(),
		Curve: curved(0, most, Doubt{}, gone),
	}
	for _, t := range []float64{one, four} {
		chart.Points = append(chart.Points, ChartPoint{At: [2]float64{t, gone(t)}, Says: five(gone(t))})
	}
	return chart
}

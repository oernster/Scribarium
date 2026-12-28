package application

import (
	"fmt"
	"math"

	"remarkablepro-common/application/atlas"

	"scribarium/internal/domain/laboratory"
)

// ChannelEnd is a channel seen from its end: its radius with what flows through it, whose unit
// stands apart. Share is what part of the reader's flow that is, in words and in short.
type ChannelEnd struct {
	Radius, Flow, Unit string
	Share, Short       string
}

// FlowPage is the experiment of the narrow channel (FR-076, FR-077).
type FlowPage struct {
	ExperimentPage
	Way                      int // above 0 to the right, 0 for no flow
	Radius, Length, Pressure string
	Ends                     [2]ChannelEnd // the reader's and one of half its radius
}

// The units a flow and a speed are shown in, from the largest down.
var (
	flowUnits  = []unit{{"mL/s", 1e6}, {"µL/s", 1e9}, {"nL/s", 1e12}, {"pL/s", 1e15}, {"fL/s", 1e18}}
	speedUnits = []unit{{"m/s", 1}, {"mm/s", 1e3}, {"µm/s", 1e6}, {"nm/s", 1e9}}
)

// notSmooth is said where the formula does not hold (FR-077).
const notSmooth = "The flow is not smooth: the formula no longer holds."

// usually is the place of the usual one among those.
const usually = 1

// TheFlow is that page.
func (d *Desk) TheFlow() FlowPage {
	const half = 2
	set := d.page.Laboratory.Flow
	channel := set.Channel()
	flow, speed := float64(channel.Flow()), float64(channel.Speed())
	in := fitted(flow, usually, flowUnits...)
	narrow := channel
	narrow.Radius /= half
	page := FlowPage{
		Radius: ChannelKnob.with(set.Radius), Length: LengthKnob.with(set.Length), Pressure: PressureKnob.with(set.Pressure),
		Ends: [2]ChannelEnd{
			{Radius: inMicrometres(channel.Radius), Flow: five(flow * in.per), Unit: in.name},
			{Radius: inMicrometres(narrow.Radius), Flow: five(float64(narrow.Flow()) * in.per), Unit: in.name, Share: "a sixteenth", Short: "1/16"},
		},
		ExperimentPage: ExperimentPage{
			Settings: d.settings(ChannelKnob, ViscosityKnob),
			Warning:  Warning{Words: fmt.Sprintf("At a Reynolds number of %d or more the formula no longer holds.", laboratory.SmoothBelow), Now: channel.Rough()},
			Grounds: Grounds{
				Formulas: [][]string{{"Q = π r⁴ Δp / (8 μ L)", "v = Q / (π r²)"}, {"Re = ρ v 2r / μ"}},
				Letters:  "Q flow, r radius, Δp pressure, μ viscosity, L length, v mean speed, Re Reynolds number, ρ density",
				Granted:  fmt.Sprintf("Smooth flow in a long, round channel and one fixed viscosity. The density is %s kg/m³. A pressure below 0 gives the same flow the other way.", five(float64(laboratory.ChannelDensity))),
			},
			Ideal: idealOf("channel"), Chart: flowChart(set, in), Others: ChannelFlow.Beside(),
		},
	}
	note := ""
	switch {
	case flow > 0:
		page.Way = 1
	case flow < 0:
		page.Way, note = -1, "the other way"
	}
	if page.Warning.Now {
		page.Warning.Words = notSmooth
	}
	page.Rows = []atlas.Row{
		resultRow("Flow", note, in.of(flow)), resultRow("Mean speed", note, fitted(speed, usually, speedUnits...).of(speed)),
		resultRow("Reynolds number", fmt.Sprintf("smooth below %d", laboratory.SmoothBelow), five(channel.Reynolds())),
	}
	return page
}

// flowChart is the flow against the radius, up to twice the reader's.
func flowChart(set laboratory.FlowSet, in unit) Chart {
	const twice, steps, cube = 2, 4, 1. / 3
	channel, radius := set.Channel(), float64(set.Radius)
	widest := channel
	widest.Radius *= twice
	in = charted(float64(widest.Flow()), in, flowUnits...)
	through := func(micrometres float64) float64 {
		of := channel
		of.Radius = laboratory.Metres(micrometres / perMillion)
		return float64(of.Flow()) * in.per
	}
	most := twice * radius
	top := atlas.Reaching(math.Abs(through(most)), steps)
	up := scaled(0, top, steps)
	if set.Pressure < 0 {
		up = scaled(-top, 0, steps)
	}
	doubt := Doubt{Words: notSmooth}
	if re := channel.Reynolds(); re > 0 { // it grows as the third power of the radius
		if from := radius * math.Pow(laboratory.SmoothBelow/re, cube); from < most {
			doubt.From, doubt.To = from, most
		}
	}
	chart := Chart{Title: "Flow in " + in.name + ", against radius in µm", Across: scaled(0, most, steps).bare(), Up: up.bare(), Doubt: doubt, Curve: curved(0, most, doubt, through)}
	for _, r := range []float64{radius, radius / twice, most} {
		chart.Points = append(chart.Points, ChartPoint{At: [2]float64{r, through(r)}, Says: five(through(r))})
	}
	return chart
}

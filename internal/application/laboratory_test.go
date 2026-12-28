package application_test

import (
	"strings"
	"testing"
	"unicode"

	. "scribarium/internal/application"
	"scribarium/internal/domain/laboratory"
)

// The knobs of each experiment, the first and the last.
var labKnobs = map[LaboratoryView][2]Knob{CapillaryRise: {TubeKnob, GravityKnob}, ChannelFlow: {ChannelKnob, ViscosityKnob}, StripBending: {StripKnob, ForceKnob}, InkSoaking: {PoreKnob, SoakThickKnob}, PressureDrag: {PushKnob, FrictionKnob}, DepthOfColour: {StrengthKnob, DepthKnob}}

// labTaps is more than any setting has steps to its limit.
const labTaps = 100

// tap moves a knob n times, down where n is below 0.
func (d desk) tap(k Knob, n int) {
	way := 1
	if n < 0 {
		way, n = -1, -n
	}
	for range n {
		d.Change(k, way)
	}
}

// experiment is the common part of the page showing.
func (d desk) experiment() ExperimentPage {
	switch d.Page().Laboratory.View {
	case CapillaryRise:
		return d.TheCapillary().ExperimentPage
	case ChannelFlow:
		return d.TheFlow().ExperimentPage
	case InkSoaking:
		return d.TheSoaking().ExperimentPage
	case PressureDrag:
		return d.ThePressing().ExperimentPage
	case DepthOfColour:
		return d.TheColour().ExperimentPage
	case AgedPaper:
		return ExperimentPage{Others: d.TheAged().Others}
	case PenTrace:
		return ExperimentPage{Others: d.TheTrace().Others}
	}
	return d.TheBending().ExperimentPage
}

// labSet gives the desk settings, as a bookmark does.
func labSet(at LaboratoryAt) desk {
	d := opened(Page{Subject: Laboratory, Laboratory: at})
	d.Return(0)
	return d
}

// result is a row of the page showing: its name, what stands beside it and its value.
func (d desk) result(i int) string {
	r := d.experiment().Rows[i]
	return strings.Join(strings.Fields(r.Label+" "+r.Note+" "+r.Value), " ")
}

// FR-070, FR-003: the eight experiments, each with a line; each page names its sources and leads to
// the one before it and the one after it, the last beside the first.
func TestTheExperiments(t *testing.T) {
	t.Parallel()
	d := opened()
	cards := d.TheLaboratory().Cards
	same(t, "how many", len(cards), 8)
	for i, name := range []string{"Capillary rise: How high does a liquid climb in a narrow tube?", "Ink soaking: How far does a liquid soak along paper?", "Flow: How much liquid does a narrow channel let through?", "Bending: How far does a pressed strip bend?", "Pressure and drag: How hard does a point press on the paper?",
		"Depth of colour: How much light gets through a dye?", "Aged paper: What does ink do to paper as it ages?", "Trace of a pen: How long, how fast and how hard did you write?"} {
		same(t, "a card", cards[i].Name+": "+cards[i].Asks, name)
		d.SeeExperiment(cards[i].View)
		kind, credit := "Worked out", "Formula: Wikipedia"
		switch cards[i].View {
		case AgedPaper:
			kind, credit = "Measured", "Republished courtesy of the National Institute of Standards and Technology."
		case PenTrace:
			kind, credit = "Measured here", "Measured on this tablet by its own marker."
		}
		same(t, "its kind", d.Head().Kind, kind)
		same(t, "its credit", strings.HasPrefix(d.Head().Credit, credit), true)
		of := d.experiment()
		same(t, "how many beside it", len(of.Others), 2)
		same(t, "the one before", of.Others[0], cards[(i+len(cards)-1)%len(cards)].View)
		same(t, "the one after", of.Others[1], cards[(i+1)%len(cards)].View)
		same(t, "what it takes for granted", kind != "Worked out" || of.Grounds.Granted != "" && of.Grounds.Letters != "" && len(of.Grounds.Formulas) > 0, true)
		d.First()
		same(t, "back on the list", d.Page().Laboratory.View, AllExperiments)
	}
}

// FR-080: every experiment says what it does not tell.
func TestWhatAnExperimentDoesNotTell(t *testing.T) {
	t.Parallel()
	d := opened()
	for v, thing := range map[LaboratoryView]string{CapillaryRise: "tube", ChannelFlow: "channel", StripBending: "strip", InkSoaking: "pore", PressureDrag: "point"} {
		d.SeeExperiment(v)
		same(t, v.Name(), d.experiment().Ideal, "Of an ideal "+thing+". It tells neither how much a pen writes nor how wide its line is nor what force is safe for a nib.")
	}
}

// FR-071, FR-072: every setting has its unit and its limits; a step past a limit leaves it there
// and says which it is; each way passes the value of the first start, to which Reset leads back.
func TestTheSettings(t *testing.T) {
	t.Parallel()
	limits := []string{
		"Tube radius 100 µm 5 to 1000", "Surface tension 72.74 mN/m 20 to 76", "Contact angle 0° the least: 0", "Density 998.2 kg/m³ 700 to 1300", "Gravity 9.80665 m/s² 1.62 to 24.79",
		"Channel radius 50 µm 10 to 200", "Length 10 mm 1 to 100", "Pressure 1000 Pa −5000 to 5000", "Viscosity 2 mPa·s 0.5 to 1000",
		"Free length 5 mm 2 to 15", "Width 1 mm 0.5 to 4", "Thickness 0.2 mm 0.1 to 0.6", "Stiffness 100 GPa 50 to 250", "Force on the end 0.05 N 0 to 1",
		"Pore radius 1 µm 0.1 to 20", "Surface tension 72.74 mN/m 20 to 76", "Contact angle 0° the least: 0", "Viscosity 1 mPa·s 0.5 to 100",
		"Force 1 N 0 to 5", "Width of the point 0.5 mm 0.1 to 2", "Friction number 0.2 0 to 1.5",
		"Strength of the dye 10,000 0 to 100,000 L/(mol cm)", "Concentration 0.0001 mol/L 0 to 0.01", "Depth 1 cm 0.0001 to 10",
	}
	d := opened()
	first := d.Page().Laboratory
	for v, knobs := range labKnobs {
		d.SeeExperiment(v)
		first.View = v
		for i, s := range d.experiment().Settings {
			k := knobs[0] + Knob(i)
			same(t, "its knob", s.Knob, k)
			same(t, "a setting", s.Label+" "+s.Value+" "+s.Under, limits[k])
			d.tap(k, -labTaps)
			at := d.experiment().Settings[i]
			same(t, "no less than "+at.Value, !at.Less && at.More && strings.HasPrefix(at.Under, "the least: "), true)
			seen := false
			for range labTaps {
				d.Change(k, 1)
				seen = seen || d.experiment().Settings[i].Value == s.Value
			}
			same(t, "the first value on the way up", seen || !s.Less, true)
			at = d.experiment().Settings[i]
			same(t, "no more than "+at.Value, at.Less && !at.More && strings.HasPrefix(at.Under, "the most: "), true)
			seen = false
			for range labTaps {
				d.Change(k, -1)
				seen = seen || d.Page().Laboratory == first
			}
			same(t, "the first value on the way down", seen, true)
			d.ResetExperiment()
			same(t, "after Reset", d.Page().Laboratory, first)
		}
	}
}

// FR-071, FR-009: Reset leaves the other experiments as they are.
func TestResetIsOfOneExperiment(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(CapillaryRise)
	d.tap(TubeKnob, -5)
	d.SeeExperiment(ChannelFlow)
	d.tap(LengthKnob, 1)
	d.ResetExperiment()
	same(t, "the flow", d.Page().Laboratory.Flow, laboratory.FirstFlow)
	same(t, "the tube", d.TheCapillary().Settings[0].Value, "50 µm")
}

// FR-006: kept experiments are told apart by the settings that were changed.
func TestWhatAKeptExperimentIsCalled(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(ChannelFlow)
	d.Keep()
	d.tap(ChannelKnob, -1)
	d.tap(PressureKnob, -labTaps)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "one that was changed", rows[0].Name, "Flow: 45 µm, −5000 Pa")
	same(t, "one that was not", rows[1].Name, "Flow, as it starts")
	d.SeeExperiment(DepthOfColour)
	d.tap(StrengthKnob, 1)
	d.Keep()
	d.SeeExperiment(AgedPaper)
	d.Keep()
	rows, _ = d.Bookmarks()
	same(t, "one with nothing to set", rows[0].Name, "Aged paper")
	same(t, "a dye", rows[1].Name, "Depth of colour: 20,000 L/(mol cm)")
}

// labDigits are how many a figure has, without the noughts before the first and its power of ten.
func labDigits(s string) (n int) {
	s, _, _ = strings.Cut(s, "×")
	for _, r := range strings.TrimLeft(s, "−0.") {
		if unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

// NFR-DIGITS-001: no result has more than five digits, in the rows and at the points of the chart,
// with every setting at either limit or as it starts.
func TestFiveDigitsAtMost(t *testing.T) {
	t.Parallel()
	const most, ways, slack = 5, 3, 1e-6
	d := opened()
	for v, knobs := range labKnobs {
		d.SeeExperiment(v)
		all := 1
		for range knobs[1] - knobs[0] + 1 {
			all *= ways
		}
		for i := range all {
			d.ResetExperiment()
			for k, left := knobs[0], i; k <= knobs[1]; k, left = k+1, left/ways {
				d.tap(k, []int{0, -labTaps, labTaps}[left%ways])
			}
			of := d.experiment()
			var said []string
			for _, r := range of.Rows {
				said = append(said, r.Value)
			}
			for _, p := range of.Chart.Points {
				said = append(said, p.Says)
			}
			for _, s := range said {
				if labDigits(s) > most || strings.Contains(s, ",") || strings.Contains(s, "NaN") || strings.Contains(s, "Inf") {
					t.Errorf("%s of %v", s, d.Page().Laboratory)
				}
			}
			for _, part := range of.Chart.Curve {
				for _, p := range part.Points {
					if p[0] < of.Chart.Across.From || p[0] > of.Chart.Across.To {
						t.Errorf("a curve leaves its scale at %v", p)
					}
				}
			}
			for _, p := range of.Chart.Points {
				if p.At[1] < of.Chart.Up.From*(1+slack) || p.At[1] > of.Chart.Up.To*(1+slack) || p.At[0] > of.Chart.Across.To {
					t.Errorf("%s leaves the chart with %v", p.Says, d.Page().Laboratory)
				}
			}
		}
	}
}

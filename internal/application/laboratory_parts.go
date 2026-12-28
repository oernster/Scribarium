package application

import (
	"math"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"scribarium/internal/domain/laboratory"
)

// ExperimentPage is what the page of every experiment has (FR-071).
type ExperimentPage struct {
	Settings []Setting
	Rows     []atlas.Row
	Warning  Warning
	Grounds  Grounds
	Ideal    string // what it does not tell (FR-080)
	Chart    Chart
	Refusal  Refusal // in the place of the rows and the chart where the formula has no answer
	Others   []LaboratoryView
}

// Refusal says why there is no answer; one with no head is none.
type Refusal struct {
	Head string
	Says []string
}

// Is says that there is one.
func (r Refusal) Is() bool { return r.Head != "" }

// Warning is where a formula stops holding: Now says that the settings are past that. One with
// no words is not said.
type Warning struct {
	Words string
	Now   bool
}

// Grounds are what a result stands on: its formulas, those that may share a line together, what
// each letter in them is and what is taken for granted.
type Grounds struct {
	Formulas         [][]string
	Letters, Granted string
}

// Chart is a curve over two scales with some points on it, the reader's own the first. Doubt is
// where the formula does not hold.
type Chart struct {
	Title      string
	Short      string // the title where there is little room; none where it always has enough
	Across, Up Scale
	Curve      []Stretch
	Doubt      Doubt
	Points     []ChartPoint
}

// Stretch is a part of a curve in the units of the scales, all of it within them.
type Stretch struct {
	Points   [][2]float64
	Doubtful bool
}

// Doubt is a part of the scale across; it is nowhere where To is not above From.
type Doubt struct {
	From, To float64
	Words    string
}

// ChartPoint is one on the curve. The lines of Name are said over what it says; none for none.
type ChartPoint struct {
	At   [2]float64
	Name []string
	Says string
}

// Scale runs From one value to another with a mark at each step.
type Scale struct {
	From, To float64
	Marks    []Mark
}

// Mark is a place on a scale with what is written there.
type Mark struct {
	At    float64
	Label string
}

// scaled is a scale of so many equal steps.
func scaled(from, to float64, steps int) Scale {
	s := Scale{From: from, To: to}
	for i := range steps + 1 {
		at := from + (to-from)*float64(i)/float64(steps)
		s.Marks = append(s.Marks, Mark{At: at, Label: figures.Plain(at, mostDigits).String()})
	}
	return s
}

// bare is a scale without the commas between its thousands, as results are written.
func (s Scale) bare() Scale {
	for i := range s.Marks {
		s.Marks[i].Label = strings.ReplaceAll(s.Marks[i].Label, ",", "")
	}
	return s
}

// reaching is the end of a scale of so many round steps that a value stands on; 1 where there is
// nothing to reach.
func reaching(most float64, steps int) float64 {
	const ten, slack = 10, 1e-9
	n := float64(steps)
	if most <= 0 {
		return 1
	}
	power := math.Pow(ten, math.Floor(math.Log10(most/n)))
	for _, by := range []float64{1, 2, 2.5, 5} {
		if by*power*n >= most*(1-slack) {
			return by * power * n
		}
	}
	return ten * power * n
}

// curved are the stretches of a curve between two values across, with where it is in doubt apart
// from the rest. The points lie nearer to each other at the low end, where the curves are steep.
func curved(from, to float64, doubt Doubt, up func(float64) float64) (out []Stretch) {
	const points = 80
	part := func(a, b float64, doubtful bool) {
		if a = max(a, from); a >= b {
			return
		}
		s := Stretch{Doubtful: doubtful}
		for i := range points + 1 {
			k := float64(i) / points
			x := a + (b-a)*k*k
			s.Points = append(s.Points, [2]float64{x, up(x)})
		}
		out = append(out, s)
	}
	if doubt.To <= doubt.From {
		part(from, to, false)
		return out
	}
	part(from, min(doubt.From, to), false)
	part(doubt.From, min(doubt.To, to), true)
	part(doubt.To, to, false)
	return out
}

// mostDigits is the most a result shows (NFR-DIGITS-001).
const mostDigits = 5

// five is a result in at most five digits, a half rounded up once from all of them, with no comma
// in it. One that is very small or large is written with a power of ten.
func five(v float64) string { return digits(v, mostDigits) }

// digits is the same in at most so many.
func digits(v float64, many int) string {
	const all, least, most = 12, -4, 6 // the digits a sum is sure of; the powers written plainly
	d := figures.Near(v, all).Round(many)
	plain := func(d figures.Decimal) string {
		return strings.ReplaceAll(figures.Plain(d.Float(), mostDigits).String(), ",", "")
	}
	if p := d.Power(); v != 0 && (p < least || p > most) {
		return plain(d.Shift(-p)) + " × 10" + figures.Raise(plain(figures.Decimal{Digits: int64(p)}))
	}
	return plain(d)
}

// spaced is a unit as it stands after a figure: a degree's sign has no space before it, nor has a
// number of nothing.
func spaced(unit string) string {
	if unit == "°" || unit == "" {
		return unit
	}
	return " " + unit
}

func inDegrees(n int) string { return AngleKnob.with(n) }

func inMillimetres(m laboratory.Metres) string { return five(float64(m)*perKilo) + " mm" }

func inMicrometres(m laboratory.Metres) string { return five(float64(m)*perMillion) + " µm" }

const (
	perKilo    = 1e3
	perMillion = 1e6
)

// unit is one a result may be shown in: how many make one of the SI unit.
type unit struct {
	name string
	per  float64
}

func (u unit) of(v float64) string { return five(v*u.per) + " " + u.name }

// fitted is the unit, among some from the largest down, to show a value in: the usual one from a
// hundredth of it to a thousand, else a smaller or a larger one.
func fitted(v float64, usual int, units ...unit) unit {
	const least, most = 0.01, 1000
	v = math.Abs(v)
	if v == 0 {
		return units[usual]
	}
	for at := usual; ; {
		switch n := v * units[at].per; {
		case n >= most && at > 0:
			at--
		case n < least && at < len(units)-1:
			at++
		default:
			return units[at]
		}
	}
}

// mostPlain is where the figures of a chart grow too long for its scale.
const mostPlain = 10000

// charted is the unit of a chart that reaches so far: that of the results, else a larger one.
func charted(reach float64, in unit, units ...unit) unit {
	if math.Abs(reach)*in.per < mostPlain {
		return in
	}
	return fitted(reach, usually, units...)
}

// resultRow is a figure of an experiment.
func resultRow(label, note, value string) atlas.Row {
	return atlas.Row{Label: label, Note: note, Value: value, Short: value}
}

// idealOf is what the page of an ideal thing does not tell (FR-080).
func idealOf(thing string) string {
	return "Of an ideal " + thing + ". It tells neither how much a pen writes nor how wide its line is nor what force is safe for a nib."
}

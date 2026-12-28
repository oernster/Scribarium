package application

import (
	"cmp"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"scribarium/internal/domain/laboratory"
)

// Knob is one of the settings that arrows change.
type Knob int

// The knobs, those of an experiment after each other in the order they stand on its page.
const (
	TubeKnob Knob = iota
	TensionKnob
	AngleKnob
	DensityKnob
	GravityKnob

	ChannelKnob
	LengthKnob
	PressureKnob
	ViscosityKnob

	StripKnob
	WideKnob
	ThickKnob
	StiffnessKnob
	ForceKnob

	PoreKnob
	SoakTensionKnob
	SoakAngleKnob
	SoakThickKnob

	PushKnob
	PointKnob
	FrictionKnob

	StrengthKnob
	ThickOfDyeKnob
	DepthKnob
	Knobs // how many there are
)

// rung is how far a tap goes until a setting is as large as To.
type rung struct{ to, by int }

// ladder is how far a tap goes, finer for the small, so that either limit is a few taps away.
type ladder []rung

// after is the setting one tap on from v, down where way is below 0: always a whole number of
// steps from 0, whatever v was.
func (l ladder) after(v, way int) int {
	if v < 0 || v == 0 && way < 0 {
		return -l.after(-v, -way)
	}
	by := l[len(l)-1].by
	for _, r := range l {
		if v < r.to || v == r.to && way < 0 {
			by = r.by
			break
		}
	}
	if way < 0 {
		return (v - 1) / by * by
	}
	return (v/by + 1) * by
}

// knobs are what each is called, the unit it shows, its dial, how many of the dial's steps make one
// of that unit and how far a tap goes.
var knobs = [Knobs]struct {
	label, unit string
	dial        laboratory.Dial
	per         float64
	ladder      ladder
}{
	TubeKnob:    {"Tube radius", "µm", laboratory.TubeMicrometres, 1, ladder{{50, 5}, {200, 10}, {500, 50}, {1000, 100}}},
	TensionKnob: {"Surface tension", "mN/m", laboratory.TensionHundreds, 100, ladder{{7600, 200}}},
	AngleKnob:   {"Contact angle", "°", laboratory.AngleDegrees, 1, ladder{{180, 5}}},
	DensityKnob: {"Density", "kg/m³", laboratory.HeavierTenths, 10, ladder{{13000, 500}}},
	GravityKnob: {"Gravity", "m/s²", laboratory.GravityMillions, 1e5, ladder{{2479000, 100000}}},

	ChannelKnob:   {"Channel radius", "µm", laboratory.ChannelMicrometres, 1, ladder{{50, 5}, {200, 10}}},
	LengthKnob:    {"Length", "mm", laboratory.ChannelMillimetres, 1, ladder{{10, 1}, {50, 5}, {100, 10}}},
	PressureKnob:  {"Pressure", "Pa", laboratory.PressurePascals, 1, ladder{{1000, 100}, {5000, 500}}},
	ViscosityKnob: {"Viscosity", "mPa·s", laboratory.ViscosityTenths, 10, ladder{{20, 1}, {100, 10}, {1000, 100}, {10000, 1000}}},

	StripKnob:     {"Free length", "mm", laboratory.StripMillimetres, 1, ladder{{15, 1}}},
	WideKnob:      {"Width", "mm", laboratory.WideTenths, 10, ladder{{10, 1}, {40, 5}}},
	ThickKnob:     {"Thickness", "mm", laboratory.ThickHundredths, 100, ladder{{30, 2}, {60, 5}}},
	StiffnessKnob: {"Stiffness", "GPa", laboratory.StiffnessGigapascals, 1, ladder{{250, 10}}},
	ForceKnob:     {"Force on the end", "N", laboratory.ForceHundredths, 100, ladder{{10, 1}, {100, 5}}},

	PoreKnob:        {"Pore radius", "µm", laboratory.PoreTenths, 10, ladder{{10, 1}, {50, 5}, {200, 10}}},
	SoakTensionKnob: {"Surface tension", "mN/m", laboratory.TensionHundreds, 100, ladder{{7600, 200}}},
	SoakAngleKnob:   {"Contact angle", "°", laboratory.SoakDegrees, 1, ladder{{120, 5}}},
	SoakThickKnob:   {"Viscosity", "mPa·s", laboratory.SoakThickTenths, 10, ladder{{20, 1}, {100, 10}, {1000, 100}}},

	PushKnob:     {"Force", "N", laboratory.PushTenths, 10, ladder{{10, 1}, {50, 5}}},
	PointKnob:    {"Width of the point", "mm", laboratory.PointHundredths, 100, ladder{{50, 5}, {200, 10}}},
	FrictionKnob: {"Friction number", "", laboratory.FrictionHundreds, 100, ladder{{50, 5}, {150, 10}}},

	StrengthKnob:   {"Strength of the dye", "L/(mol cm)", laboratory.StrengthLitres, 1, ladder{{10000, 1000}, {100000, 10000}}},
	ThickOfDyeKnob: {"Concentration", "mol/L", laboratory.ThickMicromoles, 1e6, ladder{{10, 1}, {100, 10}, {1000, 100}, {10000, 1000}}},
	DepthKnob:      {"Depth", "cm", laboratory.DepthTenThousandths, 1e4, ladder{{10, 1}, {100, 10}, {1000, 100}, {10000, 1000}, {100000, 10000}}},
}

// knob is where a setting is kept.
func (at *LaboratoryAt) knob(k Knob) *int {
	return [Knobs]*int{
		TubeKnob: &at.Rise.Radius, TensionKnob: &at.Rise.Tension, AngleKnob: &at.Rise.Angle, DensityKnob: &at.Rise.Heavier, GravityKnob: &at.Rise.Gravity,
		ChannelKnob: &at.Flow.Radius, LengthKnob: &at.Flow.Length, PressureKnob: &at.Flow.Pressure, ViscosityKnob: &at.Flow.Viscosity,
		StripKnob: &at.Bending.Length, WideKnob: &at.Bending.Wide, ThickKnob: &at.Bending.Thick, StiffnessKnob: &at.Bending.Stiffness, ForceKnob: &at.Bending.Force,
		PoreKnob: &at.Soaking.Radius, SoakTensionKnob: &at.Soaking.Tension, SoakAngleKnob: &at.Soaking.Angle, SoakThickKnob: &at.Soaking.Viscosity,
		PushKnob: &at.Pressing.Force, PointKnob: &at.Pressing.Wide, FrictionKnob: &at.Pressing.Friction,
		StrengthKnob: &at.Colour.Strength, ThickOfDyeKnob: &at.Colour.Thick, DepthKnob: &at.Colour.Depth,
	}[k]
}

// Change moves a setting by one tap, up or down. One at its limit stays there (FR-072); one that
// would go past the value of the first start stops on it, so that it can be reached again.
func (d *Desk) Change(k Knob, way int) {
	v, of := d.page.Laboratory.knob(k), knobs[k]
	to := of.dial.To(of.ladder.after(*v, way))
	if first := of.dial.First; (first-*v)*way > 0 && (to-first)*way > 0 {
		to = first
	}
	*v = to
}

// ResetExperiment gives the experiment showing the settings of the first start (FR-071).
func (d *Desk) ResetExperiment() {
	d.page.Laboratory = d.page.Laboratory.with(LaboratoryAt{
		View: d.page.Laboratory.View, Rise: laboratory.FirstRise, Flow: laboratory.FirstFlow, Bending: laboratory.FirstBending,
		Soaking: laboratory.FirstSoaking, Pressing: laboratory.FirstPressing, Colour: laboratory.FirstColour,
	})
}

// mended is at with the first settings in the place of a set that is past a limit.
func (at LaboratoryAt) mended() LaboratoryAt {
	if !at.Rise.Holds() {
		at.Rise = laboratory.FirstRise
	}
	if !at.Flow.Holds() {
		at.Flow = laboratory.FirstFlow
	}
	if !at.Bending.Holds() {
		at.Bending = laboratory.FirstBending
	}
	if !at.Soaking.Holds() {
		at.Soaking = laboratory.FirstSoaking
	}
	if !at.Pressing.Holds() {
		at.Pressing = laboratory.FirstPressing
	}
	if !at.Colour.Holds() {
		at.Colour = laboratory.FirstColour
	}
	return at
}

// with is at gone to the page from is on with the settings of that experiment alone (FR-009). A
// page that comes with no settings, as one found by its name, keeps those the reader left.
func (at LaboratoryAt) with(from LaboratoryAt) LaboratoryAt {
	at.View = from.View
	switch from.View {
	case CapillaryRise:
		at.Rise = cmp.Or(from.Rise, at.Rise)
	case ChannelFlow:
		at.Flow = cmp.Or(from.Flow, at.Flow)
	case StripBending:
		at.Bending = cmp.Or(from.Bending, at.Bending)
	case InkSoaking:
		at.Soaking = cmp.Or(from.Soaking, at.Soaking)
	case PressureDrag:
		at.Pressing = cmp.Or(from.Pressing, at.Pressing)
	case DepthOfColour:
		at.Colour = cmp.Or(from.Colour, at.Colour)
	}
	return at
}

// Setting is a figure of an experiment that arrows change (FR-071), with its limits under it. One
// at a limit says which (FR-072); the arrow that leads past it does not answer.
type Setting struct {
	atlas.Stepper
	Knob Knob
}

// settings are those of some knobs that follow each other.
func (d *Desk) settings(from, to Knob) (out []Setting) {
	at := d.page.Laboratory
	for k := from; k <= to; k++ {
		v, dial := *at.knob(k), knobs[k].dial
		s := Setting{Knob: k, Stepper: atlas.Stepper{Label: knobs[k].label, Value: k.with(v), Under: k.plain(dial.Least) + " to " + k.plain(dial.Most), Less: v > dial.Least, More: v < dial.Most}}
		switch {
		case !s.Less:
			s.Under = "the least: " + k.plain(v)
		case !s.More:
			s.Under = "the most: " + k.plain(v)
		}
		if k == StrengthKnob { // its unit is long
			s.Value, s.Under = k.plain(v), s.Under+" "+knobs[k].unit
		}
		out = append(out, s)
	}
	return out
}

// in is a setting of the knob in its unit; plain writes it with every digit it has, with has the
// unit after it.
func (k Knob) in(v int) float64 { return float64(v) / knobs[k].per }

func (k Knob) plain(v int) string {
	if k == StrengthKnob { // its thousands are many
		return atlas.Count(v)
	}
	return strings.ReplaceAll(strconv.FormatFloat(k.in(v), 'f', -1, 64), "-", figures.Minus)
}

func (k Knob) with(v int) string { return k.plain(v) + spaced(knobs[k].unit) }

// changed are the settings of some knobs that are not those of the first start.
func (at LaboratoryAt) changed(from, to Knob) string {
	var out []string
	for k := from; k <= to; k++ {
		if v := *at.knob(k); v != knobs[k].dial.First {
			out = append(out, k.with(v))
		}
	}
	return strings.Join(out, ", ")
}

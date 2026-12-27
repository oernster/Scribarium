package application_test

import (
	"strings"
	"testing"

	. "scribarium/internal/application"
	"scribarium/internal/domain/laboratory"
)

// labRise, labFlow and labBending are the desk on an experiment set so.
func labRise(s laboratory.RiseSet) desk { return labSet(LaboratoryAt{View: CapillaryRise, Rise: s}) }
func labFlow(s laboratory.FlowSet) desk { return labSet(LaboratoryAt{View: ChannelFlow, Flow: s}) }
func labBending(s laboratory.BendingSet) desk {
	return labSet(LaboratoryAt{View: StripBending, Bending: s})
}

// labDoubtful says that a chart has a part that is in doubt.
func labDoubtful(of Chart) (some, all bool) {
	all = true
	for _, s := range of.Curve {
		some, all = some || s.Doubtful, all && s.Doubtful
	}
	return some, all
}

// FR-073: how far a liquid stands above or below the level outside; the chart has the reader's
// height at his radius.
func TestHowHighItStands(t *testing.T) {
	t.Parallel()
	d := labRise(laboratory.RiseSet{Radius: 100, Tension: 7200, Heavier: 10000, Gravity: 980665})
	same(t, "72 mN/m", d.result(0), "Height above the level outside 146.84 mm")
	d = opened()
	d.SeeExperiment(CapillaryRise)
	of := d.TheCapillary()
	same(t, "water", of.Height, "148.62 mm")
	same(t, "it is drawn higher", of.Way, 1)
	same(t, "the case", of.Cases[0].Now && !of.Cases[1].Now && !of.Cases[2].Now, true)
	same(t, "its capillary length", d.result(1), "Capillary length of this liquid 2.7259 mm")
	same(t, "where it holds", d.result(2), "The formula holds well up to a radius of 272.59 µm")
	same(t, "the chart", of.Chart.Title+": "+of.Chart.Points[0].Says, "Height in mm, against radius in µm: 148.62")
	same(t, "the radius in it", of.Chart.Points[0].At[0], 100)
	same(t, "the end of its scale", of.Chart.Up.To, 800)
	water := laboratory.FirstRise
	water.Angle = 100
	d = labRise(water)
	of = d.TheCapillary()
	same(t, "at 100 degrees", d.result(0), "Depth below the level outside 25.807 mm")
	same(t, "it is drawn lower", of.Way == -1 && of.Cases[2].Now, true)
	same(t, "the chart goes down", of.Chart.Up.From, -200)
	same(t, "it says whose settings", strings.Contains(of.Grounds.Granted, "The first settings are those of water at 20 °C"), true)
	d = labRise(laboratory.RiseSet{Radius: 5, Tension: 7600, Angle: 180, Heavier: 7000, Gravity: 162000})
	same(t, "a chart in metres", d.TheCapillary().Chart.Title, "Height in m, against radius in µm")
}

// FR-074: at 90 degrees the height is 0 itself, said to be neither drawn in nor pushed out.
func TestNeitherDrawnInNorPushedOut(t *testing.T) {
	t.Parallel()
	water := laboratory.FirstRise
	water.Angle = 90
	d := labRise(water)
	of := d.TheCapillary()
	same(t, "the height", d.result(0), "Height neither drawn in nor pushed out 0 mm")
	same(t, "the case", of.Cases[1].Now, true)
	same(t, "its words", of.Cases[1].Words, "neither drawn in nor pushed out")
	same(t, "it is drawn level", of.Way, 0)
}

// FR-075: a tube wider than a tenth of the capillary length is said to be.
func TestATubeThatIsTooWide(t *testing.T) {
	t.Parallel()
	const words = "The tube is too wide: the formula no longer holds well."
	d := opened()
	same(t, "a radius of 0.1 mm", d.TheCapillary().Warning, Warning{})
	water := laboratory.FirstRise
	water.Radius = 1000
	of := labRise(water).TheCapillary()
	same(t, "a radius of 1 mm", of.Warning, Warning{Words: words, Now: true})
	same(t, "in the chart", of.Chart.Doubt.Words, words)
	same(t, "how wide the chart is", of.Chart.Across.To, 1000)
	some, all := labDoubtful(of.Chart)
	same(t, "a part of the curve", some && !all, true)
}

// FR-076: the flow with its speed and its Reynolds number; half the radius lets a sixteenth
// through; a pressure below 0 drives the same flow the other way.
func TestWhatAChannelLetsThrough(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(ChannelFlow)
	of := d.TheFlow()
	same(t, "the flow", d.result(0), "Flow 0.12272 µL/s")
	same(t, "the speed", d.result(1), "Mean speed 15.625 mm/s")
	same(t, "the Reynolds number", d.result(2), "Reynolds number smooth below 2300 0.78125")
	same(t, "half the radius", of.Ends[1], ChannelEnd{Radius: "25 µm", Flow: "0.0076699", Unit: "µL/s", Share: "a sixteenth", Short: "1/16"})
	same(t, "its density", strings.Contains(of.Grounds.Granted, "The density is 1000 kg/m³."), true)
	same(t, "the chart", of.Chart.Title, "Flow in µL/s, against radius in µm")
	same(t, "its points", of.Chart.Points[0].Says+" "+of.Chart.Points[1].Says+" "+of.Chart.Points[2].Says, "0.12272 0.0076699 1.9635")
	same(t, "to the right", of.Way, 1)
	back := laboratory.FirstFlow
	back.Pressure = -back.Pressure
	d = labFlow(back)
	same(t, "the other way", d.result(0), "Flow the other way −0.12272 µL/s")
	same(t, "to the left", d.TheFlow().Way, -1)
	same(t, "the chart goes down", d.TheFlow().Chart.Up.From, -2)
	back.Pressure = 0
	d = labFlow(back)
	same(t, "with no pressure", d.result(0), "Flow 0 µL/s")
	same(t, "to neither side", d.TheFlow().Way, 0)
	thick := laboratory.FirstFlow
	thick.Radius, thick.Viscosity = 10, 10000
	same(t, "a very small flow", labFlow(thick).result(0), "Flow 0.3927 pL/s")
}

// FR-077: from a Reynolds number of 2,300 up the formula is said to hold no longer.
func TestAFlowThatIsRough(t *testing.T) {
	t.Parallel()
	const smooth, rough = "At a Reynolds number of 2300 or more the formula no longer holds.", "The flow is not smooth: the formula no longer holds."
	for pressure, want := range map[int]Warning{2500: {Words: smooth}, 3000: {Words: rough, Now: true}, -3000: {Words: rough, Now: true}} {
		d := labFlow(laboratory.FlowSet{Radius: 200, Length: 10, Pressure: pressure, Viscosity: 5}) // 0.8 for each pascal
		same(t, "what is said of "+d.result(2), d.TheFlow().Warning, want)
		some, _ := labDoubtful(d.TheFlow().Chart)
		same(t, "the wide end of the chart", some, true)
	}
	d := labFlow(laboratory.FlowSet{Radius: 200, Length: 10, Pressure: 5000, Viscosity: 5})
	same(t, "a chart of a larger unit", d.TheFlow().Chart.Title, "Flow in mL/s, against radius in µm")
	some, _ := labDoubtful(opened().TheFlow().Chart)
	same(t, "the first chart", some, false)
}

// FR-078: how far the end moves and the stress at the root; twice as thick moves an eighth.
func TestHowFarAStripBends(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(StripBending)
	of := d.TheBending()
	same(t, "the end", d.result(0), "The end moves 31.25 µm")
	same(t, "the stress", d.result(1), "Stress at the root 37.5 MPa")
	same(t, "the chart", of.Chart.Title, "Movement in µm, by thickness in mm")
	same(t, "twice as thick", strings.Join(of.Chart.Points[1].Name, " ")+" "+of.Chart.Points[1].Says, "Twice as thick: 3.9063 µm")
	thick := laboratory.FirstBending
	thick.Thick = 40
	d = labBending(thick)
	same(t, "set so", d.result(0), "The end moves 3.9063 µm")
	same(t, "nothing is twice as thick", len(d.TheBending().Chart.Points), 1)
	thick.Stiffness, thick.Force = 250, 1
	same(t, "a small one", labBending(thick).result(0), "The end moves 312.5 nm")
	thick.Force = 0
	same(t, "no force", labBending(thick).result(0), "The end moves 0 µm")
}

// FR-079: over 0.25 the answer is said to be more than 0.7% too high; not at 0.25 and below.
func TestAStripThatBendsFar(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(StripBending)
	same(t, "the first strip", d.result(2), "F L² / (E I) small up to 0.25 0.01875")
	for force, want := range map[int]Warning{65: {Words: "Over 0.25 the answer is more than 0.7% too high."}, 70: {Words: "Over 0.25: this answer is more than 0.7% too high.", Now: true}} {
		far := laboratory.FirstBending
		far.Force = force
		d := labBending(far)
		same(t, "what is said of "+d.result(2), d.TheBending().Warning, want)
		some, all := labDoubtful(d.TheBending().Chart)
		same(t, "the thin end of the chart", some && !all, true)
	}
	some, _ := labDoubtful(d.TheBending().Chart)
	same(t, "the first chart", some, false)
	_, all := labDoubtful(labBending(laboratory.BendingSet{Length: 15, Wide: 5, Thick: 10, Stiffness: 50, Force: 100}).TheBending().Chart)
	same(t, "a strip that is all too thin", all, true)
}

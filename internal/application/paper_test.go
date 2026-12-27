package application_test

import (
	"strings"
	"testing"

	. "scribarium/internal/application"
)

// FR-095: water in a pore of 1 µm goes about 6 mm in a second and twice as far in four.
func TestInkSoaks(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(InkSoaking)
	for i, want := range []string{"After 1 second 6.0308 mm", "After 4 seconds 12.062 mm", "After 1 minute 46.714 mm"} {
		same(t, "a time", d.result(i), want)
	}
	of := d.TheSoaking()
	same(t, "the chart", of.Chart.Title, "Distance in mm, against time in s")
	same(t, "its points", of.Chart.Points[0].Says+", "+of.Chart.Points[1].Says, "6.0308, 12.062")
	same(t, "the marks", strings.Join(of.Marks, ", "), "1 s, 4 s, 9 s")
	d.tap(PoreKnob, -labTaps)
	d.tap(SoakThickKnob, labTaps)
	same(t, "a small one", d.result(0), "After 1 second 0.19071 mm")
}

// FR-096: from 90 degrees on nothing is drawn in: no figures and no curve but words that say so.
func TestInkThatIsNotDrawnIn(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(InkSoaking)
	d.tap(SoakAngleKnob, 17)
	same(t, "at 85 degrees", d.TheSoaking().Refusal.Is(), false)
	for _, want := range []string{"90°", "95°", "100°"} {
		d.tap(SoakAngleKnob, 1)
		of := d.TheSoaking()
		same(t, "the angle", of.Told, want)
		same(t, "the answer", of.Refusal.Head, "Not drawn in")
		same(t, "what copy paper does", of.Refusal.Says[1], "Common copy paper meets water at about 100°, so its pores draw no water in by themselves.")
		same(t, "the figures and the curve", len(of.Rows)+len(of.Chart.Curve)+len(of.Chart.Points)+len(of.Marks), 0)
	}
}

// FR-097: 1 N on 0.5 mm presses with 5.093 MPa, on twice the width with a quarter of it; the drag is
// the same at both.
func TestAPointPresses(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(PressureDrag)
	for i, want := range []string{"Pressure even over the point 5.093 MPa", "Drag the same at any width 0.2 N", "Area of the point 0.19635 mm²"} {
		same(t, "a result", d.result(i), want)
	}
	of := d.ThePressing()
	same(t, "twice as wide", strings.Join(of.Chart.Points[1].Name, " ")+" "+of.Chart.Points[1].Says, "Twice as wide, a quarter: 1.2732")
	same(t, "the true contact", of.TrueContact(), "They touch only where the paper stands highest. The true contact is smaller and not known.")
	same(t, "both are there", of.Presses && of.Drags, true)
	for d.ThePressing().Wide != "1 mm" {
		d.Change(PointKnob, 1)
	}
	same(t, "the drag at 1 mm", d.result(1), "Drag the same at any width 0.2 N")
	d.tap(PointKnob, 1)
	same(t, "past half of the most", len(d.ThePressing().Chart.Points), 1)
	d.tap(PushKnob, -labTaps)
	of = d.ThePressing()
	same(t, "with no force", d.result(0), "Pressure even over the point 0 MPa")
	same(t, "nothing to draw", of.Presses || of.Drags, false)
}

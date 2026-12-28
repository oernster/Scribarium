package fit

import (
	"math"
	"testing"
	"time"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	"scribarium/internal/application"
)

// FR-099: the page of the paper that aged holds its words.
func TestAgedPaperFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeExperiment(application.AgedPaper)
		of := r.TheAged()
		words := of.Title + of.Order + of.Ordered + of.Quote + of.Oven + of.OvenShort + of.Terms
		for _, p := range of.Papers {
			words += p.Name + p.Fibre + p.Size
		}
		for _, i := range of.InksTold {
			words += i
		}
		r.Letters("aged paper", words)
		r.Fits("aged paper", r.p.Aged(r.Head(), of))
	})
}

// zigzag is what a marker might read of a stroke for so many seconds, as fast as a page allows.
func zigzag(seconds float64) (out []surface.Reading) {
	const rate, turns = 480, 40
	for i := range int(seconds*rate) + 1 {
		at := float64(i) / rate
		out = append(out, surface.Reading{When: time.Duration(at * float64(time.Second)), X: math.Abs(math.Sin(at * turns)), Count: i % surface.MostCount})
	}
	return out
}

// FR-100, FR-101: the page of the trace holds its words in every state it can be in, for a point as
// for as much as it measures.
func TestTheTraceFits(t *testing.T) {
	const dot, word, most = 1, 2, 3
	over(t, func(r rig) {
		r.SeeExperiment(application.PenTrace)
		r.FollowPen(true)
		r.own.Marker.Reads = map[int][]surface.Reading{dot: {{Count: surface.MostCount}}, word: zigzag(3), most: zigzag(124.9)}
		fits := func(state string) {
			t.Helper()
			of := r.TheTrace()
			words := application.WriteHere + of.Asks + of.Why + of.Stays + of.Granted + of.Chart.Title
			for _, all := range [][]string{of.Intro, of.How} {
				for _, one := range all {
					words += one
				}
			}
			r.Letters(state, words)
			r.Fits("a trace "+state, r.p.Tracing(r.Head(), of, r.TraceInk()))
		}
		writes := func(touches ...int) {
			r.TraceTap(application.ClearsTrace)
			for _, touch := range touches {
				r.WriteTrace(ink.Words{Strokes: []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 1, Y: 1, W: 3}, {X: 900, Y: 400, W: 3}})}})
				r.Traced(surface.Nib{Touch: touch})
			}
			r.Measure()
		}
		fits("of nothing")
		for _, kept := range []int{0, word, most} {
			if kept > 0 {
				writes(kept)
				r.KeepTrace()
				fits("just kept")
			}
			for state, touches := range map[string][]int{"of none": nil, "of a point": {dot}, "of two points": {dot, dot}, "of a word": {word}, "of the most": {most}, "that was not read": {word, 0}} {
				writes(touches...)
				fits(state)
				r.TraceTap(application.AsksTrace)
				if kept > 0 {
					fits(state + ", asking")
				}
				r.TraceTap(application.HoldsTrace)
			}
		}
	})
}

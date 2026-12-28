package application_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	. "scribarium/internal/application"
	"scribarium/internal/domain/trace"
)

// The panel in millimetres, as its readings are parts of its sides.
const panelWide, panelTall = 1620 * 25.4 / 229, 2160 * 25.4 / 229

const hundredth = 10 * time.Millisecond

// readings are places in millimetres, a hundredth of a second apart.
func readings(count int, at ...[2]float64) (out []surface.Reading) {
	for i, p := range at {
		out = append(out, surface.Reading{When: time.Hour + time.Duration(i)*hundredth, X: p[0] / panelWide, Y: p[1] / panelTall, Count: count})
	}
	return out
}

// tracing is the desk on the page the pen is measured on.
func tracing() desk {
	d := opened()
	d.SeeExperiment(PenTrace)
	d.FollowPen(true)
	return d
}

// writes is a stroke in the box, with what the marker read of its touch.
func (d desk) writes(touch int, of []surface.Reading) {
	if d.own.Marker.Reads == nil {
		d.own.Marker.Reads = map[int][]surface.Reading{}
	}
	d.own.Marker.Reads[touch] = of
	d.WriteTrace(ink.Words{Strokes: append(d.TraceInk().Strokes, ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 10, Y: 10, W: 3}, {X: 100, Y: 50, W: 3}}))})
	d.Traced(surface.Nib{Touch: touch})
}

// figuresOf are the figures of a column.
func figuresOf(of TracePage, column int) string { return strings.Join(of.Columns[column].Told, ", ") }

// offers are the buttons.
func offers(of TracePage) string {
	var out []string
	for _, b := range of.Buttons {
		out = append(out, b.Label)
	}
	return strings.Join(out, ", ")
}

var straight = [][2]float64{{0, 0}, {3, 4}, {6, 8}}

// FR-100: (0, 0), (3, 4) and (6, 8) mm over 0.02 s are 10 mm at 500 mm/s, with 100 points a second.
func TestATrace(t *testing.T) {
	t.Parallel()
	d := tracing()
	of := d.TheTrace()
	same(t, "an empty page", len(of.Columns)+len(of.Buttons)+len(of.Rows), 0)
	same(t, "what it says", len(of.Intro), 2)
	same(t, "with nothing new", d.Measure(), false)
	d.writes(1, readings(2300, straight...))
	same(t, "with a stroke", d.Measure(), true)
	of = d.TheTrace()
	same(t, "the figures", figuresOf(of, 0), "10 mm, 0.02 s, 500 mm/s, 100, 3, 2,300")
	same(t, "a name with nothing beside it", of.Columns[0].Name, "")
	same(t, "the buttons", offers(of), "Clear, Keep")
	same(t, "the count's scale", of.Chart.Up.To, trace.MostCount)
	same(t, "newtons are not told", strings.Contains(of.Granted, "How many newtons that is, is not known."), true)
	d.writes(2, readings(900, [2]float64{0, 0}, [2]float64{0, 1500 * panelTall / 2160}))
	d.Measure()
	same(t, "with a longer one", figuresOf(d.TheTrace(), 0), "176 mm, 0.03 s, 5,879 mm/s, 100, 5, 2,300")
	d.TraceTap(ClearsTrace)
	same(t, "once cleared", len(d.TheTrace().Columns)+len(d.TraceInk().Strokes), 0)
}

// FR-100: one point alone has no length, no time and no speed; it cannot be kept.
func TestOnePointAlone(t *testing.T) {
	t.Parallel()
	d := tracing()
	d.writes(1, readings(1210, straight[0]))
	d.Measure()
	of := d.TheTrace()
	same(t, "the figures", figuresOf(of, 0), "not known, not known, not known, not known, 1, 1,210")
	same(t, "the buttons", offers(of), "Clear")
	same(t, "why", of.Why, "One point alone has no length and no time, so there is no speed and nothing to chart.")
	same(t, "nothing to chart", of.Chart.Title, "")
	d.writes(2, readings(1210, straight[1]))
	d.Measure()
	same(t, "two of them", d.TheTrace().Stays, "Points alone cannot be kept.")
}

// FR-101: nothing is written unless the reader asks; what is kept is there after a restart, without
// the time it was written at; it is deleted only once that is answered.
func TestKeepingATrace(t *testing.T) {
	t.Parallel()
	d := tracing()
	d.writes(1, readings(2300, straight...))
	d.Measure()
	same(t, "kept without being asked", len(d.own.Trace.State), 0)
	d.writes(2, readings(2300, straight...)) // which is taken in with the rest
	d.TraceTap(KeepsTrace)
	same(t, "the strokes kept", len(d.own.Trace.State), 2)
	same(t, "when it was written", d.own.Trace.State[0][0].When, 0)
	of := d.TheTrace()
	same(t, "the buttons once it is", offers(of), "Clear, Delete the kept one")
	same(t, "the columns", of.Columns[0].Name+", "+of.Columns[1].Name, "Now, Kept")
	d.TraceTap(ClearsTrace)
	of = d.TheTrace()
	same(t, "with the box empty", offers(of)+": "+of.Columns[0].Name+" "+figuresOf(of, 0), "Delete the kept one: Kept 20 mm, 0.04 s, 500 mm/s, 100, 6, 2,300")
	d.writes(3, readings(100, straight[:2]...))
	d.Measure()
	same(t, "with another", offers(d.TheTrace()), "Clear, Keep in its place, Delete the kept one")
	d.TraceTap(AsksTrace)
	of = d.TheTrace()
	same(t, "the question", of.Asks+" "+offers(of), "Delete the kept one? Yes, delete it, No")
	d.TraceTap(HoldsTrace)
	same(t, "once it was held", len(d.own.Trace.State), 2)
	d.TraceTap(AsksTrace)
	d.TraceTap(DropsTrace)
	same(t, "once it was not", len(d.own.Trace.State), 0)
	same(t, "the page then", offers(d.TheTrace()), "Clear, Keep")

	d.KeepTrace()
	again := Open(d.Sources, d.own.Kept(), d.kept, d.books, d.log)
	again.SeeExperiment(PenTrace)
	same(t, "after a restart", figuresOf(again.TheTrace(), 0), "5.0 mm, 0.01 s, 500 mm/s, 100, 2, 100")
}

// FR-101: once the page is left nothing of what was written is anywhere.
func TestLeavingTheTrace(t *testing.T) {
	t.Parallel()
	d := tracing()
	same(t, "on the page", d.OnTrace(), true)
	d.writes(1, readings(2300, straight...))
	d.Measure()
	d.writes(2, readings(2300, straight...))
	d.LeaveTrace()
	same(t, "what is left", d.Measure() || len(d.TraceInk().Strokes)+len(d.TheTrace().Columns)+len(d.own.Trace.State) > 0, false)
	d.First()
	same(t, "elsewhere", d.OnTrace(), false)
}

// Where the marker cannot be read or the tablet cannot keep, the page says so and shows no figure.
func TestATraceThatFails(t *testing.T) {
	t.Parallel()
	d := tracing()
	d.writes(0, nil)
	d.Measure()
	of := d.TheTrace()
	same(t, "with no readings", of.Failed && len(of.Columns) == 0 && len(of.Intro) == 0 && strings.HasPrefix(of.Stays, "The marker's own readings could not be had"), true)
	same(t, "the buttons", offers(of), "Clear")

	d.TraceTap(ClearsTrace)
	d.writes(1, readings(2300, straight...))
	d.KeepTrace()
	d.own.Trace.Err = errors.New("no room")
	d.writes(2, readings(2300, straight...))
	d.KeepTrace()
	of = d.TheTrace()
	same(t, "what is said", of.Stays, "Not kept: it could not be written.")
	same(t, "the one before", figuresOf(of, 1), "10 mm, 0.02 s, 500 mm/s, 100, 3, 2,300")
	d.TraceTap(AsksTrace)
	d.TraceTap(DropsTrace)
	of = d.TheTrace()
	same(t, "what is said then", of.Stays, "Not deleted: it could not be written.")
	same(t, "it stays", len(of.Columns), 2)
	same(t, "it is logged", d.log.Says("keeping a trace"), true)
	d = opened()
	d.own.Trace.Err = errors.New("damaged")
	broken := Open(d.Sources, d.own.Kept(), d.kept, d.books, d.log)
	same(t, "one that cannot be read", len(broken.TheTrace().Columns), 0)
}

// The rubber end takes nothing away, since the figures would not follow; about two minutes of writing
// are measured and the page then says so.
func TestWhatTheBoxTakes(t *testing.T) {
	t.Parallel()
	const seconds, rate = 125, 480
	d := tracing()
	same(t, "the pen", d.TracesInk(surface.Nib{}), true)
	same(t, "its other end", d.TracesInk(surface.Nib{Rubber: true}), false)
	var long []surface.Reading
	for i := range seconds * rate {
		long = append(long, surface.Reading{When: time.Duration(i) * time.Second / rate, Count: 1})
	}
	d.writes(1, long)
	d.Measure()
	of := d.TheTrace()
	same(t, "once it is full", d.TracesInk(surface.Nib{}), false)
	same(t, "what it says", of.Stays, "The box measures about two minutes of writing. Press Clear to write more.")
	same(t, "the time at rest", figuresOf(of, 0), "0 mm, 125.0 s, 0 mm/s, 480, 60,000, 1")
	same(t, "the seconds on the chart", len(of.Chart.Across.Marks), 8)
	same(t, "where they end", of.Chart.Across.To, 140)
}

// Turned, what was written is made small enough for the other box; what was measured stays.
func TestTheBoxIsTurned(t *testing.T) {
	t.Parallel()
	d := tracing()
	d.FitTrace(1000, 500)
	d.writes(1, readings(2300, straight...))
	d.Measure()
	d.FitTrace(1000, 500)
	within := ink.Covered(d.TraceInk().Strokes)
	d.FitTrace(50, 500)
	small := ink.Covered(d.TraceInk().Strokes)
	same(t, "in a box that holds it", within.X1 > 100, true)
	same(t, "in a narrow one", small.X1 <= 51 && small.X1 > 40, true)
	same(t, "the length", strings.HasPrefix(figuresOf(d.TheTrace(), 0), "10 mm"), true)
}

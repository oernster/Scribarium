package application

import (
	"math"
	"strconv"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	"scribarium/internal/domain/trace"
)

// Marker is the pen's own device: while it is followed it keeps what it reads of each touch.
type Marker interface {
	Follow(on bool)
	Traced(touch int) []surface.Reading
}

// Traces is where the one trace that the reader asked for is kept; an empty one for none.
type Traces interface {
	Read() (trace.Trace, error)
	Write(trace.Trace) error
}

// mostTraced is how many points are measured, about two minutes of writing.
const mostTraced = 60000

// tracing is the page the pen is measured on. All of it but what is kept is gone once the reader
// leaves the page (FR-101).
type tracing struct {
	marker Marker
	store  Traces
	log    logging.Logger

	strokes []ink.Stroke // in pixels from the corner of the box
	touches []int        // those whose readings are still to be taken
	now     trace.Trace
	kept    trace.Trace
	same    bool // what is written now is what is kept
	unread  bool // the device did not tell of something written
	asks    bool // whether the kept one is to be deleted
	note    string
}

// openTrace reads the one kept before.
func (d *Desk) openTrace(log logging.Logger) {
	d.trace = &tracing{marker: d.own.Marker, store: d.own.Trace, log: log}
	kept, err := d.trace.store.Read()
	if err != nil {
		log.Printf("the kept trace: %v", err)
	}
	d.trace.kept = kept
}

// OnTrace says that the page the pen is measured on shows.
func (d *Desk) OnTrace() bool {
	return d.page.Subject == Laboratory && d.page.Laboratory.View == PenTrace
}

// FollowPen has the pen read, else no longer.
func (d *Desk) FollowPen(on bool) { d.trace.marker.Follow(on) }

// LeaveTrace lets go of what was written there.
func (d *Desk) LeaveTrace() {
	t := d.trace
	t.strokes, t.touches, t.now, t.same, t.unread, t.asks, t.note = nil, nil, nil, false, false, false, ""
}

// TraceInk is what is written there; WriteTrace puts it there.
func (d *Desk) TraceInk() ink.Words          { return ink.Words{Strokes: d.trace.strokes} }
func (d *Desk) WriteTrace(all ink.Words)     { d.trace.strokes = all.Strokes }
func (d *Desk) TracesInk(n surface.Nib) bool { return !n.Rubber && d.trace.points() < mostTraced }

func (t *tracing) points() int { return t.now.Told().Points }

// FitTrace makes what is written small enough for a box so large, as when the tablet was turned.
// What was measured stays.
func (d *Desk) FitTrace(wide, tall float64) {
	b := ink.Covered(d.trace.strokes)
	if by := min(wide/max(b.X1, 1), tall/max(b.Y1, 1)); by < 1 {
		d.trace.strokes = ink.ChangedAll(d.trace.strokes, ink.Resize(ink.Point{}, ink.Point{X: 1, Y: 1}, ink.Point{X: by, Y: by}))
	}
}

// Traced says that a stroke is over, with the pen as it was put down.
func (d *Desk) Traced(n surface.Nib) { d.trace.touches = append(d.trace.touches, n.Touch) }

// Measure takes what the device read of what was written since; it answers whether there was any.
func (d *Desk) Measure() bool {
	t := d.trace
	if len(t.touches) == 0 {
		return false
	}
	for _, touch := range t.touches {
		var s trace.Stroke
		for _, r := range t.marker.Traced(touch) {
			s = append(s, trace.At(r))
		}
		if len(s) == 0 {
			t.unread = true
			continue
		}
		t.now = append(t.now, s)
	}
	t.touches, t.same, t.asks, t.note = nil, false, false, ""
	return true
}

// KeepTrace keeps what is written in place of the one kept before.
func (d *Desk) KeepTrace() {
	d.Measure()
	t := d.trace
	if t.note = notKeptTrace; t.write(t.now.FromNought()) {
		t.same, t.note = true, ""
	}
}

// AskTrace asks before the kept one is deleted; HoldTrace keeps it; DropTrace deletes it.
func (d *Desk) AskTrace()  { d.trace.asks, d.trace.note = true, "" }
func (d *Desk) HoldTrace() { d.trace.asks = false }
func (d *Desk) DropTrace() {
	t := d.trace
	if t.asks, t.note = false, notDroppedTrace; t.write(nil) {
		t.same, t.note = false, ""
	}
}

// TraceTap does what a button of the page is for.
func (d *Desk) TraceTap(act TraceAct) {
	switch act {
	case ClearsTrace:
		d.LeaveTrace()
	case KeepsTrace:
		d.KeepTrace()
	case AsksTrace:
		d.AskTrace()
	case DropsTrace:
		d.DropTrace()
	case HoldsTrace:
		d.HoldTrace()
	}
}

// write keeps a trace; where it cannot, the one kept before stays.
func (t *tracing) write(of trace.Trace) bool {
	if err := t.store.Write(of); err != nil {
		t.log.Printf("keeping a trace: %v", err)
		return false
	}
	t.kept = of
	return true
}

// WriteHere stands over the ink in the box.
const WriteHere = "Write here with the pen"

// What the page says.
const (
	notKeptTrace    = "Not kept: it could not be written."
	notDroppedTrace = "Not deleted: it could not be written."
	unreadTrace     = "The marker's own readings could not be had for all that you wrote, so it is not measured."
	fullTrace       = "The box measures about two minutes of writing. Press Clear to write more."
)

// TraceAct is what a button of the page does.
type TraceAct int

const (
	ClearsTrace TraceAct = iota
	KeepsTrace
	AsksTrace
	DropsTrace
	HoldsTrace
)

// TraceButton is one of them.
type TraceButton struct {
	Label string
	Does  TraceAct
}

// TracePage is what the pen did while something was written, beside the one kept (FR-100).
type TracePage struct {
	Asks    string // the question the buttons answer; empty for none
	Buttons []TraceButton
	Intro   []string // in the place of the figures where there are none
	Rows    []atlas.Row
	Columns []TraceColumn
	Chart   Chart    // its lines are those of the columns; it has no title where there is nothing to chart
	Why     string   // in its place
	Stays   string   // what becomes of what is written
	Failed  bool     // Stays says that something could not be done
	How     []string // the formulas; none beside a kept one, where they have no room
	Granted string
	Others  []LaboratoryView
}

// TraceColumn is the figures of one with its line on the chart: the seconds with the pen down and
// the count, for each stroke. It has a name only beside another or where it is the kept one.
type TraceColumn struct {
	Name  string
	Kept  bool
	Told  []string
	Lines [][][2]float64
}

// tracedRows are what is told of a trace, with what stands beside each where there is room.
var tracedRows = []atlas.Row{
	{Label: "Length", Note: "with the pen down"}, {Label: "Time", Note: "with the pen down"}, {Label: "Mean speed"}, {Label: "Points a second"}, {Label: "Points"},
	{Label: "Greatest pressure", Note: "the marker's count"},
}

// roughly is a figure with so many places where it is large and more where it is small.
func roughly(v float64, places int) string {
	const small, ten, large, most, half = 1, 10, 1000, 2, 0.05 // half of what the last place shows
	switch {
	case v >= large:
		return atlas.Count(int(math.Round(v)))
	case v > 0 && v < small:
		places = most
	case v > 0 && v < ten-half:
		places = max(places, 1)
	}
	return strconv.FormatFloat(v, 'f', places, 64)
}

// traceColumn is what is told of a trace.
func traceColumn(of trace.Trace) TraceColumn {
	t := of.Told()
	c := TraceColumn{Told: []string{NotKnown, NotKnown, NotKnown, NotKnown}}
	if t.Moves {
		c.Told = []string{roughly(t.Millimetres, 0) + " mm", roughly(t.Down.Seconds(), 1) + " s", roughly(t.Speed, 0) + " mm/s", roughly(t.Rate, 0)}
		c.Lines = of.Pressed()
	}
	c.Told = append(c.Told, atlas.Count(t.Points), atlas.Count(t.Greatest))
	return c
}

// TheTrace is that page.
func (d *Desk) TheTrace() TracePage {
	t := d.trace
	page := TracePage{Others: PenTrace.Beside()}
	measured, keeps := len(t.now) > 0 && !t.unread, len(t.kept) > 0
	told := t.now.Told()
	if measured {
		page.Columns = append(page.Columns, traceColumn(t.now))
	}
	if keeps {
		c := traceColumn(t.kept)
		c.Name, c.Kept = "Kept", true
		if measured {
			page.Columns[0].Name = "Now"
		}
		page.Columns = append(page.Columns, c)
	}
	page.Buttons = t.buttons(measured && told.Moves, keeps)
	if t.asks {
		page.Asks = "Delete the kept one?"
	}
	page.words(t, told, measured, keeps)
	if len(page.Columns) > 0 {
		page.Rows = tracedRows
		page.charts()
	}
	return page
}

// buttons are those that do something now.
func (t *tracing) buttons(moves, keeps bool) (out []TraceButton) {
	if t.asks {
		return []TraceButton{{"Yes, delete it", DropsTrace}, {"No", HoldsTrace}}
	}
	if len(t.strokes) > 0 {
		out = append(out, TraceButton{"Clear", ClearsTrace})
	}
	switch {
	case !moves || t.same:
	case keeps:
		out = append(out, TraceButton{"Keep in its place", KeepsTrace})
	default:
		out = append(out, TraceButton{"Keep", KeepsTrace})
	}
	if keeps {
		out = append(out, TraceButton{"Delete the kept one", AsksTrace})
	}
	return out
}

// words are what the page says in the state it is in.
func (p *TracePage) words(t *tracing, told trace.Told, measured, keeps bool) {
	const steps = "Length is the sum of the straight steps between points; a curve is a little longer. "
	p.How = []string{"length = Σ √(Δx² + Δy²)", "speed = length / time"}
	p.Granted = steps + "Lifts of the pen are left out. The marker counts pressure from 0 to 4,096. How many newtons that is, is not known. Nothing here tells who wrote."
	switch {
	case measured && !told.Moves:
		one := "One point alone has"
		p.Stays = "One point alone cannot be kept."
		if told.Points > 1 {
			one, p.Stays = "Points alone have", "Points alone cannot be kept."
		}
		p.Why = one + " no length and no time, so there is no speed and nothing to chart."
	case keeps && measured:
		p.Stays = "The kept one stays on this tablet until you delete it."
	case keeps:
		p.Stays = "The kept one stays on this tablet until you delete it. Write in the box to see yours beside it."
	case measured:
		p.Stays = "Leave this page and it is gone, unless you press Keep."
	default:
		p.Intro = []string{"Write a word or a line in the box.", "Its length, time and mean speed, the points a second the pen sent and its pressure then show here."}
		p.Stays = "It is kept only when you press Keep, on this tablet. This page alone reads the pen in this way."
	}
	if keeps {
		p.How, p.Granted = nil, steps+"The count goes from 0 to 4,096. How many newtons it stands for is not known."
	}
	switch {
	case t.note != "":
		p.Stays, p.Failed = t.note, true
	case t.unread:
		p.Intro, p.Stays, p.Failed = nil, unreadTrace, true
	case told.Points >= mostTraced:
		p.Stays = fullTrace
	}
}

// charts sets the scales so that every line has room.
func (p *TracePage) charts() {
	const up, few = 4, 9 // the steps up; fewer than so many across
	long := 0.
	for _, c := range p.Columns {
		if n := len(c.Lines); n > 0 {
			last := c.Lines[n-1]
			long = max(long, last[len(last)-1][0])
		}
	}
	if long == 0 {
		return
	}
	by := 1.
	for _, by = range []float64{1, 2, 5, 10, 20, 50} {
		if math.Ceil(long/by) < few {
			break
		}
	}
	steps := math.Ceil(long / by)
	p.Why = ""
	p.Chart = Chart{Title: "Pressure count, against seconds with the pen down", Across: scaled(0, by*steps, int(steps)), Up: scaled(0, trace.MostCount, up)}
}

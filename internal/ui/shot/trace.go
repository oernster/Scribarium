package shot

import (
	"math"
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/scrawl"

	"scribarium/internal/application"
	"scribarium/internal/domain/trace"
	"scribarium/internal/ui/paint"
)

// hand is somebody made up writing: how many millimetres a second and how hard, as the marker
// counts.
type hand struct{ quick, firm float64 }

// The two of the pictures, by the touches of the marker below. One touch is a single point.
const (
	quickTouch = 1000
	slowTouch  = 2000
	dotTouch   = 3000
)

var hands = map[int]hand{quickTouch: {62, 2300}, slowTouch: {34, 1350}}

// sampleLines are what they write, in units ten to a small letter.
func sampleLines() (out [][][2]float64) {
	const apart = 27
	for row, words := range []string{"a line of ink", "from this pen"} {
		lines, _ := scrawl.Lines(words)
		for _, l := range lines {
			for i := range l {
				l[i][1] += float64(apart * row)
			}
			out = append(out, l)
		}
	}
	return out
}

// marker reads their strokes, each touch after the last.
type marker struct{}

func (marker) Follow(bool) {}

// Traced is what the marker might have read: 400 points a second, slower at the ends of a stroke.
func (marker) Traced(touch int) (out []surface.Reading) {
	const (
		rate, mostPoints       = 400, 4000
		unit                   = 6.4 // the pixels of one
		perMillimetre          = 229 / 25.4
		wide, tall             = 1620, 2160
		eased                  = .55
		start, used, soon      = .04, .94, .45
		turns, sways           = 9, .16
		dotCount, between, all = 1210, 70 * time.Millisecond, 2 * math.Pi
	)
	if touch == dotTouch {
		return []surface.Reading{{Count: dotCount}}
	}
	from := touch / quickTouch * quickTouch
	of := hands[from]
	lines := sampleLines()
	var clock time.Duration
	for n := 0; n <= touch-from; n++ {
		line, run := lines[n], []float64{0}
		for i := 1; i < len(line); i++ {
			run = append(run, run[i-1]+math.Hypot(line[i][0]-line[i-1][0], line[i][1]-line[i-1][1])*unit)
		}
		long := run[len(run)-1]
		took := long / perMillimetre / of.quick
		steps := min(max(2, int(took*rate)), mostPoints)
		out = nil
		at := 0
		for k := range steps + 1 {
			u := float64(k) / float64(steps)
			want := long * (u - math.Sin(all*u)/all*eased)
			for at < len(run)-2 && run[at+1] < want {
				at++
			}
			p := line[at]
			if at+1 < len(line) && run[at+1] > run[at] {
				f := (want - run[at]) / (run[at+1] - run[at])
				q := line[at+1]
				p = [2]float64{p[0] + (q[0]-p[0])*f, p[1] + (q[1]-p[1])*f}
			}
			when := clock + time.Duration(took*u*float64(time.Second))
			push := of.firm * math.Pow(math.Sin(math.Pi*min(1, start+u*used)), soon) * (1 + sways*math.Sin(when.Seconds()*turns))
			out = append(out, surface.Reading{When: when, X: p[0] * unit / wide, Y: p[1] * unit / tall, Count: int(push)})
		}
		clock += time.Duration(took*float64(time.Second)) + between
	}
	return out
}

// noTrace keeps none.
type noTrace struct{}

func (noTrace) Read() (trace.Trace, error) { return nil, nil }
func (noTrace) Write(trace.Trace) error    { return nil }

// traceShots are the states of the page a pen is measured on.
func traceShots(add adds, p *paint.Painter, d *application.Desk) {
	const inX, unit = 54, 6.4
	inY := 190.
	if p.Geometry().Wide() {
		inY = 200
	}
	show := func(name string) { add(name, p.Tracing(d.Head(), d.TheTrace(), d.TraceInk())) }
	write := func(first int) {
		d.TraceTap(application.ClearsTrace)
		lines := sampleLines()
		d.WriteTrace(ink.Words{Strokes: writes(func(n *notebook.Notebook) {
			for _, l := range lines {
				scrawl.Pass(n, l, func(q [2]float64) ink.Point { return ink.Point{X: inX + q[0]*unit, Y: inY + q[1]*unit} })
			}
		})})
		for i := range lines {
			d.Traced(surface.Nib{Touch: first + i})
		}
		d.Measure()
	}
	show("trace-empty")
	write(quickTouch)
	show("trace")
	write(slowTouch)
	d.TraceTap(application.KeepsTrace)
	write(quickTouch)
	show("trace-kept")
	d.TraceTap(application.AsksTrace)
	show("trace-delete")
	d.TraceTap(application.DropsTrace)
	d.TraceTap(application.ClearsTrace)
	d.WriteTrace(ink.Words{Strokes: writes(func(n *notebook.Notebook) {
		scrawl.Pass(n, [][2]float64{{0, 0}}, func([2]float64) ink.Point { return ink.Point{X: inX * unit, Y: inY} })
	})})
	d.Traced(surface.Nib{Touch: dotTouch})
	d.Measure()
	show("trace-one-point")
	d.LeaveTrace()
}

package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/writing"
)

// Trace is where the parts of the page a pen is measured on sit. The box and what stands beside it
// or under it have their place; the rest follows from what the page has to say (Told).
type Trace struct {
	Box    image.Rectangle // with its edge
	Label  image.Point     // over the ink in it
	Write  writing.Box     // what takes ink
	Beside atlas.Column    // TitleY is its top
}

func (g *Geometry) trace() (t Trace) {
	const in, down, head, edge = 20, 44, 58, 6
	if g.Wide() {
		t.Box, t.Beside = rect(40, atlas.PageTop, 1180, 560), atlas.Column{X: 1260, Room: 860, TitleY: atlas.PageTop}
	} else {
		t.Box, t.Beside = rect(60, atlas.PageTop, 1500, 480), atlas.Column{X: 60, Room: 1500, TitleY: 650}
	}
	t.Label = t.Box.Min.Add(image.Pt(in, down))
	area := t.Box
	area.Min = area.Min.Add(image.Pt(edge, head))
	area.Max = area.Max.Sub(image.Pt(edge, edge))
	t.Write = writing.Box{Sheet: writing.Sheet{Area: area, Scale: 1}}
	return t
}

// Traced is where what the page tells of a trace sits.
type Traced struct {
	Buttons []image.Rectangle
	Asks    atlas.Column // the question they answer
	Heads   int          // the baseline of the names over the columns
	Rows    atlas.Column // from its baseline
	Step    int
	Apart   int // between the ends of two columns
	Notes   bool
	Px      int
	Chart   Chart
	Why     atlas.Column // in its place, from the foot of the rest where the page is tall
	Words   atlas.Column
	How     bool // whether the formulas stand under each other
	wide    bool
}

// Told is where these sit, for so many buttons, whether they answer a question, so many rows and
// whether the columns have names.
func (g Geometry) Told(buttons int, asks bool, rows int, named bool) (t Traced) {
	const (
		high, gap, over    = 84, 16, 58
		wideMost, tallMost = 420, 490
		most               = 3 // of the buttons
		name, first        = 52, 50
		apart              = 230
		chartHigh          = 300
	)
	at := g.Laboratory.Trace.Beside
	x, y, w := at.X, at.TitleY, at.Room
	t.wide, t.Apart, t.How, t.Px, t.Step, t.Notes = g.Wide(), apart, g.Wide(), atlas.SmallPx, 56, true
	switch {
	case buttons == 0:
	case t.wide && asks:
		t.Asks = atlas.Column{X: x, Room: w, TitleY: y + over}
		t.Buttons = atlas.Grid(rect(x, y+high+gap, w, high), buttons, 1, gap)
		y += high + gap + high
	case t.wide && buttons == most:
		t.Buttons = append(atlas.Grid(rect(x, y, w, high), most-1, 1, gap), rect(x, y+high+gap, w, high))
		y += high + gap + high
	default:
		each := min(tallMost, (w-gap*(buttons-1))/buttons)
		if buttons < most && !named {
			each = min(each, wideMost)
		}
		from := x
		if asks {
			from = x + w - buttons*(each+gap) + gap
			t.Asks = atlas.Column{X: x, Room: from - x - gap, TitleY: y + over}
		}
		for i := range buttons {
			t.Buttons = append(t.Buttons, rect(from+i*(each+gap), y, each, high))
		}
		y += high
	}
	if named {
		t.Heads = y + name
		y += first
		if t.wide {
			t.Px, t.Step, t.Notes = 36, 50, false
		}
	}
	t.Rows = atlas.Column{X: x, Room: w, TitleY: y}
	if rows > 0 {
		t.Rows.TitleY = y + name
		y += name + rows*t.Step
	}
	edge := g.edge()
	t.Words = atlas.Column{X: x, Room: w, TitleY: y}
	if t.wide {
		const lowest, air = 644, 28
		t.Chart.Box = rect(160, 800, 1060, 400)
		t.Words.TitleY = max(y+air, lowest)
		t.Why = atlas.Column{X: edge, Room: t.Chart.Box.Dx(), TitleY: t.Chart.Box.Min.Y - 20}
	} else {
		const under, air = 56, 30
		t.Chart.Box = rect(170, y+under, 1390, chartHigh)
		t.Why = atlas.Column{X: edge, Room: w, TitleY: y + air}
	}
	t.Chart.Title = atlas.Column{X: edge, Room: t.Chart.Box.Max.X - edge, TitleY: t.Chart.Box.Min.Y - 28}
	return t
}

// Under is where the words start: under the chart where the page is tall, else under what ends at y.
func (t Traced) Under(charted bool, y int) int {
	const underChart, under = 100, 64
	switch {
	case t.wide:
		return max(t.Words.TitleY, y)
	case charted:
		return t.Chart.Box.Max.Y + underChart
	}
	return max(t.Words.TitleY, y) + under
}

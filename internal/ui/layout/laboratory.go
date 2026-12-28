package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Laboratory is where the parts of the pages of this subject sit.
type Laboratory struct {
	Cards []Card
	// Buttons are those to the experiments before and after with Reset after them.
	Buttons   []image.Rectangle
	Capillary Experiment
	Flow      Experiment
	Bending   Experiment
	Soaking   Experiment
	Refused   Experiment // the same where nothing is drawn in
	Pressing  Experiment
	Colour    Experiment
	Trace     Trace
}

// Card is that of an experiment: its drawing with its name and its question under it, each in the
// middle.
type Card struct {
	Box, Art   image.Rectangle
	Name, Asks atlas.Column // X is the middle
}

// Experiment is where the parts of the page of one sit. The figures stand Step apart from the
// baseline Rows.TitleY; the warning is at Warning, which has no room where the page says it after
// the rest. Grounds is where the formulas start, each as large as Px; Along says that those of a
// line stand beside each other. Ideal has no room where it goes under the grounds, so far under
// them as its TitleY.
type Experiment struct {
	Drawing  image.Rectangle
	Settings []image.Rectangle
	Rows     atlas.Column
	Step     int
	Warning  atlas.Column
	Grounds  atlas.Column
	Px       int
	Along    bool
	Ideal    atlas.Column
	Chart    Chart
	Says     atlas.Column // in the place of the chart where there is no answer
}

// Chart is a chart's box with the place of its title.
type Chart struct {
	Title atlas.Column
	Box   image.Rectangle
}

// settingHigh is how tall a setting is with its limits under it.
const settingHigh = 108

func (g *Geometry) laboratory() {
	const buttons = 3
	g.Laboratory = Laboratory{Cards: g.cards(), Buttons: g.Along(buttons), Capillary: g.capillary(), Flow: g.flow(), Bending: g.bending(), Pressing: g.pressing(), Colour: g.colour(), Trace: g.trace()}
	g.Laboratory.Soaking, g.Laboratory.Refused = g.soaking()
}

// cards are eight of a size: in two rows where the page is wide, else in four.
func (g *Geometry) cards() (out []Card) {
	const (
		gap, overStrip     = 20, 110 // the cards reach where other pages have their buttons
		few, many          = 2, 4
		in, over, under    = 28, 26, 36
		wideLow, tallLow   = 220, 176 // what the words take of a card
		name, asks         = 58, 108  // under the drawing
		nameSide, asksSide = 24, 40
	)
	x, w := g.Across()
	across, down, low := few, many, tallLow
	if g.Wide() {
		across, down, low = many, few, wideLow
	}
	for _, b := range atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()+overStrip), across, down, gap) {
		mid := b.Min.X + b.Dx()/2
		out = append(out, Card{
			Box: b, Art: rect(b.Min.X+in, b.Min.Y+over, b.Dx()-in-in, b.Dy()-low-under),
			Name: atlas.Column{X: mid, Room: b.Dx() - nameSide, TitleY: b.Max.Y - low + name}, Asks: atlas.Column{X: mid, Room: b.Dx() - asksSide, TitleY: b.Max.Y - low + asks},
		})
	}
	return out
}

// tried is what the pages of the experiments share: the drawing, the settings in rows of so many
// from its top with a gap between them and the figures from the baseline rows.
func (g *Geometry) tried(across []int, wideGap, tallGap, rows, step int) Experiment {
	const (
		wideX, wideRoom = 1080, 1040
		tallX, tallRoom = 810, 750
		apart           = 20
	)
	if g.Wide() {
		e := Experiment{Drawing: rect(atlas.Margin, atlas.PageTop, 1000, 560), Rows: atlas.Column{X: wideX, Room: wideRoom, TitleY: rows}, Step: step, Along: true, Chart: Chart{Box: rect(130, 796, 890, 404)}}
		y := atlas.PageTop
		for _, n := range across {
			e.Settings = append(e.Settings, atlas.Grid(rect(wideX, y, wideRoom, settingHigh), n, 1, apart)...)
			y += settingHigh + wideGap
		}
		return e
	}
	const tallRows, tallStep = 806, 62
	e := Experiment{Drawing: rect(atlas.Side, atlas.PageTop, 720, 596), Rows: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: tallRows}, Step: tallStep}
	y := atlas.PageTop
	for _, n := range across {
		for range n {
			e.Settings = append(e.Settings, rect(tallX, y, tallRoom, settingHigh))
			y += settingHigh + tallGap
		}
	}
	return e
}

// settled places the rest: the grounds in a column, the ideal sentence under them; in portrait
// under the chart. A chart's title starts under the edge of the page, over the names of its scale.
func (e Experiment) settled(g *Geometry, grounds, px, chart, high, titleUp, idealDown int) Experiment {
	const tallX, tallRoom, boxX, boxWide = 830, 730, 140, 630
	e.Px = px
	if g.Wide() {
		e.Grounds, e.Ideal.TitleY = atlas.Column{X: e.Rows.X, Room: e.Rows.Room, TitleY: grounds}, idealDown
	} else {
		e.Grounds = atlas.Column{X: tallX, Room: tallRoom, TitleY: grounds}
		e.Chart.Box = rect(boxX, chart, boxWide, high)
		e.Ideal = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: chart + high + idealDown}
	}
	box := e.Chart.Box
	x := g.edge()
	e.Chart.Title = atlas.Column{X: x, Room: box.Max.X - x, TitleY: box.Min.Y - titleUp}
	return e
}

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
}

// Card is that of an experiment: its drawing with its name and its question under it or beside it.
type Card struct {
	Box, Art   image.Rectangle
	Name, Asks atlas.Column // X is the middle where the page is wide, else where the words start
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
	g.Laboratory = Laboratory{Cards: g.cards(), Buttons: g.Along(buttons), Capillary: g.capillary(), Flow: g.flow(), Bending: g.bending(), Pressing: g.pressing()}
	g.Laboratory.Soaking, g.Laboratory.Refused = g.soaking()
}

// cards has the first experiment large where the page is wide with the others two by two beside it,
// else one under another.
func (g *Geometry) cards() (out []Card) {
	const (
		gap, overStrip                = 24, 110 // the cards reach where other pages have their buttons
		first, five, two              = 660, 5, 2
		in, over, under               = 40, 36, 226
		tallOver                      = 30
		tallIn, artWide, words, aside = 40, 760, 850, 30
		nameUp, asksUp                = 124, 72 // from the card's foot
		nameRise, asksDrop            = 50, 18  // about its middle
	)
	x, w := g.Across()
	area := image.Rect(x, atlas.PageTop, x+w, g.End()+overStrip)
	if !g.Wide() {
		for _, b := range atlas.Grid(area, 1, five, gap) {
			left, mid := b.Min.X+words, b.Min.Y+b.Dy()/2
			out = append(out, Card{
				Box: b, Art: rect(b.Min.X+tallIn, b.Min.Y+tallOver, artWide, b.Dy()-tallOver-tallOver),
				Name: atlas.Column{X: left, Room: b.Dx() - words - aside, TitleY: mid - nameRise}, Asks: atlas.Column{X: left, Room: b.Dx() - words - aside, TitleY: mid + asksDrop},
			})
		}
		return out
	}
	left, right := area, area
	left.Max.X, right.Min.X = x+first, x+first+gap
	for _, b := range append([]image.Rectangle{left}, atlas.Grid(right, two, two, gap)...) {
		mid := b.Min.X + b.Dx()/2
		out = append(out, Card{
			Box: b, Art: rect(b.Min.X+in, b.Min.Y+over, b.Dx()-in-in, b.Dy()-under),
			Name: atlas.Column{X: mid, Room: b.Dx() - aside, TitleY: b.Max.Y - nameUp}, Asks: atlas.Column{X: mid, Room: b.Dx() - aside, TitleY: b.Max.Y - asksUp},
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

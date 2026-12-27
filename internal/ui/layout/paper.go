package layout

import "remarkablepro-common/ui/atlas"

// soaking is the page of ink that soaks along paper; refused is the same where nothing is drawn in:
// a few words are in the place of the figures and of the chart, so the rest stands higher.
func (g *Geometry) soaking() (e, refused Experiment) {
	const (
		wideWords, tallWords = 1000, 720
		wideHead, tallHead   = 476, 850
		tallSays             = 962
	)
	tried := func() Experiment { return g.tried([]int{2, 2}, 18, 54, 446, 64) }
	if g.Wide() {
		e, refused = tried().settled(g, 664, atlas.FigurePx, 0, 0, 30, 22), tried().settled(g, 558, atlas.FigurePx, 0, 0, 30, 22)
		refused.Rows.TitleY = wideHead
		refused.Says = atlas.Column{X: atlas.Margin, Room: wideWords, TitleY: refused.Chart.Box.Min.Y}
		return e, refused
	}
	e, refused = tried().settled(g, 1018, atlas.FigurePx, 1054, 560, 30, 104), tried().settled(g, 926, atlas.FigurePx, 962, 560, 30, 104)
	refused.Rows.TitleY = tallHead
	refused.Says = atlas.Column{X: atlas.Side, Room: tallWords, TitleY: tallSays}
	return e, refused
}

// pressing is the page of the point that presses on paper.
func (g *Geometry) pressing() Experiment {
	e := g.tried([]int{2, 1}, 18, 110, 446, 64)
	if g.Wide() {
		return e.settled(g, 664, atlas.LongPx, 0, 0, 30, 22)
	}
	return e.settled(g, 1018, atlas.LongPx, 1054, 560, 30, 104)
}

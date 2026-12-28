package paint

import (
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/ui/theme"
)

// sketchesOfBends are the drawings of how a point bends and rubs.
var sketchesOfBends = map[string]func(*sheet){
	"nib-flex": func(s *sheet) {
		s.sketchNib(-2, 1.02, 15)
		for _, side := range []float64{-1, 1} {
			atlas.Pointed(s.Canvas, sketchAt{30 * side, 42}, sketchAt{78 * side, 42}, 6, 18, theme.Pull)
		}
	},
	"tipping": func(s *sheet) {
		s.sketchShape(theme.Brass, 4, sketchAt{-112, -36}, sketchAt{60, 6}, sketchAt{60, 22}, sketchAt{-112, -12})
		s.sketchLine(5, theme.Black, sketchAt{-20, 40}, sketchAt{120, 40})
		s.sketchDisc(sketchAt{70, 18}, 19, theme.Tip, 4)
	},
	"stiffness": func(s *sheet) {
		s.sketchShape(theme.Pale, 4, sketchBox(-124, -58, 34, 100)...)
		s.sketchDashes(3, sketchAt{-90, -20}, sketchAt{106, -20})
		s.sketchLine(14, theme.Block, sketchCurve(func(k float64) sketchAt { return sketchAt{-90 + 186*k, -20 + 26*k*k*(3-k)} })...)
		atlas.Pointed(s.Canvas, sketchAt{96, -50}, sketchAt{96, 8}, 6, 20, theme.Pull)
	},
	"yield": func(s *sheet) {
		s.sketchScales()
		s.sketchLine(8, theme.Block, sketchAt{-82, 48}, sketchAt{-40, -26}, sketchAt{-20, -38}, sketchAt{34, -42})
		s.sketchDashes(4, sketchAt{34, -42}, sketchAt{-17, 48})
	},
	"friction": func(s *sheet) {
		s.sketchLine(6, theme.Black, sketchAt{-124, 44}, sketchAt{124, 44})
		s.sketchShape(theme.Block, 4, sketchBox(-42, -24, 84, 65)...)
		atlas.Pointed(s.Canvas, sketchAt{50, 4}, sketchAt{118, 4}, 7, 20, theme.Black)
		atlas.Pointed(s.Canvas, sketchAt{-50, 26}, sketchAt{-104, 26}, 7, 20, theme.Pull)
	},
	"roughness": func(s *sheet) {
		s.sketchDisc(sketchAt{18, -38}, 26, theme.Block, 4)
		var ground points
		for i, up := range []float64{0, 22, 8, 34, 12, 26, 2, 40, 18, 30, 6, 24, 14, 0} {
			ground = append(ground, sketchAt{-130 + 20*float64(i), 30 - up})
		}
		s.sketchShape(theme.Pale, 4, append(ground, sketchAt{130, 65}, sketchAt{-130, 65})...)
	},
	"pencil-mark": func(s *sheet) {
		s.sketchLine(4, theme.Black, sketchAt{-130, 52}, sketchAt{130, 52})
		for i := range 17 { // what the paper keeps of the lead
			s.Disc(-122+8.2*float64(i), 44-float64(i*7%5), float64(3+i*3%4), theme.Black)
		}
		s.sketchShape(theme.Brass, 4, sketchAt{20, 40}, sketchAt{40, -4}, sketchAt{98, -62}, sketchAt{128, -32}, sketchAt{68, 24})
		s.sketchShape(theme.Black, 3, sketchAt{20, 40}, sketchAt{30, 16}, sketchAt{46, 31})
	},
	"pencil-hardness": func(s *sheet) {
		for _, lead := range []struct {
			x     float64
			grade string
			width float64
		}{{-88, "B", 22}, {0, "HB", 12}, {88, "H", 5}} {
			s.sketchLine(lead.width, theme.Black, sketchAt{lead.x - 34, 18}, sketchAt{lead.x - 16, -50}, sketchAt{lead.x + 2, 10}, sketchAt{lead.x + 20, -50}, sketchAt{lead.x + 34, 10})
			s.sketchWord(lead.grade, int(lead.x), 62, 36, canvas.SansBold)
		}
	},
}

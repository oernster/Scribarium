package paint

import (
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/ui/theme"
)

// sketchesOfDries are the drawings of what ink does on its surface.
var sketchesOfDries = map[string]func(*sheet){
	// The same drop on bare paper, which takes it in, then on sized paper, which does not.
	"absorption": func(s *sheet) {
		s.sketchShape(theme.White, 4, sketchBox(-124, 6, 112, 52)...)
		s.sketchLiquid(4, atlas.Arc(-68, 6, 42, 180, 0)...)
		s.sketchLiquid(4, sketchDrop(-68, 6, 30, 20)...)
		s.sketchShape(theme.White, 4, sketchBox(12, 6, 112, 52)...)
		s.sketchLine(10, theme.Pale, sketchAt{16, 11}, sketchAt{120, 11})
		s.sketchLiquid(4, sketchDrop(68, 4, 30, 95)...)
	},
	// A strip of paper stands in a liquid that soaks up along it.
	"wicking": func(s *sheet) {
		s.sketchLiquid(0, sketchBox(-100, 40, 200, 25)...)
		s.sketchLine(5, theme.Black, sketchAt{-100, 20}, sketchAt{-100, 65}, sketchAt{100, 65}, sketchAt{100, 20})
		s.sketchShape(theme.White, 4, sketchBox(-34, -64, 68, 118)...)
		s.sketchLiquid(4, sketchAt{-34, 54}, sketchAt{-34, -14}, sketchAt{-20, -20}, sketchAt{-6, -12}, sketchAt{8, -21}, sketchAt{22, -13}, sketchAt{34, -18}, sketchAt{34, 54})
		atlas.Pointed(s.Canvas, sketchAt{66, 14}, sketchAt{66, -50}, 6, 20, theme.Black)
	},
	// A line with clean edges over one that runs out along the fibres.
	"feathering": func(s *sheet) {
		s.sketchLine(20, theme.Black, sketchAt{-110, -40}, sketchAt{110, -40})
		s.sketchLine(20, theme.Black, sketchAt{-110, 24}, sketchAt{110, 24})
		for i, long := range []float64{26, 14, 30, 18, 24, 32, 12, 28, 20, 30, 16} {
			x := -104 + 20*float64(i)
			lean := 9 * float64(i%3-1)
			s.sketchLine(5, theme.Black, sketchAt{x, 24}, sketchAt{x + lean, 24 - long}, sketchAt{x + lean*2, 18 - long})
			s.sketchLine(5, theme.Black, sketchAt{x + 8, 24}, sketchAt{x + 8 - lean, 28 + long}, sketchAt{x + 14 - lean, 34 + long})
		}
	},
	// The liquid goes off into the air; what coloured it stays.
	"drying": func(s *sheet) {
		s.sketchLine(6, theme.Black, sketchAt{-120, 50}, sketchAt{120, 50})
		s.sketchLiquid(4, sketchDrop(0, 47, 84, 32)...)
		s.sketchLine(9, theme.Black, sketchAt{-80, 43}, sketchAt{80, 43})
		for _, x := range []float64{-54, 0, 54} {
			wave := sketchCurve(func(k float64) sketchAt { return sketchAt{x + 9*math.Sin(2*math.Pi*k), 6 - 50*k} })
			s.sketchLine(5, theme.Strokes, wave...)
			atlas.Pointed(s.Canvas, sketchAt{x, -42}, sketchAt{x, -64}, 5, 20, theme.Strokes)
		}
	},
	// A stain from above: what coloured the drop was carried to its edge.
	"coffee-ring": func(s *sheet) {
		s.sketchDisc(sketchAt{0, 0}, 60, theme.Pale, 0)
		s.Ring(0, 0, 62, 13, theme.Black)
		for _, side := range []sketchAt{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			atlas.Pointed(s.Canvas, sketchAt{8 * side[0], 8 * side[1]}, sketchAt{44 * side[0], 44 * side[1]}, 6, 18, theme.Pull)
		}
	},
	// The colours of one spot go different ways along a strip that a liquid soaks through.
	"chromatography": func(s *sheet) {
		s.sketchLiquid(4, sketchBox(-126, -24, 30, 76)...)
		s.sketchShape(theme.White, 4, sketchBox(-110, -8, 232, 44)...)
		s.sketchDashes(3, sketchAt{-78, -8}, sketchAt{-78, 36})
		for _, spot := range []struct {
			x, r float64
			col  color.Color
		}{{-34, 14, theme.Brass}, {24, 14, theme.Pull}, {88, 14, theme.Strokes}} {
			s.sketchDisc(sketchAt{spot.x, 14}, spot.r, spot.col, 4)
		}
		atlas.Pointed(s.Canvas, sketchAt{-78, -40}, sketchAt{100, -40}, 6, 20, theme.Black)
	},
	// A dye goes into the fibre; the grains of a pigment stay on it.
	"dye-pigment": func(s *sheet) {
		s.sketchShape(theme.Block, 4, sketchBox(-122, -20, 104, 42)...)
		s.sketchShape(theme.White, 4, sketchBox(18, -20, 104, 42)...)
		for i := range 6 {
			s.sketchDisc(sketchAt{28 + 17*float64(i), -30 - 5*float64(i%2)}, 9, theme.Block, 4)
		}
		s.sketchWord("dye", -70, 58, atlas.AppNamePx, canvas.Sans)
		s.sketchWord("pigment", 68, 58, atlas.AppNamePx, canvas.Sans)
	},
	// One stroke, pale at first, then dark as it stands in the air.
	"iron-gall-darkening": func(s *sheet) {
		for i, col := range []color.Color{theme.Pale, theme.Grey, theme.Black} {
			x := -92 + 92*float64(i)
			s.sketchLine(15, col, sketchAt{x - 26, 34}, sketchAt{x - 12, -34}, sketchAt{x + 6, 26}, sketchAt{x + 24, -34})
			if i > 0 {
				atlas.Pointed(s.Canvas, sketchAt{x - 66, 56}, sketchAt{x - 26, 56}, 5, 18, theme.Black)
			}
		}
	},
	// A sheet that has grown brittle breaks.
	"acid-paper": func(s *sheet) {
		s.sketchShape(theme.White, 4, sketchAt{-112, -52}, sketchAt{-6, -52}, sketchAt{-20, -30}, sketchAt{2, -12}, sketchAt{-16, 8}, sketchAt{6, 26}, sketchAt{-10, 52}, sketchAt{-112, 52})
		s.sketchShape(theme.White, 4, sketchAt{16, -56}, sketchAt{118, -40}, sketchAt{104, 60}, sketchAt{10, 48}, sketchAt{26, 24}, sketchAt{8, 6}, sketchAt{26, -14}, sketchAt{4, -32})
		for _, y := range []float64{-28, -4, 20} {
			s.sketchLine(5, theme.Pale, sketchAt{-96, y}, sketchAt{-36, y})
			s.sketchLine(5, theme.Pale, sketchAt{44, y + 1}, sketchAt{98, y + 9})
		}
	},
}

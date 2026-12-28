package paint

import (
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/ui/theme"
)

// sketchesOfFlows are the drawings of how a liquid climbs and flows.
var sketchesOfFlows = map[string]func(*sheet){
	"capillarity": func(s *sheet) {
		s.sketchLiquid(0, sketchBox(-80, 34, 160, 31)...)
		s.sketchLine(5, theme.Black, sketchAt{-80, 14}, sketchAt{-80, 65}, sketchAt{80, 65}, sketchAt{80, 14})
		glassTube{r: 13, foot: 34, high: 76, angle: 25, top: -60, under: 18, wall: 5}.draw(s.Canvas)
		atlas.Pointed(s.Canvas, sketchAt{46, 16}, sketchAt{46, -44}, 6, 20, theme.Black)
	},
	"capillary-rise": func(s *sheet) { tubes(s.Canvas) },
	"wetting": func(s *sheet) {
		s.sketchLine(6, theme.Black, sketchAt{-130, 40}, sketchAt{130, 40})
		s.sketchLiquid(4, sketchDrop(-64, 37, 62, 28)...)
		s.sketchLiquid(4, sketchDrop(74, 37, 34, 115)...)
	},
	"contact-angle": func(s *sheet) {
		const edge, ground, angle, long, turn = 68, 41, 60, 104, 46
		s.sketchLine(6, theme.Black, sketchAt{-120, 44}, sketchAt{120, 44})
		s.sketchLiquid(4, sketchDrop(-16, ground, 84, angle)...)
		sin, cos := math.Sincos(angle * math.Pi / 180)
		s.sketchLine(6, theme.Pull, sketchAt{edge, ground}, sketchAt{edge - long*cos, ground - long*sin})
		s.sketchLine(5, theme.Pull, atlas.Arc(edge, ground, turn, 180, 180+angle)...)
		s.sketchWord("θ", 98, 24, atlas.SmallPx, canvas.SerifBold)
	},
	"surface-tension": func(s *sheet) {
		shape := points{{16, -27}, {16, -65}, {-16, -65}, {-16, -27}}
		s.sketchLiquid(4, append(shape, atlas.Arc(0, 20, 40, -118, -422)...)...)
		for _, side := range []float64{-1, 1} {
			s.sketchLine(7, theme.Black, sketchAt{18 * side, -65}, sketchAt{18 * side, -29})
			atlas.Pointed(s.Canvas, sketchAt{104 * side, 20}, sketchAt{52 * side, 20}, 6, 20, theme.Pull)
		}
	},
	"viscosity": func(s *sheet) {
		for _, y := range []float64{-52, 52} {
			s.sketchLine(7, theme.Black, sketchAt{-100, y}, sketchAt{100, y})
		}
		for i, long := range []float64{150, 112, 74, 36} {
			y := -34 + 25*float64(i)
			atlas.Pointed(s.Canvas, sketchAt{-82, y}, sketchAt{long - 82, y}, 7, 18, theme.Strokes)
		}
	},
	"shear-thinning": func(s *sheet) {
		s.sketchScales()
		s.sketchLine(8, theme.Strokes, sketchCurve(func(k float64) sketchAt { return sketchAt{-82 + 172*k, 42 - 92*math.Exp(-3.2*k)} })...)
	},
	"laminar-flow": func(s *sheet) {
		for _, y := range []float64{-56, 56} {
			s.sketchLine(7, theme.Black, sketchAt{-120, y}, sketchAt{120, y})
		}
		for i := -2; i <= 2; i++ {
			k := float64(i) / 2.6 // of the way to a wall
			y := 21 * float64(i)
			atlas.Pointed(s.Canvas, sketchAt{-96, y}, sketchAt{-96 + 186*(1-k*k), y}, 6, 18, theme.Strokes)
		}
	},
	"feed": func(s *sheet) {
		s.sketchShape(theme.Brass, 4, sketchAt{-104, -30}, sketchAt{40, -30}, sketchAt{108, 2}, sketchAt{40, 4}, sketchAt{-104, 4})
		for i := range 9 {
			short := 9 * float64(max(0, i-5))
			s.Polygon(sketchBox(-98+17*float64(i), 6, 9, 42-short), theme.Black)
		}
		s.sketchLine(6, theme.Strokes, sketchAt{-104, -13}, sketchAt{60, -13}, sketchAt{104, 2})
		atlas.Pointed(s.Canvas, sketchAt{-60, -56}, sketchAt{-110, -56}, 6, 18, theme.Pale)
		s.sketchWord("air", -21, -44, atlas.AxisPx, canvas.Sans)
	},
	"slit": func(s *sheet) { s.sketchNib(0, 1.05, 0) },
	"warm-hand": func(s *sheet) {
		s.sketchLiquid(5, sketchAt{-96, -28}, sketchAt{54, -28}, sketchAt{104, 0}, sketchAt{54, 28}, sketchAt{-96, 28})
		s.sketchShape(theme.White, 3, sketchAt{-93, -25}, sketchAt{-10, -25}, sketchAt{2, 0}, sketchAt{-10, 25}, sketchAt{-93, 25})
		s.sketchWord("air", -50, 11, atlas.AxisPx, canvas.Sans)
		for _, x := range []float64{-76, -46, -16} {
			atlas.Pointed(s.Canvas, sketchAt{x, 64}, sketchAt{x, 36}, 6, 16, theme.Pull)
		}
		s.sketchLiquid(3, sketchAt{112, 4}, sketchAt{101, 26}, sketchAt{112, 36}, sketchAt{123, 26})
	},
	"ball": func(s *sheet) { ball(s.Canvas) },
}

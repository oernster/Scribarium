package paint

import (
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/ui/theme"
)

// sketchesOfLight are the drawings of what light does to ink and of how a screen feels a pen.
var sketchesOfLight = map[string]func(*sheet){
	// The lines the light falls on have faded; those under the cover have not.
	"lightfastness": func(s *sheet) {
		s.sketchDisc(sketchAt{-84, -16}, 24, theme.Brass, 4)
		for i := range 8 {
			sin, cos := math.Sincos(float64(i) * math.Pi / 4)
			s.sketchLine(5, theme.Black, sketchAt{-84 + 31*cos, -16 + 31*sin}, sketchAt{-84 + 42*cos, -16 + 42*sin})
		}
		s.sketchShape(theme.White, 4, sketchBox(-26, -54, 150, 112)...)
		for _, y := range []float64{-28, 2, 32} {
			s.sketchLine(9, theme.Pale, sketchAt{-12, y}, sketchAt{44, y})
			s.sketchLine(9, theme.Black, sketchAt{60, y}, sketchAt{110, y})
		}
		s.sketchDashes(4, sketchAt{52, -54}, sketchAt{52, 58})
		atlas.Pointed(s.Canvas, sketchAt{-58, 20}, sketchAt{-32, 38}, 6, 18, theme.Black)
	},
	// Less light leaves a coloured liquid than comes into it.
	"absorbance": func(s *sheet) {
		s.sketchLiquid(0, sketchBox(-40, -36, 80, 92)...)
		s.sketchLine(6, theme.Black, sketchAt{-40, -58}, sketchAt{-40, 56}, sketchAt{40, 56}, sketchAt{40, -58})
		atlas.Pointed(s.Canvas, sketchAt{-126, 8}, sketchAt{-46, 8}, 22, 44, theme.Block)
		atlas.Pointed(s.Canvas, sketchAt{48, 8}, sketchAt{122, 8}, 6, 20, theme.Block)
	},
	// Loops under the screen find the pen by the coil in it.
	"emr": func(s *sheet) {
		s.sketchLine(6, theme.Black, sketchAt{-120, 30}, sketchAt{120, 30})
		for i := range 5 {
			s.Ring(-88+44*float64(i), 50, 14, 5, theme.Pull)
		}
		s.sketchShape(theme.White, 4, sketchAt{-13, -65}, sketchAt{13, -65}, sketchAt{13, 2}, sketchAt{0, 24}, sketchAt{-13, 2})
		for i := range 4 {
			y := -44 + 11*float64(i)
			s.sketchLine(6, theme.Pull, sketchAt{-18, y + 4}, sketchAt{18, y - 4})
		}
		for _, r := range []float64{34, 54} {
			s.sketchLine(4, theme.Strokes, atlas.Arc(0, 20, r, 200, 240)...)
			s.sketchLine(4, theme.Strokes, atlas.Arc(0, 20, r, 300, 340)...)
		}
	},
	// A line that is written with the places where it was read, one time after another.
	"sampling": func(s *sheet) {
		wave := func(k float64) sketchAt { return sketchAt{-112 + 224*k, -44 * math.Sin(2*math.Pi*k)} }
		s.sketchLine(5, theme.Pale, sketchCurve(wave)...)
		const reads = 8
		for i := range reads + 1 {
			s.sketchDisc(wave(float64(i)/reads), 10, theme.Pull, 4)
		}
	},
	// The line on the screen ends behind the point that writes it.
	"latency": func(s *sheet) {
		s.sketchLine(6, theme.Black, sketchAt{-124, 40}, sketchAt{124, 40})
		s.sketchLine(12, theme.Strokes, sketchAt{-112, 28}, sketchAt{-20, 28})
		s.sketchShape(theme.Brass, 4, sketchAt{64, 34}, sketchAt{70, 6}, sketchAt{104, -56}, sketchAt{126, -42}, sketchAt{88, 18})
		s.sketchLine(4, theme.Black, sketchAt{-14, -10}, sketchAt{-14, 28})
		s.sketchLine(4, theme.Black, sketchAt{60, -10}, sketchAt{60, 28})
		atlas.Pointed(s.Canvas, sketchAt{23, 0}, sketchAt{-12, 0}, 5, 16, theme.Pull)
		atlas.Pointed(s.Canvas, sketchAt{23, 0}, sketchAt{58, 0}, 5, 16, theme.Pull)
	},
	// Grains of two colours in a capsule: those that the plate over them draws up are seen.
	"electrophoretic-display": func(s *sheet) {
		for i, upper := range []color.Color{theme.White, theme.Black, theme.White} {
			x, lower := -84+84*float64(i), color.Color(theme.Black)
			sign := "+"
			if upper == lower {
				lower, sign = theme.White, "−"
			}
			s.sketchDisc(sketchAt{x, 14}, 38, theme.Pale, 5)
			for k := range 5 {
				across := x - 24 + 12*float64(k)
				rise := 6 * math.Abs(float64(k-2))
				s.sketchDisc(sketchAt{across, -8 + rise}, 7, upper, 3)
				s.sketchDisc(sketchAt{across, 36 - rise}, 7, lower, 3)
			}
			s.sketchWord(sign, int(x), -36, atlas.AxisPx, canvas.SansBold)
		}
		s.sketchLine(6, theme.Black, sketchAt{-126, -29}, sketchAt{126, -29})
		s.sketchLine(6, theme.Black, sketchAt{-126, 58}, sketchAt{126, 58})
	},
}

package paint

import (
	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/ui/theme"
)

// wedgeStylus is a stylus over a tablet with the marks it has pressed.
func wedgeStylus(d *still) []mark {
	const (
		left, right, top, foot = -98, 60, 8, 40 // the tablet
		bulge                  = 10
		half, head, tail       = 8, 14, 34 // a mark: half its width, its top and the end of its stem
		neck                   = 22
		tipX, tipY             = -34, 16 // the stylus
		endX, endY             = 72, -38
	)
	const mid = (top + foot) / 2
	d.part(from(left, top).to(right, top).bend(right+bulge, mid, right, foot).to(left, foot).bend(left-bulge+2, mid, left, top), theme.Orange, 3)
	for _, x := range []float64{-84, -60, 26, 44} {
		d.part(from(x-half, head).to(x+half, head, x, neck), theme.Black, 3)
		d.body(theme.Black, 3, from(x, neck).to(x, tail))
	}
	d.part(from(tipX, tipY).to(-18, 10, endX, endY, 58, -40, 44, -40), theme.Yellow, 3)
	return []mark{{"wedge-tipped stylus", 40, -26, false}, {"wedge-shaped mark", -60, 18, true}, {"clay tablet", 5, 30, true}}
}

// reedPen is a reed cut to a nib with a split from its tip.
func reedPen(d *still) []mark {
	const (
		tip, end   = -100, 100
		half       = 14 // of the reed's width
		cut, split = -64, -62
		knots      = 28 // how tall a knot of the reed is
	)
	d.part(from(tip, 9).to(cut, half, end, half, end, -half, -36, -half).bend(-52, -half, split, 1), theme.Yellow, 3)
	d.lines(theme.Black, 2.5, from(tip+2, 8).to(split, 8))
	for _, x := range []float64{12, 66} {
		for _, aside := range []float64{0, 6} {
			d.lines(theme.Black, 3, from(x+aside, -half).bend(x+aside+7, 0, x+aside, knots-half))
		}
	}
	return []mark{{"nib", -84, 8, false}, {"reed", 40, 0, false}, {"split", -70, 8, true}}
}

// cutQuill is a feather cut to a pen.
func cutQuill(d *still) []mark {
	const (
		tip, end    = -100, 96
		vaneFrom    = -24 // where the vane begins
		over, under = -34, 26
		barbs       = 8
		apart       = 13
	)
	vane := from(vaneFrom, -3).bend(0, over, 40, over).to(88, over, 100, -22, 92, 0, 100, 14, 84, under, 20, under).bend(-8, under-2, vaneFrom, 3)
	d.part(vane, theme.Vane, 3)
	for i := range barbs {
		x, up, down := float64(apart*i-8), -28.0, 22.0
		if i == 0 { // the vane is narrower there
			up, down = -18, 14
		}
		d.lines(theme.Black, 2, from(x, 0).to(x+16, up), from(x, 0).to(x+14, down))
	}
	d.part(from(tip, 3).to(-74, 6, end, 2, end, -2, -52, -6).bend(-64, -6, -74, 0), theme.White, 3)
	return []mark{{"nib", -86, 3, false}, {"vane", 36, -20, false}, {"calamus", -44, 0, true}}
}

// rulingPen is two jaws with ink between them and the screw that sets how far they open.
func rulingPen(d *still) []mark {
	const (
		tip          = -100
		open, close_ = 20, 9 // half the space the jaws are drawn round; where they meet the handle
		handle, end  = 12, 100
		screw        = -30
	)
	d.held(from(tip, 0).to(-62, -8, -52, 0, -62, 8), mechanisms.Ink, 0)
	for _, side := range []float64{-1, 1} {
		d.body(theme.Black, 6, from(tip, 1.5*side).bend(-60, open*side, -4, close_*side).to(16, 8*side))
	}
	d.part(square(screw-4, -26, 8, 46), theme.White, 3)
	d.part(square(screw-12, -36, 24, 12), theme.Orange, 3)
	d.part(square(handle, -9, end-handle, 18), theme.Metal, 3)
	return []mark{{"jaws", -54, -10, false}, {"adjustment screw", screw, -30, false}, {"ink", -66, 2, true}, {"handle", 56, 0, true}}
}

// technicalPen is a tube with a shaft through it into the ink.
func technicalPen(d *still) []mark {
	const (
		tip, tube    = -100, 40 // the tube and how long it stands out
		half, barrel = 17, 130
		shoulder     = -30
		weightAt     = 6
	)
	d.part(square(tip, -4, tube, 8), theme.White, 3)
	d.part(from(tip+tube, -8).to(shoulder, -half, shoulder, half, tip+tube, 8), theme.Metal, 3)
	d.held(square(shoulder, -half, barrel, half+half), mechanisms.Ink, 3)
	d.body(theme.Red, 4, from(tip-2, 0).to(weightAt+4, 0))
	d.part(square(weightAt, -10, 26, 20), theme.Red, 3)
	return []mark{{"tube", -86, -3, false}, {"ink", 66, -8, false}, {"shaft", -12, 0, true}}
}

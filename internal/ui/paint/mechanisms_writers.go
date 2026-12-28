package paint

import (
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/ui/theme"
)

// The pencils, then the balls, fibres and brushes.

// woodenPencil is a core in a casing, cut to a point.
func woodenPencil(d *still) []mark {
	const (
		tip, end   = -100, 86
		cone, half = -56, 17 // where the cone ends; half the casing's width
		lead       = 6       // half the width of a side
	)
	d.part(from(tip, 0).to(cone, -half, cone, half), theme.Orange, 3)
	d.part(from(tip, 0).to(tip+16, -lead, tip+16, lead), theme.Black, 2)
	d.part(from(cone, -half).to(end, -half, end, half, cone, half).bend(cone+6, 11, cone, lead).bend(cone+8, 0, cone, -lead).bend(cone+6, -11, cone, -half), theme.Yellow, 3)
	for _, y := range []float64{-lead, lead} {
		d.lines(theme.Black, 3, from(cone+2, y).to(end, y))
	}
	d.part(square(end, -5, 5, 10), theme.Black, 0)
	return []mark{{"core", -90, 0, false}, {"casing", 20, -10, false}, {"wood", -66, 6, true}}
}

// clutchPencil is a lead held by jaws that a cap opens.
func clutchPencil(d *still) []mark {
	const (
		tip, lead   = -100, 184 // the lead and how long it is
		half, inner = 14, 5     // the barrel's walls
		from_, end  = -72, 76
	)
	d.part(square(tip, -4, lead, 8), theme.Black, 0)
	for _, side := range []float64{-1, 1} {
		d.part(from(from_, half*side).to(end, half*side, end, inner*side, from_+20, inner*side, from_, 10*side), theme.Metal, 3)
		d.part(from(-86, 5*side).to(-66, 9*side, -20, 6*side, -20, 4*side, -86, 4*side), theme.Orange, 3)
	}
	d.part(square(end, -10, 24, 20), theme.Red, 3)
	return []mark{{"jaws", -60, -6, false}, {"eraser cap", 88, -4, false}, {"lead", -92, 0, true}, {"barrel", -34, 10, true}}
}

// The balls: where a tube begins behind its socket and half its width.
const (
	socketEnd = -62
	tubeHalf  = 15
)

// balled draws a ball in its socket with a tube behind it.
func balled(d *still) mark {
	const middle, radius, long = -88, 11, 162
	d.part(from(-86, -10).to(socketEnd, -tubeHalf, socketEnd, tubeHalf, -86, 10), theme.Metal, 3)
	d.ball(middle, 0, radius, theme.Orange, 3)
	d.part(square(socketEnd, -tubeHalf, long, tubeHalf+tubeHalf), theme.White, 3)
	d.held(square(-76, -4, 14, 8), mechanisms.Ink, 0)
	return mark{"ball", middle, -2, false}
}

// pressurisedBallpoint is ink pressed on by a gas behind a float.
func pressurisedBallpoint(d *still) []mark {
	const float, thick, half = 24, 12, 13
	ball := balled(d)
	d.held(square(socketEnd+2, -half, float-socketEnd-2, half+half), mechanisms.Ink, 0)
	d.part(square(float, -half, thick, half+half), theme.Orange, 3)
	d.held(square(float+thick+1, -half, 61, half+half), mechanisms.Air, 0)
	atlas.Pointed(d.Canvas, [2]float64{84, 0}, [2]float64{46, 0}, 7*d.line, 16, theme.Green)
	d.part(square(98, -tubeHalf, 5, tubeHalf+tubeHalf), theme.Black, 0)
	return []mark{ball, {"sliding float", float + 6, -6, false}, {"ink", -20, 4, true}, {"compressed nitrogen", 60, 8, true}}
}

// rollerball is a ball fed from thin ink that is free in its reservoir.
func rollerball(d *still) []mark {
	const (
		fins, apart = 5, 9
		wall        = -12 // between the fins and the reservoir
		end, half   = 98, 13
		waves, long = 4, 27
	)
	ball := balled(d)
	for i := range fins {
		x := float64(-54 + apart*i)
		d.lines(theme.Black, 4, from(x, -half-1).to(x, half+1))
	}
	d.held(square(socketEnd+2, -3, 52, 6), mechanisms.Ink, 0)
	d.held(square(wall, -half, end-wall, half+half), mechanisms.Air, 0)
	level := from(wall, -4)
	for i := range waves { // each begins as the one before it ends, so they go up and down by turns
		x, by := float64(wall+long*i), -9.0
		if i%2 == 1 {
			by = 1
		}
		level = level.bend(x+14, by, x+long, -4)
	}
	d.held(level.to(wall+waves*long, half, wall, half), mechanisms.Ink, 2)
	d.lines(theme.Black, 4, from(wall, -tubeHalf).to(wall, tubeHalf))
	return []mark{ball, {"feed", -36, -8, false}, {"ink", 24, 6, true}, {"reservoir", 60, tubeHalf, true}}
}

// gelPen is a gel with a follower behind it.
func gelPen(d *still) []mark {
	const (
		half, long  = 13, 92 // the gel
		follower    = 32
		thick       = 20
		streaks     = 5
		streakApart = 18
	)
	ball := balled(d)
	d.part(square(socketEnd+2, -half, long, half+half), theme.Purple, 0)
	for i := range streaks {
		x := float64(-54 + streakApart*i)
		d.lines(theme.White, 3, from(x, 6).bend(x+4, -8, x+12, -2))
	}
	d.part(from(follower, -half).to(follower+thick, -half).bend(follower+thick+8, 0, follower+thick, half).to(follower, half), theme.Yellow, 3)
	return []mark{ball, {"follower", follower + 12, -6, false}, {"gel ink", -16, 5, true}, {"reservoir", 80, tubeHalf, true}}
}

// fibreTip is a tip that draws on a core full of ink.
func fibreTip(d *still) []mark {
	const (
		end, core  = 100, -20 // the barrel; where the core begins
		half, wall = 13, 18
		fibres     = 3
	)
	d.part(from(-100, -4).to(-60, -4, -60, -7, core, -7, core, 7, -60, 7, -60, 4, -100, 4).bend(-104, 0, -100, -4), theme.Orange, 3)
	d.lines(theme.Black, 4, from(-74, -9).to(-46, -wall, end, -wall, end, wall, -46, wall, -74, 9, -74, -9))
	d.held(square(core, -half, 112, half+half), mechanisms.Ink, 3)
	for i := range fibres {
		y := float64(7*i - 7)
		d.lines(theme.Black, 2, from(core+2, y).to(90, y))
	}
	return []mark{{"tip", -88, -2, false}, {"absorbent core", 10, -4, false}, {"barrel", 40, wall, true}}
}

// inkBrush is hairs held in a handle.
func inkBrush(d *still) []mark {
	const (
		tip, root = -100, -20 // the hairs
		end, half = 92, 9     // the handle
	)
	d.part(from(tip, 0).bend(-62, -20, root, -9).to(root, 9).bend(-62, 20, tip, 0), theme.Black, 2)
	for _, y := range []float64{-6, 0, 6} {
		d.lines(theme.White, 2, from(-70, y*.8).to(root-4, y))
	}
	d.part(square(root, -half, end-root, half+half), theme.Yellow, 3)
	d.lines(theme.Black, 3, from(end, 0).bend(end+10, -10, end+8, 6))
	return []mark{{"hair", -56, -6, false}, {"handle", 44, 0, false}, {"tip", tip + 6, 0, true}}
}

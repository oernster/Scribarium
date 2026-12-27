package paint

import "scribarium/internal/ui/theme"

// The screen a pen is held to: its left side, its height each way and how thick it is.
const (
	screenAt    = -100
	screenHalf  = 40
	screenThick = 14
)

// screened draws it.
func screened(d *still) mark {
	d.part(square(screenAt, -screenHalf, screenThick, screenHalf+screenHalf), theme.Cyan, 3)
	return mark{"screen", screenAt + 7, -30, false}
}

// lightPen sees the spot that glows on a screen.
func lightPen(d *still) []mark {
	const (
		tip, end, half = -30, 70, 14 // the pen
		spot           = -70
		sensor         = -2
		bulge          = 12
	)
	d.part(from(screenAt, -screenHalf).to(-76, -screenHalf).bend(-76+bulge, 0, -76, screenHalf).to(screenAt, screenHalf), theme.Cyan, 3)
	d.part(from(spot+2, 0).to(tip, -9, tip, 9), theme.Yellow, 0)
	d.ball(spot, 0, 6, theme.Red, 2)
	d.part(square(tip, -half, end-tip, half+half), theme.Metal, 3)
	d.part(square(sensor, -7, 14, 14), theme.Orange, 3)
	d.lines(theme.Black, 4, from(sensor+14, 0).to(end, 0).bend(88, 0, 88, 18).bend(88, 34, 104, 34))
	return []mark{{"screen", -88, -30, false}, {"photosensitive component", sensor + 11, -4, false}, {"glowing spot", spot, 2, true}}
}

// passiveCapacitive is a soft tip that changes the field of a screen.
func passiveCapacitive(d *still) []mark {
	const rod, half, end, touch = -54, 11, 98, -86
	screen := screened(d)
	d.part(from(rod, -14).to(rod-8, -14).bend(touch, -14, touch, 0).bend(touch, 14, rod-8, 14).to(rod, 14), theme.Black, 3)
	d.part(square(rod, -half, end-rod, half+half), theme.Metal, 3)
	for _, side := range []float64{-1, 1} {
		d.lines(theme.Field, 4, from(touch-7, 8*side).bend(touch-7, 30*side, -66, 24*side))
	}
	return []mark{screen, {"tip", -66, -6, false}, {"field", -78, 25, true}, {"conductive rod", 20, 4, true}}
}

// activeCapacitive sends a signal of its own to a screen.
func activeCapacitive(d *still) []mark {
	const (
		tip, body, end, half = -84, -46, 100, 14
		battery, long        = 10, 56
		sensor               = -34
	)
	screen := screened(d)
	d.part(from(tip, 0).to(body, -half, body, half), theme.White, 3)
	d.part(square(body, -half, end-body, half+half), theme.White, 3)
	d.part(square(battery, -8, long, 16), theme.Green, 3)
	d.part(square(battery+long, -4, 5, 8), theme.Black, 0)
	d.part(square(sensor, -8, 28, 16), theme.Yellow, 3)
	for _, r := range []float64{14, 24} {
		d.lines(theme.Field, 4, from(-76+r*.2, -r).bend(-76-r*.3, 0, -76+r*.2, r))
	}
	return []mark{screen, {"tip sensor", sensor + 14, -4, false}, {"signal", -73.5, 18, true}, {"battery", battery + 28, 3, true}}
}

// dotCameraPen sees the dots of a paper, each a little aside from its place.
func dotCameraPen(d *still) []mark {
	const (
		paper             = 26
		down, across      = 5, 2
		stepX, stepY      = 12, 16
		aside, dot        = 2, 2.4
		point, body, half = -74, -44, 15
		camera            = -18
	)
	d.part(square(screenAt, -screenHalf, paper, screenHalf+screenHalf), theme.White, 3)
	off := func(more bool) float64 {
		if more {
			return aside
		}
		return -aside
	}
	for i := range down {
		for j := range across {
			d.Disc(float64(-93+stepX*j)+off((i+j)%3 > 0), float64(-32+stepY*i)+off((i*2+j)%3 > 0), dot+.5, theme.Black)
		}
	}
	d.part(from(point, 0).to(body, -half, 100, -half, 100, half, body, half), theme.Metal, 3)
	d.part(from(point, 10).to(point, 32, camera+2, 8), theme.Yellow, 2)
	d.part(square(camera, -2, 26, 14), theme.Red, 3)
	d.part(square(24, -8, 46, 16), theme.Green, 3)
	return []mark{{"dot pattern", -95, -30, false}, {"camera", camera + 14, 2, false}, {"what the camera sees", point + 12, 20, true}, {"electronics", 48, 3, true}}
}

// electronicPaper is capsules between electrodes, whose white and dark sides show by turns.
func electronicPaper(d *still) []mark {
	const (
		plate            = 12
		capsules, radius = 4, 24
		first, apart     = -75, 50
		grains, step     = 5, 8.5
		grain            = 4.6
		out, in          = 16, 3.4 // how far the middle grain lies from the capsule's middle; how much less the next
	)
	d.part(square(screenAt, -screenHalf, 200, plate), theme.Cyan, 3)
	d.part(square(screenAt, screenHalf-plate, 200, plate), theme.Metal, 3)
	for i := range capsules {
		x, dark := float64(first+apart*i), 1.0
		if i%2 == 0 {
			dark = -1
		}
		d.ball(x, 0, radius, theme.White, 3)
		for n := range grains {
			k := float64(n - grains/2)
			y := out - max(k, -k)*in
			d.ball(x+k*step, dark*y, grain, theme.Black, 2)
			d.ball(x+k*step, -dark*y, grain, theme.White, 2)
		}
	}
	return []mark{
		{"upper electrode", -60, -34, false}, {"titanium dioxide particles", -25, -16, false},
		{"lower electrode", -50, 34, true}, {"capsule", 75, 23, true},
	}
}

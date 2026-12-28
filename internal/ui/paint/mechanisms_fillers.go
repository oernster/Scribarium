package paint

import (
	"remarkablepro-common/ui/atlas"

	"scribarium/internal/domain/mechanisms"
	"scribarium/internal/ui/theme"
)

// The section that a nib stands in ends here; what holds the ink is behind it.
const sectionEnd = -30

// nibbed draws a metal nib and the section it stands in.
func nibbed(d *still) mark {
	const tip, shoulder, half, wall = -100, -66, 11, 13
	d.part(from(tip, 0).to(shoulder, -half, -50, -half, -50, half, shoulder, half), theme.Yellow, 3)
	d.lines(theme.Black, 2.5, from(tip+4, 0).to(shoulder-2, 0))
	d.ball(shoulder, 0, 3, theme.Black, 1)
	d.part(square(sectionEnd-22, -wall, 22, wall+wall), theme.Metal, 3)
	return mark{"nib", -80, -3, false}
}

// eyedropperFiller is an open barrel that a dropper lets ink into.
func eyedropperFiller(d *still) []mark {
	const (
		half      = 15 // of the barrel's width
		level     = 10 // how far the ink reaches
		open      = 60 // where the barrel ends
		glass     = 22 // the dropper's point
		bulb      = 62
		dropX, by = 12, 4
	)
	nib := nibbed(d)
	d.held(square(sectionEnd, -half, 74, half+half), mechanisms.Ink, 0)
	d.held(square(level, -half, open-level, half+half), mechanisms.Air, 0)
	d.lines(theme.Black, 4, from(open, -half).to(sectionEnd, -half, sectionEnd, half, open, half))
	d.part(from(glass, 2).to(bulb, -8, bulb+2, 0), theme.White, 3)
	d.part(from(bulb, -10).bend(92, -26, 100, -12).bend(102, 2, bulb+4, 4), theme.Red, 3)
	d.ball(dropX, by, 5, theme.Ink, 2)
	return []mark{nib, {"dropper", 82, -10, false}, {"ink", -10, 6, true}, {"hollow barrel", 44, half, true}}
}

// buttonFiller is a sac beside a bar that a button bends.
func buttonFiller(d *still) []mark {
	const (
		half, long   = 17, 108 // the barrel
		sacTop       = -6
		sacFoot      = 12
		sacEnd       = 48
		button, wide = 76, 14
	)
	nib := nibbed(d)
	d.part(square(sectionEnd, -half, long, half+half), theme.White, 4)
	sac := from(sectionEnd, sacTop).to(sacEnd, sacTop).bend(58, sacTop, 58, 3).bend(58, sacFoot, sacEnd, sacFoot).to(sectionEnd, sacFoot)
	d.held(sac, mechanisms.Ink, 0)
	d.lines(theme.Green, 6, append(sac, sac[0]))
	bar := from(sectionEnd+4, -13).to(20, -9, 74, -12)
	d.body(theme.Black, 9, bar)
	d.body(theme.Orange, 5, bar)
	d.part(square(button, -11, wide, 22), theme.Red, 3)
	atlas.Pointed(d.Canvas, [2]float64{102, 0}, [2]float64{button + wide, 0}, 6*d.line, 10, theme.Green)
	return []mark{nib, {"pressure bar", 10, -10, false}, {"button", button + 7, -5, false}, {"ink sac", 0, 5, true}, {"barrel", 68, half, true}}
}

// capillaryFiller is a barrel with a rolled sheet in it, whose slots hold the ink.
func capillaryFiller(d *still) []mark {
	const (
		half, long    = 17, 130 // the barrel
		slots, apart  = 4, 7
		first, inside = -13, 112
	)
	nib := nibbed(d)
	d.part(square(sectionEnd, -half, long, half+half), theme.White, 4)
	for i := range slots {
		y := float64(first + apart*i)
		d.held(square(sectionEnd+6, y, inside, apart-2), mechanisms.Ink, 0)
		d.lines(theme.Black, 2, from(sectionEnd+6, y).to(sectionEnd+6+inside, y))
	}
	d.lines(theme.Black, 2, from(sectionEnd+6, first+apart*slots).to(sectionEnd+6+inside, first+apart*slots))
	return []mark{nib, {"ink", 20, -4, false}, {"rolled plastic", -4, 8, true}, {"barrel", 70, half, true}}
}

// converter is a small piston filler that takes the place of a cartridge.
func converter(d *still) []mark {
	const (
		tubeAt, tube, half = -8, 74, 14 // the part that holds the ink
		piston, thick      = 28, 9
		knob, knobLong     = 74, 24
		threads            = 4
	)
	nib := nibbed(d)
	d.part(square(-22, -4, 14, 8), theme.Orange, 3)
	d.part(square(tubeAt, -half, tube, half+half), theme.White, 4)
	d.held(square(tubeAt+2, -half+2, piston-tubeAt-2, half+half-4), mechanisms.Ink, 0)
	d.part(square(piston, -half+2, thick, half+half-4), theme.Red, 3)
	d.part(square(piston+thick, -4, 38, 8), theme.Orange, 3)
	for i := range threads {
		x := float64(42 + 7*i)
		d.lines(theme.Black, 2, from(x, -5).to(x+4, 5))
	}
	d.part(square(knob, -11, knobLong, 22), theme.Cyan, 3)
	return []mark{nib, {"piston", piston + 4, -8, false}, {"knob", knob + 14, -6, false}, {"reservoir", 8, half, true}, {"screw", 56, 2, true}}
}

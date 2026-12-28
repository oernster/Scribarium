// Package theme is where the app's colours live: the shared module's pure hues and greys, since a
// muted shade reads as grey on the panel (NFR-COLOUR-001). Each thing coloured is named beside its
// colour. None is told by its colour alone (NFR-COLOUR-004).
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// The page's ground and its ink.
var (
	White = shared.White
	Black = shared.Black
	Grey  = shared.Grey
)

// Dated is a moment on the line of time.
var Dated = shared.Red

// Liquid is what stands or runs in a drawing; Strokes are the short lines on it that tell it from
// air, with whatever shows how it flows.
var (
	Liquid  = shared.Cyan
	Strokes = shared.Blue
)

// What the experiments' drawings are made of: a strip, where it is held and what presses it.
var (
	Strip = shared.Yellow
	Held  = shared.Red
	Press = shared.Red
)

// Hue is any of them.
type Hue = color.RGBA

// What light goes through and the light.
var (
	Dye   = shared.Blue
	Light = shared.Yellow
)

// Aged are the bars of a paper: bare, then under each of the three inks.
var Aged = [...]Hue{shared.White, shared.Red, shared.Yellow, shared.Blue}

// Now is the line of what a pen writes; Kept that of what was kept before.
var (
	Now  = shared.Blue
	Kept = shared.Red
)

// Vane is that of a feather.
var Vane = shared.Cyan

// What the drawings of the science are made of: an arrow of what pulls or pushes with whatever it
// measures, a metal, a block, the tip of a nib and what is pale beside the rest.
var (
	Pull  = shared.Red
	Brass = shared.Yellow
	Block = shared.Orange
	Tip   = shared.Red
	Pale  = shared.Idle
)

// Warned is what says that a formula no longer holds, in bold letters.
var Warned = shared.Note

// Rated fills the rounds of a session's stars.
var Rated = shared.Orange

// Grid is a thin line of a chart or between things; Mine is the reader's own point on a curve and
// Other one beside it; Bar is one of a chart of them.
var (
	Grid  = shared.Line
	Mine  = shared.Red
	Other = shared.Yellow
	Bar   = shared.Orange
)

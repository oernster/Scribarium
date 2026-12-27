package theme

import shared "remarkablepro-common/ui/theme"

// Ink in a mechanism is this with white strokes across it, air white with black dots (FR-032).
var (
	Ink        = shared.Blue
	InkStrokes = shared.White
	Air        = shared.White
	AirDots    = shared.Black
)

// What moves in a mechanism: a part of it, then a field or a wave, which is drawn as its lines.
var (
	Moves = shared.Green
	Field = shared.Red
	// Closer is the ring round a part that is shown larger.
	Closer = shared.Red
)

// Metal is what is neither ink nor air nor coloured in a still drawing.
var Metal = shared.Named("a0a0a0")

// The hues that tell the parts of a still drawing from one another; each part has its number and
// its name as well.
var (
	Red    = shared.Red
	Orange = shared.Orange
	Yellow = shared.Yellow
	Green  = shared.Green
	Cyan   = shared.Cyan
	Purple = shared.Purple
)

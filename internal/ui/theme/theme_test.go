package theme

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	shared "remarkablepro-common/ui/theme"
)

// NFR-COLOUR-001: whatever the app draws is black, white, a grey or one of the seven pure hues; no
// two parts of one drawing that lie side by side share one.
func TestOnlyPureHuesAndGreys(t *testing.T) {
	t.Parallel()
	pure := []string{"ff0000", "ff8000", "ffff00", "00ff00", "00ffff", "0000ff", "8000ff"}
	for what, of := range map[string][]color.RGBA{
		"the page": {White, Black, Grey}, "a line of time": {White, Black, Dated}, "a liquid": {White, Black, Grey, Liquid, Strokes},
		"a strip": {White, Black, Grey, Strip, Held}, "what presses it": {White, Black, Strip, Press}, "a feather": {White, Black, Vane},
		"ink": {Ink, InkStrokes}, "air": {Air, AirDots}, "what moves": {Ink, Air, Moves, Field, Black},
		"a still drawing": {White, Black, Metal, Red, Orange, Yellow, Green, Cyan, Purple, Ink},
		"a principle":     {White, Black, Pale, Liquid, Strokes, Brass, Block, Pull}, "a nib's tip": {White, Black, Brass, Tip},
		"a chart": {White, Black, Grid, Mine, Other}, "bars": {White, Black, Grid, Bar}, "a rating": {White, Black, Rated},
	} {
		var seen []string
		for _, c := range of {
			n := fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
			if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, n) || slices.Contains(seen, n) {
				t.Errorf("%s: %s is no pure hue of its own", what, n)
			}
			seen = append(seen, n)
		}
	}
}

// NFR-COLOUR-002: the words that stand on a colour are black, which reads better there than white.
func TestWordsReadOnTheirColour(t *testing.T) {
	t.Parallel()
	if shared.On(Liquid) != Black {
		t.Error("black does not read best on a liquid")
	}
}

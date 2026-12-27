package paint

import (
	"cmp"
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
)

// inOrder is what happened in the order of time.
func inOrder(of []worded.Happened) []worded.Happened {
	of = slices.Clone(of)
	slices.SortFunc(of, func(a, b worded.Happened) int { return cmp.Compare(a.At, b.At) })
	return of
}

// Words told by a source stand over its name where there is more than one.
const (
	sourceStep = 40
	toldApart  = 14
	leastPhoto = 300 // how short a photograph beside a thing's words may be
)

// stepOf is from one line of words to the next in a size.
func stepOf(px int) int {
	const more, of = 13, 10
	return px * more / of
}

// tellingHigh is how much words told take, with the name of their source.
func (s *sheet) tellingHigh(t application.OneTold, room, px int) int {
	high := len(s.Broken(t.Words, room, px, canvas.Sans))*stepOf(px) + toldApart
	if t.From != "" {
		high += sourceStep
	}
	return high
}

// tellingPx is the largest size from most to least at which room and high hold what is told.
func (s *sheet) tellingPx(of []application.OneTold, room, high, most, least int) int {
	for px := most; px > least; px -= 2 {
		all := 0
		for _, t := range of {
			all += s.tellingHigh(t, room, px)
		}
		if all <= high {
			return px
		}
	}
	return least
}

// telling writes words from the top y with the name of their source under them; it answers where
// the next start.
func (s *sheet) telling(t application.OneTold, x, y, room, px int) int {
	for _, l := range s.Broken(t.Words, room, px, canvas.Sans) {
		s.Label(l, image.Pt(x, y+px), room, px, canvas.Sans, canvas.Start)
		y += stepOf(px)
	}
	if t.From != "" {
		s.Shrunk(t.From, image.Pt(x, y+atlas.LeastPx), room, canvas.SerifItalic, canvas.Start, atlas.AxisPx, atlas.LeastPx)
		y += sourceStep
	}
	return y + toldApart
}

// cutBelow counts a part of a page as cut that ends below its foot.
func (s *sheet) cutBelow(what string, end, foot int) {
	if end > foot {
		s.Cut = append(s.Cut, what)
	}
}

// tellings writes as much of a thing's words as room holds from the top y down to foot, the most
// first and each as large as fits; it answers where they end.
func (s *sheet) tellings(of []string, x, y, room, foot, most, least int) int {
	for n := len(of) - 1; n >= 0; n-- {
		one := []application.OneTold{{Words: of[n]}}
		px := s.tellingPx(one, room, foot-y, most, least)
		if n > 0 && s.tellingHigh(one[0], room, px) > foot-y {
			continue
		}
		end := s.telling(one[0], x, y, room, px)
		s.cutBelow(of[n], end-toldApart, foot)
		return end
	}
	return y
}

package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
)

const (
	standName = 160 // what the names of light, water and time take
	standAir  = 10  // over the words of each
)

// standsHigh is how much the three lines of how an ink stands take in a size, with their heading.
func (s *sheet) standsHigh(of []application.Stand, room, px int) int {
	high := atlas.HeadBar
	for _, one := range of {
		high += standAir
		for _, t := range s.standTold(one) {
			high += s.tellingHigh(t, room-standName, px)
		}
	}
	return high
}

// standTold is what is told of one of them: that it is not known where nothing is.
func (s *sheet) standTold(of application.Stand) []application.OneTold {
	if len(of.Told) == 0 {
		return []application.OneTold{{Words: application.NotKnown}}
	}
	return of.Told
}

// standsPx is the largest size at which they stand with the first of an ink's words in high.
func (s *sheet) standsPx(of []application.Stand, room, high int, first string, most int) int {
	const from = 36
	for px := from; px > leastWords; px -= 2 {
		if s.standsHigh(of, room, px)+partsApart+s.tellingHigh(application.OneTold{Words: first}, room, most) <= high {
			return px
		}
	}
	return leastWords
}

// stands draws how an ink stands light, water and time, each on a line of its own (FR-056); it
// answers where they end.
func (s *sheet) stands(of []application.Stand, x, y, room, px int) int {
	s.Barred(image.Rect(x, y, x+room, y+atlas.HeadBar), "How it stands light, water and time")
	y += atlas.HeadBar
	for _, one := range of {
		y += standAir
		s.Label(one.Name, image.Pt(x+standAir, y+px), standName, atlas.KeyPx, canvas.SansBold, canvas.Start)
		for _, t := range s.standTold(one) {
			y = s.telling(t, x+standName, y, room-standName, px)
		}
		s.Ruled(x, x+room, y)
	}
	return y
}

// The sizes of a measured value.
const (
	valuePx, valueName, leastValue, valueNote = 42, 36, 34, 32
	valueTop, valueStep, valueUnder           = 46, 38, 22
	valueAside                                = 24
)

// measuredRow is where the parts of one value go: the lines of its name beside it and of how it
// was measured under both.
type measuredRow struct {
	name, note      []string
	valueRoom, high int
}

func (s *sheet) measuredRow(v application.MeasuredRow, room int) (r measuredRow) {
	said := v.Under
	if v.Of != "" && said != "" {
		said = v.Of + "; " + said
	} else if v.Of != "" {
		said = v.Of
	}
	r.valueRoom = s.WidthOf(v.Value, valuePx, canvas.SansBold)
	r.name = s.Broken(v.Name, room-r.valueRoom-valueAside, valueName, canvas.Sans)
	if said != "" {
		r.note = s.Broken(said, room, valueNote, canvas.Sans)
	}
	r.high = valueTop + (len(r.name)-1+len(r.note))*valueStep + valueUnder
	return r
}

// measuredHigh is how much the values take with their heading.
func (s *sheet) measuredHigh(of []application.MeasuredRow, room int) int {
	if len(of) == 0 {
		return atlas.HeadBar + noneTall
	}
	high := atlas.HeadBar
	for _, v := range of {
		high += s.measuredRow(v, room).high
	}
	return high
}

// measured draws the values under their heading, each with what it was measured at under it; it
// answers where they end.
func (s *sheet) measured(title string, of []application.MeasuredRow, x, y, room int) int {
	const noneY, nonePx = 50, 40
	s.Barred(image.Rect(x, y, x+room, y+atlas.HeadBar), title)
	y += atlas.HeadBar
	if len(of) == 0 {
		s.Label(application.NotKnown, image.Pt(x, y+noneY), room, nonePx, canvas.Sans, canvas.Start)
		return y + noneTall
	}
	for _, v := range of {
		r := s.measuredRow(v, room)
		line := y + valueTop
		s.Label(v.Value, image.Pt(x+room, line), r.valueRoom, valuePx, canvas.SansBold, canvas.End)
		for _, l := range r.name {
			s.Label(l, image.Pt(x, line), room-r.valueRoom, valueName, canvas.Sans, canvas.Start)
			line += valueStep
		}
		for _, l := range r.note {
			s.Label(l, image.Pt(x, line), room, valueNote, canvas.Sans, canvas.Start)
			line += valueStep
		}
		y += r.high
		s.Ruled(x, x+room, y)
	}
	return y
}

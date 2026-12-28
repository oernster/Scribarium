package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"scribarium/internal/application"
	"scribarium/internal/ui/theme"
)

// What the pages of this subject ask for; the comment says what a Spot's At is.
const (
	OpenSurface   = SurfacesActs + iota // the place of the surface among all
	OpenWriter                          // the place of the instrument among those told of
	FollowSurface                       // the place of the way on from a surface
	LookUpPaper                         // the makers of paper in the lookup
)

// Surfaces draws a page of the surfaces; one less than nought is that of the surface last looked
// at (FR-060).
func (p *Painter) Surfaces(h worded.Head, of application.MatterList, page int) atlas.Drawn {
	return p.listed(h, of, page, ofASurface, OpenSurface, LookUpPaper)
}

// Surface draws one surface: its photograph, its words, its measured values, what wrote on it and
// what it leads to (FR-061). says is what came of asking for its article.
func (p *Painter) Surface(h worded.Head, of application.SurfacePage, says string) atlas.Drawn {
	const wideMost, tallMost = 42, 40
	s := p.head(h)
	m := s.g.Surfaces
	ways := s.g.Leads(m.X, m.Room)
	foot := s.Over(of.Also, ways)
	photo, words := m.Photo, m.Words
	x, room, most := m.X, m.Room, tallMost
	values := words
	if s.g.Wide() {
		x, room, most = words.X, words.Room, wideMost
		photo.Max.Y = foot
	}
	wrote := s.wroteHigh(of.Wrote, room)
	measured := s.measuredHigh(of.Measured, values.Room)
	if !s.g.Wide() {
		if least := photo.Min.Y + m.Least; foot-wrote-partsApart < photo.Max.Y || least+measured > photo.Max.Y {
			photo.Max.Y = max(least, foot-wrote-partsApart)
		}
	}
	end := foot - wrote - partsApart
	if !s.g.Wide() {
		end = photo.Max.Y
	}
	y := s.tellings(of.Tellings, words.X, words.TitleY, words.Room, end-measured-partsApart, most, leastWords)
	s.cutBelow("Measured", s.measured("Measured values", of.Measured, values.X, y+partsApart/2, values.Room), end)
	y += partsApart/2 + measured + partsApart
	if !s.g.Wide() {
		y = photo.Max.Y + partsApart
	}
	s.wroteOn(of.Wrote, image.Rect(x, y, x+room, foot))
	p.pictured(s, photo, atlas.Shown{Key: ofASurface + of.Key, Held: of.Key != ""}, of.Caption, of.Under, canvas.Sans)
	s.LeadOn(of.Also, ways, FollowSurface)
	s.Footed(nil, of.Article, says)
	return s.Finish(h)
}

// The boxes of what wrote on a surface.
const (
	writerName, writerPx, leastWriter = 330, 40, 34
	writerInside, writerWords         = 20, 380
	writerSign                        = 60
	writerApart, writerAir            = 14, 30
	writerSaid                        = 38
)

func (s *sheet) writerHigh(w application.WroteOn, room, px int) int {
	const least = 2 * atlas.Finger
	return max(least, len(s.Broken(w.Words, room-writerWords-writerSign, px, canvas.Sans))*stepOf(px)+writerAir)
}

// wroteHigh is the least that what wrote on a surface takes with its heading.
func (s *sheet) wroteHigh(of []application.WroteOn, room int) int {
	if len(of) == 0 {
		return atlas.HeadBar + noneTall
	}
	high := atlas.HeadBar
	for _, w := range of {
		high += s.writerHigh(w, room, leastWords) + writerApart
	}
	return high
}

// wroteOn draws what wrote on a surface: a box for each instrument, which opens its page, with the
// words that say so. The boxes share the height there is.
func (s *sheet) wroteOn(of []application.WroteOn, r image.Rectangle) {
	const noneY, mostHigh, thick, reach = 50, 300, 5, 14
	s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar), "What wrote on it")
	y := r.Min.Y + atlas.HeadBar
	if len(of) == 0 {
		s.Label(application.NotKnown, image.Pt(r.Min.X, y+noneY), r.Dx(), writerPx, canvas.Sans, canvas.Start)
		return
	}
	px := writerSaid
	asks := func() (all int) {
		for _, w := range of {
			all += s.writerHigh(w, r.Dx(), px) + writerApart
		}
		return all
	}
	for px > leastWords && y+asks() > r.Max.Y {
		px -= 2
	}
	free := max(0, r.Max.Y-y-asks()) / len(of)
	for i, w := range of {
		y += writerApart
		high := s.writerHigh(w, r.Dx(), px)
		high = max(high, min(high+free, mostHigh))
		box := image.Rect(r.Min.X, y, r.Max.X, y+high)
		s.Card(box)
		mid := box.Min.Y + high/2
		s.about(w.Name, box.Min.X+writerInside, mid, writerName, canvas.SansBold, writerPx, leastWriter)
		s.about(w.Words, box.Min.X+writerWords, mid, box.Dx()-writerWords-writerSign, canvas.Sans, px, px)
		tip := float64(box.Max.X - writerInside)
		for _, side := range []float64{-reach, reach} {
			s.Line(tip-reach, float64(mid)+side, tip, float64(mid), thick, theme.Black)
		}
		s.Spot(box, OpenWriter, i)
		y = box.Max.Y
	}
	s.cutBelow("What wrote on it", y, r.Max.Y)
}

// about writes words in lines about the height mid.
func (s *sheet) about(words string, x, mid, room int, st canvas.Style, most, least int) {
	lines, px := s.lines(words, room, st, most, least)
	for i, l := range lines {
		s.Label(l, image.Pt(x, mid+screens.LabelDrop(px)+(i+i+1-len(lines))*stepOf(px)/2), room, px, st, canvas.Start)
	}
}

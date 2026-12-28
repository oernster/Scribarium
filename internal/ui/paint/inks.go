package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
)

// What the pages of this subject ask for; the comment says what a Spot's At is.
const (
	OpenInk   = InksActs + iota // the place of the ink among all
	FollowInk                   // the place of the way on from an ink
	LookUpInk                   // the makers of ink in the lookup
)

// The sizes of what is told of a thing.
const (
	leastWords = 34
	partsApart = 16
	noneTall   = 72 // a line that says that something is not known
)

// Inks draws a page of the inks; one less than nought is that of the ink last looked at (FR-055).
func (p *Painter) Inks(h worded.Head, of application.MatterList, page int) atlas.Drawn {
	return p.listed(h, of, page, ofAnInk, OpenInk, LookUpInk)
}

// listed draws a page of the inks or of the surfaces, two groups on each.
func (p *Painter) listed(h worded.Head, of application.MatterList, page int, kept string, see, makers atlas.Act) atlas.Drawn {
	const groups = 2
	s := p.head(h)
	place := atlas.PlaceIn(len(of.Groups), groups, page, of.Chosen)
	shown := of.Groups[place.From:place.To]
	var counts []int
	for _, g := range shown {
		counts = append(counts, len(g.Cards))
	}
	at := s.g.Listed(counts...)
	var photographs []atlas.Shown
	for i, g := range shown {
		s.Barred(at.Bars[i], g.Name)
		for j, c := range g.Cards {
			photographs = append(photographs, s.matterCard(c, at.Cells[i][j], kept, see))
		}
	}
	s.Photographs(p.photographs, true, false, photographs...)
	s.Turning(place, atlas.Button{Label: of.Makers, Act: makers})
	return s.Finish(h)
}

// matterCard draws the card of one but for its photograph, which it answers.
func (s *sheet) matterCard(c application.MatterCard, r image.Rectangle, kept string, see atlas.Act) atlas.Shown {
	const (
		inside, words            = 10, 142 // words is what they take under the photograph
		namePx, leastName, step  = 38, 34, 38
		oneY, twoY, notePx, note = 96, 104, 32, 16
	)
	s.Card(r)
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-inside-inside
	name, px := s.lines(c.Name, room, canvas.SansBold, namePx, leastName)
	y := r.Max.Y - twoY
	if len(name) == 1 {
		y = r.Max.Y - oneY
	}
	if c.Shows == "" {
		y += step / 2
	}
	for i, l := range name {
		s.Label(l, image.Pt(mid, y+i*step), room, px, canvas.SansBold, canvas.Middle)
	}
	if c.Shows != "" {
		s.Shrunk(c.Shows, image.Pt(mid, r.Max.Y-note), room, canvas.Sans, canvas.Middle, notePx, atlas.LeastPx)
	}
	s.Spot(r, see, c.At)
	return atlas.Shown{Key: kept + c.Key, Held: c.Key != "", Box: image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, r.Max.Y-words), Otherwise: s.noPhotograph}
}

// noPhotograph says that none is held (FR-062).
func (s *sheet) noPhotograph(r image.Rectangle) {
	s.Without(application.NoPhotograph, application.NoPhotograph, r)
}

// Ink draws one ink: its photograph and its words, how it stands light, water and time, its
// measured values and what it leads to (FR-056). says is what came of asking for its article.
func (p *Painter) Ink(h worded.Head, of application.InkPage, says string) atlas.Drawn {
	const most = 38
	s := p.head(h)
	m := s.g.Inks
	ways := s.g.Leads(m.X, m.Room)
	foot := s.Over(of.Also, ways)
	photo, words := m.Photo, m.Words
	if s.g.Wide() {
		measured := s.measuredHigh(of.Measured, photo.Dx())
		photo.Max.Y = foot - partsApart - measured
		s.cutBelow("Photograph", photo.Min.Y+leastPhoto, photo.Max.Y)
		s.measured("Measured", of.Measured, photo.Min.X, photo.Max.Y+partsApart, photo.Dx())
		px := s.standsPx(of.Stands[:], words.Room, foot-photo.Min.Y, of.Tellings[0], most)
		high := s.standsHigh(of.Stands[:], words.Room, px)
		end := s.tellings(of.Tellings, words.X, words.TitleY, words.Room, foot-high-partsApart, most, leastWords)
		s.cutBelow("Stands", s.stands(of.Stands[:], words.X, end+partsApart/2, words.Room, px), foot)
	} else {
		measured := s.measuredHigh(of.Measured, m.Room)
		high := s.standsHigh(of.Stands[:], m.Room, most)
		photo.Max.Y = max(photo.Min.Y+m.Least, foot-measured-high-partsApart-partsApart)
		s.tellings(of.Tellings, words.X, words.TitleY, words.Room, photo.Max.Y, most, leastWords)
		s.stands(of.Stands[:], m.X, photo.Max.Y+partsApart, m.Room, most)
		s.cutBelow("Measured", s.measured("Measured", of.Measured, m.X, photo.Max.Y+partsApart+high+partsApart, m.Room), foot)
	}
	p.pictured(s, photo, atlas.Shown{Key: ofAnInk + of.Key, Held: of.Key != ""}, of.Caption, application.TrueColour, canvas.SerifItalic)
	s.LeadOn(of.Also, ways, FollowInk)
	s.Footed(nil, of.Article, says)
	return s.Finish(h)
}

// pictured draws a photograph in its box over what is on it and a line in a hand of its own,
// either of which may be empty.
func (p *Painter) pictured(s *sheet, box image.Rectangle, of atlas.Shown, caption, under string, hand canvas.Style) {
	const (
		inside, px, least, step = 12, 34, 30, 38
		foot                    = 16
	)
	s.Card(box)
	x, room := box.Min.X+box.Dx()/2, box.Dx()-inside-inside
	y := box.Max.Y - foot
	write := func(words string, st canvas.Style) {
		if words == "" {
			return
		}
		lines, size := s.lines(words, room, st, px, least)
		for i := len(lines) - 1; i >= 0; i-- {
			s.Label(lines[i], image.Pt(x, y), room, size, st, canvas.Middle)
			y -= step
		}
	}
	write(under, hand)
	write(caption, canvas.SansBold)
	of.Box, of.Otherwise = image.Rect(box.Min.X+inside, box.Min.Y+inside, box.Max.X-inside, y), s.noPhotograph
	s.Photographs(p.photographs, false, false, of)
}

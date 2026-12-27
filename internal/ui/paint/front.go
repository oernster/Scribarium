package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/theme"
)

// Front draws the front page: the object of the day (FR-019) and a tile for each subject with a
// drawing of its own (FR-001).
func (p *Painter) Front(of application.FrontPage) atlas.Drawn {
	const edge, namePx, underPx, nameAside, underAside = 4, 50, 34, 20, 14
	s := p.over(p.HeadedOver(p.Name(), application.Subtitle))
	p.day(s, of.Day)
	for i, subject := range application.Subjects {
		t := s.g.Front[i]
		s.Panel(t.Box, 0, edge, theme.White, theme.Black)
		switch subject {
		case application.Collection:
			p.collectionTile(s, t.Art, of.Objects)
		case application.Mechanisms:
			s.mechanismsTile(t.Art, of.Mechanisms)
		case application.Timeline:
			s.timelineTile(t.Art, of.Years)
		case application.Makers:
			p.makersTile(s, t.Art, of.Faces)
		case application.Inks:
			p.inksTile(s, t.Art, of.Written)
		case application.Surfaces:
			p.surfacesTile(s, t.Art, of.Writing)
		case application.Science:
			s.scienceTile(t.Art)
		case application.Laboratory:
			s.laboratoryTile(t.Art)
		case application.MyDesk:
			s.myDeskTile(t.Art)
		}
		mid := t.Box.Min.X + t.Box.Dx()/2
		s.Label(subject.String(), image.Pt(mid, t.NameY), t.Box.Dx()-nameAside, namePx, canvas.SansBold, canvas.Middle)
		s.Label(of.Under[i], image.Pt(mid, t.UnderY), t.Box.Dx()-underAside, underPx, canvas.Sans, canvas.Middle)
		s.Spot(t.Box, atlas.Open, i)
	}
	return s.Along(atlas.Contents, atlas.Find, atlas.Bookmarks)
}

// lines are words in one line as large as fits, else in more of the least size.
func (s *sheet) lines(words string, room int, st canvas.Style, most, least int) (out []string, px int) {
	px = s.Fitting(words, room, st, most, least)
	return s.Broken(words, room, px, st), px
}

// day draws the object of the day in its box, all of which opens its page.
func (p *Painter) day(s *sheet, of application.DayTile) {
	const (
		headingPx, namePx, leastName = 42, 54, 42
		fromPx, leastFrom            = 36, 34
	)
	at := s.g.Day
	a := canvas.Start
	if at.Under {
		a = canvas.Middle
	}
	s.Card(at.Box)
	s.Label(application.DayHeading, image.Pt(at.Heading.X, at.Heading.TitleY), at.Heading.Room, headingPx, canvas.SansBold, a)
	if of.ID == "" {
		return
	}
	var w dayWords
	w.name, w.nameIn = s.lines(of.Name, at.Name.Room, canvas.SerifBold, namePx, leastName)
	w.from, w.fromIn = s.lines(of.Date+", "+of.Museum, at.From.Room, canvas.Sans, fromPx, leastFrom)
	w.told = of.Told
	photo := s.dayUnder
	if !at.Under {
		photo = s.dayBeside
	}
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.ID, Held: true, Box: photo(w)})
	s.Spot(at.Box, SeeDay, 0)
}

// dayWords are the words of the object of the day in their lines.
type dayWords struct {
	name, from     []string
	nameIn, fromIn int
	told           string
}

// How the sentence of the object of the day is drawn.
const (
	dayPx    = 36
	dayStep  = 46
	dayClose = 41 // of a long one
)

// dayUnder draws them under the photograph and answers where that is: where a name or a date takes
// a second line, the photograph gives up its room.
func (s *sheet) dayUnder(w dayWords) image.Rectangle {
	const nameStep, fromStep, most = 48, 40, 5
	at := s.g.Day
	fromUp := (len(w.from) - 1) * fromStep
	nameUp := fromUp + (len(w.name)-1)*nameStep
	at.Photo.Max.Y -= nameUp
	for i, l := range w.name {
		s.Label(l, image.Pt(at.Name.X, at.Name.TitleY-nameUp+i*nameStep), at.Name.Room, w.nameIn, canvas.SerifBold, canvas.Middle)
	}
	for i, l := range w.from {
		s.Label(l, image.Pt(at.From.X, at.From.TitleY-fromUp+i*fromStep), at.From.Room, w.fromIn, canvas.Sans, canvas.Middle)
	}
	s.Para(w.told, image.Pt(at.Told.X, at.Told.TitleY), at.Told.Room, most, dayPx, dayStep)
	return at.Photo
}

// dayBeside draws them beside the photograph, one under another.
func (s *sheet) dayBeside(w dayWords) image.Rectangle {
	const nameOver, fromStep, toFrom, toTold = 12, 44, 60, 70
	at := s.g.Day
	y, nameStep := at.Name.TitleY, w.nameIn+nameOver
	for i, l := range w.name {
		s.Label(l, image.Pt(at.Name.X, y+i*nameStep), at.Name.Room, w.nameIn, canvas.SerifBold, canvas.Start)
	}
	y += (len(w.name)-1)*nameStep + toFrom
	for i, l := range w.from {
		s.Label(l, image.Pt(at.From.X, y+i*fromStep), at.From.Room, w.fromIn, canvas.Sans, canvas.Start)
	}
	y += (len(w.from)-1)*fromStep + toTold
	px, step := dayPx, dayStep
	ends := func() int { return y + (len(s.Broken(w.told, at.Told.Room, px, canvas.Sans))-1)*step }
	if ends() > at.Photo.Max.Y {
		px, step = atlas.AxisPx, dayClose
	}
	if ends() <= at.Photo.Max.Y { // else its name fills the box; its page tells the rest
		s.Para(w.told, image.Pt(at.Told.X, y), at.Told.Room, 1+(at.Photo.Max.Y-y)/step, px, step)
	}
	return at.Photo
}

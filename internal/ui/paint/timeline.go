package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/theme"
)

// What the pages of this subject ask for; the comment says what a Spot's At is.
const (
	LayOut       = TimelineActs + iota // ByPlace or ByEvent
	ChooseLine                         // the place of the line of time
	OpenMoment                         // the place of the moment among all
	FollowMoment                       // the place of the way on from a moment
)

// What a line of time stands for: a part of the world or a sort of event.
const (
	ByPlace = iota
	ByEvent
)

// Timeline draws the lines of time over a page of the moments; a page less than nought is the one
// that has the moment last looked at (FR-040, FR-041).
func (p *Painter) Timeline(h worded.Head, of application.TimelinePage, page int) atlas.Drawn {
	s := p.head(h)
	place := s.Times(p.times(of), of.Times, page, ChooseLine, OpenMoment)
	s.Turning(place, atlas.Button{Label: "By place", Act: LayOut, At: ByPlace}, atlas.Button{Label: "By event", Act: LayOut, At: ByEvent})
	return s.Finish(h)
}

// times is where the lines of time and the list of a page sit.
func (p *Painter) times(of application.TimelinePage) atlas.Times {
	if of.ByEvent {
		return p.g.Timeline.ByEvent
	}
	return p.g.Timeline.ByPlace
}

// FirstListed is the place among all the moments of the first on a page of the list.
func (p *Painter) FirstListed(of application.TimelinePage, page int) int {
	return p.times(of).FirstOn(of.Times, page)
}

// Moment draws one moment: its photograph or what was near to it in time, its words beside that
// and where it stands among the others over what it leads to (FR-042). says is what came of asking
// for its article.
func (p *Painter) Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn {
	s := p.head(h)
	m := s.g.Timeline.Moment
	ways := s.g.Leads(m.X, m.Room)
	stands, foot := m.Ends(s.Over(of.Also, ways))
	photo := of.Key != ""
	c := m.Beside(photo)
	left := m.Near
	if photo {
		left = m.Photo
	}
	left.Max.Y = foot
	y := s.dated(of, c)
	if len(of.Days) > 0 {
		y = s.days(of.Days, c, y)
	}
	right := image.Rect(c.X, y, c.X+c.Room, foot)
	switch {
	case photo:
		p.momentPicture(s, of, left)
		s.momentTold(of, right, m.Large)
	case of.TwoDates: // the words of both sources need the room
		s.momentTold(of, left, m.Large)
		s.near(of.Near, right)
	default:
		s.near(of.Near, left)
		s.momentTold(of, right, m.Large)
	}
	s.among(of, stands)
	s.LeadOn(of.Also, ways, FollowMoment)
	s.Footed(nil, of.Article, says)
	return s.Finish(h)
}

// momentPicture draws what shows a moment over what it is, white on black.
func (p *Painter) momentPicture(s *sheet, of application.MomentPage, box image.Rectangle) {
	const inside, bar, px, up = 12, 62, 36, 20
	s.Card(box)
	name := image.Rect(box.Min.X, box.Max.Y-bar, box.Max.X, box.Max.Y)
	s.Fill(name, theme.Black)
	s.Say(of.Caption, image.Pt(box.Min.X+box.Dx()/2, box.Max.Y-up), s.Fitting(of.Caption, box.Dx()-inside-inside, canvas.SansBold, px, atlas.LeastPx), canvas.SansBold, theme.White, canvas.Middle)
	box.Max.Y = name.Min.Y
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: ofAMoment + of.Key, Held: true, Box: box.Inset(inside)})
}

// dated writes when a moment was with what sort of event it is and where; it answers where the
// next part starts.
func (s *sheet) dated(of application.MomentPage, c atlas.Column) int {
	const px, least, sortPx, placePx, leastPlace, beside = 72, 44, 42, 42, 34, 30
	sort := s.WidthOf(of.Sort, sortPx, canvas.SerifItalic) + beside
	end := s.Shrunk(of.Date, image.Pt(c.X, layout.DateY), c.Room-sort, canvas.SerifBold, canvas.Start, px, least)
	s.Label(of.Sort, image.Pt(end+beside, layout.SortY), sort, sortPx, canvas.SerifItalic, canvas.Start)
	s.Shrunk(of.Place, image.Pt(c.X, layout.PlaceY), c.Room, canvas.Sans, canvas.Start, placePx, leastPlace)
	return c.TitleY
}

// days draws the two days of a patent, each in its own box (FR-044).
func (s *sheet) days(of []application.PatentDay, c atlas.Column, y int) int {
	const (
		toBox, high, apart, inside    = 18, 178, 20, 22
		nameY, whenY, whatY           = 48, 108, 156
		namePx, whenPx, whatPx, under = 38, 54, 34, 48
		leastWhen                     = 40
	)
	s.Barred(image.Rect(c.X, y, c.X+c.Room, y+atlas.HeadBar), application.TwoPatentDays)
	y += atlas.HeadBar + toBox
	across, down := len(of), 1
	if s.g.Timeline.Moment.Upright {
		across, down = 1, len(of)
	}
	foot := y + down*high + (down-1)*apart
	for i, box := range atlas.Grid(image.Rect(c.X, y, c.X+c.Room, foot), across, down, apart) {
		s.Card(box)
		x, room := box.Min.X+inside, box.Dx()-inside-inside
		s.Label(of[i].Name, image.Pt(x, box.Min.Y+nameY), room, namePx, canvas.SansBold, canvas.Start)
		s.Shrunk(of[i].When, image.Pt(x, box.Min.Y+whenY), room, canvas.SerifBold, canvas.Start, whenPx, leastWhen)
		s.Label(of[i].What, image.Pt(x, box.Min.Y+whatY), room, whatPx, canvas.Sans, canvas.Start)
	}
	s.Shrunk(application.NoInvention, image.Pt(c.X, foot+under), c.Room, canvas.Sans, canvas.Start, namePx, whatPx)
	return foot + under + inside
}

// momentTold writes the words of a moment in its box, those of each source under its date where two
// differ (FR-043) and over its name where there are more.
func (s *sheet) momentTold(of application.MomentPage, box image.Rectangle, large int) {
	const toWords, datePx, dateStep = 12, 42, 56
	x, y, room := box.Min.X, box.Min.Y, box.Dx()
	if of.TwoDates {
		s.Barred(image.Rect(x, y, box.Max.X, y+atlas.HeadBar), application.TwoDates)
		y += atlas.HeadBar
	}
	y += toWords
	dates := 0
	for _, t := range of.Told {
		if t.Date != "" {
			dates += dateStep
		}
	}
	px := s.tellingPx(of.Told, room, box.Max.Y-y-dates, large, leastWords)
	for _, t := range of.Told {
		if t.Date != "" {
			s.Label(t.Date, image.Pt(x, y+datePx), room, datePx, canvas.SansBold, canvas.Start)
			y += dateStep
		}
		y = s.telling(t, x, y, room, px)
	}
	s.cutBelow(of.Told[len(of.Told)-1].Words, y-toldApart, box.Max.Y)
}

// among draws the line of time with a mark for each moment and a disc on this one.
func (s *sheet) among(of application.MomentPage, y int) {
	const px, reach, wide, round = 38, 22, 4, 15
	m := s.g.Timeline.Moment
	line := m.Among(y)
	s.Label(of.Stands, image.Pt(m.X, y), m.Room, px, canvas.SansBold, canvas.Start)
	s.Label("One step is", image.Pt(m.X, line.StepY), line.Box.Min.X-m.X, atlas.LeastPx, canvas.Sans, canvas.Start)
	s.Paced(line, of.Pace)
	mid := line.Box.Min.Y + line.Box.Dy()/2
	s.Marked(line, of.Pace, of.Years, mid, reach, wide)
	s.Disced(line, of.Pace, of.Year, mid, round)
}

// near lists the moments about one in time, in their order, as many as the box holds: the date of
// each and what sort of event it was over what that was.
func (s *sheet) near(of []worded.Happened, box image.Rectangle) {
	const (
		least, dateY, toLabel, labelStep  = 134, 42, 12, 40
		datePx, leastDate, sortPx, beside = 38, 30, 34, 20
		labelPx, leastLabel               = 36, 34
	)
	s.Barred(image.Rect(box.Min.X, box.Min.Y, box.Max.X, box.Min.Y+atlas.HeadBar), "Nearest in time")
	box.Min.Y += atlas.HeadBar
	n := min(len(of), box.Dy()/least)
	rows := inOrder(of[:n])
	for i, cell := range atlas.Grid(box, 1, n, 0) {
		row := rows[i]
		name, px := s.lines(row.Label, cell.Dx(), canvas.SansBold, labelPx, leastLabel)
		y := cell.Min.Y + (cell.Dy()-dateY-toLabel-len(name)*labelStep)/2 + dateY
		sort := s.WidthOf(row.Sort, sortPx, canvas.SerifItalic)
		s.Shrunk(row.Date, image.Pt(cell.Min.X, y), cell.Dx()-sort-beside, canvas.Sans, canvas.Start, datePx, leastDate)
		s.Label(row.Sort, image.Pt(cell.Max.X, y), sort, sortPx, canvas.SerifItalic, canvas.End)
		for j, l := range name {
			s.Label(l, image.Pt(cell.Min.X, y+(j+1)*labelStep+toLabel/2), cell.Dx(), px, canvas.SansBold, canvas.Start)
		}
		s.Spot(cell, OpenMoment, row.At)
		s.Ruled(cell.Min.X, cell.Max.X, cell.Max.Y)
	}
}

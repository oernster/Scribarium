package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
)

// noObjectOfIt stands under what shows a kind that no object is held of (FR-022).
const noObjectOfIt = "no museum object of this kind here"

// Kind draws one kind of instrument (FR-021). says is what came of asking for its article, empty
// for nothing.
func (p *Painter) Kind(h worded.Head, of application.KindPage, says string) atlas.Drawn {
	const (
		factsDown, rowDown = 16, 14 // from the facts to the words; from the photograph to the row
		wordsDown          = 19     // from the words to the row
	)
	s, at := p.head(h), p.g.Collection.Kind
	foot := s.Over(of.Also, at.Leads)
	least := 0
	if len(of.Others) > 0 {
		least = at.Least
	}
	wordsFoot, y := foot, 0
	if at.Beside {
		at.Photo.Max.Y = min(at.Photo.Max.Y, foot-least-rowDown)
		y = at.Photo.Max.Y + rowDown
	} else { // the photograph gives up what the first sentence is short of
		wordsFoot -= least
		first := at.Facts
		first.TitleY += s.FactsTall(of.Facts, at.Facts, at.Label, at.Gap) + factsDown
		short := max(0, s.FlowEnd([]atlas.Said{{Words: of.Words[0]}}, atlas.Flow{Beside: first, Foot: wordsFoot}, toldPx)-wordsFoot)
		at.Photo.Max.Y -= short
		at.Facts.TitleY -= short
	}
	if of.Shown.ID != "" {
		p.kindShown(s, at.Photo, of.Shown)
	} else {
		p.kindLike(s, at.Photo, of.Like)
	}
	words := at.Facts
	words.TitleY = s.Facts(of.Facts, at.Facts, at.Label, at.Gap) + factsDown
	end := s.told(of.Words, words, wordsFoot)
	if !at.Beside {
		y = end + wordsDown
	}
	if len(of.Others) > 0 {
		p.kindOthers(s, image.Rect(at.Row.X, y, at.Row.X+at.Row.Room, foot), of)
	}
	s.LeadOn(of.Also, at.Leads, CollectionWay)
	s.Footed(listOf(of.All, application.OfAKind), of.Reads, says)
	return s.toList(h)
}

const toldPx = atlas.SmallPx // of the words about a kind

// told draws the first of some sentences as one passage, as many whole ones as stand over foot; it
// answers where they end.
func (s *sheet) told(sentences []string, at atlas.Column, foot int) int {
	const least = atlas.AxisPx
	first := func(n int) []atlas.Said { return []atlas.Said{{Words: strings.Join(sentences[:n], " ")}} }
	n, f := len(sentences), atlas.Flow{Beside: at, Foot: foot}
	for n > 1 && s.FlowEnd(first(n), f, toldPx) > foot {
		n--
	}
	return s.Flowed(first(n), f, toldPx, least)
}

// kindShown draws the object that stands for a kind over its name, its museum and its date; a tap
// on it opens it.
func (p *Painter) kindShown(s *sheet, r image.Rectangle, of application.ObjectCard) {
	const (
		inside, down, aside = 14, 12, 12 // from the edges to the photograph and to the words
		namePx, px          = atlas.KeyPx, atlas.AxisPx
		nameStep, step      = 42, 38
		most                = 2
		lastUp, over        = 16, 40 // under the last line; from the photograph to the name
		noticeStep          = 40
	)
	s.Card(r)
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-aside-aside
	name, size := s.InLines(of.Name, room, namePx, atlas.AppNamePx, 1)
	if len(name) > 1 {
		if name, size = s.InLines(of.Name, room, namePx, atlas.LeastPx, most); len(name) > most {
			name, size = s.InLines(of.Short, room, namePx, atlas.LeastPx, most)
		}
	}
	from := of.Museum + ", " + of.Date
	if of.Date == application.NotKnown {
		from = of.Museum + ", date " + of.Date
	}
	fromPx := s.Fitting(from, room, canvas.Sans, px, atlas.LeastPx)
	lines := s.Broken(from, room, fromPx, canvas.Sans)
	wide := s.NoticeWide(of.Notice)
	y := r.Max.Y - lastUp - (len(lines)-1)*step
	for i, l := range lines {
		s.Label(l, image.Pt(mid, y+i*step), room, fromPx, canvas.Sans, canvas.Middle)
	}
	y -= step
	if wide > 0 {
		s.Notice(of.Notice, image.Pt(mid-wide/2, y))
		y -= noticeStep
	}
	y -= (len(name) - 1) * nameStep
	for i, l := range name {
		s.Label(l, image.Pt(mid, y+i*nameStep), room, size, canvas.SansBold, canvas.Middle)
	}
	photo := image.Rect(r.Min.X+inside, r.Min.Y+down, r.Max.X-inside, y-over)
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.ID, Held: true, Box: photo})
	s.Spot(r, CollectionObject, of.At)
}

// kindLike draws what shows a kind of which no object is held over what that is (FR-022).
func (p *Painter) kindLike(s *sheet, r image.Rectangle, of application.Likeness) {
	const inside, lastUp, step, over, aside = 14, 16, 42, 40, 12
	s.Card(r)
	mid, room, y := r.Min.X+r.Dx()/2, r.Dx()-aside-aside, r.Max.Y-lastUp
	s.Label(noObjectOfIt, image.Pt(mid, y), room, atlas.LeastPx, canvas.Sans, canvas.Middle)
	if of.Shows != "" {
		y -= step
		s.Label(of.Shows, image.Pt(mid, y), room, atlas.AxisPx, canvas.SansBold, canvas.Middle)
	}
	p.likeness(s, image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, y-over), of, false)
}

// kindOthers draws some of the other objects of a kind in a row under a heading, each over its date
// as its museum writes it.
func (p *Painter) kindOthers(s *sheet, r image.Rectangle, page application.KindPage) {
	const (
		headDown, boxDown  = 40, 58
		gap, inside, aside = 14, 8, 6
		lastUp, step       = 14, 34 // under the last line of a date; from line to line
		over               = 36     // from the photograph to the date
		noticeStep         = 40
		px, most           = atlas.AppNamePx, 3 // lines of a date
		fewest             = 3                  // cards are no wider than so many side by side
	)
	s.Label(page.Here, image.Pt(r.Min.X, r.Min.Y+headDown), r.Dx(), atlas.KeyPx, canvas.SansBold, canvas.Start)
	r.Min.Y += boxDown
	var some []application.ObjectCard
	var dates [][]string
	each := 0
	for n := min(len(page.Others), s.g.Collection.Kind.Most); n > 0; n-- { // fewer where a date takes more lines
		some, dates, each = worded.Spread(page.Others, n), nil, (r.Dx()-(max(n, fewest)-1)*gap)/max(n, fewest)
		lines := 0
		for _, o := range some {
			dates = append(dates, s.Broken(o.Date, each-aside-aside, s.Fitting(o.Date, each-aside-aside, canvas.Sans, px, atlas.LeastPx), canvas.Sans))
			lines = max(lines, len(dates[len(dates)-1]))
		}
		if lines <= most {
			break
		}
	}
	var photos []atlas.Shown
	for i, o := range some {
		box := image.Rect(r.Min.X+i*(each+gap), r.Min.Y, r.Min.X+i*(each+gap)+each, r.Max.Y)
		mid, y := box.Min.X+each/2, box.Max.Y-lastUp-(len(dates[i])-1)*step
		s.Card(box)
		size := s.Fitting(o.Date, each-aside-aside, canvas.Sans, px, atlas.LeastPx)
		for n, l := range dates[i] {
			s.Label(l, image.Pt(mid, y+n*step), each-aside-aside, size, canvas.Sans, canvas.Middle)
		}
		if o.Notice != "" {
			y -= noticeStep
			s.Notice(o.Notice, image.Pt(mid-s.NoticeWide(o.Notice)/2, y))
		}
		photos = append(photos, atlas.Shown{Key: o.ID, Held: true, Box: image.Rect(box.Min.X+inside, box.Min.Y+inside, box.Max.X-inside, y-over)})
		s.Spot(box, CollectionObject, o.At)
	}
	s.Photographs(p.photographs, true, false, photos...)
}

package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/theme"
)

// What a tap on the makers asks for, by the place of what it opens among those on the page.
const (
	OpenMaker       = MakersActs + iota // among all of them
	OpenMade                            // an object of the maker showing
	OpenTheirMoment                     // a moment the maker has a part in
	MakerLeadsOn                        // the place among the pages the maker leads to
	OpenLookup                          // the lookup
	OpenLooked                          // a maker in the lookup's list
	PickCraft                           // a craft
	ChooseCountry                       // the choice of a country
	PickCountry                         // one of those; the first is all of them
	AnyCountry                          // every country again
	BackToLookup                        // the lookup as it was
	OpenNear                            // a firm founded near then
	LookedLeadsOn                       // the place among the pages a maker of the lookup leads to
)

// ofTheirOwn is what stands before the ID in the key of the picture of what somebody made.
const ofTheirOwn = "thing-"

// Makers draws a page of the makers (FR-050). page is that of the list; below 0 it is the one
// with whoever was looked at last.
func (p *Painter) Makers(h worded.Head, of application.MakersPage, page int) atlas.Drawn {
	s, at := p.head(h), p.g.Makers
	turn := atlas.PlaceIn(len(of.Of), layout.MakersEach, page, of.Last)
	turn.Onward = "Later"
	s.Barred(at.Bar, application.MakersBar)
	faces := make([]atlas.Shown, 0, layout.MakersEach)
	for i, m := range of.Of[turn.From:turn.To] {
		r := at.Cells[i]
		faces = append(faces, s.face(r, m))
		s.makerCard(r, m)
		s.Spot(r, OpenMaker, turn.From+i)
		s.Ruled(at.Bar.Min.X, at.Bar.Max.X, r.Max.Y)
	}
	s.Photographs(p.photographs, true, false, faces...)
	firms := of.FirstFirm / layout.MakersEach
	s.Turning(turn, atlas.Button{Label: "Firms", Act: atlas.Turn, At: firms, On: turn.Page == firms}, atlas.Button{Label: "Look up", Act: OpenLookup})
	return s.Finish(h)
}

// face is where a portrait stands in the list; a stroke stands there for none (FR-052).
func (s *sheet) face(r image.Rectangle, of application.MakerCard) atlas.Shown {
	const air = 8
	box := image.Rect(r.Min.X, r.Min.Y+air, r.Min.X+s.g.Makers.Faces, r.Max.Y-air)
	return atlas.Shown{Key: ofAPerson + of.ID, Held: of.Held, Box: box, Otherwise: func(b image.Rectangle) {
		const edge, thick, from, to = 3, 5, 0.3, 0.7
		wide, mid := float64(b.Dx()), float64(b.Min.Y+b.Dy()/2)
		s.Panel(b, 0, edge, theme.White, theme.Grey)
		s.Line(float64(b.Min.X)+from*wide, mid, float64(b.Min.X)+to*wide, mid, thick, theme.Grey)
	}}
}

// cardLine is a line of a card in a size and a hand.
type cardLine struct {
	words string
	px    int
	in    canvas.Style
}

// makerCard draws who somebody was beside the portrait. What has no room on one line stands on
// more, a life broken between its two dates.
func (s *sheet) makerCard(r image.Rectangle, of application.MakerCard) {
	const aside, px, apart, least, down, air = 24, atlas.AxisPx, 40, 36, 12, 8
	x := r.Min.X + s.g.Makers.Faces + aside
	room := r.Max.X - x
	lines := s.cardLines([]string{of.Name}, room, s.g.Makers.Name, canvas.SansBold)
	life := []string{of.Life}
	if s.WidthOf(of.Life, px, canvas.Sans) > room {
		life = lifeInTwo(of.Life)
	}
	lines = append(lines, s.cardLines(life, room, px, canvas.Sans)...)
	role, unlike := of.Role, of.Unlike
	if unlike != "" && s.g.Wide() { // whose rows have no room for a line more
		role, unlike = role+"; "+unlike, ""
	}
	lines = append(lines, s.cardLines([]string{role}, room, px, canvas.SerifItalic)...)
	if unlike != "" {
		lines = append(lines, s.cardLines([]string{unlike}, room, px, canvas.Sans)...)
	}
	step := min(apart, (r.Dy()-air)/len(lines)) // closer where there are many
	if step < least {
		s.Cut = append(s.Cut, "the card of "+of.Name)
	}
	y := r.Min.Y + (r.Dy()-step*(len(lines)-1))/2 + down
	for _, l := range lines {
		s.Label(l.words, image.Pt(x, y), room, l.px, l.in, canvas.Start)
		y += step
	}
}

// cardLines are some lines no larger than px and no smaller than the least there is; one that has
// no room even then is broken.
func (s *sheet) cardLines(of []string, room, px int, in canvas.Style) (out []cardLine) {
	for _, words := range of {
		size := s.Fitting(words, room, in, px, atlas.LeastPx)
		for _, l := range s.Broken(words, room, size, in) {
			out = append(out, cardLine{l, size, in})
		}
	}
	return out
}

// lifeInTwo is a life broken before its second date.
func lifeInTwo(life string) []string {
	for _, between := range []struct{ words, first string }{{" to ", " to"}, {", died ", ","}} {
		if at := strings.LastIndex(life, between.words); at > 0 {
			at += len(between.first)
			return []string{life[:at], life[at+1:]}
		}
	}
	return []string{life}
}

package paint

import (
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
)

// Lookup draws a page of the makers of a craft (FR-104). page is that of the list; below 0 it is
// the one with whoever was looked at last.
func (p *Painter) Lookup(h worded.Head, of application.LookupPage, page int) atlas.Drawn {
	const inside, nameDown, underDown = 6, 42, 80
	s := p.head(h)
	letters := lettersOf(of.Of)
	at := s.g.LookedUp(len(of.Crafts), len(letters), len(of.Of))
	turn := atlas.PlaceIn(len(of.Of), at.Each, page, of.Last)
	here := of.Of[turn.From:turn.To]
	for i, c := range of.Crafts {
		s.Option(at.Crafts[i], c, PickCraft)
	}
	for i, r := range at.Letters {
		first := slices.IndexFunc(of.Of, func(c application.LookedCard) bool { return c.Letter == letters[i] })
		on := slices.ContainsFunc(here, func(c application.LookedCard) bool { return c.Letter == letters[i] })
		s.Choice(r, letters[i], on, atlas.Turn, first/at.Each)
	}
	s.Barred(at.Bar, of.Bar)
	for i, r := range at.Rows(len(here)) {
		c, room := here[i], r.Dx()-inside-inside
		s.Shrunk(c.Name, image.Pt(r.Min.X+inside, r.Min.Y+nameDown), room, canvas.SansBold, canvas.Start, atlas.SmallPx, atlas.LeastPx)
		s.under(c.Under, c.Shorter, image.Pt(r.Min.X+inside, r.Min.Y+underDown), room)
		s.Ruled(r.Min.X, r.Max.X, r.Max.Y)
		s.Spot(r, OpenLooked, turn.From+i)
	}
	own := []atlas.Button{{Label: "Country", Act: ChooseCountry}}
	if of.Country != "" {
		own = []atlas.Button{{Label: of.Country, Act: ChooseCountry, On: true}, {Label: application.AllCountries, Act: AnyCountry}}
	}
	s.Turning(turn, own...)
	return s.Finish(h)
}

// under is the smaller line of a maker's row: the shorter words where the whole has no room.
func (s *sheet) under(words, shorter string, at image.Point, room int) {
	if s.WidthOf(words, atlas.AxisPx, canvas.Sans) > room {
		words = shorter
	}
	s.Label(words, at, room, atlas.AxisPx, canvas.Sans, canvas.Start)
}

// lettersOf are those that some makers stand under, in their order.
func lettersOf(of []application.LookedCard) (letters []string) {
	for _, c := range of {
		letters = append(letters, c.Letter)
	}
	return slices.Compact(letters)
}

// Countries draws the choice of a country (FR-108).
func (p *Painter) Countries(h worded.Head, of application.CountriesPage) atlas.Drawn {
	const wordsPx = 36
	s := p.head(h)
	bar, places, y := s.g.Countries(len(of.Of))
	s.Barred(bar, of.Bar)
	for i, c := range of.Of {
		s.Option(places[i], c, PickCountry)
	}
	s.Label(application.UnderBoth, image.Pt(bar.Min.X, y), bar.Dx(), wordsPx, canvas.Sans, canvas.Start)
	s.Pressed(s.g.Along(1), atlas.Button{Label: "Back to the list", Act: BackToLookup})
	return s.Finish(h)
}

// Looked draws a maker who is in the lookup alone (FR-110, FR-112); says is what came of asking for
// the article.
func (p *Painter) Looked(h worded.Head, of application.LookedPage, says string) atlas.Drawn {
	const (
		lifePx, names, down = atlas.LongPx, 250, 50
		overFacts, apart    = 32, 24 // from the words to the facts; from those to the firms under them
	)
	set := atlas.Set{Px: atlas.SmallPx, Step: 48, Air: 22}
	s := p.head(h)
	at := s.g.Looked()
	s.Shrunk(of.Life, image.Pt(at.Life.X, at.Life.TitleY), at.Life.Room, canvas.SansBold, canvas.Start, lifePx, atlas.LeastPx)
	s.Shrunk(of.Role, image.Pt(at.Role.X, at.Role.TitleY), at.Role.Room, canvas.SerifItalic, canvas.Start, atlas.SmallPx, atlas.LeastPx)

	foot := s.Over(of.Also, at.Leads)
	facts := atlas.Column{X: at.Life.X, Room: at.Facts}
	tall := s.RecordEnd(of.Facts, facts, names, set) + atlas.HeadBar // with no top it answers how tall they are
	end := s.Told(of.Words, len(of.Words), atlas.Flow{Beside: at.Told, Foot: foot - tall - overFacts}, layout.MakerPx, layout.LeastPx)

	y := s.heading(rectOf(facts, end+overFacts), "Facts")
	facts.TitleY = y + down
	under := s.Record(of.Facts, facts, names, set) - down
	near := image.Rect(facts.X, under+apart, facts.X+facts.Room, foot)
	if at.Aside > 0 {
		near = image.Rect(facts.X+facts.Room+at.Aside, end+overFacts, at.Life.X+at.Life.Room, foot)
	}
	s.foundedNear(of, near)
	s.LeadOn(of.Also, at.Leads, LookedLeadsOn)
	var own []atlas.Button
	if !of.Read {
		own = []atlas.Button{{Label: application.LookupTitle, Act: OpenLookup}}
	}
	s.Footed(own, of.Read, says)
	return s.Finish(h)
}

// rectOf is a column from y on, as a heading takes it.
func rectOf(c atlas.Column, y int) image.Rectangle { return image.Rect(c.X, y, c.X+c.Room, y) }

// foundedNear draws as many of the firms founded near then as r has room for, those founded nearest.
func (s *sheet) foundedNear(of application.LookedPage, r image.Rectangle) {
	const inside, sign, nameDown, underDown = 6, 48, 40, 78
	of = of.Nearest((r.Dy() - atlas.HeadBar) / layout.NearTall)
	if len(of.Near) == 0 {
		return
	}
	y := s.heading(r, of.NearBar)
	room := r.Dx() - inside - sign
	for _, n := range of.Near {
		s.Shrunk(n.Name, image.Pt(r.Min.X+inside, y+nameDown), room, canvas.SansBold, canvas.Start, atlas.KeyPx, atlas.LeastPx)
		s.under(n.Under, n.Shorter, image.Pt(r.Min.X+inside, y+underDown), room)
		s.Onward(image.Pt(r.Max.X, y+layout.NearTall/2))
		s.Spot(image.Rect(r.Min.X, y, r.Max.X, y+layout.NearTall), OpenNear, n.At)
		y += layout.NearTall
		s.Ruled(r.Min.X, r.Max.X, y)
	}
}

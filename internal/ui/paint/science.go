package paint

import (
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"scribarium/internal/application"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/theme"
)

// What a tap on these pages asks for. The comment says what a Spot's At is.
const (
	SeePrinciple    = ScienceActs + iota // the principle's place among all of them
	SeePencilGrades                      // nothing
	FollowPrinciple                      // the way's place on the page
	TryIt                                // nothing
	FollowLeads                          // the way's place on the page
)

// Science draws a page of the principles in their groups, that of the one last looked at where page
// is less than nought (FR-063).
func (p *Painter) Science(h worded.Head, of application.SciencePage, page int) atlas.Drawn {
	s := p.head(h)
	at := atlas.PlaceIn(len(of.Pages), 1, page, of.Chosen)
	groups := of.Pages[at.Page]
	var counts []int
	for _, g := range groups {
		counts = append(counts, len(g.Cells))
	}
	for i, cells := range p.g.Principles(counts) {
		s.Barred(cells.Bar, groups[i].Name)
		for k, r := range cells.Of {
			s.principleCell(r, groups[i].Cells[k])
		}
	}
	s.Turning(at, atlas.Button{Label: "Pencil grades", Act: SeePencilGrades})
	return s.Finish(h)
}

// principleCell draws a principle's small drawing over its name.
func (s *sheet) principleCell(r image.Rectangle, of application.PrincipleCell) {
	const (
		edge, foot, down, air = 3, 100, 8, 8 // foot is what is under the drawing, down how far it is off the middle of the rest
		wideMost, tallMost    = 1, 1.28
		px, step, inside      = atlas.KeyPx, 40, 20
		up, upTwo             = 32, 18 // of one line and of the lower of two
	)
	s.sharedEdge(r, edge)
	most := tallMost
	if s.g.Wide() {
		most = wideMost
	}
	mid := (r.Dy()-foot)/2 + down
	s.sketched(of.ID, image.Rect(r.Min.X, r.Min.Y+air, r.Max.X, r.Min.Y+mid+mid-air), most)
	x, room := r.Min.X+r.Dx()/2, r.Dx()-inside
	if s.WidthOf(of.Title, px, canvas.SansBold) <= room {
		s.Say(of.Title, image.Pt(x, r.Max.Y-up), px, canvas.SansBold, theme.Black, canvas.Middle)
	} else {
		upper, lower := s.inHalves(of.Title, px)
		s.Shrunk(upper, image.Pt(x, r.Max.Y-upTwo-step), room, canvas.SansBold, canvas.Middle, px, atlas.LeastPx)
		s.Shrunk(lower, image.Pt(x, r.Max.Y-upTwo), room, canvas.SansBold, canvas.Middle, px, atlas.LeastPx)
	}
	s.Spot(r, SeePrinciple, of.At)
}

// sharedEdge draws a box whose line is half of it outside, so that boxes side by side share one.
func (s *sheet) sharedEdge(r image.Rectangle, width int) {
	half := width / 2
	s.Panel(image.Rect(r.Min.X-half, r.Min.Y-half, r.Max.X+width-half, r.Max.Y+width-half), 0, float64(width), theme.White, theme.Black)
}

// inHalves cuts words between two of them where the longer part is shortest.
func (s *sheet) inHalves(words string, px int) (upper, lower string) {
	least := math.MaxInt
	for i, l := range words {
		if l != ' ' {
			continue
		}
		if longer := max(s.WidthOf(words[:i], px, canvas.SansBold), s.WidthOf(words[i+1:], px, canvas.SansBold)); longer < least {
			least, upper, lower = longer, words[:i], words[i+1:]
		}
	}
	return upper, lower
}

// Principle draws one principle; says is what came of asking for its article (FR-064).
func (p *Painter) Principle(h worded.Head, of application.PrinciplePage, says string) atlas.Drawn {
	s := p.head(h)
	for i, words := range of.Told {
		of.Told[i] = atlas.Legible(words, p.has)
	}
	if of.Climb != nil {
		s.climbTold(of)
	} else {
		s.principleTold(of)
	}
	s.LeadOn(of.Also, p.g.Science.Principle.Leads, FollowPrinciple)
	var own []atlas.Button
	if of.Try != "" {
		own = append(own, atlas.Button{Label: of.Try, Act: TryIt})
	}
	s.Footed(own, of.Article, says)
	return s.Finish(h)
}

// principleTold draws a principle's drawing with any formula it has; its words are as large as
// they have room.
func (s *sheet) principleTold(of application.PrinciplePage) {
	const inside, most = 40, atlas.FigurePx
	at := s.g.Science.Principle
	flow := atlas.Flow{Beside: at.Beside, Under: at.Under, Turn: at.Turn, Foot: s.Over(of.Also, at.Leads)}
	drawing, foot := at.Alone, at.Alone.Max.Y
	if of.Formula != nil {
		drawing = at.Drawing
		foot = max(drawing.Max.Y, s.formula(of.Formula, at.Formula))
	}
	if of.Formula != nil || flow.Beside.Room == 0 {
		flow.Beside, flow.Under = at.Under, atlas.Column{}
		flow.Beside.TitleY += foot
	}
	s.Card(drawing)
	s.sketched(of.ID, drawing.Inset(inside), math.MaxFloat64)
	var told []atlas.Said
	for _, words := range of.Told {
		told = append(told, atlas.Said{Words: words})
	}
	s.Flowed(told, flow, most, atlas.AxisPx)
}

// formula draws one about the middle of its column with what its letters are under it; it answers
// how far down they go.
func (s *sheet) formula(of *application.FormulaTold, at layout.Formula) int {
	const (
		serif, black         = canvas.SerifBold, 6
		beside, over, least  = 26, 24, atlas.LongPx // round the line under which a formula is divided
		line, up, down       = .34, .58, .52        // in its size, from the baseline
		letterPx, letterMid  = 50, 30
		wordsX, wordsUp      = 90, 3
		px, step, most, back = atlas.KeyPx, 44, 2, 24
	)
	wide := func(px int) (left, right int) {
		return s.WidthOf(of.Left, px, serif) + beside, max(s.WidthOf(of.Up, px, serif), s.WidthOf(of.Down, px, serif)) + over
	}
	size := at.Px
	left, right := wide(size)
	for ; left+right > at.Room && size > least; left, right = wide(size) {
		size--
	}
	if left+right > at.Room {
		s.Cut = append(s.Cut, of.Left+of.Up)
	}
	x := at.X + (at.Room-left-right)/2
	s.Say(of.Left, image.Pt(x, at.At), size, serif, theme.Black, canvas.Start)
	mid, drop := x+left+right/2, func(part float64) int { return at.At + int(part*float64(size)) }
	if of.Down == "" {
		s.Say(of.Up, image.Pt(mid, at.At), size, serif, theme.Black, canvas.Middle)
	} else {
		s.Fill(image.Rect(mid-right/2, drop(-line)-black/2, mid+right/2, drop(-line)+black/2), theme.Black)
		s.Say(of.Up, image.Pt(mid, drop(-up)), size, serif, theme.Black, canvas.Middle)
		s.Say(of.Down, image.Pt(mid, drop(down)), size, serif, theme.Black, canvas.Middle)
	}

	letters := letterMid + letterMid
	for _, l := range of.Letters {
		letters = max(letters, s.WidthOf(l.Letter, letterPx, serif))
	}
	words, y := letters-letterMid-letterMid+wordsX, at.First
	for i, l := range of.Letters {
		s.Say(l.Letter, image.Pt(at.X+letters/2, y), letterPx, serif, theme.Black, canvas.Middle)
		end := s.Para(l.Means, image.Pt(at.X+words, y-wordsUp), at.Room-words, most, px, step)
		if i < len(of.Letters)-1 {
			s.Fill(image.Rect(at.X, end-back, at.X+at.Room, end-back+2), theme.Grid)
			y = end + at.Gap
		} else {
			y = end - step
		}
	}
	return y
}

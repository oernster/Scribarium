package paint

import (
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"scribarium/internal/application"
	"scribarium/internal/domain/desk"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/theme"
)

// The acts of the reader's own desk. The comment beside one that needs it says what its At is.
const (
	SeeTab   = MyDeskActs + iota // the place of a list among the tabs
	AddThing                     // its sort
	NewSession
	OpenSession // its place in the list
	OpenThing   // its place in the list
	NewSessionWith
	OpenWith // the place of a session among those of a thing
	ChangeThing
	AskDeleteThing
	DeleteThing
	KeepThing
	TypeBox  // the box
	ClearBox // the box
	ChooseKind
	MoveDay   // by how many
	MoveMonth // by how many
	MoveYear  // by how many
	SaveThing
	LeaveEntry
	DeskKey // the place of a key on its board
	PutTyped
	LeaveTyping
	SeeKinds // the place of a group
	TakeKind // the place of a kind in it
	UseKind
	LeaveKind
	UseThing // its place in the list
	UseNone
	BackToSession
)

// movesSince are the acts that move the parts of the day a thing is kept since.
var movesSince = [...]atlas.Act{MoveDay, MoveMonth, MoveYear}

// How a name by hand is drawn: a unit of its page no larger than so many pixels, where it heads
// something and in a line.
const (
	handLarge  = 2.2
	handInLine = 1.0
	besideEdge = 3 // of the lines between the rows of a list
)

// MyDesk draws a list of the desk (FR-090, FR-091).
func (p *Painter) MyDesk(h worded.Head, of application.MyDeskPage, page int) atlas.Drawn {
	s, at := p.head(h), p.g.MyDesk
	tab := int(of.Sort) + 1
	if of.Sessions {
		tab = 0
	}
	for i, name := range application.DeskTabs() {
		s.Choice(at.Tabs[i], name, i == tab, SeeTab, i)
	}
	adds := func(sort desk.Sort) atlas.Button {
		return atlas.Button{Label: application.AddLabel(sort), Act: AddThing, At: int(sort)}
	}
	fresh := atlas.Button{Label: "New session", Act: NewSession}
	if of.None != "" {
		s.nothing(of)
	}
	if of.Note != "" {
		s.Warn(of.Note, image.Pt(at.Hints.X, at.None.TitleY-notedUp), at.Hints.Room, notedMost)
	}
	switch {
	case of.Empty:
		own := []atlas.Button{adds(desk.Pen), adds(desk.Ink), adds(desk.Paper), fresh}
		s.Pressed(s.g.Along(len(own)), own...)
	case of.Sessions:
		turn := atlas.PlaceIn(len(of.Written), layout.SessionsEach, page, of.Chosen)
		for i, l := range of.Written[turn.From:turn.To] {
			s.sessionLine(at.Sessions[i], l, []desk.Sort{desk.Pen, desk.Ink, desk.Paper}, i > 0)
			s.Spot(at.Sessions[i].Box, OpenSession, turn.From+i)
		}
		s.Turning(turn, fresh)
	default:
		turn := atlas.PlaceIn(len(of.Things), layout.ThingsEach, page, of.Chosen)
		for i, l := range of.Things[turn.From:turn.To] {
			if i > 0 {
				s.between(at.Things[i].Box)
			}
			s.thingLine(at.Things[i], l)
			s.Spot(at.Things[i].Box, OpenThing, turn.From+i)
		}
		s.Turning(turn, adds(of.Sort), fresh)
	}
	return s.Finish(h)
}

// Where a note about what could not be read stands over what is said of an empty list.
const (
	notedUp   = 90
	notedMost = 2
)

// nothing says that a list has nothing in it and how to start.
func (s *sheet) nothing(of application.MyDeskPage) {
	const headPx, wordsDown, apart, most = 48, 62, 60, 3
	at := s.g.MyDesk
	s.Shrunk(of.None, image.Pt(at.None.X, at.None.TitleY), at.None.Room, canvas.SerifBold, canvas.Middle, 60, atlas.LongPx)
	y := at.Hints.TitleY
	for _, hint := range of.Hints {
		s.Label(hint.Head, image.Pt(at.Hints.X, y), at.Hints.Room, headPx, canvas.SansBold, canvas.Start)
		y = s.Para(hint.Words, image.Pt(at.Hints.X, y+wordsDown), at.Hints.Room, most, atlas.LabelPx, 56) + apart
	}
}

// between draws the line over a row of a list.
func (s *sheet) between(r image.Rectangle) {
	s.Fill(rect(r.Min.X, r.Min.Y-besideEdge+1, r.Dx(), besideEdge), theme.Black)
}

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// called draws a name in r as the reader gave it: by hand no larger than most, typed or what is
// said in its place on y.
func (s *sheet) called(n application.Named, r image.Rectangle, y int, most float64, px int, st canvas.Style, middled bool) (right int) {
	if len(n.Words.Strokes) > 0 {
		strokes := n.Words.Strokes
		if most <= handInLine {
			strokes = heavier(strokes, inLineBy)
		}
		return writing.Small(s.Img, strokes, ink.Whole, r, most, middled)
	}
	x, a := r.Min.X, canvas.Start
	if middled {
		x, a = (r.Min.X+r.Max.X)/2, canvas.Middle
	}
	return s.Shrunk(s.ended(n.Words.Typed+n.Else, r.Dx(), st), image.Pt(x, y), r.Dx(), st, a, px, atlas.LeastPx)
}

// ended is words typed by the reader, which may be of any length, as far as room holds them at the
// least size.
func (s *sheet) ended(words string, room int, st canvas.Style) string {
	const more = "…"
	if s.WidthOf(words, atlas.LeastPx, st) <= room {
		return words
	}
	letters := []rune(words)
	for len(letters) > 0 && s.WidthOf(string(letters)+more, atlas.LeastPx, st) > room {
		letters = letters[:len(letters)-1]
	}
	return string(letters) + more
}

// Ink drawn small is drawn heavier than it was written, by so much in a line and for a sample; else
// its colour would not show on the panel.
const (
	inLineBy = 1.6
	sampleBy = 1.3
)

// heavier is strokes as a broader pen would leave them.
func heavier(of []ink.Stroke, by float64) (out []ink.Stroke) {
	for _, st := range of {
		points := slices.Clone(st.Points)
		for i := range points {
			points[i].W *= by
		}
		out = append(out, ink.Drawn(st.Pen, st.Hue, points))
	}
	return out
}

// begun is what of some writing came before a stroke further down than so much of its page from its
// top: people write a line after the other, so what is left out is whole lines.
func begun(of []ink.Stroke, tall float64) []ink.Stroke {
	end := ink.Covered(of).Y0 + tall
	for i, st := range of {
		if b := ink.Covered([]ink.Stroke{st}); (b.Y0+b.Y1)/2 > end {
			return of[:i]
		}
	}
	return of
}

// inBox is called in the middle of r's height.
func (s *sheet) inBox(n application.Named, r image.Rectangle, most float64, px int, st canvas.Style) int {
	return s.called(n, r, r.Min.Y+r.Dy()/2+screens.LabelDrop(px), most, px, st, false)
}

// rounds draws stars out of five from the middle of the first (FR-091).
func (s *sheet) rounds(at image.Point, n, radius int) {
	const edge, apart = 3, 2.5
	for i := range desk.Stars.Most() {
		x, y, fill := float64(at.X)+float64(i*radius)*apart, float64(at.Y), theme.White
		if i < n {
			fill = theme.Rated
		}
		s.Disc(x, y, float64(radius), theme.Black)
		s.Disc(x, y, float64(radius-edge), fill)
	}
}

// sessionLine draws a session with what it was written with of some sorts; over draws the line
// between it and the one before.
func (s *sheet) sessionLine(at layout.SessionAt, l application.SessionLine, of []desk.Sort, over bool) {
	const inside, down, sampleMost, sampleLeast, divide = 16, 12, 1.4, 0.6, 3
	if over {
		s.between(at.Box)
	}
	s.Shrunk(l.Date, image.Pt(at.Date.X, at.Date.TitleY), at.Date.Room, canvas.SansBold, canvas.Start, atlas.SmallPx, atlas.LeastPx)
	if l.Stars > 0 {
		s.rounds(at.Stars, l.Stars, at.Round)
	} else {
		s.Label(application.NoStars, image.Pt(at.Stars.X-at.Round, at.Stars.Y+down), at.Date.Room, atlas.AxisPx, canvas.Sans, canvas.Start)
	}
	s.said(l.Said, at)
	for i, sort := range of {
		used := at.Used[i]
		s.Label(l.Used[sort].Label, image.Pt(used.Label.X, used.Label.TitleY), used.Label.Room, atlas.LeastPx, canvas.Sans, canvas.Start)
		const tail = 14
		s.called(l.Used[sort].Name, used.Name, used.Name.Max.Y-tail, handInLine, atlas.AxisPx, canvas.Sans, false)
	}
	if at.Divide > 0 {
		s.Fill(rect(at.Divide, at.Box.Min.Y+inside, divide, at.Box.Dy()-inside-inside), theme.Grey)
	}
	first := begun(l.Sample(), float64(at.Sample.Dy())/sampleLeast)
	writing.Small(s.Img, heavier(first, sampleBy), ink.Whole, at.Sample, sampleMost, false)
}

// said draws the words chosen for a session: on the line of its date to the right or on one of
// their own from the left.
func (s *sheet) said(words string, at layout.SessionAt) {
	x, a := at.Said.X, canvas.End
	if at.Said.TitleY > at.Date.TitleY {
		x, a = at.Said.X-at.Said.Room, canvas.Start
	}
	s.Shrunk(words, image.Pt(x, at.Said.TitleY), at.Said.Room, canvas.Sans, a, atlas.AxisPx, atlas.LeastPx)
}

// thingLine draws a pen, an ink or a paper with its name as the reader wrote it.
func (s *sheet) thingLine(at layout.ThingAt, l application.ThingLine) {
	s.inBox(l.Name, at.Name, handLarge, atlas.ReadPx, canvas.SansBold)
	s.valued(l.Kind, at.Kind, atlas.FigurePx, canvas.SansBold)
	if !l.Tip.Blank() {
		s.valued(l.Tip, at.Tip, atlas.KeyPx, canvas.Sans)
	}
	if at.Counted.Room == 0 {
		return // to be chosen
	}
	a := canvas.Start
	if at.SinceEnds {
		a = canvas.End
	}
	s.Shrunk(l.Since, image.Pt(at.Since.X, at.Since.TitleY), at.Since.Room, canvas.Sans, a, atlas.AxisPx, atlas.LeastPx)
	s.Label(l.Sessions, image.Pt(at.Counted.X, at.Counted.TitleY), at.Counted.Room, atlas.SmallPx, canvas.Sans, canvas.End)
	const signLeft, signUp = 24, 13
	s.opens(image.Pt(at.Counted.X+signLeft, at.Counted.TitleY-signUp))
}

// valued draws what is said of a thing on its line.
func (s *sheet) valued(n application.Named, at atlas.Column, px int, st canvas.Style) {
	const over, tail = 40, 12
	s.called(n, image.Rect(at.X, at.TitleY-over, at.X+at.Room, at.TitleY+tail), at.TitleY, handInLine, px, st, false)
}

// opens draws the sign that a tap opens something, about a point.
func (s *sheet) opens(at image.Point) {
	const across, half, wide = 18, 17, 5
	x, y := float64(at.X), float64(at.Y)
	screens.Strokes(s.Canvas, theme.Black, wide, [][2]float64{{x, y - half}, {x + across, y}, {x, y + half}})
}

// OneThing draws a pen, an ink or a paper with its note and the sessions it was used in, else the
// question before it is deleted in the place of the note (FR-090, FR-093).
func (p *Painter) OneThing(h worded.Head, of application.ThingPage, page int) atlas.Drawn {
	const rule = 4
	s, at := p.head(h), p.g.Thing(len(of.Facts))
	s.inBox(of.Name, at.Name, handLarge, atlas.TitlePx, canvas.SansBold)
	s.Fill(rect(at.Fact.X, at.Rule, at.Fact.Room, rule), theme.Black)
	for i, f := range of.Facts {
		s.fact(f, at.Fact, at.Fact.TitleY+i*at.Step)
	}
	turn := atlas.PlaceIn(len(of.Sessions), layout.WithEach, page, 0)
	s.Barred(s.Turned(at.Bar, turn, atlas.Turn), of.With)
	for i, l := range of.Sessions[turn.From:turn.To] {
		s.sessionLine(at.Sessions[i], l, of.WithThings, i > 0)
		s.Spot(at.Sessions[i].Box, OpenWith, turn.From+i)
	}
	if of.Asks != "" {
		s.asksToDelete(of, at)
		s.Pressed(s.g.Along(2), atlas.Button{Label: "Yes, delete it", Act: DeleteThing}, atlas.Button{Label: "No", Act: KeepThing})
		return s.Finish(h)
	}
	s.Label("Your note", image.Pt(at.Head.X, at.Head.TitleY), at.Head.Room, atlas.SmallPx, canvas.SansBold, canvas.Start)
	s.note(of.Note, at.Note)
	s.Pressed(s.g.Along(3), atlas.Button{Label: "New session with it", Act: NewSessionWith}, atlas.Button{Label: "Change", Act: ChangeThing}, atlas.Button{Label: "Delete", Act: AskDeleteThing})
	return s.Finish(h)
}

// fact draws something said of a thing with a line under it.
func (s *sheet) fact(f application.Fact, at atlas.Column, y int) {
	const under, over, tail, apart = 20, 40, 12, 30
	end := s.Label(f.Label, image.Pt(at.X, y), at.Room, atlas.SmallPx, canvas.Sans, canvas.Start)
	st := canvas.SansBold
	if f.Value.Else == application.NotSaid {
		st = canvas.Sans
	}
	if room := at.X + at.Room - end - apart; len(f.Value.Words.Strokes) > 0 {
		half := at.X + at.Room/2
		writing.Small(s.Img, heavier(f.Value.Words.Strokes, inLineBy), ink.Whole, image.Rect(half, y-over, at.X+at.Room, y+tail), handInLine, false)
	} else {
		s.Shrunk(s.ended(f.Value.Words.Typed+f.Value.Else, room, st), image.Pt(at.X+at.Room, y), room, st, canvas.End, atlas.SmallPx, atlas.LeastPx)
	}
	s.Ruled(at.X, at.X+at.Room, y+under)
}

// note draws the box of a thing's note with its first page small in it; a tap opens it.
func (s *sheet) note(of []ink.Stroke, r image.Rectangle) {
	const edge, inside, least, most = 4, 26, 0.45, 0.62
	s.Panel(r, 0, edge, theme.White, theme.Black)
	in := r.Inset(inside)
	if len(of) == 0 {
		s.Shrunk("Nothing is written yet. Tap to write.", image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(atlas.LabelPx)), in.Dx(), canvas.Sans, canvas.Middle, atlas.LabelPx, atlas.AxisPx)
	} else {
		s.Hand(in, of, least, most)
	}
	s.Spot(r, atlas.Go, int(atlas.NavNotes))
}

// asksToDelete draws the question in the place of the note.
func (s *sheet) asksToDelete(of application.ThingPage, at layout.OneThing) {
	const edge, px, up, tall, apart, wordsDown, step, most = 10, 48, 62, 84, 20, 86, 52, 5
	s.Label("Delete this "+of.One+"?", image.Pt(at.Head.X, at.Head.TitleY), at.Head.Room, atlas.SmallPx, canvas.SansBold, canvas.Start)
	s.Panel(at.Note, 0, edge, theme.White, theme.Black)
	x, y := at.Asks.X, at.Asks.TitleY
	end := s.Label("Delete", image.Pt(x, y), at.Asks.Room, px, canvas.SansBold, canvas.Start)
	room := image.Rect(end+apart, y-up, x+at.Asks.Room-apart-apart, y-up+tall)
	end = s.called(of.Name, room, y, handInLine, px, canvas.SansBold, false)
	s.Say("?", image.Pt(end+apart/2, y), px, canvas.SansBold, theme.Black, canvas.Start)
	s.Para(of.Asks, image.Pt(x, y+wordsDown), at.Asks.Room, most, atlas.SmallPx, step)
}

// Choosing draws the reader's own things for a session to be written with one (FR-091).
func (p *Painter) Choosing(h worded.Head, of application.ChoosingPage, page int) atlas.Drawn {
	s, at := p.head(h), p.g.MyDesk
	turn := atlas.PlaceIn(len(of.Things), layout.ThingsEach, page, max(0, of.Chosen))
	for i, l := range of.Things[turn.From:turn.To] {
		if s.Card(at.Choose[i].Box); turn.From+i == of.Chosen {
			s.Outline(at.Choose[i].Box, heldEdge, theme.Black)
		}
		s.thingLine(at.Choose[i], l)
		s.Spot(at.Choose[i].Box, UseThing, turn.From+i)
	}
	if len(of.Things) == 0 {
		s.Shrunk(of.None, image.Pt(at.None.X, at.None.TitleY), at.None.Room, canvas.SerifBold, canvas.Middle, atlas.TitlePx, atlas.LongPx)
	}
	adds := atlas.Button{Label: of.Add, Act: AddThing, At: int(of.Sort)}
	s.Turning(turn, atlas.Button{Label: "None", Act: UseNone}, adds, atlas.Button{Label: "Back", Act: BackToSession})
	return s.Finish(h)
}

// heldEdge is how thick the edge of the one chosen is.
const heldEdge = 10

package paint

import (
	"image"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/scrawl"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"scribarium/internal/application"
	"scribarium/internal/domain/desk"
	"scribarium/internal/ui/theme"
)

// The acts of the strip over a session's paper. The comment beside one that needs it says what its
// At is.
const (
	ChooseUsed    = writing.Own + iota // the sort
	SayOf                              // Saying of the quality and the word
	MoveSession                        // by how many days
	AskSession                         // before it is deleted
	DeleteSession                      // once asked
	KeepSession                        // once asked
)

// sayEach is more than any quality has words.
const sayEach = 10

// Saying is the At of a word for a quality; Said is what one stands for.
func Saying(q desk.Quality, n int) int { return int(q)*sayEach + n }

func Said(at int) (desk.Quality, int) { return desk.Quality(at / sayEach), at % sayEach }

// sessionPad draws the shared pad with a strip of the session's own over its paper.
type sessionPad struct {
	*writing.Painter
	p  *Painter
	of func() application.SessionPage
	// strip is what of the strip answers a tap, as it was last drawn.
	strip []writing.Spot
	cut   []string
}

// Session draws the pad of the session that of answers, asked each time its strip is drawn.
func (p *Painter) Session(of func() application.SessionPage) writing.Drawer {
	return &sessionPad{Painter: writing.New(p.g.MyDesk.Pad, p.fonts), p: p, of: of}
}

// Page and Part draw what the shared pad does, with the strip where that is on it.
func (t *sessionPad) Page(n *notebook.Notebook, l writing.Look) writing.Drawn {
	return t.stripped(t.Painter.Page(n, l), image.Rect(0, 0, t.p.g.Width, t.p.g.Height))
}

func (t *sessionPad) Part(frame *image.RGBA, n *notebook.Notebook, l writing.Look, part image.Rectangle) writing.Drawn {
	return t.stripped(t.Painter.Part(frame, n, l, part), part)
}

func (t *sessionPad) stripped(d writing.Drawn, part image.Rectangle) writing.Drawn {
	if part = part.Intersect(t.Geometry().Strip); !part.Empty() {
		s := t.p.over(t.p.Over(d.Frame.SubImage(part).(*image.RGBA)))
		s.session(t.of())
		t.strip, t.cut = nil, s.Cut
		for _, at := range s.Spots {
			t.strip = append(t.strip, writing.Spot{Box: at.Box, Act: writing.Act(at.Act), At: at.At})
		}
	}
	d.Spots, d.Cut = append(d.Spots, t.strip...), append(d.Cut, t.cut...)
	return d
}

// session draws what a session was written with, how it wrote and its day, else the question
// before it is deleted (FR-091, FR-093).
func (s *sheet) session(of application.SessionPage) {
	const askMost, rule, datePx = 3, 3, 42
	at := s.g.MyDesk.Session
	s.Fill(rect(0, at.Rule-rule, s.g.Width, rule), theme.Black)
	if of.Asks != "" {
		s.Passage(of.Asks, image.Pt(at.Asks.X, at.Asks.TitleY), at.Asks.Room, askMost)
		s.Choice(at.Yes, "Yes, delete it", false, atlas.Act(DeleteSession), 0)
		s.Choice(at.No, "No", false, atlas.Act(KeepSession), 0)
		return
	}
	for sort, used := range of.Used {
		s.usedButton(at.Used[sort], used, sort)
	}
	for q, c := range of.Said {
		s.choices(desk.Quality(q), c)
	}
	s.Arrow(at.Earlier, -1, true, atlas.Act(MoveSession), -1)
	s.Shrunk(of.Date, image.Pt(at.Date.X, at.Date.TitleY), at.Date.Room, canvas.SansBold, canvas.Middle, datePx, atlas.LeastPx)
	s.Arrow(at.Later, 1, true, atlas.Act(MoveSession), 1)
	s.Choice(at.Delete, "Delete", false, atlas.Act(AskSession), 0)
	s.Label("Your sample", image.Pt(at.Sample.X, at.Sample.TitleY), at.Sample.Room, atlas.KeyPx, canvas.SansBold, canvas.Start)
	s.Label(application.SampleSaid, image.Pt(at.Told.X, at.Told.TitleY), at.Told.Room, atlas.AxisPx, canvas.Sans, canvas.End)
}

// usedButton draws the button that chooses a thing of a sort with the one there is on it.
func (s *sheet) usedButton(r image.Rectangle, of application.UsedThing, sort int) {
	const inside, apart, signLeft, px, tall = 20, 28, 32, 36, 8
	s.Card(r)
	mid := r.Min.Y + r.Dy()/2
	end := s.Say(of.Label, image.Pt(r.Min.X+inside, mid+screens.LabelDrop(px)), px, canvas.SansBold, theme.Black, canvas.Start)
	in := image.Rect(end+apart, r.Min.Y+tall, r.Max.X-signLeft-inside, r.Max.Y-tall)
	s.inBox(of.Name, in, handInLine, atlas.KeyPx, canvas.Sans)
	s.opens(image.Pt(r.Max.X-signLeft, mid))
	s.Spot(r, atlas.Act(ChooseUsed), sort)
}

// choices draws the words for a quality with the one chosen marked.
func (s *sheet) choices(q desk.Quality, of application.QualityChoice) {
	at := s.g.MyDesk.Session.Said[q]
	label := of.Label
	if !s.g.Wide() {
		label = of.Whole
	}
	s.Shrunk(label, image.Pt(at.Label.X, at.Label.TitleY), at.Label.Room, canvas.SansBold, canvas.Start, atlas.KeyPx, atlas.AxisPx)
	for i, w := range of.Words {
		s.Choice(at.Of[i], w, i+1 == of.On, atlas.Act(SayOf), Saying(q, i+1))
	}
	if of.None != "" {
		s.Choice(at.Of[len(of.Words)], of.None, of.On == 0, atlas.Act(SayOf), Saying(q, 0))
	}
}

// myDeskTile draws a sheet written on with the rounds of a rating.
func (s *sheet) myDeskTile(r image.Rectangle) {
	const (
		edge, across, down     = 4, 6, 4
		inside, end, over      = 34, 40, 6
		lines, rated, radius   = 4, 4, 17
		share, most, ruled, up = .3, 3, 2, 24
	)
	r = image.Rect(r.Min.X+across, r.Min.Y+down, r.Max.X-across, r.Max.Y-down)
	s.Panel(r, 0, edge, theme.White, theme.Black)
	step := r.Dy() / lines
	for i := 1; i < lines; i++ {
		s.Fill(rect(r.Min.X+up, r.Min.Y+i*step, r.Dx()-up-up, ruled), theme.Grey)
	}
	for i, words := range []string{"blue ink", "on cream"} {
		y := r.Min.Y + (i+1)*step
		writing.Small(s.Img, writtenBlue(words), ink.Whole, image.Rect(r.Min.X+inside, y-step+over+over, r.Max.X-end, y-over), most, false)
	}
	size := min(radius, int(float64(step)*share))
	s.rounds(image.Pt(r.Min.X+inside+size, r.Min.Y+(lines-1)*step+step/2), rated, size)
}

// writtenBlue is words as a pen writes them.
func writtenBlue(words string) []ink.Stroke {
	const x, y = 40, 200
	n := notebook.NewKit(nil, func(notebook.Tools) {}, nil).Open("", notebook.Place{Read: func() (ink.Book, error) { return ink.NewBook(), nil }})
	n.Take(n.Tools().WithHue(ink.Blue))
	scrawl.Says(n, words, x, y)
	return n.Strokes()
}

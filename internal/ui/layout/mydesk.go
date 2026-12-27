package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/writing"

	"scribarium/internal/domain/desk"
)

// How many of each stand on a page of a list.
const (
	SessionsEach = 5
	ThingsEach   = 4
	WithEach     = 3 // sessions beside the one thing they were written with
)

// The most groups of kinds there are for a thing and the most kinds in one of them.
const (
	KindGroups = 10
	groupsFew  = 6
	KindsMost  = 13
)

const deskTop = 262 // where a list of the desk starts

// MyDesk is where the pages of the reader's own desk have what they show.
type MyDesk struct {
	Tabs     []image.Rectangle
	Sessions [SessionsEach]SessionAt
	Things   [ThingsEach]ThingAt // in their list
	Choose   [ThingsEach]ThingAt // for a session
	None     atlas.Column        // what is said of an empty list, about its middle
	Hints    atlas.Column
	Kinds    Kinds
	Words    TypedWords
	Session  SessionStrip
	Pad      writing.Geometry
}

// UsedAt is what a session was written with: its label and its name, by hand or not.
type UsedAt struct {
	Label atlas.Column
	Name  image.Rectangle
}

// SessionAt is where a session is told. Said ends at its X. Divide is where a line stands
// between the words and the sample, 0 for none.
type SessionAt struct {
	Box        image.Rectangle
	Date, Said atlas.Column
	Stars      image.Point // the middle of the first
	Round      int         // how large each is
	Used       []UsedAt
	Sample     image.Rectangle
	Divide     int
}

// ThingAt is where a pen, an ink or a paper is told in a list. Since ends at its X where SinceEnds
// says so; Counted, which ends at its X too, is of a list and not of a choice.
type ThingAt struct {
	Box, Name        image.Rectangle
	Kind, Tip, Since atlas.Column
	SinceEnds        bool
	Counted          atlas.Column
}

// Kinds is the page a kind is chosen on.
type Kinds struct {
	Groups, Kinds []image.Rectangle
	Fewer         []image.Rectangle // of the groups in the same place, wider where they are few
	Own           writing.Box
}

// TypedWords is the page a few words are typed on.
type TypedWords struct {
	Typed image.Rectangle
	Says  atlas.Column
	Keys  []keys.Key
}

func (g *Geometry) myDesk() {
	const tabTall = 88
	x, w := g.Across()
	at := MyDesk{Tabs: atlas.Row(x, atlas.PageTop, w, tabTall, 1+int(desk.Sorts)), Words: g.typedWords(), Kinds: g.kinds()}
	list := image.Rect(x, deskTop, x+w, g.End())
	for i, r := range atlas.Grid(list, 1, SessionsEach, 0) {
		at.Sessions[i] = g.sessionAt(r)
	}
	for i, r := range atlas.Grid(list, 1, ThingsEach, 0) {
		at.Things[i] = g.thingAt(r)
	}
	const chooseTop, wideTall, tallTall, apart = 170, 220, 260, 20
	tall, none, hints := wideTall, 150, 380
	if !g.Wide() {
		tall, none, hints = tallTall, 260, 90
	}
	for i := range at.Choose {
		at.Choose[i] = g.choiceAt(rect(x, chooseTop+i*(tall+apart), w, tall))
	}
	const toHints = 130
	at.None = atlas.Column{X: x + w/2, Room: w, TitleY: deskTop + none}
	at.Hints = atlas.Column{X: x + hints, Room: w - hints - hints, TitleY: at.None.TitleY + toHints}
	at.Session, at.Pad = g.sessionStrip()
	g.MyDesk = at
}

// named is where a name goes that stands on y, over the tail of its letters.
func named(x, y, w, tall int) image.Rectangle {
	const tail = 14
	return image.Rect(x, y-tall+tail, x+w, y+tail)
}

// handTall is how high a name in a line is.
const handTall = 66

func (g *Geometry) sessionAt(r image.Rectangle) SessionAt {
	const (
		words, date, stars, starsDown, saidDown, round = 1250, 46, 370, 32, 44, 17
		label, name, apart, saidFrom                   = 98, 156, 40, 600
		line, sample, sampleEnd, inside                = 26, 60, 30, 16
		tallSample, tallEnd                            = 176, 20
	)
	at := SessionAt{Box: r, Round: round, Stars: image.Pt(r.Min.X+stars+round, r.Min.Y+starsDown), Date: atlas.Column{X: r.Min.X, Room: stars - round, TitleY: r.Min.Y + date}}
	w := words
	if g.Wide() {
		at.Divide = r.Min.X + words + line
		at.Sample = image.Rect(r.Min.X+words+sample, r.Min.Y+inside, r.Max.X-sampleEnd, r.Max.Y-inside)
	} else {
		w = r.Dx()
		at.Sample = image.Rect(r.Min.X+tallEnd, r.Min.Y+tallSample, r.Max.X-tallEnd, r.Max.Y-inside)
	}
	at.Said = atlas.Column{X: r.Min.X + w, Room: w - saidFrom, TitleY: r.Min.Y + saidDown}
	each := w / int(desk.Sorts)
	for i := range int(desk.Sorts) {
		x := r.Min.X + i*each
		at.Used = append(at.Used, UsedAt{Label: atlas.Column{X: x, Room: each, TitleY: r.Min.Y + label}, Name: named(x, r.Min.Y+name, each-apart, handTall)})
	}
	return at
}

func (g *Geometry) thingAt(r image.Rectangle) ThingAt {
	const (
		inside, sign, words, from                 = 10, 50, 36, 46 // the last two in hundredths of the width
		wideName, tallName, wideKind, wideMiddle  = 42, 60, 38, 50
		tallMiddle, tip, since, tallKind, tallTip = 42, 56, 108, 86, 142
		wideTall, tallTall, counted, half         = 150, 130, 260, 2
	)
	of := func(length, share int) int { return length * share / 100 }
	at := ThingAt{Box: r}
	if g.Wide() {
		x, kind := r.Min.X+of(r.Dx(), from), r.Min.Y+of(r.Dy(), wideKind)
		room := of(r.Dx(), words)
		mid := r.Min.Y + of(r.Dy(), wideMiddle)
		at.Name = rect(r.Min.X+inside, mid-wideTall/half, of(r.Dx(), wideName), wideTall)
		at.Kind, at.Tip = atlas.Column{X: x, Room: room, TitleY: kind}, atlas.Column{X: x, Room: room, TitleY: kind + tip}
		at.Since = atlas.Column{X: x, Room: room, TitleY: kind + since}
		at.Counted = atlas.Column{X: r.Max.X - sign, Room: counted, TitleY: mid}
		return at
	}
	mid := r.Min.Y + of(r.Dy(), wideMiddle)
	at.Name = named(r.Min.X+inside, mid, of(r.Dx(), tallName), tallTall)
	at.Kind = atlas.Column{X: r.Min.X, Room: r.Dx(), TitleY: mid + tallKind}
	at.Tip = atlas.Column{X: r.Min.X, Room: r.Dx() / half, TitleY: mid + tallTip}
	at.Since, at.SinceEnds = atlas.Column{X: r.Max.X, Room: r.Dx()/half - inside, TitleY: mid + tallTip}, true
	at.Counted = atlas.Column{X: r.Max.X - sign, Room: counted, TitleY: r.Min.Y + of(r.Dy(), tallMiddle)}
	return at
}

func (g *Geometry) choiceAt(r image.Rectangle) ThingAt {
	const (
		inside, tall, wideFrom, kind, tip = 44, 140, 55, 99, 157
		tallName, tallKind, tallTip       = 134, 216, 56
	)
	x, room := r.Min.X+inside, r.Dx()-inside-inside
	if g.Wide() {
		from := r.Min.X + r.Dx()*wideFrom/100
		in := r.Max.X - inside - from
		return ThingAt{Box: r, Name: rect(x, r.Min.Y+(r.Dy()-tall)/2, from-x-inside, tall),
			Kind: atlas.Column{X: from, Room: in, TitleY: r.Min.Y + kind}, Tip: atlas.Column{X: from, Room: in, TitleY: r.Min.Y + tip}}
	}
	from := r.Min.X + r.Dx()*tallTip/100
	return ThingAt{Box: r, Name: rect(x, r.Min.Y+inside/2, room, tallName),
		Kind: atlas.Column{X: x, Room: from - x - inside, TitleY: r.Min.Y + tallKind}, Tip: atlas.Column{X: from, Room: r.Max.X - inside - from, TitleY: r.Min.Y + tallKind}}
}

// OneThing is the page of a pen, an ink or a paper. Fact is where the first of the facts is, each
// Step under the one before.
type OneThing struct {
	Name, Note, Bar image.Rectangle
	Rule            int
	Fact, Head      atlas.Column
	Step            int
	Asks            atlas.Column // what goes with it, in the box of the note
	Sessions        []SessionAt
}

// Thing is that page for one with so many facts: the note has the room the others leave.
func (g *Geometry) Thing(facts int) OneThing {
	const (
		wide, right, nameUp, nameTall, nameEnd, inside = 900, 1000, 160, 124, 30, 10
		rule, first, step, head, over                  = 300, 362, 68, 22, 22
		under, noteEnd, barTall, ask, asks             = 26, 1096, 62, 40, 104
	)
	x, w := g.Across()
	at := OneThing{Rule: rule, Step: step}
	lists := image.Rect(right, atlas.PageTop, x+w, g.End())
	if g.Wide() {
		w = wide
	}
	at.Name = rect(x+inside, nameUp, w-nameEnd, nameTall)
	at.Fact = atlas.Column{X: x, Room: w, TitleY: first}
	at.Head = atlas.Column{X: x, Room: w, TitleY: first + facts*step + head}
	at.Note = image.Rect(x, at.Head.TitleY+over, x+w, noteEnd)
	if !g.Wide() {
		lists = image.Rect(x, noteEnd+under, x+w, g.End())
	}
	at.Asks = atlas.Column{X: x + ask, Room: w - ask - ask, TitleY: at.Note.Min.Y + asks}
	at.Bar = rect(lists.Min.X, lists.Min.Y, lists.Dx(), barTall)
	lists.Min.Y = at.Bar.Max.Y
	for _, r := range atlas.Grid(lists, 1, WithEach, 0) {
		at.Sessions = append(at.Sessions, g.withAt(r))
	}
	return at
}

// withAt is a session beside what it was written with: the two others it was.
func (g *Geometry) withAt(r image.Rectangle) SessionAt {
	const (
		date, stars, starsDown, round, others, label = 52, 370, 38, 15, 2, 110
		wideSaid, wideUsed, wideSample, apart        = 104, 168, 196, 40
		tallSaid, tallUsed, tallFrom, tallWide       = 50, 118, 52, 24
		saidFrom, inside, sampleTop                  = 580, 10, 64
	)
	at := SessionAt{Box: r, Round: round, Stars: image.Pt(r.Min.X+stars+round, r.Min.Y+starsDown), Date: atlas.Column{X: r.Min.X, Room: stars - round, TitleY: r.Min.Y + date}}
	each, y := r.Dx()/others, r.Min.Y+wideUsed
	at.Said = atlas.Column{X: r.Max.X, Room: r.Dx(), TitleY: r.Min.Y + wideSaid}
	at.Sample = image.Rect(r.Min.X+inside, r.Min.Y+wideSample, r.Max.X-apart, r.Max.Y-inside)
	if !g.Wide() {
		each, y = r.Dx()*tallWide/100, r.Min.Y+tallUsed
		at.Said = atlas.Column{X: r.Max.X, Room: r.Dx() - saidFrom, TitleY: r.Min.Y + tallSaid}
		at.Sample = image.Rect(r.Min.X+r.Dx()*tallFrom/100, r.Min.Y+sampleTop, r.Max.X-inside, r.Max.Y-inside)
	}
	for i := range others {
		x := r.Min.X + i*each
		at.Used = append(at.Used, UsedAt{Label: atlas.Column{X: x, Room: label, TitleY: y}, Name: named(x+label, y, each-label-apart, handTall)})
	}
	return at
}

// Of are the buttons of so many groups.
func (k Kinds) Of(groups int) []image.Rectangle {
	if groups <= len(k.Fewer) {
		return k.Fewer
	}
	return k.Groups
}

// kinds has room for the largest group of them, so that the box stays where it is.
func (g *Geometry) kinds() Kinds {
	const (
		groupTall, kindTall, apart, under = 84, 100, 14, 12
		boxTall                           = 180
	)
	inARow, few := [2]int{5, 3}, 3
	if !g.Wide() {
		inARow, few = [2]int{2, 2}, 2
	}
	x, w := g.Across()
	rows := func(y, n, across, tall int) []image.Rectangle {
		down := (n + across - 1) / across
		return atlas.Grid(rect(x, y, w, down*(tall+apart)-apart), across, down, apart)[:n]
	}
	k := Kinds{Groups: rows(atlas.PageTop, KindGroups, inARow[0], groupTall), Fewer: rows(atlas.PageTop, groupsFew, few, groupTall)}
	k.Kinds = rows(k.Groups[KindGroups-1].Max.Y+apart+apart+under, KindsMost, inARow[1], kindTall)
	k.Own = g.writtenBox(x, k.Kinds[KindsMost-1].Max.Y+apart+apart+under, boxTall)
	return k
}

func (g *Geometry) typedWords() TypedWords {
	const typed, tall, says, over = 246, 150, 470, 30
	x, w := g.Across()
	return TypedWords{Typed: rect(x, typed, w, tall), Says: atlas.Column{X: x, Room: w, TitleY: says},
		Keys: keys.Board(image.Pt(x, g.End()-over-keys.Tall(keys.Writing)), w, keys.Writing)}
}

// SessionStrip is what stands over the paper of a session.
type SessionStrip struct {
	Used           [desk.Sorts]image.Rectangle
	Said           [desk.Qualities]Choices
	Earlier, Later image.Rectangle
	Date           atlas.Column
	Delete         image.Rectangle
	Sample, Told   atlas.Column // Told ends at its X
	Rule           int
	Asks           atlas.Column // in place of all that, before it is deleted
	Yes, No        image.Rectangle
}

// choicesOf is how many buttons a quality has: the stars have one for none.
func choicesOf(q desk.Quality) int {
	if q == desk.Stars {
		return q.Most() + 1
	}
	return q.Most()
}

// Choices is a line of words to choose one of, with its label.
type Choices struct {
	Label atlas.Column
	Of    []image.Rectangle
}

func (g *Geometry) sessionStrip() (s SessionStrip, pad writing.Geometry) {
	const (
		side, usedTop, usedTall, choiceTall, gap, columns = 54, 166, 104, 78, 12, 50
		wideTop, tallTop, tallStep, labelDown             = 286, 288, 92, 52
		shortLabel, longLabel, tallLabel                  = 150, 240, 460
		arrow, dateRoom, dateDown, drop, under, rule      = 88, 420, 54, 220, 46, 20
		page, first, sampleRoom                           = 1200, 100, 300
		asks, asksWide, asksTall                          = 90, 480, 96
	)
	x, w := side, g.Width-side-side
	copy(s.Used[:], atlas.Row(x, usedTop, w, usedTall, len(s.Used)))
	line := func(q desk.Quality, x, y, w, label int) {
		s.Said[q] = Choices{Label: atlas.Column{X: x, Room: label - gap, TitleY: y + labelDown},
			Of: atlas.Grid(rect(x+label, y, w-label, choiceTall), choicesOf(q), 1, gap)}
	}
	y := tallTop
	if g.Wide() {
		y = wideTop
		half := (w - columns) / 2
		other, next := x+half+columns, y+choiceTall+gap+gap/3
		line(desk.Flow, x, y, half, shortLabel)
		line(desk.Feel, other, y, half, shortLabel)
		line(desk.Feather, x, next, half, longLabel)
		line(desk.Stars, other, next, half, shortLabel)
		y = next + choiceTall + gap + gap/3
	} else {
		for q := range desk.Qualities {
			line(q, x, y, w, tallLabel)
			y += tallStep
		}
	}
	s.Earlier = rect(x, y, arrow, choiceTall)
	s.Later = s.Earlier.Add(image.Pt(arrow+dateRoom, 0))
	s.Date = atlas.Column{X: x + arrow + dateRoom/2, Room: dateRoom - gap, TitleY: y + dateDown}
	s.Delete = rect(x+w-drop, y, drop, choiceTall)
	told := y + choiceTall + under
	s.Sample, s.Told = atlas.Column{X: x, Room: sampleRoom, TitleY: told}, atlas.Column{X: x + w, Room: w - sampleRoom, TitleY: told}
	s.Rule = told + rule
	s.Asks = atlas.Column{X: x, Room: w, TitleY: usedTop + asks}
	buttons := atlas.Row(x, s.Rule-rule-asksTall, asksWide*2, asksTall, 2)
	s.Yes, s.No = buttons[0], buttons[1]
	pad = writing.For(g.Geometry.Geometry, g.MenuControl)
	return s, pad.Under(s.Rule-pad.Area.Min.Y, page, first)
}

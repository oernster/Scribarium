package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/writing"

	"scribarium/internal/application"
	"scribarium/internal/domain/desk"
	"scribarium/internal/ui/paint"
)

// deskPainter draws the pages of the reader's own desk.
type deskPainter interface {
	MyDesk(h worded.Head, of application.MyDeskPage, page int) atlas.Drawn
	OneThing(h worded.Head, of application.ThingPage, page int) atlas.Drawn
	Choosing(h worded.Head, of application.ChoosingPage, page int) atlas.Drawn
	Entering(h worded.Head, of application.EntryPage) atlas.Drawn
	DeskKinds(h worded.Head, of application.KindsPage) atlas.Drawn
	TypedWords(h worded.Head, of application.WordsPage) atlas.Drawn
	Session(of func() application.SessionPage) writing.Drawer
	Rewritten(frame *image.RGBA, box writing.Box, w ink.Words, part image.Rectangle)
}

func (a *pages) myDesk(p Painter, _ string) atlas.Drawn {
	page := a.view.page
	if !a.view.turned {
		page = loop.LastLookedAt
	}
	switch h := a.desk.Head(); a.desk.DeskView() {
	case application.OneThing, application.DeletingThing:
		return p.OneThing(h, a.desk.TheThing(), page)
	case application.ChoosingThing:
		return p.Choosing(h, a.desk.TheChoosing(), page)
	case application.EnteringThing:
		return p.Entering(h, a.desk.TheEntry())
	case application.ChoosingKind:
		return p.DeskKinds(h, a.desk.TheKinds())
	case application.TypingWords:
		return p.TypedWords(h, a.desk.TheWords())
	default:
		return p.MyDesk(h, a.desk.TheDesk(), page)
	}
}

// myDeskTap answers a tap on one of them. What was turned to stays only where the same list still
// shows.
func (a *pages) myDeskTap(p Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.AskDeleteThing:
		a.desk.AskDelete()
		return
	case paint.KeepThing:
		a.desk.KeepThing()
		return
	}
	a.view = view{}
	switch s.Act {
	case paint.SeeTab:
		if s.At == 0 {
			a.desk.SeeSessions()
		} else {
			a.desk.SeeMyThings(desk.Sort(s.At - 1))
		}
	case paint.OpenSession:
		a.desk.OpenSession(a.desk.TheDesk().Written[s.At].Number)
	case paint.OpenThing:
		a.desk.SeeThing(a.desk.TheDesk().Things[s.At].Number)
	case paint.OpenWith:
		a.desk.OpenSession(a.desk.TheThing().Sessions[s.At].Number)
	case paint.NewSession:
		a.desk.NewSession()
	case paint.NewSessionWith:
		a.desk.NewSessionWith()
	case paint.DeleteThing:
		a.desk.DeleteThing()
	case paint.UseThing:
		a.desk.UseThing(s.At)
	case paint.UseNone:
		a.desk.UseNone()
	case paint.BackToSession:
		a.desk.BackToSession()
	default:
		a.entryTap(p, s)
	}
}

// entryTap answers a tap on the pages a thing is added or changed on or on the way to them.
func (a *pages) entryTap(p Painter, s atlas.Spot) {
	switch s.Act {
	case paint.AddThing:
		a.desk.AddThing(desk.Sort(s.At))
	case paint.ChangeThing:
		a.desk.ChangeThing()
	case paint.TypeBox:
		a.desk.TypeBox(application.DeskBox(s.At))
	case paint.ClearBox:
		a.desk.ClearBox(application.DeskBox(s.At))
	case paint.ChooseKind:
		a.desk.ChooseKind()
	case paint.MoveDay:
		a.desk.MoveSince(application.DayPart, s.At)
	case paint.MoveMonth:
		a.desk.MoveSince(application.MonthPart, s.At)
	case paint.MoveYear:
		a.desk.MoveSince(application.YearPart, s.At)
	case paint.SaveThing:
		a.desk.SaveThing()
	case paint.LeaveEntry:
		a.desk.LeaveEntry()
	case paint.DeskKey:
		k := p.Geometry().MyDesk.Words.Keys[s.At]
		a.desk.TypeKey(k.Types, k.Does == keys.Delete)
	case paint.PutTyped:
		a.desk.PutTyped()
	case paint.LeaveTyping:
		a.desk.LeaveTyping()
	case paint.SeeKinds:
		a.desk.SeeKinds(s.At)
	case paint.TakeKind:
		a.desk.TakeKind(s.At)
	case paint.UseKind:
		a.desk.UseKind()
	case paint.LeaveKind:
		a.desk.LeaveKind()
	}
}

// deskBoxes are the boxes of the page showing as the shared ones are written in.
type deskBoxes struct {
	desk    *application.Desk
	painter Painter
	of      []application.DeskBox
	alters  *bool
}

// Boxes are those of the page showing; nil for one with none.
func (a *pages) Boxes(l surface.Layout) writing.Boxed {
	if a.desk.OnTrace() {
		return traceBox{a.desk, a.painters.For(l), &a.leaves}
	}
	of := a.desk.BoxesShowing()
	if of == nil {
		return nil
	}
	return deskBoxes{a.desk, a.painters.For(l), of, &a.alters}
}

func (b deskBoxes) Boxes() []writing.Box {
	g := b.painter.Geometry()
	if b.of[0] == application.KindBox {
		return []writing.Box{g.MyDesk.Kinds.Own}
	}
	return g.Entry(len(b.of), b.desk.TheEntry().Lost != "").Boxes
}

func (b deskBoxes) Words(i int) ink.Words { return b.desk.WordsIn(b.of[i]) }

func (b deskBoxes) Put(i int, w ink.Words) {
	*b.alters = b.desk.WriteIn(b.of[i], w) || *b.alters
}

func (b deskBoxes) Jot(i int) *notebook.Notebook { return b.desk.Kit().Jot(b.Words(i).Strokes) }

func (b deskBoxes) Draw(frame *image.RGBA, i int, w ink.Words, part image.Rectangle) {
	b.painter.Rewritten(frame, b.Boxes()[i], w, part)
}

// Keep saves nothing, since the reader asks for that; it says whether what was written changed
// something else on the page.
func (b deskBoxes) Keep() (says bool) {
	says, *b.alters = *b.alters, false
	return says
}

// Pad is the notebook of the session showing (FR-091), which the reader leaves for the page it was
// opened from; nil on any other page.
func (a *pages) Pad() *loop.Pad {
	if _, showing := a.desk.TheSession(); !showing {
		return nil
	}
	asks := &asked{desk: a.desk}
	drawers := loop.Painters[writing.Drawer]{
		Landscape: a.painters.Landscape.Session(asks.page), Portrait: a.painters.Portrait.Session(asks.page),
	}
	return &loop.Pad{
		Notebook: a.desk.WriteSession(),
		Drawer:   func(l surface.Layout) writing.Drawer { return drawers.For(l) },
		Own:      asks.tap,
		Left: func() {
			a.desk.LeaveSession()
			a.view = view{}
		},
	}
}

// asked is the session being written in with whether it is to be deleted being asked.
type asked struct {
	desk *application.Desk
	asks bool
	told string // what was last said of a change that could not be saved
}

// page is the session as its strip shows it.
func (a *asked) page() application.SessionPage {
	of, _ := a.desk.TheSession()
	if a.asks {
		of.Asks = a.desk.AskDeleteSession()
	}
	return of
}

// tap answers a tap on the strip. The sample is saved before the page of the reader's things takes
// the notebook's place; where it cannot be, the notebook stays.
func (a *asked) tap(s writing.Spot, n *notebook.Notebook) writing.Then {
	note := ""
	a.asks = s.Act == paint.AskSession
	switch s.Act {
	case paint.ChooseUsed:
		if n.Unsaved() {
			n.Saved(n.Saving()())
		}
		if n.Unsaved() {
			return writing.Stays
		}
		a.desk.ChooseThing(desk.Sort(s.At))
		return writing.Taken
	case paint.SayOf:
		q, word := paint.Said(s.At)
		note = a.desk.SaySession(q, word)
	case paint.MoveSession:
		note = a.desk.MoveSession(s.At)
	case paint.DeleteSession:
		dropped := false
		if note, dropped = a.desk.DropSession(); dropped {
			return writing.Taken
		}
	}
	if note != "" || n.Note() == a.told {
		n.Tell(note)
	}
	a.told = note
	return writing.Stays
}

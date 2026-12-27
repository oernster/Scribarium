package shot

import (
	"remarkablepro-common/application/logging"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/writing"

	"scribarium/internal/application"
	"scribarium/internal/domain/desk"
	"scribarium/internal/ui/paint"
)

// deskShots are those of the reader's own desk with the sample on it.
func deskShots(add adds, p *paint.Painter, d *application.Desk, log logging.Logger) {
	list := func(name string) { add(name, p.MyDesk(d.Head(), d.TheDesk(), 0)) }
	d.Show(application.MyDesk)
	list("desk-sessions")
	d.SeeMyThings(desk.Pen)
	list("desk-pens")
	d.SeeMyThings(desk.Ink)
	list("desk-inks")
	d.SeeThing(fountain)
	add("desk-pen", p.OneThing(d.Head(), d.TheThing(), 0))
	d.AskDelete()
	add("desk-delete", p.OneThing(d.Head(), d.TheThing(), 0))
	d.KeepThing()
	d.SeeThing(blueBlack)
	add("desk-ink", p.OneThing(d.Head(), d.TheThing(), 0))
	d.SeeMyThings(desk.Pen)
	d.AddThing(desk.Pen)
	d.WriteIn(application.NameBox, byHand("green glass pen"))
	d.WriteIn(application.TipBox, byHand("glass, fine"))
	d.ChooseKind()
	kinds := d.TheKinds()
	for i := range kinds.Groups {
		if d.SeeKinds(i); len(d.TheKinds().Kinds) > len(kinds.Kinds) {
			kinds = d.TheKinds()
		}
	}
	kinds.Chosen = 0
	add("desk-kind", p.DeskKinds(d.Head(), kinds))
	d.LeaveKind()
	add("desk-add", p.Entering(d.Head(), d.TheEntry()))
	d.TypeBox(application.MakerBox)
	d.TypeKey("a", false)
	add("desk-typing", p.TypedWords(d.Head(), d.TheWords()))
	d.LeaveTyping()
	d.LeaveEntry()
	d.SeeSessions()
	d.OpenSession(d.TheDesk().Written[0].Number)
	session := p.Session(func() application.SessionPage {
		s, _ := d.TheSession()
		return s
	})
	frame := func(name string, of writing.Drawn) { add(name, atlas.Drawn{Frame: of.Frame, Cut: of.Cut}) }
	frame("desk-session", session.Page(d.WriteSession(), writing.Look{}))
	asks := p.Session(func() application.SessionPage {
		return application.SessionPage{Asks: d.AskDeleteSession()}
	})
	frame("desk-session-delete", asks.Page(d.WriteSession(), writing.Look{}))
	d.ChooseThing(desk.Pen)
	add("desk-choose", p.Choosing(d.Head(), d.TheChoosing(), 0))
	d.BackToSession()
	d.LeaveSession()
	emptyShots(add, p, application.Open(d.Sources, nothing(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log))
}

// emptyShots are those of a desk with nothing on it, on a tablet that cannot keep anything.
func emptyShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.MyDesk)
	add("desk-empty", p.MyDesk(d.Head(), d.TheDesk(), 0))
	d.AddThing(desk.Pen)
	d.WriteIn(application.NameBox, byHand("green glass pen"))
	d.WriteIn(application.TipBox, byHand("glass, fine"))
	d.SaveThing()
	add("desk-not-saved", p.Entering(d.Head(), d.TheEntry()))
}

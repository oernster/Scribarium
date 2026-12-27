package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/writing"

	"scribarium/internal/application"
	"scribarium/internal/domain/desk"
	"scribarium/internal/ui/layout"
)

// sorts are those a thing on the desk may be.
var sorts = []desk.Sort{desk.Pen, desk.Ink, desk.Paper}

// longName is a name as long as the board of keys takes on one line of a list.
const longName = "piston fountain pen, green"

// FR-090: every kind that may be chosen has its button, with room for the most there are; all
// the words fit.
func TestTheKindsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.MyDesk)
		for _, of := range sorts {
			r.SeeMyThings(of)
			r.AddThing(of)
			r.ChooseKind()
			groups := r.TheKinds().Groups
			if len(groups) > layout.KindGroups {
				r.Errorf("%d groups have %d buttons", len(groups), layout.KindGroups)
			}
			for i, name := range groups {
				r.SeeKinds(i)
				kinds := r.TheKinds().Kinds
				if len(kinds) > layout.KindsMost {
					r.Errorf("%s: %d kinds have %d buttons", name, len(kinds), layout.KindsMost)
				}
				r.Letters(name, name+strings.Join(kinds, ""))
				r.TakeKind(len(kinds) - 1)
				r.Fits("the kinds of "+name, r.p.DeskKinds(r.Head(), r.TheKinds()))
				r.UseKind()
				r.Fits("an entry of "+name, r.p.Entering(r.Head(), r.TheEntry()))
				r.ChooseKind()
			}
			r.LeaveKind()
			r.LeaveEntry()
		}
	})
}

// FR-090 to FR-094: each page of the desk holds its words, empty, with the longest names typed and
// with every word that may be chosen.
func TestTheDeskFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.MyDesk)
		lists := func(what string) {
			r.SeeSessions()
			r.EachPage(what+" sessions", func(page int) atlas.Drawn { return r.p.MyDesk(r.Head(), r.TheDesk(), page) })
			for _, of := range sorts {
				r.SeeMyThings(of)
				r.EachPage(what+" "+application.DeskTabs()[int(of)+1], func(page int) atlas.Drawn { return r.p.MyDesk(r.Head(), r.TheDesk(), page) })
			}
		}
		lists("no")
		for _, of := range sorts {
			for range layout.ThingsEach + 1 {
				r.AddThing(of)
				for _, b := range r.BoxesShowing() {
					r.TypeBox(b)
					r.Fits("typing", r.p.TypedWords(r.Head(), r.TheWords()))
					r.LeaveTyping()
					r.WriteIn(b, ink.Words{Typed: longName})
				}
				r.Fits("an entry", r.p.Entering(r.Head(), r.TheEntry()))
				r.SaveThing()
			}
			r.Fits("a thing with no session", r.p.OneThing(r.Head(), r.TheThing(), 0))
			for range layout.WithEach + 1 {
				r.NewSessionWith()
				r.LeaveSession()
			}
			r.EachPage("a thing", func(page int) atlas.Drawn { return r.p.OneThing(r.Head(), r.TheThing(), page) })
			r.AskDelete()
			r.Fits("deleting it", r.p.OneThing(r.Head(), r.TheThing(), 0))
			r.KeepThing()
		}
		r.NewSession()
		for _, of := range sorts {
			r.ChooseThing(of)
			r.EachPage("choosing", func(page int) atlas.Drawn { return r.p.Choosing(r.Head(), r.TheChoosing(), page) })
			r.UseThing(0)
		}
		pad := r.p.Session(func() application.SessionPage {
			of, _ := r.TheSession()
			return of
		})
		for q := range desk.Qualities {
			for word := range q.Most() {
				if note := r.SaySession(q, word+1); note != "" {
					r.Fatal(note)
				}
				r.strip("a session", pad.Page(r.WriteSession(), writing.Look{}))
			}
		}
		asks := r.p.Session(func() application.SessionPage {
			return application.SessionPage{Asks: r.AskDeleteSession()}
		})
		r.strip("deleting a session", asks.Page(r.WriteSession(), writing.Look{}))
		r.LeaveSession()
		lists("some")
	})
}

// strip holds that nothing over a session's paper was cut.
func (r rig) strip(what string, of writing.Drawn) {
	r.Helper()
	r.Fits(what, atlas.Drawn{Frame: of.Frame, Cut: of.Cut})
}

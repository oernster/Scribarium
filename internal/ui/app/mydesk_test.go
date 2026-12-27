package app

import (
	"errors"
	"fmt"
	"image"
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/writing"

	"scribarium/internal/application"
	"scribarium/internal/domain/desk"
	"scribarium/internal/ui/layout"
	"scribarium/internal/ui/paint"
	"scribarium/testkit"
)

// spelt is a name as a test reads it: its letters, else how many strokes it has.
func spelt(n application.Named) string {
	if len(n.Words.Strokes) > 0 {
		return fmt.Sprintf("%d strokes", len(n.Words.Strokes))
	}
	return n.Words.Typed + n.Else
}

// recounted are sessions as a test reads them.
func recounted(of []application.SessionLine) string {
	var out []string
	for _, l := range of {
		var used []string
		for _, u := range l.Used {
			used = append(used, spelt(u.Name))
		}
		out = append(out, fmt.Sprintf("%s with %s, %d stars, sample %d", l.Date, strings.Join(used, ", "), l.Stars, len(l.Sample())))
	}
	return strings.Join(out, "; ")
}

func (p drawn) MyDesk(h worded.Head, of application.MyDeskPage, page int) atlas.Drawn {
	var things []string
	for _, l := range of.Things {
		things = append(things, spelt(l.Name))
	}
	return p.Said(p.Painter.MyDesk(h, of, page), "desk %d, page %d: %s%s.", of.Sort, page, recounted(of.Written), strings.Join(things, ", "))
}

func (p drawn) OneThing(h worded.Head, of application.ThingPage, page int) atlas.Drawn {
	var facts []string
	for _, f := range of.Facts {
		facts = append(facts, f.Label+" "+spelt(f.Value))
	}
	return p.Said(p.Painter.OneThing(h, of, page), "thing %s, page %d: %s. %s. %s", spelt(of.Name), page, strings.Join(facts, ", "), recounted(of.Sessions), of.Asks)
}

func (p drawn) Choosing(h worded.Head, of application.ChoosingPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Choosing(h, of, page), "%s %d to choose, %d chosen", h.Title, len(of.Things), of.Chosen)
}

func (p drawn) Entering(h worded.Head, of application.EntryPage) atlas.Drawn {
	var boxes []string
	for _, b := range of.Boxes {
		boxes = append(boxes, spelt(application.Named{Words: b.Words}))
	}
	return p.Said(p.Painter.Entering(h, of), "%s: [%s], kind %s, since %s. %s", h.Title, strings.Join(boxes, "|"), spelt(of.Kind), strings.Join(of.Since[:], " "), of.Lost)
}

func (p drawn) DeskKinds(h worded.Head, of application.KindsPage) atlas.Drawn {
	return p.Said(p.Painter.DeskKinds(h, of), "kinds of group %d, %d chosen, own %s.", of.Group, of.Chosen, spelt(application.Named{Words: of.Own.Words}))
}

func (p drawn) TypedWords(h worded.Head, of application.WordsPage) atlas.Drawn {
	return p.Said(p.Painter.TypedWords(h, of), "%s: %q", h.Title, of.Typed)
}

func (p drawn) Session(of func() application.SessionPage) writing.Drawer {
	return p.Writes(p.Painter.Session(of))
}

// Rewritten is drawn beside the frame, which says what was drawn whole.
func (p drawn) Rewritten(frame *image.RGBA, box writing.Box, w ink.Words, part image.Rectangle) {
	p.Painter.Rewritten(image.NewRGBA(frame.Rect), box, w, part)
}

// The names given in these tests.
const (
	quill = "ab"
	black = "c"
)

// thing is one kept with a typed name.
func thing(n int, of desk.Sort, name string) desk.Thing {
	return desk.Thing{N: n, Sort: of, Name: ink.Words{Typed: name}, Since: testkit.Today}
}

// atDesk is the app on the subject with a pen and an ink on the desk.
func atDesk(t *testing.T) *rig {
	t.Helper()
	r := newRig(t)
	if err := r.own.Things.Write([]desk.Thing{thing(1, desk.Pen, quill), thing(2, desk.Ink, black)}); err != nil {
		t.Fatal(err)
	}
	r.start()
	r.Sees("front")
	r.Does(atlas.Open, len(application.Subjects)-1)
	r.Sees("desk 0, page")
	return r
}

// opens taps what opens the notebook of a session.
func (r *rig) opens(act atlas.Act) {
	r.T.Helper()
	r.Does(act, 0)
	r.Sees("notebook")
}

// strip taps a place over a session's paper once it is there.
func (r *rig) strip(act writing.Act, at int) {
	r.T.Helper()
	commonkit.Eventually(r.T, fmt.Sprintf("the place that does %d at %d", act, at), func() bool {
		_, there := r.Places.Pad.Has(act, at)
		return there
	})
	r.Pens(act, at)
}

// line draws a line across an area of the page showing, all of it taken by the app.
func (r *rig) line(in image.Rectangle, nib surface.Nib) {
	r.T.Helper()
	y := (in.Min.Y + in.Max.Y) / 2
	r.Screen.Stroke(nib, image.Pt(in.Min.X+100, y), image.Pt(in.Min.X+250, y+3), image.Pt(in.Min.X+400, y))
	commonkit.Eventually(r.T, "the pen's movements taken", func() bool { return len(r.Screen.Pens()) == 0 })
}

// again has the page drawn whole again, to see what is on it.
func (r *rig) again(parts ...string) {
	r.T.Helper()
	r.Screen.Turn(r.T, r.Screen.Layout())
	r.Sees(parts...)
}

// entry is a box of the page a pen is added on, as the tablet is held.
func (r *rig) entry(box application.DeskBox) image.Rectangle {
	g := layout.For(r.Screen.Layout())
	return g.Entry(3, false).Boxes[box].Area
}

// FR-001, FR-008, FR-090: the subject opens from its tile, its lists show from their tabs and it
// turns with the tablet.
func TestMyDeskOpens(t *testing.T) {
	t.Parallel()
	r := atDesk(t)
	r.Does(paint.SeeTab, 1)
	r.Sees("desk 0", quill+".")
	r.Does(paint.SeeTab, 2)
	r.Sees("desk 1", black+".")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("desk 1", black+".")
	r.Does(paint.SeeTab, 0)
	r.Sees("desk")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-090, FR-092: a pen is named with the pen or the keys, given a kind and a day and saved; only
// then is it on the desk.
func TestAPenIsAdded(t *testing.T) {
	t.Parallel()
	r := opened(t, application.MyDesk)
	r.Sees("desk")
	r.Does(paint.AddThing, int(desk.Pen))
	r.Sees("Add a pen: [||], kind not said, since 26 Dec 2026")
	r.line(r.entry(application.NameBox), surface.Plain)
	r.again("Add a pen: [1 strokes||]")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("[1 strokes||]")
	r.line(r.entry(application.TipBox), surface.Plain)
	r.again("[1 strokes||1 strokes]")
	r.Does(paint.ClearBox, int(application.TipBox))
	r.Sees("[1 strokes||]")
	r.Screen.Turn(t, surface.Portrait)
	r.Sees("[1 strokes||]")
	r.Does(paint.TypeBox, int(application.MakerBox))
	r.Sees(`Maker of your pen: ""`)
	board := layout.For(surface.Portrait).MyDesk.Words.Keys
	r.Press(paint.DeskKey, board, "a", keys.Typing)
	r.Sees(`: "a"`)
	r.Press(paint.DeskKey, board, "b", keys.Typing)
	r.Sees(`: "ab"`)
	r.Press(paint.DeskKey, board, "", keys.Delete)
	r.Sees(`: "a"`)
	r.Does(paint.PutTyped, 0)
	r.Sees("[1 strokes|a|]")
	r.Does(paint.TypeBox, int(application.MakerBox))
	r.Sees(`: "a"`)
	r.Does(paint.LeaveTyping, 0)
	r.Sees("[1 strokes|a|]")
	r.Does(paint.MoveDay, -1)
	r.Sees("since 25 Dec 2026")
	r.Does(paint.MoveMonth, -1)
	r.Sees("since 25 Nov 2026")
	r.Does(paint.MoveYear, -1)
	r.Sees("since 25 Nov 2025")
	r.Does(paint.SaveThing, 0)
	r.Sees("thing 1 strokes", "Maker a", "Kept since 25 November 2025")
	r.Does(paint.ChangeThing, 0)
	r.Sees("[1 strokes|a|]")
	r.Does(paint.LeaveEntry, 0)
	r.Sees("thing 1 strokes")
}

// FR-090: a kind is chosen from those of the Collection or given in the reader's own words, whose
// writing takes the mark off the one chosen at once.
func TestAKindIsChosen(t *testing.T) {
	t.Parallel()
	r := opened(t, application.MyDesk)
	r.Sees("desk")
	r.Does(paint.AddThing, int(desk.Pen))
	r.Sees("kind not said")
	r.Does(paint.ChooseKind, 0)
	r.Sees("kinds of group", "-1 chosen")
	r.Does(paint.SeeKinds, 1)
	r.Sees("kinds of group 1, -1 chosen")
	r.Does(paint.TakeKind, 0)
	r.Sees("kinds of group 1, 0 chosen")
	r.line(layout.For(surface.Portrait).MyDesk.Kinds.Own.Area, surface.Plain)
	r.Sees("kinds of group 1, -1 chosen, own 1 strokes.")
	r.Does(paint.UseKind, 0)
	r.Sees("kind 1 strokes")
	r.Does(paint.ChooseKind, 0)
	r.Sees("own 1 strokes.")
	r.Does(paint.TakeKind, 0)
	r.Sees("0 chosen, own .")
	r.Does(paint.LeaveKind, 0)
	r.Sees("kind 1 strokes")
}

// FR-094: what cannot be saved is said over the boxes, which are written in where they then stand.
func TestAPenThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	r := atDesk(t)
	r.Does(paint.SeeTab, 1)
	r.Sees(quill + ".")
	r.Does(paint.AddThing, int(desk.Pen))
	r.Sees("Add a pen: [||]")
	r.line(r.entry(application.NameBox), surface.Plain)
	r.again("[1 strokes||]")
	r.own.Things.Err = errors.New("no room is left")
	r.Does(paint.SaveThing, 0)
	r.Sees("[1 strokes||]", "Not saved")
	g := layout.For(surface.Portrait)
	r.line(g.Entry(3, true).Boxes[application.TipBox].Area, surface.Plain)
	r.again("[1 strokes||1 strokes]", "Not saved")
	r.own.Things.Err = nil
	r.Does(paint.SaveThing, 0)
	r.Sees("thing 1 strokes", "Nib or tip 1 strokes")
}

// FR-091, FR-093: a session is written with what is on the desk, says how it wrote and keeps its
// sample; it opens again from the page of the pen and is deleted only once asked.
func TestASessionIsWritten(t *testing.T) {
	t.Parallel()
	const none = 0
	r := atDesk(t)
	r.opens(paint.NewSession)
	r.strip(paint.ChooseUsed, int(desk.Pen))
	r.Sees("Which pen did you use? 1 to choose, -1 chosen")
	r.opens(paint.UseThing)
	r.strip(paint.ChooseUsed, int(desk.Pen))
	r.Sees("Which pen did you use? 1 to choose, 0 chosen")
	r.opens(paint.BackToSession)
	r.strip(paint.ChooseUsed, int(desk.Ink))
	r.Sees("Which ink did you use?")
	r.opens(paint.UseNone)
	r.strip(paint.SayOf, paint.Saying(desk.Stars, 4))
	r.strip(paint.MoveSession, -1)
	r.line(layout.For(surface.Portrait).MyDesk.Pad.Area, surface.Plain)
	r.Pens(writing.Finish, 0)
	r.Sees("25 December 2026 with "+quill, "4 stars, sample 1")
	r.opens(paint.OpenSession)
	r.strip(paint.SayOf, paint.Saying(desk.Stars, none))
	r.Pens(writing.Finish, 0)
	r.Sees("0 stars, sample 1")
	r.Does(paint.SeeTab, 1)
	r.Sees(quill + ".")
	r.Does(paint.OpenThing, 0)
	r.Sees("thing "+quill, "25 December 2026")
	r.opens(paint.OpenWith)
	r.strip(paint.AskSession, 0)
	r.strip(paint.KeepSession, 0)
	r.strip(paint.AskSession, 0)
	r.strip(paint.DeleteSession, 0)
	r.Sees("thing "+quill, "26 December 2026. . ")
}

// FR-091, FR-094: where a sample cannot be saved, the page of the pens does not take its place; a
// session that cannot be deleted stays too.
func TestASampleThatCannotBeSavedStays(t *testing.T) {
	t.Parallel()
	r := atDesk(t)
	r.opens(paint.NewSession)
	r.strip(paint.ChooseUsed, int(desk.Ink))
	r.Sees("Which ink did you use?")
	r.opens(paint.UseThing)
	r.strip(paint.MoveSession, 1)
	r.own.Samples.Set(nil, errors.New("no room is left"), nil)
	r.line(layout.For(surface.Portrait).MyDesk.Pad.Area, surface.Plain)
	r.strip(paint.ChooseUsed, int(desk.Pen))
	r.again("notebook")
	r.own.Samples.Set(nil, nil, nil)
	r.strip(paint.ChooseUsed, int(desk.Pen))
	r.Sees("Which pen did you use?")
	r.opens(paint.BackToSession)
	r.own.Sessions.Err = errors.New("no room is left")
	r.strip(paint.AskSession, 0)
	r.strip(paint.DeleteSession, 0)
	r.again("notebook")
}

// FR-093: a pen is deleted only once its page has asked; a session begun from its page is with it.
func TestAPenIsDeleted(t *testing.T) {
	t.Parallel()
	r := atDesk(t)
	r.Does(paint.SeeTab, 1)
	r.Sees(quill + ".")
	r.Does(paint.OpenThing, 0)
	r.Sees("thing " + quill)
	r.opens(paint.NewSessionWith)
	r.Pens(writing.Finish, 0)
	r.Sees("thing "+quill, "26 December 2026 with "+quill)
	r.Does(paint.AskDeleteThing, 0)
	r.Sees("Its one session stays")
	r.Does(paint.KeepThing, 0)
	r.Sees("thing "+quill, "sample 0. ")
	r.Does(atlas.Go, atlas.NavNotes)
	r.Sees("notebook")
	r.Pens(writing.Finish, 0)
	r.Sees("thing " + quill)
	r.Does(paint.AskDeleteThing, 0)
	r.Sees("stays")
	r.Does(paint.DeleteThing, 0)
	r.Sees("desk 0, page", ": .")
}

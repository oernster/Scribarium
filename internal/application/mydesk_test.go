package application_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"

	. "scribarium/internal/application"
	own "scribarium/internal/domain/desk"
)

var errFull = errors.New("no room")

// written is something written by hand.
var written = ink.Words{Strokes: []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 1, Y: 1, W: 2}, {X: 9, Y: 9, W: 2}})}}

// book is a notebook with a page of it.
func book() ink.Book {
	return ink.Book{Pages: []ink.Page{{Layers: []ink.Layer{{Strokes: written.Strokes}}}}}
}

// adds puts a thing with a typed name on the desk and answers its number.
func (d desk) adds(of own.Sort, name string) int {
	d.AddThing(of)
	d.WriteIn(NameBox, ink.Words{Typed: name})
	d.SaveThing()
	return d.Page().MyDesk.Thing
}

// again is the app started once more over what was kept.
func (d desk) again() desk {
	d.Desk = Open(d.Sources, d.own.Kept(), d.kept, d.books, d.log)
	return d
}

// atMyDesk is the desk with the subject showing.
func atMyDesk() desk {
	d := opened()
	d.Show(MyDesk)
	return d
}

// lines are the names in letters of the things listed.
func (d desk) lines(of own.Sort) (out []string) {
	d.SeeMyThings(of)
	for _, l := range d.TheDesk().Things {
		out = append(out, l.Name.Words.Typed+l.Name.Else)
	}
	return out
}

// FR-090: a pen is kept with its name, kind, maker, tip and date and is there after a restart; an
// ink and a paper are listed apart and have no tip.
func TestAPenIsKept(t *testing.T) {
	t.Parallel()
	d := atMyDesk()
	d.AddThing(own.Pen)
	same(t, "the title", d.Head().Title, "Add a pen")
	same(t, "the boxes", len(d.TheEntry().Boxes), 3)
	d.WriteIn(NameBox, written)
	d.TypeBox(TipBox)
	same(t, "the title", d.Head().Title, "Nib or tip of your pen")
	d.TypeKey("m", false)
	d.TypeKey("s", false)
	d.TypeKey("", true)
	same(t, "what was typed", d.TheWords(), WordsPage{Typed: "m", Says: "You can write it with the pen in its box as well."})
	d.PutTyped()
	d.TypeBox(NameBox)
	same(t, "typing over a hand", d.TheWords().Says, "What you type takes the place of what you wrote by hand.")
	d.LeaveTyping()
	d.ChooseKind()
	d.SeeKinds(slices.Index(d.TheKinds().Groups, "Dip pens"))
	d.TakeKind(0)
	kind := d.TheKinds().Kinds[0]
	same(t, "the kind chosen", d.TheKinds().Chosen, 0)
	d.UseKind()
	d.MoveSince(DayPart, -5)
	d.MoveSince(MonthPart, -8)
	d.MoveSince(YearPart, -2)
	since := d.TheEntry().Since
	same(t, "the day", strings.Join(since[:], " "), "21 Apr 2024")
	d.SaveThing()
	same(t, "its page", d.DeskView(), OneThing)
	same(t, "the title", d.Head().Title, "My pen")

	d = d.again()
	d.Show(MyDesk)
	d.adds(own.Ink, "blue black")
	same(t, "the boxes of an ink", len(d.TheThing().Facts), 3)
	d.SeeMyThings(own.Pen)
	pens := d.TheDesk()
	if len(pens.Things) != 1 {
		t.Fatalf("%d pens", len(pens.Things))
	}
	of := pens.Things[0]
	same(t, "the pen", strings.Join([]string{of.Kind.Else, of.Tip.Words.Typed, of.Since, of.Sessions}, "; "), kind+"; m; kept since 21 April 2024; no sessions")
	same(t, "its name by hand", len(of.Name.Words.Strokes), 1)
	d.SeeThing(of.Number)
	var facts []string
	for _, f := range d.TheThing().Facts {
		facts = append(facts, f.Label+": "+f.Value.Words.Typed+f.Value.Else)
	}
	same(t, "what is said of it", strings.Join(facts, "; "), "Kind: "+kind+"; Maker: not said; Nib or tip: m; Kept since: 21 April 2024")
	same(t, "its name in the notes", d.keyed(of.Number), kind+" of yours")
}

// keyed is what the shared notes call a thing once something is written on it.
func (d desk) keyed(n int) string {
	d.SeeThing(n)
	if err := d.books.Write("desk-"+string(rune('0'+n)), book()); err != nil {
		return err.Error()
	}
	d.Wrote()
	return d.Notes()[0].Name
}

// FR-090: a kind that is not held stands in the reader's own words, which take the place of a kind
// that was chosen; the kinds offered are those of the other pages.
func TestAKindOfOnesOwn(t *testing.T) {
	t.Parallel()
	d := atMyDesk()
	for of, want := range map[own.Sort]struct{ group, from, asks string }{
		own.Pen: {"Reservoir pens", "the Collection", "What kind of pen is it?"}, own.Ink: {"Inks made for a modern pen", "Inks", "What kind of ink is it?"}, own.Paper: {"Paper", "Surfaces", "What kind of paper is it?"},
	} {
		d.AddThing(of)
		d.ChooseKind()
		same(t, "where its kinds are from", d.Head().Credit, "The kinds are those of "+want.from+".")
		p := d.TheKinds()
		same(t, "the group shown first", p.Groups[p.Group], want.group)
		same(t, "none is chosen", p.Chosen, -1)
		d.TakeKind(1)
		same(t, "one is", d.TheKinds().Chosen, 1)
		same(t, "writing lets it go", d.WriteIn(KindBox, written), true)
		same(t, "none is chosen", d.TheKinds().Chosen, -1)
		same(t, "writing on changes nothing else", d.WriteIn(KindBox, written), false)
		d.TypeBox(KindBox)
		same(t, "the title", d.Head().Title, want.asks)
		d.TypeKey("a", false)
		d.PutTyped()
		same(t, "back on the kinds", d.Head().Title, "Which kind is it?")
		d.UseKind()
		same(t, "its kind", d.TheEntry().Kind.Words.Typed, "a")
		d.SaveThing()
		same(t, "what it is called", d.called(), "a of yours")
		d.ChangeThing()
		d.ChooseKind()
		d.ClearBox(KindBox)
		d.LeaveKind()
		same(t, "left as it was", d.TheEntry().Kind.Words.Typed, "a")
		d.LeaveEntry()
		same(t, "its page again", d.DeskView(), OneThing)
	}
	if slices.Contains(d.kinds(), "Tools of the desk") {
		t.Error("an inkwell is offered as a pen")
	}
}

func (d desk) kinds() []string {
	d.AddThing(own.Pen)
	d.ChooseKind()
	return d.TheKinds().Groups
}

// FR-090: what a thing with little said of it is called.
func TestWhatAThingIsCalled(t *testing.T) {
	t.Parallel()
	d := atMyDesk()
	d.AddThing(own.Ink)
	d.SaveThing()
	same(t, "nothing said", d.called(), "An ink of yours")
	same(t, "in its list", d.lines(own.Ink)[0], "no name yet")
	d.NewSessionWith()
	of, _ := d.TheSession()
	same(t, "in a session", of.Used[own.Ink].Name.Else, "no name yet")
	d.LeaveSession()
	d.adds(own.Paper, "cream pad")
	same(t, "a name", d.called(), "cream pad")
	d.ChangeThing()
	same(t, "the title", d.Head().Title, "Change your paper")
	same(t, "the button that lets it be", d.TheEntry().Drops, "Leave it as it was")
	d.ClearBox(NameBox)
	d.ChooseKind()
	d.TakeKind(0)
	d.UseKind()
	d.ChooseKind()
	same(t, "the kinds open at the one said", d.TheKinds().Chosen, 0)
	d.LeaveKind()
	d.SaveThing()
	same(t, "a kind", d.called(), d.TheThing().Facts[0].Value.Else+" of yours")
}

// called is the name a bookmark of the page showing has.
func (d desk) called() string {
	d.Keep()
	rows, _ := d.Bookmarks()
	return rows[0].Name
}

// FR-091: a session keeps what it was written with, the day, the words chosen, the stars and its
// sample; the sessions of one pen are listed on its page, the latest first.
func TestASession(t *testing.T) {
	t.Parallel()
	d := atMyDesk()
	pen := d.adds(own.Pen, "blue pen")
	d.NewSessionWith()
	d.ChooseThing(own.Paper)
	same(t, "the question", d.Head().Title, "Which paper did you use?")
	same(t, "none to choose from", len(d.TheChoosing().Things), 0)
	same(t, "what adds one", d.TheChoosing().Add, "Add a paper")
	d.AddThing(own.Paper)
	d.LeaveEntry()
	same(t, "back on the question", d.DeskView(), ChoosingThing)
	d.adds(own.Paper, "cream pad")
	same(t, "straight back in the session", d.DeskView(), OneSession)
	d.ChooseThing(own.Paper)
	same(t, "the one chosen", d.TheChoosing().Chosen, 0)
	d.BackToSession()
	for q, n := range map[own.Quality]int{own.Flow: 3, own.Feel: 3, own.Feather: 2, own.Stars: 4} {
		same(t, "nothing went wrong", d.SaySession(q, n), "")
	}
	d.MoveSession(-3)
	of, showing := d.TheSession()
	same(t, "a session shows", showing, true)
	same(t, "its day", of.Date, "23 December 2026")
	same(t, "its stars", of.Said[own.Stars].On, 4)
	n := d.WriteSession()
	same(t, "its notebook", n.Pages(), 1)
	same(t, "nothing is told", n.Note(), "")
	n.AddPage()
	n.Saved(n.Saving()())
	kept, err := d.own.Samples.Read(d.Page().MyDesk.Session)
	same(t, "what is kept of it", len(kept.Pages), 2)
	same(t, "with nothing wrong", err, nil)
	if err := d.own.Samples.Write(d.Page().MyDesk.Session, book()); err != nil {
		t.Fatal(err)
	}
	d.LeaveSession()
	same(t, "the page it was opened from", d.DeskView(), OneThing)
	d.NewSession()
	d.SaySession(own.Flow, 1)
	d.ChooseThing(own.Pen)
	d.LeaveSession() // as its notebook is left for the question
	same(t, "the question stays", d.DeskView(), ChoosingThing)
	d.UseThing(0)
	d.ChooseThing(own.Pen)
	d.UseNone()
	d.ChooseThing(own.Pen)
	d.UseThing(0)
	d.LeaveSession()

	d = d.again()
	d.Show(MyDesk)
	d.SeeThing(pen)
	page := d.TheThing()
	same(t, "the heading", page.With, "Sessions with this pen: 2")
	var all []string
	for _, l := range page.Sessions {
		all = append(all, l.Date+": "+l.Said+": "+l.Used[own.Paper].Name.Words.Typed+l.Used[own.Paper].Name.Else)
	}
	same(t, "its sessions", strings.Join(all, "; "), "26 December 2026: Flow skipped: none; 23 December 2026: Flow even, smooth, feathered a little: cream pad")
	same(t, "its sample", len(page.Sessions[1].Sample()), 1)
	same(t, "with the ink and the paper", len(page.WithThings), 2)
	d.SeeMyThings(own.Pen)
	same(t, "counted", d.TheDesk().Things[0].Sessions, "2 sessions")
	d.SeeMyThings(own.Paper)
	same(t, "counted", d.TheDesk().Things[0].Sessions, "1 session")
	d.SeeSessions()
	same(t, "what is told of samples", d.Head().Credit, "Every sample was drawn on this tablet. It does not show the ink. What you write stays on this tablet.")
	same(t, "the list", len(d.TheDesk().Written), 2)
}

// A desk with nothing on it says how to start; one with a pen alone how to write a session down.
func TestAnEmptyDesk(t *testing.T) {
	t.Parallel()
	d := atMyDesk()
	p := d.TheDesk()
	same(t, "what is said", p.None, "Nothing is on your desk yet.")
	same(t, "two ways to start", len(p.Hints), 2)
	same(t, "the lists", strings.Join(DeskTabs(), ", "), "Sessions, Pens, Inks, Papers")
	same(t, "it opens on the sessions", p.Sessions, true)
	same(t, "what is told", d.Head().Credit, "What you write stays on this tablet.")
	d.adds(own.Pen, "blue pen")
	d.SeeSessions()
	p = d.TheDesk()
	same(t, "with a pen", p.None+" "+p.Hints[0].Head, "No session is written down yet. Write down a session")
	same(t, "it is not empty", p.Empty, false)
	d.SeeMyThings(own.Ink)
	p = d.TheDesk()
	same(t, "no ink", p.None+" "+p.Hints[0].Head, "No ink is on your desk yet. Add a pen, an ink or a paper")
}

// A number stands for one thing alone: that of a notebook left behind is not given again.
func TestANumberIsNotGivenAgain(t *testing.T) {
	t.Parallel()
	d := opened()
	if err := errors.Join(d.books.Write("desk-7", book()), d.books.Write("ink/dye-ink", book()), d.books.Write("desk-x", book())); err != nil {
		t.Fatal(err)
	}
	same(t, "the next number", d.adds(own.Pen, "a"), 8)
	d.own.Sessions.Most = 4
	d.NewSession()
	same(t, "the next session", d.Page().MyDesk.Session, 5)
}

// FR-018: a bookmark leads to a page and never to a question or an entry half made; what a later
// version kept or what is gone opens on the list.
func TestABookmarkOfTheDesk(t *testing.T) {
	t.Parallel()
	d := atMyDesk()
	same(t, "a list of sessions", d.called(), "My desk")
	pen := d.adds(own.Pen, "blue pen")
	d.AskDelete()
	d.Keep()
	d.SeeMyThings(own.Pen)
	same(t, "a list of pens", d.called(), "My desk: Pens")
	d.NewSession()
	d.ChooseThing(own.Pen)
	same(t, "a session", d.called(), "Session of 26 December 2026")
	d.AddThing(own.Ink)
	d.Keep()
	d = d.again()
	rows, _ := d.Bookmarks()
	var all []string
	for i := range rows {
		d.Return(i)
		all = append(all, rows[i].Name+": "+string(rune('0'+int(d.DeskView()))))
	}
	same(t, "where they lead", strings.Join(all, "; "), "My desk: Pens: 1; Session of 26 December 2026: 4; My desk: Pens: 1; blue pen: 2; My desk: 0")
	for what, at := range map[string]MyDeskAt{"a later view": {View: 99}, "a later sort": {View: MyThings, Sort: own.Sorts}, "a session gone": {View: OneSession, Session: 77}, "a pen gone": {View: OneThing, Thing: 77}, "a sort below": {Sort: -1}} {
		back := opened(Page{Subject: MyDesk, MyDesk: at})
		back.Return(0)
		if v := back.DeskView(); v != MySessions && v != MyThings {
			t.Errorf("%s leads to %d", what, v)
		}
	}
	d.SeeThing(pen)
	same(t, "an inner page", d.Inner(), true)
	d.First()
	same(t, "leads back to the pens", d.DeskView(), MyThings)
	same(t, "which is none", d.Inner(), false)
}

// The boxes that are written in are those of the page showing; an entry is not let go by looking
// where the list is.
func TestTheBoxesShowing(t *testing.T) {
	t.Parallel()
	d := opened()
	same(t, "none on the front page", len(d.BoxesShowing()), 0)
	_, showing := d.TheSession()
	same(t, "no session on it", showing, false)
	d.Show(MyDesk)
	same(t, "none on a list", len(d.BoxesShowing()), 0)
	d.AddThing(own.Pen)
	same(t, "it has a page that leads to it", d.Inner(), true)
	same(t, "a pen's", len(d.BoxesShowing()), 3)
	d.WriteIn(MakerBox, written)
	same(t, "what is in one", len(d.WordsIn(MakerBox).Strokes), 1)
	d.ChooseKind()
	same(t, "a kind's", d.BoxesShowing()[0], KindBox)
	d.AddThing(own.Paper)
	same(t, "a paper's", len(d.BoxesShowing()), 2)
}

// What a name shows where there is none.
func TestNoName(t *testing.T) {
	t.Parallel()
	same(t, "nothing", Named{}.Blank(), true)
	same(t, "something said", Named{Else: "none"}.Blank(), false)
}

package application_test

import (
	"testing"

	. "scribarium/internal/application"
	own "scribarium/internal/domain/desk"
)

// FR-093: a thing is deleted only once its page has asked and said what goes with it; its sessions
// stay and still show its name until the last of them is gone.
func TestDeletingAThing(t *testing.T) {
	t.Parallel()
	d := atMyDesk()
	pen := d.adds(own.Pen, "blue pen")
	d.keyed(pen)
	d.AskDelete()
	same(t, "a note alone", d.TheThing().Asks, "Its note goes with it.")
	d.KeepThing()
	d.NewSessionWith()
	d.LeaveSession()
	d.AskDelete()
	same(t, "with a session", d.TheThing().Asks, "Its note goes with it. Its one session stays and still shows its name.")
	d.KeepThing()
	d.NewSessionWith()
	d.LeaveSession()
	d.AskDelete()
	same(t, "with two", d.TheThing().Asks, "Its note goes with it. Its 2 sessions stay and still show its name.")
	d.KeepThing()
	same(t, "No leaves it", d.DeskView(), OneThing)
	same(t, "all of it", len(d.lines(own.Pen)), 1)

	d.SeeThing(pen)
	d.Keep()
	d.AskDelete()
	d.own.Things.Err = errFull
	d.DeleteThing()
	same(t, "one that cannot go", d.TheThing().Asks, "Not deleted: it could not be written. All of it is as it was.")
	d.own.Things.Err = nil
	d.books.Set(nil, nil, errFull)
	d.DeleteThing()
	same(t, "the log says so", d.log.Says("removing a note"), true)
	same(t, "the list", d.DeskView(), MyThings)
	same(t, "it is empty", d.TheDesk().None, "No pen is on your desk yet.")
	d.Return(0)
	same(t, "its bookmark leads to the list", d.DeskView(), MyThings)
	same(t, "it has no page by its key", d.HasNotes(), false)
	d.SeeSessions()
	same(t, "its name stays", d.TheDesk().Written[0].Used[own.Pen].Name.Words.Typed, "blue pen")
	for range 2 {
		d.SeeSessions()
		d.OpenSession(d.TheDesk().Written[0].Number)
		if note, dropped := d.DropSession(); !dropped || note != "" {
			t.Fatal(note)
		}
		d.LeaveSession()
	}
	same(t, "nothing is left of it", len(d.own.Things.State), 0)
	same(t, "nothing at all", d.TheDesk().Empty, true)

	d.adds(own.Pen, "another")
	d.AskDelete()
	same(t, "nothing with it", d.TheThing().Asks, "Nothing else goes with it.")
	d.DeleteThing()
	same(t, "gone", len(d.own.Things.State), 0)
}

// FR-093: a session names its day before it is deleted; where it cannot be, it stays.
func TestDeletingASession(t *testing.T) {
	t.Parallel()
	d := atMyDesk()
	d.NewSession()
	same(t, "the question", d.AskDeleteSession(), "Delete the session of 26 December 2026? Its sample goes with it.")
	d.own.Sessions.Err = errFull
	note, dropped := d.DropSession()
	same(t, "it stays", dropped, false)
	same(t, "what is said", note, "Not deleted: it could not be written. All of it is as it was.")
	_, showing := d.TheSession()
	same(t, "it shows", showing, true)
}

// FR-094: what cannot be saved says so; all that was entered is still there and is saved once it
// can be.
func TestWhatCannotBeSaved(t *testing.T) {
	t.Parallel()
	const lost = "Not saved: it could not be written. What you entered is still here."
	d := atMyDesk()
	d.own.Things.Err, d.own.Sessions.Err = errFull, errFull
	d.adds(own.Pen, "blue pen")
	p := d.TheEntry()
	same(t, "the page", p.Lost+" "+p.Keeps+" "+p.Boxes[0].Words.Typed, lost+" Try again blue pen")
	d.own.Things.Err = nil
	d.SaveThing()
	same(t, "saved", len(d.own.Things.State), 1)
	d.NewSession()
	same(t, "the session opens and says so", d.WriteSession().Note(), lost)
	same(t, "so does a change", d.SaySession(own.Flow, 2), lost)
	of, _ := d.TheSession()
	same(t, "which stays", of.Said[own.Flow].On, 2)
	d.own.Sessions.Err = nil
	d.KeepAgain()
	d.KeepAgain()
	same(t, "saved in the end", d.own.Sessions.State[0].Said[own.Flow], 2)
}

// What was kept before and cannot be read is told on the list; so is a sample or a note in the log.
func TestWhatCannotBeRead(t *testing.T) {
	t.Parallel()
	d := atMyDesk()
	d.own.Things.Err = errFull
	d = d.again()
	d.Show(MyDesk)
	same(t, "what is told", d.TheDesk().Note, "What was on your desk could not be read. The old file is kept beside a new one.")
	d.own.Things.Err = nil
	pen := d.adds(own.Pen, "blue pen")
	d.NewSession()
	d.LeaveSession()
	d.own.Samples.Set(errFull, nil, nil)
	d.books.Set(errFull, nil, nil)
	d.SeeSessions()
	same(t, "no sample", len(d.TheDesk().Written[0].Sample()), 0)
	d.SeeThing(pen)
	same(t, "no note", len(d.TheThing().Note), 0)
	same(t, "the log says so", d.log.Says("reading a sample"), true)
	same(t, "and so", d.log.Says("reading a note"), true)
}

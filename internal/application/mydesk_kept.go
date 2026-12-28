package application

import (
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/journal"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"

	"scribarium/internal/domain/desk"
)

// Kept is where entries are kept. Highest is the highest number one was ever kept with.
type Kept[E any] interface {
	journal.Store[E]
	Highest() int
}

// Samples are the notebooks of the sessions by their numbers.
type Samples interface {
	journal.Notebooks
	Read(number int) (ink.Book, error)
	Write(number int, b ink.Book) error
}

// Own is where what the reader keeps of their own is kept. Today is the day by the tablet's
// clock.
type Own struct {
	Things   Kept[desk.Thing]
	Sessions Kept[desk.Session]
	Samples  Samples
	Today    func() dates.Date
	// Trace is where the trace of a pen is kept and Marker is what measures one.
	Trace  Traces
	Marker Marker
}

// mine is what is on the reader's desk: what is kept, the writing read of the samples and what
// is being entered.
type mine struct {
	things   *journal.Journal[desk.Thing]
	sessions *journal.Journal[desk.Session]
	written  map[int][]ink.Stroke
	draft    *draft // nil for none
	// back is where a session was opened from; refused says that the last thing asked for could
	// not be deleted.
	back    MyDeskAt
	refused bool
	notes   atlas.Notebooks
	log     logging.Logger
}

// openMine reads what was kept before.
func (d *Desk) openMine(notes atlas.Notebooks, log logging.Logger) {
	d.mine = &mine{written: map[int][]ink.Stroke{}, notes: notes, log: log}
	d.mine.things = journal.Open[desk.Thing](d.own.Things, thingNotes{d}, log)
	d.mine.sessions = journal.Open[desk.Session](d.own.Sessions, sampled{d.own.Samples, d.own.Sessions}, log)
}

// beforeNumber starts the key of a thing's notebook.
const beforeNumber = "desk-"

func thingKey(n int) string { return beforeNumber + strconv.Itoa(n) }

// thingNotes are the notebooks of the things as their journal sees them.
type thingNotes struct{ d *Desk }

func (n thingNotes) Remove(number int) error { return n.d.Unwrite(thingKey(number)) }

// Highest takes the notebooks in too: one whose thing is lost is not given to another.
func (n thingNotes) Highest() int {
	most := n.d.own.Things.Highest()
	for _, name := range n.d.mine.notes.Names() {
		if number, is := strings.CutPrefix(name, beforeNumber); is {
			of, _ := strconv.Atoi(number) // 0 for one that is no thing's
			most = max(most, of)
		}
	}
	return most
}

// sampled are the notebooks of the sessions as their journal sees them.
type sampled struct {
	Samples
	kept Kept[desk.Session]
}

func (s sampled) Highest() int { return max(s.Samples.Highest(), s.kept.Highest()) }

// KeepAgain tries once more to save what of a session could not be.
func (d *Desk) KeepAgain() {
	if d.mine.sessions.Unsaved() {
		d.mine.sessions.Save()
	}
}

// AskDelete asks before the thing showing is deleted (FR-093); KeepThing goes back to its page.
func (d *Desk) AskDelete() { d.page.MyDesk.View, d.mine.refused = DeletingThing, false }
func (d *Desk) KeepThing() { d.page.MyDesk.View = OneThing }

// DeleteThing deletes the thing showing with its note and goes to the list. One that sessions name
// leaves its name behind for them. Where it cannot be deleted all of it stays and the page says so.
func (d *Desk) DeleteThing() {
	at := &d.page.MyDesk
	t, _ := d.thing(at.Thing)
	deleted := false
	if len(desk.With(d.mine.sessions.Entries(), t.N)) == 0 {
		_, deleted = d.mine.things.Remove(t)
	} else if _, _, deleted = d.mine.things.Keep(t.Left(), t.Since); deleted {
		if err := d.Unwrite(thingKey(t.N)); err != nil {
			d.mine.log.Printf("removing a note: %v", err)
		}
	}
	if d.mine.refused = !deleted; deleted {
		at.View, at.Thing = MyThings, 0
	}
}

// sweep forgets the names left behind that no session has any more.
func (d *Desk) sweep() {
	for _, t := range append([]desk.Thing(nil), d.mine.things.Entries()...) {
		if t.Gone && len(desk.With(d.mine.sessions.Entries(), t.N)) == 0 {
			d.mine.things.Remove(t)
		}
	}
}

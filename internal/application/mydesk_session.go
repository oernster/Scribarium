package application

import (
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"

	"scribarium/internal/domain/desk"
)

// QualityChoice is the words for something said of a session. On is the place of the one chosen,
// from 1; 0 is none, which has a button of its own where None says so.
type QualityChoice struct {
	Label, Whole string
	Words        []string
	None         string
	On           int
}

// SessionPage is what stands over a session's paper: Asks is the question before it is deleted, in
// place of the rest, once that is asked for (FR-091, FR-093).
type SessionPage struct {
	Date, Asks string
	Used       [desk.Sorts]UsedThing
	Said       [desk.Qualities]QualityChoice
}

// TheSession is the one showing; false on any other page.
func (d *Desk) TheSession() (SessionPage, bool) {
	s, _ := d.session()
	if d.page.Subject != MyDesk || d.DeskView() != OneSession {
		return SessionPage{}, false
	}
	p := SessionPage{Date: s.Date.Format(dayForm), Used: d.usedIn(s)}
	for q, of := range chosen {
		p.Said[q] = QualityChoice{Label: of.label, Whole: of.whole, Words: of.words, On: s.Said[q]}
	}
	p.Said[desk.Stars].None = "None"
	return p, true
}

// AskDeleteSession is what is asked before the session showing is deleted.
func (d *Desk) AskDeleteSession() string {
	s, _ := d.session()
	return "Delete the session of " + s.Date.Format(dayForm) + "? Its sample goes with it."
}

// WriteSession is the notebook of the session showing, for its sample. What of the session could
// not be saved is said on it.
func (d *Desk) WriteSession() *notebook.Notebook {
	s, _ := d.session()
	n := d.Kit().Open("Session of "+s.Date.Format(dayForm), notebook.Place{
		Read:  func() (ink.Book, error) { return d.own.Samples.Read(s.N) },
		Write: func(b ink.Book) error { return d.own.Samples.Write(s.N, b) },
	})
	n.Tell(d.unsaved())
	return n
}

// unsaved is what to tell the reader of a session that could not be saved; empty where it was.
func (d *Desk) unsaved() string {
	if d.mine.sessions.Unsaved() {
		return notKept
	}
	return ""
}

// NewSession writes down a session of today; NewSessionWith one with the thing showing.
func (d *Desk) NewSession() { d.startSession(desk.Session{}) }

func (d *Desk) NewSessionWith() {
	t, _ := d.thing(d.page.MyDesk.Thing)
	d.startSession(desk.Session{}.Using(t.Sort, t.N))
}

// startSession puts one of today among the sessions and opens it. It is there whether or not it
// could be saved (FR-094).
func (d *Desk) startSession(s desk.Session) {
	s.Date = d.own.Today()
	s = s.Numbered(d.mine.sessions.Next())
	d.putSession(s)
	d.OpenSession(s.N)
}

// OpenSession goes to the session of a number; LeaveSession back to where it was opened from.
func (d *Desk) OpenSession(number int) {
	at := &d.page.MyDesk
	d.mine.back = at.settled()
	at.View, at.Session = OneSession, number
}

// LeaveSession leaves the session where that is what still shows: choosing what it was written
// with goes on from it.
func (d *Desk) LeaveSession() {
	at := &d.page.MyDesk
	delete(d.mine.written, at.Session)
	if at.View != OneSession {
		return
	}
	back := d.mine.back
	back.Session = at.Session
	*at = back
}

func (d *Desk) putSession(s desk.Session) (note string) {
	d.mine.sessions.Put(s)
	d.mine.sessions.Save()
	return d.unsaved()
}

// changeSession changes the one showing. What was changed stays where it could not be saved; note
// says so.
func (d *Desk) changeSession(how func(desk.Session) desk.Session) (note string) {
	s, _ := d.session()
	return d.putSession(how(s))
}

// SaySession chooses a word for a quality or takes it back where it was chosen; MoveSession moves
// the day, to a later one than today's too: the tablet's clock may be wrong.
func (d *Desk) SaySession(q desk.Quality, n int) (note string) {
	return d.changeSession(func(s desk.Session) desk.Session { return s.Saying(q, n) })
}

func (d *Desk) MoveSession(days int) (note string) {
	return d.changeSession(func(s desk.Session) desk.Session {
		s.Date = s.Date.AddDays(days)
		return s
	})
}

// DropSession deletes the session with its sample. Where it cannot, all of it stays and note says
// so.
func (d *Desk) DropSession() (note string, dropped bool) {
	s, _ := d.session()
	if _, dropped = d.mine.sessions.Remove(s); !dropped {
		return notDeleted, false
	}
	d.sweep()
	return "", true
}

// ChooseThing goes to the reader's things of a sort, for the session showing.
func (d *Desk) ChooseThing(of desk.Sort) {
	d.page.MyDesk.View, d.page.MyDesk.Sort = ChoosingThing, of
}

// UseThing has the session written with the line i of those to choose from; UseNone with none of
// the sort. Both go back to the session, as BackToSession does.
func (d *Desk) UseThing(i int) { d.use(d.thingsOf(d.page.MyDesk.Sort)[i].N) }
func (d *Desk) UseNone()       { d.use(0) }

func (d *Desk) use(number int) {
	of := d.page.MyDesk.Sort
	d.changeSession(func(s desk.Session) desk.Session { return s.Using(of, number) })
	d.sweep()
	d.BackToSession()
}

func (d *Desk) BackToSession() { d.page.MyDesk.View = OneSession }

package application

import (
	"slices"

	"remarkablepro-common/application/atlas"

	"scribarium/internal/domain/desk"
)

// DeskView is a page of the reader's own desk. What is kept has its number, so a new one goes at
// the end.
type DeskView int

const (
	MySessions    DeskView = iota // the list of sessions
	MyThings                      // that of the pens, the inks or the papers
	OneThing                      // one of them
	DeletingThing                 // asks before it is deleted
	OneSession                    // a session's notebook
	ChoosingThing                 // what a session was written with
	EnteringThing                 // one being added or changed
	ChoosingKind                  // what it is said to be
	TypingWords                   // words of it on the keyboard
	deskViews
)

// MyDeskAt is where the reader is among what is their own. Sort is the one listed or chosen from;
// Thing and Session are the numbers of those last looked at, 0 for none.
type MyDeskAt struct {
	View           DeskView
	Sort           desk.Sort
	Thing, Session int
}

// settled is at without a question or an entry in progress, as a bookmark keeps it.
func (at MyDeskAt) settled() MyDeskAt {
	switch at.View {
	case DeletingThing:
		at.View = OneThing
	case ChoosingThing:
		at.View = OneSession
	case EnteringThing, ChoosingKind, TypingWords:
		at.View = MyThings
	}
	return at
}

// listed is the list that leads to a page.
func (at MyDeskAt) listed() MyDeskAt {
	switch at.settled().View {
	case OneThing, MyThings:
		at.View = MyThings
	default:
		at.View = MySessions
	}
	return at
}

// deskAt is where the reader is, on the list where what the page was of is gone.
func (d *Desk) deskAt() MyDeskAt {
	at := d.page.MyDesk
	there := true
	switch at.View {
	case OneThing, DeletingThing:
		_, there = d.thing(at.Thing)
	case OneSession, ChoosingThing:
		_, there = d.session()
	case EnteringThing, ChoosingKind, TypingWords:
		there = d.mine.draft != nil
	}
	if !there {
		return at.listed()
	}
	return at
}

// DeskView is the page of the subject that shows.
func (d *Desk) DeskView() DeskView { return d.deskAt().View }

// deskTopic is the desk as this subject uses it.
type deskTopic struct{ ofSubject }

func (t deskTopic) Heading() string {
	at := t.deskAt()
	switch at.View {
	case OneThing, DeletingThing:
		return "My " + owned[at.Sort].one
	case ChoosingThing:
		return "Which " + owned[at.Sort].one + " did you use?"
	case EnteringThing:
		return t.mine.draft.title()
	case ChoosingKind:
		return "Which kind is it?"
	case TypingWords:
		return t.mine.draft.box.typing(t.mine.draft.thing.Sort)
	}
	return t.of.String()
}

func (t deskTopic) Basis() string { return ofYours }

func (t deskTopic) Credits() string {
	switch t.deskAt().View {
	case MySessions:
		if len(t.mine.sessions.Entries()) > 0 {
			return samplesSaid
		}
	case OneThing, DeletingThing:
		return samplesSaid
	case ChoosingKind:
		return "The kinds are those of " + map[desk.Sort]string{desk.Pen: "the " + Collection.String(), desk.Ink: Inks.String(), desk.Paper: Surfaces.String()}[t.mine.draft.thing.Sort] + "."
	}
	return staysHere
}

// Mend puts back what a later version kept or what is of an entry that is gone.
func (t deskTopic) Mend(p *Page) {
	at := &p.MyDesk
	if at.View < 0 || at.View >= deskViews || at.Sort < 0 || at.Sort >= desk.Sorts {
		*at = MyDeskAt{}
	}
	*at = at.settled()
	*at = t.on(*p).deskAt()
}

// Enter and Lead go to the list. What is being entered is not let go: the shared desk asks where
// Lead goes and then goes back.
func (t deskTopic) Enter() { t.Lead() }
func (t deskTopic) Lead()  { t.page.MyDesk = t.page.MyDesk.listed() }

func (t deskTopic) Called() string {
	at := t.page.MyDesk.settled()
	switch at.View {
	case OneThing:
		of, _ := t.thing(at.Thing)
		return calledThing(of)
	case OneSession:
		s, _ := t.session()
		return "Session of " + s.Date.Format(dayForm)
	case MyThings:
		return t.of.String() + ": " + owned[at.Sort].many
	}
	return t.of.String()
}

// Matter is the pen, the ink or the paper, whose note its notebook is (FR-090).
func (t deskTopic) Matter() (atlas.Thing, bool) {
	at := t.deskAt()
	if at.View != OneThing && at.View != DeletingThing {
		return atlas.Thing{}, false
	}
	of, _ := t.thing(at.Thing)
	return atlas.Thing{Key: thingKey(of.N), Name: calledThing(of), Sort: t.of.String()}, true
}

// Keyed is the page of the thing whose note is under a key.
func (t deskTopic) Keyed(key string) (Page, bool) {
	for _, of := range t.mine.things.Entries() {
		if thingKey(of.N) == key && !of.Gone {
			return Page{Subject: MyDesk, MyDesk: MyDeskAt{View: OneThing, Sort: of.Sort, Thing: of.N}}, true
		}
	}
	return Page{}, false
}

func (t deskTopic) Entries() []atlas.Findable[Page] { return nil }

func (t deskTopic) Behind() (heading string, words []string) {
	return t.of.String(), []string{
		"Everything on your desk is your own: the names, the dates, the words you chose and what you wrote by hand. Scribarium has checked none of it and it is kept on this tablet alone.",
		"A sample is what the marker wrote on this screen. It shows how you wrote that day; it does not show the ink, the paper or the nib.",
		"The kinds you may choose from are those the other pages hold. Where none of them fits, your own words stand in their place.",
	}
}

var _ atlas.Keyed[Page] = deskTopic{} // its notes are found by their key

// SeeSessions and SeeMyThings go to a list; SeeThing to the page of one with a number.
func (d *Desk) SeeSessions() { d.page.MyDesk.View = MySessions }

func (d *Desk) SeeMyThings(of desk.Sort) { d.page.MyDesk.View, d.page.MyDesk.Sort = MyThings, of }

func (d *Desk) SeeThing(number int) {
	of, _ := d.thing(number)
	at := &d.page.MyDesk
	at.View, at.Sort, at.Thing = OneThing, of.Sort, number
}

// thingsOf are the reader's of a sort, those kept since the latest day first.
func (d *Desk) thingsOf(of desk.Sort) (out []desk.Thing) {
	for _, t := range d.mine.things.Entries() {
		if t.Sort == of && !t.Gone {
			out = append(out, t)
		}
	}
	return out
}

// kept is the thing of a number, one that was deleted while sessions name it too; false for none.
func (d *Desk) kept(number int) (desk.Thing, bool) {
	all := d.mine.things.Entries()
	if i := slices.IndexFunc(all, func(t desk.Thing) bool { return t.N == number }); i >= 0 {
		return all[i], true
	}
	return desk.Thing{}, false
}

// thing is it while it is on the desk.
func (d *Desk) thing(number int) (desk.Thing, bool) {
	t, has := d.kept(number)
	return t, has && !t.Gone
}

// session is the one last looked at; false for none.
func (d *Desk) session() (desk.Session, bool) {
	all := d.mine.sessions.Entries()
	if i := slices.IndexFunc(all, func(s desk.Session) bool { return s.N == d.page.MyDesk.Session }); i >= 0 {
		return all[i], true
	}
	return desk.Session{}, false
}
